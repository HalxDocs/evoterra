// Pure series helpers for analytics charts (kept out of components so they
// are unit-testable without a DOM).

/** Evenly reduce a series to at most `max` points, always keeping the last. */
export function downsample<T>(xs: T[], max: number): T[] {
  if (max <= 0 || xs.length <= max) return xs;
  const stride = Math.ceil(xs.length / max);
  return xs.filter((_, i) => i % stride === 0 || i === xs.length - 1);
}

/** Count values into `buckets` equal-width bins over [min, max]; out-of-range values clamp. */
export function histogram(values: number[], min: number, max: number, buckets = 10): number[] {
  const counts = new Array(buckets).fill(0) as number[];
  const span = max - min;
  for (const v of values) {
    const frac = span > 0 ? (v - min) / span : 0;
    const i = Math.min(buckets - 1, Math.max(0, Math.floor(frac * buckets)));
    counts[i] += 1;
  }
  return counts;
}

/** Bucket start labels for a histogram, formatted to two decimals. */
export function histogramLabels(min: number, max: number, buckets = 10): string[] {
  const span = max - min;
  return Array.from({ length: buckets }, (_, i) => (min + (i / buckets) * span).toFixed(2));
}
