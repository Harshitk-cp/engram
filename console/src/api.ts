// Session-based API client. The console is served same-origin by the Go binary,
// so the httpOnly session cookie is sent automatically. On 401 we broadcast an
// event the auth layer uses to bounce to the login screen.

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function req<T>(path: string, opts: RequestInit = {}): Promise<T> {
  const res = await fetch(path, {
    credentials: "include",
    headers: { "Content-Type": "application/json", ...(opts.headers as Record<string, string>) },
    ...opts,
  });
  if (res.status === 401) {
    window.dispatchEvent(new CustomEvent("engram:unauthorized"));
  }
  if (res.status === 204) return undefined as T;
  const text = await res.text();
  const body = text ? JSON.parse(text) : undefined;
  if (!res.ok) throw new ApiError(res.status, (body && body.error) || res.statusText);
  return body as T;
}

// ---------- Types ----------
export interface User { id: string; email: string; name: string; avatar_url?: string | null; }
export interface Org { tenant_id: string; tenant_name: string; role: string; }
export interface Me { user: User; active_tenant_id: string | null; orgs: Org[]; }
export interface AuthConfig { password: boolean; google: boolean; github: boolean; workos: boolean; }

export interface Agent { id: string; external_id?: string; name: string; created_at?: string; }
export interface Dashboard {
  agent_id: string; tier_counts: Record<string, number>; total_memories: number;
  needs_review_count: number; contradiction_count: number;
  learning_velocity?: number; stability_score?: number;
}
export interface Memory {
  id: string; content: string; type: string; confidence: number; tier?: string;
  binding?: string; provenance?: string; reinforcement_count?: number;
  created_at?: string; updated_at?: string;
}
export interface MemoryPage { items: Memory[]; total: number; limit: number; offset: number; }
export interface ContradictingBelief { memory_id: string; content?: string; confidence?: number; }
export interface ReviewItem { memory: Memory; tier: string; contradictions?: ContradictingBelief[]; }
export interface Mutation {
  id: string; mutation_type: string; source_type: string;
  old_confidence?: number; new_confidence?: number; reason: string;
  actor_type?: string; created_at: string;
}
export interface ApiKey {
  id: string; name?: string; key_prefix: string; scopes: string[];
  created_at?: string; last_used_at?: string; created_by_email?: string | null;
}
export interface ContradictionPair {
  belief_id: string; belief_content: string; belief_confidence: number;
  other_id: string; other_content: string; other_confidence: number; detected_at: string;
}
export interface BeliefAtTime { id: string; content: string; type: string; confidence: number; tier?: string; created_at: string; }
export interface Snapshot { as_of: string; total: number; beliefs: BeliefAtTime[]; }
export interface AuditStatus {
  valid: boolean; checked: number; break_seq?: number | null;
  head_seq: number; head_hash: string; signed: boolean; verified_at: string;
}
export interface ChainEntry {
  id: string; memory_id?: string; agent_id?: string; mutation_type: string;
  source_type?: string; old_confidence?: number; new_confidence?: number;
  reason: string; content_hash?: string; actor_type?: string; created_at: string;
  seq: number; prev_hash?: string; row_hash?: string;
}
export interface EngineSettings {
  decay_base_rate: number;
  decay_floor: number;
  archive_threshold: number;
  competition_weight: number;
  reinforcement_log_odds: number;
  contradiction_log_odds: number;
  firewall_enabled?: boolean;
  quarantine_provenances?: string[];
}

export interface Anchor {
  id: string;
  name: string;
  entity_type: string;
  external_id?: string;
  aliases?: string[];
  created_at?: string;
  updated_at?: string;
}

export interface QuarantineItem {
  id: string;
  content: string;
  type: string;
  provenance: string;
  source?: string;
  quarantine_reason?: string;
  quarantined_at?: string;
  created_at?: string;
}
export interface EngineSettingsResponse { settings: EngineSettings; defaults: EngineSettings; }

export interface PlanLimits { max_agents: number; max_memories_per_month: number; price_usd: number; }
export interface Usage { period_month: string; memories_written: number; recalls: number; }
export interface PlanOption { plan: string; limits: PlanLimits; purchasable: boolean; }
export interface BillingState {
  plan: string; subscription_status: string; limits: PlanLimits;
  usage: Usage; agent_count: number; billing_enabled: boolean; plans: PlanOption[];
}

export interface Schema {
  id: string; agent_id: string; schema_type: string; name: string;
  description?: string; evidence_count: number; confidence: number;
  contradiction_count?: number; applicable_contexts?: string[];
  created_at?: string; updated_at?: string;
}
export interface ConsolidationResult {
  episodes_processed: number; semantic_extracted: number; semantic_reinforced: number;
  procedures_learned: number; procedures_reinforced: number;
  schemas_detected: number; schemas_updated: number;
  memories_merged: number; memories_decayed: number; memories_archived: number;
}

