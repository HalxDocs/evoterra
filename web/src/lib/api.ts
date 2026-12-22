// Typed fetch client for the EvoTerra HTTP API.
import type {
  ApiErrorBody, LineageNode, MetricsSample, OrganismDetail, Preset, Run, SimEvent, Snapshot, StorageStats, SweepRow, SweepSummary, WorldConfig,
} from '../types';

export class ApiError extends Error {
  code: string;
  status: number;
  constructor(status: number, code: string, message: string) {
    super(message);
    this.code = code;
    this.status = status;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  });
  if (!res.ok) {
    let code = 'http_error';
    let message = `request failed (${res.status})`;
    try {
      const body = (await res.json()) as ApiErrorBody;
      if (body.error) {
        code = body.error.code;
        message = body.error.message;
      }
    } catch {
      /* non-JSON error body */
    }
    throw new ApiError(res.status, code, message);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

const post = <T>(path: string, body?: unknown) =>
  request<T>(path, { method: 'POST', body: body === undefined ? undefined : JSON.stringify(body) });

export const api = {
  health: () => request<{ status: string; engine_version: string }>('/health'),

  presets: () => request<{ presets: Preset[] }>('/presets').then((r) => r.presets),

  stats: () => request<StorageStats>('/stats'),

  createRun: (name: string, preset: string, seed: number, config?: WorldConfig) =>
    post<Run>('/runs', { name, preset, seed, config }),

  /**
   * Restores a run from an engine state document (GET /runs/{id}/state).
   * The document is sent as raw text: parsing and re-serialising it would
   * round uint64 fields (rng_state, ids, counters) through float64 and lose
   * precision above 2^53, silently diverging the restored run.
   */
  importSnapshotRaw: (stateText: string, name?: string) =>
    request<Run>(`/runs/import${name ? `?name=${encodeURIComponent(name)}` : ''}`, {
      method: 'POST',
      body: stateText,
    }),

  listRuns: () => request<{ runs: Run[] }>('/runs').then((r) => r.runs ?? []),

  getRun: (id: string) => request<Run>(`/runs/${id}`),

  start: (id: string, ticksPerSecond?: number) =>
    post<Run>(`/runs/${id}/start`, ticksPerSecond ? { ticks_per_second: ticksPerSecond } : {}),

  pause: (id: string) => post<Run>(`/runs/${id}/pause`),

  step: (id: string, ticks = 1) => post<Run>(`/runs/${id}/step`, { ticks }),

  reset: (id: string) => post<Run>(`/runs/${id}/reset`),

  snapshot: (id: string) => request<Snapshot>(`/runs/${id}/snapshot`),

  organism: (id: string, oid: number) => request<OrganismDetail>(`/runs/${id}/organisms/${oid}`),

  sweep: (req: { preset: string; seeds: number; ticks: number; first_seed?: number; config?: WorldConfig }) =>
    post<{ summary: SweepSummary; runs: SweepRow[] }>('/sweeps', req),

  lineage: (id: string, oid: number) =>
    request<{ lineage: LineageNode[] }>(`/runs/${id}/lineage/${oid}`).then((r) => r.lineage ?? []),

  metrics: (id: string) =>
    request<{ metrics: MetricsSample[] }>(`/runs/${id}/metrics`).then((r) => r.metrics ?? []),

  events: (id: string, limit = 200) =>
    request<{ events: SimEvent[] }>(`/runs/${id}/events?limit=${limit}`).then((r) => r.events ?? []),

  save: (id: string) => post<{ saved_tick: number; checksum: string }>(`/runs/${id}/save`),

  exportUrl: (id: string, format: 'json' | 'csv') => `/api/runs/${id}/export?format=${format}`,
};
