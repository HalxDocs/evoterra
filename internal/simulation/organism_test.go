package simulation

import "testing"

func TestFoodPatchEatNeverNegative(t *testing.T) {
	f := &FoodPatch{Amount: 3, Capacity: 10}
	if got := f.Eat(5); got != 3 {
		t.Fatalf("Eat(5) from 3 should take 3, got %v", got)
	}
	if f.Amount != 0 {
		t.Fatalf("amount should be 0, got %v", f.Amount)
	}
}

func TestFoodPatchRegrowCapsAtCapacity(t *testing.T) {
	f := &FoodPatch{Amount: 9, Capacity: 10}
	if added := f.Regrow(5); added != 1 || f.Amount != 10 {
		t.Fatalf("regrow must cap at capacity: added=%v amount=%v", added, f.Amount)
	}
	if added := f.Regrow(5); added != 0 {
		t.Fatalf("full patch must not regrow, added %v", added)
	}
}

func TestOrganismHealthDerivedBounds(t *testing.T) {
	o := &Organism{Alive: true, Energy: 50, Genome: DefaultGenome()}
	if h := o.Health(100); h < 0 || h > 100 {
		t.Fatalf("health out of bounds: %v", h)
	}
	o.Alive = false
	if h := o.Health(100); h != 0 {
		t.Fatalf("dead organism health must be 0, got %v", h)
	}
}
