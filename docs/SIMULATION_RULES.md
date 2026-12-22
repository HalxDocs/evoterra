# EvoTerra — Simulation Rules (normative)

Exact rules implemented by `internal/simulation`. If code and this document
disagree, fix one of them in the same commit and add a test.

## Time & determinism

- Discrete ticks. Wall-clock time never drives simulation truth; the app layer
  decides how many ticks run per second, rules per tick never change with speed.
- All randomness comes from the world's seeded PRNG (`RNG`, PCG32 with explicit
  64-bit state). No global `math/rand`, no map iteration affecting outcomes,
  no goroutine scheduling affecting outcomes.
- A run = seed + complete `WorldConfig` + engine version (`EngineVersion`).
  `World.Hash()` (FNV-1a over a canonical encoding) must be identical for
  identical runs at the same tick — covered by `TestDeterminism`.

## World

Rectangular 2D area in world units: `0 <= x <= Width`, `0 <= y <= Height`.
Organisms and food are clamped inside bounds after every move/placement.
Defaults/limits (blueprint §10): 800×600, max organisms 5,000, food patches
≤ 2,000. Invalid configs are rejected by `WorldConfig.Validate`.

## Organism & genome

Genome v1 traits (starting value · allowed range):

| Trait | Start | Range |
|---|---|---|
| speed (units/tick) | 0.7 | 0.2–1.5 |
| vision (search radius) | 7.0 | 2.0–15.0 |
| metabolism (energy/tick) | 0.15 | 0.05–0.5 |
| efficiency (energy/food unit) | 1.0 | 0.5–2.0 |
| reproduction_threshold | 65 | 40–100 |
| max_age (ticks) | 900 | 200–2000 |
| mutation_rate | 0.08 | 0.0–0.25 |

Organism: monotonic `ID`, `ParentID` (0 = founder), `Generation`, position,
`Energy` (0..`EnergyCapacity`=100), `Age`, `Genome`, `Alive`, `CauseOfDeath`,
`SpeciesID` (founding lineage label, e.g. `sp-1`).

## Energy economy (no hidden creation)

Every gain/loss is attributable to exactly one source:

- **Food gain** `= food_eaten × efficiency`, capped at capacity. Food patches
  decrease by `food_eaten` (external input is food regrowth, tracked in metrics).
- **Baseline cost** `= metabolism` per tick.
- **Movement cost** `= distance_moved × MovementCostFactor (0.10) × metabolism × 10`
  i.e. `distance × metabolism` with the configured factor — see `WorldConfig`.
  Concretely: `movementCost = distanceMoved * cfg.MovementCostFactor * genome.Metabolism * 10`.
- **Reproduction cost**: parent pays `ReproductionCost` (25) energy; offspring
  starts with that same 25 energy (energy is transferred, not created).

An organism may never exceed capacity, and energy never goes negative in
stored state: `energy <= 0` means death this tick (see Death).

## Tick order (stable every tick)

1. **Regrowth** — each food patch regains `FoodRegrowthPerTick`, capped at its
   capacity; seasonal factor applies when `SeasonPeriod > 0`.
2. **Spatial index rebuild** — food grid rebuilt from current positions.
3. For each living organism **in ID order**:
   a. Perception: nearest food patch with `Amount > 0` within `vision`.
   b. Decision: target that patch; if none, wander — turn the organism's
      persistent `Heading` by one seeded draw in [-0.6, 0.6] rad and travel
      that way (ballistic search; a fresh random angle per tick would be a
      slow random walk that rarely reaches dispersed patches in one lifetime).
   c. Movement: move toward target by at most `speed`; clamp to bounds.
   d. Consumption: if within `EatRadius` (1.5) of target patch, eat up to
      `EatPerTick` (2.0) food units.
   e. Metabolism: deduct baseline + movement costs.
   f. Reproduction: if `Energy >= reproduction_threshold`, `Age >= MinReproAge`,
      population `< MaxOrganisms`: create offspring at parent position clamped
      in-bounds, inherited+mutated genome, `Generation+1`; transfer cost energy.
      Offspring do not act until the next tick.
   g. Ageing: `Age++`.
4. **Death sweep** — `Energy <= 0` → `CauseOfDeath=starvation`;
   `Age > max_age` → `old_age`. Dead organisms are removed from the living
   slice (their final record is emitted as a `died` event) — one consistent rule.
5. **Tick counter++**, metrics sampled every `MetricsEveryNTicks`, events
   appended to the bounded event log (oldest dropped when full).

Random draws happen in a fixed order per organism (one wander-turn draw only
when no food is visible; mutation draws only on reproduction), which is what
makes replays bit-identical.

Birth events carry `gen=N` and, when traits actually changed, `mut=trait,…`
listing the mutated trait names. This is explanatory metadata only: it is
derived from the same draws that produced the child genome and never affects
the simulation stream.

## Inheritance & mutation

