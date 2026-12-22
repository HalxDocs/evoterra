import { describe, expect, it } from 'vitest';
import { diffConfig } from './configDiff';
import { baseConfig } from '../test/fixtures';

describe('diffConfig', () => {
  it('returns nothing for identical configs', () => {
    expect(diffConfig(baseConfig(), baseConfig())).toEqual([]);
  });

  it('reports changed primitive parameters with old and new values', () => {
    const other = baseConfig();
    other.food_patches = 40;
    other.food_regrowth_per_tick = 0.05;
    const diff = diffConfig(baseConfig(), other);
    expect(diff).toEqual([
      { key: 'food_patches', from: '120', to: '40' },
      { key: 'food_regrowth_per_tick', from: '0.2', to: '0.05' },
    ]);
  });

  it('detects nested genome changes as a JSON pair', () => {
    const other = baseConfig();
    other.founder_genome.mutation_rate = 0.2;
    const diff = diffConfig(baseConfig(), other);
    expect(diff).toHaveLength(1);
    expect(diff[0].key).toBe('founder_genome');
    expect(diff[0].from).toContain('"mutation_rate":0.08');
    expect(diff[0].to).toContain('"mutation_rate":0.2');
  });

  it('detects boolean flips', () => {
    const other = baseConfig();
    other.founder_jitter = true;
    expect(diffConfig(baseConfig(), other)).toEqual([
      { key: 'founder_jitter', from: 'false', to: 'true' },
    ]);
  });
});
