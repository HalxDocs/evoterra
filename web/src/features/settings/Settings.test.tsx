import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Settings } from './Settings';
import type { RunController } from '../../hooks/useRun';
import { run, snapshot } from '../../test/fixtures';

const noop = async () => {};

function controller(createRun = vi.fn(noop)): RunController {
  return {
    run: null, snapshot: null, presets: [], runs: [], loading: false, error: null, savedAt: null,
    createRun, openRun: vi.fn(noop), start: vi.fn(noop), pause: vi.fn(noop), importRun: noop,
    step: vi.fn(noop), reset: vi.fn(noop), save: vi.fn(noop), setSpeed: vi.fn(noop),
    clearError: () => {},
  };
}

describe('Settings', () => {
  it('documents engine limits and scientific status without a run', () => {
    render(<Settings run={null} controller={controller()} />);
    expect(screen.getByText(/5,000 \(hard cap\)/)).toBeInTheDocument();
    expect(screen.getByText(/not a validated model/i)).toBeInTheDocument();
    expect(screen.getByText(/no active run/i)).toBeInTheDocument();
  });

  it('offers export links and replay for the active run', async () => {
    const createRun = vi.fn(noop);
    render(
      <Settings
        run={run({ id: 'run-x', seed: 77, preset: 'fast-world' })}
        snapshot={snapshot({ hash: 'feedfacecafebeef' })}
        controller={controller(createRun)}
      />,
    );
    expect(screen.getByText('feedfacecafebeef')).toBeInTheDocument();
    const json = screen.getByRole('link', { name: /export run json/i });
    const csv = screen.getByRole('link', { name: /export metrics csv/i });
    expect(json).toHaveAttribute('href', '/api/runs/run-x/export?format=json');
    expect(csv).toHaveAttribute('href', '/api/runs/run-x/export?format=csv');
    expect(json).toHaveAttribute('download');
    const snap = screen.getByRole('link', { name: /export snapshot json/i });
    expect(snap).toHaveAttribute('href', '/api/runs/run-x/state');
    const cfg = screen.getByRole('link', { name: /export config json/i });
    expect(cfg).toHaveAttribute('href', '/api/runs/run-x/export?format=config');
    await userEvent.click(screen.getByRole('button', { name: /replay from seed/i }));
    expect(createRun).toHaveBeenCalledWith('fast-world', 77, expect.stringContaining('Replay'));
  });
});
