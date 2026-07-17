package handlers

import (
	"net/http"
	"time"

	"github.com/Harshitk-cp/engram/internal/api/middleware"
	"github.com/Harshitk-cp/engram/internal/domain"
	"github.com/Harshitk-cp/engram/internal/service"
	"github.com/Harshitk-cp/engram/internal/store"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// OverviewHandler serves the console landing "cockpit": a tenant-wide rollup of
// belief health, the unified attention queue (needs-review + quarantine +
// contradictions), audit-chain integrity, a recent-activity series, and a
// per-agent knowledge-health summary. Unlike the premium observability snapshot
// it carries no usage/cost/latency data and is available on every plan — it is
// the home screen, not a billed feature.
type OverviewHandler struct {
	console   *service.ConsoleService
	memories  *store.MemoryStore
	agents    *store.AgentStore
	anchors   *store.EntityStore
	mutations *store.MutationLogStore
	logger    *zap.Logger
}

func NewOverviewHandler(console *service.ConsoleService, memories *store.MemoryStore, agents *store.AgentStore, anchors *store.EntityStore, mutations *store.MutationLogStore, logger *zap.Logger) *OverviewHandler {
	return &OverviewHandler{console: console, memories: memories, agents: agents, anchors: anchors, mutations: mutations, logger: logger}
}

const (
	overviewActivityDays = 14
	overviewAgentCap     = 24
)

type attentionInfo struct {
	NeedsReview    int64 `json:"needs_review"`
	Quarantined    int64 `json:"quarantined"`
	Contradictions int64 `json:"contradictions"`
	Total          int64 `json:"total"`
}

type overviewAudit struct {
	Valid       bool    `json:"valid"`
	VerifiedMs  float64 `json:"verified_ms"`
	SealedTotal int64   `json:"sealed_total"`
	HeadSeq     int64   `json:"head_seq"`
}

type agentSummary struct {
	AgentID        uuid.UUID                 `json:"agent_id"`
	Name           string                    `json:"name"`
	TotalMemories  int                       `json:"total_memories"`
	TierCounts     map[domain.MemoryTier]int `json:"tier_counts"`
	NeedsReview    int                       `json:"needs_review"`
	Contradictions int                       `json:"contradictions"`
	Stability      *float32                  `json:"stability_score,omitempty"`
	Velocity       *float32                  `json:"learning_velocity,omitempty"`
}

type overviewSnapshot struct {
	GeneratedAt time.Time              `json:"generated_at"`
	Health      *domain.TenantHealth   `json:"health"`
	Attention   attentionInfo          `json:"attention"`
	Audit       overviewAudit          `json:"audit"`
	Activity    []domain.ActivityPoint `json:"activity"`
	Scale       scaleInfo              `json:"scale"`
	Agents      []agentSummary         `json:"agents"`
}

// Overview handles GET /v1/overview.
func (h *OverviewHandler) Overview(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromContext(r.Context())
	if tenant == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	ctx := r.Context()

	health, err := h.memories.TenantHealth(ctx, tenant.ID)
	if err != nil {
		h.logger.Warn("overview: tenant health failed", zap.Error(err))
		health = &domain.TenantHealth{}
	}

	agentCount, _ := h.agents.CountByTenant(ctx, tenant.ID)
	subjects, _ := h.anchors.CountAnchors(ctx, tenant.ID)

	// Audit integrity — the headline trust signal. Recompute the whole chain and
	// report how long it took (staying cheap at scale is the moat).
	vstart := time.Now()
	valid, checked, _, _, verr := h.mutations.VerifyChain(ctx, tenant.ID)
	verifiedMs := float64(time.Since(vstart).Microseconds()) / 1000.0
	if verr != nil {
		h.logger.Warn("overview: audit verify failed", zap.Error(verr))
	}
	headSeq, _, _ := h.mutations.ChainHead(ctx, tenant.ID)

	// Recent activity series (per-day, gaps filled with zero) for the sparkline.
	now := time.Now()
	sinceDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(overviewActivityDays - 1))
	seriesMap, aerr := h.mutations.ActivitySeries(ctx, tenant.ID, sinceDay)
	if aerr != nil {
		h.logger.Warn("overview: activity series failed", zap.Error(aerr))
		seriesMap = map[string]int64{}
	}
	activity := make([]domain.ActivityPoint, 0, overviewActivityDays)
	for i := 0; i < overviewActivityDays; i++ {
		key := sinceDay.AddDate(0, 0, i).Format("2006-01-02")
		activity = append(activity, domain.ActivityPoint{Date: key, Count: seriesMap[key]})
	}

	// Per-agent knowledge-health summaries (bounded), plus a tenant-wide
	// contradiction tally for the attention queue.
	agentsList, aErr := h.agents.ListByTenantID(ctx, tenant.ID, overviewAgentCap, 0)
	if aErr != nil {
		h.logger.Warn("overview: list agents failed", zap.Error(aErr))
	}
	summaries := make([]agentSummary, 0, len(agentsList))
	var contradictionTotal int64
	for _, a := range agentsList {
		d, derr := h.console.Dashboard(ctx, a.ID, tenant.ID)
		if derr != nil {
			h.logger.Warn("overview: agent dashboard failed", zap.String("agent", a.ID.String()), zap.Error(derr))
			continue
		}
		contradictionTotal += int64(d.ContradictionCount)
		summaries = append(summaries, agentSummary{
			AgentID:        a.ID,
			Name:           agentDisplayName(a),
			TotalMemories:  d.TotalMemories,
			TierCounts:     d.TierCounts,
			NeedsReview:    d.NeedsReviewCount,
			Contradictions: d.ContradictionCount,
			Stability:      d.StabilityScore,
			Velocity:       d.LearningVelocity,
		})
	}

	attention := attentionInfo{
		NeedsReview:    health.NeedsReview,
		Quarantined:    health.Quarantined,
		Contradictions: contradictionTotal,
	}
	attention.Total = attention.NeedsReview + attention.Quarantined + attention.Contradictions

	writeJSON(w, http.StatusOK, overviewSnapshot{
		GeneratedAt: now.UTC(),
		Health:      health,
		Attention:   attention,
		Audit: overviewAudit{
			Valid:       valid,
			VerifiedMs:  verifiedMs,
			SealedTotal: checked,
			HeadSeq:     headSeq,
		},
		Activity: activity,
		Scale:    scaleInfo{Agents: agentCount, Subjects: subjects},
		Agents:   summaries,
	})
}

// agentDisplayName prefers the human name, falling back to the external id then
// the short uuid so the overview never renders a blank card label.
func agentDisplayName(a domain.Agent) string {
	if a.Name != "" {
		return a.Name
	}
	if a.ExternalID != "" {
		return a.ExternalID
	}
	return a.ID.String()
}
