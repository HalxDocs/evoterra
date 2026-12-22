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

// Distinct species colours, indexed by the numeric suffix of "sp-N".
// Colour is never the only signal: labels appear in the inspector, table and
// tooltip, and the selected organism keeps its mint ring.
const SPECIES_COLORS = ['#35D07F', '#8BE8B0', '#E5B85C', '#F07869', '#6FA8F0', '#E8A84B', '#B98BE8'];

export function speciesColor(speciesId: string): string {
  const n = Number.parseInt(speciesId.replace(/^sp-/, ''), 10);
  const index = Number.isFinite(n) && n > 0 ? n - 1 : 0;
  return SPECIES_COLORS[index % SPECIES_COLORS.length];
}
