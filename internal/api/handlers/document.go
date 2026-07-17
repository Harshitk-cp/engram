package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/Harshitk-cp/engram/internal/api/middleware"
	"github.com/Harshitk-cp/engram/internal/domain"
	"github.com/Harshitk-cp/engram/internal/ingest"
	"github.com/Harshitk-cp/engram/internal/service"
	"github.com/Harshitk-cp/engram/internal/store"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	maxDocumentBytes  = 25 << 20 // 25 MiB upload cap
	maxDocumentChunks = 400      // safety cap on memories per document
)

// DocumentHandler ingests an uploaded document (PDF/DOCX/XLSX/Markdown/text) as
// memories for a single agent. Two modes: "extract" runs the LLM to pull atomic
// beliefs from each chunk; "verbatim" stores each chunk as-is. Everything flows
// through MemoryService.Create, so embeddings, contradiction detection, the
// Provenance Firewall, and the audit chain apply exactly as for any other write.
type DocumentHandler struct {
	memories       *service.MemoryService
	llm            domain.LLMClient
	agents         *store.AgentStore
	anchors        *store.EntityStore
	billing        domain.BillingStore
	billingEnabled bool
	logger         *zap.Logger
}

func NewDocumentHandler(memories *service.MemoryService, llm domain.LLMClient, agents *store.AgentStore, anchors *store.EntityStore, billing domain.BillingStore, billingEnabled bool, logger *zap.Logger) *DocumentHandler {
	return &DocumentHandler{memories: memories, llm: llm, agents: agents, anchors: anchors, billing: billing, billingEnabled: billingEnabled, logger: logger}
}

// documentIngestResponse is the terminal "done" event of the progress stream.
type documentIngestResponse struct {
	Event              string `json:"event"`
	Filename           string `json:"filename"`
	Mode               string `json:"mode"`
	Chunks             int    `json:"chunks"`
	MemoriesCreated    int    `json:"memories_created"`
	MemoriesReinforced int    `json:"memories_reinforced,omitempty"`
	Target             string `json:"target,omitempty"`
	Quarantined        bool   `json:"quarantined,omitempty"`
	Truncated          bool   `json:"truncated,omitempty"`
}

