// Shared test fixtures: one definition of the default config, an organism
// and a preset, so component tests cannot drift from each other.
import type { MetricsSample, Organism, Preset, Run, Snapshot, WorldConfig } from '../types';

export function baseConfig(): WorldConfig {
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

export function preset(name: string, label: string, config: WorldConfig = baseConfig()): Preset {
  return { name, label, description: `${label} description`, question: 'What emerges?', config };
}

export function organism(partial: Partial<Organism> = {}): Organism {
  return {
    id: 7, parent_id: 3, generation: 2, species_id: 'sp-1', x: 10, y: 10,
    energy: 50, age: 10, alive: true, heading: 0,
    genome: {
      speed: 0.7, vision: 7, metabolism: 0.15, efficiency: 1,
      reproduction_threshold: 65, max_age: 900, mutation_rate: 0.08,
    },
    ...partial,
  };
}

export function run(partial: Partial<Run> = {}): Run {
  return {
    id: 'r1', name: 'Meadow', preset: 'balanced-meadow', seed: 1, status: 'paused',
    speed: 30, tick: 10, population: 100,
    config: baseConfig(), engine_version: 'evoterra-engine/1',
    ...partial,
  };
}

export function snapshot(partial: Partial<Snapshot> = {}): Snapshot {
  return {
    run_id: 'r1', name: 'Meadow', preset: 'balanced-meadow', seed: 1,
    status: 'paused', speed: 30, tick: 10, engine_version: 'evoterra-engine/1',
    width: 800, height: 600, energy_capacity: 100,
    organisms: [], food: [], species: [],
    births_total: 0, deaths_total: 0, extinct: false,
    current_metrics: {} as MetricsSample, hash: '0',
    ...partial,
  };
}
