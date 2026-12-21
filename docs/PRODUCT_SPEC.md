# EvoTerra — Product Specification

> Source of truth: HALX LAB / EXPERIMENT 001 blueprint (PDF supplied by product owner).
> EvoTerra is an educational, exploratory artificial-life sandbox. Its rules are
> deliberately simplified and are **not** a validated model of real organisms,
> ecology, or evolution. Treat all results as simulation outcomes tied to a
> reproducible seed + configuration + engine version.

## 1. Product definition

EvoTerra is a local-first artificial-life laboratory. Users create a world, seed
it with organisms and resources, then observe how populations change over
simulated time. Every organism has measurable traits, actions, energy changes,
lineage, and a cause of death.

- **Product promise:** "Create a world. Seed life. Observe what emerges."
- **Name:** EvoTerra · **Descriptor:** Artificial Life Laboratory
- **Primary users:** curious builders, developers learning Go/simulation,
  educators/students exploring selection, hobbyist researchers.

### Core design principles

| Principle | Implementation consequence |
|---|---|
| Explainable rules | Show why an organism moved, ate, reproduced or died (events). |
| Observable systems | Expose population, energy, births, deaths, trait distributions. |
| Deterministic runs | Same seed + same configuration ⇒ same result (hash-tested). |
| Local-first | Runs on one laptop, no cloud account. |
| Simple before intelligent | Explicit rules + mutation before neural nets/LLMs. |
| Experiment, don't overclaim | Label results as simulation outcomes only. |

### Non-goals for V1

No LLM-driven organisms/chatbot, no real-world biological claims, no
multiplayer/accounts/cloud hosting, no 3D/complex physics, no unbounded
world size or speed. EvoTerra is **not** OpenClaw or a chat agent; V1 needs no
LLM, external AI API, shell access, or paid model.

## 2. Version 1 scope & user experience

Main journey: land on World Lab → choose a preset (Balanced Meadow, Scarce
Resources, Predator Introduction*) → Start → organisms move/eat/reproduce/die →
click an organism to inspect → pause/step/speed → Analytics → save/export.
(*Predators are a post-V1 idea; V1 presets are the five in §4 of the blueprint.)

### Must-have V1

| Area | Requirement |
|---|---|
| World | 2D bounded world, configurable size, food patches |
| Organisms | Energy, age, speed, vision, metabolism, efficiency, genome |
| Behaviour | Move, seek food, consume, reproduce, age, die |
| Evolution | Inherited traits with small random mutations |
| Controls | Start, pause, step, reset, speed slider, seed display |
| Inspection | Click organism → state + inherited traits + lineage |
| Analytics | Population, births, deaths, avg energy, trait distribution |
| Persistence | Save/load configuration and snapshots locally |
| Export | Run configuration + CSV/JSON metrics |

### Should-have if time allows

Multiple species colours, event timeline, experiment presets, replay by
seed+config. **Do not add yet:** predators, neural networks, accounts, cloud
sync, 3D, modding SDK, user scripts.

## 3. Resource limits (blueprint §10)

World 800×600 default · initial organisms 100 · max organisms 5,000 (hard cap)
· food patches ≤ 2,000 · local bind `127.0.0.1` · autosave every 1,000 ticks.
All limits are enforced in `WorldConfig.Validate`.
