// Package api exposes the EvoTerra HTTP API (stdlib net/http only).
// It validates commands, maps service errors to stable codes, and serves
// compact render snapshots — it never runs simulation rules itself.
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/HalxDocs/evoterra/internal/app"
	"github.com/HalxDocs/evoterra/internal/simulation"
)

// API is the HTTP handler bundle.
type API struct {
	svc       *app.Service
	webDir    string
	debugSeed *int64
}

// Option customises the API handler.
type Option func(*API)

// WithDebugSeed makes runs created without an explicit seed deterministic
// in development mode (blueprint §9).
func WithDebugSeed(seed *int64) Option {
	return func(a *API) { a.debugSeed = seed }
}

// New builds the routed handler. webDir is served as static SPA files when
// present; API-only mode still works without a frontend build.
func New(svc *app.Service, webDir string, opts ...Option) http.Handler {
	a := &API{svc: svc, webDir: webDir}
	for _, opt := range opts {
		opt(a)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/stats", a.stats)
	mux.HandleFunc("GET /api/presets", a.listPresets)
	mux.HandleFunc("POST /api/sweeps", a.createSweep)
	mux.HandleFunc("POST /api/runs", a.createRun)
	mux.HandleFunc("POST /api/runs/import", a.importRun)
	mux.HandleFunc("GET /api/runs", a.listRuns)
	mux.HandleFunc("GET /api/runs/{id}", a.getRun)
	mux.HandleFunc("POST /api/runs/{id}/start", a.startRun)
	mux.HandleFunc("POST /api/runs/{id}/pause", a.pauseRun)
	mux.HandleFunc("POST /api/runs/{id}/step", a.stepRun)
	mux.HandleFunc("POST /api/runs/{id}/reset", a.resetRun)
	mux.HandleFunc("GET /api/runs/{id}/snapshot", a.snapshot)
	mux.HandleFunc("GET /api/runs/{id}/state", a.exportState)
	mux.HandleFunc("GET /api/runs/{id}/organisms/{oid}", a.getOrganism)
	mux.HandleFunc("GET /api/runs/{id}/lineage/{oid}", a.lineage)
	mux.HandleFunc("GET /api/runs/{id}/metrics", a.metrics)
	mux.HandleFunc("GET /api/runs/{id}/events", a.events)
	mux.HandleFunc("POST /api/runs/{id}/save", a.saveRun)
	mux.HandleFunc("GET /api/runs/{id}/export", a.exportRun)
	mux.HandleFunc("GET /api/runs/{id}/stream", a.streamRun)
	mux.HandleFunc("GET /", a.serveWeb) // SPA fallback is read-only
	return a.middleware(mux)
}

func (a *API) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		origin := r.Header.Get("Origin")
		if strings.Contains(origin, "127.0.0.1") || strings.Contains(origin, "localhost") {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func (a *API) serveWeb(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, "not_found", "no such API route")
		return
	}
	if a.webDir == "" {
		writeError(w, http.StatusNotFound, "no_web_build", "web build not configured")
		return
	}
	index := a.webDir + "/index.html"
	if _, err := os.Stat(index); err != nil {
		writeError(w, http.StatusNotFound, "no_web_build", "run `make web-build` to build the UI")
		return
	}
	// SPA fallback: unknown non-file paths serve index.html.
	path := r.URL.Path
	if path == "/" || !strings.Contains(path, ".") {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'")
		http.ServeFile(w, r, index)
		return
	}
	http.ServeFile(w, r, a.webDir+path)
}

// ---- JSON helpers ----

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": apiError{Code: code, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// runDTO is the public run representation.
type runDTO struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Preset     string                 `json:"preset"`
	Seed       int64                  `json:"seed"`
	Status     string                 `json:"status"`
	Speed      int                    `json:"speed"`
	Tick       uint64                 `json:"tick"`
	Population int                    `json:"population"`
	Config     simulation.WorldConfig `json:"config"`
	Engine     string                 `json:"engine_version"`
	// Rebuilt is true when progress was lost (restored from seed+config).
	Rebuilt bool `json:"rebuilt"`
}

func toRunDTO(r *app.Run) runDTO {
	tick, pop, status, speed := r.SnapshotData()
	return runDTO{ID: r.ID, Name: r.Name, Preset: r.Preset, Seed: r.Seed,
		Status: status, Speed: speed, Tick: tick, Population: pop,
		Config: r.Config, Engine: simulation.EngineVersion, Rebuilt: r.Rebuilt}
}

// snapshotDTO is the compact render snapshot sent to the UI.
type snapshotDTO struct {
	RunID     string                     `json:"run_id"`
	Name      string                     `json:"name"`
	Preset    string                     `json:"preset"`
	Seed      int64                      `json:"seed"`
	Status    string                     `json:"status"`
	Speed     int                        `json:"speed"`
	Tick      uint64                     `json:"tick"`
	Engine    string                     `json:"engine_version"`
	Width     float64                    `json:"width"`
	Height    float64                    `json:"height"`
	EnergyCap float64                    `json:"energy_capacity"`
	Organisms []*simulation.Organism     `json:"organisms"`
	Food      []*simulation.FoodPatch    `json:"food"`
	Species   []simulation.SpeciesRecord `json:"species"`
	Births    uint64                     `json:"births_total"`
	Deaths    uint64                     `json:"deaths_total"`
	Extinct   bool                       `json:"extinct"`
	Current   simulation.MetricsSample   `json:"current_metrics"`
	Hash      string                     `json:"hash"`
}

func snapshotOf(r *app.Run) (snapshotDTO, error) {
	var dto snapshotDTO
	err := r.WithWorld(func(w *simulation.World) error {
		status, speed := r.LockedMeta()
		dto = snapshotDTO{
			RunID: r.ID, Name: r.Name, Preset: r.Preset, Seed: r.Seed,
			Status: status, Speed: speed, Tick: w.Tick,
			Engine: simulation.EngineVersion,
			Width:  w.Config.Width, Height: w.Config.Height,
			EnergyCap: w.Config.EnergyCapacity,
			Organisms: w.Organisms, Food: w.Food, Species: w.Species(), Extinct: w.IsExtinct(),
			Current: w.CurrentMetrics(),
		}
		dto.Births, dto.Deaths, _, _ = w.Totals()
		dto.Hash = formatHash(w.Hash())
		// Deep-copy slices so the DTO stays valid after the lock releases:
		// JSON encoding happens outside WithWorld.
		orgs := make([]*simulation.Organism, len(w.Organisms))
		for i, o := range w.Organisms {
			cp := *o
			orgs[i] = &cp
		}
		dto.Organisms = orgs
		foods := make([]*simulation.FoodPatch, len(w.Food))
		for i, f := range w.Food {
			cp := *f
			foods[i] = &cp
		}
		dto.Food = foods
		return nil
	})
	return dto, err
}

func formatHash(v uint64) string {
	const hexd = "0123456789abcdef"
	out := make([]byte, 16)
	for i := 15; i >= 0; i-- {
		out[i] = hexd[v&0xf]
		v >>= 4
	}
	return string(out)
}
