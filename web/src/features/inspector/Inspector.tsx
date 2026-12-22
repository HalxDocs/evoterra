// Organism inspector (blueprint §7.1): header, energy bar, traits, lineage,
// recent events. Shows measured values only; never implies a trait is good.
import './Inspector.css';
import { useLineage } from '../../hooks/useLineage';
import { energyPct, health } from '../../lib/biology';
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
          <b>{organism.generation}</b> · species <b>{organism.species_id}</b>
        </div>
        {lineage.length > 1 && (
          <ol className="lineage-chain mono">
            {lineage.slice(1, 9).map((node) => (
              <li key={node.id}>
                <span>#{node.id}</span>
                {node.born_tick > 0 ? (
                  <span className="muted">born t{node.born_tick}</span>
                ) : (
                  <span className="muted">founder</span>
                )}
                {node.died_tick > 0 && (
                  <span className="danger-text">died t{node.died_tick}{node.cause ? ` (${node.cause})` : ''}</span>
                )}
              </li>
            ))}
          </ol>
        )}
        {lineage.length > 9 && <div className="muted" style={{ fontSize: 11 }}>… {lineage.length - 9} more ancestors</div>}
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
