# EvoTerra — Experiments

Every result is reproducible from **seed + configuration + engine version**.
Share those three and anyone can regenerate your run exactly.

## Running an experiment

```sh
# Headless, one preset, fixed seed:
go run ./cmd/evoterra demo --preset balanced-meadow --seed 481029 --ticks 500

# Machine-readable (CSV metrics / JSON summary):
go run ./cmd/evoterra demo --preset scarce-resources --seed 7 --ticks 500 --format csv
```

Or in the app: **Experiments → Launch** (seed is editable per preset), then
watch the world, the inspector, and the analytics timeline.

## The five V1 presets

| Preset | What changes vs default | Question to observe |
|---|---|---|
| `balanced-meadow` | nothing (default) | Does the population stabilise? |
| `scarce-resources` | 40 patches, capacity 30, regrowth 0.05, 80 founders | Which traits correlate with survival? |
| `fast-world` | 300 patches, capacity 80, regrowth 0.80, 150 founders | How quickly can population grow? |
| `high-mutation` | founder mutation rate 0.20 | How much trait diversity emerges? |
| `short-season` | season period 500, min factor 0.10 | Can the population survive resource shocks? |

## Reproducibility checks in the repo

- `internal/simulation/regression_test.go` pins a golden state hash
  (`f0c86f18c00d8477` for seed 481029 · default config · 500 ticks) and
  cross-checks the invariants (population cap, energy bounds).
- `cmd/evoterra/main_test.go` regenerates `testdata/balanced-meadow-481029-500.csv`
  and `.json` byte-for-byte.
- Any intentional rule change must update the goldens **and** `CHANGELOG.md`
  in the same commit.

## Reading the metrics

| Column | Meaning |
|---|---|
| `population` | Living organisms at the sample tick |
| `births` / `deaths` | Events since the previous sample (not cumulative) |
| `avg_energy` / `median_energy` | Energy distribution |
| `food_total` | Regenerating food remaining in the world |
| `food_eaten` | Food consumed since the previous sample |
| `avg_speed` … `avg_efficiency` | Mean inherited traits |

Food regrowth is the world's **external energy input** and is tracked
separately (`food_regrown_total` in the JSON summary) so gains are never hidden.
