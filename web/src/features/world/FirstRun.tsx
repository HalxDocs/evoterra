// First-run experience (blueprint §14): seed a world in one step with no
// account or setup. Shown on the World Lab until a run is active.
import { useState } from 'react';
import type { RunController } from '../../hooks/useRun';

interface Props {
  controller: RunController;
}

export function FirstRun({ controller }: Props) {
  const { presets, createRun, loading, runs, openRun } = controller;
  const [preset, setPreset] = useState('balanced-meadow');
  const [seed, setSeed] = useState(() => Math.floor(Math.random() * 1_000_000));

  return (
    <div style={{ flex: 1, display: 'grid', placeItems: 'center', padding: 24 }}>
      <section className="panel" style={{ padding: 28, maxWidth: 460, width: '100%' }}>
        <div className="label" style={{ marginBottom: 6 }}>HALX LAB · EXPERIMENT 001</div>
        <h1 style={{ margin: '0 0 6px', fontSize: 22, letterSpacing: '0.02em' }}>Create a world</h1>
        <p className="muted" style={{ marginTop: 0, marginBottom: 18, fontSize: 13 }}>
          Seed life and observe what emerges. Every organism has measurable traits,
          a lineage and a cause of death. No account needed.
        </p>
        <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap', alignItems: 'flex-end' }}>
          <label style={{ display: 'flex', flexDirection: 'column', gap: 4, flex: 1, minWidth: 180 }}>
            <span className="label">Preset</span>
            <select value={preset} onChange={(e) => setPreset(e.target.value)} style={{ width: '100%' }}>
              {presets.map((p) => (
                <option key={p.name} value={p.name}>{p.label}</option>
              ))}
            </select>
          </label>
          <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
            <span className="label">Seed</span>
            <input
              className="mono"
              type="number"
              value={seed}
              onChange={(e) => setSeed(Number(e.target.value))}
              style={{ width: 130 }}
            />
          </label>
        </div>
        <div style={{ display: 'flex', gap: 8, marginTop: 18, alignItems: 'center' }}>
          <button className="primary" disabled={loading || presets.length === 0} onClick={() => void createRun(preset, seed)}>
            Seed life
          </button>
          <span className="muted" style={{ fontSize: 11 }}>
            Same seed + preset ⇒ same run, every time.
          </span>
        </div>
        {runs.length > 0 && (
          <div style={{ marginTop: 18, borderTop: '1px solid var(--border)', paddingTop: 12 }}>
            <div className="label" style={{ marginBottom: 6 }}>Or reopen a saved run</div>
            <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
              {runs.slice(-3).reverse().map((r) => (
                <button
                  key={r.id}
                  onClick={() => void openRun(r.id)}
                  title={r.rebuilt ? 'Rebuilt from seed: no snapshot was saved' : undefined}
                  style={{ padding: '2px 10px', fontSize: 12 }}
                >
                  {r.name} · t{r.tick}{r.rebuilt ? ' · rebuilt' : ''}
                </button>
              ))}
            </div>
          </div>
        )}
      </section>
    </div>
  );
}
