import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Inspector } from './Inspector';
import type { Organism } from '../../types';

// Lineage polling is network I/O: isolate the component from it.
vi.mock('../../hooks/useLineage', () => ({ useLineage: () => [] }));

function organism(partial: Partial<Organism> = {}): Organism {
  return {
    id: 7, parent_id: 3, generation: 2, species_id: 'sp-1', x: 10, y: 10,
    energy: 50, age: 10, alive: true, heading: 0,
    genome: {
      speed: 0.7, vision: 7, metabolism: 0.15, efficiency: 1,
      reproduction_threshold: 65, max_age: 900, mutation_rate: 0.08,
    },
    ...partial,
  };
}

describe('Inspector', () => {
  it('shows guidance when nothing is selected', () => {
    render(<Inspector organism={null} energyCapacity={100} events={[]} runId={null} onClose={() => {}} />);
    expect(screen.getByText(/select an organism/i)).toBeInTheDocument();
  });

  it('renders identity, energy, health, traits and lineage for a selected organism', () => {
    render(<Inspector organism={organism()} energyCapacity={100} events={[]} runId={null} onClose={() => {}} />);
    expect(screen.getByText('#7')).toBeInTheDocument();
    expect(screen.getAllByText('sp-1').length).toBeGreaterThanOrEqual(1); // header badge + lineage
    expect(screen.getByText('gen 2')).toBeInTheDocument();
    expect(screen.getByText(/50\.0 \/ 100/)).toBeInTheDocument();
    expect(screen.getByText('speed')).toBeInTheDocument();
    expect(screen.getByText('0.700')).toBeInTheDocument();
    expect(screen.getByText(/parent/i)).toBeInTheDocument();
    expect(screen.getByText('#3')).toBeInTheDocument();
  });

  it('lists recent events for the organism and its offspring', () => {
    render(
      <Inspector
        organism={organism()}
        energyCapacity={100}
        events={[
          { tick: 5, type: 'born', entity_id: 7, parent_id: 3, detail: 'gen=2' },
          { tick: 6, type: 'ate', entity_id: 99, amount: 2 },
          { tick: 7, type: 'born', entity_id: 42, parent_id: 7, detail: 'gen=3' },
        ]}
        runId={null}
        onClose={() => {}}
      />,
    );
    // only events involving #7 (self or as parent) are listed, newest first
    expect(screen.getAllByText('born')).toHaveLength(2);
    expect(screen.queryByText('ate')).not.toBeInTheDocument();
  });

  it('calls onClose from the close button', async () => {
    const onClose = vi.fn();
    render(<Inspector organism={organism()} energyCapacity={100} events={[]} runId={null} onClose={onClose} />);
    await userEvent.click(screen.getByRole('button', { name: /close inspector/i }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
