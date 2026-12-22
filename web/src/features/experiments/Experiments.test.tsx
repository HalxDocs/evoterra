import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Experiments } from './Experiments';
import type { RunController } from '../../hooks/useRun';
import type { Run } from '../../types';
import { preset, run as runFixture } from '../../test/fixtures';

vi.mock('./SweepPanel', () => ({ SweepPanel: () => <div>sweep panel</div> }));

const noop = async () => {};

function controller(createRun = vi.fn(noop), runs: Run[] = [], importRun = vi.fn(noop)): RunController {
  return {
    run: null, snapshot: null,
    presets: [preset('balanced-meadow', 'Balanced Meadow'), preset('fast-world', 'Fast World')],
    runs, loading: false, error: null, savedAt: null,
    createRun, openRun: vi.fn(noop), start: vi.fn(noop), pause: vi.fn(noop), importRun,
    step: vi.fn(noop), reset: vi.fn(noop), save: vi.fn(noop), setSpeed: vi.fn(noop),
    clearError: () => {},
  };
}

describe('Experiments', () => {
  it('renders one card per preset plus the sweep panel', () => {
    render(<Experiments controller={controller()} />);
    expect(screen.getByText('Balanced Meadow')).toBeInTheDocument();
    expect(screen.getByText('Fast World')).toBeInTheDocument();
    expect(screen.getByText('sweep panel')).toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: /launch/i })).toHaveLength(2);
  });

  it('lists a single existing run so it can be reopened', () => {
    render(<Experiments controller={controller(undefined, [runFixture()])} />);
    expect(screen.getByText('Session runs · open to compare')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /open run/i })).toBeInTheDocument();
  });

  it('imports a snapshot file through the controller', async () => {
    const importRun = vi.fn(noop);
    render(<Experiments controller={controller(undefined, [], importRun)} />);
    const file = new File(['{"tick":5}'], 'state.json', { type: 'application/json' });
    await userEvent.upload(screen.getByLabelText(/import snapshot/i), file);
    await waitFor(() => expect(importRun).toHaveBeenCalledWith('{"tick":5}'));
  });

  it('launches a preset with its seed and no config override by default', async () => {
    const createRun = vi.fn(noop);
    render(<Experiments controller={controller(createRun)} />);
    await userEvent.click(screen.getAllByRole('button', { name: /launch/i })[0]);
    expect(createRun).toHaveBeenCalledTimes(1);
    const [presetName, seed, name, config] = createRun.mock.calls[0] as unknown as [string, number, string | undefined, unknown];
    expect(presetName).toBe('balanced-meadow');
    expect(typeof seed).toBe('number');
    expect(name).toBeUndefined();
    expect(config).toBeUndefined();
  });

  it('passes an overridden config when parameters are customized', async () => {
    const createRun = vi.fn(noop);
    render(<Experiments controller={controller(createRun)} />);
    await userEvent.click(screen.getAllByRole('button', { name: /customize parameters/i })[0]);
    await userEvent.clear(screen.getByLabelText('Mutation rate'));
    await userEvent.type(screen.getByLabelText('Mutation rate'), '0.2');
    expect(screen.getByRole('button', { name: /hide parameters/i })).toHaveTextContent('1 changed');
    await userEvent.click(screen.getAllByRole('button', { name: /launch/i })[0]);
    const [, , , config] = createRun.mock.calls[0] as unknown as [string, number, string | undefined, { founder_genome: { mutation_rate: number } }];
    expect(config.founder_genome.mutation_rate).toBe(0.2);
  });
});
