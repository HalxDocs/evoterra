package simulation

import "testing"

// Regression suite: invariants that must hold for every seed and every
// configuration, plus a golden hash that catches accidental rule changes.

func TestGoldenDeterminismHash(t *testing.T) {
	// GOLDEN: seed 481029, default config, 500 ticks.
	// If a rule, draw order or trait default changes intentionally, update
	// this constant in the same commit and note it in the changelog.
	const golden = "f0c86f18c00d8477"
	w := mustWorld(t, 481029, DefaultWorldConfig())
	for i := 0; i < 500; i++ {
		w.TickOnce()
	}
	got := w.Hash()
	if formatHex(got) != golden {
		t.Fatalf("engine output changed: hash %016x, want %s (if intentional, update the golden and CHANGELOG)", got, golden)
	}
}

func formatHex(v uint64) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 16)
	for i := 15; i >= 0; i-- {
		out[i] = digits[v&0xf]
		v >>= 4
	}
	return string(out)
}

// TestPopulationCapInvariant: no seed, preset or tick may exceed the cap.
func TestPopulationCapInvariant(t *testing.T) {
	cfg := DefaultWorldConfig()
	cfg.MaxOrganisms = 25
	cfg.InitialOrganisms = 25
	cfg.FoodPatches = 200
	cfg.FoodRegrowthPerTick = 2
	cfg.MetricsEveryNTicks = 50
	for seed := int64(0); seed < 25; seed++ {
		w := mustWorld(t, seed, cfg)
		for tick := 0; tick < 300; tick++ {
			w.TickOnce()
			if n := w.Population(); n > cfg.MaxOrganisms {
				t.Fatalf("seed %d tick %d: population %d exceeds cap %d", seed, tick, n, cfg.MaxOrganisms)
			}
		}
	}
}

// TestEnergyNeverNegativeOrOverCapacityInvariant: the stored state invariant
// enforced by the death sweep and the eating cap, over many seeds.
func TestEnergyNeverNegativeOrOverCapacityInvariant(t *testing.T) {
	for seed := int64(0); seed < 15; seed++ {
		w := mustWorld(t, seed, DefaultWorldConfig())
		for tick := 0; tick < 150; tick++ {
			w.TickOnce()
			for _, o := range w.Organisms {
				if o.Energy <= 0 || o.Energy > w.Config.EnergyCapacity {
					t.Fatalf("seed %d tick %d org %d energy %v outside (0,%v]",
						seed, tick, o.ID, o.Energy, w.Config.EnergyCapacity)
				}
			}
		}
	}
}

func TestMedianEnergyOddAndEven(t *testing.T) {
	cfg := DefaultWorldConfig()
	cfg.InitialOrganisms = 3
	w := mustWorld(t, 1, cfg)
	w.Organisms[0].Energy, w.Organisms[1].Energy, w.Organisms[2].Energy = 10, 30, 20
	if got := w.CurrentMetrics().MedianEnergy; got != 20 {
		t.Fatalf("odd median = %v, want 20", got)
	}
	cfg.InitialOrganisms = 2
	w2 := mustWorld(t, 1, cfg)
	w2.Organisms[0].Energy, w2.Organisms[1].Energy = 10, 30
	if got := w2.CurrentMetrics().MedianEnergy; got != 20 {
		t.Fatalf("even median = %v, want 20", got)
	}
}

func TestRegrowthAppliesSeasonFactor(t *testing.T) {
	cfg := DefaultWorldConfig()
	cfg.InitialOrganisms = 0
	cfg.FoodPatches = 1
	cfg.SeasonPeriod = 400
	cfg.SeasonMinFactor = 0.1
	w := mustWorld(t, 2, cfg)
	w.Tick = cfg.SeasonPeriod / 2 // deepest famine phase
	factor := w.SeasonFactor()
	patch := w.Food[0]
	patch.Amount = 10
	before := patch.Amount
	w.TickOnce()
	want := before + cfg.FoodRegrowthPerTick*factor
	if diff := patch.Amount - want; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("seasonal regrowth = %v, want %v (factor %v)", patch.Amount, want, factor)
	}
	if factor >= 1 {
		t.Fatalf("mid-season factor should be < 1, got %v", factor)
	}
}

func TestNoSeasonsMeansFactorOne(t *testing.T) {
	w := mustWorld(t, 2, DefaultWorldConfig())
	if f := w.SeasonFactor(); f != 1 {
		t.Fatalf("no seasons must mean factor 1, got %v", f)
	}
}
