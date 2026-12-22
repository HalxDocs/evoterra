# Changelog

All notable changes to EvoTerra. Format: [Keep a Changelog](https://keepachangelog.com/),
versioning [SemVer](https://semver.org/).

## [Unreleased]

### Added

- Run comparison panel: pick any two session runs, see exactly which
  configuration parameters differ and aligned population / energy charts.
- Event-timeline type filters with counts in Analytics, a "current action"
  readout (action, food target, heading) in the inspector, and a full snapshot
  JSON download in Settings.
- Runs restored without a snapshot are flagged `rebuilt` in the API and marked
  in the UI, and pausing now autosaves so progress survives restarts.
- Parameter sweeps: the sweep runner, CLI (`--config-file`), API and panel can
  override world config values (e.g. food patches, mutation rate), not just
  seeds.
- Lineage explorer tree in the inspector: ancestor path plus descendants from
  the bounded event window, laid out by a tested pure function.
- Species filter for the organisms census and the live state hash in Settings.
- `evoterra inspect`: summarise an exported state document (file or stdin,
  text or JSON) with population, species, food, births/deaths and hash.
- Snapshot import/export round-trip: `GET /api/runs/{id}/state` returns the
  restorable engine state and `POST /api/runs/import` restores it as a paused,
  resumable run (also available from the Experiments file picker). Settings'
  "Export snapshot JSON" now downloads that restorable document.
- `format=config` export: a run's `WorldConfig` as a reusable JSON file
  (accepted by `POST /api/runs` and `evoterra sweep --config-file`), downloadable
  from Settings.
- The periodic metrics sampler and the live readout now share one computation,
  so they can never drift apart.

### Fixed

- The session-runs table was hidden when exactly one run existed, leaving no
  way to reopen it.
- `make cover` (cross-package coverage) and `make bench` targets.
- Coverage-driven tests: run listing order, season-shift events, graceful
  shutdown on a real listener, CORS preflight origins, storage open failures
  and persistence rehydration de-duplication.
- Run names are capped at 120 characters (`invalid_name`).
- API snapshot-construction benchmark.

### Fixed

- The web UI could briefly show a stale world frame when a snapshot request
  was still in flight during a reset; a generation guard now discards it.
- Ctrl-C with an open SSE stream used to hang for the full 5s shutdown
  deadline and exit with `context deadline exceeded`; request contexts now
  derive from a base context cancelled on shutdown (measured 5,088 ms → 17 ms).
- Analytics refetched the metrics endpoint on every 250 ms snapshot poll
  because its effect depended on the changing run object; it now depends on
  the run ID only.
- The speed slider applied optimistically even when the server rejected the
  restart; it now updates only after the server accepts.
- Tiny `season_period` values flooded the event log; seasons now require a
  minimum period and events are emitted only on band transitions.
- Sweep requests defaulted ticks inconsistently (only when seeds was 5).

### Removed

- Dead code: unused RNG helpers and a superseded species lookup.

## [0.2.0] — 2026-12-22

### Added

- `evoterra sweep` CLI: run one preset across N consecutive seeds and aggregate
  population mean/std, extinction rate and per-seed rows (table/JSON/CSV).
- Batch runner in the engine (`simulation.RunSweep`, shared by the CLI) and a
  bounded `POST /api/sweeps` endpoint (≤ 20 seeds, ≤ 2000 ticks).
- Batch sweep panel on the Experiments screen with aggregate chips and a
  per-seed table.
- Organism lineage endpoint and inspector ancestor chain (bounded by the event
  window; roots labelled `founder`).
- Session-runs switcher in Experiments for controlled comparisons.
- Selectable trait histogram in Analytics (speed/vision/metabolism/efficiency)
  plus population peak and status chips.
- Debug overlay on the world canvas (draw latency, draw rate, entities).
- `EVOTERRA_DEBUG_SEED` for deterministic development runs.
- Vitest suite for frontend logic and components (46 tests, jsdom + Testing
  Library) wired into CI.
- Birth events now record which traits mutated (`mut=` detail); JSON exports
  include the event window.
- Responsive tablet layout (icon rail, stacked inspector) with reduced-motion
  and no-JS fallbacks.
- `docs/VERIFICATION.md` recording checked claims.
- Per-row replay of any session run from its recorded preset and seed.

- Customization of a safe parameter set (food patches, regrowth, founders,
  mutation rate) before launching a preset; the API re-validates everything.
- Defensive HTTP server timeouts (SSE-safe) and graceful shutdown on
  SIGINT/SIGTERM.
- SQLite schema version stamp (`PRAGMA user_version`).

- First-run seeding panel on the World Lab (preset + seed → one click, no
  setup) with a shortcut to reopen recent runs.
- SQLite operational pragmas: WAL journal, 5s busy timeout, foreign keys
  enforced, NORMAL synchronous mode.

- Basic speciation: nearest-founding-genome clustering with a configurable
  threshold (disabled at 0), a capped persisted registry, a `speciation` event,
  a `species_count` metric, species-coloured organisms and an analytics chip.
  High Mutation lowers the threshold so lineage diversity appears sooner.
  Snapshots expose the registry and Analytics shows a species breakdown with
  living counts, shares and parent labels.

### Changed

- In-memory metrics history is bounded (oldest quarter dropped at the cap), so
  long-running worlds cannot grow without limit.
- SQLite keeps only the newest five snapshots per run; autosave can no longer
  grow the database forever.
- Download actions are real anchors styled as buttons, fixing invalid nested
  interactive elements.
- The SPA fallback is GET-only, so wrong methods on API routes return 405
  instead of being swallowed by the catch-all.
- Per-bite `ate` events removed from the global event log (they evicted
  lifecycle events from the bounded window); consumption remains visible via
  `last_action` and the `food_eaten` metrics, matching SIMULATION_RULES.md.

## [0.1.0] — 2026-12-21

First complete vertical slice of the blueprint (engine → API → UI → persistence).

### Added

- **Simulation engine** (`internal/simulation`, pure Go, no UI/HTTP/storage imports):
  - Deterministic PCG32 RNG owned by the world; full state is snapshot-able.
  - Versioned genome with clamped mutation, validation and a normalised genetic
    distance for display.
  - Deterministic world construction from seed + `WorldConfig`; hard resource
    limits enforced by `Validate` (world ≤ 4000², ≤ 5,000 organisms, ≤ 2,000
    food patches, …).
  - Stable tick order: food regrowth → perception → movement → consumption →
    metabolism → reproduction → ageing/death.
  - Energy-conserving economy: food gain, baseline + movement costs, and
    reproduction as an energy *transfer*, all attributable.
  - Lineage (parent, generation), cause of death, extinction events, sampled
    metrics, bounded event log, seasonal regrowth.
  - Canonical state hash for determinism tests; JSON snapshots with engine
    version check, 64 MiB size cap and full state validation on import.
  - Five experiment presets.
- **Persistence** (`internal/storage`): SQLite (pure Go, no CGO) for runs,
  snapshots, sampled metrics and events; transactional snapshot saves; run
  rehydration on startup; autosave every 1,000 ticks.
- **Application layer** (`internal/app`): run lifecycle (create/start/pause/
  step/reset/save), speed control, persistence coordination.
- **HTTP API** (`internal/api`, stdlib only): health, presets, runs CRUD,
  start/pause/step/reset, compact render snapshots, organism detail, metrics,
  events, save, JSON/CSV export, SSE stream, SPA serving with CSP. Structured
  error codes; validated numeric inputs.
- **Web UI** (`web/`, React + TypeScript + Vite + Canvas 2D): dark scientific
  console per the blueprint palette; world canvas with grid, food, organisms,
  hover tooltip, click selection, zoom/pan/reset; organism inspector (energy,
  derived health, traits, lineage, recent events); transport bar (start, pause,
  step, reset with confirmation, speed, save); analytics (population, births/
  deaths, energy, food, trait averages, speed histogram, event timeline);
  experiments (preset cards with exact parameter diffs, seed entry, launch);
  organisms census table; settings (engine limits, exports, scientific status).
- **CLI**: `demo` (text/JSON/CSV), `serve`, `version`.
- **Docs**: product spec, architecture, normative simulation rules, API
  contract, decision log, commit plan.

### Verification

- `go test ./...` green across simulation, storage, app, api, config, CLI.
- Determinism proven: identical seed+config reproduces identical state hashes
  at checkpoints and after snapshot restore.
- UI verified in a real headless browser: world renders, simulation runs,
  pause/step work, census selection populates the inspector, no console errors.
- Engine throughput measured: ~0.55 ms/tick at 1,000 organisms (well above the
  interactive target), spatial food query ~100 ns.

### Known limitations

- Herbivore-only V1 (no predators); species is a founding-lineage label.
- Single in-process run store; no accounts, cloud sync or multiplayer.
- Educational sandbox: simplified rules, not a validated model of biology.
