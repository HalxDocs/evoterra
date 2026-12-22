// Package app orchestrates run lifecycles (start/pause/step/reset/save)
// between the HTTP API and the pure simulation engine.
package app

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/HalxDocs/evoterra/internal/simulation"
	"github.com/HalxDocs/evoterra/internal/storage"
)

// Run statuses (persisted labels).
const (
	StatusCreated = "created"
	StatusRunning = "running"
	StatusPaused  = "paused"
)

// Errors with stable codes for the API layer.
var (
	ErrNotFound       = errors.New("run not found")
	ErrUnknownPreset  = errors.New("unknown preset")
	ErrAlreadyRunning = errors.New("run already running")
)

// Run is one live simulation instance.
type Run struct {
	ID     string
	Name   string
	Preset string
	Seed   int64
	Config simulation.WorldConfig

	mu        sync.Mutex
	world     *simulation.World
	status    string
	speed     int // ticks per second while running
	stopCh    chan struct{}
	doneCh    chan struct{}
	lastSaved uint64 // tick of last persisted snapshot (autosave bookkeeping)
	store     *storage.Store
	// Rebuilt is true when the run was rehydrated from its seed + config
	// because no snapshot existed: its progress was not preserved.
	Rebuilt bool
}

// Status returns the current status label.
func (r *Run) Status() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

// Service owns all runs and coordinates persistence.
type Service struct {
	store *storage.Store

	mu      sync.Mutex
	runs    map[string]*Run
	order   []string // creation order for stable listing
	counter uint64
}

// NewService creates a service backed by store (may be an in-memory store).
func NewService(store *storage.Store) *Service {
	return &Service{store: store, runs: make(map[string]*Run)}
}

// Stats reports persisted row counts (zero-valued when the service has no store).
func (s *Service) Stats() (storage.Stats, error) {
	if s.store == nil {
		return storage.Stats{}, nil
	}
	return s.store.Stats()
}

// CreateRun builds a world from preset+optional config overrides and seed,
// persists its metadata, and registers it (not yet running).
func (s *Service) CreateRun(name, presetName string, seed int64, overrides *simulation.WorldConfig) (*Run, error) {
	preset, ok := simulation.PresetByName(presetName)
	if !ok {
		return nil, ErrUnknownPreset
	}
	cfg := preset.Config
	if overrides != nil {
		cfg = *overrides
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	world, err := simulation.NewWorld(seed, cfg)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.counter++
	id := fmt.Sprintf("run-%d-%d", seed, time.Now().UnixNano())
	if s.counter > 1 {
		id = fmt.Sprintf("%s-%d", id, s.counter)
	}
	s.mu.Unlock()
	if strings.TrimSpace(name) == "" {
		name = preset.Label + " · seed " + fmt.Sprint(seed)
	}
	run := &Run{ID: id, Name: name, Preset: presetName, Seed: seed, Config: cfg,
		world: world, status: StatusCreated, speed: 30, store: s.store}
	if s.store != nil {
		rec := storage.RunRecord{ID: id, Name: name, CreatedAt: time.Now().UTC(),
			Seed: seed, Preset: presetName, Config: cfg, Status: StatusCreated}
		if err := s.store.CreateRun(rec); err != nil {
			return nil, fmt.Errorf("persist run: %w", err)
		}
	}
	s.mu.Lock()
	s.runs[id] = run
	s.order = append(s.order, id)
	s.mu.Unlock()
	return run, nil
}

// Get returns a run by ID.
func (s *Service) Get(id string) (*Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.runs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

// List returns all live runs in creation order.
func (s *Service) List() []*Run {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Run, 0, len(s.order))
	for _, id := range s.order {
		out = append(out, s.runs[id])
	}
	return out
}

// LoadPersisted rehydrates runs from storage snapshots (called at startup).
// Runs already present in memory are skipped.
func (s *Service) LoadPersisted() error {
	if s.store == nil {
		return nil
	}
	records, err := s.store.ListRuns()
	if err != nil {
		return err
	}
	for _, rec := range records {
		if _, err := s.Get(rec.ID); err == nil {
			continue
		}
		data, _, ok, err := s.store.LatestSnapshot(rec.ID)
		if err != nil {
			return err
		}
		var world *simulation.World
		if ok {
			world, err = simulation.UnmarshalSnapshot(data)
			if err != nil {
				return fmt.Errorf("restore %s: %w", rec.ID, err)
			}
		} else {
			world, err = simulation.NewWorld(rec.Seed, rec.Config)
			if err != nil {
				return err
			}
		}
		run := &Run{ID: rec.ID, Name: rec.Name, Preset: rec.Preset, Seed: rec.Seed,
			Config: rec.Config, world: world, status: StatusPaused, speed: 30,
			store: s.store, Rebuilt: !ok}
		s.mu.Lock()
		s.runs[rec.ID] = run
		s.order = append(s.order, rec.ID)
		s.mu.Unlock()
	}
	return nil
}

// Start begins (or resumes) ticking background goroutine at speed ticks/sec.
func (r *Run) Start(speed int) error {
	if speed <= 0 || speed > 1000 {
		return fmt.Errorf("speed %d outside [1,1000]", speed)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.status == StatusRunning {
		return ErrAlreadyRunning
	}
	r.speed = speed
	r.status = StatusRunning
	r.stopCh = make(chan struct{})
	r.doneCh = make(chan struct{})
	go r.loop(r.stopCh, r.doneCh)
	return nil
}

func (r *Run) loop(stopCh, doneCh chan struct{}) {
	defer close(doneCh)
	speed := r.speed
	ticker := time.NewTicker(time.Second / time.Duration(speed))
	defer ticker.Stop()
	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			r.mu.Lock()
			r.world.TickOnce()
			tick := r.world.Tick
			r.mu.Unlock()
			// Autosave every 1,000 ticks (blueprint §10), outside the lock.
			if tick > 0 && tick%1000 == 0 {
				r.mu.Lock()
				due := tick != r.lastSaved
				r.mu.Unlock()
				if due {
					_, _, _ = r.Save(r.store)
				}
			}
		}
	}
}

