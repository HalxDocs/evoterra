package simulation

import (
	"math"
	"testing"
)

func TestDefaultGenomeValidAndClamped(t *testing.T) {
	g := DefaultGenome()
	if err := g.Validate(); err != nil {
		t.Fatalf("default genome invalid: %v", err)
	}
	if g.Clamp() != g {
		t.Fatal("default genome must be fixed-point under Clamp")
	}
}

func TestGenomeClampPullsOutOfRangeTraitsIn(t *testing.T) {
	g := Genome{Speed: 99, Vision: -3, Metabolism: math.NaN(), Efficiency: 0,
		ReproductionThreshold: 1000, MaxAge: 5, MutationRate: 9}.Clamp()
	if err := g.Validate(); err != nil {
		t.Fatalf("clamped genome invalid: %v (%+v)", err, g)
	}
	if g.Speed != SpeedMax || g.Vision != VisionMin || g.Metabolism != MetabolismMin {
		t.Fatalf("unexpected clamp result: %+v", g)
	}
}

func TestGenomeValidateRejectsEachTrait(t *testing.T) {
	cases := []Genome{
		{Speed: 0.1},
		{Speed: 0.7, Vision: 99},
		{Speed: 0.7, Vision: 7, Metabolism: 0.01},
		{Speed: 0.7, Vision: 7, Metabolism: 0.15, Efficiency: 3},
		{Speed: 0.7, Vision: 7, Metabolism: 0.15, Efficiency: 1, ReproductionThreshold: 10},
		{Speed: 0.7, Vision: 7, Metabolism: 0.15, Efficiency: 1, ReproductionThreshold: 65, MaxAge: 50},
		{Speed: 0.7, Vision: 7, Metabolism: 0.15, Efficiency: 1, ReproductionThreshold: 65, MaxAge: 900, MutationRate: 0.5},
	}
	for i, g := range cases {
		if err := g.Validate(); err == nil {
			t.Fatalf("case %d: expected validation error for %+v", i, g)
		}
	}
}

func TestMutationNeverLeavesAllowedRanges(t *testing.T) {
	parent := DefaultGenome()
	parent.MutationRate = MutationRateMax // mutate as often as allowed
	rng := NewRNG(1234)
	for i := 0; i < 5000; i++ {
		child := parent.Mutate(rng)
		if err := child.Validate(); err != nil {
			t.Fatalf("mutation %d left range: %v (%+v)", i, err, child)
		}
	}
}

func TestMutationZeroRateIsExactCopy(t *testing.T) {
	parent := DefaultGenome()
	parent.MutationRate = 0
	if child := parent.Mutate(NewRNG(5)); child != parent {
		t.Fatalf("zero mutation rate must copy exactly: %+v vs %+v", child, parent)
	}
}

func TestMutationIsDeterministicForSeed(t *testing.T) {
	p := DefaultGenome()
	a := p.Mutate(NewRNG(77))
	b := p.Mutate(NewRNG(77))
	if a != b {
		t.Fatalf("same seed must mutate identically: %+v vs %+v", a, b)
	}
}

func TestGenomeDistanceProperties(t *testing.T) {
	g := DefaultGenome()
	if d := g.Distance(g); d != 0 {
		t.Fatalf("self distance must be 0, got %v", d)
	}
	other := g
	other.Speed = SpeedMax
	if d := g.Distance(other); d <= 0 || d >= 1 {
		t.Fatalf("distance to diverged genome should be in (0,1), got %v", d)
	}
	if g.Distance(other) != other.Distance(g) {
		t.Fatal("distance must be symmetric")
	}
}
