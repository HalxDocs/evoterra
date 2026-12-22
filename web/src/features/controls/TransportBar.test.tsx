import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { TransportBar } from './TransportBar';
import type { RunController } from '../../hooks/useRun';
import type { Run, Snapshot } from '../../types';

const noop = async () => {};

function controller(run: Run | null): RunController {
  return {
    run, snapshot: null, presets: [], runs: [], loading: false, error: null, savedAt: null,
    createRun: noop, openRun: noop, start: vi.fn(noop), pause: vi.fn(noop), importRun: noop,
    step: vi.fn(noop), reset: vi.fn(noop), save: vi.fn(noop), setSpeed: vi.fn(noop),
    clearError: () => {},
  };
}

function run(status: Run['status']): Run {
  return {
    id: 'r1', name: 'Meadow', preset: 'balanced-meadow', seed: 1, status,
    speed: 30, tick: 10, population: 100,
    config: {} as Run['config'], engine_version: 'evoterra-engine/1',
  };
}

const snapshot = { tick: 10, organisms: [], extinct: false } as unknown as Snapshot;

describe('TransportBar', () => {
  it('disables transport without a run', () => {
    render(<TransportBar controller={controller(null)} snapshot={null} speed={30} onSpeedChange={() => {}} />);
    expect(screen.getByRole('button', { name: /start/i })).toBeDisabled();
    expect(screen.getByRole('button', { name: /step/i })).toBeDisabled();
    expect(screen.getByRole('button', { name: /reset/i })).toBeDisabled();
    expect(screen.getByRole('button', { name: /save snapshot/i })).toBeDisabled();
  });

  it('shows pause while running and step stays disabled', () => {
    render(<TransportBar controller={controller(run('running'))} snapshot={snapshot} speed={30} onSpeedChange={() => {}} />);
    expect(screen.getByRole('button', { name: /pause/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /step/i })).toBeDisabled();
  });

  it('starts when created and steps when paused', async () => {
    const c = controller(run('paused'));
    render(<TransportBar controller={c} snapshot={snapshot} speed={30} onSpeedChange={() => {}} />);
    await userEvent.click(screen.getByRole('button', { name: /start/i }));
    expect(c.start).toHaveBeenCalledTimes(1);
    await userEvent.click(screen.getByRole('button', { name: /step/i }));
    expect(c.step).toHaveBeenCalledWith(1);
  });

  it('requires confirmation before resetting', async () => {
    const c = controller(run('paused'));
    render(<TransportBar controller={c} snapshot={snapshot} speed={30} onSpeedChange={() => {}} />);
    await userEvent.click(screen.getByRole('button', { name: /reset/i }));
    expect(c.reset).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('button', { name: /confirm reset/i }));
    expect(c.reset).toHaveBeenCalledTimes(1);
  });

  it('can cancel a reset', async () => {
    render(<TransportBar controller={controller(run('paused'))} snapshot={snapshot} speed={30} onSpeedChange={() => {}} />);
    await userEvent.click(screen.getByRole('button', { name: /reset/i }));
    await userEvent.click(screen.getByRole('button', { name: /cancel/i }));
    expect(screen.queryByRole('button', { name: /confirm reset/i })).not.toBeInTheDocument();
  });

  it('commits the speed only on slider release', () => {
    const onSpeedChange = vi.fn();
    render(<TransportBar controller={controller(run('paused'))} snapshot={snapshot} speed={30} onSpeedChange={onSpeedChange} />);
    const slider = screen.getByLabelText(/speed/i);
    fireEvent.change(slider, { target: { value: '120' } });
    expect(onSpeedChange).not.toHaveBeenCalled(); // dragging must not restart the loop
    fireEvent.pointerUp(slider);
    expect(onSpeedChange).toHaveBeenCalledWith(120);
  });

  it('reads the tick counter and extinction state from the snapshot', () => {
    render(
      <TransportBar
        controller={controller(run('paused'))}
        snapshot={{ tick: 99, organisms: [], extinct: true } as unknown as Snapshot}
        speed={30}
        onSpeedChange={() => {}}
      />,
    );
    expect(screen.getByText('99')).toBeInTheDocument();
    expect(screen.getByText(/extinct/i)).toBeInTheDocument();
  });
});
