package simulation

import "testing"

// predatorConfig builds a tiny controlled world: prey and predator counts
// are explicit so each test isolates one rule.
func predatorConfig(carnivores int) WorldConfig {
	cfg := DefaultWorldConfig()
	cfg.InitialOrganisms = 1
	cfg.Carnivores = carnivores
	cfg.FoodPatches = 1
	cfg.FoodRegrowthPerTick = 0
	return cfg
}

func TestCarnivoreFoundersSpawnWithDiet(t *testing.T) {
	w := mustWorld(t, 1, predatorConfig(3))
	if w.Population() != 4 {
		t.Fatalf("population = %d, want 1 herbivore + 3 carnivores", w.Population())
	}
	carn, herb := 0, 0
	for _, o := range w.Organisms {
		switch o.Diet {
		case DietCarnivore:
			carn++
		case DietHerbivore:
			herb++
		default:
			t.Fatalf("unexpected diet %q", o.Diet)
		}
	}
	if carn != 3 || herb != 1 {
		t.Fatalf("carnivores=%d herbivores=%d", carn, herb)
	}
	m := w.CurrentMetrics()
	if m.Carnivores != 3 || m.Herbivores != 1 {
		t.Fatalf("metrics diet counts wrong: %+v", m)
	}
}

func TestCarnivoreKillsAdjacentPrey(t *testing.T) {
	w := mustWorld(t, 7, predatorConfig(1))
	var prey, predator *Organism
	for _, o := range w.Organisms {
		if o.Diet == DietCarnivore {
			predator = o
		} else {
			prey = o
		}
	}
	f := w.Food[0]
	f.X, f.Y = 0, 0 // keep the herbivore away from food
	prey.X, prey.Y = 100, 100
	prey.Energy = 40
	predator.X, predator.Y = 100.5, 100
	predator.Energy = 30
	predator.Age = 0

	w.TickOnce()

	if w.Population() != 1 {
		t.Fatalf("prey should be dead, population = %d", w.Population())
	}
	if predator.Energy <= 30 {
		t.Fatalf("predator must gain energy from the kill, got %v", predator.Energy)
	}
	if predator.LastAction != "kill" {
		t.Fatalf("last action = %q, want kill", predator.LastAction)
	}
	found := false
	for _, e := range w.Events() {
		if e.Type == EventDied && e.EntityID == prey.ID {
			if e.Cause != CausePredation {
				t.Fatalf("death cause = %q, want predation", e.Cause)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("expected a predation death event")
	}
}

func TestPredationNeverCreatesEnergy(t *testing.T) {
	w := mustWorld(t, 7, predatorConfig(1))
	var prey, predator *Organism
	for _, o := range w.Organisms {
		if o.Diet == DietCarnivore {
			predator = o
		} else {
			prey = o
		}
	}
	f := w.Food[0]
	f.X, f.Y = 0, 0
	prey.X, prey.Y = 100, 100
	prey.Energy = 40
	predator.X, predator.Y = 100.5, 100
	predator.Energy = 20
	predator.Genome.Efficiency = EfficiencyMax // capped at 1 for predation
	w.TickOnce()
	// Gain cannot exceed the prey's stored energy (minus nothing else).
	if gain := predator.Energy - 20; gain > 40+1e-9 {
		t.Fatalf("predator gained %v > prey energy 40", gain)
	}
}

func TestTwoPredatorsKillOnePreyOnce(t *testing.T) {
	w := mustWorld(t, 3, predatorConfig(2))
	var prey *Organism
	predators := make([]*Organism, 0, 2)
	for _, o := range w.Organisms {
		if o.Diet == DietCarnivore {
			predators = append(predators, o)
		} else {
			prey = o
		}
	}
	f := w.Food[0]
	f.X, f.Y = 0, 0
	prey.X, prey.Y = 200, 200
	prey.Energy = 35
	predators[0].X, predators[0].Y = 200.4, 200
	predators[1].X, predators[1].Y = 200, 200.4
	for _, p := range predators {
		p.Energy = 25
	}
	w.TickOnce()
	predationDeaths := 0
	for _, e := range w.Events() {
		if e.Type == EventDied && e.Cause == CausePredation {
			predationDeaths++
		}
	}
	if predationDeaths != 1 {
		t.Fatalf("one prey must die exactly once, got %d predation deaths", predationDeaths)
	}
	gains := 0
	for _, p := range predators {
		if p.Energy > 25 {
			gains++
		}
	}
	if gains != 1 {
		t.Fatalf("exactly one predator must gain the energy, got %d", gains)
	}
}

func TestKilledPreyDoesNotAct(t *testing.T) {
	w := mustWorld(t, 9, predatorConfig(1))
	var prey, predator *Organism
	for _, o := range w.Organisms {
		if o.Diet == DietCarnivore {
			predator = o
		} else {
			prey = o
		}
	}
	// Slice order is acting order (founders are appended herbivores first),
	// so put the predator in front: it kills before the prey's turn.
	w.Organisms = []*Organism{predator, prey}
	f := w.Food[0]
	f.X, f.Y = 0, 0
	prey.X, prey.Y = 150, 150
	prey.Energy = 99
	prey.Age = 200
	predator.X, predator.Y = 150.3, 150
	predator.Energy = 20
	w.TickOnce()
	if w.Population() != 1 {
		t.Fatalf("killed prey must not reproduce; population = %d", w.Population())
	}
	for _, e := range w.Events() {
		if e.Type == EventBorn && e.ParentID == prey.ID {
			t.Fatal("a killed prey produced offspring")
		}
	}
}

func TestDietInheritedOnReproduction(t *testing.T) {
	w := mustWorld(t, 4, predatorConfig(1))
	var predator *Organism
	for _, o := range w.Organisms {
		if o.Diet == DietCarnivore {
			predator = o
		}
	}
	f := w.Food[0]
	f.X, f.Y = 0, 0
	predator.Energy = 95
	predator.Age = 200
	w.TickOnce()
	var child *Organism
	for _, o := range w.Organisms {
		if o.ParentID == predator.ID {
			child = o
		}
	}
	if child == nil {
		t.Fatal("predator should have reproduced")
	}
	if child.Diet != DietCarnivore {
		t.Fatalf("child diet = %q, want inherited carnivore", child.Diet)
	}
}

func TestSnapshotPreservesDietAndContinuation(t *testing.T) {
	cfg := predatorConfig(4)
	w := mustWorld(t, 11, cfg)
	for i := 0; i < 30; i++ {
		w.TickOnce()
	}
	data, err := w.MarshalSnapshot()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	restored, err := UnmarshalSnapshot(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	carn := func(world *World) int {
		n := 0
		for _, o := range world.Organisms {
			if o.Diet == DietCarnivore {
				n++
			}
		}
		return n
	}
	if carn(restored) != carn(w) {
		t.Fatalf("diet lost: %d vs %d", carn(restored), carn(w))
	}
	for i := 0; i < 20; i++ {
		w.TickOnce()
		restored.TickOnce()
	}
	if w.Hash() != restored.Hash() {
		t.Fatal("restored predator world diverged")
	}
}

func TestCarnivoreConfigValidation(t *testing.T) {
	cfg := DefaultWorldConfig()
	cfg.Carnivores = MaxCarnivores + 1
	if err := cfg.Validate(); err == nil {
		t.Fatal("carnivores above the cap must be rejected")
	}
	cfg = DefaultWorldConfig()
	cfg.Carnivores = -1
	if err := cfg.Validate(); err == nil {
		t.Fatal("negative carnivores must be rejected")
	}
	cfg = DefaultWorldConfig()
	cfg.MaxOrganisms = 50
	cfg.InitialOrganisms = 40
	cfg.Carnivores = 20
	if err := cfg.Validate(); err == nil {
		t.Fatal("initial + carnivores above max_organisms must be rejected")
	}
}
