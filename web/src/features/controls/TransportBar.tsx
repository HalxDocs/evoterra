// Bottom transport bar: simulation controls (blueprint §7.1 interaction table).
import { useEffect, useState } from 'react';
import './TransportBar.css';
import type { RunController } from '../../hooks/useRun';
import type { Snapshot } from '../../types';

interface Props {
  controller: RunController;
  snapshot: Snapshot | null;
  speed: number;
  onSpeedChange: (tps: number) => void;
}

export function TransportBar({ controller, snapshot, speed, onSpeedChange }: Props) {
  const { run, loading, start, pause, step, reset, save } = controller;
  const [confirmReset, setConfirmReset] = useState(false);
  // Draft value while dragging: the ticking loop restarts once, on release.
  const [draftSpeed, setDraftSpeed] = useState(speed);
  useEffect(() => setDraftSpeed(speed), [speed]);
  const running = run?.status === 'running';

  return (
    <div className="transport" role="toolbar" aria-label="Simulation controls">
      <div className="group">
        {running ? (
          <button className="primary" onClick={() => void pause()} disabled={loading}>
            ❚❚ Pause
          </button>
        ) : (
          <button className="primary" onClick={() => void start()} disabled={!run || loading}>
            ▶ Start
          </button>
        )}
        <button onClick={() => void step(1)} disabled={!run || running || loading} title="Advance exactly one tick">
          Step
        </button>
        {confirmReset ? (
          <>
            <button
              className="danger"
              onClick={() => {
                void reset();
                setConfirmReset(false);
              }}
              disabled={loading}
            >
              Confirm reset
            </button>
            <button onClick={() => setConfirmReset(false)}>Cancel</button>
          </>
        ) : (
          <button onClick={() => setConfirmReset(true)} disabled={!run || loading}>
            Reset
          </button>
        )}
      </div>
      <div className="divider" />
      <div className="group">
        <label htmlFor="speed" className="label">Speed</label>
        <input
          id="speed"
          type="range"
          min={1}
          max={200}
          step={1}
          value={draftSpeed}
          onChange={(e) => setDraftSpeed(Number(e.target.value))}
          onPointerUp={() => onSpeedChange(draftSpeed)}
          onKeyUp={() => onSpeedChange(draftSpeed)}
          onTouchEnd={() => onSpeedChange(draftSpeed)}
          aria-valuetext={`${draftSpeed} ticks per second`}
        />
        <span className="speed-value mono">{draftSpeed} ticks/s</span>
      </div>
      <div className="divider" />
      <div className="group tick-readout mono">
        Tick <b>{snapshot?.tick ?? 0}</b> · Pop <b>{snapshot?.organisms.length ?? 0}</b>
        {snapshot?.extinct && <span className="danger-text"> · extinct</span>}
      </div>
      <div style={{ flex: 1 }} />
      <button onClick={() => void save()} disabled={!run || loading}>Save snapshot</button>
    </div>
  );
}
