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

// TickOnce advances the world by exactly one discrete tick.
// Order is normative — see docs/SIMULATION_RULES.md §Tick order.
func (w *World) TickOnce() {
	cfg := w.Config
	for _, p := range w.plugins {
		p.OnTickStart(w)
	}

	// 1. Food regrowth (external energy input, tracked).
	factor := w.SeasonFactor()
	if cfg.SeasonPeriod > 0 {
		// Emit exactly on band transitions (plenty → normal → lean → famine…),
		// never on a modulo schedule: a short period would flood the log.
		if band := seasonBand(factor); band != w.lastSeasonBand {
			w.lastSeasonBand = band
			w.emit(Event{Type: EventSeasonShift, Detail: band})
		}
	}
	for _, f := range w.Food {
		w.foodRegrown += f.Regrow(cfg.FoodRegrowthPerTick * factor)
	}

	// 2. Spatial indexes for perception. The prey index is only built when
	// carnivores exist, so herbivore-only runs pay nothing extra.
	grid := buildSpatialGrid(w)
	var prey *preyGrid
	if w.hasCarnivores {
		prey = buildPreyGrid(w)
	}
	killed := make(map[uint64]uint64)

	// 3. Organisms in ID (slice) order. Offspring are collected and
	// appended after the loop so they never act in their birth tick.
	// Organisms killed earlier in this tick do not act.
	born := make([]*Organism, 0)
	for _, o := range w.Organisms {
		if _, dead := killed[o.ID]; dead {
			continue
		}
		w.act(o, grid, prey, &born, killed)
	}
	if len(born) > 0 {
		w.Organisms = append(w.Organisms, born...)
	}

	// 4. Death sweep. Precedence: predation (decided this tick), then
	// starvation, then old age.
	alive := w.Organisms[:0]
	// NOTE: reusing the backing array is safe: we only shrink it, and the
	// events below capture IDs/causes, not pointers into the slice.
	carnivoreAlive := false
	for _, o := range w.Organisms {
		cause := ""
		switch {
		case killed[o.ID] != 0:
			cause = CausePredation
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
			detail := "age=" + itoa(int(o.Age)) + " energy=" + ftoa(o.Energy)
			if predator := killed[o.ID]; predator != 0 {
				detail += " by=#" + itoa(int(predator))
			}
			w.emit(Event{Type: EventDied, EntityID: o.ID, Cause: cause, Detail: detail})
			for _, p := range w.plugins {
				p.OnDeath(w, o, cause)
			}
			continue
		}
		if o.Diet == DietCarnivore {
			carnivoreAlive = true
		}
		alive = append(alive, o)
	}
	if w.hasCarnivores {
		// Keep the prey-index shortcut honest after the last predator dies.
		w.hasCarnivores = carnivoreAlive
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
	for _, p := range w.plugins {
		p.OnTickEnd(w)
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
