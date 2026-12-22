import { act, renderHook, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { useRun } from './useRun';
import { api } from '../lib/api';
import { run } from '../test/fixtures';
import type { Snapshot } from '../types';

vi.mock('../lib/api', () => ({
  api: {
    presets: vi.fn(),
    listRuns: vi.fn(),
    createRun: vi.fn(),
    snapshot: vi.fn(),
    start: vi.fn(),
    pause: vi.fn(),
    step: vi.fn(),
    reset: vi.fn(),
    save: vi.fn(),
  },
  ApiError: class ApiError extends Error {
    code: string;
    status: number;
    constructor(status: number, code: string, message: string) {
      super(message);
      this.code = code;
      this.status = status;
    }
  },
}));

const mockedApi = vi.mocked(api);

const snapshot = { run_id: 'r1', tick: 11, organisms: [], status: 'paused' } as unknown as Snapshot;

beforeEach(() => {
  vi.clearAllMocks();
  mockedApi.presets.mockResolvedValue([]);
  mockedApi.listRuns.mockResolvedValue([]);
  mockedApi.snapshot.mockResolvedValue(snapshot);
});

describe('useRun', () => {
  it('starts empty and loads presets/runs on mount', async () => {
    const { result } = renderHook(() => useRun());
    expect(result.current.run).toBeNull();
    await waitFor(() => expect(mockedApi.presets).toHaveBeenCalled());
    expect(mockedApi.listRuns).toHaveBeenCalled();
  });

  it('creates a run and polls its snapshot', async () => {
    mockedApi.createRun.mockResolvedValue(run());
    const { result } = renderHook(() => useRun());
    await act(async () => {
      await result.current.createRun('balanced-meadow', 42, 'Meadow');
    });
    expect(mockedApi.createRun).toHaveBeenCalledWith('Meadow', 'balanced-meadow', 42, undefined);
    expect(result.current.run?.id).toBe('r1');
    await waitFor(() => expect(result.current.snapshot?.tick).toBe(11), { timeout: 2000 });
  });

  it('steps a paused run and updates the run record', async () => {
    mockedApi.createRun.mockResolvedValue(run());
    mockedApi.step.mockResolvedValue(run({ tick: 12 }));
    const { result } = renderHook(() => useRun());
    await act(async () => {
      await result.current.createRun('balanced-meadow', 42);
    });
    await act(async () => {
      await result.current.step(1);
    });
    expect(mockedApi.step).toHaveBeenCalledWith('r1', 1);
    expect(result.current.run?.tick).toBe(12);
  });

  it('surfaces API errors as readable messages', async () => {
    const { ApiError } = await import('../lib/api');
    mockedApi.createRun.mockRejectedValue(new ApiError(400, 'invalid_config', 'width out of range'));
    const { result } = renderHook(() => useRun());
    await act(async () => {
      await result.current.createRun('balanced-meadow', 1);
    });
    expect(result.current.error).toContain('invalid_config');
    expect(result.current.error).toContain('width out of range');
    act(() => result.current.clearError());
    expect(result.current.error).toBeNull();
  });

  it('restarts a running simulation when the speed changes', async () => {
    mockedApi.snapshot.mockResolvedValue({ ...snapshot, status: 'running' } as unknown as Snapshot);
    mockedApi.createRun.mockResolvedValue(run({ status: 'running' }));
    mockedApi.pause.mockResolvedValue(run({ status: 'paused' }));
    mockedApi.start.mockResolvedValue(run({ status: 'running', speed: 120 }));
    const { result } = renderHook(() => useRun());
    await act(async () => {
      await result.current.createRun('balanced-meadow', 42);
    });
    await act(async () => {
      await result.current.setSpeed(120);
    });
    expect(mockedApi.pause).toHaveBeenCalledWith('r1');
    expect(mockedApi.start).toHaveBeenCalledWith('r1', 120);
    expect(result.current.run?.speed).toBe(120);
  });

  it('saves the run and records the save time', async () => {
    mockedApi.createRun.mockResolvedValue(run());
    mockedApi.save.mockResolvedValue({ saved_tick: 10, checksum: 'abc' });
    const { result } = renderHook(() => useRun());
    await act(async () => {
      await result.current.createRun('balanced-meadow', 42);
    });
    await act(async () => {
      await result.current.save();
    });
    expect(mockedApi.save).toHaveBeenCalledWith('r1');
    expect(result.current.savedAt).not.toBeNull();
  });

  it('opens another run from the session list', async () => {
    const other = run({ id: 'r2', name: 'Other' });
    mockedApi.createRun.mockResolvedValue(run());
    mockedApi.getRun = vi.fn().mockResolvedValue(other);
    const { result } = renderHook(() => useRun());
    await act(async () => {
      await result.current.createRun('balanced-meadow', 42);
    });
    await act(async () => {
      await result.current.openRun('r2');
    });
    expect(result.current.run?.id).toBe('r2');
  });
});
