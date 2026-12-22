import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import App from './App';
import { useRun, type RunController } from './hooks/useRun';
import { api } from './lib/api';
import { organism, preset, run, snapshot } from './test/fixtures';

vi.mock('./hooks/useRun', () => ({ useRun: vi.fn() }));
vi.mock('./hooks/useEvents', () => ({ useEvents: () => [] }));
vi.mock('./hooks/useLineage', () => ({ useLineage: () => [] }));
vi.mock('./lib/api', () => ({
  api: { stats: vi.fn(), metrics: vi.fn(), events: vi.fn() },
  ApiError: class ApiError extends Error {},
}));

const noop = async () => {};

function controller(overrides: Partial<RunController> = {}): RunController {
  return {
    run: null, snapshot: null,
    presets: [preset('balanced-meadow', 'Balanced Meadow')],
    runs: [], loading: false, error: null, savedAt: null,
    createRun: vi.fn(noop), openRun: vi.fn(noop), start: vi.fn(noop), pause: vi.fn(noop), importRun: noop,
    step: vi.fn(noop), reset: vi.fn(noop), save: vi.fn(noop), setSpeed: vi.fn(noop),
    clearError: () => {},
    ...overrides,
  };
}

function activeController(): RunController {
  return controller({
    run: run({ id: 'r1', name: 'Meadow-01' }),
    snapshot: snapshot({ organisms: [organism({ id: 7 }), organism({ id: 8, species_id: 'sp-2' })] }),
  });
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(api.stats).mockResolvedValue({ runs: 0, snapshots: 0, metrics: 0, events: 0 });
  vi.mocked(api.metrics).mockResolvedValue([]);
  vi.mocked(api.events).mockResolvedValue([]);
});

describe('App', () => {
  it('shows the first-run panel without an active run', () => {
    vi.mocked(useRun).mockReturnValue(controller());
    render(<App />);
    expect(screen.getByRole('heading', { name: /create a world/i })).toBeInTheDocument();
    expect(screen.getByRole('toolbar', { name: /simulation controls/i })).toBeInTheDocument();
  });

  it('navigates between screens with the rail', async () => {
    vi.mocked(useRun).mockReturnValue(activeController());
    render(<App />);
    await userEvent.click(screen.getByRole('button', { name: 'Experiments' }));
    expect(screen.getByRole('heading', { name: 'Balanced Meadow' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Settings' }));
    expect(screen.getByText('engine version', { selector: 'dt' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'World Lab' }));
    expect(screen.getByRole('img', { name: /simulation world/i })).toBeInTheDocument();
  });

  it('selects an organism from the census and shows it in the inspector', async () => {
    vi.mocked(useRun).mockReturnValue(activeController());
    render(<App />);
    await userEvent.click(screen.getByRole('button', { name: 'Organisms' }));
    await userEvent.click(screen.getByText('#7'));
    expect(screen.getByText('gen 2')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /close inspector/i })).toBeInTheDocument();
  });

  it('provides a skip link, a focusable main landmark and a page heading', async () => {
    vi.mocked(useRun).mockReturnValue(controller());
    render(<App />);
    expect(screen.getByRole('link', { name: /skip to content/i })).toHaveAttribute('href', '#main-content');
    const main = screen.getByRole('main');
    expect(main).toHaveAttribute('id', 'main-content');
    expect(main).toHaveAttribute('tabindex', '-1');
    await userEvent.click(screen.getByRole('button', { name: 'Analytics' }));
    expect(screen.getByRole('heading', { level: 1, name: /analytics/i })).toBeInTheDocument();
  });

  it('shows API errors from the controller in the banner', () => {
    const clearError = vi.fn();
    vi.mocked(useRun).mockReturnValue(controller({ error: 'invalid_config: width out of range', clearError }));
    render(<App />);
    expect(screen.getByRole('alert')).toHaveTextContent('invalid_config: width out of range');
  });
});
