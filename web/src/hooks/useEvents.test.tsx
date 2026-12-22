import { renderHook, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { useEvents } from './useEvents';
import { api } from '../lib/api';

vi.mock('../lib/api', () => ({
  api: { events: vi.fn() },
  ApiError: class ApiError extends Error {},
}));

beforeEach(() => vi.clearAllMocks());

describe('useEvents', () => {
  it('does nothing without a run id', () => {
    const { result } = renderHook(() => useEvents(null));
    expect(api.events).not.toHaveBeenCalled();
    expect(result.current).toEqual([]);
  });

  it('loads events and keeps polling on the given cadence', async () => {
    vi.mocked(api.events).mockResolvedValue([{ tick: 1, type: 'born', entity_id: 2 }]);
    const { result } = renderHook(() => useEvents('r1', 20, 50));
    await waitFor(() => expect(result.current).toHaveLength(1));
    expect(api.events).toHaveBeenCalledWith('r1', 50);
    const callsAfterFirst = vi.mocked(api.events).mock.calls.length;
    await waitFor(() => expect(vi.mocked(api.events).mock.calls.length).toBeGreaterThan(callsAfterFirst));
  });

  it('clears events when the run changes to null', async () => {
    vi.mocked(api.events).mockResolvedValue([{ tick: 1, type: 'born', entity_id: 2 }]);
    const { result, rerender } = renderHook(({ id }) => useEvents(id, 20), { initialProps: { id: 'r1' as string | null } });
    await waitFor(() => expect(result.current).toHaveLength(1));
    rerender({ id: null });
    expect(result.current).toEqual([]);
  });

  it('degrades to an empty list when the API errors', async () => {
    vi.mocked(api.events).mockRejectedValue(new Error('offline'));
    const { result } = renderHook(() => useEvents('r1', 20));
    await waitFor(() => expect(vi.mocked(api.events)).toHaveBeenCalled());
    expect(result.current).toEqual([]);
  });
});
