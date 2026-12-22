// Flat parameter diff between two world configs, used by the Experiments
// screen to show exactly which parameters a preset changes.
import type { Genome, WorldConfig } from '../types';

export interface ConfigDiff {
  key: string;
  from: string;
  to: string;
}

const fmtVal = (v: unknown): string => (typeof v === 'object' ? JSON.stringify(v) : String(v));

/** Diff two genomes field by field, emitting `founder_genome.<trait>` keys. */
function diffGenome(prefix: string, base: Genome, other: Genome): ConfigDiff[] {
  const out: ConfigDiff[] = [];
  for (const key of Object.keys(other) as (keyof Genome)[]) {
    if (base[key] !== other[key]) {
      out.push({ key: `${prefix}.${key}`, from: String(base[key]), to: String(other[key]) });
    }
  }
  return out;
}

export function diffConfig(base: WorldConfig, other: WorldConfig): ConfigDiff[] {
  const out: ConfigDiff[] = [];
  for (const key of Object.keys(other) as (keyof WorldConfig)[]) {
    const a = base[key];
    const b = other[key];
    if (key === 'founder_genome') {
      // Nested trait object: recurse so cards list "founder_genome.mutation_rate:
      // 0.08 → 0.2" instead of a wall of JSON.
      out.push(...diffGenome(key, a as Genome, b as Genome));
    } else if (typeof a === 'object' || typeof b === 'object') {
      if (JSON.stringify(a) !== JSON.stringify(b)) out.push({ key, from: fmtVal(a), to: fmtVal(b) });
    } else if (a !== b) {
      out.push({ key, from: fmtVal(a), to: fmtVal(b) });
    }
  }
  return out;
}
