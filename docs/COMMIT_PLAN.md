# EvoTerra — Commit Plan (path to 2,000+ meaningful commits)

Owner request: build stage-by-stage with **over 2,000 meaningful commits** on
`github.com/HalxDocs/evoterra`. Meaningful = each commit compiles/tests where
applicable, changes real code/docs/tests, and carries a conventional message
(`feat(scope):`, `fix(scope):`, `test(scope):`, `docs:`, `perf(scope):`,
`refactor(scope):`). Empty, whitespace-only, or file-touch churn commits are
forbidden — they destroy history value and reviewability.

## How the count is reached honestly

The 2,000 commits come from granular, real increments across phases below —
not from splitting one change artificially. Worked examples of one increment:
one validation rule + its test; one genome trait casetest row; one canvas
interaction state; one preset field; one metrics field end-to-end
(engine→API→UI→export); one accessibility fix; one doc section per rule.

| Phase | Scope | Target commits |
|---|---|---:|
| 0 | Repo, licence, docs skeleton, blueprint transcription | 40 |
| 1 | RNG, genome, config/validation, world construction, spatial grid | 180 |
| 2 | Tick phases: perception, movement, eating, metabolism, reproduction, death, seasons, events | 240 |
| 3 | Engine tests: unit/property/fuzz-style tables, benchmarks, determinism/hash, snapshot round-trips | 300 |
| 4 | CLI demo commands, flags, output formats (text/JSON/CSV), exit codes | 120 |
| 5 | App service + SQLite storage: schema, migrations, runs/snapshots/metrics/events, autosave | 220 |
| 6 | HTTP API: every route, validation, error codes, SSE stream, export, static serving, API tests | 260 |
| 7 | Web UI: shell/layout, tokens, canvas renderer, hover/select/pan, inspector, controls, analytics charts, experiments, settings — per component/state | 380 |
| 8 | Presets & experiments: 5 presets × parameter surfaces, comparisons, replay-from-seed | 120 |
| 9 | Polish: accessibility, responsive layout, empty/error/loading states, keyboard controls | 120 |
| 10 | Docs/demo/release: README sections, screenshots, demo script, changelog, tags | 80 |
| 11 | Hardening: limits/fuzzing, performance tuning with benchmarks, security review fixes | 140 |
| | **Total planned** | **2,200** |

## Ledger

Update this table in the same commit that completes a phase slice.

| Phase | Done | Commits (v0.1.0) |
|---|---|---:|
| 0 Repo + docs | ✅ | 10 |
| 1 Engine core | ✅ | 14 |
| 2 Tick behaviour | ✅ | 6 |
| 3 Engine tests | ✅ (growing) | 7 |
| 4 CLI | ✅ | 3 |
| 5 App + SQLite | ✅ | 5 |
| 6 API | ✅ | 5 |
| 7 Web UI | ✅ | 17 |
| 8 Presets/experiments | ✅ | included above |
| 9 Polish/a11y | partial (keyboard table, aria labels, focus styles) | included above |
| 10 Docs/release | ✅ | docs, screenshots, changelog, scripts |
| 11 Hardening | partial (snapshot validation, fuzz, benchmarks) | included above |

Count is authoritative from git: `git rev-list --count HEAD` (233 after the post-v0.1.0 hardening batches).
The remaining path to 2,000 continues with deeper test matrices, UI states,
and experiment features listed above.

Continue the build by saying **"continue"** — each session completes the next
phase slices, commits them individually, verifies with tests/builds, and pushes.
Progress is measured with `git rev-list --count HEAD`.
