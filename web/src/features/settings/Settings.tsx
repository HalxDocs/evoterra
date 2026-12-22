// Settings screen: engine identity, resource limits, security posture and
// export actions for the active run (blueprint §2/§10/§14).
import type { Run, Snapshot } from '../../types';
import type { RunController } from '../../hooks/useRun';
import { StorageStats } from './StorageStats';

interface Props {
  run: Run | null;
  snapshot?: Snapshot | null;
  controller: RunController;
}

const LIMITS: [string, string][] = [
  ['World dimensions', '100–4000 units per side (default 800 × 600)'],
  ['Initial organisms', 'up to 2,000'],
  ['Maximum organisms', '5,000 (hard cap)'],
  ['Food patches', '1–2,000'],
  ['Autosave', 'every 1,000 ticks, plus manual save'],
  ['Local bind', '127.0.0.1 by default'],
  ['External AI services', 'none required'],
];

export function Settings({ run, snapshot, controller }: Props) {
  return (
    <div style={{ padding: 18, overflowY: 'auto', display: 'grid', gap: 18, gridTemplateColumns: 'repeat(auto-fit, minmax(min(360px, 100%), 1fr))' }}>
      <section className="panel" style={{ padding: 16 }}>
        <h3 style={{ marginTop: 0, fontSize: 14 }}>Engine</h3>
        <dl className="mono" style={{ display: 'grid', gridTemplateColumns: '1fr auto', gap: 6, fontSize: 12, margin: 0 }}>
          <dt className="muted">engine version</dt><dd style={{ margin: 0 }}>{run?.engine_version ?? 'evoterra-engine/1'}</dd>
          <dt className="muted">determinism</dt><dd style={{ margin: 0 }}>seed + config + engine version</dd>
          <dt className="muted">PRNG</dt><dd style={{ margin: 0 }}>PCG32 (state snapshot-able)</dd>
          <dt className="muted">tick order</dt><dd style={{ margin: 0 }}>regrowth → perceive → move → eat → metabolise → reproduce → age/die</dd>
        </dl>
      </section>
      <section className="panel" style={{ padding: 16 }}>
        <h3 style={{ marginTop: 0, fontSize: 14 }}>Local database</h3>
        <StorageStats />
        <p className="muted" style={{ fontSize: 11, marginBottom: 0 }}>
          Snapshots keep the newest five per run; metrics and events are the durable experiment record.
        </p>
      </section>
      <section className="panel" style={{ padding: 16 }}>
        <h3 style={{ marginTop: 0, fontSize: 14 }}>Resource limits</h3>
        <dl style={{ display: 'grid', gridTemplateColumns: '1fr auto', gap: 6, fontSize: 12, margin: 0 }}>
          {LIMITS.map(([k, v]) => (
            <div key={k} style={{ display: 'contents' }}>
              <dt className="muted">{k}</dt>
              <dd className="mono" style={{ margin: 0, textAlign: 'right' }}>{v}</dd>
            </div>
          ))}
        </dl>
      </section>
      <section className="panel" style={{ padding: 16 }}>
        <h3 style={{ marginTop: 0, fontSize: 14 }}>Active run</h3>
        {run ? (
          <>
            <dl className="mono" style={{ display: 'grid', gridTemplateColumns: '1fr auto', gap: 6, fontSize: 12, margin: 0 }}>
              <dt className="muted">run id</dt><dd style={{ margin: 0 }}>{run.id}</dd>
              <dt className="muted">preset</dt><dd style={{ margin: 0 }}>{run.preset}</dd>
              <dt className="muted">seed</dt><dd style={{ margin: 0 }}>{run.seed}</dd>
              <dt className="muted">status</dt><dd style={{ margin: 0 }}>{run.status}</dd>
              <dt className="muted">state hash</dt>
              <dd style={{ margin: 0 }} title="Canonical hash of the world state: equal hashes mean identical runs">
                {snapshot?.hash ?? '—'}
              </dd>
            </dl>
            <div style={{ display: 'flex', gap: 8, marginTop: 12, flexWrap: 'wrap' }}>
              <a className="button" href={`/api/runs/${run.id}/export?format=json`} download>
                Export run JSON
              </a>
              <a className="button" href={`/api/runs/${run.id}/export?format=csv`} download>
                Export metrics CSV
              </a>
              <a className="button" href={`/api/runs/${run.id}/snapshot`} download={`${run.id}-snapshot.json`}>
                Export snapshot JSON
              </a>
              <a className="button" href={`/api/runs/${run.id}/export?format=config`} download={`${run.id}-config.json`}>
                Export config JSON
              </a>
              <button
                title="Create a new run with the same preset and seed, from tick 0"
                onClick={() => void controller.createRun(run.preset, run.seed, `Replay · ${run.name}`)}
                disabled={controller.loading}
              >
                Replay from seed
              </button>
            </div>
          </>
        ) : (
          <p className="muted" style={{ fontSize: 13 }}>No active run. Create one from Experiments.</p>
        )}
      </section>
      <section className="panel" style={{ padding: 16 }}>
        <h3 style={{ marginTop: 0, fontSize: 14 }}>Scientific status</h3>
        <p className="muted" style={{ fontSize: 13, margin: 0 }}>
          EvoTerra is an educational and exploratory artificial-life sandbox. Its rules are
          deliberately simplified and are not a validated model of real organisms, ecology or
          evolution. Any claim about emergent behaviour should be tied to a reproducible run,
          seed, configuration and engine version.
        </p>
      </section>
    </div>
  );
}
