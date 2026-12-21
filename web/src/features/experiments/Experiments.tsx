// Experiments screen (blueprint §7.1): preset cards with the exact
// parameters that differ from the default, seed entry, and run creation.
import { useMemo, useState } from 'react';
import type { RunController } from '../../hooks/useRun';
import type { Preset, WorldConfig } from '../../types';

interface Props {
  controller: RunController;
}

/** Flat parameter diff between two configs (for "exactly what differs"). */
export function diffConfig(base: WorldConfig, other: WorldConfig): { key: string; from: string; to: string }[] {
  const out: { key: string; from: string; to: string }[] = [];
  const fmtVal = (v: unknown): string => (typeof v === 'object' ? JSON.stringify(v) : String(v));
  for (const key of Object.keys(other) as (keyof WorldConfig)[]) {
    const a = base[key];
    const b = other[key];
    if (typeof a === 'object' || typeof b === 'object') {
      if (JSON.stringify(a) !== JSON.stringify(b)) out.push({ key, from: fmtVal(a), to: fmtVal(b) });
    } else if (a !== b) {
      out.push({ key, from: fmtVal(a), to: fmtVal(b) });
    }
  }
  return out;
}

function PresetCard({ preset, base, onLaunch }: { preset: Preset; base: Preset | undefined; onLaunch: (preset: Preset, seed: number) => void }) {
  const [seed, setSeed] = useState(() => Math.floor(Math.random() * 1_000_000));
  const diffs = useMemo(() => (base ? diffConfig(base.config, preset.config) : []), [base, preset]);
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
        <button className="primary" onClick={() => onLaunch(preset, seed)}>Launch</button>
      </div>
    </article>
  );
}

export function Experiments({ controller }: Props) {
  const { presets, createRun } = controller;
  const base = presets.find((p) => p.name === 'balanced-meadow');
  return (
    <div style={{ padding: 18, overflowY: 'auto' }}>
      <p className="muted" style={{ marginTop: 0, maxWidth: 720 }}>
        Each run records its seed and configuration, so any result can be reproduced exactly:
        same seed + same configuration + same engine version ⇒ same run.
      </p>
      <div style={{ display: 'grid', gap: 14, gridTemplateColumns: 'repeat(auto-fill, minmax(min(320px, 100%), 1fr))' }}>
        {presets.map((p) => (
          <PresetCard key={p.name} preset={p} base={base} onLaunch={(preset, seed) => void createRun(preset.name, seed)} />
        ))}
      </div>
    </div>
  );
}
