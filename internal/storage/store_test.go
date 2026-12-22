package storage

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/HalxDocs/evoterra/internal/simulation"
)

func newRun(id string) RunRecord {
	return RunRecord{ID: id, Name: "run " + id, CreatedAt: time.Now().UTC(),
		Seed: 1, Preset: "balanced-meadow", Config: simulation.DefaultWorldConfig(), Status: "created"}
}

func TestStoreListRunsNewestFirst(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	older := newRun("old")
	older.CreatedAt = older.CreatedAt.Add(-time.Hour)
	if err := s.CreateRun(older); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateRun(newRun("new")); err != nil {
		t.Fatal(err)
	}
	runs, err := s.ListRuns()
	if err != nil || len(runs) != 2 {
		t.Fatalf("list: %v len=%d", err, len(runs))
	}
	if runs[0].ID != "new" || runs[1].ID != "old" {
		t.Fatalf("want newest first, got %s then %s", runs[0].ID, runs[1].ID)
	}
}

func TestStoreDuplicateRunIDFails(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	if err := s.CreateRun(newRun("dup")); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateRun(newRun("dup")); err == nil {
		t.Fatal("duplicate primary key must fail")
	}
}

func TestStoreLatestSnapshotAbsent(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	if _, _, ok, err := s.LatestSnapshot("nope"); ok || err != nil {
		t.Fatalf("want not-found, got ok=%v err=%v", ok, err)
	}
}