// ---------- Auth ----------
export const Auth = {
  config: () => req<AuthConfig>("/auth/config"),
  me: () => req<Me>("/auth/me"),
  login: (email: string, password: string) =>
    req<void>("/auth/login", { method: "POST", body: JSON.stringify({ email, password }) }),
  register: (email: string, password: string, name: string) =>
    req<{ user: User }>("/auth/register", { method: "POST", body: JSON.stringify({ email, password, name }) }),
  logout: () => req<void>("/auth/logout", { method: "POST" }),
  switchOrg: (tenant_id: string) =>
    req<void>("/auth/switch-tenant", { method: "POST", body: JSON.stringify({ tenant_id }) }),
  createOrg: (name: string) =>
    req<Org>("/auth/orgs", { method: "POST", body: JSON.stringify({ name }) }),
};

// ---------- Data plane ----------
export interface AskCitation {
  index: number; memory_id: string; agent_id: string; agent_name?: string;
  type: string; content: string; confidence: number; provenance?: string; score: number;
}
export interface AskResult {
  answer: string; citations: AskCitation[]; query: string; count: number; agent_ids: string[];
}
export interface DocumentIngestResult {
  filename: string; mode: string; chunks: number; memories_created: number;
  memories_reinforced?: number; target?: string; quarantined?: boolean; truncated?: boolean;
}
export type ImportTarget = "agent" | "subject" | "canon";

export interface OpMetrics {
  count: number; errors: number; error_pct: number;
  mean_ms: number; p50_ms: number; p95_ms: number; p99_ms: number;
}
export interface ObservabilitySnapshot {
  plan: string;
  generated_at: string;
  usage: { period_month: string; memories_written: number; recalls: number; asks: number; imports: number };
  limits: {
    max_agents: number; max_memories_per_month: number;
    max_asks_per_month: number; max_imports_per_month: number;
    observability: boolean; price_usd: number;
  };
  headroom_pct: Record<string, number>;
  estimated_cost: { total_usd: number; by_resource: Record<string, number>; note: string };
  performance: { total: OpMetrics; by_op: Record<string, OpMetrics> };
  health: {
    total_memories: number; active: number; archived: number; quarantined: number;
    at_risk: number; needs_review: number; avg_confidence: number;
  };
  scale: { agents: number; subjects: number };
  audit: {
    valid: boolean; verified_ms: number; sealed_total: number; head_seq: number;
    window_days: number; mutations_window: number; per_day: number; by_type: Record<string, number>;
  };
}

export interface ActivityPoint { date: string; count: number; }
export interface AgentSummary {
  agent_id: string; name: string; total_memories: number;
  tier_counts: Record<string, number>; needs_review: number;
  contradictions: number; stability_score?: number; learning_velocity?: number;
}
export interface OverviewSnapshot {
  generated_at: string;
  health: {
    total_memories: number; active: number; archived: number; quarantined: number;
    at_risk: number; needs_review: number; avg_confidence: number;
  };
  attention: { needs_review: number; quarantined: number; contradictions: number; total: number };
  audit: { valid: boolean; verified_ms: number; sealed_total: number; head_seq: number };
  activity: ActivityPoint[];
  scale: { agents: number; subjects: number };
  agents: AgentSummary[];
}

