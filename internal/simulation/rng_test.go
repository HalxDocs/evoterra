package simulation

import "testing"

func TestRNGDeterministicSequence(t *testing.T) {
	a, b := NewRNG(481029), NewRNG(481029)
	for i := 0; i < 1000; i++ {
		if a.Uint32() != b.Uint32() {
			t.Fatalf("draw %d diverged for identical seeds", i)
		}
	}
}

func TestRNGDifferentSeedsDiverge(t *testing.T) {
	a, b := NewRNG(1), NewRNG(2)
	same := true
	for i := 0; i < 16; i++ {
		if a.Uint32() != b.Uint32() {
			same = false
		}
	}
	if same {
		t.Fatal("different seeds produced identical prefix")
	}
}

func TestRNGFloat64Bounds(t *testing.T) {
	r := NewRNG(42)
	for i := 0; i < 10000; i++ {
		v := r.Float64()
		if v < 0 || v >= 1 {
			t.Fatalf("Float64 out of [0,1): %v", v)
		}
	}
}

func TestRNGRangeAndIntNBounds(t *testing.T) {
	r := NewRNG(7)
	for i := 0; i < 1000; i++ {
		if v := r.Range(2, 5); v < 2 || v >= 5 {
			t.Fatalf("Range out of bounds: %v", v)
		}
		if v := r.IntN(6); v < 0 || v >= 6 {
			t.Fatalf("IntN out of bounds: %v", v)
		}
	}
}

func TestRNGStateRestoreReplaysStream(t *testing.T) {
	r := NewRNG(99)
	for i := 0; i < 10; i++ {
		r.Uint32()
	}
	state := r.State()
	want := make([]uint32, 5)
	for i := range want {
		want[i] = r.Uint32()
	}
	r.SetState(state)
	for i, w := range want {
		if got := r.Uint32(); got != w {
			t.Fatalf("replay draw %d: got %d want %d", i, got, w)
		}
	}
}

func TestRNGChanceExtremesStillConsumeOneDraw(t *testing.T) {
	always, never := NewRNG(3), NewRNG(3)
	for i := 0; i < 100; i++ {
		if !always.Chance(1) {
			t.Fatal("Chance(1) must be true")
		}
		if never.Chance(0) {
			t.Fatal("Chance(0) must be false")
		}
	}
	// Both consumed exactly one draw per call => streams stay in lock-step.
	if always.Uint32() != never.Uint32() {
		t.Fatal("Chance must consume exactly one draw regardless of p")
	}
}
