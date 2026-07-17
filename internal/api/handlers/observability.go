package handlers

import (
	"net/http"
	"time"

	"github.com/Harshitk-cp/engram/internal/api/middleware"
	"github.com/Harshitk-cp/engram/internal/domain"
	"github.com/Harshitk-cp/engram/internal/observability"
	"github.com/Harshitk-cp/engram/internal/store"
	"go.uber.org/zap"
)

// ObservabilityHandler serves the per-tenant observability snapshot: usage vs
// quota, estimated COGS, request performance, belief-health, scale, and audit.
// Gated behind the Observability plan feature (managed-cloud premium).
type ObservabilityHandler struct {
	billing   domain.BillingStore
	memories  *store.MemoryStore
	agents    *store.AgentStore
	anchors   *store.EntityStore
	mutations *store.MutationLogStore
	metrics   *observability.Registry
	logger    *zap.Logger
}

func NewObservabilityHandler(billing domain.BillingStore, memories *store.MemoryStore, agents *store.AgentStore, anchors *store.EntityStore, mutations *store.MutationLogStore, metrics *observability.Registry, logger *zap.Logger) *ObservabilityHandler {
	return &ObservabilityHandler{billing: billing, memories: memories, agents: agents, anchors: anchors, mutations: mutations, metrics: metrics, logger: logger}
}

// Coarse per-operation cost estimates in USD (managed-cloud COGS). Deliberately
// rough and surfaced as an estimate, not a bill.
const (
	costPerEmbedding = 0.00002 // one embedding call (a memory write or recall)
	costPerAsk       = 0.002   // recall embedding + one LLM completion
	costPerImport    = 0.01    // an average document: extraction + embeddings
)

type costEstimate struct {
	TotalUSD   float64            `json:"total_usd"`
	ByResource map[string]float64 `json:"by_resource"`
	Note       string             `json:"note"`
}

type scaleInfo struct {
	Agents   int `json:"agents"`
	Subjects int `json:"subjects"`
}

// auditInfo reframes the audit trail as reviewable metrics rather than a
// cumulative all-time count: integrity status, the cost to re-verify the whole
// chain (which is the moat — it stays cheap at scale), and a windowed activity
// rate + composition (esp. erasure/redaction events, which compliance reviews).
type auditInfo struct {
	Valid       bool             `json:"valid"`
	VerifiedMs  float64          `json:"verified_ms"`  // time to recompute the full chain
	SealedTotal int64            `json:"sealed_total"` // chain length, as context for the verify cost
	HeadSeq     int64            `json:"head_seq"`
	WindowDays  int              `json:"window_days"`
	Mutations   int64            `json:"mutations_window"`
	PerDay      float64          `json:"per_day"`
	ByType      map[string]int64 `json:"by_type"`
}

type observabilitySnapshot struct {
	Plan        domain.Plan                 `json:"plan"`
	GeneratedAt time.Time                   `json:"generated_at"`
	Usage       *domain.Usage               `json:"usage"`
	Limits      domain.PlanLimits           `json:"limits"`
	Headroom    map[string]float64          `json:"headroom_pct"` // -1 = unlimited/not-included
	Cost        costEstimate                `json:"estimated_cost"`
	Performance observability.TenantMetrics `json:"performance"`
	Health      *domain.TenantHealth        `json:"health"`
	Scale       scaleInfo                   `json:"scale"`
	Audit       auditInfo                   `json:"audit"`
}

// Overview handles GET /v1/observability/overview.
func (h *ObservabilityHandler) Overview(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromContext(r.Context())
	if tenant == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx := r.Context()

	b, err := h.billing.GetBilling(ctx, tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load billing")
		return
	}
	limits := domain.LimitsFor(b.Plan)
	usage, err := h.billing.CurrentUsage(ctx, tenant.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load usage")
		return
	}

	health, err := h.memories.TenantHealth(ctx, tenant.ID)
	if err != nil {
		h.logger.Warn("observability: tenant health failed", zap.Error(err))
		health = &domain.TenantHealth{}
	}
	agents, _ := h.agents.CountByTenant(ctx, tenant.ID)
	subjects, _ := h.anchors.CountAnchors(ctx, tenant.ID)

	vstart := time.Now()
	valid, checked, _, _, verr := h.mutations.VerifyChain(ctx, tenant.ID)
	verifiedMs := float64(time.Since(vstart).Microseconds()) / 1000.0
	if verr != nil {
		h.logger.Warn("observability: audit verify failed", zap.Error(verr))
	}
	headSeq, _, _ := h.mutations.ChainHead(ctx, tenant.ID)

	const auditWindowDays = 30
	mutTotal, mutByType, merr := h.mutations.StatsSince(ctx, tenant.ID, time.Now().AddDate(0, 0, -auditWindowDays))
	if merr != nil {
		h.logger.Warn("observability: mutation stats failed", zap.Error(merr))
		mutByType = map[string]int64{}
	}

	cost := costEstimate{
		ByResource: map[string]float64{
			"memories": float64(usage.MemoriesWritten) * costPerEmbedding,
			"recalls":  float64(usage.Recalls) * costPerEmbedding,
			"asks":     float64(usage.Asks) * costPerAsk,
			"imports":  float64(usage.Imports) * costPerImport,
		},
		Note: "estimated from usage counters at coarse per-op rates; not a bill",
	}
	for _, v := range cost.ByResource {
		cost.TotalUSD += v
	}

	writeJSON(w, http.StatusOK, observabilitySnapshot{
		Plan:        b.Plan,
		GeneratedAt: time.Now().UTC(),
		Usage:       usage,
		Limits:      limits,
		Headroom: map[string]float64{
			"memories": headroom(usage.MemoriesWritten, limits.MaxMemoriesPerMonth),
			"asks":     headroom(usage.Asks, limits.MaxAsksPerMonth),
			"imports":  headroom(usage.Imports, limits.MaxImportsPerMonth),
		},
		Cost:        cost,
		Performance: h.metrics.Snapshot(tenant.ID),
		Health:      health,
		Scale:       scaleInfo{Agents: agents, Subjects: subjects},
		Audit: auditInfo{
			Valid:       valid,
			VerifiedMs:  verifiedMs,
			SealedTotal: checked,
			HeadSeq:     headSeq,
			WindowDays:  auditWindowDays,
			Mutations:   mutTotal,
			PerDay:      float64(mutTotal) / float64(auditWindowDays),
			ByType:      mutByType,
		},
	})
}

// headroom returns used-vs-limit percentage, or -1 for unlimited / not-included.
func headroom(used, limit int64) float64 {
	if limit == domain.Unlimited || limit == 0 {
		return -1
	}
	return float64(used) / float64(limit) * 100
}
