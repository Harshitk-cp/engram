import { Link } from "react-router-dom";
import { AsyncState } from "../hooks";
import { InfoIcon } from "./icons";

export function Spinner() {
  return <div className="spinner" />;
}

export function Loading() {
  return (
    <div className="center">
      <Spinner />
    </div>
  );
}

export function ErrorBox({ message }: { message: string }) {
  return <div className="error-box">{message}</div>;
}

export function Empty({ title, hint }: { title: string; hint?: string }) {
  return (
    <div className="empty">
      <div className="empty-icon">
        <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.4">
          <circle cx="12" cy="12" r="9" />
          <path d="M8 12h8" />
        </svg>
      </div>
      <div style={{ fontWeight: 600, color: "var(--text-secondary)" }}>{title}</div>
      {hint && <div style={{ marginTop: 6 }}>{hint}</div>}
    </div>
  );
}

// Skeleton is a shimmering placeholder block sized by the caller.
export function Skeleton({ w, h, style }: { w?: string | number; h?: string | number; style?: React.CSSProperties }) {
  return <div className="skeleton" style={{ width: w, height: h, ...style }} />;
}

// ListSkeleton is the default content-shaped loading state for AsyncView — a few
// placeholder cards, which read far better than a bare spinner + layout jump.
export function ListSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <div className="grid" style={{ gap: 10 }}>
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="card" style={{ padding: 16 }}>
          <Skeleton w="38%" h={14} />
          <Skeleton w="72%" h={12} style={{ marginTop: 10 }} />
        </div>
      ))}
    </div>
  );
}

// AsyncView renders loading/error/empty/content states for a useAsync result.
export function AsyncView<T>({
  state,
  children,
  empty,
  skeleton,
}: {
  state: AsyncState<T>;
  children: (data: T) => React.ReactNode;
  empty?: (data: T) => boolean;
  skeleton?: React.ReactNode;
}) {
  if (state.loading && state.data == null) return <>{skeleton ?? <ListSkeleton />}</>;
  if (state.error) return <ErrorBox message={state.error} />;
  if (state.data == null) return <>{skeleton ?? <ListSkeleton />}</>;
  if (empty && empty(state.data)) return <Empty title="Nothing here yet" />;
  return <>{children(state.data)}</>;
}

// Segmented is a pill group of mutually-exclusive options — the cockpit's
// replacement for the old `sm`/`secondary sm` button-pair toggles.
export function Segmented<T extends string>({
  options, value, onChange, wrap,
}: {
  options: { value: T; label: string }[];
  value: T;
  onChange: (v: T) => void;
  wrap?: boolean;
}) {
  return (
    <div className={`segmented ${wrap ? "wrap" : ""}`}>
      {options.map((o) => (
        <button key={o.value} type="button" className={o.value === value ? "active" : ""} onClick={() => onChange(o.value)}>
          {o.label}
        </button>
      ))}
    </div>
  );
}

export function Stat({ label, value, warn, hint, to }: { label: string; value: React.ReactNode; warn?: boolean; hint?: string; to?: string }) {
  const inner = (
    <>
      <div className="stat-value">{value}</div>
      <div className="stat-label">
        {label}
        {hint && <span className="stat-info" aria-hidden><InfoIcon size={12} /></span>}
      </div>
    </>
  );
  const cls = `stat ${warn ? "warn" : ""} ${to ? "stat-link" : ""}`.trim();
  return to ? (
    <Link className={cls} to={to} title={hint}>{inner}</Link>
  ) : (
    <div className={cls} title={hint}>{inner}</div>
  );
}

const TIERS = ["hot", "warm", "cold", "archive"] as const;

export function TierBars({ counts, total }: { counts: Record<string, number>; total: number }) {
  return (
    <div className="tiers">
      {TIERS.map((t) => {
        const c = counts[t] ?? 0;
        const pct = total > 0 ? Math.round((c / total) * 100) : 0;
        return (
          <div key={t} className="tier-row">
            <span className={`tier-label ${t}`}>{t}</span>
            <div className="bar">
              <div className={`bar-fill ${t}`} style={{ width: `${pct}%` }} />
            </div>
            <span className="tier-count">{c}</span>
          </div>
        );
      })}
    </div>
  );
}

export function Pager({
  offset,
  limit,
  total,
  onPage,
}: {
  offset: number;
  limit: number;
  total: number;
  onPage: (offset: number) => void;
}) {
  const from = total === 0 ? 0 : offset + 1;
  const to = Math.min(offset + limit, total);
  return (
    <div className="pager">
      <span>
        {from}–{to} of {total}
      </span>
      <button className="secondary sm" disabled={offset === 0} onClick={() => onPage(Math.max(0, offset - limit))}>
        Prev
      </button>
      <button className="secondary sm" disabled={to >= total} onClick={() => onPage(offset + limit)}>
        Next
      </button>
    </div>
  );
}
