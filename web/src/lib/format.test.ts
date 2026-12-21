import { describe, expect, it } from 'vitest';
import { clamp, fmt, mean, pct, shortId } from './format';

describe('format helpers', () => {
  it('fmt renders fixed digits and a dash for non-finite values', () => {
    expect(fmt(1.2345)).toBe('1.23');
    expect(fmt(1.2345, 3)).toBe('1.234');
    expect(fmt(NaN)).toBe('—');
    expect(fmt(Infinity)).toBe('—');
  });

  it('pct clamps into 0..100 and handles zero totals', () => {
    expect(pct(0.5, 1)).toBe(50);
    expect(pct(-1, 10)).toBe(0);
    expect(pct(99, 10)).toBe(100);
    expect(pct(5, 0)).toBe(0);
  });

  it('clamp bounds values', () => {
    expect(clamp(5, 0, 1)).toBe(1);
    expect(clamp(-5, 0, 1)).toBe(0);
    expect(clamp(0.5, 0, 1)).toBe(0.5);
  });

  it('mean averages and handles empty input', () => {
    expect(mean([2, 4, 6])).toBe(4);
    expect(mean([])).toBe(0);
  });

  it('shortId prefixes the id', () => {
    expect(shortId(42)).toBe('#42');
  });
});
