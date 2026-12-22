import { describe, expect, it } from 'vitest';
import { layoutLineage } from './lineageTree';
import type { LineageNode, SimEvent } from '../types';

const node = (id: number, parent: number, born = 0, died = 0, cause?: string): LineageNode => ({
  id, parent_id: parent, born_tick: born, died_tick: died, cause,
});

const born = (child: number, parent: number, tick: number): SimEvent => ({
  tick, type: 'born', entity_id: child, parent_id: parent,
});

describe('layoutLineage', () => {
  it('lays out the ancestor path root-first with the organism last', () => {
    const layout = layoutLineage(3, [node(3, 2, 50), node(2, 1, 20), node(1, 0)], []);
    expect(layout.rows.map((r) => r.id)).toEqual([1, 2, 3]);
    expect(layout.rows.map((r) => r.kind)).toEqual(['ancestor', 'ancestor', 'self']);
    expect(layout.rows.map((r) => r.depth)).toEqual([0, 1, 2]);
    expect(layout.rows[0].bornTick).toBeUndefined(); // founder: no born event
  });

  it('adds descendants from born events, breadth-first with correct depth', () => {
    const events = [born(10, 3, 60), born(11, 3, 61), born(12, 10, 70)];
    const layout = layoutLineage(3, [node(3, 2, 50), node(2, 1, 20), node(1, 0)], events);
    const ids = layout.rows.map((r) => r.id);
    expect(ids).toEqual([1, 2, 3, 10, 11, 12]);
    const byId = Object.fromEntries(layout.rows.map((r) => [r.id, r]));
    expect(byId[10].depth).toBe(3); // child of self (depth 2)
    expect(byId[11].depth).toBe(3); // sibling at the same depth
    expect(byId[12].depth).toBe(4); // grandchild
    expect(byId[12].bornTick).toBe(70);
  });

  it('marks death cause for descendants that died', () => {
    const events: SimEvent[] = [
      born(10, 3, 60),
      { tick: 66, type: 'died', entity_id: 10, cause: 'starvation' },
    ];
    const row = layoutLineage(3, [node(3, 2)], events).rows.find((r) => r.id === 10);
    expect(row?.diedTick).toBe(66);
    expect(row?.cause).toBe('starvation');
  });

  it('bounds depth and row count', () => {
    // A long chain 1 → 2 → 3 … beyond the depth cap.
    const events: SimEvent[] = [];
    for (let i = 2; i <= 20; i++) events.push(born(i, i - 1, i));
    const layout = layoutLineage(1, [node(1, 0)], events, 2, 40);
    const ids = layout.rows.map((r) => r.id);
    expect(ids).toContain(1);
    expect(ids).toContain(2);
    expect(ids).toContain(3);
    expect(ids).not.toContain(4); // beyond depth 2
    expect(layout.truncated).toBe(true);

    const capped = layoutLineage(1, [node(1, 0)], events, 5, 4);
    expect(capped.rows).toHaveLength(4);
    expect(capped.truncated).toBe(true);
    expect(capped.hiddenDescendants).toBeGreaterThan(0);
  });

  it('never duplicates a node and ignores malformed parent links', () => {
    const events = [born(10, 3, 60), born(10, 3, 61), born(11, 0, 62), born(12, 999, 63)];
    const layout = layoutLineage(3, [node(3, 2), node(2, 1)], events);
    const ids = layout.rows.map((r) => r.id);
    expect(new Set(ids).size).toBe(ids.length);
    expect(ids).not.toContain(12); // parent 999 is not in the tree
  });

  it('falls back to the selected organism when no ancestors are known', () => {
    const layout = layoutLineage(7, [], [born(8, 7, 5)]);
    expect(layout.rows[0]).toMatchObject({ id: 7, kind: 'self', depth: 0 });
    expect(layout.rows[1]).toMatchObject({ id: 8, kind: 'descendant', depth: 1 });
  });
});
