package simulation

import (
	"fmt"
	"math"
)

// EngineVersion identifies the ruleset. A run is reproducible only within
// the same engine version: seed + config + EngineVersion.
const EngineVersion = "evoterra-engine/1"

// Genome is the versioned, serialisable set of heritable traits (v1).
type Genome struct {
	Speed                 float64 `json:"speed"`
	Vision                float64 `json:"vision"`
	Metabolism            float64 `json:"metabolism"`
	Efficiency            float64 `json:"efficiency"`
	ReproductionThreshold float64 `json:"reproduction_threshold"`
	MaxAge                uint32  `json:"max_age"`
	MutationRate          float64 `json:"mutation_rate"`
}

// Allowed trait ranges (blueprint §4). Mutated traits are clamped to these.
const (
	SpeedMin, SpeedMax                                 = 0.2, 1.5
	VisionMin, VisionMax                               = 2.0, 15.0
	MetabolismMin, MetabolismMax                       = 0.05, 0.5
	EfficiencyMin, EfficiencyMax                       = 0.5, 2.0
	ReproductionThresholdMin, ReproductionThresholdMax = 40.0, 100.0
	MaxAgeMin, MaxAgeMax                               = 200, 2000
	MutationRateMin, MutationRateMax                   = 0.0, 0.25
)

// DefaultGenome returns the blueprint starting genome.
func DefaultGenome() Genome {
	return Genome{
		Speed:                 0.7,
		Vision:                7.0,
		Metabolism:            0.15,
		Efficiency:            1.0,
		ReproductionThreshold: 65,
		MaxAge:                900,
		MutationRate:          0.08,
	}
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampAge(v int64) uint32 {
	if v < MaxAgeMin {
		return MaxAgeMin
	}
	if v > MaxAgeMax {
		return MaxAgeMax
	}
	return uint32(v)
}

// Clamp returns a copy with every trait inside its allowed range.
func (g Genome) Clamp() Genome {
	return Genome{
		Speed:                 clamp(g.Speed, SpeedMin, SpeedMax),
		Vision:                clamp(g.Vision, VisionMin, VisionMax),
		Metabolism:            clamp(g.Metabolism, MetabolismMin, MetabolismMax),
		Efficiency:            clamp(g.Efficiency, EfficiencyMin, EfficiencyMax),
		ReproductionThreshold: clamp(g.ReproductionThreshold, ReproductionThresholdMin, ReproductionThresholdMax),
		MaxAge:                clampAge(int64(g.MaxAge)),
		MutationRate:          clamp(g.MutationRate, MutationRateMin, MutationRateMax),
	}
}

// Validate reports the first trait outside its allowed range.
func (g Genome) Validate() error {
	check := func(name string, v, lo, hi float64) error {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < lo || v > hi {
			return fmt.Errorf("genome.%s=%v outside [%v,%v]", name, v, lo, hi)
		}
		return nil
	}
	for _, e := range []error{
		check("speed", g.Speed, SpeedMin, SpeedMax),
		check("vision", g.Vision, VisionMin, VisionMax),
		check("metabolism", g.Metabolism, MetabolismMin, MetabolismMax),
		check("efficiency", g.Efficiency, EfficiencyMin, EfficiencyMax),
		check("reproduction_threshold", g.ReproductionThreshold, ReproductionThresholdMin, ReproductionThresholdMax),
		check("mutation_rate", g.MutationRate, MutationRateMin, MutationRateMax),
	} {
		if e != nil {
			return e
		}
	}
	if g.MaxAge < MaxAgeMin || g.MaxAge > MaxAgeMax {
		return fmt.Errorf("genome.max_age=%d outside [%d,%d]", g.MaxAge, MaxAgeMin, MaxAgeMax)
	}
	return nil
}

// Mutate returns an inherited copy of g with small random perturbations.
// Each trait mutates with probability g.MutationRate (the parent's rate),
// by up to ±10% of its allowed range width, then everything is clamped.
// Draw order is fixed (speed, vision, metabolism, efficiency, threshold,
// max_age, mutation_rate), which keeps replays identical.
func (g Genome) Mutate(rng *RNG) Genome {
	out, _ := g.MutateWithChanges(rng)
	return out
}

// MutateWithChanges is Mutate plus the names of the traits that actually
// changed, so birth events can explain what was inherited differently.
// It consumes exactly the same random draws as Mutate (the names are
// collected from the already-computed values).
func (g Genome) MutateWithChanges(rng *RNG) (Genome, []string) {
	out := g
	changes := make([]string, 0, 4)
	perturb := func(name string, v, lo, hi float64) float64 {
		if !rng.Chance(g.MutationRate) {
			return v
		}
		nv := v + rng.Range(-0.10, 0.10)*(hi-lo)
		if nv != v {
			changes = append(changes, name)
		}
		return nv
	}
	out.Speed = perturb("speed", g.Speed, SpeedMin, SpeedMax)
	out.Vision = perturb("vision", g.Vision, VisionMin, VisionMax)
	out.Metabolism = perturb("metabolism", g.Metabolism, MetabolismMin, MetabolismMax)
	out.Efficiency = perturb("efficiency", g.Efficiency, EfficiencyMin, EfficiencyMax)
	out.ReproductionThreshold = perturb("reproduction_threshold", g.ReproductionThreshold, ReproductionThresholdMin, ReproductionThresholdMax)
	if rng.Chance(g.MutationRate) {
		delta := rng.Range(-0.10, 0.10) * float64(MaxAgeMax-MaxAgeMin)
		out.MaxAge = clampAge(int64(float64(g.MaxAge) + delta))
		if out.MaxAge != g.MaxAge {
			changes = append(changes, "max_age")
		}
	}
	out.MutationRate = perturb("mutation_rate", g.MutationRate, MutationRateMin, MutationRateMax)
	return out.Clamp(), changes
}

// Distance is a simple normalised genetic distance in [0, ~1]: mean absolute
// trait difference divided by each trait's range width. Used only for basic
// species labelling/inspection, never for behaviour.
func (g Genome) Distance(o Genome) float64 {
	norm := func(a, b, lo, hi float64) float64 {
		return math.Abs(a-b) / (hi - lo)
	}
	sum := norm(g.Speed, o.Speed, SpeedMin, SpeedMax) +
		norm(g.Vision, o.Vision, VisionMin, VisionMax) +
		norm(g.Metabolism, o.Metabolism, MetabolismMin, MetabolismMax) +
		norm(g.Efficiency, o.Efficiency, EfficiencyMin, EfficiencyMax) +
		norm(g.ReproductionThreshold, o.ReproductionThreshold, ReproductionThresholdMin, ReproductionThresholdMax) +
		math.Abs(float64(g.MaxAge)-float64(o.MaxAge))/float64(MaxAgeMax-MaxAgeMin) +
		norm(g.MutationRate, o.MutationRate, MutationRateMin, MutationRateMax)
	return sum / 7
}
