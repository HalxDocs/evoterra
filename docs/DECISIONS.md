# EvoTerra — Decision Log

Record important choices and why (blueprint §12). Newest first.

## 2026-12-22 — Plugins are Go interfaces, not user scripts

The "plugin/modding API" is a compile-time Go extension point
(`simulation.Plugin` with fixed hooks: tick start, birth, death, tick end).
User-supplied scripts are explicitly out of scope (security boundary), and a
Go interface keeps the engine free of any interpreter. Determinism is a
product guarantee, so the contract requires plugins to be read-only and
deterministic; a read-only plugin is hash-tested to leave the world
bit-identical. Plugins are code, not state: snapshots do not persist them.
`examples/conservation` is the reference consumer.

## 2026-12-22 — Shutdown cancels request contexts

`http.Server.Shutdown` does not cancel active request contexts, and an SSE
stream never finishes on its own, so a naive graceful shutdown always waited
for the deadline. The server's `BaseContext` is now a cancellable context;
shutdown cancels it first (streams end), then drains with a 5s cap, then
force-closes as a last resort. Ctrl-C always exits 0.

## 2026-12-22 — Bounded in-memory history and snapshot retention

Long runs must not grow without limit (blueprint §9). In-memory metrics are
capped at 100k samples, dropping the oldest quarter in one amortised copy;
SQLite keeps only the newest five snapshots per run. Persistence is the
durable record of experiments; the live window is for the UI and replay.

## 2026-12-22 — Server timeouts: WriteTimeout deliberately zero

`ReadHeaderTimeout` (5s), `ReadTimeout` (30s) and `IdleTimeout` (120s) protect
the local API from slow clients. `WriteTimeout` stays 0 because the SSE
snapshot stream is intentionally long-lived; a write deadline would kill it.
Graceful shutdown drains requests on SIGINT/SIGTERM.

## 2026-12-22 — Interactive sweep bounds differ from engine bounds

The engine can sweep 1,000 seeds × 100,000 ticks for offline work, but the
HTTP endpoint caps at 20 seeds × 2,000 ticks so one request always answers
quickly on a laptop and cannot be used as a denial-of-service knob.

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
