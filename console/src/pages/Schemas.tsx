import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { Api, ConsolidationResult } from "../api";
import { useAsync } from "../hooks";
import { Layout } from "../components/Layout";
import { AsyncView } from "../components/ui";

export default function Schemas() {
  const { agentId = "" } = useParams();
  const state = useAsync(() => Api.schemas(agentId), [agentId]);
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<ConsolidationResult | null>(null);
  const [err, setErr] = useState<string | null>(null);

  async function consolidate() {
    setBusy(true);
    setErr(null);
    setResult(null);
    try {
      const r = await Api.consolidate(agentId);
      setResult(r);
      state.reload();
    } catch (e) {
      setErr(e instanceof Error ? e.message : "Consolidation failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Layout title={<><Link to="/agents">Agents</Link> / <Link to={`/agents/${agentId}`}>Agent</Link> / Schemas</>}>
      <div className="page-head">
        <h2>Schemas — derived mental models</h2>
        <p>
          Higher-order patterns Engram formed on its own by clustering related memories during
          consolidation. Nobody wrote these — they're abstracted from what the agent has seen, and
          they're the stable, general signal you'd consider promoting into a fine-tuned model.
        </p>
      </div>

      <div className="card" style={{ marginBottom: 18, display: "flex", alignItems: "center", justifyContent: "space-between", gap: 14, flexWrap: "wrap" }}>
        <div>
          <strong>Run consolidation</strong>
          <div className="muted" style={{ fontSize: "0.9rem" }}>
            Replays episodes → extracts beliefs → learns procedures → clusters memories into schemas → prunes.
          </div>
        </div>
        <button className="btn" disabled={busy} onClick={consolidate}>
          {busy ? "Consolidating…" : "▶ Run consolidation"}
        </button>
      </div>

      {err && <div className="notice" style={{ marginBottom: 14, color: "#fb7185" }}>{err}</div>}
      {result && (
        <div className="card" style={{ marginBottom: 18 }}>
          <strong>Consolidation complete</strong>
          <div className="row" style={{ gap: 18, marginTop: 8, flexWrap: "wrap" }}>
            <span className="conf"><b>{result.schemas_detected}</b> schemas detected</span>
            <span className="conf"><b>{result.schemas_updated}</b> updated</span>
            <span className="conf"><b>{result.procedures_learned}</b> procedures</span>
            <span className="conf"><b>{result.memories_merged}</b> merged</span>
            <span className="conf"><b>{result.memories_decayed}</b> decayed</span>
          </div>
        </div>
      )}

      <AsyncView state={state} empty={(d) => d.schemas.length === 0}>
        {(d) => (
          <div className="grid">
            {d.schemas.map((s) => (
              <div key={s.id} className="card">
                <div className="row-between">
                  <div className="row">
                    <strong>{s.name}</strong>
                    <span className="pill">{s.schema_type}</span>
                  </div>
                  <span className="conf">confidence {s.confidence.toFixed(2)}</span>
                </div>
                {s.description && <p className="muted" style={{ margin: "8px 0" }}>{s.description}</p>}
                <div className="row-between">
                  <span className="muted">derived from {s.evidence_count} memories</span>
                  {s.applicable_contexts && s.applicable_contexts.length > 0 && (
                    <span className="muted">{s.applicable_contexts.slice(0, 3).join(" · ")}</span>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </AsyncView>
    </Layout>
  );
}
