import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { SweepPanel } from './SweepPanel';
import { api } from '../../lib/api';
import type { Preset, SweepRow, SweepSummary } from '../../types';

vi.mock('../../lib/api', () => ({
  api: { sweep: vi.fn() },
  ApiError: class ApiError extends Error {},
}));

const presets = [
  { name: 'balanced-meadow', label: 'Balanced Meadow' },
  { name: 'fast-world', label: 'Fast World' },
] as unknown as Preset[];

const row = (seed: number, population: number, extinct = false): SweepRow => ({
  seed, population, births: 10, deaths: 3, extinct, food_eaten: 100, avg_energy: 42,
});

const summary: SweepSummary = {
  seeds: 2, ticks: 100, preset: 'fast-world',
  mean_population: 150, std_population: 50, mean_births: 10, mean_deaths: 3,
  mean_food_eaten: 100, extinction_rate: 0.5, surviving_seeds: 1,
};

describe('SweepPanel', () => {
  beforeEach(() => vi.clearAllMocks());

  it('shows a prompt before any sweep', () => {
    render(<SweepPanel presets={presets} />);
    expect(screen.getByText(/run a sweep to compare/i)).toBeInTheDocument();
  });

  it('runs a sweep and renders aggregates and per-seed rows', async () => {
    vi.mocked(api.sweep).mockResolvedValueOnce({ summary, runs: [row(1, 100), row(2, 200, true)] });
    render(<SweepPanel presets={presets} />);
    await userEvent.selectOptions(screen.getByLabelText('Preset'), 'fast-world');
    await userEvent.click(screen.getByRole('button', { name: /run sweep/i }));
    await waitFor(() => expect(screen.getByText('150.0')).toBeInTheDocument());
    expect(api.sweep).toHaveBeenCalledWith({ preset: 'fast-world', seeds: 5, ticks: 300, first_seed: 1 });
    expect(screen.getByText('50%')).toBeInTheDocument(); // extinction rate chip
    expect(screen.getByText('true')).toBeInTheDocument(); // extinct row
  });

  it('surfaces API errors instead of crashing', async () => {
    vi.mocked(api.sweep).mockRejectedValueOnce(new Error('server exploded'));
    render(<SweepPanel presets={presets} />);
    await userEvent.click(screen.getByRole('button', { name: /run sweep/i }));
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('server exploded'));
  });
});
