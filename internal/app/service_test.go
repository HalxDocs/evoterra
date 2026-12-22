package app

import (
	"testing"
	"time"

	"github.com/HalxDocs/evoterra/internal/simulation"
	"github.com/HalxDocs/evoterra/internal/storage"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	store, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return NewService(store)
}

func TestCreateRunDefaultsAndUnknownPreset(t *testing.T) {
	s := newTestService(t)
	if _, err := s.CreateRun("x", "nope", 1, nil); err != ErrUnknownPreset {
		t.Fatalf("want ErrUnknownPreset, got %v", err)
	}
	run, err := s.CreateRun("", "balanced-meadow", 481029, nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if run.Name == "" || run.Status() != StatusCreated {
		t.Fatalf("bad run defaults: %+v", run)
	}
	if got, err := s.Get(run.ID); err != nil || got != run {
		t.Fatalf("get: %v %v", got, err)
	}
	if _, err := s.Get("missing"); err != ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestCreateRunRejectsInvalidOverrideConfig(t *testing.T) {
	s := newTestService(t)
	bad := simulation.DefaultWorldConfig()
	bad.Width = 1
	if _, err := s.CreateRun("x", "balanced-meadow", 1, &bad); err == nil {
		t.Fatal("invalid override config must be rejected")
	}
}

func TestRunStartPauseStepResetLifecycle(t *testing.T) {
	s := newTestService(t)
	run, err := s.CreateRun("life", "fast-world", 7, nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := run.Step(5); err != nil {
		t.Fatalf("step: %v", err)
	}
	if tick, _, status, _ := run.SnapshotData(); tick != 5 || status != StatusPaused {
		t.Fatalf("after step: tick=%d status=%s", tick, status)
	}
	if err := run.Start(200); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := run.Start(200); err != ErrAlreadyRunning {
		t.Fatalf("double start: want ErrAlreadyRunning, got %v", err)
	}
	if err := run.Step(1); err == nil {
		t.Fatal("step while running must fail")
	}
	time.Sleep(60 * time.Millisecond)
	if err := run.Pause(); err != nil {
		t.Fatalf("pause: %v", err)
	}
	tickAfterPause, _, paused, _ := run.SnapshotData()
	if tickAfterPause <= 5 || paused != StatusPaused {
		t.Fatalf("expected tick growth and paused: tick=%d status=%s", tickAfterPause, paused)
	}
	time.Sleep(30 * time.Millisecond)
	if tick, _, _, _ := run.SnapshotData(); tick != tickAfterPause {
		t.Fatal("ticks advanced after pause")
	}
	if err := run.Reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if tick, _, status, _ := run.SnapshotData(); tick != 0 || status != StatusCreated {
		t.Fatalf("after reset: tick=%d status=%s", tick, status)
	}
	if err := run.Start(0); err == nil {
		t.Fatal("speed 0 must be rejected")
	}
}

func TestRunSavePersistsAndRestores(t *testing.T) {
	s := newTestService(t)
	run, _ := s.CreateRun("save-me", "balanced-meadow", 42, nil)
	_ = run.Step(20)
	tick, checksum, err := s.SaveRun(run.ID)
	if err != nil || tick != 20 || checksum == "" {
		t.Fatalf("save: tick=%d sum=%q err=%v", tick, checksum, err)
	}
	// Rehydrate in a fresh service from the same store.
	fresh := &Service{store: s.store, runs: map[string]*Run{}}
	if err := fresh.LoadPersisted(); err != nil {
		t.Fatalf("load persisted: %v", err)
	}
	restored, err := fresh.Get(run.ID)
	if err != nil {
		t.Fatalf("restored run missing: %v", err)
	}
	if tick, _, _, _ := restored.SnapshotData(); tick != 20 {
		t.Fatalf("restored tick=%d want 20", tick)
	}
}

// TestAutosaveEvery1000Ticks runs a 1000 tps simulation long enough to cross
// the autosave boundary and asserts a snapshot was persisted automatically.
func TestAutosaveEvery1000Ticks(t *testing.T) {
	if testing.Short() {
		t.Skip("timing-based integration test")
	}
	s := newTestService(t)
	run, err := s.CreateRun("auto", "fast-world", 3, nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := run.Start(1000); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer func() { _ = run.Pause() }()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, tick, ok, _ := s.store.LatestSnapshot(run.ID); ok && tick >= 1000 {
			return // autosave happened at the 1000-tick boundary
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("no autosave snapshot appeared within 5s at 1000 ticks/s")
}

// TestRunConcurrentAccessRaceSafe hammers a running simulation from many
// goroutines; with -race this proves the run lock protects shared state.
func TestRunConcurrentAccessRaceSafe(t *testing.T) {
	s := newTestService(t)
	run, err := s.CreateRun("race", "fast-world", 8, nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := run.Start(500); err != nil {
		t.Fatalf("start: %v", err)
	}
	done := make(chan struct{})
	for i := 0; i < 8; i++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for j := 0; j < 50; j++ {
				_ = run.WithWorld(func(w *simulation.World) error {
					_ = w.Hash()
					_ = w.CurrentMetrics()
					_ = w.Events()
					return nil
				})
				run.SnapshotData()
			}
		}()
	}
	for i := 0; i < 8; i++ {
		<-done
	}
	if err := run.Pause(); err != nil {
		t.Fatalf("pause: %v", err)
	}
}

func TestServiceListInCreationOrder(t *testing.T) {
	s := newTestService(t)
	if got := s.List(); len(got) != 0 {
		t.Fatalf("fresh service must list nothing, got %d", len(got))
	}
	a, _ := s.CreateRun("a", "balanced-meadow", 1, nil)
	b, _ := s.CreateRun("b", "fast-world", 2, nil)
	list := s.List()
	if len(list) != 2 || list[0].ID != a.ID || list[1].ID != b.ID {
		t.Fatalf("runs must list in creation order, got %v then %v", list[0].ID, list[1].ID)
	}
}

func TestLoadPersistedRestoresSnapshotsAndSkipsExisting(t *testing.T) {
	s := newTestService(t)
	run, _ := s.CreateRun("persist-me", "fast-world", 42, nil)
	_ = run.Step(30)
	if _, _, err := s.SaveRun(run.ID); err != nil {
		t.Fatalf("save: %v", err)
	}

	fresh := &Service{store: s.store, runs: map[string]*Run{}}
	if err := fresh.LoadPersisted(); err != nil {
		t.Fatalf("load: %v", err)
	}
	restored, err := fresh.Get(run.ID)
	if err != nil {
		t.Fatalf("restored run missing: %v", err)
	}
	if tick, _, status, _ := restored.SnapshotData(); tick != 30 || status != StatusPaused {
		t.Fatalf("restored tick/status = %d/%s, want 30/paused", tick, status)
	}

	// Loading twice must not duplicate runs.
	if err := fresh.LoadPersisted(); err != nil {
		t.Fatalf("second load: %v", err)
	}
	if got := len(fresh.List()); got != 1 {
		t.Fatalf("double load duplicated runs: %d", got)
	}
}

func TestServiceStatsWithoutStoreIsZero(t *testing.T) {
	s := NewService(nil)
	st, err := s.Stats()
	if err != nil || st.Runs != 0 {
		t.Fatalf("nil store stats = %+v (err %v)", st, err)
	}
}

func TestPausePersistsProgress(t *testing.T) {
	s := newTestService(t)
	run, _ := s.CreateRun("pause-save", "fast-world", 5, nil)
	if err := run.Start(200); err != nil {
		t.Fatalf("start: %v", err)
	}
	time.Sleep(60 * time.Millisecond)
	if err := run.Pause(); err != nil {
		t.Fatalf("pause: %v", err)
	}
	tick, _, status, _ := run.SnapshotData()
	if status != StatusPaused {
		t.Fatalf("status = %s", status)
	}
	if _, savedTick, ok, err := s.store.LatestSnapshot(run.ID); err != nil || !ok || savedTick != tick {
		t.Fatalf("pause must persist progress: saved=%d ok=%v err=%v (tick %d)", savedTick, ok, err, tick)
	}
}

func TestLoadPersistedMarksRebuiltRuns(t *testing.T) {
	s := newTestService(t)
	run, _ := s.CreateRun("unsaved", "balanced-meadow", 9, nil)
	_ = run.Step(10) // never saved
	fresh := &Service{store: s.store, runs: map[string]*Run{}}
	if err := fresh.LoadPersisted(); err != nil {
		t.Fatalf("load: %v", err)
	}
	restored, err := fresh.Get(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !restored.Rebuilt {
		t.Fatal("run without a snapshot must be marked rebuilt")
	}
	if tick, _, _, _ := restored.SnapshotData(); tick != 0 {
		t.Fatalf("rebuilt run starts at tick 0, got %d", tick)
	}
}

func TestImportRunResumesFromSnapshot(t *testing.T) {
	s := newTestService(t)
	orig, _ := s.CreateRun("origin", "fast-world", 42, nil)
	_ = orig.Step(40)
	var data []byte
	var wantHash uint64
	var wantTick uint64
	_ = orig.WithWorld(func(w *simulation.World) error {
		var err error
		data, err = w.MarshalSnapshot()
		wantHash, wantTick = w.Hash(), w.Tick
		return err
	})

	imported, err := s.ImportRun("", data)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if imported.Preset != "imported" || imported.Status() != StatusPaused {
		t.Fatalf("imported run metadata wrong: %+v", imported)
	}
	if imported.Name == "" || imported.Seed != 42 {
		t.Fatalf("imported name/seed wrong: %q %d", imported.Name, imported.Seed)
	}
	var gotHash uint64
	var gotTick uint64
	_ = imported.WithWorld(func(w *simulation.World) error {
		gotHash, gotTick = w.Hash(), w.Tick
		return nil
	})
	if gotHash != wantHash || gotTick != wantTick {
		t.Fatalf("imported state differs: hash %x vs %x tick %d vs %d", gotHash, wantHash, gotTick, wantTick)
	}

	// It continues identically to the original from here.
	_ = orig.Step(20)
	_ = imported.Step(20)
	_ = orig.WithWorld(func(w *simulation.World) error { wantHash = w.Hash(); return nil })
	_ = imported.WithWorld(func(w *simulation.World) error { gotHash = w.Hash(); return nil })
	if gotHash != wantHash {
		t.Fatal("imported run diverged from the original continuation")
	}

	// Garbage and oversized input are rejected.
	if _, err := s.ImportRun("bad", []byte("not a snapshot")); err == nil {
		t.Fatal("garbage snapshot must be rejected")
	}
	if _, err := s.ImportRun("huge", make([]byte, simulation.MaxSnapshotBytes+1)); err == nil {
		t.Fatal("oversized snapshot must be rejected")
	}
}
