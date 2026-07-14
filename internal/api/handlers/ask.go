package handlers

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/Harshitk-cp/engram/internal/api/middleware"
	"github.com/Harshitk-cp/engram/internal/domain"
	"github.com/Harshitk-cp/engram/internal/service"
	"github.com/Harshitk-cp/engram/internal/store"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// AskHandler answers a natural-language question grounded in recalled memories.
// It can search one agent, several agents, or the whole tenant ("all agents as
// one memory"), then asks the configured LLM to synthesize an answer that cites
// the specific memories it used. It writes nothing.
type AskHandler struct {
	hybrid *service.HybridRecallService
	llm    domain.LLMClient
	agents *store.AgentStore
	logger *zap.Logger
}

func NewAskHandler(hybrid *service.HybridRecallService, llm domain.LLMClient, agents *store.AgentStore, logger *zap.Logger) *AskHandler {
	return &AskHandler{hybrid: hybrid, llm: llm, agents: agents, logger: logger}
}

type askCitation struct {
	Index      int               `json:"index"`
	MemoryID   uuid.UUID         `json:"memory_id"`
	AgentID    uuid.UUID         `json:"agent_id"`
	AgentName  string            `json:"agent_name,omitempty"`
	Type       domain.MemoryType `json:"type"`
	Content    string            `json:"content"`
	Confidence float32           `json:"confidence"`
	Provenance domain.Provenance `json:"provenance"`
	Score      float32           `json:"score"`
}

type askResponse struct {
	Answer    string        `json:"answer"`
	Citations []askCitation `json:"citations"`
	Query     string        `json:"query"`
	Count     int           `json:"count"`
	AgentIDs  []uuid.UUID   `json:"agent_ids"` // agents actually searched (empty = all)
}

const (
	askDefaultTopK = 10
	askMaxTopK     = 50
)

// Ask handles GET /v1/ask?query=...&agent_ids=<csv|all>&top_k=...
//
// It is read-only, so it lives on GET (like recall) and does not require the
// "write" scope. An empty or "all" agent_ids searches every agent in the tenant
// as one unified memory; a comma-separated list fans out per agent and merges.
func (h *AskHandler) Ask(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromContext(r.Context())
	if tenant == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if h.llm == nil {
		writeError(w, http.StatusServiceUnavailable, "ask requires an LLM provider; this server is running in embedding-only mode (set LLM_PROVIDER)")
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("query"))
	if query == "" {
		writeError(w, http.StatusBadRequest, "query parameter is required")
		return
	}

	topK := askDefaultTopK
	if s := r.URL.Query().Get("top_k"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			topK = n
		}
	}
	if topK > askMaxTopK {
		topK = askMaxTopK
	}

	// Empty or "all" => tenant-wide recall (agent_id filter omitted downstream).
	var agentIDs []uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("agent_ids")); raw != "" && raw != "all" {
		for _, part := range strings.Split(raw, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			id, err := uuid.Parse(part)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid agent_ids: "+part)
				return
			}
			agentIDs = append(agentIDs, id)
		}
	}

	// Recall. TenantID is always enforced, so cross-tenant agent ids return
	// nothing rather than leaking. Fan out per agent when a subset is given.
	merged := make(map[uuid.UUID]domain.ScoredMemory)
	recallScope := func(agentID uuid.UUID) error {
		res, err := h.hybrid.Recall(r.Context(), domain.HybridRecallRequest{
			Query:        query,
			AgentID:      agentID,
			TenantID:     tenant.ID,
			TopK:         topK,
			VectorWeight: 0.6,
			GraphWeight:  0.4,
			MaxGraphHops: 2,
			UseGraph:     true,
		})
		if err != nil {
			return err
		}
		for _, sm := range res {
			if cur, ok := merged[sm.ID]; !ok || sm.FinalScore > cur.FinalScore {
				merged[sm.ID] = sm
			}
		}
		return nil
	}

	scopes := agentIDs
	if len(scopes) == 0 {
		scopes = []uuid.UUID{uuid.Nil} // all agents in the tenant
	}
	for _, id := range scopes {
		if err := recallScope(id); err != nil {
			handleRecallError(w, err)
			return
		}
	}

	scored := make([]domain.ScoredMemory, 0, len(merged))
	for _, sm := range merged {
		scored = append(scored, sm)
	}
	sort.Slice(scored, func(i, j int) bool { return scored[i].FinalScore > scored[j].FinalScore })
	if len(scored) > topK {
		scored = scored[:topK]
	}

	// No relevant memories: answer plainly without spending an LLM call.
	if len(scored) == 0 {
		writeJSON(w, http.StatusOK, askResponse{
			Answer:    "I don't have anything in memory about that.",
			Citations: []askCitation{},
			Query:     query,
			Count:     0,
			AgentIDs:  agentIDs,
		})
		return
	}

	mems := make([]domain.Memory, len(scored))
	for i, sm := range scored {
		mems[i] = sm.Memory
	}

	answer, err := h.llm.Answer(r.Context(), query, mems)
	if err != nil {
		h.logger.Error("ask: llm answer failed", zap.Error(err))
		writeError(w, http.StatusBadGateway, "failed to generate answer")
		return
	}

	names := h.agentNames(r.Context(), tenant.ID)
	citations := make([]askCitation, len(scored))
	for i, sm := range scored {
		citations[i] = askCitation{
			Index:      i + 1,
			MemoryID:   sm.ID,
			AgentID:    sm.AgentID,
			AgentName:  names[sm.AgentID],
			Type:       sm.Type,
			Content:    sm.Content,
			Confidence: sm.Confidence,
			Provenance: sm.Provenance,
			Score:      sm.FinalScore,
		}
	}

	writeJSON(w, http.StatusOK, askResponse{
		Answer:    answer,
		Citations: citations,
		Query:     query,
		Count:     len(citations),
		AgentIDs:  agentIDs,
	})
}

// agentNames returns a best-effort agent_id -> name map for citation labels.
func (h *AskHandler) agentNames(ctx context.Context, tenantID uuid.UUID) map[uuid.UUID]string {
	names := make(map[uuid.UUID]string)
	agents, err := h.agents.ListByTenantID(ctx, tenantID, 500, 0)
	if err != nil {
		h.logger.Warn("ask: list agents for citation names failed", zap.Error(err))
		return names
	}
	for _, a := range agents {
		names[a.ID] = a.Name
	}
	return names
}
