import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { Analytics } from './Analytics';
import { api } from '../../lib/api';
import { organism, run, snapshot } from '../../test/fixtures';
import type { MetricsSample } from '../../types';

vi.mock('../../lib/api', () => ({
  api: { metrics: vi.fn() },
  ApiError: class ApiError extends Error {},
}));
vi.mock('../../hooks/useEvents', () => ({ useEvents: vi.fn(() => []) }));
import { useEvents } from '../../hooks/useEvents';

const sample = (tick: number, extra: Partial<MetricsSample> = {}): MetricsSample => ({
  tick, population: 100 + tick, births: 2, deaths: 1,
  avg_energy: 40, median_energy: 38, food_total: 1000, food_eaten: 5,
  avg_speed: 0.7, avg_vision: 7, avg_metabolism: 0.15, avg_efficiency: 1, species_count: 2, herbivores: 100, carnivores: 0,
  ...extra,
});

describe('Analytics', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.metrics).mockResolvedValue([sample(0), sample(10), sample(20, { population: 180 })]);
  });

  it('asks for a run when none is active', () => {
    render(<Analytics run={null} />);
    expect(screen.getByText(/start or create a run/i)).toBeInTheDocument();
  });

  it('renders charts from sampled metrics', async () => {
    render(<Analytics run={run()} />);
    await waitFor(() => expect(screen.getByRole('img', { name: /population over time/i })).toBeInTheDocument());
    expect(screen.getByRole('img', { name: /births and deaths/i })).toBeInTheDocument();
    expect(screen.getByRole('img', { name: /average energy/i })).toBeInTheDocument();
    expect(screen.getByRole('img', { name: /food available and consumed/i })).toBeInTheDocument();
  });

  it('summarises the population peak', async () => {
    render(<Analytics run={run()} />);
    await waitFor(() => expect(screen.getByText('180 @ t20')).toBeInTheDocument());
    expect(screen.getByText(/population peak/i)).toBeInTheDocument();
  });

  it('does not refetch metrics when only the run tick changes', async () => {
    const { rerender } = render(<Analytics run={run({ tick: 10 })} />);
    await waitFor(() => expect(api.metrics).toHaveBeenCalledTimes(1));
    rerender(<Analytics run={run({ tick: 11 })} />); // same id, new object (poll)
    rerender(<Analytics run={run({ tick: 12 })} />);
    await new Promise((r) => setTimeout(r, 50));
    expect(api.metrics).toHaveBeenCalledTimes(1);
  });

  it('breaks down living species when a snapshot is available', async () => {
    const base = organism().genome;
    render(
      <Analytics
        run={run()}
        snapshot={snapshot({
          organisms: [
            organism({ id: 1, species_id: 'sp-1' }),
            organism({ id: 2, species_id: 'sp-1' }),
            organism({ id: 3, species_id: 'sp-2' }),
          ],
          species: [
            { id: 'sp-1', founder_genome: base, born_tick: 0 },
            { id: 'sp-2', parent_id: 'sp-1', founder_genome: base, born_tick: 55 },
          ],
        })}
      />,
    );
    expect(screen.getByText(/Species · 2 registered/)).toBeInTheDocument();
    expect(screen.getByText('66.7%')).toBeInTheDocument(); // sp-1 share
    expect(screen.getByText('33.3%')).toBeInTheDocument(); // sp-2 share
    expect(screen.getByText('founder')).toBeInTheDocument();
  });

  it('filters the event timeline by type with counts', async () => {
    vi.mocked(useEvents).mockReturnValue([
      { tick: 1, type: 'born', entity_id: 5 },
      { tick: 2, type: 'born', entity_id: 6 },
      { tick: 3, type: 'died', entity_id: 5, cause: 'starvation' },
    ]);
    render(<Analytics run={run()} />);
    const bornChip = screen.getByRole('button', { name: /born 2/i });
    expect(screen.getByRole('button', { name: /died 1/i })).toBeInTheDocument();
    await userEvent.click(bornChip);
    expect(bornChip).toHaveAttribute('aria-pressed', 'true');
    const filtered = screen.getAllByRole('listitem');
    expect(filtered).toHaveLength(2);
    expect(filtered.every((li) => li.textContent?.includes('born'))).toBe(true);
    await userEvent.click(bornChip); // toggle back to all
    expect(screen.getAllByRole('listitem')).toHaveLength(3);
    vi.mocked(useEvents).mockReturnValue([]);
  });

  it('switches the trait histogram', async () => {
    render(<Analytics run={run()} />);
    await waitFor(() => expect(screen.getByLabelText(/trait distribution/i)).toBeInTheDocument());
    expect(screen.getByRole('img', { name: /speed distribution/i })).toBeInTheDocument();
    await userEvent.selectOptions(screen.getByLabelText(/trait distribution/i), 'metabolism');
    expect(screen.getByRole('img', { name: /metabolism distribution/i })).toBeInTheDocument();
  });
});
