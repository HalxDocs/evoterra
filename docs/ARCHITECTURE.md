# EvoTerra — Architecture

## Stack (blueprint §5)

| Layer | Technology | Reason |
|---|---|---|
| Simulation engine | Go (pure package) | Fast, explicit rules, easy distribution |
| Backend/API | Go `net/http` (stdlib) | Small first service, no heavy framework |
| Frontend | TypeScript + React + Vite | Fast iteration |
| Rendering | HTML Canvas 2D | Thousands of 2D entities without WebGL |
| Charts | Custom SVG (no chart dependency) | Population / trait time-series |
| Persistence | SQLite (`modernc.org/sqlite`, pure Go, no CGO) | Local-first, easy backup |
| Realtime | Polling + SSE stream (stdlib `text/event-stream`) | No websocket dependency needed for V1 |
| Packaging | Makefile + Go binary + web build | Simple local workflow |
| Testing | Go testing; browser build must compile | Engine correctness first |

Why not Python for the engine? Python suits future analysis/ML experiments;
Go keeps the core loop explicit and equally testable today.

## High-level architecture

```
Browser UI (React/TS) ──HTTP commands + SSE snapshots──▶ Go API / app layer
                                                              │
                                                              ▼
                    Simulation engine (pure Go, internal/simulation)
                    world state · organisms/genomes · tick scheduler
                    behaviour · reproduction/mutation · metrics · events
                                                              │
                                                              ▼
                    Persistence (SQLite) — runs · snapshots · metrics · events
```

## Architectural rules (enforced by package boundaries)

1. `internal/simulation` must not import HTTP, SQLite, React, or UI packages.
2. Engine is deterministic for a given seed + config + engine version.
3. API validates commands; storage persists; UI only renders snapshots.
4. Single simulation loop per run — never a goroutine per organism.
5. Stable iteration order (slice order by creation/ID); never let Go map
   iteration or goroutine scheduling change results.
6. Explicit interfaces only where they reduce coupling.

## Repository structure (blueprint §6)

```
evoterra/
├── README.md LICENSE Makefile .gitignore .env.example
├── docs/            PRODUCT_SPEC ARCHITECTURE SIMULATION_RULES API DECISIONS COMMIT_PLAN
├── cmd/evoterra/    main.go (CLI: demo / serve / version)
├── internal/
│   ├── simulation/  world tick organism genome behaviour resources
│   │                reproduction mutation metrics rng spatial snapshot presets hash
│   ├── app/         run lifecycle orchestration (start/pause/step/reset/save)
│   ├── api/         routes handlers middleware validation SSE stream
│   ├── storage/     SQLite schema, runs/snapshots/metrics/events
│   └── config/      env configuration (localhost bind default)
├── web/             package.json index.html src/{app,components,features,hooks,lib,styles,types}
├── migrations/      SQL migrations (embedded by storage package)
└── scripts/         developer helpers
```

## Package responsibilities

| Package | Responsibility |
|---|---|
| `simulation` | Pure domain rules, deterministic state transitions |
| `app` | Start/pause/reset orchestration, run lifecycle |
| `api` | HTTP routes, validation, SSE snapshot stream |
| `storage` | SQLite persistence and migrations |
| `config` | Environment/application configuration |
| `web/features/world` | Canvas rendering and interactions |
| `web/features/inspector` | Selected organism details and lineage |
| `web/features/analytics` | Charts, metrics, event timeline |

## Build order (blueprint)

1. Deterministic engine, no UI → 2. Test movement/energy/eat/reproduce/die →
3. Browser visualizer + controls → 4. Snapshots/replay/metrics →
5. Polish + reproducible demo.
