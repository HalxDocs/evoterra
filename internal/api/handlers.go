package api

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/HalxDocs/evoterra/internal/app"
	"github.com/HalxDocs/evoterra/internal/simulation"
)

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "engine_version": simulation.EngineVersion})
}

// stats reports local database row counts for the settings screen.
func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	st, err := a.svc.Stats()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "stats_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (a *API) listPresets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"presets": simulation.Presets()})
}

type createRunRequest struct {
	Name   string                  `json:"name"`
	Preset string                  `json:"preset"`
	Seed   *int64                  `json:"seed"`
	Config *simulation.WorldConfig `json:"config"`
}

func decodeBody(r *http.Request, v any) error {
	defer r.Body.Close()
	if r.ContentLength == 0 {
		return nil
	}
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

func (a *API) createRun(w http.ResponseWriter, r *http.Request) {
	var req createRunRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if len(req.Name) > 120 {
		writeError(w, http.StatusBadRequest, "invalid_name", "run name must be at most 120 characters")
		return
	}
	if req.Preset == "" {
		req.Preset = simulation.PresetBalancedMeadow
	}
	seed := time.Now().Unix()
	if req.Seed != nil {
		seed = *req.Seed
	} else if a.debugSeed != nil {
		seed = *a.debugSeed
	}
	run, err := a.svc.CreateRun(req.Name, req.Preset, seed, req.Config)
	if err != nil {
		if errors.Is(err, app.ErrUnknownPreset) {
			writeError(w, http.StatusBadRequest, "unknown_preset", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_config", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, toRunDTO(run))
}

// importRun restores a run from an exported snapshot document. The body is
// raw snapshot JSON, so it gets its own size bound instead of decodeBody's
// small command limit.
func (a *API) importRun(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	data, err := io.ReadAll(io.LimitReader(r.Body, simulation.MaxSnapshotBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", err.Error())
		return
	}
	if len(data) > simulation.MaxSnapshotBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "snapshot_too_large",
			fmt.Sprintf("snapshot exceeds %d bytes", simulation.MaxSnapshotBytes))
		return
	}
	name := r.URL.Query().Get("name")
	run, err := a.svc.ImportRun(name, data)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_snapshot", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, toRunDTO(run))
}

func (a *API) listRuns(w http.ResponseWriter, r *http.Request) {
	runs := a.svc.List()
	out := make([]runDTO, 0, len(runs))
	for _, run := range runs {
		out = append(out, toRunDTO(run))
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": out})
}

func (a *API) mustRun(w http.ResponseWriter, r *http.Request) (*app.Run, bool) {
	run, err := a.svc.Get(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "run_not_found", err.Error())
		return nil, false
	}
	return run, true
}

func (a *API) getRun(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, toRunDTO(run))
}

type speedRequest struct {
	TicksPerSecond int `json:"ticks_per_second"`
}

func (a *API) startRun(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	var req speedRequest
	_ = decodeBody(r, &req)
	speed := req.TicksPerSecond
	if speed == 0 {
		_, _, _, speed = run.SnapshotData()
	}
	if err := run.Start(speed); err != nil {
		if errors.Is(err, app.ErrAlreadyRunning) {
			writeJSON(w, http.StatusOK, toRunDTO(run)) // idempotent start
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_speed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toRunDTO(run))
}

func (a *API) pauseRun(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	if err := run.Pause(); err != nil {
		writeError(w, http.StatusInternalServerError, "pause_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toRunDTO(run))
}

type stepRequest struct {
	Ticks int `json:"ticks"`
}

func (a *API) stepRun(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	var req stepRequest
	_ = decodeBody(r, &req)
	n := req.Ticks
	if n == 0 {
		n = 1
	}
	if err := run.Step(n); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_step", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toRunDTO(run))
}

func (a *API) resetRun(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	if err := run.Reset(); err != nil {
		writeError(w, http.StatusInternalServerError, "reset_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toRunDTO(run))
}

func (a *API) snapshot(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	dto, err := snapshotOf(run)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "snapshot_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, dto)
}

// exportState returns the full engine snapshot: the document that
// POST /api/runs/import can restore into an identical, resumable run.
func (a *API) exportState(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	var data []byte
	if err := run.WithWorld(func(world *simulation.World) error {
		var err error
		data, err = world.MarshalSnapshot()
		return err
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "snapshot_failed", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-state.json"`, run.ID))
	_, _ = w.Write(data)
}

func (a *API) getOrganism(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	oid, err := strconv.ParseUint(r.PathValue("oid"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_organism_id", "organism id must be a number")
		return
	}
	var found *simulation.Organism
	health := 0.0
	_ = run.WithWorld(func(w *simulation.World) error {
		if o := w.OrganismByID(oid); o != nil {
			cp := *o
			found = &cp
			health = cp.Health(w.Config.EnergyCapacity)
		}
		return nil
	})
	if found == nil {
		writeError(w, http.StatusNotFound, "organism_not_found", fmt.Sprintf("organism %d not alive in run %s", oid, run.ID))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"organism": found, "health": health})
}

func (a *API) metrics(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	var samples []simulation.MetricsSample
	_ = run.WithWorld(func(w *simulation.World) error {
		samples = w.Metrics()
		return nil
	})
	writeJSON(w, http.StatusOK, map[string]any{"metrics": samples})
}

func (a *API) events(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	limit := 500
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 10000 {
			limit = n
		}
	}
	var events []simulation.Event
	_ = run.WithWorld(func(w *simulation.World) error {
		events = w.Events()
		return nil
	})
	if len(events) > limit {
		events = events[len(events)-limit:]
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (a *API) saveRun(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	tick, checksum, err := a.svc.SaveRun(run.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "save_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved_tick": tick, "checksum": checksum})
}

func (a *API) exportRun(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	format := strings.ToLower(r.URL.Query().Get("format"))
	if format == "" {
		format = "json"
	}
	var samples []simulation.MetricsSample
	var events []simulation.Event
	_ = run.WithWorld(func(w *simulation.World) error {
		samples = w.Metrics()
		events = w.Events()
		return nil
	})
	switch format {
	case "csv":
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-metrics.csv"`, run.ID))
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"tick", "population", "species", "herbivores", "carnivores", "births", "deaths", "avg_energy", "median_energy", "food_total", "food_eaten", "avg_speed", "avg_vision", "avg_metabolism", "avg_efficiency"})
		for _, m := range samples {
			_ = cw.Write([]string{strconv.FormatUint(m.Tick, 10), strconv.Itoa(m.Population), strconv.Itoa(m.SpeciesCount),
				strconv.Itoa(m.Herbivores), strconv.Itoa(m.Carnivores),
				strconv.FormatUint(m.Births, 10), strconv.FormatUint(m.Deaths, 10),
				strconv.FormatFloat(m.AvgEnergy, 'f', 4, 64), strconv.FormatFloat(m.MedianEnergy, 'f', 4, 64),
				strconv.FormatFloat(m.FoodTotal, 'f', 4, 64), strconv.FormatFloat(m.FoodEaten, 'f', 4, 64),
				strconv.FormatFloat(m.AvgSpeed, 'f', 4, 64), strconv.FormatFloat(m.AvgVision, 'f', 4, 64),
				strconv.FormatFloat(m.AvgMetabolism, 'f', 4, 64), strconv.FormatFloat(m.AvgEfficiency, 'f', 4, 64)})
		}
		cw.Flush()
	case "json":
		dto := toRunDTO(run)
		writeJSON(w, http.StatusOK, map[string]any{
			"run": dto, "config": run.Config, "metrics": samples, "events": events,
			"reproduce": fmt.Sprintf("seed=%d preset=%s engine=%s", run.Seed, run.Preset, simulation.EngineVersion),
		})
	case "config":
		// A plain WorldConfig file: reusable via POST /api/runs {"config":…}
		// or `evoterra sweep --config-file`.
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-config.json"`, run.ID))
		writeJSON(w, http.StatusOK, run.Config)
	default:
		writeError(w, http.StatusBadRequest, "invalid_format", "format must be json, csv or config")
	}
}

// streamRun is an SSE stream of render snapshots (polling-friendly push).
func (a *API) streamRun(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "stream_unsupported", "response writer cannot flush")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	send := func() bool {
		dto, err := snapshotOf(run)
		if err != nil {
			return false
		}
		data, _ := json.Marshal(dto)
		if _, err := fmt.Fprintf(w, "event: snapshot\ndata: %s\n\n", data); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	if !send() {
		return
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !send() {
				return
			}
		}
	}
}

// lineage returns the ancestor chain (nearest first) for one organism.
func (a *API) lineage(w http.ResponseWriter, r *http.Request) {
	run, ok := a.mustRun(w, r)
	if !ok {
		return
	}
	oid, err := strconv.ParseUint(r.PathValue("oid"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_organism_id", "organism id must be a number")
		return
	}
	var chain []simulation.LineageNode
	_ = run.WithWorld(func(world *simulation.World) error {
		chain = world.LineageOf(oid)
		return nil
	})
	if chain == nil {
		chain = []simulation.LineageNode{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"lineage": chain})
}

// Sweep limits for the interactive API: stricter than the engine's hard
// bounds so a single request always returns quickly on a laptop.
const (
	apiMaxSweepSeeds = 20
	apiMaxSweepTicks = 2000
)

type sweepRequestBody struct {
	Preset    string                  `json:"preset"`
	Seeds     int                     `json:"seeds"`
	FirstSeed int64                   `json:"first_seed"`
	Ticks     int                     `json:"ticks"`
	Config    *simulation.WorldConfig `json:"config,omitempty"`
}

// createSweep runs a bounded batch of seeds for one preset and returns the
// per-seed rows plus aggregates. Stateless: nothing is persisted.
func (a *API) createSweep(w http.ResponseWriter, r *http.Request) {
	var req sweepRequestBody
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	// JSON zeros mean "omitted" for these knobs: a sweep of 0 ticks is not
	// an interesting interactive request.
	if req.Seeds == 0 {
		req.Seeds = 5
	}
	if req.Ticks == 0 {
		req.Ticks = 200
	}
	if req.Seeds > apiMaxSweepSeeds || req.Ticks > apiMaxSweepTicks {
		writeError(w, http.StatusBadRequest, "sweep_too_large",
			fmt.Sprintf("interactive sweeps are limited to %d seeds and %d ticks", apiMaxSweepSeeds, apiMaxSweepTicks))
		return
	}
	rows, sum, err := simulation.RunSweep(simulation.SweepRequest{
		Preset: req.Preset, Seeds: req.Seeds, FirstSeed: req.FirstSeed, Ticks: req.Ticks,
		Config: req.Config,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_sweep", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": sum, "runs": rows})
}
