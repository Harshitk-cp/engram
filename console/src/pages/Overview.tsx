import { Link } from "react-router-dom";
import { Api, OverviewSnapshot } from "../api";
import { useAsync } from "../hooks";
import { Layout } from "../components/Layout";
import { AsyncView, Stat, Empty } from "../components/ui";
import { Sparkline } from "../components/charts";
import { AgentCard } from "../components/AgentCard";
import { ShieldIcon, ShieldCheckIcon, ShieldAlertIcon, ClockIcon, AlertTriangleIcon } from "../components/icons";

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
function shortDate(iso: string): string {
  const [, m, d] = iso.split("-").map(Number);
  return `${MONTHS[(m ?? 1) - 1]} ${d ?? ""}`;
}

function fmtMs(ms: number): string {
  return ms < 10 ? ms.toFixed(1) : String(Math.round(ms));
}

function AuditBadge({ audit }: { audit: OverviewSnapshot["audit"] }) {
  if (audit.sealed_total === 0) {
    return (
      <div className="audit-badge neutral">
        <span className="audit-ico"><ShieldIcon size={18} /></span>
        <div className="audit-body">
          <span className="audit-title">Audit chain</span>
          <span className="audit-sub">No sealed events yet</span>
        </div>
      </div>
    );
  }
  if (!audit.valid) {
    return (
      <div className="audit-badge broken">
        <span className="audit-ico"><ShieldAlertIcon size={18} /></span>
        <div className="audit-body">
          <span className="audit-title">Audit chain broken</span>
          <span className="audit-sub">Verification failed — investigate seq {audit.head_seq.toLocaleString()}</span>
        </div>
      </div>
    );
  }
  return (
    <div className="audit-badge ok">
      <span className="audit-ico"><ShieldCheckIcon size={18} /></span>
      <div className="audit-body">
        <span className="audit-title">Audit chain verified</span>
        <span className="audit-sub mono">{audit.sealed_total.toLocaleString()} sealed events · {fmtMs(audit.verified_ms)}ms</span>
      </div>
    </div>
  );
}

function AttentionRow({
  icon, label, count, tone, sub,
}: { icon: "clock" | "conflict" | "shield"; label: string; count: number; tone: string; sub?: string }) {
  const Ico = icon === "clock" ? ClockIcon : icon === "conflict" ? AlertTriangleIcon : ShieldIcon;
  return (
    <div className={`attn-row ${count > 0 ? tone : "calm"}`}>
      <span className="attn-icon"><Ico size={17} /></span>
      <div className="attn-text">
        <span className="attn-label">{label}</span>
        {sub && count > 0 && <span className="attn-sub">{sub}</span>}
      </div>
      <span className="attn-count">{count}</span>
    </div>
  );
}

function OverviewBody({ d }: { d: OverviewSnapshot }) {
  const activity = d.activity.map((p) => p.count);
  const activitySum = activity.reduce((s, c) => s + c, 0);
  const first = d.activity[0]?.date;
  const last = d.activity[d.activity.length - 1]?.date;
  const reviewAgents = d.agents.filter((a) => a.needs_review > 0).length;
  const conflictAgents = d.agents.filter((a) => a.contradictions > 0).length;
  const allClear = d.attention.total === 0;

  return (
    <>
      <div className="page-head row-between wrap">
        <div>
          <h2>Overview</h2>
          <p>Everything your agents know — and what needs you.</p>
        </div>
        <AuditBadge audit={d.audit} />
      </div>

      <div className="stat-grid">
        <Stat label="Total beliefs" value={d.health.total_memories.toLocaleString()} />
        <Stat label="Active" value={d.health.active.toLocaleString()} hint="Beliefs above the archive threshold, in play for recall." />
        <Stat label="Avg confidence" value={d.health.avg_confidence.toFixed(2)} />
        <Stat label="Agents" value={d.scale.agents.toLocaleString()} />
        <Stat label="Subjects" value={d.scale.subjects.toLocaleString()} hint="Anchored people/entities memory is scoped to." />
      </div>

      <div className="overview-cols">
        <div className="card activity-card">
          <div className="row-between" style={{ marginBottom: 4 }}>
            <h3>Memory activity</h3>
            <span className="muted">last 14 days</span>
          </div>
          <div className="activity-headline">
            <span className="activity-num">{activitySum.toLocaleString()}</span>
            <span className="muted">belief-affecting events</span>
          </div>
          <Sparkline data={activity} height={64} id="activity" />
          {first && last && (
            <div className="activity-axis">
              <span>{shortDate(first)}</span>
              <span>{shortDate(last)}</span>
            </div>
          )}
        </div>

        <div className="card attn-card">
          <div className="row-between" style={{ marginBottom: 12 }}>
            <h3>Needs your attention</h3>
            {allClear ? (
              <span className="chip ok">all clear</span>
            ) : (
              <span className="chip warn">{d.attention.total} open</span>
            )}
          </div>
          {allClear ? (
            <div className="attn-clear">
              Nothing is waiting on you. Beliefs are settled, no conflicts, quarantine empty.
            </div>
          ) : (
            <div className="attn-list">
              <AttentionRow icon="clock" label="Stale — needs review" count={d.attention.needs_review} tone="warn"
                sub={reviewAgents > 0 ? `across ${reviewAgents} agent${reviewAgents > 1 ? "s" : ""}` : undefined} />
              <AttentionRow icon="conflict" label="Contradictions" count={d.attention.contradictions} tone="danger"
                sub={conflictAgents > 0 ? `across ${conflictAgents} agent${conflictAgents > 1 ? "s" : ""}` : undefined} />
              <AttentionRow icon="shield" label="Quarantined writes" count={d.attention.quarantined} tone="accent"
                sub="held out of recall" />
              <div className="attn-foot muted">Open an agent below to resolve.</div>
            </div>
          )}
        </div>
      </div>

      <div className="row-between wrap" style={{ margin: "26px 0 12px" }}>
        <h3>Agents</h3>
        <Link to="/agents" className="muted">View all →</Link>
      </div>
      {d.agents.length === 0 ? (
        <Empty title="No agents yet" hint="Create an agent to start capturing memory." />
      ) : (
        <div className="agent-grid">
          {d.agents.map((a) => <AgentCard key={a.agent_id} a={a} />)}
        </div>
      )}
    </>
  );
}

export default function Overview() {
  const state = useAsync(() => Api.overview(), []);
  return (
    <Layout title="Overview">
      <AsyncView state={state}>{(d) => <OverviewBody d={d} />}</AsyncView>
    </Layout>
  );
}
