package simulation

import "math"

// SeasonFactor returns the food-regrowth multiplier for the current tick:
// 1.0 normally; with seasons, a smooth cycle between SeasonMinFactor and 1.0.
func (w *World) SeasonFactor() float64 {
	p := w.Config.SeasonPeriod
	if p == 0 {
		return 1.0
	}
	phase := float64(w.Tick%p) / float64(p)
	// cosine from 1 (phase 0) down to min (phase .5) and back
	c := 0.5 + 0.5*math.Cos(phase*2*math.Pi)
	return w.Config.SeasonMinFactor + (1-w.Config.SeasonMinFactor)*c
}

// Tick advances the world by exactly one discrete tick.
// Order is normative — see docs/SIMULATION_RULES.md §Tick order.
func (w *World) TickOnce() {
	cfg := w.Config

	// 1. Food regrowth (external energy input, tracked).
	factor := w.SeasonFactor()
	if cfg.SeasonPeriod > 0 {
		// Record band changes only at quarter phases to keep log readable.
		if w.Tick%(cfg.SeasonPeriod/4+1) == 0 {
			w.emit(Event{Type: EventSeasonShift, Detail: seasonBand(factor)})
		}
	}
	for _, f := range w.Food {
		w.foodRegrown += f.Regrow(cfg.FoodRegrowthPerTick * factor)
	}

	// 2. Spatial index for perception.
	grid := buildSpatialGrid(w)

	// 3. Organisms in ID (slice) order. Offspring are collected and
	// appended after the loop so they never act in their birth tick.
	born := make([]*Organism, 0)
	for _, o := range w.Organisms {
		w.act(o, grid, &born)
	}
	if len(born) > 0 {
		w.Organisms = append(w.Organisms, born...)
	}

	// 4. Death sweep: starvation takes precedence over old age when both hit.
	alive := w.Organisms[:0]
	// NOTE: reusing the backing array is safe: we only shrink it, and the
	// events below capture IDs/causes, not pointers into the slice.
	for _, o := range w.Organisms {
		cause := ""
		switch {
		case o.Energy <= 0:
			cause = CauseStarvation
			o.Energy = 0
		case o.Age > o.Genome.MaxAge:
			cause = CauseOldAge
		}
		if cause != "" {
			o.Alive = false
			w.deathsTotal++
			w.intervalDeaths++
			w.emit(Event{Type: EventDied, EntityID: o.ID, Cause: cause,
				Detail: "age=" + itoa(int(o.Age)) + " energy=" + ftoa(o.Energy)})
			continue
		}
		alive = append(alive, o)
	}
	// Zero the tail so dead pointers are not retained.
	for i := len(alive); i < len(w.Organisms); i++ {
		w.Organisms[i] = nil
	}
	w.Organisms = alive

	if len(w.Organisms) == 0 && !w.extinct {
		// Extinction only counts if life existed: someone was born or died.
		// (deathsTotal was already incremented by this tick's sweep, so a
		// first-tick starvation is correctly recognised.)
		if w.birthsTotal > 0 || w.deathsTotal > 0 {
			w.extinct = true
			w.emit(Event{Type: EventExtinct, Detail: "population reached zero"})
		}
	}

	// 5. Advance + sampling.
	w.Tick++
	if cfg.MetricsEveryNTicks > 0 && w.Tick%cfg.MetricsEveryNTicks == 0 {
		w.sampleMetrics()
	}
}

func seasonBand(f float64) string {
	switch {
	case f > 0.9:
		return "plenty"
	case f > 0.6:
		return "normal"
	case f > 0.35:
		return "lean"
	default:
		return "famine"
	}
}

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
			o.LastAction = "eat"
			w.emit(Event{Type: EventAte, EntityID: o.ID, Amount: eaten})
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
		childGenome := o.Genome.Mutate(w.RNG)
		o.Energy -= cfg.ReproductionCost
		child := &Organism{
			ID:         w.nextOrganismID,
			ParentID:   o.ID,
			Generation: o.Generation + 1,
			SpeciesID:  o.SpeciesID,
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
		w.emit(Event{Type: EventBorn, EntityID: child.ID, ParentID: o.ID,
			Detail: "gen=" + itoa(int(child.Generation))})
	}

	// g. Ageing (death evaluated in the sweep).
	o.Age++
}