func TestStoreLatestSnapshotReturnsNewest(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	_ = s.CreateRun(newRun("r1"))
	for tick := uint64(1); tick <= 3; tick++ {
		if err := s.SaveSnapshot("r1", tick, []byte(`{"tick":`+string(rune('0'+tick))+`}`), "sum", nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	data, tick, ok, err := s.LatestSnapshot("r1")
	if err != nil || !ok || tick != 3 || !strings.Contains(string(data), `"tick":3`) {
		t.Fatalf("latest: tick=%d ok=%v err=%v data=%s", tick, ok, err, data)
	}
}

func TestStoreSetRunStatus(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	_ = s.CreateRun(newRun("r2"))
	if err := s.SetRunStatus("r2", "running"); err != nil {
		t.Fatal(err)
	}
	rec, ok, err := s.GetRun("r2")
	if err != nil || !ok || rec.Status != "running" {
		t.Fatalf("status not updated: %+v ok=%v err=%v", rec, ok, err)
	}
}

func TestStoreOpenCreatesParentDirectory(t *testing.T) {
	dir := t.TempDir() + "/nested/data"
	s, err := Open(dir + "/evoterra.db")
	if err != nil {
		t.Fatalf("open nested path: %v", err)
	}
	defer s.Close()
	if err := s.CreateRun(newRun("x")); err != nil {
		t.Fatalf("usable db expected: %v", err)
	}
}

func TestStoreMetricsAndEventsReadable(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	_ = s.CreateRun(newRun("read-back"))
	w, _ := simulation.NewWorld(11, simulation.DefaultWorldConfig())
	for i := 0; i < 30; i++ {
		w.TickOnce()
	}
	data, _ := w.MarshalSnapshot()
	if err := s.SaveSnapshot("read-back", w.Tick, data, "sum", w.Metrics(), w.Events()); err != nil {
		t.Fatal(err)
	}
	metrics, err := s.Metrics("read-back")
	if err != nil || len(metrics) == 0 {
		t.Fatalf("metrics: %v len=%d", err, len(metrics))
	}
	if metrics[len(metrics)-1].Tick > w.Tick {
		t.Fatalf("metric tick %d beyond world tick %d", metrics[len(metrics)-1].Tick, w.Tick)
	}
	if _, ok := metrics[0].TraitSummary["avg_speed"]; !ok {
		t.Fatalf("trait summary not decoded: %+v", metrics[0].TraitSummary)
	}
	events, err := s.Events("read-back")
	if err != nil {
		t.Fatalf("events: %v", err)
	}
	if len(events) != len(w.Events()) {
		t.Fatalf("events len %d != live window %d", len(events), len(w.Events()))
	}
	if len(events) > 0 && events[0].Type == "" {
		t.Fatalf("event type not persisted: %+v", events[0])
	}
}

func TestStoreRejectsCorruptedConfigJSON(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	_, err := s.db.Exec(`INSERT INTO runs(id,name,created_at,seed,preset,config_json,status)
		VALUES('bad','bad run','2026-01-01T00:00:00Z',1,'x','{not json', 'created')`)
	if err != nil {
		t.Fatalf("seed corrupt row: %v", err)
	}
	if _, _, err := s.GetRun("bad"); err == nil {
		t.Fatal("corrupted config json must surface an error, not silent zero config")
	}
	if _, err := s.ListRuns(); err == nil {
		t.Fatal("list must surface the corrupted row error")
	}
}

func TestStoreSnapshotRetentionKeepsNewest(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	_ = s.CreateRun(newRun("retain"))
	for tick := uint64(1); tick <= 8; tick++ {
		if err := s.SaveSnapshot("retain", tick, []byte(`{"tick":1}`), "sum", nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM snapshots WHERE run_id='retain'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != MaxSnapshotsPerRun {
		t.Fatalf("retained %d snapshots, want %d", count, MaxSnapshotsPerRun)
	}
	_, tick, ok, err := s.LatestSnapshot("retain")
	if err != nil || !ok || tick != 8 {
		t.Fatalf("latest snapshot must survive pruning: tick=%d ok=%v err=%v", tick, ok, err)
	}
}

func TestStoreSchemaVersion(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	v, err := s.SchemaVersion()
	if err != nil || v != 1 {
		t.Fatalf("schema version = %d (err %v), want 1", v, err)
	}
}

func TestStoreOperationalPragmas(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	var fk int
	if err := s.db.QueryRow(`PRAGMA foreign_keys`).Scan(&fk); err != nil || fk != 1 {
		t.Fatalf("foreign_keys = %d (err %v), want 1", fk, err)
	}
	var busy int
	if err := s.db.QueryRow(`PRAGMA busy_timeout`).Scan(&busy); err != nil || busy != 5000 {
		t.Fatalf("busy_timeout = %d (err %v), want 5000", busy, err)
	}
	// Foreign keys are actually enforced: a snapshot for an unknown run fails.
	if err := s.SaveSnapshot("ghost-run", 1, []byte("{}"), "x", nil, nil); err == nil {
		t.Fatal("snapshot for unknown run must violate the foreign key")
	}
}

func TestStoreReopenIsIdempotent(t *testing.T) {
	path := t.TempDir() + "/reopen.db"
	s1, err := Open(path)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	if err := s1.CreateRun(newRun("persisted")); err != nil {
		t.Fatal(err)
	}
	if err := s1.SaveSnapshot("persisted", 5, []byte(`{"tick":5}`), "sum", nil, nil); err != nil {
		t.Fatal(err)
	}
	s1.Close()

	s2, err := Open(path) // migrations must be idempotent
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	defer s2.Close()
	rec, ok, err := s2.GetRun("persisted")
	if err != nil || !ok || rec.ID != "persisted" {
		t.Fatalf("run lost across reopen: ok=%v err=%v", ok, err)
	}
	if _, tick, ok, _ := s2.LatestSnapshot("persisted"); !ok || tick != 5 {
		t.Fatalf("snapshot lost across reopen: tick=%d ok=%v", tick, ok)
	}
	if v, err := s2.SchemaVersion(); err != nil || v != 1 {
		t.Fatalf("schema version after reopen = %d (err %v)", v, err)
	}
}

func TestStoreStats(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	st, err := s.Stats()
	if err != nil || st != (Stats{}) {
		t.Fatalf("empty stats = %+v (err %v)", st, err)
	}
	_ = s.CreateRun(newRun("r"))
	cfg := simulation.DefaultWorldConfig()
	cfg.FoodRegrowthPerTick = 2
	cfg.InitialOrganisms = 1
	cfg.MaxOrganisms = 50
	w, _ := simulation.NewWorld(1, cfg)
	for i := 0; i < 400; i++ {
		w.TickOnce()
	}
	data, _ := w.MarshalSnapshot()
	_ = s.SaveSnapshot("r", w.Tick, data, "sum", w.Metrics(), w.Events())
	st, err = s.Stats()
	if err != nil {
		t.Fatal(err)
	}
	if st.Runs != 1 || st.Snapshots != 1 || st.Metrics == 0 || st.Events == 0 {
		t.Fatalf("stats after writes = %+v", st)
	}
}

func TestStoreOpenFailsWhenDataDirIsAFile(t *testing.T) {
	blocker := t.TempDir() + "/not-a-dir"
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(blocker + "/evoterra.db"); err == nil {
		s.Close()
		t.Fatal("opening a database under a regular file must fail")
	}
}