// Ingest handles POST /v1/documents/ingest (multipart/form-data):
//
//	file       the document (required)
//	agent_id   target agent UUID (required)
//	mode       "extract" (default) or "verbatim"
//	quarantine "true" to hold writes for review (Provenance Firewall)
func (h *DocumentHandler) Ingest(w http.ResponseWriter, r *http.Request) {
	tenant := middleware.TenantFromContext(r.Context())
	if tenant == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxDocumentBytes)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid or too-large upload (max 25 MiB)")
		return
	}

	agentID, err := uuid.Parse(strings.TrimSpace(r.FormValue("agent_id")))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid or missing agent_id")
		return
	}
	if _, err := h.agents.GetByID(r.Context(), agentID, tenant.ID); err != nil {
		writeError(w, http.StatusBadRequest, "agent not found")
		return
	}

	// A bulk ingest must respect the same monthly memory quota as single writes,
	// otherwise it's a way to bypass the plan cap. Block up front if already over.
	if over, limit, used := h.memoryQuotaExceeded(r.Context(), tenant.ID); over {
		writeJSON(w, http.StatusPaymentRequired, map[string]any{
			"error":    "plan limit reached for memories — upgrade your plan to continue",
			"resource": "memories",
			"limit":    limit,
			"used":     used,
			"code":     "quota_exceeded",
		})
		return
	}

	mode := strings.ToLower(strings.TrimSpace(r.FormValue("mode")))
	if mode == "" {
		mode = "extract"
	}
	if mode != "extract" && mode != "verbatim" {
		writeError(w, http.StatusBadRequest, "mode must be 'extract' or 'verbatim'")
		return
	}
	if mode == "extract" && h.llm == nil {
		writeError(w, http.StatusBadRequest, "extract mode requires an LLM provider; use verbatim or set LLM_PROVIDER")
		return
	}
	quarantine := r.FormValue("quarantine") == "true"

	target := strings.ToLower(strings.TrimSpace(r.FormValue("target")))
	if target == "" {
		target = "agent"
	}
	if target != "agent" && target != "subject" && target != "canon" {
		writeError(w, http.StatusBadRequest, "target must be 'agent', 'subject', or 'canon'")
		return
	}
	var anchorID *uuid.UUID
	if target == "subject" {
		ext := strings.TrimSpace(r.FormValue("anchor_external_id"))
		if ext == "" {
			writeError(w, http.StatusBadRequest, "subject import requires anchor_external_id (the subject's id)")
			return
		}
		aid, err := h.resolveAnchor(r.Context(), tenant.ID, ext)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		anchorID = aid
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file")
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read upload (max 25 MiB)")
		return
	}

	text, err := ingest.Extract(header.Filename, data)
	if err != nil {
		if errors.Is(err, ingest.ErrUnsupported) {
			writeError(w, http.StatusBadRequest, "unsupported file type; supported: pdf, docx, xlsx, md, txt")
			return
		}
		h.logger.Warn("document extract failed", zap.String("file", header.Filename), zap.Error(err))
		writeError(w, http.StatusUnprocessableEntity, "could not extract text from document")
		return
	}

	chunks := ingest.Chunk(text, 0)
	truncated := false
	if len(chunks) > maxDocumentChunks {
		chunks = chunks[:maxDocumentChunks]
		truncated = true
	}
	if len(chunks) == 0 {
		writeError(w, http.StatusUnprocessableEntity, "no text found in document")
		return
	}

	// Switch to a streaming NDJSON response so the client can show real progress
	// as each chunk is processed. Validation above already returned proper HTTP
	// status codes; from here we are committed to a 200 stream.
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("X-Accel-Buffering", "no") // ask proxies not to buffer the stream
	w.WriteHeader(http.StatusOK)
	rc := http.NewResponseController(w)
	enc := json.NewEncoder(w)
	total := len(chunks)
	emit := func(v any) {
		_ = enc.Encode(v) // Encoder appends '\n' → newline-delimited JSON
		_ = rc.Flush()    // best-effort; degrades to buffered if unsupported
	}

	emit(map[string]any{"event": "start", "total": total, "mode": mode})

	wt := writeTarget{
		agentID:    agentID,
		tenantID:   tenant.ID,
		source:     "document:" + header.Filename,
		mode:       mode,
		quarantine: quarantine,
		binding:    target,
		anchorID:   anchorID,
	}
	created, reinforced := 0, 0
	for i, chunk := range chunks {
		c, rf := h.ingestChunk(r, wt, chunk)
		created += c
		reinforced += rf
		emit(map[string]any{"event": "progress", "processed": i + 1, "total": total, "created": created, "reinforced": reinforced})
	}

	// Meter the writes against the org's monthly memory quota (managed cloud only),
	// mirroring EnforceMemoryQuota on single writes. Reinforcements count too — they
	// are writes that consumed embedding + belief-logic compute.
	if h.billingEnabled && h.billing != nil {
		if writes := int64(created + reinforced); writes > 0 {
			go func() { _ = h.billing.IncrementMemories(context.Background(), tenant.ID, writes) }()
		}
	}

	emit(documentIngestResponse{
		Event:              "done",
		Filename:           header.Filename,
		Mode:               mode,
		Chunks:             total,
		MemoriesCreated:    created,
		MemoriesReinforced: reinforced,
		Target:             target,
		Quarantined:        quarantine,
		Truncated:          truncated,
	})
}

// ingestChunk stores one chunk and returns how many memories it produced. In
// extract mode it pulls atomic beliefs via the LLM, falling back to verbatim if
// that call fails so no content is silently dropped.
// writeTarget captures where an imported document's chunks land: the ingesting
// agent's private memory (default), a specific subject/anchor, or org canon.
type writeTarget struct {
	agentID    uuid.UUID
	tenantID   uuid.UUID
	source     string
	mode       string
	quarantine bool
	binding    string     // "agent" | "subject" | "canon"
	anchorID   *uuid.UUID // set when binding == "subject"
}

