// Analytics screen (blueprint §7.1): population, births/deaths, energy and
// food availability, trait distribution and the event timeline.
import { useEffect, useMemo, useState } from 'react';
import { BarChart } from '../../components/charts/BarChart';
import { LineChart } from '../../components/charts/LineChart';
import { useEvents } from '../../hooks/useEvents';
import { api } from '../../lib/api';
import { fmt } from '../../lib/format';
import { palette } from '../../styles/tokens';
import type { MetricsSample, Run } from '../../types';

interface Props {
  run: Run | null;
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

function downsample<T>(xs: T[], max: number): T[] {
  if (xs.length <= max) return xs;
  const stride = Math.ceil(xs.length / max);
  return xs.filter((_, i) => i % stride === 0 || i === xs.length - 1);
}

export function Analytics({ run }: Props) {
  const [metrics, setMetrics] = useState<MetricsSample[]>([]);
  const [traitKey, setTraitKey] = useState<TraitKey>('speed');
  const events = useEvents(run?.id ?? null, 3000, 100);

  useEffect(() => {
    setMetrics([]);
    if (!run) return;
    let cancelled = false;
    const load = async () => {
      try {
        const m = await api.metrics(run.id);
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
  }, [run?.id, run]); // eslint-disable-line react-hooks/exhaustive-deps

  const points = useMemo(() => downsample(metrics, MAX_POINTS), [metrics]);

  const traitHistogram = useMemo(() => {
    const trait = TRAITS[traitKey];
    const span = trait.max - trait.min;
    const buckets = new Array(10).fill(0);
    for (const m of points) {
      const v = trait.get(m);
      const i = Math.min(9, Math.max(0, Math.floor(((v - trait.min) / span) * 10)));
      buckets[i] += 1;
    }
    return buckets.map((count, i) => ({
      label: (trait.min + (i / 10) * span).toFixed(2),
      values: [{ label: 'samples', color: palette.mint, value: count }],
    }));
  }, [points, traitKey]);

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
        ariaLabel="Food available over time"
        yLabel="Food available"
        series={[{ label: 'food total', color: palette.food, values: points.map((m) => m.food_total) }]}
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
      <section style={{ gridColumn: '1 / -1' }}>
        <div className="label" style={{ marginBottom: 8 }}>Event timeline</div>
        <ol className="mono" style={{ listStyle: 'none', margin: 0, padding: 0, maxHeight: 180, overflowY: 'auto', fontSize: 12 }}>
          {events
            .filter((e) => e.type !== 'ate')
            .slice(-60)
            .reverse()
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
