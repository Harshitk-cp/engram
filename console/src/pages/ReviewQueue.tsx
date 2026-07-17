import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { Api } from "../api";
import { useAsync } from "../hooks";
import { Layout } from "../components/Layout";
import { AsyncView } from "../components/ui";
import { ConfBar } from "../components/charts";
import { useConfirm, usePrompt } from "../components/Dialog";

export default function ReviewQueue() {
  const { agentId = "" } = useParams();
  const state = useAsync(() => Api.reviewQueue(agentId), [agentId]);
  const confirm = useConfirm();
  const prompt = usePrompt();
  const [busy, setBusy] = useState<string | null>(null);
  const [msg, setMsg] = useState<string | null>(null);

  async function resolve(keepId: string, demoteId: string) {
    const reason = await prompt({
      title: "Resolve contradiction",
      message: "Archive the demoted belief and keep the other.",
      placeholder: "Reason (recorded in the audit trail)",
      multiline: true,
      required: true,
    });
    if (!reason) return;
    setBusy(demoteId);
    setMsg(null);
    try {
      await Api.resolveContradiction(keepId, demoteId, reason);
      setMsg("Resolved — the demoted belief was archived and the action recorded.");
      state.reload();
    } catch (e) {
      setMsg(e instanceof Error ? e.message : "Resolve failed");
    } finally {
      setBusy(null);
    }
  }

  async function act(id: string, fn: () => Promise<boolean> | boolean, ok: string) {
    setMsg(null);
    setBusy(id);
    try {
      const proceeded = await fn();
      if (proceeded === false) return;
      setMsg(ok);
      state.reload();
    } catch (e) {
      setMsg(e instanceof Error ? e.message : "Action failed");
    } finally {
      setBusy(null);
    }
  }

  const reverify = (id: string) =>
    act(id, async () => { await Api.reviewAction(id, "verify"); return true; },
      "Re-verified — freshness reset to current and the belief cleared from review. Recorded on the audit chain.");

  const dismiss = (id: string) =>
    act(id, async () => {
      const reason = await prompt({
        title: "Dismiss staleness flag",
        message: "Clear the flag without changing the belief.",
        placeholder: "Reason (recorded in the audit trail)",
        defaultValue: "reviewed — still acceptable",
        multiline: true,
      });
      if (reason === null) return false;
      await Api.reviewAction(id, "dismiss", reason);
      return true;
    }, "Dismissed — flag cleared, belief left unchanged. Recorded on the audit chain.");

  const correct = (id: string, current: string) =>
    act(id, async () => {
      const content = await prompt({
        title: "Correct belief",
        message: "New belief text (recorded as an audited admin override).",
        defaultValue: current,
        multiline: true,
      });
      if (content === null || content.trim() === "" || content === current) return false;
      const reason = await prompt({
        title: "Reason for correction",
        message: "Recorded in the audit trail.",
        defaultValue: "corrected during review",
        multiline: true,
      });
      if (reason === null) return false;
      await Api.updateMemory(id, { content, reason });
      return true;
    }, "Corrected — new content recorded and re-embedded. The prior version is preserved in history.");

  const forget = (id: string) =>
    act(id, async () => {
      if (
        !(await confirm({
          title: "Forget this belief?",
          message: "It is removed from recall; the deletion is recorded on the audit chain.",
          danger: true,
          confirmLabel: "Forget",
        }))
      )
        return false;
      await Api.deleteMemory(id);
      return true;
    }, "Forgotten — the belief was deleted and the deletion recorded on the audit chain.");

  return (
    <Layout title={<><Link to="/agents">Agents</Link> / <Link to={`/agents/${agentId}`}>Agent</Link> / Review</>}>
      <div className="page-head">
        <h2>Review queue</h2>
        <p>Beliefs flagged for review, paired with the beliefs they conflict with.</p>
      </div>
      {msg && <div className="notice" style={{ marginBottom: 14 }}>{msg}</div>}

      <AsyncView state={state} empty={(d) => d.items.length === 0}>
        {(d) => (
          <div className="grid">
            {d.items.map((item) => (
              <div key={item.memory.id} className="review-item">
                <div className="row-between">
                  <div className="row">
                    <span className={`chip ${item.tier}`}>{item.tier}</span>
                    <ConfBar value={item.memory.confidence} tier={item.tier} />
                  </div>
                  <Link className="link" to={`/memories/${item.memory.id}`}>History →</Link>
                </div>
                <div className="belief">{item.memory.content}</div>

                {item.contradictions && item.contradictions.length > 0 ? (
                  item.contradictions.map((c) => (
                    <div key={c.memory_id} className="contradiction">
                      <div className="vs">conflicts with</div>
                      <div className="belief">
                        {c.content ?? c.memory_id}
                        {c.confidence != null && <span className="conf"> · {c.confidence.toFixed(2)}</span>}
                      </div>
                      <div className="resolve-actions">
                        <button className="sm" disabled={busy === c.memory_id} onClick={() => resolve(item.memory.id, c.memory_id)}>
                          Keep current
                        </button>
                        <button className="secondary sm" disabled={busy === c.memory_id} onClick={() => resolve(c.memory_id, item.memory.id)}>
                          Keep the other
                        </button>
                      </div>
                    </div>
                  ))
                ) : (
                  <div className="contradiction">
                    <div className="vs">flagged as stale — no linked contradiction</div>
                    <div className="muted" style={{ margin: "4px 0 2px" }}>
                      Freshness has decayed below the review threshold. Confirm it's still current, correct it, dismiss the flag, or forget it.
                    </div>
                    <div className="resolve-actions">
                      <button className="sm" disabled={busy === item.memory.id} onClick={() => reverify(item.memory.id)}>
                        Re-verify
                      </button>
                      <button className="secondary sm" disabled={busy === item.memory.id} onClick={() => correct(item.memory.id, item.memory.content)}>
                        Correct
                      </button>
                      <button className="secondary sm" disabled={busy === item.memory.id} onClick={() => dismiss(item.memory.id)}>
                        Dismiss
                      </button>
                      <button className="danger sm" disabled={busy === item.memory.id} onClick={() => forget(item.memory.id)}>
                        Forget
                      </button>
                    </div>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </AsyncView>
    </Layout>
  );
}
