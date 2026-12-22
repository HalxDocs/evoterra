package simulation

import "testing"

// TestSoakInvariants runs a long simulation and checks the core invariants
// periodically. Skipped with -short so the normal suite stays quick.
func TestSoakInvariants(t *testing.T) {
	if testing.Short() {
		t.Skip("soak test")
	}
	cfg := DefaultWorldConfig()
	cfg.MetricsEveryNTicks = 10
	w := mustWorld(t, 2026, cfg)

	for tick := 0; tick < 5000; tick++ {
		w.TickOnce()
		if tick%250 != 0 {
			continue
		}
		if n := w.Population(); n > cfg.MaxOrganisms {
			t.Fatalf("tick %d: population %d exceeds cap", w.Tick, n)
		}
		for _, o := range w.Organisms {
			if o.X < 0 || o.X > cfg.Width || o.Y < 0 || o.Y > cfg.Height {
				t.Fatalf("tick %d: organism %d escaped bounds", w.Tick, o.ID)
			}
			if o.Energy <= 0 || o.Energy > cfg.EnergyCapacity {
				t.Fatalf("tick %d: organism %d energy %v out of range", w.Tick, o.ID, o.Energy)
			}
			if err := o.Genome.Validate(); err != nil {
				t.Fatalf("tick %d: organism %d genome: %v", w.Tick, o.ID, err)
			}
		}
		if n := len(w.Metrics()); n > maxMetricsSamples {
			t.Fatalf("tick %d: metrics history unbounded: %d", w.Tick, n)
		}
		if n := len(w.Species()); n > MaxSpecies {
			t.Fatalf("tick %d: species registry unbounded: %d", w.Tick, n)
		}
		if n := len(w.Events()); n > MaxEvents {
			t.Fatalf("tick %d: event log unbounded: %d", w.Tick, n)
		}
	}
	if w.Tick != 5000 {
		t.Fatalf("tick counter drifted: %d", w.Tick)
	}
}
