# EvoTerra — Verification Record

Evidence that claims in the README/CHANGELOG were checked, not assumed.
Re-verify any time with `./scripts/check.sh`.

## Automated (Go)

| Check | Where | Result |
|---|---|---|
| Unit + integration tests, all packages | `go test ./...` | green |
| Race detector, all packages | `go test -race ./...` | green (~44 s) |
| Module tidiness | `go mod tidy -diff` | clean |
| Python analysis tests | `make py-test` | 9 passed |
| Plugin contract | `plugin_test.go`, `examples/conservation` tests | green |
| Neural controllers | `brain_test.go` (determinism, movement, inheritance, snapshots); browser: 101/101 organisms with 16-weight brains and inspector bars | green |
| Cross-package statement coverage | `make cover` | 89.6% |
| Static analysis | `go vet ./...` + `staticcheck -checks=all ./...` | clean |
| Determinism: same seed+config ⇒ same hash at checkpoints | `TestDeterminismSameSeedSameHashDifferentSeedDiffers` | green |
| Golden hash regression (seed 481029 · 500 ticks) | `TestGoldenDeterminismHash` = `f0c86f18c00d8477` | green |
| Snapshot round-trip + identical continuation | `TestSnapshotRoundTripPreservesHashAndContinuation` | green |
| Snapshot import hardening (size, engine, bounds) + fuzz corpus | `snapshot_test.go`, `FuzzUnmarshalSnapshot` | green |
| Genome clamp fuzz | `FuzzGenomeClampAlwaysValid` | 516k execs, no failures |
| World tick invariants fuzz | `FuzzWorldTickInvariants` | 27k execs, no failures |
| Golden experiment artifacts regenerate byte-identically | `TestGoldenArtifactsReproduce` (`testdata/*.csv/.json`) | green |
| Population cap / energy bounds invariants across seeds | `regression_test.go` | green |
| Autosave at the 1,000-tick boundary | `TestAutosaveEvery1000Ticks` | green |
| Autosave on pause + rebuilt flag | `TestPausePersistsProgress`, `TestLoadPersistedMarksRebuiltRuns`, `TestAPIMarksRebuiltRuns` | green |
| 5,000-tick soak with bounds/history caps | `TestSoakInvariants` | green |
| Concurrent API reads during stepping (race) | `TestAPIConcurrentReadsDuringStepping` | green |
| SSE stream advances after a step | `TestAPIStreamAdvancesAfterStep` | green |
| API metrics CSV == CLI golden CSV | `TestAPIExportCSVMatchesCLIGolden` | green |
| Every preset changes the trajectory | `TestPresetsProduceDistinctTrajectories` | green |
| Predation rules (kill once, no energy creation, diet inheritance, killed prey does not act, snapshot continuation) | `predation_test.go` | green |
| Predator world in the browser | 121 ticks → 20 carnivores, 136 herbivores, 8 predation deaths | verified |
| Durability across SIGTERM | manual: create run + save snapshot, `kill -TERM`, restart → run, snapshot, metrics and events all present; graceful shutdown logged | verified |
| Shutdown with an open SSE stream | manual: stream attached, `kill -TERM` → exits in 17 ms (was 5,088 ms + deadline error) | fixed & verified |

## Automated (frontend)

| Check | Command | Result |
|---|---|---|
| TypeScript strict compile | `cd web && npx tsc -b` | green |
| Frontend unit + component tests | `cd web && npm test` | 120 passed, 26 files (libs, hooks, screens incl. useRun, App, Analytics, Settings, TopBar, LeftRail, charts, FirstRun) |
| Production bundle | `cd web && npm run build` | green (173 kB JS, 55 kB gzip) |

## Browser QA (headless Chromium, no console errors)

| Flow | Verified |
|---|---|
| World Lab shell | renders, nav works, empty state shown |
| Launch preset → world | organisms and amber food render on canvas; grid and bounds correct |
| Start / pause / step | status pill RUNNING → PAUSED, tick advances exactly 1 on step |
| Keyboard | `Space` toggles, `S` steps, `Esc` clears selection |
| Organisms census → inspector | row selection shows energy 50/100, health 65, traits, lineage |
| Analytics | 6 SVG charts with live data, event timeline, trait selector |
| Replay from seed | new run at tick 0 with same seed |
| Multi-run switcher | 9 session runs listed, reopening an older run works |
| Trait histogram selector | switching to Vision updates the chart label |
| Lineage chain | gen-2 organism shows `#124 born t66` → `#19 founder` |
| Batch sweep panel | 4 Fast World seeds → 4 rows + extinction/mean chips |
| Replay from runs table | session run count 18 → 19 after replay |
| Customize parameters | mutation 0.2 launched → stored run config has 0.2 |
| First-run seeding | "Seed life" creates a run; canvas appears, status CREATED |
| Settings database footprint | row counts per table render from `/api/stats` |
| Speciation | forced-threshold run shows 7 species (`sp-1`…`sp-11`) rendered in distinct colours |
| Compare runs | two live runs charted side by side; 6 differing parameters listed |
| Event timeline filter | 3 type chips on a 300-tick run; filtering keeps only the chosen type |
| Lineage tree | gen-7 organism shows the ancestor path with birth ticks (`#33 → #216 t45 → #763 t229 → #1102`) |
| Snapshot import | exported state at tick 30 imported via the file picker → run "Imported · tick 30", PAUSED, seed 321, pop 184 |
| Import fidelity | imported run's state hash equals the original's (`17f425f8727d1d55`) — no uint64 precision loss |
| Download links | export anchors carry `href` + `download`, no nested interactive elements |
| Tablet 900×760 | rail collapses to 56 px icons, inspector stacks, no horizontal overflow |
| Debug overlay | draw latency ~1.2 ms, draw rate, entity counts |

Screenshots of the verified states live in `docs/screenshots/`.

Release smoke (one script, v0.3.0 build, zero console errors): first-run
seeding → CREATED; Space start → 36 ticks → Space pause → PAUSED; Step → tick
+1 exactly; census row → inspector with traits and lineage; Analytics → 6
charts + peak marker; Experiments sweep → 5 rows + aggregate summary.

## Performance (this laptop, Intel i5-8265U)

| Benchmark | Result |
|---|---|
| `TickOnce` with 1,000 organisms | ~0.55–0.59 ms/tick |
| `TickOnce` at the 5,000-organism cap | ~0.99 ms/tick (≈1,000 ticks/s) |
| State hash, ~2,000+ organisms | ~0.6 ms |
| Spatial food query | ~0.1 µs |
| Render snapshot (1,000 organisms, deep copy + hash) | ~1.1 ms, 225 KB |
| Tick with a speciation-heavy registry | ~1.4 ms/tick |

The blueprint's 1,000-organism interactive target is met with large headroom,
and the 5,000-organism hard cap still sustains ~1,000 ticks/s on this laptop
(measured with BenchmarkTick5kOrganisms; not a promise for other hardware).

## Not yet verified / known gaps

- No Playwright suite: browser QA is scripted with the in-app browser driver per change,
  while Vitest covers pure frontend logic.
- WebSocket transport not implemented (SSE + polling per `docs/DECISIONS.md`).
- Predator species, lineage explorer and batch parameter sweeps are post-V1.
- The 2,000-commit ledger is an ongoing multi-session build
  (`docs/COMMIT_PLAN.md`), not a finished claim.
