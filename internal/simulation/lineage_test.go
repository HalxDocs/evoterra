package simulation

import "testing"

func TestLineageOfWalksAncestors(t *testing.T) {
	cfg := DefaultWorldConfig()
	w := mustWorld(t, 21, cfg)
	// Run until at least one second-generation organism exists.
	var target *Organism
	for tick := 0; tick < 400 && target == nil; tick++ {
		w.TickOnce()
		for _, o := range w.Organisms {
			if o.Generation >= 2 {
				target = o
				break
			}
		}
	}
	if target == nil {
		t.Skip("no second-generation organism emerged in 400 ticks for this seed")
	}
	chain := w.LineageOf(target.ID)
	if len(chain) < 2 {
		t.Fatalf("expected at least the organism and one ancestor, got %d", len(chain))
	}
	if chain[0].ID != target.ID {
		t.Fatalf("chain must start at the organism, got %d", chain[0].ID)
	}
	if chain[0].ParentID != target.ParentID {
		t.Fatalf("first node parent %d != organism parent %d", chain[0].ParentID, target.ParentID)
	}
	for i := 1; i < len(chain); i++ {
		if chain[i].ID != chain[i-1].ParentID {
			t.Fatalf("chain broken at %d: %d follows parent %d", i, chain[i].ID, chain[i-1].ParentID)
		}
	}
}

func TestLineageOfUnknownIsEmpty(t *testing.T) {
	w := mustWorld(t, 1, DefaultWorldConfig())
	if chain := w.LineageOf(999999); len(chain) != 0 {
		t.Fatalf("unknown id must yield no chain, got %+v", chain)
	}
}

func TestLineageIncludesDeathCauseWhenDead(t *testing.T) {
	cfg := DefaultWorldConfig()
	cfg.InitialOrganisms = 1
	cfg.FoodPatches = 1
	w := mustWorld(t, 7, cfg)
	o := w.Organisms[0]
	f := w.Food[0]
	o.X, o.Y = 400, 300
	f.X, f.Y = 0, 0
	o.Energy = 0.01
	w.TickOnce()
	if w.Population() != 0 {
		t.Fatal("organism should have starved")
	}
	chain := w.LineageOf(o.ID)
	if len(chain) != 1 || chain[0].Cause != CauseStarvation {
		t.Fatalf("expected starvation node for %d, got %+v", o.ID, chain)
	}
}
