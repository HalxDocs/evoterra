# EvoTerra — Artificial Life Laboratory

> **Create a world. Seed life. Observe what emerges.**
> HALX LAB · EXPERIMENT 001

EvoTerra is a local-first artificial-life simulator: deterministic organisms
with heritable genomes move, eat, reproduce, mutate, and die under explicit,
inspectable rules. It is an educational sandbox — **not** a validated model of
real biology. Every result is reproducible from seed + configuration.

## Quick start

Prerequisites: Go ≥ 1.22, Node ≥ 20 (frontend only), Make.

```sh
git clone https://github.com/HalxDocs/evoterra.git
cd evoterra

# 1. Headless demo (no UI, proves the engine):
go run ./cmd/evoterra demo --seed 481029 --ticks 500 --preset balanced-meadow

# 2. Full app (API + web UI):
make web-install && make web-build
go run ./cmd/evoterra serve            # http://127.0.0.1:8080
```

## Commands

| Command | What it does |
|---|---|
| `make test` | `go test ./...` |
| `make vet` | `go vet ./...` |
| `make build` | Build `bin/evoterra` |
| `make demo` | Headless 500-tick demo run |
| `go run ./cmd/evoterra sweep --seeds 10` | Batch the default preset across 10 seeds |
| `go run ./cmd/evoterra inspect state.json` | Summarise an exported state document |
| `make web-build` | Build the React frontend into `web/dist` |
| `make run` | Build web (if needed) + serve |

CLI: `evoterra demo [--seed N] [--ticks N] [--preset NAME] [--format text\|json\|csv]`,
`evoterra serve [--addr 127.0.0.1:8080]`, `evoterra version`.

Keyboard (in the app): `Space` start/pause · `S` step · `Esc` clear selection.

## How it works

- **Engine** (`internal/simulation`, pure Go): seeded PCG32 RNG owned by the
  world; stable tick order (regrowth → perception → movement → eating →
  metabolism → reproduction → ageing/death); energy is conserved through
  documented sources/sinks only. See `docs/SIMULATION_RULES.md`.
- **API** (`internal/api` + `internal/app`): runs CRUD, start/pause/step/reset,
  snapshots, metrics, events, SSE stream, export. See `docs/API.md`.
- **Persistence** (`internal/storage`): SQLite (pure Go, no CGO) — runs,
  snapshots, sampled metrics, events.
- **Web UI** (`web/`): React + TypeScript + Canvas 2D scientific console;
  dark palette (`#080D12`…`#35D07F`), Inter/JetBrains Mono per blueprint §7.

## Presets

Balanced Meadow · Scarce Resources · Fast World · High Mutation · Short Season
— each changes exactly the parameters listed in `docs/SIMULATION_RULES.md`.

## Screenshots

![EvoTerra demo: a Fast World run growing from 100 to 680 organisms](docs/demo.gif)

_Demo: Fast World, seed 746529 — the population spreads and grows over ~320 ticks._

| Running world | Organism inspector |
|---|---|
| ![World Lab with a running simulation](docs/screenshots/running-world.png) | ![Organisms census with inspector](docs/screenshots/organisms-inspector.png) |

Empty World Lab shell: `docs/screenshots/world-lab.png` · Analytics: `docs/screenshots/analytics.png` · Tablet layout: `docs/screenshots/tablet.png` · Multiple species: `docs/screenshots/species.png` · Run comparison: `docs/screenshots/compare.png` · Lineage tree: `docs/screenshots/lineage.png`.

## Determinism

Same seed + same configuration + same engine version ⇒ identical state hash
at every tick. `go test ./internal/simulation/` proves it.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `web build not found` in the server log | `make web-build` (needs Node ≥ 20), or run API-only and use `go run ./cmd/evoterra demo` |
| Port already in use | `go run ./cmd/evoterra serve --addr 127.0.0.1:8090` |
| UI shows `run_not_found` | The run lives in server memory: restarting `serve` keeps saved runs (SQLite) but not unsaved ones |
| Seed field is read-only during a run | By design — the seed identifies the run; create a new run to change it |
| `go test ./...` slow first time | The pure-Go SQLite driver compiles once and is then cached |
| Browser console shows a stale chunk 404 | Rebuild the UI (`make web-build`) and hard-refresh |

## Security boundaries

Binds `127.0.0.1` by default; no accounts, no telemetry, no user-code
execution; world/organism/food/size limits enforced in validation.

## Offline analysis

`tools/analysis/` has an optional, dependency-free Python script that
summarises exported metrics (population stats, extinction, trait trends) and
can plot when matplotlib is installed. See `tools/analysis/README.md`.

## Documentation

`docs/PRODUCT_SPEC.md` · `docs/ARCHITECTURE.md` · `docs/SIMULATION_RULES.md` ·
`docs/API.md` · `docs/DECISIONS.md` · `docs/EXPERIMENTS.md` · `docs/VERIFICATION.md` ·
`docs/COMMIT_PLAN.md` (stage-by-stage build plan toward 2,000+ meaningful commits).

## Roadmap

V1.0 is this release: 2D ecosystem, energy, food, reproduction, mutation,
analytics, snapshots. Planned after it (blueprint §13, not yet built):

| Version | Potential additions |
|---|---|
| V1.1 | ✅ Predators, multiple species, seasonal environments, lineage explorer |
| V1.2 | ✅ Batch experiments, compare runs, parameter sweeps, CSV export |
| V2.0 | ✅ Neural-network controllers, ✅ Python analysis tooling, ✅ plugin/modding API |
| V2.5 | 3D world, GPU acceleration or distributed batch simulations if justified |
| V3.0 | Hosted experiment sharing, classroom workspaces, research collaboration |

Monetization ideas (education packs, pro desktop analytics, hosted batch runs)
are hypotheses only; nothing is built or charged for.

## Licence

MIT — see `LICENSE`. HALX LAB © 2026.
