import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { OrganismsTable } from './OrganismsTable';
import { organism, snapshot } from '../../test/fixtures';

const world = snapshot({
  tick: 42,
  organisms: [
    organism({ id: 3, species_id: 'sp-2', energy: 90 }),
    organism({ id: 1, species_id: 'sp-1', energy: 10 }),
    organism({ id: 2, species_id: 'sp-1', energy: 50 }),
  ],
});

describe('OrganismsTable', () => {
  it('asks for a world when there is no snapshot', () => {
    render(<OrganismsTable snapshot={null} selectedId={null} onSelect={() => {}} />);
    expect(screen.getByText(/create a world/i)).toBeInTheDocument();
  });

  it('lists every living organism with a caption', () => {
    render(<OrganismsTable snapshot={world} selectedId={null} onSelect={() => {}} />);
    expect(screen.getByText(/living organisms · 3 · tick 42/i)).toBeInTheDocument();
    expect(screen.getAllByRole('row')).toHaveLength(4); // header + 3
  });

  it('sorts by a column, toggling direction', async () => {
    render(<OrganismsTable snapshot={world} selectedId={null} onSelect={() => {}} />);
    const ids = () => screen.getAllByRole('row').slice(1).map((r) => r.children[0].textContent);
    expect(ids()).toEqual(['#1', '#2', '#3']); // default: id ascending
    await userEvent.click(screen.getByRole('columnheader', { name: /energy/i }));
    expect(ids()).toEqual(['#1', '#2', '#3']); // energies 10, 50, 90 ascending
    await userEvent.click(screen.getByRole('columnheader', { name: /energy/i }));
    expect(ids()).toEqual(['#3', '#2', '#1']); // descending
  });

  it('filters by species', async () => {
    render(<OrganismsTable snapshot={world} selectedId={null} onSelect={() => {}} />);
    await userEvent.selectOptions(screen.getByLabelText('Species'), 'sp-2');
    expect(screen.getAllByRole('row')).toHaveLength(2); // header + #3
    expect(screen.getByText('#3')).toBeInTheDocument();
    expect(screen.queryByText('#1')).not.toBeInTheDocument();
    expect(screen.getByText(/living organisms · 1 · tick 42/i)).toBeInTheDocument();
  });

  it('selects a row by click and keyboard, toggling off when selected again', async () => {
    const onSelect = vi.fn();
    const { rerender } = render(<OrganismsTable snapshot={world} selectedId={null} onSelect={onSelect} />);
    await userEvent.click(screen.getByText('#2'));
    expect(onSelect).toHaveBeenLastCalledWith(2);
    // Controlled component: the parent feeds the selection back.
    rerender(<OrganismsTable snapshot={world} selectedId={2} onSelect={onSelect} />);
    await userEvent.click(screen.getByText('#2'));
    expect(onSelect).toHaveBeenLastCalledWith(null);
    screen.getByText('#1').closest('tr')?.focus();
    await userEvent.keyboard('{Enter}');
    expect(onSelect).toHaveBeenLastCalledWith(1);
  });

  it('explains an extinct population', () => {
    render(<OrganismsTable snapshot={snapshot({ organisms: [] })} selectedId={null} onSelect={() => {}} />);
    expect(screen.getByText(/population is zero/i)).toBeInTheDocument();
  });
});
