// Experiments screen (blueprint §7.1): preset cards with the exact
// parameters that differ from the default, seed entry, and run creation.
import { useMemo, useState } from 'react';
import type { RunController } from '../../hooks/useRun';
import { diffConfig } from '../../lib/configDiff';
import { ComparePanel } from './ComparePanel';
import { SweepPanel } from './SweepPanel';
import type { Preset, WorldConfig } from '../../types';

interface Props {
  controller: RunController;
}

function PresetCard({
  preset,
  base,
  onLaunch,
}: {
  preset: Preset;
  base: Preset | undefined;
  onLaunch: (preset: Preset, seed: number, config?: WorldConfig) => void;
}) {
  const [seed, setSeed] = useState(() => Math.floor(Math.random() * 1_000_000));
  const diffs = useMemo(() => (base ? diffConfig(base.config, preset.config) : []), [base, preset]);

  // Safe adjustable set (blueprint §2): food density, regrowth, founders and
  // mutation rate. Everything is re-validated by the API before running.
  const [customize, setCustomize] = useState(false);
  const [foodPatches, setFoodPatches] = useState(preset.config.food_patches);
  const [regrowth, setRegrowth] = useState(preset.config.food_regrowth_per_tick);
  const [founders, setFounders] = useState(preset.config.initial_organisms);
  const [mutationRate, setMutationRate] = useState(preset.config.founder_genome.mutation_rate);

  const customConfig: WorldConfig = useMemo(
    () => ({
      ...preset.config,
      food_patches: foodPatches,
      food_regrowth_per_tick: regrowth,
      initial_organisms: founders,
      founder_genome: { ...preset.config.founder_genome, mutation_rate: mutationRate },
    }),
    [preset, foodPatches, regrowth, founders, mutationRate],
  );
  const changedCount = useMemo(() => diffConfig(preset.config, customConfig).length, [preset, customConfig]);
  return (
    <article className="panel" style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 10 }}>
      <header style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
        <h3 style={{ margin: 0, fontSize: 15 }}>{preset.label}</h3>
        <span className="mono muted" style={{ fontSize: 11 }}>{preset.name}</span>
      </header>
      <p className="muted" style={{ margin: 0, fontSize: 13 }}>{preset.description}</p>
      <p style={{ margin: 0, fontSize: 12 }}>
        <span className="label">Observe</span> <span className="mint" style={{ color: 'var(--mint)' }}>{preset.question}</span>
      </p>
      <div>
        <div className="label" style={{ marginBottom: 4 }}>Differs from default</div>
        {diffs.length === 0 ? (
          <span className="muted" style={{ fontSize: 12 }}>Default configuration</span>
        ) : (
          <ul className="mono" style={{ margin: 0, paddingLeft: 16, fontSize: 11, color: 'var(--muted)', maxHeight: 110, overflowY: 'auto' }}>
            {diffs.map((d) => (
              <li key={d.key}>
                {d.key}: {d.from} → <span style={{ color: 'var(--text)' }}>{d.to}</span>
              </li>
            ))}
          </ul>
        )}
      </div>
      <div>
        <button
          aria-expanded={customize}
          aria-controls={`params-${preset.name}`}
          onClick={() => setCustomize((v) => !v)}
          style={{ padding: '2px 10px', fontSize: 12 }}
        >
          {customize ? 'Hide parameters' : 'Customize parameters'}
          {changedCount > 0 ? ` (${changedCount} changed)` : ''}
        </button>
        {customize && (
          <div
            id={`params-${preset.name}`}
            style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8, marginTop: 8, fontSize: 12 }}
          >
            <label>
              <span className="label">Food patches</span>
              <input type="number" min={1} max={2000} value={foodPatches} style={{ width: '100%' }}
                onChange={(e) => setFoodPatches(Number(e.target.value))} />
            </label>
            <label>
              <span className="label">Regrowth / tick</span>
              <input type="number" min={0} max={100} step={0.05} value={regrowth} style={{ width: '100%' }}
                onChange={(e) => setRegrowth(Number(e.target.value))} />
            </label>
            <label>
              <span className="label">Founders</span>
              <input type="number" min={0} max={2000} value={founders} style={{ width: '100%' }}
                onChange={(e) => setFounders(Number(e.target.value))} />
            </label>
            <label>
              <span className="label">Mutation rate</span>
              <input type="number" min={0} max={0.25} step={0.01} value={mutationRate} style={{ width: '100%' }}
                onChange={(e) => setMutationRate(Number(e.target.value))} />
            </label>
            {changedCount > 0 && (
              <div className="muted" style={{ gridColumn: '1 / -1', fontSize: 11 }}>
                Custom parameters override the preset for this run; the run record keeps them.
              </div>
            )}
          </div>
        )}
      </div>
      <div style={{ display: 'flex', gap: 8, marginTop: 'auto' }}>
        <label htmlFor={`seed-${preset.name}`} className="label" style={{ alignSelf: 'center' }}>Seed</label>
        <input
          id={`seed-${preset.name}`}
          className="mono"
          type="number"
          value={seed}
          onChange={(e) => setSeed(Number(e.target.value))}
          style={{ width: 120 }}
        />
        <button
          className="primary"
          onClick={() => onLaunch(preset, seed, changedCount > 0 ? customConfig : undefined)}
        >
          Launch
        </button>
      </div>
    </article>
  );
}

