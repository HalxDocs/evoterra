package simulation

import "math"

// act runs one organism's behaviour for this tick (rules §3a–g).
// food indexes food patches; prey indexes living herbivores (nil when the
// world has no carnivores). killed records prey ID -> predator ID so a prey
// cannot be hunted twice and does not act after being killed.
func (w *World) act(o *Organism, food *foodGrid, prey *preyGrid, born *[]*Organism, killed map[uint64]uint64) {
	cfg := w.Config
	o.LastAction = "idle"
	o.TargetFoodID = 0

	wander := func() (float64, float64) {
		// Persistent heading: turn by a seeded random amount (exactly one
		// draw) and keep travelling. A fresh random angle every tick is a
		// slow random walk that rarely reaches distant targets.
		o.Heading += w.RNG.Range(-0.6, 0.6)
		step := o.Genome.Vision
		o.LastAction = "wander"
		return o.X + math.Cos(o.Heading)*step, o.Y + math.Sin(o.Heading)*step
	}

	// a+b. Perception & decision.
	var tx, ty float64
	var foodTarget *FoodPatch
	var preyTarget *Organism
	if o.Brain != nil {
		// Neural controller: perceive the same targets, then let the brain
		// choose turn/thrust instead of the hand-written policy.
		foodTarget = food.nearestFoodWithin(o.X, o.Y, o.Genome.Vision)
		if o.Diet == DietCarnivore && prey != nil {
			if target := prey.nearestPreyWithin(o.X, o.Y, o.Genome.Vision); target != nil && killed[target.ID] == 0 {
				preyTarget = target
			}
		}
		tx, ty = w.neuralMove(o, foodTarget, preyTarget)
	} else if o.Diet == DietCarnivore {
		if prey != nil {
			preyTarget = prey.nearestPreyWithin(o.X, o.Y, o.Genome.Vision)
		}
		if preyTarget != nil && killed[preyTarget.ID] == 0 {
			tx, ty = preyTarget.X, preyTarget.Y
			o.LastAction = "hunt"
		} else {
			preyTarget = nil
			tx, ty = wander()
		}
	} else {
		foodTarget = food.nearestFoodWithin(o.X, o.Y, o.Genome.Vision)
		if foodTarget != nil {
			tx, ty = foodTarget.X, foodTarget.Y
			o.TargetFoodID = foodTarget.ID
			o.LastAction = "seek"
		} else {
			tx, ty = wander()
		}
	}

	// c. Movement (at most speed, clamped in-bounds).
	dx, dy := tx-o.X, ty-o.Y
	d := math.Sqrt(dx*dx + dy*dy)
	moved := 0.0
	if d > 0 {
		move := math.Min(o.Genome.Speed, d)
		o.X += dx / d * move
		o.Y += dy / d * move
		o.X, o.Y = w.ClampPosition(o.X, o.Y)
		moved = move
	}

	// d. Consumption after moving.
	if o.Diet == DietCarnivore {
		if preyTarget != nil && killed[preyTarget.ID] == 0 &&
			dist(o.X, o.Y, preyTarget.X, preyTarget.Y) <= cfg.EatRadius {
			// Predation: the prey dies this tick and the predator gains at
			// most the prey's stored energy (efficiency capped at 1, so no
			// energy is ever created).
			gain := preyTarget.Energy * math.Min(o.Genome.Efficiency, 1.0)
			o.Energy += gain
			if o.Energy > cfg.EnergyCapacity {
				o.Energy = cfg.EnergyCapacity
			}
			killed[preyTarget.ID] = o.ID
			o.LastAction = "kill"
		}
	} else if foodTarget != nil && dist(o.X, o.Y, foodTarget.X, foodTarget.Y) <= cfg.EatRadius {
		eaten := foodTarget.Eat(cfg.EatPerTick)
		if eaten > 0 {
			gain := eaten * o.Genome.Efficiency
			o.Energy += gain
			if o.Energy > cfg.EnergyCapacity {
				o.Energy = cfg.EnergyCapacity
			}
			w.foodEatenTotal += eaten
			w.intervalEaten += eaten
			// Consumption is visible through LastAction and the food_eaten
			// metrics; it is deliberately not a global event. Emitting every
			// bite would flood the bounded event window and evict the
			// lifecycle events (births, deaths, speciation) the timeline needs.
			o.LastAction = "eat"
		}
	}

	// e. Metabolism: baseline + movement cost.
	baseline := o.Genome.Metabolism
	moveCost := moved * cfg.MovementCostFactor * o.Genome.Metabolism * 10
	o.Energy -= baseline + moveCost

	// f. Reproduction (energy transferred parent -> offspring; diet inherits).
	if o.Energy >= o.Genome.ReproductionThreshold &&
		o.Age >= cfg.MinReproAge &&
		len(w.Organisms)+len(*born) < cfg.MaxOrganisms {
		childGenome, mutated := o.Genome.MutateWithChanges(w.RNG)
		o.Energy -= cfg.ReproductionCost
		child := &Organism{
			ID:         w.nextOrganismID,
			ParentID:   o.ID,
			Generation: o.Generation + 1,
			SpeciesID:  w.classifySpecies(o.SpeciesID, childGenome),
			X:          o.X,
			Y:          o.Y,
			Energy:     cfg.ReproductionCost,
			Alive:      true,
			Genome:     childGenome,
			Diet:       o.Diet, // diet is inherited, like any other lineage trait
		}
		if o.Brain != nil {
			child.Brain = mutateBrain(o.Brain, o.Genome.MutationRate, w.RNG)
		}
		child.X, child.Y = w.ClampPosition(child.X, child.Y)
		w.nextOrganismID++
		*born = append(*born, child)
		w.birthsTotal++
		w.intervalBirths++
		o.LastAction = "reproduce"
		detail := "gen=" + itoa(int(child.Generation))
		if len(mutated) > 0 {
			detail += " mut="
			for i, name := range mutated {
				if i > 0 {
					detail += ","
				}
				detail += name
			}
		}
		w.emit(Event{Type: EventBorn, EntityID: child.ID, ParentID: o.ID, Detail: detail})
		for _, p := range w.plugins {
			p.OnBirth(w, child)
		}
	}

	// g. Ageing (death evaluated in the sweep).
	o.Age++
}
