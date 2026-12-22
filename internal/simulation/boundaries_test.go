package simulation

import (
	"math"
	"testing"
)

// Boundary matrix for reproduction: the rules use >= for both the energy
// threshold and minimum age, checked after metabolism, before ageing.

func noFoodWorld(t *testing.T, cfg WorldConfig) *World {
	t.Helper()
	w := singleOrganismWorld(t, cfg)
	f := w.Food[0]
	f.X, f.Y = 0, 0
	w.Organisms[0].X, w.Organisms[0].Y = 400, 300 // far outside vision
	return w
}

// tickCost is the exact cost expression the engine charges for one tick of
// unobstructed wandering (baseline + movement).
func tickCost(o *Organism, cfg WorldConfig) float64 {
	moveCost := o.Genome.Speed * cfg.MovementCostFactor * o.Genome.Metabolism * 10
	return o.Genome.Metabolism + moveCost
}

func TestReproductionEnergyThresholdBoundary(t *testing.T) {
	cfg := testConfig()
	// Clearly above: energy after costs stays over the threshold.
	w := noFoodWorld(t, cfg)
	o := w.Organisms[0]
	o.Age = cfg.MinReproAge + 50
	o.Energy = o.Genome.ReproductionThreshold + tickCost(o, cfg) + 0.5
	w.TickOnce()
	if w.Population() != 2 {
		t.Fatalf("above-threshold organism must reproduce, pop=%d", w.Population())
	}

	// Clearly below: energy after costs lands under the threshold.
	w = noFoodWorld(t, cfg)
	o = w.Organisms[0]
	o.Age = cfg.MinReproAge + 50
	o.Energy = o.Genome.ReproductionThreshold + tickCost(o, cfg) - 0.5
	w.TickOnce()
	if w.Population() != 1 {
		t.Fatalf("below-threshold organism must not reproduce, pop=%d", w.Population())
	}
}

func TestReproductionMinAgeBoundary(t *testing.T) {
	cfg := testConfig()
	// Age is checked before ageing: at MinReproAge-1 no birth this tick…
	w := noFoodWorld(t, cfg)
	o := w.Organisms[0]
	o.Age = cfg.MinReproAge - 1
	o.Energy = o.Genome.ReproductionThreshold + tickCost(o, cfg) + 0.5
	w.TickOnce()
	if w.Population() != 1 {
		t.Fatalf("below min age must not reproduce, pop=%d", w.Population())
	}
	// …and one tick later (age == MinReproAge) it does.
	w.TickOnce()
	if w.Population() != 2 {
		t.Fatalf("at min age must reproduce, pop=%d", w.Population())
	}
}

func TestEatPartialPatch(t *testing.T) {
	cfg := testConfig()
	w := singleOrganismWorld(t, cfg)
	o := w.Organisms[0]
	f := w.Food[0]
	f.Amount = 1.0 // less than EatPerTick (2.0)
	f.Capacity = 50
	o.X, o.Y = f.X, f.Y
	o.Energy = 40
	w.TickOnce()
	if f.Amount != 0 {
		t.Fatalf("patch should be fully consumed, amount=%v", f.Amount)
	}
	// gain = 1.0 eaten × efficiency 1.0; cost = baseline only (no movement
	// needed: distance 0). Regrowth is added first, so the eaten amount is
	// min(EatPerTick, 1.0 + regrowth) = 1.2 → clamped by patch? Patch had
	// 1.0 + 0.2 regrowth = 1.2 available, EatPerTick 2.0 → eats 1.2.
	want := 40 + 1.2*o.Genome.Efficiency - o.Genome.Metabolism
	if math.Abs(o.Energy-want) > 1e-9 {
		t.Fatalf("energy=%v want %v", o.Energy, want)
	}
}

func TestReproductionStopsExactlyAtCap(t *testing.T) {
	cfg := testConfig()
	cfg.InitialOrganisms = 1
	cfg.MaxOrganisms = 2
	cfg.FoodPatches = 1
	w := mustWorld(t, 7, cfg)
	o := w.Organisms[0]
	f := w.Food[0]
	o.X, o.Y = 400, 300
	f.X, f.Y = 0, 0
	o.Age = 500
	o.Energy = 95
	w.TickOnce() // 1 → 2
	if w.Population() != 2 {
		t.Fatalf("expected cap to be reached, pop=%d", w.Population())
	}
	for _, s := range w.Organisms {
		s.Energy = 95
		s.Age = 500
	}
	w.TickOnce() // must stay at cap, never 3
	if w.Population() != 2 {
		t.Fatalf("population exceeded cap, pop=%d", w.Population())
	}
}
