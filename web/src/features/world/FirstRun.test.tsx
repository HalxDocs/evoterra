import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { FirstRun } from './FirstRun';
import type { RunController } from '../../hooks/useRun';
import { preset, run } from '../../test/fixtures';

const noop = async () => {};

function controller(overrides: Partial<RunController> = {}): RunController {
  return {
    run: null, snapshot: null,
    presets: [preset('balanced-meadow', 'Balanced Meadow'), preset('fast-world', 'Fast World')],
    runs: [], loading: false, error: null, savedAt: null,
    createRun: vi.fn(noop), openRun: vi.fn(noop), start: vi.fn(noop), pause: vi.fn(noop), importRun: noop,
    step: vi.fn(noop), reset: vi.fn(noop), save: vi.fn(noop), setSpeed: vi.fn(noop),
    clearError: () => {},
    ...overrides,
  };
}

describe('FirstRun', () => {
  it('offers every preset and a seed, defaulting to Balanced Meadow', () => {
    render(<FirstRun controller={controller()} />);
    expect(screen.getByRole('heading', { name: /create a world/i })).toBeInTheDocument();
    expect(screen.getByLabelText('Preset')).toHaveValue('balanced-meadow');
    expect(screen.getByLabelText('Seed')).toBeInTheDocument();
    expect(screen.getAllByRole('option')).toHaveLength(2);
  });

  it('seeds life with the chosen preset and seed', async () => {
    const createRun = vi.fn(noop);
    render(<FirstRun controller={controller({ createRun })} />);
    await userEvent.selectOptions(screen.getByLabelText('Preset'), 'fast-world');
    await userEvent.clear(screen.getByLabelText('Seed'));
    await userEvent.type(screen.getByLabelText('Seed'), '1234');
    await userEvent.click(screen.getByRole('button', { name: /seed life/i }));
    expect(createRun).toHaveBeenCalledWith('fast-world', 1234);
  });

  it('offers recent runs when they exist', async () => {
    const openRun = vi.fn(noop);
    render(<FirstRun controller={controller({ openRun, runs: [run({ name: 'Old Meadow', tick: 42 })] })} />);
    await userEvent.click(screen.getByRole('button', { name: /Old Meadow · t42/ }));
    expect(openRun).toHaveBeenCalledWith('r1');
  });

  it('disables seeding while loading or without presets', () => {
    const { rerender } = render(<FirstRun controller={controller({ loading: true })} />);
    expect(screen.getByRole('button', { name: /seed life/i })).toBeDisabled();
    rerender(<FirstRun controller={controller({ presets: [] })} />);
    expect(screen.getByRole('button', { name: /seed life/i })).toBeDisabled();
  });
});
