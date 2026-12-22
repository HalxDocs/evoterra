package simulation

import (
	"math"
	"testing"
)

// Matrix tests: edge-case inputs that must behave deterministically.

func TestRNGZeroAndNegativeSeeds(t *testing.T) {
	for _, seed := range []int64{0, -1, -481029, math.MinInt64, math.MaxInt64} {
		a, b := NewRNG(seed), NewRNG(seed)
		for i := 0; i < 100; i++ {
			if a.Uint32() != b.Uint32() {
				t.Fatalf("seed %d not deterministic at draw %d", seed, i)
			}
		}
	}
	// Zero and one must not collide.
	z, o := NewRNG(0), NewRNG(1)
	same := true
	for i := 0; i < 16; i++ {
		if z.Uint32() != o.Uint32() {
			same = false
		}
	}
	if same {
		t.Fatal("seed 0 and 1 produced identical prefixes")
	}
}

func TestHashSensitiveToEveryComponent(t *testing.T) {
	base := mustWorld(t, 123, DefaultWorldConfig())
	baseHash := base.Hash()

	if mustWorld(t, 124, DefaultWorldConfig()).Hash() == baseHash {
		t.Error("seed must affect hash")
	}

	cases := map[string]func(w *World){
		"tick":           func(w *World) { w.Tick++ },
		"organism x":     func(w *World) { w.Organisms[0].X += 0.5 },
		"organism y":     func(w *World) { w.Organisms[0].Y += 0.5 },
		"heading":        func(w *World) { w.Organisms[0].Heading += 0.1 },
		"energy":         func(w *World) { w.Organisms[0].Energy -= 1 },
		"age":            func(w *World) { w.Organisms[0].Age++ },
		"generation":     func(w *World) { w.Organisms[0].Generation++ },
		"parent":         func(w *World) { w.Organisms[0].ParentID = 99 },
		"genome speed":   func(w *World) { w.Organisms[0].Genome.Speed += 0.01 },
		"genome vision":  func(w *World) { w.Organisms[0].Genome.Vision += 0.01 },
		"genome max age": func(w *World) { w.Organisms[0].Genome.MaxAge++ },
		"food amount":    func(w *World) { w.Food[0].Amount -= 1 },
		"food x":         func(w *World) { w.Food[0].X += 1 },
		"food id":        func(w *World) { w.Food[0].ID += 1000 },
		"births":         func(w *World) { w.birthsTotal++ },
		"deaths":         func(w *World) { w.deathsTotal++ },
		"food eaten":     func(w *World) { w.foodEatenTotal++ },
		"rng state":      func(w *World) { w.RNG.Uint32() },
	}
	for name, mutate := range cases {
		w := mustWorld(t, 123, DefaultWorldConfig())
		mutate(w)
		if w.Hash() == baseHash {
			t.Errorf("%s change must alter the hash", name)
		}
	}
}

func TestHashStableAcrossRecomputation(t *testing.T) {
	w := mustWorld(t, 5, DefaultWorldConfig())
	if a, b := w.Hash(), w.Hash(); a != b {
		t.Fatalf("hash must be pure: %x vs %x", a, b)
	}
}

func TestMetricsAverageTraitsExact(t *testing.T) {
	cfg := DefaultWorldConfig()
	cfg.InitialOrganisms = 2
	w := mustWorld(t, 1, cfg)
	g1 := DefaultGenome()
	g1.Speed, g1.Vision = 0.4, 4
	g2 := DefaultGenome()
	g2.Speed, g2.Vision = 0.8, 8
	w.Organisms[0].Genome = g1
	w.Organisms[1].Genome = g2
	m := w.CurrentMetrics()
	if diff := m.AvgSpeed - 0.6; diff > 1e-12 || diff < -1e-12 {
		t.Fatalf("avg speed = %v, want 0.6", m.AvgSpeed)
	}
	if m.AvgVision != 6 {
		t.Fatalf("avg vision = %v, want 6", m.AvgVision)
	}
}

func TestMutationFromEveryCornerStaysValid(t *testing.T) {
	corners := []Genome{
		{Speed: SpeedMin, Vision: VisionMin, Metabolism: MetabolismMin, Efficiency: EfficiencyMin,
			ReproductionThreshold: ReproductionThresholdMin, MaxAge: MaxAgeMin, MutationRate: MutationRateMax},
		{Speed: SpeedMax, Vision: VisionMax, Metabolism: MetabolismMax, Efficiency: EfficiencyMax,
			ReproductionThreshold: ReproductionThresholdMax, MaxAge: MaxAgeMax, MutationRate: MutationRateMax},
	}
	rng := NewRNG(88)
	for ci, parent := range corners {
		for i := 0; i < 2000; i++ {
			child := parent.Mutate(rng)
			if err := child.Validate(); err != nil {
				t.Fatalf("corner %d mutation %d invalid: %v (%+v)", ci, i, err, child)
			}
		}
	}
}
