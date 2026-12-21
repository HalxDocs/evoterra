// Top bar: identity, active world, run status, seed and save indicator.
import './TopBar.css';
import type { Run } from '../../types';

interface Props {
  run: Run | null;
  savedAt: string | null;
}

const statusClass = (s: string) => (s === 'running' ? 'running' : s === 'paused' ? 'paused' : 'created');

export function TopBar({ run, savedAt }: Props) {
  return (
    <header className="topbar">
      <div className="brand">
        <strong>EVOTERRA</strong>
        <span>Artificial Life Laboratory</span>
      </div>
      <div className="spacer" />
      <div className="meta">
        {run && (
          <>
            <span className="mono">{run.name}</span>
            <span className={`status-pill ${statusClass(run.status)}`}>
              <span className="dot" aria-hidden="true" />
              {run.status}
            </span>
            <span>
              Seed <b className="mono">{run.seed}</b>
            </span>
          </>
        )}
        <span className="save-indicator">{savedAt ? `saved ${savedAt}` : 'unsaved'}</span>
      </div>
    </header>
  );
}