func (h *DocumentHandler) ingestChunk(r *http.Request, wt writeTarget, chunk string) (created, reinforced int) {
	verbatim := func() (int, int) {
		return h.write(r, wt, &domain.Memory{
			AgentID:    wt.agentID,
			TenantID:   wt.tenantID,
			Type:       domain.MemoryTypeFact,
			Content:    chunk,
			Provenance: domain.ProvenanceTool,
			Source:     wt.source,
			Quarantine: wt.quarantine,
		})
	}

	if wt.mode == "verbatim" {
		return verbatim()
	}

	facts, err := h.llm.Extract(r.Context(), []domain.Message{{Role: "user", Content: chunk}})
	if err != nil {
		h.logger.Warn("document chunk extraction failed; storing verbatim", zap.Error(err))
		return verbatim()
	}
	for _, f := range facts {
		if strings.TrimSpace(f.Content) == "" {
			continue
		}
		c, rf := h.write(r, wt, &domain.Memory{
			AgentID:    wt.agentID,
			TenantID:   wt.tenantID,
			Type:       f.Type,
			Content:    f.Content,
			Confidence: f.Confidence,
			Provenance: domain.ProvenanceTool,
			Source:     wt.source,
			Quarantine: wt.quarantine,
		})
		created += c
		reinforced += rf
	}
	return created, reinforced
}

// create stores one memory and reports whether it produced a new row or merely
// reinforced an existing belief. Both are writes, but only new rows count as
// "created". Returns (0, 0) on failure (logged).
func (h *DocumentHandler) write(r *http.Request, wt writeTarget, m *domain.Memory) (created, reinforced int) {
	var (
		res *service.CreateResult
		err error
	)
	switch wt.binding {
	case "canon":
		res, err = h.memories.CreateCanon(r.Context(), m)
	case "subject":
		m.Binding = domain.BindingAnchored
		m.AnchorID = wt.anchorID
		res, err = h.memories.Create(r.Context(), m)
	default: // agent-private
		res, err = h.memories.Create(r.Context(), m)
	}
	if err != nil {
		h.logger.Warn("document memory write failed", zap.String("binding", wt.binding), zap.Error(err))
		return 0, 0
	}
	if res != nil && res.Reinforced {
		return 0, 1
	}
	return 1, 0
}

// resolveAnchor looks up a subject anchor by external id, auto-creating one on
// first reference so a subject import doesn't require pre-registering the subject
// (mirrors MemoryHandler.resolveAnchor).
func (h *DocumentHandler) resolveAnchor(ctx context.Context, tenantID uuid.UUID, externalID string) (*uuid.UUID, error) {
	if h.anchors == nil {
		return nil, errors.New("anchors not configured")
	}
	if a, err := h.anchors.FindAnchorByExternalID(ctx, tenantID, externalID); err == nil {
		return &a.ID, nil
	}
	anchor := &domain.Entity{TenantID: tenantID, Name: externalID, ExternalID: externalID}
	if err := h.anchors.CreateAnchor(ctx, anchor, nil); err != nil {
		return nil, errors.New("failed to resolve or create subject anchor")
	}
	return &anchor.ID, nil
}

// memoryQuotaExceeded reports whether the org has already hit its monthly memory
// cap — only when managed-cloud billing is on. Mirrors EnforceMemoryQuota so a
// bulk document ingest can't bypass the per-write quota gate. Fails open on a
// lookup error rather than block a paying customer.
func (h *DocumentHandler) memoryQuotaExceeded(ctx context.Context, tenantID uuid.UUID) (bool, int64, int64) {
	if !h.billingEnabled || h.billing == nil {
		return false, 0, 0
	}
	b, err := h.billing.GetBilling(ctx, tenantID)
	if err != nil {
		return false, 0, 0
	}
	limits := domain.LimitsFor(b.Plan)
	if limits.MaxMemoriesPerMonth == domain.Unlimited {
		return false, 0, 0
	}
	usage, err := h.billing.CurrentUsage(ctx, tenantID)
	if err != nil {
		return false, 0, 0
	}
	if usage.MemoriesWritten >= limits.MaxMemoriesPerMonth {
		return true, limits.MaxMemoriesPerMonth, usage.MemoriesWritten
	}
	return false, 0, 0
}
