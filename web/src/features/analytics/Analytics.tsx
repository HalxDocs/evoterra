// Analytics screen (blueprint §7.1): population, births/deaths, energy and
// food availability, trait distribution and the event timeline.
import { useEffect, useMemo, useState } from 'react';
import { BarChart } from '../../components/charts/BarChart';
import { LineChart } from '../../components/charts/LineChart';
import { useEvents } from '../../hooks/useEvents';
import { api } from '../../lib/api';
import { downsample, histogram, histogramLabels } from '../../lib/series';
import { fmt } from '../../lib/format';
import { palette } from '../../styles/tokens';
import { speciesColor } from '../../lib/biology';
import type { MetricsSample, Run, Snapshot } from '../../types';

interface Props {
  run: Run | null;
  snapshot?: Snapshot | null;
}

const MAX_POINTS = 240;

// Trait ranges mirror the engine's allowed ranges (SIMULATION_RULES.md).
const TRAITS = {
  speed: { label: 'Speed', min: 0.2, max: 1.5, get: (m: MetricsSample) => m.avg_speed },
  vision: { label: 'Vision', min: 2, max: 15, get: (m: MetricsSample) => m.avg_vision },
  metabolism: { label: 'Metabolism', min: 0.05, max: 0.5, get: (m: MetricsSample) => m.avg_metabolism },
  efficiency: { label: 'Efficiency', min: 0.5, max: 2, get: (m: MetricsSample) => m.avg_efficiency },
} as const;

type TraitKey = keyof typeof TRAITS;

