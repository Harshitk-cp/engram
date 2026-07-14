package service

import (
	"context"
	"testing"
	"time"

	"github.com/Harshitk-cp/engram/internal/domain"
	"github.com/Harshitk-cp/engram/internal/store"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// mockMemoryStore implements domain.MemoryStore for testing.
type mockMemoryStore struct {
	memories map[uuid.UUID]*domain.Memory
}

func newMockMemoryStore() *mockMemoryStore {
	return &mockMemoryStore{memories: make(map[uuid.UUID]*domain.Memory)}
}

func (m *mockMemoryStore) Create(ctx context.Context, mem *domain.Memory) error {
	mem.ID = uuid.New()
	now := time.Now()
	mem.CreatedAt = now
	mem.UpdatedAt = now
	m.memories[mem.ID] = mem
	return nil
}

func (m *mockMemoryStore) GetByID(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) (*domain.Memory, error) {
	mem, ok := m.memories[id]
	if !ok || mem.TenantID != tenantID {
		return nil, store.ErrNotFound
	}
	return mem, nil
}

func (m *mockMemoryStore) Delete(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) error {
	mem, ok := m.memories[id]
	if !ok || mem.TenantID != tenantID {
		return store.ErrNotFound
	}
	delete(m.memories, id)
	return nil
}

func (m *mockMemoryStore) RecallExhaustive(ctx context.Context, queryEmbedding []float32, agentID uuid.UUID, tenantID uuid.UUID, opts domain.RecallOpts) ([]domain.MemoryWithScore, error) {
	return nil, nil
}

func (m *mockMemoryStore) RecallHybrid(ctx context.Context, query string, queryEmbedding []float32, agentID uuid.UUID, tenantID uuid.UUID, opts domain.RecallOpts) ([]domain.MemoryWithScore, error) {
	return nil, nil
}

func (m *mockMemoryStore) Recall(ctx context.Context, emb []float32, agentID uuid.UUID, tenantID uuid.UUID, opts domain.RecallOpts) ([]domain.MemoryWithScore, error) {
	var results []domain.MemoryWithScore
	for _, mem := range m.memories {
		if mem.AgentID != agentID || mem.TenantID != tenantID {
			continue
		}
		if opts.MemoryType != nil && mem.Type != *opts.MemoryType {
			continue
		}
		if mem.Confidence < opts.MinConfidence {
			continue
		}
		results = append(results, domain.MemoryWithScore{
			Memory: *mem,
			Score:  0.85,
		})
		if len(results) >= opts.TopK {
			break
		}
	}
	return results, nil
}

func (m *mockMemoryStore) CountByAgentAndType(ctx context.Context, agentID uuid.UUID, memType domain.MemoryType) (int, error) {
	count := 0
	for _, mem := range m.memories {
		if mem.AgentID == agentID && mem.Type == memType {
			count++
		}
	}
	return count, nil
}

func (m *mockMemoryStore) ListOldestByAgentAndType(ctx context.Context, agentID uuid.UUID, memType domain.MemoryType, limit int) ([]domain.Memory, error) {
	var results []domain.Memory
	for _, mem := range m.memories {
		if mem.AgentID == agentID && mem.Type == memType {
			results = append(results, *mem)
			if len(results) >= limit {
				break
			}
		}
	}
	return results, nil
}

func (m *mockMemoryStore) DeleteExpired(ctx context.Context) (int64, error) {
	return 0, nil
}

func (m *mockMemoryStore) DeleteByRetention(ctx context.Context, agentID uuid.UUID, memType domain.MemoryType, retentionDays int) (int64, error) {
	return 0, nil
}

func (m *mockMemoryStore) FindSimilar(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, embedding []float32, threshold float32) ([]domain.MemoryWithScore, error) {
	return []domain.MemoryWithScore{}, nil
}

func (m *mockMemoryStore) GetRecentByType(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, memType domain.MemoryType, limit int) ([]domain.MemoryWithScore, error) {
	return []domain.MemoryWithScore{}, nil
}

func (m *mockMemoryStore) UpdateReinforcement(ctx context.Context, id uuid.UUID, confidence float32, reinforcementCount int) error {
	mem, ok := m.memories[id]
	if !ok {
		return store.ErrNotFound
	}
	mem.Confidence = confidence
	mem.ReinforcementCount = reinforcementCount
	return nil
}

func (m *mockMemoryStore) UpdateContent(ctx context.Context, id uuid.UUID, content string, embedding []float32) error {
	return nil
}

func (m *mockMemoryStore) RedactContent(ctx context.Context, id uuid.UUID, tombstone string) error {
	return nil
}

func (m *mockMemoryStore) UpdateConfidence(ctx context.Context, id uuid.UUID, confidence float32) error {
	mem, ok := m.memories[id]
	if !ok {
		return store.ErrNotFound
	}
	mem.Confidence = confidence
	return nil
}

func (m *mockMemoryStore) ApplyConfidenceDelta(ctx context.Context, id uuid.UUID, delta float32) error {
	mem, ok := m.memories[id]
	if !ok {
		return store.ErrNotFound
	}
	mem.Confidence = clampConf(mem.Confidence + delta)
	return nil
}

func (m *mockMemoryStore) ApplyCurrencyDelta(ctx context.Context, id uuid.UUID, delta float32) error {
	mem, ok := m.memories[id]
	if !ok {
		return store.ErrNotFound
	}
	mem.Currency = clampCurrency(mem.Currency + delta)
	return nil
}

// clampConf mirrors the store's ApplyConfidenceDelta clamp ([0, 0.99]) for mocks.
func clampConf(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 0.99 {
		return 0.99
	}
	return v
}

func clampCurrency(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (m *mockMemoryStore) ListDistinctAgentIDs(ctx context.Context) ([]uuid.UUID, error) {
	agentMap := make(map[uuid.UUID]bool)
	for _, mem := range m.memories {
		agentMap[mem.AgentID] = true
	}
	var agentIDs []uuid.UUID
	for id := range agentMap {
		agentIDs = append(agentIDs, id)
	}
	return agentIDs, nil
}

func (m *mockMemoryStore) GetByAgentForDecay(ctx context.Context, agentID uuid.UUID) ([]domain.Memory, error) {
	var results []domain.Memory
	for _, mem := range m.memories {
		if mem.AgentID == agentID {
			results = append(results, *mem)
		}
	}
	return results, nil
}

func (m *mockMemoryStore) Archive(ctx context.Context, id uuid.UUID) error {
	delete(m.memories, id)
	return nil
}

func (m *mockMemoryStore) Restore(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) error {
	if _, ok := m.memories[id]; !ok {
		return store.ErrNotFound
	}
	return nil
}

func (m *mockMemoryStore) GetByIDOnly(ctx context.Context, id uuid.UUID) (*domain.Memory, error) {
	mem, ok := m.memories[id]
	if !ok {
		return nil, store.ErrNotFound
	}
	return mem, nil
}

func (m *mockMemoryStore) ListQuarantined(ctx context.Context, agentID, tenantID uuid.UUID, limit, offset int) ([]domain.Memory, int, error) {
	var out []domain.Memory
	for _, mem := range m.memories {
		if mem.AgentID == agentID && mem.TenantID == tenantID && mem.Binding == domain.BindingQuarantine {
			out = append(out, *mem)
		}
	}
	return out, len(out), nil
}

func (m *mockMemoryStore) ReleaseQuarantine(ctx context.Context, id, tenantID uuid.UUID, newBinding domain.MemoryBinding) error {
	mem, ok := m.memories[id]
	if !ok || mem.Binding != domain.BindingQuarantine {
		return store.ErrNotFound
	}
	mem.Binding = newBinding
	mem.QuarantineReason = ""
	mem.QuarantinedAt = nil
	return nil
}

func (m *mockMemoryStore) IncrementAccessAndBoost(ctx context.Context, id uuid.UUID, boost float32) error {
	mem, ok := m.memories[id]
	if !ok {
		return store.ErrNotFound
	}
	mem.AccessCount++
	mem.Confidence += boost
	if mem.Confidence > 0.99 {
		mem.Confidence = 0.99
	}
	return nil
}

func (m *mockMemoryStore) GetByTier(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, tier domain.MemoryTier, limit int) ([]domain.Memory, error) {
	thresholds := domain.TierConfidenceThresholds[tier]
	var results []domain.Memory
	for _, mem := range m.memories {
		if mem.AgentID != agentID || mem.TenantID != tenantID {
			continue
		}
		if float64(mem.Confidence) > thresholds.Min && float64(mem.Confidence) <= thresholds.Max {
			results = append(results, *mem)
			if len(results) >= limit {
				break
			}
		}
	}
	return results, nil
}

func (m *mockMemoryStore) GetTierCounts(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID) (map[domain.MemoryTier]int, error) {
	counts := make(map[domain.MemoryTier]int)
	for _, mem := range m.memories {
		if mem.AgentID != agentID || mem.TenantID != tenantID {
			continue
		}
		tier := domain.ComputeTier(float64(mem.Confidence))
		counts[tier]++
	}
	return counts, nil
}

func (m *mockMemoryStore) SetNeedsReview(ctx context.Context, id uuid.UUID, needsReview bool) error {
	_, ok := m.memories[id]
	if !ok {
		return store.ErrNotFound
	}
	return nil
}

func (m *mockMemoryStore) ArchiveExpiredSessionMemories(ctx context.Context) (int64, error) {
	return 0, nil
}

func (m *mockMemoryStore) PromoteSessionToAnchor(ctx context.Context, id uuid.UUID) (bool, error) {
	return false, nil
}

func (m *mockMemoryStore) CountNeedsReview(ctx context.Context, agentID, tenantID uuid.UUID) (int, error) {
	return 0, nil
}

func (m *mockMemoryStore) GetNeedsReview(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, limit int) ([]domain.Memory, error) {
	return []domain.Memory{}, nil
}

// mockEmbeddingClient implements domain.EmbeddingClient for testing.
type mockEmbeddingClient struct{}

func (m *mockEmbeddingClient) Embed(ctx context.Context, text string) ([]float32, error) {
	return make([]float32, 1536), nil
}

// mockLLMClient implements domain.LLMClient for testing.
type mockLLMClient struct {
	classifyResult           domain.MemoryType
	extractResult            []domain.ExtractedMemory
	summarizeResult          string
	checkContradictionResult bool
}

func newMockLLMClient() *mockLLMClient {
	return &mockLLMClient{
		classifyResult: domain.MemoryTypePreference,
		extractResult: []domain.ExtractedMemory{
			{Type: domain.MemoryTypePreference, Content: "User prefers bullet points", Confidence: 0.9},
			{Type: domain.MemoryTypeConstraint, Content: "User only uses open source", Confidence: 0.95},
		},
		summarizeResult:          "User prefers bullet points and only uses open source tools",
		checkContradictionResult: false,
	}
}

func (m *mockLLMClient) Classify(ctx context.Context, content string) (domain.MemoryType, error) {
	return m.classifyResult, nil
}

func (m *mockLLMClient) Extract(ctx context.Context, conversation []domain.Message) ([]domain.ExtractedMemory, error) {
	return m.extractResult, nil
}

func (m *mockLLMClient) IngestConversation(ctx context.Context, messages []domain.Message) ([]domain.ExtractedConversationMemory, error) {
	return nil, nil
}

func (m *mockLLMClient) Summarize(ctx context.Context, memories []domain.Memory) (string, error) {
	return m.summarizeResult, nil
}

func (m *mockLLMClient) Answer(ctx context.Context, question string, memories []domain.Memory) (string, error) {
	return m.summarizeResult, nil
}

func (m *mockLLMClient) CheckContradiction(ctx context.Context, stmtA, stmtB string) (bool, error) {
	return m.checkContradictionResult, nil
}

func (m *mockLLMClient) CheckTension(ctx context.Context, stmtA, stmtB string) (*domain.TensionResult, error) {
	return &domain.TensionResult{
		Type:         domain.ContradictionNone,
		TensionScore: 0,
		Explanation:  "No tension detected",
	}, nil
}

func (m *mockLLMClient) ExtractEpisodeStructure(ctx context.Context, content string) (*domain.EpisodeExtraction, error) {
	return &domain.EpisodeExtraction{
		Entities:        []string{},
		Topics:          []string{},
		CausalLinks:     []domain.CausalLink{},
		ImportanceScore: 0.5,
	}, nil
}

func (m *mockLLMClient) ExtractProcedure(ctx context.Context, content string) (*domain.ProcedureExtraction, error) {
	return &domain.ProcedureExtraction{
		TriggerPattern:  "When user asks about X",
		TriggerKeywords: []string{"X"},
		ActionTemplate:  "Respond with Y",
		ActionType:      domain.ActionTypeResponseStyle,
	}, nil
}

func (m *mockLLMClient) DetectSchemaPattern(ctx context.Context, memories []domain.Memory) (*domain.SchemaExtraction, error) {
	if len(memories) < 3 {
		return nil, nil
	}
	return &domain.SchemaExtraction{
		SchemaType:         domain.SchemaTypeUserArchetype,
		Name:               "Mock Schema",
		Description:        "A mock schema for testing",
		Attributes:         map[string]any{"mock": true},
		ApplicableContexts: []string{"testing"},
		Confidence:         0.8,
	}, nil
}

func (m *mockLLMClient) DetectImplicitFeedback(ctx context.Context, memories []domain.Memory, conversation []domain.Message) ([]domain.ImplicitFeedback, error) {
	return nil, nil
}

func (m *mockLLMClient) ExtractEntities(ctx context.Context, content string) ([]domain.ExtractedEntity, error) {
	return []domain.ExtractedEntity{}, nil
}

func (m *mockLLMClient) DetectRelationships(ctx context.Context, memory *domain.Memory, similarMemories []domain.MemoryWithScore) ([]domain.DetectedRelationship, error) {
	return []domain.DetectedRelationship{}, nil
}

func testLogger() *zap.Logger {
	logger, _ := zap.NewDevelopment()
	return logger
}

func setupMemoryTest() (*MemoryService, *mockMemoryStore, uuid.UUID, uuid.UUID) {
	agentStore := newMockAgentStore()
	memStore := newMockMemoryStore()
	embClient := &mockEmbeddingClient{}
	llmClient := newMockLLMClient()
	svc := NewMemoryService(memStore, agentStore, embClient, llmClient, testLogger())

	tenantID := uuid.New()
	agent := &domain.Agent{
		TenantID:   tenantID,
		ExternalID: "bot-1",
		Name:       "Test Bot",
	}
	_ = agentStore.Create(context.Background(), agent)

	return svc, memStore, tenantID, agent.ID
}

func TestMemoryService_Create(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()
	ctx := context.Background()

	mem := &domain.Memory{
		AgentID:  agentID,
		TenantID: tenantID,
		Content:  "User prefers dark mode",
		Type:     domain.MemoryTypePreference,
	}

	_, err := svc.Create(ctx, mem)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mem.ID == uuid.Nil {
		t.Fatal("expected memory ID to be set")
	}
	// No provenance or confidence supplied → provenance defaults to "agent" and
	// confidence is derived from it (0.6), not the engine ceiling.
	if mem.Provenance != domain.ProvenanceAgent {
		t.Fatalf("expected provenance to default to agent, got %q", mem.Provenance)
	}
	if want := domain.ProvenanceAgent.InitialConfidence(); mem.Confidence != want {
		t.Fatalf("expected provenance-derived confidence %v, got %f", want, mem.Confidence)
	}
	if len(mem.Embedding) != 1536 {
		t.Fatalf("expected embedding of length 1536, got %d", len(mem.Embedding))
	}
}

func TestMemoryService_Create_LLMClassification(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()
	ctx := context.Background()

	mem := &domain.Memory{
		AgentID:  agentID,
		TenantID: tenantID,
		Content:  "User prefers dark mode",
		// Type intentionally left empty — LLM should classify
	}

	_, err := svc.Create(ctx, mem)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mem.Type != domain.MemoryTypePreference {
		t.Fatalf("expected LLM-classified type 'preference', got %s", mem.Type)
	}
}

func TestMemoryService_Create_DefaultType_NoLLM(t *testing.T) {
	agentStore := newMockAgentStore()
	memStore := newMockMemoryStore()
	svc := NewMemoryService(memStore, agentStore, nil, nil, testLogger())

	tenantID := uuid.New()
	agent := &domain.Agent{TenantID: tenantID, ExternalID: "bot-1", Name: "Bot"}
	_ = agentStore.Create(context.Background(), agent)

	mem := &domain.Memory{
		AgentID:  agent.ID,
		TenantID: tenantID,
		Content:  "Some fact",
	}

	_, err := svc.Create(context.Background(), mem)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if mem.Type != domain.MemoryTypeFact {
		t.Fatalf("expected default type 'fact' without LLM, got %s", mem.Type)
	}
}

// fixedSettings is a TenantSettingsStore that always returns the same settings.
type fixedSettings struct{ s domain.EngineSettings }

func (f fixedSettings) Get(ctx context.Context, tenantID uuid.UUID) (domain.EngineSettings, error) {
	return f.s, nil
}
func (f fixedSettings) Upsert(ctx context.Context, tenantID uuid.UUID, s domain.EngineSettings) error {
	return nil
}

func TestProvenanceFirewall_QuarantineReleaseReject(t *testing.T) {
	ctx := context.Background()
	tenantID := uuid.New()
	agentStore := newMockAgentStore()
	memStore := newMockMemoryStore()
	agent := &domain.Agent{TenantID: tenantID, ExternalID: "bot-1", Name: "Bot"}
	_ = agentStore.Create(ctx, agent)

	svc := NewMemoryService(memStore, agentStore, nil, nil, testLogger())
	fw := domain.DefaultEngineSettings()
	fw.FirewallEnabled = true
	fw.QuarantineProvenances = []string{"inferred"}
	svc.SetSettingsStore(fixedSettings{s: fw})

	// 1. A trusted (user) write is admitted normally.
	trusted := &domain.Memory{AgentID: agent.ID, TenantID: tenantID, Content: "user said X", Provenance: domain.ProvenanceUser}
	res, err := svc.Create(ctx, trusted)
	if err != nil {
		t.Fatalf("trusted create: %v", err)
	}
	if res.Quarantined {
		t.Fatal("trusted write should not be quarantined")
	}

	// 2. An untrusted (inferred) write is held by the firewall.
	untrusted := &domain.Memory{AgentID: agent.ID, TenantID: tenantID, Content: "model guessed Y", Provenance: domain.ProvenanceInferred}
	res, err = svc.Create(ctx, untrusted)
	if err != nil {
		t.Fatalf("untrusted create: %v", err)
	}
	if !res.Quarantined {
		t.Fatal("inferred write should be quarantined by policy")
	}
	if untrusted.Binding != domain.BindingQuarantine {
		t.Fatalf("binding = %q, want quarantine", untrusted.Binding)
	}

	// 3. The explicit flag quarantines even a trusted provenance.
	flagged := &domain.Memory{AgentID: agent.ID, TenantID: tenantID, Content: "scraped Z", Provenance: domain.ProvenanceUser, Quarantine: true}
	res, _ = svc.Create(ctx, flagged)
	if !res.Quarantined {
		t.Fatal("explicit quarantine flag must hold the write")
	}

	// Review queue has the two quarantined writes.
	items, total, err := svc.ListQuarantine(ctx, agent.ID, tenantID, 50, 0)
	if err != nil {
		t.Fatalf("list quarantine: %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("quarantine queue = %d, want 2", total)
	}

	// 4. Release one → it leaves the queue with a real binding.
	if _, err := svc.ReleaseQuarantine(ctx, untrusted.ID, tenantID, "reviewed"); err != nil {
		t.Fatalf("release: %v", err)
	}
	if _, total, _ := svc.ListQuarantine(ctx, agent.ID, tenantID, 50, 0); total != 1 {
		t.Fatalf("after release queue = %d, want 1", total)
	}

	// 5. Reject the other → deleted from the queue.
	if err := svc.RejectQuarantine(ctx, flagged.ID, tenantID, "spam"); err != nil {
		t.Fatalf("reject: %v", err)
	}
	if _, total, _ := svc.ListQuarantine(ctx, agent.ID, tenantID, 50, 0); total != 0 {
		t.Fatalf("after reject queue = %d, want 0", total)
	}

	// Releasing a non-quarantined memory is rejected.
	if _, err := svc.ReleaseQuarantine(ctx, trusted.ID, tenantID, ""); err != ErrNotQuarantined {
		t.Fatalf("release of active memory: got %v, want ErrNotQuarantined", err)
	}
}

func TestMemoryService_Create_EmptyContent(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()

	mem := &domain.Memory{AgentID: agentID, TenantID: tenantID}
	_, err := svc.Create(context.Background(), mem)
	if err != ErrMemoryContentEmpty {
		t.Fatalf("expected ErrMemoryContentEmpty, got %v", err)
	}
}

func TestMemoryService_Create_NoAgentID(t *testing.T) {
	svc, _, tenantID, _ := setupMemoryTest()

	mem := &domain.Memory{TenantID: tenantID, Content: "something"}
	_, err := svc.Create(context.Background(), mem)
	if err != ErrMemoryAgentIDMissing {
		t.Fatalf("expected ErrMemoryAgentIDMissing, got %v", err)
	}
}

func TestMemoryService_Create_InvalidType(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()

	mem := &domain.Memory{AgentID: agentID, TenantID: tenantID, Content: "something", Type: "invalid"}
	_, err := svc.Create(context.Background(), mem)
	if err != ErrInvalidMemoryType {
		t.Fatalf("expected ErrInvalidMemoryType, got %v", err)
	}
}

func TestMemoryService_Create_AgentNotFound(t *testing.T) {
	svc, _, tenantID, _ := setupMemoryTest()

	mem := &domain.Memory{AgentID: uuid.New(), TenantID: tenantID, Content: "something"}
	_, err := svc.Create(context.Background(), mem)
	if err != ErrAgentNotFound {
		t.Fatalf("expected ErrAgentNotFound, got %v", err)
	}
}

func TestMemoryService_GetByID(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()
	ctx := context.Background()

	mem := &domain.Memory{AgentID: agentID, TenantID: tenantID, Content: "Test memory", Type: domain.MemoryTypeFact}
	_, _ = svc.Create(ctx, mem)

	found, err := svc.GetByID(ctx, mem.ID, tenantID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if found.Content != "Test memory" {
		t.Fatalf("expected content 'Test memory', got %s", found.Content)
	}
}

func TestMemoryService_GetByID_NotFound(t *testing.T) {
	svc, _, tenantID, _ := setupMemoryTest()

	_, err := svc.GetByID(context.Background(), uuid.New(), tenantID)
	if err != ErrMemoryNotFound {
		t.Fatalf("expected ErrMemoryNotFound, got %v", err)
	}
}

func TestMemoryService_Delete(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()
	ctx := context.Background()

	mem := &domain.Memory{AgentID: agentID, TenantID: tenantID, Content: "To be deleted", Type: domain.MemoryTypeFact}
	_, _ = svc.Create(ctx, mem)

	if err := svc.Delete(ctx, mem.ID, tenantID); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err := svc.GetByID(ctx, mem.ID, tenantID)
	if err != ErrMemoryNotFound {
		t.Fatalf("expected ErrMemoryNotFound after delete, got %v", err)
	}
}

func TestMemoryService_Delete_NotFound(t *testing.T) {
	svc, _, tenantID, _ := setupMemoryTest()

	err := svc.Delete(context.Background(), uuid.New(), tenantID)
	if err != ErrMemoryNotFound {
		t.Fatalf("expected ErrMemoryNotFound, got %v", err)
	}
}

func TestMemoryService_Recall(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()
	ctx := context.Background()

	for _, content := range []string{"Likes dark mode", "Prefers Python", "Works at Acme"} {
		mem := &domain.Memory{AgentID: agentID, TenantID: tenantID, Content: content, Type: domain.MemoryTypePreference}
		_, _ = svc.Create(ctx, mem)
	}

	results, err := svc.Recall(ctx, "what does the user prefer?", agentID, tenantID, domain.RecallOpts{TopK: 10})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	if results[0].Score == 0 {
		t.Fatal("expected non-zero score")
	}
}

func TestMemoryService_Recall_WithTypeFilter(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()
	ctx := context.Background()

	pref := &domain.Memory{AgentID: agentID, TenantID: tenantID, Content: "Likes dark mode", Type: domain.MemoryTypePreference}
	fact := &domain.Memory{AgentID: agentID, TenantID: tenantID, Content: "Works at Acme", Type: domain.MemoryTypeFact}
	_, _ = svc.Create(ctx, pref)
	_, _ = svc.Create(ctx, fact)

	mt := domain.MemoryTypePreference
	results, err := svc.Recall(ctx, "query", agentID, tenantID, domain.RecallOpts{TopK: 10, MemoryType: &mt})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 preference result, got %d", len(results))
	}
}

func TestMemoryService_Recall_EmptyQuery(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()

	_, err := svc.Recall(context.Background(), "", agentID, tenantID, domain.RecallOpts{TopK: 10})
	if err != ErrRecallQueryEmpty {
		t.Fatalf("expected ErrRecallQueryEmpty, got %v", err)
	}
}

func TestMemoryService_Recall_TopK(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		mem := &domain.Memory{AgentID: agentID, TenantID: tenantID, Content: "memory", Type: domain.MemoryTypeFact}
		_, _ = svc.Create(ctx, mem)
	}

	results, err := svc.Recall(ctx, "query", agentID, tenantID, domain.RecallOpts{TopK: 2})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results with top_k=2, got %d", len(results))
	}
}

func TestMemoryService_Extract(t *testing.T) {
	svc, _, tenantID, agentID := setupMemoryTest()
	ctx := context.Background()

	conversation := []domain.Message{
		{Role: "user", Content: "I always want bullet points"},
		{Role: "assistant", Content: "Got it."},
		{Role: "user", Content: "Never suggest paid tools."},
	}

	results, err := svc.Extract(ctx, agentID, tenantID, conversation, false)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 extracted, got %d", len(results))
	}
	if results[0].Stored {
		t.Fatal("expected stored=false when auto_store=false")
	}
}

