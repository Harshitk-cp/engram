import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";

interface Command {
  label: string;
  hint: string;
  keywords: string;
  run: (nav: ReturnType<typeof useNavigate>) => void;
}

const COMMANDS: Command[] = [
  { label: "Overview", hint: "Cockpit — health, attention, audit", keywords: "home dashboard cockpit start", run: (n) => n("/overview") },
  { label: "Agents", hint: "Every agent's knowledge health", keywords: "agent list memory", run: (n) => n("/agents") },
  { label: "Studio — Ask", hint: "Grounded Q&A across memory", keywords: "ask search query studio playground llm", run: (n) => n("/studio") },
  { label: "Studio — Import", hint: "Upload documents as memory", keywords: "import upload pdf docx ingest studio", run: (n) => n("/studio") },
  { label: "Canon", hint: "Org-wide authoritative facts", keywords: "canon org shared policy", run: (n) => n("/canon") },
  { label: "Observability", hint: "Usage, cost, latency, health", keywords: "observability metrics cost latency premium", run: (n) => n("/observability") },
  { label: "Audit", hint: "Tamper-evident mutation chain", keywords: "audit chain integrity compliance trust", run: (n) => n("/audit") },
  { label: "Subjects", hint: "Anchors & right-to-erasure", keywords: "subjects anchors gdpr erasure shred", run: (n) => n("/subjects") },
  { label: "API Keys", hint: "Data-plane keys", keywords: "keys api token auth", run: (n) => n("/keys") },
  { label: "Connect (MCP)", hint: "Wire up Claude / MCP clients", keywords: "connect mcp claude integration", run: (n) => n("/connect") },
  { label: "Billing", hint: "Plan, usage & subscription", keywords: "billing plan upgrade payment", run: (n) => n("/billing") },
  { label: "Settings", hint: "Engine tuning & preferences", keywords: "settings engine config", run: (n) => n("/settings") },
  { label: "Documentation ↗", hint: "docs.hakuya.ai", keywords: "docs help guide", run: () => window.open("https://docs.hakuya.ai", "_blank") },
];

export function CommandPalette() {
  const nav = useNavigate();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  const results = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return COMMANDS;
    return COMMANDS.filter((c) => (c.label + " " + c.keywords).toLowerCase().includes(q));
  }, [query]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setOpen((v) => !v);
      } else if (e.key === "Escape") {
        setOpen(false);
      }
    };
    const onOpen = () => setOpen(true);
    window.addEventListener("keydown", onKey);
    window.addEventListener("engram:open-cmdk", onOpen);
    return () => {
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("engram:open-cmdk", onOpen);
    };
  }, []);

  useEffect(() => {
    if (open) {
      setQuery("");
      setActive(0);
      // focus after paint
      const t = setTimeout(() => inputRef.current?.focus(), 0);
      return () => clearTimeout(t);
    }
  }, [open]);

  useEffect(() => setActive(0), [query]);

  if (!open) return null;

  const choose = (c: Command) => {
    setOpen(false);
    c.run(nav);
  };

  return (
    <div className="cmdk-overlay" onMouseDown={() => setOpen(false)}>
      <div className="cmdk" onMouseDown={(e) => e.stopPropagation()}>
        <div className="cmdk-search">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
            <circle cx="11" cy="11" r="7" />
            <path d="M21 21l-4.3-4.3" />
          </svg>
          <input
            ref={inputRef}
            value={query}
            placeholder="Jump to…"
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "ArrowDown") { e.preventDefault(); setActive((i) => Math.min(results.length - 1, i + 1)); }
              else if (e.key === "ArrowUp") { e.preventDefault(); setActive((i) => Math.max(0, i - 1)); }
              else if (e.key === "Enter") { e.preventDefault(); if (results[active]) choose(results[active]); }
            }}
          />
          <kbd className="cmdk-esc">esc</kbd>
        </div>
        <div className="cmdk-list">
          {results.length === 0 && <div className="cmdk-empty">No matches</div>}
          {results.map((c, i) => (
            <button
              key={c.label}
              className={`cmdk-item ${i === active ? "active" : ""}`}
              onMouseEnter={() => setActive(i)}
              onClick={() => choose(c)}
            >
              <span className="cmdk-label">{c.label}</span>
              <span className="cmdk-hint">{c.hint}</span>
            </button>
          ))}
        </div>
      </div>
    </div>
  );
}
