# Contributing to EvoTerra

Thanks for helping. EvoTerra is a local-first artificial-life sandbox; the
blueprint-derived docs in `docs/` are the source of truth.

## Setup

```sh
# Go >= 1.22 (go.mod pins the toolchain)
go test ./...                  # engine, storage, app, API, CLI, config

# Frontend (Node >= 20)
cd web && npm install
npm test                       # Vitest: lib, hooks and component tests
npm run build                  # strict TypeScript + Vite production build
```

`./scripts/check.sh` runs the whole gate: gofmt check, `go vet`, Go tests and
the web build (when `web/node_modules` exists).

## Ground rules

1. **Determinism first.** The simulation must stay reproducible from
   seed + `WorldConfig` + engine version. Never use global randomness, map
   iteration that affects outcomes, or goroutine scheduling in rules.
   If you intentionally change a rule, update the golden hash in
   `internal/simulation/regression_test.go`, regenerate
   `testdata/balanced-meadow-481029-500.{csv,json}`, and note it in
   `CHANGELOG.md` in the same commit.
2. **Keep the layers separate.** `internal/simulation` imports only the
   standard library and knows nothing about HTTP, SQLite or the UI. API
   handlers validate; the UI only renders snapshots.
3. **Rules and docs move together.** `docs/SIMULATION_RULES.md` is normative:
   if code and document disagree, fix both in one commit and add a test.
4. **Every bug gets a test.** Prefer a test that fails before the fix.
5. **Bounds are mandatory** for anything that can grow: inputs, imports,
   histories and registries all have documented caps (`WorldConfig.Validate`,
   `MaxSnapshotBytes`, `MaxSpecies`, metrics retention, snapshot retention).

## Commits

Conventional messages with a scope, one meaningful change per commit:

```
feat(web): add species filter to the census
fix(server): end SSE streams on shutdown
test(simulation): pin death-cause precedence
docs: record coverage evidence
perf(api): benchmark snapshot construction
```

Commits must build and pass tests. Never commit empty or "touch" commits to
inflate history; the commit plan (`docs/COMMIT_PLAN.md`) explains how the
project reaches its target count with real increments only.

## Where things live

| Path | Contents |
|---|---|
| `internal/simulation` | Rules, RNG, genome, snapshots, sweeps (pure Go) |
| `internal/app` | Run lifecycle orchestration |
| `internal/api` | HTTP routes, validation, SSE |
| `internal/storage` | SQLite persistence |
| `internal/config` | Environment configuration |
| `web/src` | React UI (features, hooks, lib, components) |
| `docs/` | Spec, architecture, rules, API, decisions, verification |

## Reporting results

Any claim about emergent behaviour must include the seed, configuration and
engine version so someone else can reproduce it exactly. Use
`export?format=config` to share a run's configuration file.
