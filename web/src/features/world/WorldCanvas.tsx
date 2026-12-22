// Canvas 2D renderer for the world: the hero view (blueprint §7.1).
// Draws food patches (amber), organisms (green, radius by energy), a subtle
// grid, hover tooltip and click-to-select. Supports wheel zoom and drag pan
// with a reset-view control. Rendering only: no simulation rules here.
import { useCallback, useEffect, useMemo, useRef, useState, type MouseEvent as ReactMouseEvent, type WheelEvent as ReactWheelEvent } from 'react';
import { useElementSize } from '../../hooks/useElementSize';
import { speciesColor } from '../../lib/biology';
import { clamp } from '../../lib/format';
import { palette } from '../../styles/tokens';
import type { Organism, Snapshot } from '../../types';

interface Props {
  snapshot: Snapshot | null;
  selectedId: number | null;
  onSelect: (id: number | null) => void;
}

interface View {
  scale: number;
  offsetX: number;
  offsetY: number;
}

interface HoverState {
  organism: Organism;
  screenX: number;
  screenY: number;
}

interface DebugInfo {
  drawMs: number;
  drawsPerSec: number;
  lastDrawAt: number;
}

const MIN_ZOOM = 1;
const MAX_ZOOM = 8;

export function WorldCanvas({ snapshot, selectedId, onSelect }: Props) {
  const [containerRef, size] = useElementSize<HTMLDivElement>();
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [zoom, setZoom] = useState(1);
  const [pan, setPan] = useState({ x: 0, y: 0 });
  const [hover, setHover] = useState<HoverState | null>(null);
  const dragRef = useRef<{ startX: number; startY: number; panX: number; panY: number } | null>(null);
  // Developer observability (blueprint §9): draw latency + draw rate.
  const [showDebug, setShowDebug] = useState(false);
  const [debug, setDebug] = useState<DebugInfo>({ drawMs: 0, drawsPerSec: 0, lastDrawAt: 0 });
  const drawTimesRef = useRef<number[]>([]);

  // Fit the world into the canvas, preserving aspect ratio, then apply zoom/pan.
  const view = useMemo<View>(() => {
    if (!snapshot || size.width === 0 || size.height === 0) {
      return { scale: 1, offsetX: 0, offsetY: 0 };
    }
    const fit = Math.min(size.width / snapshot.width, size.height / snapshot.height);
    const scale = fit * zoom;
    const worldW = snapshot.width * scale;
    const worldH = snapshot.height * scale;
    return {
      scale,
      offsetX: (size.width - worldW) / 2 + pan.x,
      offsetY: (size.height - worldH) / 2 + pan.y,
    };
  }, [snapshot, size, zoom, pan]);

  const toWorld = useCallback(
    (sx: number, sy: number): { x: number; y: number } => ({
      x: (sx - view.offsetX) / view.scale,
      y: (sy - view.offsetY) / view.scale,
    }),
    [view],
  );

  // Draw the current frame whenever data or view changes.
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas || size.width === 0 || size.height === 0) return;
    const dpr = window.devicePixelRatio || 1;
    canvas.width = size.width * dpr;
    canvas.height = size.height * dpr;
    canvas.style.width = `${size.width}px`;
    canvas.style.height = `${size.height}px`;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

    // Background + subtle grid (blueprint: dark grid, not a gaming dashboard).
    ctx.fillStyle = palette.background;
    ctx.fillRect(0, 0, size.width, size.height);
    if (!snapshot) return;

    const { scale, offsetX, offsetY } = view;
    const t0 = performance.now();
    ctx.strokeStyle = 'rgba(38, 54, 64, 0.55)';
    ctx.lineWidth = 1;
    const gridStep = 100 * scale;
    if (gridStep > 6) {
      for (let gx = 0; gx <= snapshot.width; gx += 100) {
        const sx = offsetX + gx * scale;
        ctx.beginPath();
        ctx.moveTo(sx, offsetY);
        ctx.lineTo(sx, offsetY + snapshot.height * scale);
        ctx.stroke();
      }
      for (let gy = 0; gy <= snapshot.height; gy += 100) {
        const sy = offsetY + gy * scale;
        ctx.beginPath();
        ctx.moveTo(offsetX, sy);
        ctx.lineTo(offsetX + snapshot.width * scale, sy);
        ctx.stroke();
      }
    }
    // World boundary.
    ctx.strokeStyle = palette.border;
    ctx.strokeRect(offsetX, offsetY, snapshot.width * scale, snapshot.height * scale);

    // Food patches: amber clusters, radius by amount, no heavy glow.
    for (const f of snapshot.food) {
      if (f.amount <= 0) continue;
      const frac = f.capacity > 0 ? clamp(f.amount / f.capacity, 0, 1) : 0;
      const r = (2 + 5 * Math.sqrt(frac)) * clamp(scale / 2, 0.6, 2.2);
      ctx.beginPath();
      ctx.fillStyle = `rgba(229, 184, 92, ${0.25 + 0.55 * frac})`;
      ctx.arc(offsetX + f.x * scale, offsetY + f.y * scale, r, 0, Math.PI * 2);
      ctx.fill();
    }

    // Organisms: radius by energy fraction; selected gets a mint ring.
    const capacity = snapshot.energy_capacity;
    for (const o of snapshot.organisms) {
      const sx = offsetX + o.x * scale;
      const sy = offsetY + o.y * scale;
      const energyFrac = clamp(o.energy / capacity, 0, 1);
      const r = (1.6 + 2.4 * energyFrac) * clamp(scale / 2, 0.7, 2.4);
      ctx.beginPath();
      ctx.fillStyle =
        o.id === selectedId
          ? palette.mint
          : o.diet === 'carnivore'
            ? palette.predator
            : speciesColor(o.species_id);
      ctx.arc(sx, sy, r, 0, Math.PI * 2);
      ctx.fill();
      if (o.id === selectedId) {
        ctx.beginPath();
        ctx.strokeStyle = palette.mint;
        ctx.lineWidth = 1.5;
        ctx.arc(sx, sy, r + 4, 0, Math.PI * 2);
        ctx.stroke();
        // Direction tick: second signal beyond colour.
        ctx.beginPath();
        ctx.moveTo(sx, sy);
        ctx.lineTo(sx + Math.cos(o.heading) * (r + 8), sy + Math.sin(o.heading) * (r + 8));
        ctx.stroke();
      }
    }

    // Developer observability: measure this draw and expose it in the overlay.
    const now = performance.now();
    const times = drawTimesRef.current;
    times.push(now);
    while (times.length > 0 && times[0] < now - 2000) times.shift();
    const drawsPerSec = times.length > 1 ? ((times.length - 1) * 1000) / (now - times[0]) : 0;
    if (showDebug) {
      setDebug({ drawMs: now - t0, drawsPerSec, lastDrawAt: now });
    }
  }, [snapshot, size, view, selectedId, showDebug]);

  const pickOrganism = useCallback(
    (sx: number, sy: number): Organism | null => {
      if (!snapshot) return null;
      const { x, y } = toWorld(sx, sy);
      let best: Organism | null = null;
      let bestDist = 8 / view.scale; // 8 screen px hit radius
      for (const o of snapshot.organisms) {
        const d = Math.hypot(o.x - x, o.y - y);
        if (d < bestDist) {
          best = o;
          bestDist = d;
        }
      }
      return best;
    },
    [snapshot, toWorld, view.scale],
  );

  const handleMouseMove = (e: ReactMouseEvent<HTMLCanvasElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    const sx = e.clientX - rect.left;
    const sy = e.clientY - rect.top;
    if (dragRef.current) {
      const d = dragRef.current;
      setPan({ x: d.panX + (sx - d.startX), y: d.panY + (sy - d.startY) });
      return;
    }
    const o = pickOrganism(sx, sy);
    setHover(o ? { organism: o, screenX: sx, screenY: sy } : null);
  };

  const handleMouseDown = (e: ReactMouseEvent<HTMLCanvasElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    dragRef.current = {
      startX: e.clientX - rect.left,
      startY: e.clientY - rect.top,
      panX: pan.x,
      panY: pan.y,
    };
  };

  const handleMouseUp = (e: ReactMouseEvent<HTMLCanvasElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    const sx = e.clientX - rect.left;
    const sy = e.clientY - rect.top;
    const dragged = dragRef.current
      ? Math.hypot(sx - dragRef.current.startX, sy - dragRef.current.startY) > 4
      : false;
    dragRef.current = null;
    if (!dragged) {
      const o = pickOrganism(sx, sy);
      onSelect(o ? o.id : null);
    }
  };

  const handleWheel = (e: ReactWheelEvent<HTMLCanvasElement>) => {
    const factor = e.deltaY < 0 ? 1.15 : 1 / 1.15;
    setZoom((z) => clamp(z * factor, MIN_ZOOM, MAX_ZOOM));
  };

  const resetView = () => {
    setZoom(1);
    setPan({ x: 0, y: 0 });
  };

  return (
    <div
      ref={containerRef}
      style={{ position: 'relative', flex: 1, minHeight: 0, borderRadius: 'var(--radius)', overflow: 'hidden', border: '1px solid var(--border)' }}
    >
      <canvas
        ref={canvasRef}
        role="img"
        aria-label={`Simulation world at tick ${snapshot?.tick ?? 0} with ${snapshot?.organisms.length ?? 0} organisms`}
        style={{ display: 'block', cursor: hover ? 'pointer' : 'grab' }}
        onMouseMove={handleMouseMove}
        onMouseDown={handleMouseDown}
        onMouseUp={handleMouseUp}
        onMouseLeave={() => {
          setHover(null);
          dragRef.current = null;
        }}
        onWheel={handleWheel}
      />
      {hover && (
        <div
          className="mono"
          style={{
            position: 'absolute', pointerEvents: 'none',
            left: Math.min(hover.screenX + 12, size.width - 190),
            top: Math.max(hover.screenY - 52, 4),
            background: 'var(--surface-raised)', border: '1px solid var(--border)',
            borderRadius: 6, padding: '6px 10px', fontSize: 12, whiteSpace: 'nowrap',
          }}
        >
          <div>
            #{hover.organism.id} · {hover.organism.species_id} · gen {hover.organism.generation}
            {hover.organism.diet === 'carnivore' ? ' · carnivore' : ''}
          </div>
          <div className="muted">energy {hover.organism.energy.toFixed(1)} · age {hover.organism.age}</div>
        </div>
      )}
      <div style={{ position: 'absolute', right: 10, top: 10, display: 'flex', gap: 6 }}>
        <span className="mono muted" style={{ fontSize: 11, alignSelf: 'center' }}>{zoom.toFixed(1)}×</span>
        <button
          onClick={() => setShowDebug((v) => !v)}
          aria-pressed={showDebug}
          title="Toggle developer overlay (draw latency, draw rate, entity counts)"
        >
          Debug
        </button>
        <button onClick={resetView} disabled={zoom === 1 && pan.x === 0 && pan.y === 0} aria-label="Reset view">
          Reset view
        </button>
      </div>
      {showDebug && (
        <div
          className="mono"
          aria-label="Debug overlay"
          style={{
            position: 'absolute', left: 10, top: 10, pointerEvents: 'none',
            background: 'rgba(17, 26, 34, 0.9)', border: '1px solid var(--border)',
            borderRadius: 6, padding: '6px 10px', fontSize: 11, lineHeight: 1.7,
            color: 'var(--muted)',
          }}
        >
          <div>tick <b style={{ color: 'var(--text)' }}>{snapshot?.tick ?? 0}</b></div>
          <div>organisms <b style={{ color: 'var(--text)' }}>{snapshot?.organisms.length ?? 0}</b> · food {snapshot?.food.length ?? 0}</div>
          <div>draw <b style={{ color: 'var(--text)' }}>{debug.drawMs.toFixed(2)} ms</b> · {debug.drawsPerSec.toFixed(1)} draws/s</div>
          <div>view {zoom.toFixed(2)}× · pan {Math.round(pan.x)},{Math.round(pan.y)}</div>
        </div>
      )}
      {!snapshot && (
        <div style={{ position: 'absolute', inset: 0, display: 'grid', placeItems: 'center', color: 'var(--muted)' }}>
          Create a world to begin observing.
        </div>
      )}
    </div>
  );
}