export function Analytics({ run, snapshot }: Props) {
  const [metrics, setMetrics] = useState<MetricsSample[]>([]);
  const [traitKey, setTraitKey] = useState<TraitKey>('speed');
  const [eventFilter, setEventFilter] = useState<string>('all');
  const events = useEvents(run?.id ?? null, 3000, 100);

  // Depend on the run ID only: the run object changes on every snapshot poll
  // and would otherwise re-create this effect (and refetch) 4 times a second.
  const runId = run?.id ?? null;
  useEffect(() => {
    setMetrics([]);
    if (!runId) return;
    let cancelled = false;
    const load = async () => {
      try {
        const m = await api.metrics(runId);
        if (!cancelled) setMetrics(m);
      } catch {
        /* run may be resetting; next poll recovers */
      }
    };
    void load();
    const timer = window.setInterval(load, 2000);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [runId]);

  const points = useMemo(() => downsample(metrics, MAX_POINTS), [metrics]);

  const traitHistogram = useMemo(() => {
    const trait = TRAITS[traitKey];
    const counts = histogram(points.map(trait.get), trait.min, trait.max);
    const labels = histogramLabels(trait.min, trait.max);
    return counts.map((count, i) => ({
      label: labels[i],
      values: [{ label: 'samples', color: palette.mint, value: count }],
    }));
  }, [points, traitKey]);

  const speciesRows = useMemo(() => {
    if (!snapshot) return [];
    const living = new Map<string, number>();
    for (const o of snapshot.organisms) living.set(o.species_id, (living.get(o.species_id) ?? 0) + 1);
    const total = snapshot.organisms.length;
    return snapshot.species.map((sp) => ({
      ...sp,
      population: living.get(sp.id) ?? 0,
      share: total > 0 ? (living.get(sp.id) ?? 0) / total : 0,
    }));
  }, [snapshot]);

  // Event types present in the window, with counts, for the filter chips.
  const eventTypeCounts = useMemo(() => {
    const counts = new Map<string, number>();
    for (const e of events) {
      if (e.type === 'ate') continue; // consumption is metric-only by design
      counts.set(e.type, (counts.get(e.type) ?? 0) + 1);
    }
    return [...counts.entries()].sort(([a], [b]) => a.localeCompare(b));
  }, [events]);

  const visibleEvents = useMemo(
    () =>
      events
        .filter((e) => e.type !== 'ate' && (eventFilter === 'all' || e.type === eventFilter))
        .slice(-60)
        .reverse(),
    [events, eventFilter],
  );

  const peak = useMemo(() => {
    if (points.length === 0) return null;
    return points.reduce((best, m) => (m.population > best.population ? m : best), points[0]);
  }, [points]);

  if (!run) {
    return <div className="muted" style={{ padding: 24 }}>Start or create a run to see analytics.</div>;
  }

  return (
    <div style={{ display: 'grid', gap: 18, padding: 18, overflowY: 'auto', gridTemplateColumns: 'repeat(auto-fit, minmax(min(420px, 100%), 1fr))' }}>
      <div style={{ gridColumn: '1 / -1', display: 'flex', gap: 10, flexWrap: 'wrap' }}>
        {[
          ['population', `${points.at(-1)?.population ?? 0}`],
          ['peak', peak ? `${peak.population} @ t${peak.tick}` : '—'],
          ['species', `${points.at(-1)?.species_count ?? 1}`],
          ['tick', `${run.tick}`],
          ['status', run.status],
        ].map(([label, value]) => (
          <div key={label} className="panel mono" style={{ padding: '6px 12px', fontSize: 12 }}>
            <span className="muted">{label}: </span>
            <b style={{ color: 'var(--text)' }}>{value}</b>
          </div>
        ))}
      </div>
      <LineChart
        ariaLabel="Population over time"
        yLabel="Population"
        series={[{ label: 'population', color: palette.primary, values: points.map((m) => m.population) }]}
      />
      <BarChart
        ariaLabel="Births and deaths per interval"
        groups={points.slice(-60).map((m) => ({
          label: `t${m.tick}`,
          values: [
            { label: 'births', color: palette.primary, value: m.births },
            { label: 'deaths', color: palette.danger, value: m.deaths },
          ],
        }))}
      />
      <LineChart
        ariaLabel="Average energy over time"
        yLabel="Avg energy"
        series={[{ label: 'avg energy', color: palette.mint, values: points.map((m) => m.avg_energy) }]}
      />
      <LineChart
        ariaLabel="Food available and consumed over time"
        yLabel="Food available / eaten"
        series={[
          { label: 'food total', color: palette.food, values: points.map((m) => m.food_total) },
          { label: 'food eaten', color: palette.warning, values: points.map((m) => m.food_eaten) },
        ]}
      />
      <LineChart
        ariaLabel="Trait averages over time"
        yLabel="Trait averages"
        series={[
          { label: 'speed', color: palette.primary, values: points.map((m) => m.avg_speed) },
          { label: 'vision ÷ 10', color: palette.mint, values: points.map((m) => m.avg_vision / 10) },
          { label: 'metabolism × 10', color: palette.warning, values: points.map((m) => m.avg_metabolism * 10) },
          { label: 'efficiency', color: palette.predator, values: points.map((m) => m.avg_efficiency) },
        ]}
      />
      <section>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 6 }}>
          <label className="label" htmlFor="trait-select">Trait distribution</label>
          <select
            id="trait-select"
            value={traitKey}
            onChange={(e) => setTraitKey(e.target.value as TraitKey)}
            style={{ padding: '2px 8px', fontSize: 12 }}
          >
            {Object.entries(TRAITS).map(([key, trait]) => (
              <option key={key} value={key}>{trait.label}</option>
            ))}
          </select>
        </div>
        <BarChart
          ariaLabel={`${TRAITS[traitKey].label} distribution across sampled ticks`}
          groups={traitHistogram}
        />
      </section>
      {speciesRows.length > 0 && (
        <section className="panel" style={{ gridColumn: '1 / -1', padding: 12 }}>
          <div className="label" style={{ marginBottom: 8 }}>Species · {speciesRows.length} registered</div>
          <table className="mono" style={{ width: '100%', borderCollapse: 'collapse', fontSize: 12 }}>
            <thead>
              <tr style={{ color: 'var(--muted)', textAlign: 'left' }}>
                <th style={{ padding: '3px 8px' }}>species</th>
                <th style={{ padding: '3px 8px' }}>living</th>
                <th style={{ padding: '3px 8px' }}>share</th>
                <th style={{ padding: '3px 8px' }}>parent</th>
                <th style={{ padding: '3px 8px' }}>founded t</th>
              </tr>
            </thead>
            <tbody>
              {speciesRows.map((sp) => (
                <tr key={sp.id} style={{ borderTop: '1px solid var(--border)' }}>
                  <td style={{ padding: '3px 8px' }}>
                    <span aria-hidden="true" style={{ display: 'inline-block', width: 8, height: 8, borderRadius: '50%', background: speciesColor(sp.id), marginRight: 6 }} />
                    <span style={{ color: sp.population > 0 ? 'var(--mint)' : 'var(--muted)' }}>{sp.id}</span>
                  </td>
                  <td style={{ padding: '3px 8px' }}>{sp.population}</td>
                  <td style={{ padding: '3px 8px' }}>{(sp.share * 100).toFixed(1)}%</td>
                  <td style={{ padding: '3px 8px' }}>{sp.parent_id ?? 'founder'}</td>
                  <td style={{ padding: '3px 8px' }}>{sp.born_tick}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}
      <section style={{ gridColumn: '1 / -1' }}>
        <div style={{ display: 'flex', alignItems: 'baseline', gap: 10, flexWrap: 'wrap', marginBottom: 8 }}>
          <span className="label">Event timeline</span>
          <div role="group" aria-label="Filter events by type" style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
            <button
              aria-pressed={eventFilter === 'all'}
              onClick={() => setEventFilter('all')}
              style={{ padding: '1px 8px', fontSize: 11, borderColor: eventFilter === 'all' ? 'var(--primary)' : undefined }}
            >
              all
            </button>
            {eventTypeCounts.map(([type, count]) => (
              <button
                key={type}
                aria-pressed={eventFilter === type}
                onClick={() => setEventFilter(eventFilter === type ? 'all' : type)}
                style={{ padding: '1px 8px', fontSize: 11, borderColor: eventFilter === type ? 'var(--primary)' : undefined }}
              >
                {type} <span className="muted">{count}</span>
              </button>
            ))}
          </div>
        </div>
        {peak && (
          <div className="mono" style={{ display: 'flex', gap: 10, fontSize: 12, color: 'var(--mint)', paddingBottom: 6 }}>
            <span className="muted">t{peak.tick}</span>
            <span>◆ population peak</span>
            <span>{peak.population}</span>
          </div>
        )}
        <ol className="mono" style={{ listStyle: 'none', margin: 0, padding: 0, maxHeight: 180, overflowY: 'auto', fontSize: 12 }}>
          {visibleEvents
            .map((e, i) => (
              <li key={`${e.tick}-${i}`} style={{ display: 'flex', gap: 10, padding: '3px 0', borderBottom: '1px dashed var(--border)' }}>
                <span className="muted">t{e.tick}</span>
                <span className="green">{e.type}</span>
                {e.entity_id !== undefined && <span>#{e.entity_id}</span>}
                {e.cause && <span className="danger-text">{e.cause}</span>}
                {e.detail && <span className="muted">{e.detail}</span>}
              </li>
            ))}
        </ol>
        {events.length === 0 && <div className="muted" style={{ fontSize: 12 }}>No events recorded yet.</div>}
        {events.length > 0 && visibleEvents.length === 0 && (
          <div className="muted" style={{ fontSize: 12 }}>No {eventFilter} events in the current window.</div>
        )}
      </section>
      {points.length > 0 && (
        <div className="mono muted" style={{ fontSize: 11, gridColumn: '1 / -1' }}>
          {points.length} sampled points · latest avg energy {fmt(points[points.length - 1].avg_energy)} ·
          food total {fmt(points[points.length - 1].food_total)}
        </div>
      )}
    </div>
  );
}
