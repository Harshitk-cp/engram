import { useState, useEffect } from "react";
import { Link } from "react-router-dom";
import { Api, ApiError } from "../api";
import type { AskResult, DocumentIngestResult, ImportTarget } from "../api";
import { useAsync } from "../hooks";
import { Layout } from "../components/Layout";

function UpgradeNotice({ message }: { message: string }) {
  return (
    <div className="card" style={{ borderColor: "var(--accent-border)", background: "var(--accent-dim)" }}>
      <div className="row-between" style={{ gap: 12 }}>
        <span className="secondary">{message}</span>
        <Link to="/billing"><button className="sm">View plans</button></Link>
      </div>
    </div>
  );
}

function isPaymentRequired(e: unknown): e is ApiError {
  return e instanceof ApiError && e.status === 402;
}

type Tab = "ask" | "import";

// Module-level cache: the console is a single-page app, so this survives leaving
// the Studio route and coming back (it only resets on a full browser reload).
// Transient bits (busy, error, the picked File) are intentionally not cached.
const cache = {
  tab: "ask" as Tab,
  ask: {
    scope: "all" as "all" | "select",
    selected: [] as string[],
    q: "",
    result: null as AskResult | null,
  },
  imp: {
    agentId: "",
    mode: "extract" as "extract" | "verbatim",
    quarantine: false,
    result: null as DocumentIngestResult | null,
  },
};

export default function Studio() {
  const [tab, setTab] = useState<Tab>(cache.tab);
  useEffect(() => {
    cache.tab = tab;
  }, [tab]);

  return (
    <Layout title="Studio">
      <div className="page-head">
        <h2>Studio</h2>
        <p>Ask questions across one, several, or all of your agents' memory as a single store — or import documents as memories.</p>
      </div>
      <div className="row" style={{ marginBottom: 18 }}>
        <button className={tab === "ask" ? "sm" : "secondary sm"} onClick={() => setTab("ask")}>Ask</button>
        <button className={tab === "import" ? "sm" : "secondary sm"} onClick={() => setTab("import")}>Import</button>
      </div>
      {tab === "ask" ? <AskPanel /> : <ImportPanel />}
    </Layout>
  );
}

