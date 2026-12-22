// useRun owns the active run: creation, snapshot polling, and transport
// controls. It is the single source of live simulation state for the UI.
import { useCallback, useEffect, useRef, useState } from 'react';
import { api, ApiError } from '../lib/api';
import type { Preset, Run, Snapshot, WorldConfig } from '../types';

const POLL_MS = 250;

export interface RunController {
  run: Run | null;
  snapshot: Snapshot | null;
  presets: Preset[];
  loading: boolean;
  error: string | null;
  savedAt: string | null;

  createRun: (preset: string, seed: number, name?: string, config?: WorldConfig) => Promise<void>;
  openRun: (id: string) => Promise<void>;
  importRun: (stateJSON: string, name?: string) => Promise<void>;
  runs: Run[];
  start: () => Promise<void>;
  pause: () => Promise<void>;
  step: (ticks?: number) => Promise<void>;
  reset: () => Promise<void>;
  save: () => Promise<void>;
  setSpeed: (tps: number) => Promise<void>;
  clearError: () => void;
}

export function useRun(): RunController {
  const [run, setRun] = useState<Run | null>(null);
  const [snapshot, setSnapshot] = useState<Snapshot | null>(null);
  const [presets, setPresets] = useState<Preset[]>([]);
  const [runs, setRuns] = useState<Run[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [savedAt, setSavedAt] = useState<string | null>(null);
  const [speed, setSpeedState] = useState(30);

  const refreshRuns = useCallback(async () => {
    try {
      setRuns(await api.listRuns());
    } catch {
      /* listing is best-effort; the active run still works */
    }
  }, []);

  useEffect(() => {
    api.presets().then(setPresets).catch((e: unknown) => {
      setError(e instanceof ApiError ? e.message : String(e));
    });
    void refreshRuns();
  }, [refreshRuns]);

  // Poll the render snapshot; pauses automatically on failure.
  // A generation counter discards responses that were already in flight when
  // the world changed underneath them (reset keeps the same run id, so the
  // runId effect alone would not cancel the old request).
  const runId = run?.id ?? null;
  const pollRef = useRef<number | null>(null);
  const generationRef = useRef(0);
  useEffect(() => {
    if (!runId) {
      setSnapshot(null);
      return;
    }
    let cancelled = false;
    const generation = generationRef.current;
    const poll = async () => {
      try {
        const snap = await api.snapshot(runId);
        if (!cancelled && generation === generationRef.current) {
          setSnapshot(snap);
          setRun((prev) => (prev ? { ...prev, status: snap.status, tick: snap.tick, population: snap.organisms.length } : prev));
        }
      } catch (e) {
        if (!cancelled && generation === generationRef.current) setError(e instanceof ApiError ? e.message : String(e));
      }
    };
    void poll();
    pollRef.current = window.setInterval(poll, POLL_MS);
    return () => {
      cancelled = true;
      if (pollRef.current !== null) window.clearInterval(pollRef.current);
    };
  }, [runId]);

  const guard = useCallback(async (fn: () => Promise<void>) => {
    setLoading(true);
    try {
      await fn();
    } catch (e) {
      setError(e instanceof ApiError ? `${e.code}: ${e.message}` : String(e));
    } finally {
      setLoading(false);
    }
  }, []);

  const createRun = useCallback(
    (preset: string, seed: number, name?: string, config?: WorldConfig) =>
      guard(async () => {
        const created = await api.createRun(name ?? '', preset, seed, config);
        setSavedAt(null);
        setRun(created);
        await refreshRuns();
      }),
    [guard, refreshRuns],
  );

  const openRun = useCallback(
    (id: string) =>
      guard(async () => {
        const target = await api.getRun(id);
        setSavedAt(null);
        setRun(target);
      }),
    [guard],
  );

  const importRun = useCallback(
    (stateJSON: string, name?: string) =>
      guard(async () => {
        // Fail fast on malformed files, but forward the raw text: the engine
        // state contains uint64 values that a parse/stringify round-trip
        // would corrupt through float64 precision loss.
        JSON.parse(stateJSON);
        const created = await api.importSnapshotRaw(stateJSON, name);
        setSavedAt(null);
        setRun(created);
        await refreshRuns();
      }),
    [guard, refreshRuns],
  );

  const withRun = useCallback(
    (fn: (r: Run) => Promise<Run>) =>
      guard(async () => {
        if (!run) return;
        const updated = await fn(run);
        setRun(updated);
      }),
    [guard, run],
  );

  const start = useCallback(() => withRun((r) => api.start(r.id, speed)), [withRun, speed]);
  const pause = useCallback(() => withRun((r) => api.pause(r.id)), [withRun]);
  const step = useCallback((ticks = 1) => withRun((r) => api.step(r.id, ticks)), [withRun]);
  const reset = useCallback(
    () =>
      guard(async () => {
        if (!run) return;
        // Invalidate in-flight polls and drop the stale frame immediately:
        // the reset world restarts at tick 0.
        generationRef.current++;
        setSnapshot(null);
        const updated = await api.reset(run.id);
        setRun(updated);
        setSavedAt(null);
      }),
    [guard, run],
  );
  const save = useCallback(
    () =>
      guard(async () => {
        if (!run) return;
        await api.save(run.id);
        setSavedAt(new Date().toLocaleTimeString());
      }),
    [guard, run],
  );
  const setSpeed = useCallback(
    (tps: number) =>
      guard(async () => {
        // Apply optimistically only after the server accepted the change,
        // so a failed restart cannot leave the slider lying.
        if (run?.status === 'running') {
          await api.pause(run.id);
          const updated = await api.start(run.id, tps);
          setRun(updated);
        }
        setSpeedState(tps);
      }),
    [guard, run],
  );

  return {
    run, snapshot, presets, runs, loading, error, savedAt,
    createRun, openRun, importRun, start, pause, step, reset, save, setSpeed,
    clearError: () => setError(null),
  };
}
