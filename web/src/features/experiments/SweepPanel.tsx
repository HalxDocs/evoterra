// Batch sweep panel (Experiments): run one preset across N seeds through the
// bounded API and compare aggregate outcomes without leaving the app.
import { useEffect, useState } from 'react';
import { api, ApiError } from '../../lib/api';
import { fmt } from '../../lib/format';
import type { Preset, SweepRow, SweepSummary, WorldConfig } from '../../types';

interface Props {
  presets: Preset[];
}

const MAX_SEEDS = 20;
const MAX_TICKS = 2000;

export function SweepPanel({ presets }: Props) {
  const [preset, setPreset] = useState('balanced-meadow');
  const [seeds, setSeeds] = useState(5);
  const [ticks, setTicks] = useState(300);
  // Empty string = use the preset value; numbers sweep a parameter.
  const [foodOverride, setFoodOverride] = useState('');
  const [mutationOverride, setMutationOverride] = useState('');
  const [rows, setRows] = useState<SweepRow[]>([]);
  const [summary, setSummary] = useState<SweepSummary | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Reset stale results when the parameters change.
  useEffect(() => {
    setRows([]);
    setSummary(null);
  }, [preset, seeds, ticks, foodOverride, mutationOverride]);

  // Build the config override only for the parameters the user changed.
  const buildConfig = (): WorldConfig | undefined => {
    const base = presets.find((p) => p.name === preset);
    if (!base || (foodOverride === '' && mutationOverride === '')) return undefined;
    const cfg: WorldConfig = { ...base.config, founder_genome: { ...base.config.founder_genome } };
    if (foodOverride !== '') cfg.food_patches = Number(foodOverride);
    if (mutationOverride !== '') cfg.founder_genome.mutation_rate = Number(mutationOverride);
    return cfg;
  };

  const runSweep = async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await api.sweep({ preset, seeds, ticks, first_seed: 1, config: buildConfig() });
      setRows(result.runs);
      setSummary(result.summary);
    } catch (e) {
      setError(e instanceof ApiError ? `${e.code}: ${e.message}` : String(e));
    } finally {
      setLoading(false);
    }
  };

  return (
    <section className="panel" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 10 }}>
      <header style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
        <h3 style={{ margin: 0, fontSize: 15 }}>Batch sweep</h3>
        <span className="mono muted" style={{ fontSize: 11 }}>seeds 1..N · same preset · aggregated</span>
      </header>
      <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap', alignItems: 'center' }}>
        <label className="label" htmlFor="sweep-preset">Preset</label>
        <select id="sweep-preset" value={preset} onChange={(e) => setPreset(e.target.value)}>
          {presets.map((p) => (
            <option key={p.name} value={p.name}>{p.label}</option>
          ))}
        </select>
        <label className="label" htmlFor="sweep-seeds">Seeds</label>
        <input id="sweep-seeds" type="number" min={1} max={MAX_SEEDS} value={seeds}
          onChange={(e) => setSeeds(Math.max(1, Math.min(MAX_SEEDS, Number(e.target.value))))} style={{ width: 70 }} />
        <label className="label" htmlFor="sweep-ticks">Ticks</label>
        <input id="sweep-ticks" type="number" min={0} max={MAX_TICKS} value={ticks}
          onChange={(e) => setTicks(Math.max(0, Math.min(MAX_TICKS, Number(e.target.value))))} style={{ width: 90 }} />
        <label className="label" htmlFor="sweep-food">Food patches</label>
        <input id="sweep-food" type="number" min={1} max={2000} placeholder="preset" value={foodOverride}
          onChange={(e) => setFoodOverride(e.target.value)} style={{ width: 80 }} />
        <label className="label" htmlFor="sweep-mutation">Mutation</label>
        <input id="sweep-mutation" type="number" min={0} max={0.25} step={0.01} placeholder="preset" value={mutationOverride}
          onChange={(e) => setMutationOverride(e.target.value)} style={{ width: 80 }} />
        <button className="primary" onClick={() => void runSweep()} disabled={loading}>
          {loading ? 'Running…' : 'Run sweep'}
        </button>
      </div>
      {error && <div className="danger-text" role="alert" style={{ fontSize: 12 }}>{error}</div>}
      {summary && (
        <>
          <div className="mono" style={{ fontSize: 12, display: 'flex', gap: 16, flexWrap: 'wrap' }}>
            <span className="muted">mean pop <b style={{ color: 'var(--text)' }}>{fmt(summary.mean_population, 1)}</b></span>
            <span className="muted">sd <b style={{ color: 'var(--text)' }}>{fmt(summary.std_population, 1)}</b></span>
            <span className="muted">extinction <b className={summary.extinction_rate > 0 ? 'danger-text' : 'green'}>{fmt(summary.extinction_rate * 100, 0)}%</b></span>
            <span className="muted">mean births <b style={{ color: 'var(--text)' }}>{fmt(summary.mean_births, 1)}</b></span>
            <span className="muted">mean deaths <b style={{ color: 'var(--text)' }}>{fmt(summary.mean_deaths, 1)}</b></span>
          </div>
          <table className="mono" style={{ width: '100%', borderCollapse: 'collapse', fontSize: 11 }}>
            <thead>
              <tr style={{ color: 'var(--muted)', textAlign: 'left' }}>
                <th style={{ padding: '3px 8px' }}>seed</th>
                <th style={{ padding: '3px 8px' }}>pop</th>
                <th style={{ padding: '3px 8px' }}>births</th>
                <th style={{ padding: '3px 8px' }}>deaths</th>
                <th style={{ padding: '3px 8px' }}>extinct</th>
                <th style={{ padding: '3px 8px' }}>avg energy</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={row.seed} style={{ borderTop: '1px solid var(--border)' }}>
                  <td style={{ padding: '3px 8px' }}>{row.seed}</td>
                  <td style={{ padding: '3px 8px' }}>{row.population}</td>
                  <td style={{ padding: '3px 8px' }}>{row.births}</td>
                  <td style={{ padding: '3px 8px' }}>{row.deaths}</td>
                  <td style={{ padding: '3px 8px' }} className={row.extinct ? 'danger-text' : 'muted'}>{String(row.extinct)}</td>
                  <td style={{ padding: '3px 8px' }}>{fmt(row.avg_energy, 1)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
      {!summary && !error && <div className="muted" style={{ fontSize: 12 }}>Run a sweep to compare the same preset across seeds.</div>}
    </section>
  );
}
