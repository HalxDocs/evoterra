package simulation

import "sort"

// Event types recorded in the bounded event log.
const (
	EventBorn        = "born"
	EventDied        = "died"
	EventExtinct     = "extinct"
	EventSeasonShift = "season_shift"
	EventAte         = "ate"
)

// MaxEvents bounds the in-memory event log; oldest events are dropped.
// (Persistence keeps the durable timeline; this is the live window.)
const MaxEvents = 10000

// maxMetricsSamples bounds in-memory metrics history so a long-running world
// cannot grow without limit (blueprint §9: bounded resource usage). When the
// cap is hit, the oldest quarter is dropped in one copy, amortising the cost
// to O(1) per sample. SQLite snapshots remain the durable record.
// It is a var so tests can lower it without simulating millions of ticks.
var maxMetricsSamples = 100000

// Event is one explainable thing that happened: who, when, why.
type Event struct {
	Tick     uint64  `json:"tick"`
	Type     string  `json:"type"`
	EntityID uint64  `json:"entity_id,omitempty"`
	ParentID uint64  `json:"parent_id,omitempty"`
	Cause    string  `json:"cause,omitempty"` // for died: starvation|old_age
	Amount   float64 `json:"amount,omitempty"`
	Detail   string  `json:"detail,omitempty"`
}

func (w *World) emit(e Event) {
	e.Tick = w.Tick
	w.events = append(w.events, e)
	if len(w.events) > MaxEvents {
		w.events = w.events[len(w.events)-MaxEvents:]
	}
}

// Events returns a copy of the current event window (oldest first).
func (w *World) Events() []Event {
	out := make([]Event, len(w.events))
	copy(out, w.events)
	return out
}

// MetricsSample is one sampled observation (every MetricsEveryNTicks).
type MetricsSample struct {
	Tick          uint64  `json:"tick"`
	Population    int     `json:"population"`
	Births        uint64  `json:"births"` // since previous sample
	Deaths        uint64  `json:"deaths"` // since previous sample
	AvgEnergy     float64 `json:"avg_energy"`
	MedianEnergy  float64 `json:"median_energy"`
	FoodTotal     float64 `json:"food_total"`
	FoodEaten     float64 `json:"food_eaten"` // since previous sample
	AvgSpeed      float64 `json:"avg_speed"`
	AvgVision     float64 `json:"avg_vision"`
	AvgMetabolism float64 `json:"avg_metabolism"`
	AvgEfficiency float64 `json:"avg_efficiency"`
	SpeciesCount  int     `json:"species_count"`
}

// speciesAlive counts distinct species labels among living organisms.
// Counting is order-independent, so it stays deterministic.
func (w *World) speciesAlive() int { return w.SpeciesCount() }

func (w *World) sampleMetrics() {
	s := MetricsSample{
		Tick:       w.Tick,
		Population: len(w.Organisms),
		Births:     w.intervalBirths,
		Deaths:     w.intervalDeaths,
		FoodEaten:  w.intervalEaten,
	}
	if len(w.Organisms) > 0 {
		energies := make([]float64, len(w.Organisms))
		for i, o := range w.Organisms {
			energies[i] = o.Energy
			s.AvgEnergy += o.Energy
			s.AvgSpeed += o.Genome.Speed
			s.AvgVision += o.Genome.Vision
			s.AvgMetabolism += o.Genome.Metabolism
			s.AvgEfficiency += o.Genome.Efficiency
		}
		n := float64(len(w.Organisms))
		s.AvgEnergy /= n
		s.AvgSpeed /= n
		s.AvgVision /= n
		s.AvgMetabolism /= n
		s.AvgEfficiency /= n
		sort.Float64s(energies)
		mid := len(energies) / 2
		if len(energies)%2 == 1 {
			s.MedianEnergy = energies[mid]
		} else {
			s.MedianEnergy = (energies[mid-1] + energies[mid]) / 2
		}
	}
	for _, f := range w.Food {
		s.FoodTotal += f.Amount
	}
	if len(w.metrics) >= maxMetricsSamples {
		drop := maxMetricsSamples / 4
		if drop < 1 {
			drop = 1
		}
		copy(w.metrics, w.metrics[drop:])
		w.metrics = w.metrics[:len(w.metrics)-drop]
	}
	s.SpeciesCount = w.speciesAlive()
	w.metrics = append(w.metrics, s)
	w.intervalBirths, w.intervalDeaths, w.intervalEaten = 0, 0, 0
}

// Metrics returns a copy of all samples (oldest first).
func (w *World) Metrics() []MetricsSample {
	out := make([]MetricsSample, len(w.metrics))
	copy(out, w.metrics)
	return out
}

// CurrentMetrics computes a fresh sample without mutating interval counters.
func (w *World) CurrentMetrics() MetricsSample {
	s := MetricsSample{Tick: w.Tick, Population: len(w.Organisms),
		Births: w.intervalBirths, Deaths: w.intervalDeaths, FoodEaten: w.intervalEaten}
	if len(w.Organisms) > 0 {
		energies := make([]float64, len(w.Organisms))
		for i, o := range w.Organisms {
			energies[i] = o.Energy
			s.AvgEnergy += o.Energy
			s.AvgSpeed += o.Genome.Speed
			s.AvgVision += o.Genome.Vision
			s.AvgMetabolism += o.Genome.Metabolism
			s.AvgEfficiency += o.Genome.Efficiency
		}
		n := float64(len(w.Organisms))
		s.AvgEnergy /= n
		s.AvgSpeed /= n
		s.AvgVision /= n
		s.AvgMetabolism /= n
		s.AvgEfficiency /= n
		sort.Float64s(energies)
		mid := len(energies) / 2
		if len(energies)%2 == 1 {
			s.MedianEnergy = energies[mid]
		} else {
			s.MedianEnergy = (energies[mid-1] + energies[mid]) / 2
		}
	}
	for _, f := range w.Food {
		s.FoodTotal += f.Amount
	}
	s.SpeciesCount = w.speciesAlive()
	return s
}
