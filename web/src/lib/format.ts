// Small formatting helpers shared across the UI.

export const fmt = (v: number, digits = 2): string =>
  Number.isFinite(v) ? v.toFixed(digits) : '—';

export const pct = (v: number, total: number): number =>
  total > 0 ? Math.max(0, Math.min(100, (v / total) * 100)) : 0;

export const shortId = (id: number): string => `#${id}`;

export const clamp = (v: number, lo: number, hi: number): number =>
  Math.min(hi, Math.max(lo, v));

/** Mean of a numeric array (0 for empty input). */
export const mean = (xs: number[]): number =>
  xs.length === 0 ? 0 : xs.reduce((a, b) => a + b, 0) / xs.length;
