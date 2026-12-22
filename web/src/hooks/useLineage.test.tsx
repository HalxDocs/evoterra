import { renderHook, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { useLineage } from './useLineage';
import { api } from '../lib/api';

vi.mock('../lib/api', () => ({
  api: { lineage: vi.fn() },
  ApiError: class ApiError extends Error {},
}));

beforeEach(() => vi.clearAllMocks());

const chain = [
  { id: 7, parent_id: 3, born_tick: 40, died_tick: 0 },
  { id: 3, parent_id: 0, born_tick: 0, died_tick: 90, cause: 'old_age' },
];

describe('useLineage', () => {
  it('returns an empty chain without a run or organism', () => {
    const { result } = renderHook(() => useLineage(null, 7));
    expect(result.current).toEqual([]);
    expect(api.lineage).not.toHaveBeenCalled();
  });

  it('loads the ancestor chain for the selected organism', async () => {
    vi.mocked(api.lineage).mockResolvedValue(chain);
    const { result } = renderHook(() => useLineage('r1', 7));
    await waitFor(() => expect(result.current).toHaveLength(2));
    expect(api.lineage).toHaveBeenCalledWith('r1', 7);
    expect(result.current[1].cause).toBe('old_age');
  });

  it('clears when the selection goes away', async () => {
    vi.mocked(api.lineage).mockResolvedValue(chain);
    const { result, rerender } = renderHook(({ oid }) => useLineage('r1', oid), { initialProps: { oid: 7 as number | null } });
    await waitFor(() => expect(result.current).toHaveLength(2));
    rerender({ oid: null });
    expect(result.current).toEqual([]);
  });

  it('degrades to an empty chain when the API errors', async () => {
    vi.mocked(api.lineage).mockRejectedValue(new Error('offline'));
    const { result } = renderHook(() => useLineage('r1', 7));
    await waitFor(() => expect(api.lineage).toHaveBeenCalled());
    expect(result.current).toEqual([]);
  });
});
