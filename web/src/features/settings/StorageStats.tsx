// Local database footprint (rows per table). Read once on mount: this is
// informational, not a live gauge.
import { useEffect, useState } from 'react';
import { api } from '../../lib/api';
import type { StorageStats as Stats } from '../../types';

export function StorageStats() {
  const [stats, setStats] = useState<Stats | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let cancelled = false;
    api
      .stats()
      .then((s) => {
        if (!cancelled) setStats(s);
      })
      .catch(() => {
        if (!cancelled) setFailed(true);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  if (failed) return <p className="muted" style={{ fontSize: 13, margin: 0 }}>Database stats unavailable.</p>;
  if (!stats) return <p className="muted" style={{ fontSize: 13, margin: 0 }}>Loading database stats…</p>;
  return (
    <dl className="mono" style={{ display: 'grid', gridTemplateColumns: '1fr auto', gap: 6, fontSize: 12, margin: 0 }}>
      {([['runs', stats.runs], ['snapshots', stats.snapshots], ['metrics samples', stats.metrics], ['events', stats.events]] as const).map(
        ([label, value]) => (
          <div key={label} style={{ display: 'contents' }}>
            <dt className="muted">{label}</dt>
            <dd style={{ margin: 0, textAlign: 'right' }}>{value.toLocaleString()}</dd>
          </div>
        ),
      )}
    </dl>
  );
}
