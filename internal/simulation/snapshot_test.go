package simulation

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSnapshotRejectsOversizeInput(t *testing.T) {
	huge := make([]byte, MaxSnapshotBytes+1)
	if _, err := UnmarshalSnapshot(huge); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("want size rejection, got %v", err)
	}
}

func TestSnapshotRejectsGarbageAndWrongEngine(t *testing.T) {
	if _, err := UnmarshalSnapshot([]byte("not json")); err == nil {
		t.Fatal("garbage must fail to decode")
	}
	w := mustWorld(t, 1, testConfig())
	data, _ := w.MarshalSnapshot()
	var raw map[string]any
	_ = json.Unmarshal(data, &raw)
	raw["engine_version"] = "evoterra-engine/0"
	mutated, _ := json.Marshal(raw)
	if _, err := UnmarshalSnapshot(mutated); err == nil {
		t.Fatal("foreign engine snapshots must be rejected")
	}
}

func TestSnapshotRejectsOutOfBoundsState(t *testing.T) {
	mutate := func(fn func(m map[string]any)) []byte {
		w := mustWorld(t, 1, testConfig())
		data, _ := w.MarshalSnapshot()
		var m map[string]any
		_ = json.Unmarshal(data, &m)
		fn(m)
		out, _ := json.Marshal(m)
		return out
	}
	orgs := func(m map[string]any) []any { return m["organisms"].([]any) }
	first := func(m map[string]any) map[string]any { return orgs(m)[0].(map[string]any) }

	cases := map[string][]byte{
		"position outside world": mutate(func(m map[string]any) { first(m)["x"] = 1e9 }),
		"negative energy":        mutate(func(m map[string]any) { first(m)["energy"] = -5.0 }),
		"energy over capacity":   mutate(func(m map[string]any) { first(m)["energy"] = 1e9 }),
		"invalid genome":         mutate(func(m map[string]any) { first(m)["genome"].(map[string]any)["speed"] = 99.0 }),
		"food over capacity": mutate(func(m map[string]any) {
			f := m["food"].([]any)[0].(map[string]any)
			f["amount"] = 1e6
		}),
	}
	for name, data := range cases {
		if _, err := UnmarshalSnapshot(data); err == nil {
			t.Fatalf("%s: expected rejection", name)
		}
	}
}

// FuzzUnmarshalSnapshot ensures imported snapshots never panic, only
// error-or-restore. Run: go test -fuzz FuzzUnmarshalSnapshot ./internal/simulation
func FuzzUnmarshalSnapshot(f *testing.F) {
	w, _ := NewWorld(1, DefaultWorldConfig())
	data, _ := w.MarshalSnapshot()
	f.Add(data)
	f.Add([]byte("{}"))
	f.Add([]byte("null"))
	f.Fuzz(func(t *testing.T, input []byte) {
		restored, err := UnmarshalSnapshot(input)
		if err == nil && restored == nil {
			t.Fatal("nil world without error")
		}
	})
}

func BenchmarkTick1kOrganisms(b *testing.B) {
	cfg := DefaultWorldConfig()
	cfg.InitialOrganisms = 1000
	cfg.FoodPatches = 400
	w, err := NewWorld(481029, cfg)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.TickOnce()
	}
}

func BenchmarkHash5kOrganisms(b *testing.B) {
	cfg := DefaultWorldConfig()
	cfg.InitialOrganisms = 2000
	cfg.MaxOrganisms = MaxOrganismsCap
	w, _ := NewWorld(7, cfg)
	for i := 0; i < 60; i++ { // let the population fill toward the cap
		w.TickOnce()
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = w.Hash()
	}
}

func BenchmarkSpatialQuery(b *testing.B) {
	w, _ := NewWorld(3, DefaultWorldConfig())
	grid := buildSpatialGrid(w)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = grid.nearestFoodWithin(400, 300, 7)
	}
}

// BenchmarkTick5kOrganisms explores the blueprint's 5,000-organism target
// without promising it: the loop is measured at the hard cap.
func BenchmarkTick5kOrganisms(b *testing.B) {
	cfg := DefaultWorldConfig()
	cfg.InitialOrganisms = 1
	cfg.MaxOrganisms = MaxOrganismsCap
	cfg.FoodPatches = 400
	w, _ := NewWorld(481029, cfg)
	// Fill to the hard cap directly: this benchmark measures the tick loop,
	// not the time it takes natural reproduction to reach the cap.
	seed := w.Organisms[0]
	for len(w.Organisms) < MaxOrganismsCap {
		cp := *seed
		cp.ID = uint64(len(w.Organisms) + 1)
		cp.X = w.RNG.Range(0, cfg.Width)
		cp.Y = w.RNG.Range(0, cfg.Height)
		w.Organisms = append(w.Organisms, &cp)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.TickOnce()
	}
}

// BenchmarkTickSpeciationHeavy measures the tick loop once many species have
// accumulated: classification scans the registry per birth, so this is the
// worst-case cost that must stay bounded.
func BenchmarkTickSpeciationHeavy(b *testing.B) {
	cfg := DefaultWorldConfig()
	cfg.FounderGenome.MutationRate = 0.25
	cfg.FoodPatches = 300
	cfg.FoodRegrowthPerTick = 2
	cfg.SpeciationThreshold = 0.06
	w, err := NewWorld(0, cfg)
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < 600; i++ { // warm up: hundreds of species registered
		w.TickOnce()
	}
	b.ReportMetric(float64(len(w.Species())), "species")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.TickOnce()
	}
}
