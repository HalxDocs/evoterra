// Pure lineage layout for the inspector: ancestor path + descendants from
// the bounded event window, flattened into display rows.
import type { LineageNode, SimEvent } from '../types';

export interface LineageRow {
  id: number;
  depth: number;
  kind: 'ancestor' | 'self' | 'descendant';
  bornTick?: number;
  diedTick?: number;
  cause?: string;
}

export interface LineageLayout {
  rows: LineageRow[];
  truncated: boolean;
  /** Descendants found but not shown because of the depth cap. */
  hiddenDescendants: number;
}

const DEFAULT_MAX_DEPTH = 3;
const DEFAULT_MAX_ROWS = 40;

/**
 * Layout the family around `selectedId`.
 * - ancestors: nearest-first chain from the API (index 0 is the organism).
 * - events: the bounded event window; `born` events link parent → child.
 * Rows read root-first: ancestors, the selected organism, then descendants
 * breadth-first, each with its indentation depth.
 */
export function layoutLineage(
  selectedId: number,
  ancestors: LineageNode[],
  events: SimEvent[],
  maxDepth = DEFAULT_MAX_DEPTH,
  maxRows = DEFAULT_MAX_ROWS,
): LineageLayout {
  // parent -> children (deduplicated, sorted by id for determinism).
  const childrenOf = new Map<number, Set<number>>();
  const bornAt = new Map<number, number>();
  const diedAt = new Map<number, { tick: number; cause?: string }>();
  for (const e of events) {
    if (e.type === 'born' && e.entity_id !== undefined) {
      bornAt.set(e.entity_id, e.tick);
      if (e.parent_id !== undefined && e.parent_id !== 0) {
        const set = childrenOf.get(e.parent_id) ?? new Set<number>();
        set.add(e.entity_id);
        childrenOf.set(e.parent_id, set);
      }
    } else if (e.type === 'died' && e.entity_id !== undefined) {
      diedAt.set(e.entity_id, { tick: e.tick, cause: e.cause });
    }
  }

  const chain = ancestors.length > 0 ? ancestors : [{ id: selectedId, parent_id: 0, born_tick: 0, died_tick: 0 }];
  const rootFirst = [...chain].reverse();
  const rows: LineageRow[] = rootFirst.map((node, i) => {
    const isSelf = i === rootFirst.length - 1;
    return {
      id: node.id,
      depth: i,
      kind: isSelf ? 'self' : 'ancestor',
      bornTick: node.born_tick > 0 ? node.born_tick : bornAt.get(node.id),
      diedTick: node.died_tick > 0 ? node.died_tick : diedAt.get(node.id)?.tick,
      cause: node.cause ?? diedAt.get(node.id)?.cause,
    };
  });

  // Descendants breadth-first, bounded by depth and row count.
  // Depth is tracked per node so siblings and cousins indent correctly.
  const depthOf = new Map<number, number>();
  rootFirst.forEach((n, i) => depthOf.set(n.id, i));
  let truncated = false;
  let hiddenDescendants = 0;
  let frontier = [selectedId];
  const seen = new Set<number>(rootFirst.map((n) => n.id));
  for (let level = 1; level <= maxDepth && frontier.length > 0; level++) {
    const next: number[] = [];
    for (const parent of frontier) {
      const parentDepth = depthOf.get(parent) ?? 0;
      const kids = [...(childrenOf.get(parent) ?? [])].sort((a, b) => a - b);
      for (const kid of kids) {
        if (seen.has(kid)) continue;
        seen.add(kid);
        if (rows.length >= maxRows) {
          truncated = true;
          hiddenDescendants++;
          continue;
        }
        rows.push({
          id: kid,
          depth: parentDepth + 1,
          kind: 'descendant',
          bornTick: bornAt.get(kid),
          diedTick: diedAt.get(kid)?.tick,
          cause: diedAt.get(kid)?.cause,
        });
        depthOf.set(kid, parentDepth + 1);
        next.push(kid);
      }
    }
    frontier = next;
  }
  if (frontier.length > 0) truncated = true;
  return { rows, truncated, hiddenDescendants };
}