export const Api = {
  overview: () => req<OverviewSnapshot>("/v1/overview"),
  listAgents: (limit = 50, offset = 0) =>
    req<{ agents: Agent[]; total: number; count: number; limit: number; offset: number }>(
      `/v1/agents/?limit=${limit}&offset=${offset}`
    ),
  // external_id is optional — the server derives a unique one from the name when omitted.
  createAgent: (name: string, external_id?: string) =>
    req<Agent>("/v1/agents/", {
      method: "POST",
      body: JSON.stringify(external_id ? { name, external_id } : { name }),
    }),
  dashboard: (agentId: string) => req<Dashboard>(`/v1/agents/${agentId}/dashboard`),
  observability: () => req<ObservabilitySnapshot>("/v1/observability/overview"),
  // Studio · Ask — grounded Q&A across one/several/all agents (empty agentIds = all).
  ask: (query: string, agentIds: string[] = [], topK = 10) => {
    const p = new URLSearchParams({ query, top_k: String(topK) });
    if (agentIds.length) p.set("agent_ids", agentIds.join(","));
    return req<AskResult>(`/v1/ask?${p.toString()}`);
  },
  // Studio · Import — upload a document (multipart) to ingest as memories. Uses
  // a raw fetch because req() forces application/json; the browser must set the
  // multipart boundary itself.
  uploadDocument: async (
    file: File,
    agentId: string,
    mode: "extract" | "verbatim",
    quarantine = false,
    onProgress?: (p: { processed: number; total: number }) => void,
    target: ImportTarget = "agent",
    anchorExternalId?: string
  ): Promise<DocumentIngestResult> => {
    const fd = new FormData();
    fd.append("file", file);
    fd.append("agent_id", agentId);
    fd.append("mode", mode);
    fd.append("target", target);
    if (target === "subject" && anchorExternalId) fd.append("anchor_external_id", anchorExternalId);
    if (quarantine) fd.append("quarantine", "true");
    const res = await fetch("/v1/documents/ingest", { method: "POST", credentials: "include", body: fd });
    if (res.status === 401) window.dispatchEvent(new CustomEvent("engram:unauthorized"));
    if (!res.ok) {
      // Pre-stream validation errors come back as a normal JSON error body.
      const text = await res.text();
      const body = text ? JSON.parse(text) : undefined;
      throw new ApiError(res.status, (body && body.error) || res.statusText);
    }
    // Success is a stream of newline-delimited JSON progress events ending in "done".
    const reader = res.body!.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    let done: DocumentIngestResult | undefined;
    for (; ;) {
      const { value, done: finished } = await reader.read();
      if (value) buf += decoder.decode(value, { stream: true });
      let nl: number;
      while ((nl = buf.indexOf("\n")) >= 0) {
        const line = buf.slice(0, nl).trim();
        buf = buf.slice(nl + 1);
        if (!line) continue;
        const evt = JSON.parse(line);
        if (evt.event === "start" || evt.event === "progress") {
          onProgress?.({ processed: evt.processed ?? 0, total: evt.total ?? 0 });
        } else if (evt.event === "done") {
          done = evt as DocumentIngestResult;
        } else if (evt.event === "error") {
          throw new ApiError(500, evt.error || "ingest failed");
        }
      }
      if (finished) break;
    }
    if (!done) throw new ApiError(500, "ingest ended without a result");
    return done;
  },
  memories: (
    agentId: string,
    opts: { tier?: string; type?: string; provenance?: string; binding?: string; limit?: number; offset?: number } = {}
  ) => {
    const q = new URLSearchParams();
    if (opts.tier) q.set("tier", opts.tier);
    if (opts.type) q.set("type", opts.type);
    if (opts.provenance) q.set("provenance", opts.provenance);
    if (opts.binding) q.set("binding", opts.binding);
    q.set("limit", String(opts.limit ?? 25));
    q.set("offset", String(opts.offset ?? 0));
    return req<MemoryPage>(`/v1/agents/${agentId}/memories?${q.toString()}`);
  },
  reviewQueue: (agentId: string) =>
    req<{ items: ReviewItem[]; count: number }>(`/v1/agents/${agentId}/review-queue`),
  schemas: (agentId: string) =>
    req<{ schemas: Schema[]; count: number }>(`/v1/schemas?agent_id=${agentId}`),
  consolidate: (agentId: string) =>
    req<ConsolidationResult>(`/v1/cognitive/consolidate`, {
      method: "POST",
      body: JSON.stringify({ agent_id: agentId, scope: "full" }),
    }),
  contradictions: (agentId: string) =>
    req<{ pairs: ContradictionPair[]; count: number }>(`/v1/agents/${agentId}/contradictions`),
  snapshot: (agentId: string, atISO: string) =>
    req<Snapshot>(`/v1/agents/${agentId}/snapshot?at=${encodeURIComponent(atISO)}`),
  mutations: (memoryId: string) =>
    req<{ mutations: Mutation[] }>(`/v1/memories/${memoryId}/mutations`).then((r) => r.mutations ?? []),
  memory: (memoryId: string) => req<Memory>(`/v1/memories/${memoryId}`).then((r: any) => r.memory ?? r),
  resolveContradiction: (keep_id: string, demote_id: string, reason: string) =>
    req<void>("/v1/admin/contradictions/resolve", {
      method: "POST", body: JSON.stringify({ keep_id, demote_id, reason }),
    }),
  updateMemory: (id: string, body: { confidence?: number; content?: string; reason: string }) =>
    req<Memory>(`/v1/memories/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
  // Review-queue decision on a stale-flagged belief. verify = confirm still
  // current (resets freshness, clears the flag); dismiss = clear the flag only.
  // Both are recorded on the audit chain.
  reviewAction: (id: string, action: "verify" | "dismiss", reason?: string) =>
    req<Memory>(`/v1/memories/${id}/review`, {
      method: "POST", body: JSON.stringify({ action, reason: reason ?? "" }),
    }),
  deleteMemory: (id: string) => req<void>(`/v1/memories/${id}`, { method: "DELETE" }),
  listCanon: () =>
    req<{ memories: Memory[]; count: number }>("/v1/canon/").then((r) => r.memories ?? []),
  createCanon: (agent_id: string, content: string, type: string) =>
    req<unknown>("/v1/canon/", { method: "POST", body: JSON.stringify({ agent_id, content, type }) }),
  deleteCanon: (id: string) => req<unknown>(`/v1/canon/${id}`, { method: "DELETE" }),
  auditVerify: () => req<AuditStatus>("/v1/audit/verify"),
  auditChain: (agentId?: string, limit = 100) =>
    req<{ entries: ChainEntry[]; count: number }>(
      `/v1/audit/chain?limit=${limit}${agentId ? `&agent_id=${agentId}` : ""}`
    ).then((r) => r.entries ?? []),
  listKeys: () => req<{ keys: ApiKey[] }>("/v1/keys/").then((r) => r.keys ?? []),
  createKey: (name: string, scopes: string[]) =>
    req<ApiKey & { api_key?: string }>("/v1/keys/", { method: "POST", body: JSON.stringify({ name, scopes }) }),
  revokeKey: (id: string) => req<void>(`/v1/keys/${id}`, { method: "DELETE" }),

  // Embedding configuration (deployment-level, read-only)
  embeddingInfo: () =>
    req<{ provider: string; model: string; dimension: number; base_url?: string }>("/v1/embedding/info"),
  reembedAgent: (agentId: string) =>
    req<{ reembedded: number }>(`/v1/admin/agents/${agentId}/reembed`, { method: "POST" }),

  // Engine settings (per-tenant tuning)
  getSettings: () => req<EngineSettingsResponse>("/v1/settings/"),
  updateSettings: (s: EngineSettings) =>
    req<EngineSettingsResponse>("/v1/settings/", { method: "PUT", body: JSON.stringify(s) }),

  // Subjects (anchors) — GDPR right-to-erasure
  anchors: (limit = 200) =>
    req<{ anchors: Anchor[]; count: number }>(`/v1/anchors/?limit=${limit}`).then((r) => r.anchors ?? []),
  anchorMemories: (id: string) =>
    req<{ memories: Memory[]; count: number }>(`/v1/anchors/${id}/memories`).then((r) => r.memories ?? []),
  shredSubject: (id: string, reason: string) =>
    req<{ shredded: number }>(`/v1/admin/anchors/${id}/shred`, {
      method: "POST", body: JSON.stringify({ reason }),
    }),
  purgeSubject: (id: string) =>
    req<{ deleted: boolean; memories_purged: number }>(`/v1/anchors/${id}?purge=true`, { method: "DELETE" }),

  // Provenance Firewall — quarantine review queue
  quarantine: (agentId: string, limit = 50, offset = 0) =>
    req<{ items: QuarantineItem[]; total: number; limit: number; offset: number }>(
      `/v1/agents/${agentId}/quarantine?limit=${limit}&offset=${offset}`
    ),
  releaseQuarantine: (id: string, note?: string) =>
    req<{ released: boolean }>(`/v1/quarantine/${id}/release`, {
      method: "POST", body: JSON.stringify({ note: note ?? "" }),
    }),
  rejectQuarantine: (id: string, note?: string) =>
    req<void>(`/v1/quarantine/${id}/reject`, { method: "POST", body: JSON.stringify({ note: note ?? "" }) }),

  // Billing (managed cloud, Razorpay)
  billing: () => req<BillingState>("/v1/billing/"),
  // Creates a Razorpay subscription; the browser opens the Checkout modal with these.
  checkout: (plan: string) =>
    req<{ subscription_id: string; key_id: string }>("/v1/billing/checkout", {
      method: "POST",
      body: JSON.stringify({ plan }),
    }),
  // Changes the plan on the existing subscription in place (no new modal). Downgrades
  // are scheduled for cycle end; upgrades apply immediately. `scheduled` reflects that.
  changePlan: (plan: string) =>
    req<{ plan: string; scheduled: boolean }>("/v1/billing/change-plan", {
      method: "POST",
      body: JSON.stringify({ plan }),
    }),
  // Confirms the payment signature returned by the Checkout modal's success handler.
  verifyPayment: (p: {
    razorpay_payment_id: string;
    razorpay_subscription_id: string;
    razorpay_signature: string;
  }) => req<{ ok: boolean }>("/v1/billing/verify", { method: "POST", body: JSON.stringify(p) }),
  cancelSubscription: () => req<{ ok: boolean }>("/v1/billing/cancel", { method: "POST" }),
};
