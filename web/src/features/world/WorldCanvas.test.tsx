import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { WorldCanvas } from './WorldCanvas';
import type { Snapshot } from '../../types';

// jsdom has no canvas 2D context; the component must still mount, expose an
// accessible label and keep its controls usable (drawing is skipped).
const snapshot = {
  run_id: 'r1', name: 'Meadow', preset: 'balanced-meadow', seed: 1, status: 'paused',
  speed: 30, tick: 42, engine_version: 'evoterra-engine/1',
  width: 800, height: 600, energy_capacity: 100,
  organisms: [], food: [], births_total: 0, deaths_total: 0, extinct: false,
  current_metrics: {}, hash: '0',
} as unknown as Snapshot;

describe('WorldCanvas', () => {
  it('shows the empty prompt and a disabled reset without a world', () => {
    render(<WorldCanvas snapshot={null} selectedId={null} onSelect={() => {}} />);
    expect(screen.getByText(/create a world to begin observing/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /reset view/i })).toBeDisabled();
  });

  it('labels the canvas with the current tick and population', () => {
    render(<WorldCanvas snapshot={snapshot} selectedId={null} onSelect={() => {}} />);
    expect(screen.getByRole('img', { name: /tick 42 with 0 organisms/i })).toBeInTheDocument();
  });

  it('toggles the debug overlay', async () => {
    const { default: userEvent } = await import('@testing-library/user-event');
    render(<WorldCanvas snapshot={snapshot} selectedId={null} onSelect={() => {}} />);
    const debug = screen.getByRole('button', { name: /^debug$/i });
    expect(debug).toHaveAttribute('aria-pressed', 'false');
    await userEvent.click(debug);
    expect(debug).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByLabelText(/debug overlay/i)).toBeInTheDocument();
  });
});
