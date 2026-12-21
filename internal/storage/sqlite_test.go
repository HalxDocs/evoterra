package storage

import (
	"testing"
	"time"

	"github.com/HalxDocs/evoterra/internal/simulation"
)

func TestStoreRunAndSnapshotRoundTrip(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()
	cfg := simulation.DefaultWorldConfig()
	rec := RunRecord{ID: "run-1", Name: "Meadow-01", CreatedAt: time.Now().UTC(),
		Seed: 42, Preset: "balanced-meadow", Config: cfg, Status: "created"}
	if err := s.CreateRun(rec); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, ok, err := s.GetRun("run-1")
	if err != nil || !ok || got.Seed != 42 || got.Config.InitialOrganisms != cfg.InitialOrganisms {
		t.Fatalf("get: ok=%v err=%v rec=%+v", ok, err, got)
	}
	if _, ok, _ := s.GetRun("missing"); ok {
		t.Fatal("missing run must report not-found")
	}
	w, _ := simulation.NewWorld(42, cfg)
	for i := 0; i < 5; i++ {
		w.TickOnce()
	}
	data, _ := w.MarshalSnapshot()
	if err := s.SaveSnapshot("run-1", w.Tick, data, "abc", w.Metrics(), w.Events()); err != nil {
		t.Fatalf("save snapshot: %v", err)
	}
	// Saving again (same tick) must not duplicate/error thanks to replace+upsert.
	if err := s.SaveSnapshot("run-1", w.Tick, data, "abc", w.Metrics(), w.Events()); err != nil {
		t.Fatalf("re-save snapshot: %v", err)
	}
	latest, tick, ok, err := s.LatestSnapshot("run-1")
	if err != nil || !ok || tick != 5 {
		t.Fatalf("latest: ok=%v tick=%d err=%v", ok, tick, err)
	}
	restored, err := simulation.UnmarshalSnapshot(latest)
	if err != nil {
		t.Fatalf("restore from store: %v", err)
	}
	if restored.Hash() != w.Hash() {
		t.Fatal("stored snapshot hash differs from live world")
	}
	list, err := s.ListRuns()
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v len=%d", err, len(list))
	}
}