export function Experiments({ controller }: Props) {
  const { presets, createRun, runs, openRun, importRun, run } = controller;
  const base = presets.find((p) => p.name === 'balanced-meadow');
  return (
    <div style={{ padding: 18, overflowY: 'auto' }}>
      <p className="muted" style={{ marginTop: 0, maxWidth: 720 }}>
        Each run records its seed and configuration, so any result can be reproduced exactly:
        same seed + same configuration + same engine version ⇒ same run.
      </p>
      <div style={{ marginBottom: 14 }}>
        <label className="button" style={{ display: 'inline-flex', fontSize: 12 }}>
          Import snapshot…
          <input
            type="file"
            accept="application/json,.json"
            style={{ display: 'none' }}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) void file.text().then((text) => importRun(text));
              e.target.value = ''; // allow re-importing the same file
            }}
          />
        </label>
        <span className="muted" style={{ fontSize: 11, marginLeft: 10 }}>
          Restores a run from an exported state document and resumes exactly where it stopped.
        </span>
      </div>
      {runs.length > 0 && (
        <section className="panel" style={{ padding: 12, marginBottom: 14 }}>
          <div className="label" style={{ marginBottom: 6 }}>Session runs · open to compare</div>
          <table className="mono" style={{ width: '100%', borderCollapse: 'collapse', fontSize: 12 }}>
            <thead>
              <tr style={{ color: 'var(--muted)', textAlign: 'left' }}>
                <th style={{ padding: '4px 8px' }}>Name</th>
                <th style={{ padding: '4px 8px' }}>Preset</th>
                <th style={{ padding: '4px 8px' }}>Seed</th>
                <th style={{ padding: '4px 8px' }}>Tick</th>
                <th style={{ padding: '4px 8px' }}>Status</th>
                <th style={{ padding: '4px 8px' }}></th>
              </tr>
            </thead>
            <tbody>
              {runs.map((r) => (
                <tr key={r.id} style={{ borderTop: '1px solid var(--border)', background: r.id === run?.id ? 'var(--surface-raised)' : undefined }}>
                  <td style={{ padding: '4px 8px' }}>{r.name}</td>
                  <td style={{ padding: '4px 8px', color: 'var(--mint)' }}>{r.preset}</td>
                  <td style={{ padding: '4px 8px' }}>{r.seed}</td>
                  <td style={{ padding: '4px 8px' }}>{r.tick}</td>
                  <td style={{ padding: '4px 8px' }}>
                    {r.status}
                    {r.rebuilt && (
                      <span
                        className="muted"
                        title="No snapshot existed: this run was rebuilt from its seed and configuration, so its progress restarted."
                        style={{ marginLeft: 6, fontSize: 10, border: '1px solid var(--border)', borderRadius: 999, padding: '0 6px' }}
                      >
                        rebuilt
                      </span>
                    )}
                  </td>
                  <td style={{ padding: '4px 8px', textAlign: 'right', whiteSpace: 'nowrap' }}>
                    <button
                      style={{ padding: '1px 10px' }}
                      disabled={r.id === run?.id}
                      onClick={() => void openRun(r.id)}
                      aria-label={`Open run ${r.name}`}
                    >
                      {r.id === run?.id ? 'active' : 'open'}
                    </button>{' '}
                    <button
                      style={{ padding: '1px 10px' }}
                      onClick={() => void createRun(r.preset, r.seed, `Replay · ${r.name}`)}
                      aria-label={`Replay run ${r.name} from its seed`}
                      title="New run with the same preset and seed, from tick 0"
                    >
                      replay
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}
      <div style={{ display: 'grid', gap: 14, marginBottom: 14 }}>
        <ComparePanel runs={runs} />
        <SweepPanel presets={presets} />
      </div>
      {presets.length === 0 && (
        <div className="muted" style={{ padding: 12 }}>Loading presets… (is the API running?)</div>
      )}
      <div style={{ display: 'grid', gap: 14, gridTemplateColumns: 'repeat(auto-fill, minmax(min(320px, 100%), 1fr))' }}>
        {presets.map((p) => (
          <PresetCard
            key={p.name}
            preset={p}
            base={base}
            onLaunch={(preset, seed, config) => void createRun(preset.name, seed, undefined, config)}
          />
        ))}
      </div>
    </div>
  );
}
