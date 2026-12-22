import { render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { StorageStats } from './StorageStats';
import { api } from '../../lib/api';

vi.mock('../../lib/api', () => ({
  api: { stats: vi.fn() },
  ApiError: class ApiError extends Error {},
}));

describe('StorageStats', () => {
  beforeEach(() => vi.clearAllMocks());

  it('renders row counts once loaded', async () => {
    vi.mocked(api.stats).mockResolvedValue({ runs: 3, snapshots: 15, metrics: 1200, events: 40 });
    render(<StorageStats />);
    expect(screen.getByText(/loading database stats/i)).toBeInTheDocument();
    await waitFor(() => expect(screen.getByText('1,200')).toBeInTheDocument());
    expect(screen.getByText('3')).toBeInTheDocument();
    expect(screen.getByText('15')).toBeInTheDocument();
    expect(screen.getByText('40')).toBeInTheDocument();
  });

  it('degrades gracefully when the API is unavailable', async () => {
    vi.mocked(api.stats).mockRejectedValue(new Error('offline'));
    render(<StorageStats />);
    await waitFor(() => expect(screen.getByText(/database stats unavailable/i)).toBeInTheDocument());
  });
});
