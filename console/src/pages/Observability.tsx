import { Link } from "react-router-dom";
import { Api } from "../api";
import type { ObservabilitySnapshot, OpMetrics } from "../api";
import { useAsync } from "../hooks";
import { Layout } from "../components/Layout";
import { Loading, Stat } from "../components/ui";
import { ShieldCheckIcon, ShieldAlertIcon } from "../components/icons";

const fmtNum = (n: number) => (n >= 1000 ? n.toLocaleString() : String(n));
const fmtMs = (ms: number) => (ms >= 1000 ? `${(ms / 1000).toFixed(2)}s` : `${Math.round(ms)}ms`);
const fmtUsd = (n: number) => `$${n.toFixed(n < 1 ? 4 : 2)}`;

function QuotaBar({ label, used, limit, pct }: { label: string; used: number; limit: number; pct: number }) {
  const unlimited = limit === -1;
  const notOnPlan = limit === 0;
  const metered = !unlimited && !notOnPlan;
  const clamped = Math.min(100, Math.max(0, pct));
  const color = clamped > 90 ? "var(--danger)" : clamped > 70 ? "var(--warn)" : "var(--accent)";
  return (
    <div>
      <div className="row-between" style={{ marginBottom: 6 }}>
        <span className="secondary">{label}</span>
        <span className="mono" style={{ fontSize: "0.78rem" }}>
          {metered
            ? `${fmtNum(used)} / ${fmtNum(limit)} · ${Math.round(clamped)}%`
            : unlimited
            ? `${fmtNum(used)} · unlimited`
            : `${fmtNum(used)} · not on plan`}
        </span>
      </div>
      <div className="bar">
        {metered && <div className="bar-fill" style={{ width: `${clamped}%`, background: color }} />}
        {unlimited && <div className="bar-fill" style={{ width: "100%", background: "var(--accent-dim)" }} />}
      </div>
    </div>
  );
}

function PerfRow({ op, m }: { op: string; m: OpMetrics }) {
  return (
    <tr>
      <td style={{ textTransform: "capitalize" }}>{op}</td>
      <td className="mono">{fmtNum(m.count)}</td>
      <td className="mono" style={{ color: m.error_pct > 1 ? "var(--danger)" : undefined }}>{m.error_pct.toFixed(1)}%</td>
      <td className="mono">{fmtMs(m.p50_ms)}</td>
      <td className="mono">{fmtMs(m.p95_ms)}</td>
      <td className="mono">{fmtMs(m.p99_ms)}</td>
    </tr>
  );
}

export default function Observability() {
  const snap = useAsync<ObservabilitySnapshot>(() => Api.observability(), []);

  return (
    <Layout title="Observability">
      <div className="page-head">
        <h2>Observability</h2>
        <p>Per-organization usage, estimated cost, request performance, belief-health, and audit status.</p>
      </div>
      {snap.loading ? (
        <Loading />
      ) : snap.error ? (
        /not included|upgrade|feature/i.test(snap.error) ? (
          <div className="card" style={{ borderColor: "var(--accent-border)", background: "var(--accent-dim)", maxWidth: 640 }}>
            <div className="stat-label" style={{ marginBottom: 6 }}>Premium feature</div>
            <p className="secondary" style={{ marginTop: 0 }}>{snap.error}</p>
            <Link to="/billing"><button className="sm">View plans</button></Link>
          </div>
        ) : (
          <div className="error-box">{snap.error}</div>
        )
      ) : snap.data ? (
        <Dashboard d={snap.data} />
      ) : null}
    </Layout>
  );
}