Offspring genome = copy of parent genome. For each mutable trait, with
probability `mutation_rate` (the *parent's* rate, itself mutated afterwards),
apply a perturbation of ±10% of that trait's allowed range width, then clamp
to range. `mutation_rate` mutates like other traits. Founders (`Generation 0`,
`ParentID 0`) start from the default genome, optionally jittered by seed when
`FounderJitter` is enabled (default preset behaviour: founders carry the exact
default genome so experiments are comparable).

## Neural controllers (V2.0, optional)

With `NeuralControllers: true` each organism carries a 16-weight brain
(8 inputs × 2 outputs) instead of using the hand-written movement policy:

- Inputs (normalised): bias 1; target direction (dx, dy unit vector, zero when
  nothing is in sight); target distance / vision (1 when nothing is in sight);
  energy / capacity; age / max_age; cos(heading); sin(heading). The target is
  the nearest prey for carnivores, otherwise the nearest food patch.
- Outputs: `turn = tanh(Σ w₀ⱼ·xⱼ) · π/4` (at most 45°/tick) and
  `thrust = sigmoid(Σ w₁ⱼ·xⱼ) · speed`.
- Weights are clamped to [-5, 5]. Founders draw 16 uniform values from the
  world RNG (only in this mode, so other modes keep their exact RNG stream).
- Offspring inherit a copy with each weight perturbed with probability
  `mutation_rate` by ±0.1 (fixed index order), then clamped.
- Eating, predation, metabolism, reproduction and death are unchanged; the
  brain only replaces the movement decision. Brains are included in the state
  hash and snapshots (validated on import: 16 finite weights in range).

`NeuralControllers: false` (default) runs the rule-based policy and is
bit-identical to earlier engine versions.

## Diets and predation (V1.1)

Organisms have an inherited `diet`: empty = herbivore (default), `"carnivore"`
= predator. `WorldConfig.Carnivores` (0 default, ≤ 500) seeds carnivore
founders with the same genome distribution as herbivores; with 0 carnivores
no extra random draws happen and herbivore-only runs are bit-identical to V1.

Per tick, in the same stable order as everything else:

- A carnivore perceives the nearest living herbivore within `vision`
  (prey spatial index, built only while carnivores exist).
- It moves toward it at most `speed`; if within `EatRadius` after moving, the
  prey is marked killed.
- Energy transfer: predator gains `prey_energy × min(efficiency, 1.0)`,
  capped at `EnergyCapacity`. Predation therefore never creates energy, and
  the prey's remaining energy dissipates on death (like starvation waste).
- A prey killed earlier in the tick does not act later in that tick
  (organisms are processed in slice order), and can be killed only once.
- Death precedence in the sweep: predation → starvation → old age.
  Predation deaths are logged as `died` with `cause=predation` and `by=#id`.
- Diet is inherited on reproduction exactly like any lineage trait.

Metrics record `herbivores` and `carnivores` counts per sample.

## Species (basic classification)

Founders start as `sp-1`, whose reference genome is the first founder's
genome. On each birth, if `SpeciationThreshold` (normalised genome distance,
default 0.15; 0 disables) is exceeded by the distance to the **nearest**
registered species' founding genome, the child founds a new species
(`sp-N`, parent recorded, `speciation` event). Otherwise it joins the nearest
species. The registry is capped (`MaxSpecies`) and persisted in snapshots;
snapshots without species records (older saves) rebuild `sp-1` from the first
living organism. Species labels are descriptive only: they never change
behaviour, energy or survival rules.

## Events recorded

Lifecycle events only: `born` (with `gen=` and `mut=` details), `died` (with
cause), `speciation`, `extinct`, `season_shift`. Eating is **not** a global
event: it updates the organism's `last_action` and the `food_eaten` metrics.
Emitting every bite would flood the bounded window and evict the lifecycle
events the timeline and lineage depend on.

## Food

Patch: monotonic ID, position, `Amount`, `Capacity`. Placed deterministically
by seed at world creation (`FoodPatches` count, initial amount = capacity×0.8
unless configured). Eating never makes Amount negative.

## Metrics & events

Metrics history in memory is bounded (`maxMetricsSamples`, 100k by default:
the oldest quarter is dropped when full); persisted SQLite snapshots are the
durable record of long experiments.

Sampled metrics: tick, population, births/deaths (since last sample),
avg+median energy, food total, food eaten (since last sample), avg traits
(speed/vision/metabolism/efficiency). Events: `born`, `died` (with cause),
`ate` (throttled: only recorded when it is the organism's notable action —
implemented as events for birth/death/extinction plus per-organism last-action
tracking for the inspector), `extinct` when population reaches 0,
`season_shift` when the seasonal factor changes band.

## Presets

| Preset | Change vs default |
|---|---|
| Balanced Meadow | default config |
| Scarce Resources | fewer patches, low regrowth, smaller capacity |
| Fast World | many patches, high regrowth |
| High Mutation | founder mutation_rate 0.20 |
| Short Season | `SeasonPeriod=500`, deep seasonal food reduction |

## Known simplification

Herbivore-only V1. No predators, neural nets, health-as-separate-state
(health is derived/display only if shown), or fluid/complex physics.
