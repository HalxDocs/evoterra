// Organism inspector (blueprint §7.1): header, energy bar, traits, lineage,
// recent events. Shows measured values only; never implies a trait is good.
import './Inspector.css';
import { useLineage } from '../../hooks/useLineage';
import { energyPct, health } from '../../lib/biology';
import { layoutLineage } from '../../lib/lineageTree';

// Mirrors the engine's brain input order (internal/simulation/brain.go).
const BRAIN_INPUTS = ['bias', 'target dx', 'target dy', 'distance', 'energy', 'age', 'heading cos', 'heading sin'] as const;
import { fmt } from '../../lib/format';
import type { Organism, SimEvent } from '../../types';

interface Props {
  organism: Organism | null;
  energyCapacity: number;
  events: SimEvent[];
  runId: string | null;
  onClose: () => void;
}

export function Inspector({ organism, energyCapacity, events, runId, onClose }: Props) {
  const lineage = useLineage(runId, organism?.id ?? null);
  if (!organism) {
    return (
      <aside className="inspector panel" aria-label="Organism inspector">
        <h2>Inspector</h2>
        <div className="empty">
          Select an organism in the world or the organisms table to inspect its
          energy, inherited traits, lineage and recent events.
        </div>
      </aside>
    );
  }
  const h = health(organism, energyCapacity);
  const tree = layoutLineage(organism.id, lineage, events);
  const mine = events
    .filter((e) => e.entity_id === organism.id || e.parent_id === organism.id)
    .slice(-12)
    .reverse();

  return (
    <aside className="inspector panel" aria-label="Organism inspector">
      <h2>Inspector</h2>
      <div className="org-header">
        <span className="id mono">#{organism.id}</span>
        <span className="species">{organism.species_id}</span>
        <span className="gen mono">gen {organism.generation}</span>
        <span className="gen">{organism.alive ? 'alive' : 'dead'}</span>
        <button style={{ marginLeft: 'auto', padding: '2px 10px' }} onClick={onClose} aria-label="Close inspector">
          ✕
        </button>
      </div>

      <section>
        <div className="section-title">Energy</div>
        <div className="bar" role="meter" aria-valuenow={organism.energy} aria-valuemin={0} aria-valuemax={energyCapacity} aria-label="Energy">
          <div className="fill" style={{ width: `${energyPct(organism, energyCapacity)}%` }} />
        </div>
        <div className="energy-num mono">
          {fmt(organism.energy, 1)} / {fmt(energyCapacity, 0)} · health {fmt(h, 0)}
        </div>
      </section>

      <section>
        <div className="section-title">Health (derived)</div>
        <div className="bar health">
          <div className="fill" style={{ width: `${h}%` }} />
        </div>
      </section>

      <section>
        <div className="section-title">Current action</div>
        <div className="lineage">
          <b>{organism.last_action ?? 'idle'}</b>
          {organism.target_food_id ? <> · targeting food <b>#{organism.target_food_id}</b></> : null}
          {' '}· heading <b>{organism.heading.toFixed(2)}</b> rad
        </div>
      </section>

      {organism.brain && organism.brain.length > 0 && (
        <section>
          <div className="section-title">Neural controller · {organism.brain.length} weights</div>
          <div className="brain-grid">
            {organism.brain.map((weight, i) => {
              const output = i < BRAIN_INPUTS.length ? 'turn' : 'thrust';
              const input = BRAIN_INPUTS[i % BRAIN_INPUTS.length];
              return (
                <div
                  key={i}
                  className="brain-weight"
                  title={`${output} ← ${input}: ${weight.toFixed(3)}`}
                >
                  <div className="bar-mini" aria-hidden="true">
                    <div
                      style={{
                        width: `${(Math.abs(weight) / 5) * 100}%`,
                        background: weight >= 0 ? 'var(--primary)' : 'var(--predator)',
                      }}
                    />
                  </div>
                  <span className="mono">{weight.toFixed(2)}</span>
                </div>
              );
            })}
          </div>
          <div className="muted" style={{ fontSize: 10, marginTop: 4 }}>
            first 8: turn weights · last 8: thrust weights (positive green, negative coral)
          </div>
        </section>
      )}

      <section>
        <div className="section-title">Inherited traits</div>
        <dl className="traits">
          <dt>speed</dt><dd>{fmt(organism.genome.speed, 3)}</dd>
          <dt>vision</dt><dd>{fmt(organism.genome.vision, 2)}</dd>
          <dt>metabolism</dt><dd>{fmt(organism.genome.metabolism, 3)}</dd>
          <dt>efficiency</dt><dd>{fmt(organism.genome.efficiency, 3)}</dd>
          <dt>reproduction threshold</dt><dd>{fmt(organism.genome.reproduction_threshold, 1)}</dd>
          <dt>max age</dt><dd>{organism.genome.max_age}</dd>
          <dt>mutation rate</dt><dd>{fmt(organism.genome.mutation_rate, 3)}</dd>
          <dt>age</dt><dd>{organism.age}</dd>
        </dl>
      </section>

      <section>
        <div className="section-title">Lineage</div>
        <div className="lineage">
          parent <b>{organism.parent_id === 0 ? 'founder' : `#${organism.parent_id}`}</b> · generation{' '}
          <b>{organism.generation}</b> · species <b>{organism.species_id}</b> · diet{' '}
          <b>{organism.diet === 'carnivore' ? 'carnivore' : 'herbivore'}</b>
        </div>
        {tree.rows.length > 1 && (
          <ol className="lineage-chain mono" aria-label="Lineage tree">
            {tree.rows.map((row) => (
              <li
                key={row.id}
                data-kind={row.kind}
                style={{ paddingLeft: 4 + row.depth * 12 }}
              >
                <span aria-hidden="true" style={{ color: row.kind === 'self' ? 'var(--primary)' : 'var(--border)' }}>
                  {row.kind === 'self' ? '●' : row.kind === 'ancestor' ? '└' : '├'}
                </span>
                <span style={{ color: row.kind === 'self' ? 'var(--primary)' : row.kind === 'descendant' ? 'var(--mint)' : 'var(--text)' }}>
                  #{row.id}
                </span>
                {row.bornTick !== undefined && <span className="muted">born t{row.bornTick}</span>}
                {row.diedTick !== undefined && (
                  <span className="danger-text">died t{row.diedTick}{row.cause ? ` (${row.cause})` : ''}</span>
                )}
              </li>
            ))}
          </ol>
        )}
        {tree.truncated && <div className="muted" style={{ fontSize: 11 }}>… tree truncated (bounded event window)</div>}
      </section>

      <section>
        <div className="section-title">Recent events</div>
        {mine.length === 0 ? (
          <div className="muted" style={{ fontSize: 12 }}>No events for this organism in the current window (history is bounded).</div>
        ) : (
          <ul className="events">
            {mine.map((e, i) => (
              <li key={`${e.tick}-${e.type}-${i}`}>
                <span className="type">{e.type}</span>
                <span className="when">t{e.tick}</span>
                {e.cause && <span className="muted">cause {e.cause}</span>}
                {e.amount !== undefined && e.amount > 0 && <span className="amber">+{fmt(e.amount, 2)} food</span>}
                {e.detail && <span className="muted">{e.detail}</span>}
              </li>
            ))}
          </ul>
        )}
      </section>
    </aside>
  );
}