// Pause halts ticking without losing state.
func (r *Run) Pause() error {
	r.mu.Lock()
	if r.status != StatusRunning {
		r.status = StatusPaused
		r.mu.Unlock()
		return nil
	}
	r.status = StatusPaused
	stopCh, doneCh := r.stopCh, r.doneCh
	r.mu.Unlock()
	close(stopCh)
	<-doneCh
	// Persist on pause so a restart resumes from here instead of rebuilding
	// from the seed. Best-effort: a failed save must not break pausing.
	r.mu.Lock()
	needsSave := r.store != nil && r.world.Tick != r.lastSaved
	store := r.store
	r.mu.Unlock()
	if needsSave {
		_, _, _ = r.Save(store)
	}
	return nil
}

// Step advances exactly n ticks (only while not running).
func (r *Run) Step(n int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.status == StatusRunning {
		return errors.New("cannot step while running; pause first")
	}
	if n < 1 || n > 1000 {
		return fmt.Errorf("ticks %d outside [1,1000]", n)
	}
	for i := 0; i < n; i++ {
		r.world.TickOnce()
	}
	r.status = StatusPaused
	return nil
}

// Reset rebuilds the world from the same seed+config.
func (r *Run) Reset() error {
	r.mu.Lock()
	wasRunning := r.status == StatusRunning
	r.mu.Unlock()
	if wasRunning {
		_ = r.Pause()
	}
	fresh, err := simulation.NewWorld(r.Seed, r.Config)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.world = fresh
	r.status = StatusCreated
	r.lastSaved = 0
	r.mu.Unlock()
	return nil
}

// SnapshotData returns the run's tick, population, status and speed under lock.
func (r *Run) SnapshotData() (tick uint64, population int, status string, speed int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.world.Tick, r.world.Population(), r.status, r.speed
}

// LockedMeta returns (status, speed). Call only inside WithWorld's callback,
// where the run lock is already held.
func (r *Run) LockedMeta() (string, int) { return r.status, r.speed }

// WithWorld runs fn against the world under the run lock. fn must not retain
// the world pointer after returning (copy what you need).
func (r *Run) WithWorld(fn func(w *simulation.World) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return fn(r.world)
}

// ImportRun restores a run from an exported snapshot and registers it as a
// paused run that continues exactly where the snapshot left off. Imported
// data is untrusted: simulation.UnmarshalSnapshot validates size, engine
// version, config and every organism/food/species record.
func (s *Service) ImportRun(name string, data []byte) (*Run, error) {
	world, err := simulation.UnmarshalSnapshot(data)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) == "" {
		name = fmt.Sprintf("Imported · tick %d", world.Tick)
	}
	s.mu.Lock()
	s.counter++
	id := fmt.Sprintf("run-import-%d-%d", time.Now().UnixNano(), s.counter)
	s.mu.Unlock()
	run := &Run{ID: id, Name: name, Preset: "imported", Seed: world.Seed,
		Config: world.Config, world: world, status: StatusPaused, speed: 30, store: s.store}
	if s.store != nil {
		rec := storage.RunRecord{ID: id, Name: name, CreatedAt: time.Now().UTC(),
			Seed: world.Seed, Preset: "imported", Config: world.Config, Status: StatusPaused}
		if err := s.store.CreateRun(rec); err != nil {
			return nil, fmt.Errorf("persist imported run: %w", err)
		}
		if _, _, err := run.Save(s.store); err != nil {
			return nil, fmt.Errorf("persist imported snapshot: %w", err)
		}
	}
	s.mu.Lock()
	s.runs[id] = run
	s.order = append(s.order, id)
	s.mu.Unlock()
	return run, nil
}

// SaveRun persists the named run's current world via the service store.
func (s *Service) SaveRun(id string) (uint64, string, error) {
	run, err := s.Get(id)
	if err != nil {
		return 0, "", err
	}
	return run.Save(s.store)
}

// Save persists a snapshot of the current world state.
func (r *Run) Save(store *storage.Store) (uint64, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	data, err := r.world.MarshalSnapshot()
	if err != nil {
		return 0, "", err
	}
	sum := sha256.Sum256(data)
	checksum := hex.EncodeToString(sum[:])
	if store != nil {
		if err := store.SaveSnapshot(r.ID, r.world.Tick, data, checksum, r.world.Metrics(), r.world.Events()); err != nil {
			return 0, "", err
		}
		_ = store.SetRunStatus(r.ID, r.status)
	}
	r.lastSaved = r.world.Tick
	return r.world.Tick, checksum, nil
}
