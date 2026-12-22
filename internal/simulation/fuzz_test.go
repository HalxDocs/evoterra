package simulation

import (
	"math"
	"testing"
)

// FuzzWorldTickInvariants: whatever seed or (clamped-into-range) config the
// fuzzer produces, ticking must never panic and every living organism must
// stay inside the world with a valid genome and sane energy.
// Run: go test -fuzz FuzzWorldTickInvariants ./internal/simulation
func FuzzWorldTickInvariants(f *testing.F) {
	f.Add(int64(1), 800.0, 600.0, 100, 120, 0.2)
	f.Add(int64(-5), 100.0, 100.0, 0, 1, 0.0)
	f.Add(int64(99), 4000.0, 4000.0, 2000, 2000, 100.0)
	f.Add(int64(0), math.NaN(), math.Inf(-1), -3, -3, math.NaN())

	clampF := func(v, lo, hi float64) float64 {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return lo
		}
		return math.Max(lo, math.Min(hi, v))
	}
	clampI := func(v, lo, hi int) int {
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}

	f.Fuzz(func(t *testing.T, seed int64, width, height float64, initial, patches int, regrowth float64) {
		cfg := DefaultWorldConfig()
		cfg.Width = clampF(width, MinWorldWidth, MaxWorldWidth)
		cfg.Height = clampF(height, MinWorldHeight, MaxWorldHeight)
		cfg.InitialOrganisms = clampI(initial, 0, MaxInitialOrganisms)
		cfg.FoodPatches = clampI(patches, MinFoodPatches, MaxFoodPatches)
		cfg.FoodRegrowthPerTick = clampF(regrowth, 0, 100)
		cfg.MetricsEveryNTicks = 5

		w, err := NewWorld(seed, cfg)
		if err != nil {
			t.Fatalf("clamped config must be valid: %v (%+v)", err, cfg)
		}
		for i := 0; i < 40; i++ {
			w.TickOnce()
		}
		if n := w.Population(); n > cfg.MaxOrganisms {
			t.Fatalf("population %d exceeds cap %d", n, cfg.MaxOrganisms)
		}
		for _, o := range w.Organisms {
			if o.X < 0 || o.X > cfg.Width || o.Y < 0 || o.Y > cfg.Height {
				t.Fatalf("organism %d escaped bounds (%v,%v)", o.ID, o.X, o.Y)
			}
			if o.Energy <= 0 || o.Energy > cfg.EnergyCapacity {
				t.Fatalf("organism %d energy %v outside (0,%v]", o.ID, o.Energy, cfg.EnergyCapacity)
			}
			if err := o.Genome.Validate(); err != nil {
				t.Fatalf("organism %d genome invalid: %v", o.ID, err)
			}
		}
		for _, fp := range w.Food {
			if fp.Amount < 0 || fp.Amount > fp.Capacity {
				t.Fatalf("food %d amount %v outside [0,%v]", fp.ID, fp.Amount, fp.Capacity)
			}
		}
	})
}