function AskPanel() {
  const agents = useAsync(() => Api.listAgents(200, 0), []);
  const [scope, setScope] = useState<"all" | "select">(cache.ask.scope);
  const [selected, setSelected] = useState<string[]>(cache.ask.selected);
  const [q, setQ] = useState(cache.ask.q);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const [result, setResult] = useState<AskResult | null>(cache.ask.result);
  const [upgrade, setUpgrade] = useState<string | null>(null);

  useEffect(() => { cache.ask.scope = scope; }, [scope]);
  useEffect(() => { cache.ask.selected = selected; }, [selected]);
  useEffect(() => { cache.ask.q = q; }, [q]);
  useEffect(() => { cache.ask.result = result; }, [result]);

  const toggleAgent = (id: string) =>
    setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

  const ask = async () => {
    setErr(null);
    setUpgrade(null);
    if (!q.trim()) {
      setErr("Enter a question");
      return;
    }
    const ids = scope === "select" ? selected : [];
    if (scope === "select" && ids.length === 0) {
      setErr("Pick at least one agent, or switch to all agents");
      return;
    }
    setBusy(true);
    try {
      setResult(await Api.ask(q.trim(), ids, 10));
    } catch (e) {
      if (isPaymentRequired(e)) setUpgrade(e.message);
      else setErr(e instanceof Error ? e.message : "Ask failed");
    } finally {
      setBusy(false);
    }
  };

  const list = agents.data?.agents ?? [];

  return (
    <div className="grid" style={{ gap: 16, maxWidth: 820 }}>
      <div className="card grid" style={{ gap: 16 }}>
        <div>
          <label>Search scope</label>
          <div className="row" style={{ marginBottom: 8 }}>
            <button type="button" className={scope === "all" ? "sm" : "secondary sm"} onClick={() => setScope("all")}>
              All agents (as one memory)
            </button>
            <button type="button" className={scope === "select" ? "sm" : "secondary sm"} onClick={() => setScope("select")}>
              Pick agents
            </button>
          </div>
          {scope === "select" && (
            <div className="row" style={{ flexWrap: "wrap", gap: 6 }}>
              {list.length === 0 ? (
                <span className="muted">No agents yet.</span>
              ) : (
                list.map((a) => (
                  <button
                    type="button"
                    key={a.id}
                    className={selected.includes(a.id) ? "sm" : "secondary sm"}
                    onClick={() => toggleAgent(a.id)}
                  >
                    {a.name || a.id}
                  </button>
                ))
              )}
            </div>
          )}
        </div>

        <div>
          <label>Question</label>
          <textarea
            rows={3}
            value={q}
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => {
              if ((e.metaKey || e.ctrlKey) && e.key === "Enter") ask();
            }}
            placeholder="e.g. What do we know about this customer's billing preferences?"
          />
          <p className="muted" style={{ marginTop: 6, fontSize: "0.78rem" }}>
            Answered by the LLM Engram is configured with, grounded only in recalled memories. ⌘/Ctrl+Enter to ask.
          </p>
        </div>

        {upgrade && <UpgradeNotice message={upgrade} />}
        {err && <div className="error-box">{err}</div>}
        <div className="row">
          <button disabled={busy} onClick={ask}>
            {busy ? "Thinking…" : "Ask"}
          </button>
          {result && (
            <button
              className="secondary"
              onClick={() => {
                setResult(null);
                setQ("");
                setErr(null);
              }}
            >
              Clear
            </button>
          )}
        </div>
      </div>

      {result && (
        <div className="grid" style={{ gap: 12 }}>
          <div className="card">
            <div className="stat-label" style={{ marginBottom: 8 }}>Answer</div>
            <p style={{ whiteSpace: "pre-wrap", lineHeight: 1.55, margin: 0 }}>{result.answer}</p>
          </div>
          {result.citations.length > 0 && (
            <div className="card">
              <div className="stat-label" style={{ marginBottom: 10 }}>
                Grounded in {result.citations.length} {result.citations.length === 1 ? "memory" : "memories"}
              </div>
              <div className="grid" style={{ gap: 10 }}>
                {result.citations.map((c) => (
                  <div key={c.memory_id} className="row" style={{ gap: 10, alignItems: "flex-start" }}>
                    <span className="badge mono">[{c.index}]</span>
                    <div style={{ flex: 1 }}>
                      <div>{c.content}</div>
                      <div className="muted" style={{ fontSize: "0.78rem", marginTop: 3 }}>
                        {c.agent_name || c.agent_id} · {c.type} · {Math.round(c.confidence * 100)}% confidence
                        {c.provenance ? ` · ${c.provenance}` : ""}
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

function ImportPanel() {
  const agents = useAsync(() => Api.listAgents(200, 0), []);
  const [agentId, setAgentId] = useState(cache.imp.agentId);
  const [mode, setMode] = useState<"extract" | "verbatim">(cache.imp.mode);
  const [quarantine, setQuarantine] = useState(cache.imp.quarantine);
  const [file, setFile] = useState<File | null>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const [progress, setProgress] = useState<{ processed: number; total: number } | null>(null);
  const [result, setResult] = useState<DocumentIngestResult | null>(cache.imp.result);
  const [upgrade, setUpgrade] = useState<string | null>(null);
  const [target, setTarget] = useState<ImportTarget>("agent");
  const [subjectId, setSubjectId] = useState("");

  useEffect(() => { cache.imp.agentId = agentId; }, [agentId]);
  useEffect(() => { cache.imp.mode = mode; }, [mode]);
  useEffect(() => { cache.imp.quarantine = quarantine; }, [quarantine]);
  useEffect(() => { cache.imp.result = result; }, [result]);

  const list = agents.data?.agents ?? [];

  const upload = async () => {
    setErr(null);
    setUpgrade(null);
    setResult(null);
    setProgress(null);
    if (!agentId) {
      setErr("Pick a target agent");
      return;
    }
    if (!file) {
      setErr("Choose a file to upload");
      return;
    }
    if (target === "subject" && !subjectId.trim()) {
      setErr("Enter a subject id to import into");
      return;
    }
    setBusy(true);
    try {
      setResult(await Api.uploadDocument(file, agentId, mode, quarantine, (p) => setProgress(p), target, subjectId.trim() || undefined));
    } catch (e) {
      if (isPaymentRequired(e)) setUpgrade(e.message);
      else setErr(e instanceof Error ? e.message : "Upload failed");
    } finally {
      setBusy(false);
      setProgress(null);
    }
  };

  const pct = progress && progress.total > 0 ? Math.round((progress.processed / progress.total) * 100) : 0;

  return (
    <div className="grid" style={{ gap: 16, maxWidth: 720 }}>
      <div className="card grid" style={{ gap: 16 }}>
        <div>
          <label>Ingesting agent</label>
          <select value={agentId} onChange={(e) => setAgentId(e.target.value)}>
            <option value="">Select an agent…</option>
            {list.map((a) => (
              <option key={a.id} value={a.id}>{a.name || a.id}</option>
            ))}
          </select>
        </div>

        <div>
          <label>Import into</label>
          <div className="row" style={{ marginBottom: 8 }}>
            <button type="button" className={target === "agent" ? "sm" : "secondary sm"} onClick={() => setTarget("agent")}>This agent</button>
            <button type="button" className={target === "subject" ? "sm" : "secondary sm"} onClick={() => setTarget("subject")}>A subject</button>
            <button type="button" className={target === "canon" ? "sm" : "secondary sm"} onClick={() => setTarget("canon")}>Organization</button>
          </div>
          {target === "subject" && (
            <input
              placeholder="Subject id (e.g. customer-123) — created if new"
              value={subjectId}
              onChange={(e) => setSubjectId(e.target.value)}
            />
          )}
          <p className="muted" style={{ fontSize: "0.78rem", marginTop: 6 }}>
            {target === "agent"
              ? "Private to the selected agent."
              : target === "subject"
                ? "Scoped to a subject/anchor — recalled per-subject and erasable on request (GDPR)."
                : "Organization-wide canon — shared authoritative knowledge across all agents."}
          </p>
        </div>

        <div>
          <label>How to ingest</label>
          <div className="row" style={{ marginBottom: 8 }}>
            <button type="button" className={mode === "extract" ? "sm" : "secondary sm"} onClick={() => setMode("extract")}>
              Extract facts (LLM)
            </button>
            <button type="button" className={mode === "verbatim" ? "sm" : "secondary sm"} onClick={() => setMode("verbatim")}>
              Store chunks verbatim
            </button>
          </div>
          <p className="muted" style={{ fontSize: "0.78rem" }}>
            {mode === "extract"
              ? "Each chunk is distilled into typed, confidence-scored beliefs with contradiction detection (higher LLM cost)."
              : "Each chunk is stored as one fact memory, exactly as written (cheaper, rawer)."}
          </p>
        </div>

        <label className="row" style={{ gap: 8, alignItems: "center", cursor: "pointer" }}>
          <input type="checkbox" checked={quarantine} onChange={(e) => setQuarantine(e.target.checked)} />
          <span>Quarantine for review — hold out of recall until released (Provenance Firewall)</span>
        </label>

        <div>
          <label>Document</label>
          <input
            type="file"
            accept=".pdf,.docx,.xlsx,.md,.markdown,.txt,.text"
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
          />
          <p className="muted" style={{ fontSize: "0.78rem", marginTop: 6 }}>
            PDF, DOCX, XLSX, Markdown, or text · up to 25 MiB.
          </p>
        </div>

        {upgrade && <UpgradeNotice message={upgrade} />}
        {err && <div className="error-box">{err}</div>}
        {busy && (
          <div className="grid" style={{ gap: 6 }}>
            <div className="bar">
              <div className="bar-fill" style={{ width: `${pct}%`, background: "var(--accent)", transition: "width 0.25s ease" }} />
            </div>
            <span className="muted" style={{ fontSize: "0.78rem" }}>
              {progress && progress.total > 0
                ? `Ingesting… ${progress.processed}/${progress.total} chunks · ${pct}%`
                : "Uploading & parsing…"}
            </span>
          </div>
        )}
        <div>
          <button disabled={busy} onClick={upload}>
            {busy ? "Ingesting…" : "Ingest document"}
          </button>
        </div>
      </div>

      {result && (
        <div className="card" style={{ borderColor: "var(--success)" }}>
          <div className="row" style={{ gap: 10 }}>
            <span
              className="badge"
              style={{ background: "rgba(74,222,128,0.12)", color: "var(--success)", borderColor: "rgba(74,222,128,0.3)" }}
            >
              ✓ Done
            </span>
            <span className="secondary">
              <strong>{result.memories_created}</strong> new{" "}
              {result.memories_reinforced ? <>(+{result.memories_reinforced} reinforced) </> : null}
              {result.memories_created === 1 ? "memory" : "memories"} from <strong>{result.chunks}</strong> chunk
              {result.chunks === 1 ? "" : "s"} of {result.filename} ({result.mode}).
            </span>
          </div>
          {result.quarantined && (
            <p className="muted" style={{ marginTop: 8, fontSize: "0.8rem" }}>
              Held in quarantine — release them from the agent's Quarantine tab to make them recallable.
            </p>
          )}
          {result.truncated && (
            <p className="muted" style={{ marginTop: 8, fontSize: "0.8rem" }}>
              ⚠ Document was large; only the first portion was ingested.
            </p>
          )}
        </div>
      )}
    </div>
  );
}
