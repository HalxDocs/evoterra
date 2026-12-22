import { describe, expect, it } from 'vitest';
import { downsample, histogram, histogramLabels } from './series';

describe('downsample', () => {
  it('returns the input unchanged when already small enough', () => {
    const xs = [1, 2, 3];
    expect(downsample(xs, 10)).toBe(xs);
  });

  it('reduces to at most max points and keeps the last point', () => {
    const xs = Array.from({ length: 1000 }, (_, i) => i);
    const out = downsample(xs, 100);
    expect(out.length).toBeLessThanOrEqual(101);
    expect(out.at(-1)).toBe(999);
    expect(out[0]).toBe(0);
  });

  it('handles max <= 0 by returning everything', () => {
    expect(downsample([1, 2, 3], 0)).toEqual([1, 2, 3]);
  });
});

describe('histogram', () => {
  it('counts all values into buckets', () => {
    const counts = histogram([0.2, 0.2, 0.75, 1.5], 0.2, 1.5, 10);
    expect(counts.reduce((a, b) => a + b, 0)).toBe(4);
    expect(counts[0]).toBe(2); // 0.2 falls in the first bucket
    expect(counts[9]).toBe(1); // max value clamps into the last bucket
  });

  it('clamps out-of-range values instead of dropping them', () => {
    const counts = histogram([-100, 100], 0, 1, 4);
    expect(counts[0]).toBe(1);
    expect(counts[3]).toBe(1);
    expect(counts.reduce((a, b) => a + b, 0)).toBe(2);
  });

  it('handles a zero-width range without dividing by zero', () => {
    expect(histogram([5, 5], 5, 5, 3)).toEqual([2, 0, 0]);
  });
});

describe('histogramLabels', () => {
  it('produces bucket start labels', () => {
    expect(histogramLabels(0, 1, 4)).toEqual(['0.00', '0.25', '0.50', '0.75']);
  });
});
