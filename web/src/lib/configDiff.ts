// Flat parameter diff between two world configs, used by the Experiments
// screen to show exactly which parameters a preset changes.
import type { WorldConfig } from '../types';

export interface ConfigDiff {
  key: string;
  from: string;
  to: string;
}

const fmtVal = (v: unknown): string => (typeof v === 'object' ? JSON.stringify(v) : String(v));

export function diffConfig(base: WorldConfig, other: WorldConfig): ConfigDiff[] {
  const out: ConfigDiff[] = [];
  for (const key of Object.keys(other) as (keyof WorldConfig)[]) {
    const a = base[key];
    const b = other[key];
    if (typeof a === 'object' || typeof b === 'object') {
      if (JSON.stringify(a) !== JSON.stringify(b)) out.push({ key, from: fmtVal(a), to: fmtVal(b) });
    } else if (a !== b) {
      out.push({ key, from: fmtVal(a), to: fmtVal(b) });
    }
  }
  return out;
}
