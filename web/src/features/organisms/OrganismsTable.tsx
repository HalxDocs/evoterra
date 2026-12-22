// Organisms screen: a sortable census of every living organism. Selecting a
// row opens the inspector (shared with the World Lab).
import { useMemo, useState } from 'react';
import { fmt } from '../../lib/format';
import type { Organism, Snapshot } from '../../types';

interface Props {
  snapshot: Snapshot | null;
  selectedId: number | null;
  onSelect: (id: number | null) => void;
}

type SortKey = 'id' | 'energy' | 'age' | 'generation';

export function OrganismsTable({ snapshot, selectedId, onSelect }: Props) {
  const [sortKey, setSortKey] = useState<SortKey>('id');
  const [desc, setDesc] = useState(false);
  const [speciesFilter, setSpeciesFilter] = useState('all');

  const speciesOptions = useMemo(() => {
    if (!snapshot) return [];
    return [...new Set(snapshot.organisms.map((o) => o.species_id))].sort();
  }, [snapshot]);

  const rows = useMemo(() => {
    if (!snapshot) return [];
    const living = speciesFilter === 'all'
      ? snapshot.organisms
      : snapshot.organisms.filter((o) => o.species_id === speciesFilter);
    const sorted = [...living].sort((a, b) => {
      let d = 0;
      switch (sortKey) {
        case 'id': d = a.id - b.id; break;
        case 'energy': d = a.energy - b.energy; break;
        case 'age': d = a.age - b.age; break;
        case 'generation': d = a.generation - b.generation; break;
      }
      return desc ? -d : d;
    });
    return sorted;
  }, [snapshot, sortKey, desc, speciesFilter]);

  if (!snapshot) {
    return <div className="muted" style={{ padding: 24 }}>Create a world to list its organisms.</div>;
  }

  const header = (key: SortKey, label: string) => (
    <th
      scope="col"
      aria-sort={sortKey === key ? (desc ? 'descending' : 'ascending') : 'none'}
      style={{ cursor: 'pointer', textAlign: 'left', padding: '6px 10px', userSelect: 'none' }}
      onClick={() => {
        if (sortKey === key) setDesc(!desc);
        else {
          setSortKey(key);
          setDesc(false);
        }
      }}
    >
      {label} {sortKey === key ? (desc ? '▾' : '▴') : ''}
    </th>
  );

  const cell = (o: Organism) => ({
    background: o.id === selectedId ? 'var(--surface-raised)' : undefined,
  });

  return (
    <div style={{ overflowY: 'auto', padding: 18 }}>
      <table className="mono" style={{ width: '100%', borderCollapse: 'collapse', fontSize: 12 }}>
        <caption className="label" style={{ textAlign: 'left', paddingBottom: 8 }}>
          <span style={{ display: 'inline-flex', alignItems: 'baseline', gap: 10 }}>
            Living organisms · {rows.length} · tick {snapshot.tick}
            <label htmlFor="species-filter">Species</label>
            <select
              id="species-filter"
              value={speciesFilter}
              onChange={(e) => setSpeciesFilter(e.target.value)}
              style={{ padding: '2px 8px', fontSize: 12 }}
            >
              <option value="all">all</option>
              {speciesOptions.map((sp) => (
                <option key={sp} value={sp}>{sp}</option>
              ))}
            </select>
          </span>
        </caption>
        <thead style={{ color: 'var(--muted)', borderBottom: '1px solid var(--border)' }}>
          <tr>
            {header('id', 'ID')}
            <th scope="col" style={{ textAlign: 'left', padding: '6px 10px' }}>Species</th>
            {header('generation', 'Gen')}
            {header('energy', 'Energy')}
            {header('age', 'Age')}
            <th scope="col" style={{ textAlign: 'left', padding: '6px 10px' }}>Speed</th>
            <th scope="col" style={{ textAlign: 'left', padding: '6px 10px' }}>Vision</th>
            <th scope="col" style={{ textAlign: 'left', padding: '6px 10px' }}>Metabolism</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((o) => (
            <tr
              key={o.id}
              tabIndex={0}
              onClick={() => onSelect(o.id === selectedId ? null : o.id)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') onSelect(o.id === selectedId ? null : o.id);
              }}
              style={{ borderBottom: '1px solid var(--border)', cursor: 'pointer', ...cell(o) }}
            >
              <td style={{ padding: '4px 10px' }}>#{o.id}</td>
              <td style={{ padding: '4px 10px', color: 'var(--mint)' }}>{o.species_id}</td>
              <td style={{ padding: '4px 10px' }}>{o.generation}</td>
              <td style={{ padding: '4px 10px' }}>{fmt(o.energy, 1)}</td>
              <td style={{ padding: '4px 10px' }}>{o.age}</td>
              <td style={{ padding: '4px 10px' }}>{fmt(o.genome.speed, 2)}</td>
              <td style={{ padding: '4px 10px' }}>{fmt(o.genome.vision, 1)}</td>
              <td style={{ padding: '4px 10px' }}>{fmt(o.genome.metabolism, 2)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {rows.length === 0 && (
        <div style={{ padding: 18 }}>
          <span className="danger-text">Population is zero.</span>{' '}
          <span className="muted">Extinction is a valid simulation outcome — reset the run or change the preset.</span>
        </div>
      )}
    </div>
  );
}
