# EvoTerra — Decision Log

Record important choices and why (blueprint §12). Newest first.

## 2026-12-21 — Stage-by-stage build with a 2,000-commit ledger

- Build order follows the blueprint exactly: engine → tests → CLI → API →
  frontend → persistence/polish. No frontend before engine tests pass.
- Commits are deliberately small and meaningful (one behaviour/doc/test slice
  per commit). `docs/COMMIT_PLAN.md` maps the path to 2,000+ commits with real
  increments — empty/churn commits are explicitly rejected.
- The GitHub repo `HalxDocs/evoterra` is the remote; every stage is pushed.

## 2026-12-21 — Deterministic PRNG: PCG32 with explicit state

`internal/simulation.RNG` wraps a PCG32 generator whose full state is one
`uint64`, owned by the World. Snapshot/restore therefore restores the exact
random stream. We never use the global `math/rand` source.

## 2026-12-21 — Realtime transport: polling + SSE, no websocket library

Blueprint allows "WebSocket or polling initially". Stdlib SSE
(`text/event-stream`) gives push snapshots with zero new dependencies and
trivial reconnect semantics for a localhost tool. A websocket upgrade can be
added behind the same route later without breaking clients.

## 2026-12-21 — SQLite via modernc (pure Go, no CGO)

`modernc.org/sqlite` keeps `CGO_ENABLED=0` release builds and one-laptop
installs painless, matching the local-first requirement.

## 2026-12-21 — Charts: custom SVG, no chart library

Analytics needs only line/bar series; hand-rolled SVG keeps the bundle small
and dependency-free for a localhost tool.

## 2026-12-21 — Movement cost formula made explicit

Blueprint example: `distance × movement_cost_factor × metabolism`. With the
default factor (0.10) and ×10 normalisation documented in
`SIMULATION_RULES.md`, moving at speed 0.7 costs ≈0.105 energy/tick on top of
0.15 baseline — visible selection pressure without instant starvation.
Tune via `WorldConfig.MovementCostFactor`, never by hidden constants.
