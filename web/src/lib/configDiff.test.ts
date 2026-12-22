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

  it('recurses into the genome so each changed trait gets its own line', () => {
    const other = baseConfig();
    other.founder_genome.mutation_rate = 0.2;
    other.founder_genome.vision = 9;
    const diff = diffConfig(baseConfig(), other);
    expect(diff).toEqual([
      { key: 'founder_genome.vision', from: '7', to: '9' },
      { key: 'founder_genome.mutation_rate', from: '0.08', to: '0.2' },
    ]);
  });

  it('emits nothing for an unchanged genome', () => {
    expect(diffConfig(baseConfig(), baseConfig()).filter((d) => d.key.startsWith('founder_genome'))).toEqual([]);
  });

  it('detects boolean flips', () => {
    const other = baseConfig();
    other.founder_jitter = true;
    expect(diffConfig(baseConfig(), other)).toEqual([
      { key: 'founder_jitter', from: 'false', to: 'true' },
    ]);
  });
});
