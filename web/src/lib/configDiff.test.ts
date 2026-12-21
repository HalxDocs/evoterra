import { describe, expect, it } from 'vitest';
import { diffConfig } from './configDiff';
import type { WorldConfig } from '../types';

function baseConfig(): WorldConfig {
  return {
    width: 800, height: 600, initial_organisms: 100, max_organisms: 5000,
    food_patches: 120, food_capacity: 50, food_regrowth_per_tick: 0.2,
    energy_capacity: 100, start_energy: 50, reproduction_cost: 25,
    min_repro_age: 20, movement_cost_factor: 0.1, eat_radius: 1.5,
    eat_per_tick: 2, metrics_every_n_ticks: 10, season_period: 0,
    season_min_factor: 0.25,
    founder_genome: {
      speed: 0.7, vision: 7, metabolism: 0.15, efficiency: 1,
      reproduction_threshold: 65, max_age: 900, mutation_rate: 0.08,
    },
    founder_jitter: false,
  };
}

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
