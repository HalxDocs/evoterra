// Types mirror the Go API DTOs (JSON is snake_case on the wire).

export interface Genome {
  speed: number;
  vision: number;
  metabolism: number;
  efficiency: number;
  reproduction_threshold: number;
  max_age: number;
  mutation_rate: number;
}

export interface Organism {
  id: number;
  parent_id: number;
  generation: number;
  species_id: string;
  x: number;
  y: number;
  energy: number;
  age: number;
  alive: boolean;
  genome: Genome;
  /** "carnivore" hunts other organisms; absent means herbivore. */
  diet?: string;
  /** 16 neural weights when the run uses neural controllers. */
  brain?: number[];
  last_action?: string;
  target_food_id?: number;
  heading: number;
}

export interface SpeciesRecord {
  id: string;
  parent_id?: string;
  founder_genome: Genome;
  born_tick: number;
}

export interface FoodPatch {
  id: number;
  x: number;
  y: number;
  amount: number;
  capacity: number;
}

export interface MetricsSample {
  tick: number;
  population: number;
  births: number;
  deaths: number;
  avg_energy: number;
  median_energy: number;
  food_total: number;
  food_eaten: number;
  avg_speed: number;
  avg_vision: number;
  avg_metabolism: number;
  avg_efficiency: number;
  species_count: number;
  herbivores: number;
  carnivores: number;
}

export interface WorldConfig {
  width: number;
  height: number;
  initial_organisms: number;
  max_organisms: number;
  food_patches: number;
  food_capacity: number;
  food_regrowth_per_tick: number;
  energy_capacity: number;
  start_energy: number;
  reproduction_cost: number;
  min_repro_age: number;
  movement_cost_factor: number;
  eat_radius: number;
  eat_per_tick: number;
  metrics_every_n_ticks: number;
  season_period: number;
  season_min_factor: number;
  founder_genome: Genome;
  founder_jitter: boolean;
}

export interface Preset {
  name: string;
  label: string;
  description: string;
  question: string;
  config: WorldConfig;
}

export interface Run {
  id: string;
  name: string;
  preset: string;
  seed: number;
  status: 'created' | 'running' | 'paused' | string;
  speed: number;
  tick: number;
  population: number;
  config: WorldConfig;
  engine_version: string;
  /** True when the backend lost progress and rebuilt the run from its seed. */
  rebuilt?: boolean;
}

export interface Snapshot {
  run_id: string;
  name: string;
  preset: string;
  seed: number;
  status: string;
  speed: number;
  tick: number;
  engine_version: string;
  width: number;
  height: number;
  energy_capacity: number;
  organisms: Organism[];
  food: FoodPatch[];
  species: SpeciesRecord[];
  births_total: number;
  deaths_total: number;
  extinct: boolean;
  current_metrics: MetricsSample;
  hash: string;
}

export interface OrganismDetail {
  organism: Organism;
  health: number;
}

export interface SimEvent {
  tick: number;
  type: string;
  entity_id?: number;
  parent_id?: number;
  cause?: string;
  amount?: number;
  detail?: string;
}

export interface SweepRow {
  seed: number;
  population: number;
  births: number;
  deaths: number;
  extinct: boolean;
  food_eaten: number;
  avg_energy: number;
}

export interface SweepSummary {
  seeds: number;
  ticks: number;
  preset: string;
  mean_population: number;
  std_population: number;
  mean_births: number;
  mean_deaths: number;
  mean_food_eaten: number;
  extinction_rate: number;
  surviving_seeds: number;
}

export interface StorageStats {
  runs: number;
  snapshots: number;
  metrics: number;
  events: number;
}

export interface LineageNode {
  id: number;
  parent_id: number;
  born_tick: number;
  died_tick: number;
  cause?: string;
}

export interface ApiErrorBody {
  error: { code: string; message: string };
}
