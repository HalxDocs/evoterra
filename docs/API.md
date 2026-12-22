# EvoTerra — API

Base: `http://127.0.0.1:8080` (localhost only by default). All bodies JSON.
Errors: `{"code":"invalid_config","message":"..."}` with a stable code and
human-readable message; never a stack trace.

> Status: implemented (v0.1.0). `internal/api` tests enforce this contract.

| Method + route | Purpose |
|---|---|
| `GET /api/health` | Liveness + engine version |
| `POST /api/runs` | Create run from preset/configuration and seed |
| `POST /api/runs/import` | Restore a run from an engine state document (body = `GET …/state` output, ≤ 64 MiB) |
| `GET /api/runs` | List saved/active runs |
| `GET /api/runs/{id}` | Run metadata (status, seed, preset, tick, speed) |
| `POST /api/runs/{id}/start` | Start/resume (optional `{"ticks_per_second":30}`) |
| `POST /api/runs/{id}/pause` | Pause |
| `POST /api/runs/{id}/step` | Advance exactly one tick (body `{"ticks":1}`, max 1000) |
| `POST /api/runs/{id}/reset` | Reset to initial state (same seed+config) |
| `GET /api/runs/{id}/snapshot` | Compact render snapshot (organisms, food, tick) |
| `GET /api/runs/{id}/state` | Full restorable engine state (the import document) |
| `GET /api/runs/{id}/organisms/{oid}` | Single organism detail (inspector) |
| `GET /api/runs/{id}/lineage/{oid}` | Ancestor chain, nearest first (bounded by the event window) |
| `GET /api/runs/{id}/metrics` | Sampled metrics history |
| `GET /api/runs/{id}/events` | Event timeline |
| `POST /api/runs/{id}/save` | Persist a snapshot to SQLite |
| `GET /api/runs/{id}/export?format=json\|csv\|config` | Export run data: JSON summary (+ events, reproduce hint), metrics CSV, or a reusable `WorldConfig` file |
| `GET /api/runs/{id}/stream` | SSE stream of snapshots (`text/event-stream`, ~5/s) |
| `GET /api/presets` | List experiment presets with differing parameters |
| `POST /api/sweeps` | Run a bounded sweep (`preset`, `seeds` ≤ 20, `first_seed`, `ticks` ≤ 2000, optional `config` override) → per-seed rows + aggregates |

Create run request:

```json
{"name":"Meadow-01","preset":"balanced-meadow","seed":481029,"config":{}}
```

`config` is optional; when present it overrides preset fields and is fully
validated (`WorldConfig.Validate`). Unknown presets → `400 unknown_preset`.
Invalid dimensions/counts/ranges → `400 invalid_config`.

Snapshot shape (compact render state, not internal engine structs):

```json
{"run_id":"...","tick":421,"status":"running","seed":481029,
 "world":{"width":800,"height":600},
 "organisms":[{"id":7,"parent_id":3,"generation":2,"x":120.5,"y":88.0,
   "energy":73.2,"age":140,"alive":true,
   "genome":{"speed":0.71,"vision":7.2,"metabolism":0.15,"efficiency":1.01,
             "reproduction_threshold":65,"max_age":900,"mutation_rate":0.08}}],
 "food":[{"id":1,"x":10,"y":10,"amount":42.0,"capacity":50.0}],
 "counts":{"population":98,"births_total":12,"deaths_total":3}}
```

Principles: validate every numeric setting with safe upper limits; UI receives
compact snapshots, not whole engine state, on every frame.
