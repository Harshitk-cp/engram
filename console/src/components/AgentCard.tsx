import { Link } from "react-router-dom";
import { AgentSummary } from "../api";
import { TierMiniBar } from "./charts";

export function AgentCard({ a, subtitle, lite }: { a: AgentSummary; subtitle?: string; lite?: boolean }) {
  const stability = a.stability_score != null ? a.stability_score.toFixed(2) : "—";
  const clear = a.needs_review === 0 && a.contradictions === 0;
  return (
    <div className="agent-card">
      <div className="agent-card-head">
        <Link to={`/agents/${a.agent_id}`} className="agent-name" title={a.name}>{a.name}</Link>
      </div>
      {subtitle && <div className="agent-sub mono">{subtitle}</div>}
      {!lite && (
        <>
          <div className="agent-card-metrics">
            <div className="acm">
              <span className="acm-val">{a.total_memories.toLocaleString()}</span>
              <span className="acm-label">beliefs</span>
            </div>
            <div className="acm">
              <span className="acm-val">{stability}</span>
              <span className="acm-label">stability</span>
            </div>
          </div>
          <TierMiniBar counts={a.tier_counts} />
        </>
      )}
      <div className="agent-card-foot">
        {!lite && a.needs_review > 0 && (
          <Link className="chip warn" to={`/agents/${a.agent_id}/review`}>{a.needs_review} to review</Link>
        )}
        {!lite && a.contradictions > 0 && (
          <Link className="chip danger" to={`/agents/${a.agent_id}/contradictions`}>{a.contradictions} conflicts</Link>
        )}
        {!lite && clear && <span className="chip ok">all clear</span>}
        <Link className="agent-view" to={`/agents/${a.agent_id}`}>View →</Link>
      </div>
    </div>
  );
}