func TestMemoryService_Extract_AutoStore(t *testing.T) {
	svc, memStore, tenantID, agentID := setupMemoryTest()
	ctx := context.Background()

	conversation := []domain.Message{
		{Role: "user", Content: "I prefer dark mode"},
	}

	results, err := svc.Extract(ctx, agentID, tenantID, conversation, true)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	for _, r := range results {
		if !r.Stored {
			t.Fatal("expected stored=true when auto_store=true")
		}
		if r.ID == uuid.Nil {
			t.Fatal("expected ID to be set for stored memory")
		}
	}
	if len(memStore.memories) != 2 {
		t.Fatalf("expected 2 memories in store, got %d", len(memStore.memories))
	}
}

func TestMemoryService_Summarize(t *testing.T) {
	svc, _, _, _ := setupMemoryTest()
	ctx := context.Background()

	memories := []domain.Memory{
		{Content: "User prefers dark mode", Type: domain.MemoryTypePreference},
		{Content: "User only uses open source", Type: domain.MemoryTypeConstraint},
	}

	summary, err := svc.Summarize(ctx, memories)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if summary == "" {
		t.Fatal("expected non-empty summary")
	}
}

func (m *mockMemoryStore) ListByAgentFiltered(ctx context.Context, agentID, tenantID uuid.UUID, f domain.MemoryFilter, limit, offset int) ([]domain.Memory, int, error) {
	return nil, 0, nil
}

func (m *mockMemoryStore) BeliefsAsOf(ctx context.Context, agentID, tenantID uuid.UUID, at time.Time, limit int) ([]domain.BeliefAtTime, int, error) {
	return nil, 0, nil
}
