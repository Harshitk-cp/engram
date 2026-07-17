// Dependency-free SVG viz primitives for the overview cockpit. The CSP blocks
// external scripts, so no charting library — these render straight to SVG.

// Sparkline draws a filled area + line for a small time series. It stretches to
// its container width (preserveAspectRatio="none") but keeps a crisp 1px stroke
// via non-scaling-stroke, so it looks right at any width.
export function Sparkline({
  data,
  height = 52,
  id = "spark",
}: {
  data: number[];
  height?: number;
  id?: string;
}) {
  const n = data.length;
  if (n === 0) return <div className="spark-empty" style={{ height }} />;
  const max = Math.max(1, ...data);
  const W = 100;
  const H = 100;
  const stepX = n > 1 ? W / (n - 1) : 0;
  const pts = data.map((v, i) => [n > 1 ? i * stepX : W / 2, H - (v / max) * H] as const);
  const line = pts.map(([x, y]) => `${x.toFixed(2)},${y.toFixed(2)}`).join(" ");
  const area = `0,${H} ${line} ${W},${H}`;
  const last = pts[pts.length - 1];
  return (
    <svg className="spark" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" style={{ height }} aria-hidden>
      <defs>
        <linearGradient id={`${id}-fill`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="var(--accent)" stopOpacity="0.35" />
          <stop offset="100%" stopColor="var(--accent)" stopOpacity="0" />
        </linearGradient>
      </defs>
      <polygon points={area} fill={`url(#${id}-fill)`} />
      <polyline
        points={line}
        fill="none"
        stroke="var(--accent-2)"
        strokeWidth="2"
        strokeLinejoin="round"
        strokeLinecap="round"
        vectorEffect="non-scaling-stroke"
      />
      {last && (
        <circle cx={last[0]} cy={last[1]} r="2.5" fill="var(--accent-light)" vectorEffect="non-scaling-stroke" />
      )}
    </svg>
  );
}

// ConfBar renders a confidence value (0..1) as a small track + monospaced number,
// tinted by tier when provided — the compact form used in belief tables.
export function ConfBar({ value, tier }: { value: number; tier?: string }) {
  const pct = Math.max(0, Math.min(100, Math.round(value * 100)));
  return (
    <span className="conf-bar">
      <span className="conf-track"><span className={`conf-fill ${tier ?? ""}`} style={{ width: `${pct}%` }} /></span>
      <span className="conf-num">{value.toFixed(2)}</span>
    </span>
  );
}

const TIERS = ["hot", "warm", "cold", "archive"] as const;

// TierMiniBar is a single compact stacked bar of the confidence-tier mix, for
// dense contexts like agent cards where the full TierBars list is too tall.
export function TierMiniBar({ counts }: { counts: Record<string, number> }) {
  const total = TIERS.reduce((s, t) => s + (counts[t] ?? 0), 0);
  if (total === 0) return <div className="tier-mini empty" title="No beliefs yet" />;
  return (
    <div className="tier-mini" title={TIERS.map((t) => `${t}: ${counts[t] ?? 0}`).join("  ·  ")}>
      {TIERS.map((t) => {
        const c = counts[t] ?? 0;
        if (c === 0) return null;
        return <span key={t} className={`tier-seg ${t}`} style={{ flexGrow: c }} />;
      })}
    </div>
  );
}