function Dashboard({ d }: { d: ObservabilitySnapshot }) {
  const perf = d.performance;
  const ops = Object.entries(perf.by_op).sort((a, b) => b[1].count - a[1].count);
  const cost = d.estimated_cost;
  const h = d.health;
  const atRiskPct = h.active > 0 ? Math.round((h.at_risk / h.active) * 100) : 0;

  return (
    <div className="grid" style={{ gap: 20, maxWidth: 1000 }}>
      {/* Top metrics */}
      <div className="stat-grid">
        <Stat label="Plan" value={<span style={{ textTransform: "capitalize" }}>{d.plan}</span>} hint={`${d.scale.agents} agents · ${d.scale.subjects} subjects`} />
        <Stat label="Est. cost / mo" value={fmtUsd(cost.total_usd)} hint="usage-based estimate, not a bill" />
        <Stat label="Requests" value={fmtNum(perf.total.count)} hint={`${perf.total.error_pct.toFixed(1)}% errors (since restart)`} warn={perf.total.error_pct > 1} />
        <Stat label="Latency p95" value={fmtMs(perf.total.p95_ms)} hint={`p50 ${fmtMs(perf.total.p50_ms)} · p99 ${fmtMs(perf.total.p99_ms)}`} />
      </div>

      {/* Usage vs quota */}
      <div className="card grid" style={{ gap: 14 }}>
        <div className="stat-label" style={{ margin: 0 }}>Usage vs quota · this month</div>
        <QuotaBar label="Memories" used={d.usage.memories_written} limit={d.limits.max_memories_per_month} pct={d.headroom_pct.memories} />
        <QuotaBar label="Studio asks" used={d.usage.asks} limit={d.limits.max_asks_per_month} pct={d.headroom_pct.asks} />
        <QuotaBar label="Document imports" used={d.usage.imports} limit={d.limits.max_imports_per_month} pct={d.headroom_pct.imports} />
        <div className="muted" style={{ fontSize: "0.78rem" }}>Recalls this month: {fmtNum(d.usage.recalls)} (metered, uncapped).</div>
      </div>

      {/* Cost breakdown */}
      <div className="card">
        <div className="row-between" style={{ marginBottom: 12 }}>
          <div className="stat-label" style={{ margin: 0 }}>Estimated cost breakdown</div>
          <span className="mono">{fmtUsd(cost.total_usd)}</span>
        </div>
        <div className="row wrap" style={{ gap: 20 }}>
          {Object.entries(cost.by_resource).map(([k, v]) => (
            <div key={k}>
              <div className="mono" style={{ fontSize: "1rem" }}>{fmtUsd(v)}</div>
              <div className="muted" style={{ fontSize: "0.72rem", textTransform: "capitalize", marginTop: 2 }}>{k}</div>
            </div>
          ))}
        </div>
        <p className="muted" style={{ fontSize: "0.72rem", marginTop: 12, marginBottom: 0 }}>{cost.note}</p>
      </div>

      {/* Performance by operation */}
      <div className="card">
        <div className="stat-label" style={{ marginBottom: 12 }}>Performance by operation · since restart</div>
        {ops.length === 0 ? (
          <p className="muted" style={{ margin: 0 }}>No requests recorded yet this process lifetime.</p>
        ) : (
          <table className="table">
            <thead>
              <tr><th>Operation</th><th>Requests</th><th>Errors</th><th>p50</th><th>p95</th><th>p99</th></tr>
            </thead>
            <tbody>{ops.map(([op, m]) => <PerfRow key={op} op={op} m={m} />)}</tbody>
          </table>
        )}
      </div>

      {/* Belief health */}
      <div>
        <div className="stat-label" style={{ marginBottom: 10 }}>Belief health</div>
        <div className="stat-grid">
          <Stat label="Total memories" value={fmtNum(h.total_memories)} />
          <Stat label="Active" value={fmtNum(h.active)} />
          <Stat label="Avg confidence" value={`${Math.round(h.avg_confidence * 100)}%`} />
          <Stat label="At risk" value={`${fmtNum(h.at_risk)} · ${atRiskPct}%`} warn={atRiskPct > 10} hint="active beliefs with confidence ≤ 0.4" />
          <Stat label="Needs review" value={fmtNum(h.needs_review)} warn={h.needs_review > 0} />
          <Stat label="Quarantined" value={fmtNum(h.quarantined)} />
          <Stat label="Archived" value={fmtNum(h.archived)} />
        </div>
      </div>

      {/* Audit chain */}
      <div className="card grid" style={{ gap: 12 }}>
        <div className="row-between">
          <div className="stat-label" style={{ margin: 0 }}>Audit chain</div>
          {d.audit.valid ? (
            <span className="chip ok"><ShieldCheckIcon size={13} /> Intact</span>
          ) : (
            <span className="chip danger"><ShieldAlertIcon size={13} /> Broken</span>
          )}
        </div>
        <div className="secondary" style={{ fontSize: "0.85rem" }}>
          Full history re-verified in <strong>{fmtMs(d.audit.verified_ms)}</strong>
          <span className="muted"> · {fmtNum(d.audit.sealed_total)} sealed entries · head seq {fmtNum(d.audit.head_seq)}</span>
        </div>

        <div style={{ borderTop: "1px solid var(--border)", paddingTop: 12 }}>
          <div className="row-between" style={{ marginBottom: 10 }}>
            <span className="secondary" style={{ fontSize: "0.82rem" }}>Activity · last {d.audit.window_days} days</span>
            <span className="mono" style={{ fontSize: "0.82rem" }}>{fmtNum(d.audit.mutations_window)} · ~{Math.round(d.audit.per_day)}/day</span>
          </div>
          <div className="row wrap" style={{ gap: 18 }}>
            {Object.entries(d.audit.by_type).length === 0 ? (
              <span className="muted" style={{ fontSize: "0.78rem" }}>No mutations in window.</span>
            ) : (
              Object.entries(d.audit.by_type)
                .sort((a, b) => b[1] - a[1])
                .map(([t, n]) => {
                  const compliance = t === "redaction" || t === "erasure";
                  return (
                    <div key={t}>
                      <div className="mono" style={{ fontSize: "0.95rem", color: compliance ? "var(--warn)" : undefined }}>{fmtNum(n)}</div>
                      <div className="muted" style={{ fontSize: "0.68rem", textTransform: "capitalize", color: compliance ? "var(--warn)" : undefined }}>
                        {compliance ? "erasure/redaction" : t}
                      </div>
                    </div>
                  );
                })
            )}
          </div>
        </div>
        <Link to="/audit" style={{ fontSize: "0.82rem" }}>Open audit trail →</Link>
      </div>
    </div>
  );
}
