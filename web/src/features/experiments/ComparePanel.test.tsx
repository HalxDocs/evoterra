import { render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ComparePanel } from './ComparePanel';
import { api } from '../../lib/api';
import { baseConfig, run } from '../../test/fixtures';
import type { MetricsSample } from '../../types';

vi.mock('../../lib/api', () => ({
  api: { metrics: vi.fn() },
  ApiError: class ApiError extends Error {},
}));

const sample = (tick: number): MetricsSample => ({
  tick, population: 100 + tick, births: 1, deaths: 0,
  avg_energy: 40, median_energy: 38, food_total: 500, food_eaten: 2,
  avg_speed: 0.7, avg_vision: 7, avg_metabolism: 0.15, avg_efficiency: 1, species_count: 1, herbivores: 100, carnivores: 0,
});

describe('ComparePanel', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.metrics).mockResolvedValue([sample(0), sample(10)]);
  });

  it('asks for two runs when fewer exist', () => {
    render(<ComparePanel runs={[run({ id: 'a' })]} />);
    expect(screen.getByText(/create at least two runs/i)).toBeInTheDocument();
  });

  it('charts both runs and lists configuration differences', async () => {
    const cfgB = { ...baseConfig(), food_patches: 40 };
    render(
      <ComparePanel
        runs={[
          run({ id: 'a', name: 'Meadow A' }),
          run({ id: 'b', name: 'Meadow B', config: cfgB }),
        ]}
      />,
    );
    expect(screen.getByRole('img', { name: /population comparison/i })).toBeInTheDocument();
    expect(screen.getByRole('img', { name: /average energy comparison/i })).toBeInTheDocument();
    expect(screen.getByText(/1 parameter differ/)).toBeInTheDocument();
    expect(screen.getByText(/food_patches: 120 →/)).toBeInTheDocument();
    await waitFor(() => expect(api.metrics).toHaveBeenCalledWith('a'));
    expect(api.metrics).toHaveBeenCalledWith('b');
  });

  it('warns when a run has no metrics yet', async () => {
    vi.mocked(api.metrics).mockResolvedValueOnce([]).mockResolvedValueOnce([]);
    render(<ComparePanel runs={[run({ id: 'a' }), run({ id: 'b' })]} />);
    await waitFor(() => expect(screen.getByText(/no sampled metrics yet/i)).toBeInTheDocument());
  });
});
