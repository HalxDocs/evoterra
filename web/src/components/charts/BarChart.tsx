// Minimal dependency-free SVG grouped bar chart.
interface Group {
  label: string;
  values: { label: string; color: string; value: number }[];
}

interface Props {
  groups: Group[];
  height?: number;
  ariaLabel: string;
}

const W = 600;

export function BarChart({ groups, height = 140, ariaLabel }: Props) {
  const max = Math.max(1e-9, ...groups.flatMap((g) => g.values.map((v) => v.value)));
  const slot = W / Math.max(1, groups.length);
  const barW = Math.max(1, (slot * 0.7) / Math.max(1, groups[0]?.values.length ?? 1));

  return (
    <figure style={{ margin: 0 }}>
      <svg
        role="img"
        aria-label={ariaLabel}
        viewBox={`0 0 ${W} ${height}`}
        preserveAspectRatio="none"
        style={{ width: '100%', height, background: 'var(--surface-raised)', borderRadius: 6, border: '1px solid var(--border)' }}
      >
        {groups.map((g, gi) =>
          g.values.map((v, vi) => {
            const h = (v.value / max) * (height - 8);
            const x = gi * slot + (slot - barW * g.values.length) / 2 + vi * barW;
            return <rect key={`${g.label}-${v.label}`} x={x} y={height - h - 2} width={barW * 0.9} height={h} fill={v.color} rx={1} />;
          }),
        )}
      </svg>
      <div className="mono muted" style={{ fontSize: 10, display: "flex", justifyContent: "space-between", marginTop: 2 }}>
        <span>{groups[0]?.label ?? ""}</span>
        <span>{groups[groups.length - 1]?.label ?? ""}</span>
      </div>
    </figure>
  );
}
