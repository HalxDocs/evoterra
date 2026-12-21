// Slow-cadence event polling for the inspector and analytics timeline.
// Events are an append-only window server-side; 2s polling keeps it cheap.
import { useEffect, useState } from 'react';
import { api, ApiError } from '../lib/api';
import type { SimEvent } from '../types';

export function useEvents(runId: string | null, intervalMs = 2000, limit = 200): SimEvent[] {
  const [events, setEvents] = useState<SimEvent[]>([]);
  useEffect(() => {
    if (!runId) {
      setEvents([]);
      return;
    }
    let cancelled = false;
    const load = async () => {
      try {
        const evs = await api.events(runId, limit);
        if (!cancelled) setEvents(evs);
      } catch (e) {
        if (!cancelled && e instanceof ApiError) setEvents([]);
      }
    };
    void load();
    const timer = window.setInterval(load, intervalMs);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [runId, intervalMs, limit]);
  return events;
}
