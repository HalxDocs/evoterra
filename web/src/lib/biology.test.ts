import { describe, expect, it } from 'vitest';
import { energyPct, health, speciesColor } from './biology';
import type { Organism } from '../types';

function organism(partial: Partial<Organism>): Organism {
  return {
    id: 1, parent_id: 0, generation: 0, species_id: 'sp-1', x: 0, y: 0,
    energy: 50, age: 0, alive: true, heading: 0,
    genome: {
      speed: 0.7, vision: 7, metabolism: 0.15, efficiency: 1,
      reproduction_threshold: 65, max_age: 900, mutation_rate: 0.08,
    },
    ...partial,
  };
}

describe('health', () => {
  it('is 0 for dead organisms and non-positive capacity', () => {
    expect(health(organism({ alive: false }), 100)).toBe(0);
    expect(health(organism({}), 0)).toBe(0);
  });

  it('stays within 0..100 and decreases with age at equal energy', () => {
    const young = health(organism({ energy: 50, age: 0 }), 100);
    const old = health(organism({ energy: 50, age: 800 }), 100);
    expect(young).toBeGreaterThan(0);
    expect(young).toBeLessThanOrEqual(100);
    expect(old).toBeLessThan(young);
    expect(old).toBeGreaterThanOrEqual(0);
  });

  it('increases with energy at equal age', () => {
    expect(health(organism({ energy: 90 }), 100)).toBeGreaterThan(health(organism({ energy: 10 }), 100));
  });

  it('clamps when energy exceeds capacity', () => {
    expect(health(organism({ energy: 1e9 }), 100)).toBe(100);
  });
});

describe('energyPct', () => {
  it('clamps to 0..100', () => {
    expect(energyPct(organism({ energy: 50 }), 100)).toBe(50);
    expect(energyPct(organism({ energy: -5 }), 100)).toBe(0);
    expect(energyPct(organism({ energy: 500 }), 100)).toBe(100);
    expect(energyPct(organism({}), 0)).toBe(0);
  });
});

describe('speciesColor', () => {
  it('maps species suffixes to distinct stable colours', () => {
    expect(speciesColor('sp-1')).toBe(speciesColor('sp-1'));
    expect(speciesColor('sp-1')).not.toBe(speciesColor('sp-2'));
    expect(speciesColor('sp-3')).not.toBe(speciesColor('sp-2'));
  });

  it('cycles for long-lived registries and tolerates malformed labels', () => {
    expect(speciesColor('sp-8')).toBe(speciesColor('sp-1')); // 7-colour cycle
    expect(speciesColor('')).toBe(speciesColor('sp-1'));
    expect(speciesColor('garbage')).toBe(speciesColor('sp-1'));
  });
});
