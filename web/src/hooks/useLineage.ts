// Lineage chain for the selected organism, refreshed on a slow cadence.
// The chain comes from the bounded event window, so it may be partial.
import { useEffect, useState } from 'react';
import { api } from '../lib/api';
import type { LineageNode } from '../types';

export function useLineage(runId: string | null, organismId: number | null, intervalMs = 2000): LineageNode[] {
  const [chain, setChain] = useState<LineageNode[]>([]);
  useEffect(() => {
    if (!runId || organismId === null) {
      setChain([]);
      return;
    }
    let cancelled = false;
    const load = async () => {
      try {
        const nodes = await api.lineage(runId, organismId);
        if (!cancelled) setChain(nodes);
      } catch {
        if (!cancelled) setChain([]);
      }
    };
    void load();
    const timer = window.setInterval(load, intervalMs);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [runId, organismId, intervalMs]);
  return chain;
}
