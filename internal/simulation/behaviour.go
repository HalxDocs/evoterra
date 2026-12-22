package simulation

import "math"

// act runs one organism's behaviour for this tick (rules §3a–g).
func (w *World) act(o *Organism, grid *spatialGrid, born *[]*Organism) {
	cfg := w.Config
	o.LastAction = "idle"
	o.TargetFoodID = 0

	// a+b. Perception & decision: nearest visible food, else wander.
	target := grid.nearestFoodWithin(o.X, o.Y, o.Genome.Vision)
	var tx, ty float64
	if target != nil {
		tx, ty = target.X, target.Y
		o.TargetFoodID = target.ID
		o.LastAction = "seek"
	} else {
		// Wander with a persistent heading: turn by a seeded random amount
		// (exactly one draw) and keep travelling. A fresh random angle every
		// tick is a slow random walk that rarely reaches distant patches.
		o.Heading += w.RNG.Range(-0.6, 0.6)
		step := o.Genome.Vision
		tx, ty = o.X+math.Cos(o.Heading)*step, o.Y+math.Sin(o.Heading)*step
		o.LastAction = "wander"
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

	// d. Consumption within eat radius of the pursued patch.
	if target != nil && dist(o.X, o.Y, target.X, target.Y) <= cfg.EatRadius {
		eaten := target.Eat(cfg.EatPerTick)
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

	// f. Reproduction (energy transferred parent -> offspring).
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
	}

	// g. Ageing (death evaluated in the sweep).
	o.Age++
}
