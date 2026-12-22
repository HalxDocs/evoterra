// Package simulation is EvoTerra's pure domain engine: a deterministic,
// discrete-time artificial-life world of organisms with heritable genomes,
// regenerating food and an explicit energy economy.
//
// The package depends only on the standard library (no HTTP, storage or UI)
// and every rule is reproducible from a seed plus a WorldConfig: all
// randomness comes from the world-owned PCG32 generator, iteration order is
// stable, and no goroutine scheduling can affect outcomes.
//
// The normative rule set (tick order, energy equations, mutation ranges,
// death rules, speciation) lives in docs/SIMULATION_RULES.md at the
// repository root. If code and document disagree, fix both in one commit.
package simulation
