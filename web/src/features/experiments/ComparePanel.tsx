// Compare two session runs side by side: configuration differences (exactly
// which parameters differ) and aligned population / energy series.
import { useEffect, useMemo, useState } from 'react';
import { LineChart } from '../../components/charts/LineChart';
import { api } from '../../lib/api';
import { diffConfig } from '../../lib/configDiff';
import { downsample } from '../../lib/series';
import { palette } from '../../styles/tokens';
import type { MetricsSample, Run } from '../../types';

interface Props {
  runs: Run[];
}

const MAX_POINTS = 120;

export function ComparePanel({ runs }: Props) {
  const [aId, setAId] = useState(runs[0]?.id ?? '');
  const [bId, setBId] = useState(runs[1]?.id ?? '');
  const [metricsA, setMetricsA] = useState<MetricsSample[]>([]);
  const [metricsB, setMetricsB] = useState<MetricsSample[]>([]);

  // Keep selections valid as the run list changes (new runs, resets).
  useEffect(() => {
    if (!runs.some((r) => r.id === aId)) setAId(runs[0]?.id ?? '');
    if (!runs.some((r) => r.id === bId) || bId === aId) setBId(runs.find((r) => r.id !== aId)?.id ?? '');
  }, [runs, aId, bId]);

  useEffect(() => {
    if (!aId) return;
    let cancelled = false;
    api.metrics(aId).then((m) => !cancelled && setMetricsA(m)).catch(() => !cancelled && setMetricsA([]));
    return () => { cancelled = true; };
  }, [aId]);

  useEffect(() => {
    if (!bId) return;
    let cancelled = false;
    api.metrics(bId).then((m) => !cancelled && setMetricsB(m)).catch(() => !cancelled && setMetricsB([]));
    return () => { cancelled = true; };
  }, [bId]);

  const a = runs.find((r) => r.id === aId);
  const b = runs.find((r) => r.id === bId);
  const diffs = useMemo(() => (a && b ? diffConfig(a.config, b.config) : []), [a, b]);

  const seriesA = useMemo(() => downsample(metricsA, MAX_POINTS), [metricsA]);
  const seriesB = useMemo(() => downsample(metricsB, MAX_POINTS), [metricsB]);

  if (runs.length < 2) {
    return (
      <section className="panel" style={{ padding: 16 }}>
        <h3 style={{ margin: '0 0 6px', fontSize: 15 }}>Compare runs</h3>
        <p className="muted" style={{ margin: 0, fontSize: 13 }}>
          Create at least two runs (launch a preset, or replay one) to compare their
          configuration and trajectories side by side.
        </p>
      </section>
    );
  }

  const picker = (label: string, value: string, onChange: (v: string) => void, exclude: string) => (
    <label style={{ display: 'flex', flexDirection: 'column', gap: 4, flex: 1, minWidth: 180 }}>
      <span className="label">{label}</span>
      <select value={value} onChange={(e) => onChange(e.target.value)} style={{ width: '100%' }}>
        {runs.filter((r) => r.id !== exclude).map((r) => (
          <option key={r.id} value={r.id}>{r.name} · t{r.tick}</option>
        ))}
      </select>
    </label>
  );

  return (
    <section className="panel" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 12 }}>
      <header style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', flexWrap: 'wrap', gap: 8 }}>
        <h3 style={{ margin: 0, fontSize: 15 }}>Compare runs</h3>
        <span className="mono muted" style={{ fontSize: 11 }}>
          {diffs.length} parameter{diffs.length === 1 ? '' : 's'} differ
        </span>
      </header>
      <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
        {picker('Run A', aId, setAId, bId)}
        {picker('Run B', bId, setBId, aId)}
      </div>
      {diffs.length > 0 && (
        <div>
          <div className="label" style={{ marginBottom: 4 }}>Differences (A → B)</div>
          <ul className="mono" style={{ margin: 0, paddingLeft: 16, fontSize: 11, color: 'var(--muted)', maxHeight: 90, overflowY: 'auto' }}>
            {diffs.map((d) => (
              <li key={d.key}>{d.key}: {d.from} → <span style={{ color: 'var(--text)' }}>{d.to}</span></li>
            ))}
          </ul>
        </div>
      )}
      <div style={{ display: 'grid', gap: 12, gridTemplateColumns: 'repeat(auto-fit, minmax(min(320px, 100%), 1fr))' }}>
        <LineChart
          ariaLabel="Population comparison of the two runs"
          yLabel="Population · A vs B"
          series={[
            { label: 'A population', color: palette.primary, values: seriesA.map((m) => m.population) },
            { label: 'B population', color: palette.predator, values: seriesB.map((m) => m.population) },
          ]}
        />
        <LineChart
          ariaLabel="Average energy comparison of the two runs"
          yLabel="Avg energy · A vs B"
          series={[
            { label: 'A energy', color: palette.mint, values: seriesA.map((m) => m.avg_energy) },
            { label: 'B energy', color: palette.warning, values: seriesB.map((m) => m.avg_energy) },
          ]}
        />
      </div>
      {(seriesA.length === 0 || seriesB.length === 0) && (
        <div className="muted" style={{ fontSize: 12 }}>
          One of the runs has no sampled metrics yet — run it for a while to collect data.
        </div>
      )}
    </section>
  );
}
