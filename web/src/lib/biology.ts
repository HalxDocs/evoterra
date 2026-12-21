// Display-only derived biology helpers. These mirror presentation formulas
// from the engine docs (SIMULATION_RULES.md); they never drive simulation.
import type { Organism } from '../types';

/** Derived vitality 0–100, same display formula as the Go engine. */
export function health(o: Organism, energyCapacity: number): number {
  if (!o.alive || energyCapacity <= 0) return 0;
  const energyFrac = o.energy / energyCapacity;
  const ageFrac = o.genome.max_age > 0 ? 1 - o.age / o.genome.max_age : 1;
  return Math.max(0, Math.min(100, 100 * (0.7 * energyFrac + 0.3 * Math.max(0, ageFrac))));
}

/** Energy as a percentage of capacity, clamped for bars. */
export function energyPct(o: Organism, energyCapacity: number): number {
  return energyCapacity > 0 ? Math.max(0, Math.min(100, (o.energy / energyCapacity) * 100)) : 0;
}
