// Minimal dependency-free SVG line chart with optional area fill.
interface Series {
  label: string;
  color: string;
  values: number[];
}

interface Props {
  series: Series[];
  height?: number;
  yLabel?: string;
  ariaLabel: string;
}

const W = 600;

export function LineChart({ series, height = 140, yLabel, ariaLabel }: Props) {
  const all = series.flatMap((s) => s.values);
  const max = Math.max(1e-9, ...all);
  const min = Math.min(0, ...all);
  const n = Math.max(1, ...series.map((s) => s.values.length));
  const x = (i: number) => (n === 1 ? 0 : (i / (n - 1)) * W);
  const y = (v: number) => height - ((v - min) / (max - min)) * (height - 4) - 2;

  return (
    <figure style={{ margin: 0 }}>
      <figcaption className="label" style={{ marginBottom: 6, display: 'flex', justifyContent: 'space-between' }}>
        <span>{yLabel}</span>
        <span style={{ display: 'flex', gap: 12 }}>
          {series.map((s) => (
            <span key={s.label} style={{ color: s.color }}>
              ■ {s.label}
            </span>
          ))}
        </span>
      </figcaption>
      <svg
        role="img"
        aria-label={ariaLabel}
        viewBox={`0 0 ${W} ${height}`}
        preserveAspectRatio="none"
        style={{ width: '100%', height, background: 'var(--surface-raised)', borderRadius: 6, border: '1px solid var(--border)' }}
      >
        {[0.25, 0.5, 0.75].map((f) => (
          <line key={f} x1={0} x2={W} y1={height * f} y2={height * f} stroke="var(--border)" strokeDasharray="3 5" strokeWidth={1} />
        ))}
        {series.map((s) => {
          if (s.values.length === 0) return null;
          const d = s.values.map((v, i) => `${i === 0 ? 'M' : 'L'}${x(i).toFixed(1)},${y(v).toFixed(1)}`).join(' ');
          return <path key={s.label} d={d} fill="none" stroke={s.color} strokeWidth={1.6} vectorEffect="non-scaling-stroke" />;
        })}
      </svg>
      <div className="mono muted" style={{ fontSize: 10, display: 'flex', justifyContent: 'space-between', marginTop: 2 }}>
        <span>0</span>
        <span>max {max.toFixed(2)}</span>
      </div>
    </figure>
  );
}
