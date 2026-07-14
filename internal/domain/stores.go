package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type TenantStore interface {
	Create(ctx context.Context, t *Tenant) error
	GetByID(ctx context.Context, id uuid.UUID) (*Tenant, error)
}

type APIKeyStore interface {
	// Create persists a new key. k.KeyHash must already be set.
	Create(ctx context.Context, k *APIKey) error
	// GetAuthByHash performs a single JOIN query and returns auth context for the given hash.
	// Returns ErrNotFound if the key doesn't exist, is revoked, or is expired.
	GetAuthByHash(ctx context.Context, hash string) (*APIKeyAuth, error)
	// ListByTenantID returns all non-revoked keys for a tenant (prefix + metadata only).
	ListByTenantID(ctx context.Context, tenantID uuid.UUID) ([]APIKey, error)
	// Revoke sets revoked_at immediately, invalidating the key on the next request.
	Revoke(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) error
	// UpdateLastUsed is called asynchronously on every authenticated request.
	UpdateLastUsed(ctx context.Context, id uuid.UUID) error
}

type AgentStore interface {
	Create(ctx context.Context, a *Agent) error
	GetByID(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) (*Agent, error)
	GetByExternalID(ctx context.Context, externalID string, tenantID uuid.UUID) (*Agent, error)
	ListByTenantID(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]Agent, error)
	CountByTenant(ctx context.Context, tenantID uuid.UUID) (int, error)
	Delete(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) error
}

type ScoringMode string

const (
	ScoringSimple   ScoringMode = "simple"
	ScoringWeighted ScoringMode = "weighted"
)

type RecallMode string

const (
	RecallModeSimilarity RecallMode = "similarity"
	RecallModeExhaustive RecallMode = "exhaustive"
	RecallModeHybrid     RecallMode = "hybrid"
)

type RecallOpts struct {
	TopK          int
	MemoryType    *MemoryType
	MinConfidence float32
	Scoring       ScoringMode
	Explain       bool
	IncludeTiers  []MemoryTier
	RecencyBoost  float32
	EventDateFrom *time.Time
	EventDateTo   *time.Time
	Mode          RecallMode
	MinSimilarity float32
	MaxResults    int
	AnchorID      *uuid.UUID
	SessionID     *uuid.UUID
	Binding       *MemoryBinding
}

type MemoryWithScore struct {
	Memory
	Score float32 `json:"score"`
}

// BeliefAtTime is a memory with its confidence reconstructed as of a past instant
// (transaction-time reconstruction for the bitemporal "time machine").
type BeliefAtTime struct {
	ID         uuid.UUID  `json:"id"`
	Content    string     `json:"content"`
	Type       string     `json:"type"`
	Confidence float32    `json:"confidence"`
	Tier       MemoryTier `json:"tier,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// MemoryFilter holds optional filters for listing an agent's memories. Empty
// fields are ignored. Future filters add fields here without changing signatures.
type MemoryFilter struct {
	Tier       string // hot | warm | cold | archive | ""
	Type       string // a memory_type or ""
	Provenance string // user | agent | tool | derived | inferred | ""
	Binding    string // private | anchored | session | canon | ""
}

type MemoryStore interface {
	Create(ctx context.Context, m *Memory) error
	GetByID(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) (*Memory, error)
	Delete(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) error
	Recall(ctx context.Context, embedding []float32, agentID uuid.UUID, tenantID uuid.UUID, opts RecallOpts) ([]MemoryWithScore, error)
	RecallExhaustive(ctx context.Context, queryEmbedding []float32, agentID uuid.UUID, tenantID uuid.UUID, opts RecallOpts) ([]MemoryWithScore, error)
	RecallHybrid(ctx context.Context, query string, queryEmbedding []float32, agentID uuid.UUID, tenantID uuid.UUID, opts RecallOpts) ([]MemoryWithScore, error)
	CountByAgentAndType(ctx context.Context, agentID uuid.UUID, memType MemoryType) (int, error)
	ListOldestByAgentAndType(ctx context.Context, agentID uuid.UUID, memType MemoryType, limit int) ([]Memory, error)
	DeleteExpired(ctx context.Context) (int64, error)
	DeleteByRetention(ctx context.Context, agentID uuid.UUID, memType MemoryType, retentionDays int) (int64, error)
	// Belief system methods
	FindSimilar(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, embedding []float32, threshold float32) ([]MemoryWithScore, error)
	GetRecentByType(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, memType MemoryType, limit int) ([]MemoryWithScore, error)
	UpdateReinforcement(ctx context.Context, id uuid.UUID, confidence float32, reinforcementCount int) error
	UpdateConfidence(ctx context.Context, id uuid.UUID, confidence float32) error
	// ApplyConfidenceDelta atomically adjusts confidence (evidence) by delta
	// (clamped to [0,1]). Only genuine evidence events use this; decay does not.
	ApplyConfidenceDelta(ctx context.Context, id uuid.UUID, delta float32) error
	// ApplyCurrencyDelta atomically adjusts the currency (freshness) axis by
	// delta (clamped to [0,1]). Decay moves currency, never confidence, so the
	// evidence axis stays invariant to elapsed time.
	ApplyCurrencyDelta(ctx context.Context, id uuid.UUID, delta float32) error
	// Admin correction methods
	UpdateContent(ctx context.Context, id uuid.UUID, content string, embedding []float32) error
	RedactContent(ctx context.Context, id uuid.UUID, tombstone string) error
	CountNeedsReview(ctx context.Context, agentID, tenantID uuid.UUID) (int, error)
	ListByAgentFiltered(ctx context.Context, agentID, tenantID uuid.UUID, f MemoryFilter, limit, offset int) ([]Memory, int, error)
	BeliefsAsOf(ctx context.Context, agentID, tenantID uuid.UUID, at time.Time, limit int) ([]BeliefAtTime, int, error)
	// Decay methods
	ListDistinctAgentIDs(ctx context.Context) ([]uuid.UUID, error)
	GetByAgentForDecay(ctx context.Context, agentID uuid.UUID) ([]Memory, error)
	Archive(ctx context.Context, id uuid.UUID) error
	Restore(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) error
	// Provenance Firewall
	ListQuarantined(ctx context.Context, agentID, tenantID uuid.UUID, limit, offset int) ([]Memory, int, error)
	ReleaseQuarantine(ctx context.Context, id, tenantID uuid.UUID, newBinding MemoryBinding) error
	GetByIDOnly(ctx context.Context, id uuid.UUID) (*Memory, error)
	IncrementAccessAndBoost(ctx context.Context, id uuid.UUID, boost float32) error
	// Tier methods
	GetByTier(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, tier MemoryTier, limit int) ([]Memory, error)
	GetTierCounts(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID) (map[MemoryTier]int, error)
	// Review flag
	SetNeedsReview(ctx context.Context, id uuid.UUID, needsReview bool) error
	GetNeedsReview(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, limit int) ([]Memory, error)
	// Binding lifecycle
	ArchiveExpiredSessionMemories(ctx context.Context) (int64, error)
	PromoteSessionToAnchor(ctx context.Context, id uuid.UUID) (bool, error)
}

type BeliefContradiction struct {
	ID               uuid.UUID
	BeliefID         uuid.UUID
	ContradictedByID uuid.UUID
	DetectedAt       any
}

type ContradictionType string

const (
	ContradictionNone       ContradictionType = "none"
	ContradictionHard       ContradictionType = "hard"
	ContradictionSoft       ContradictionType = "soft"
	ContradictionContextual ContradictionType = "contextual"
	ContradictionTemporal   ContradictionType = "temporal"
)

func ValidContradictionType(c string) bool {
	switch ContradictionType(c) {
	case ContradictionNone, ContradictionHard, ContradictionSoft, ContradictionContextual, ContradictionTemporal:
		return true
	}
	return false
}

type TensionResult struct {
	Type         ContradictionType `json:"type"`
	TensionScore float32           `json:"tension_score"`
	Explanation  string            `json:"explanation"`
}

// ContradictionPair is a detected conflict between two beliefs, with the content
// of each side for display.
type ContradictionPair struct {
	BeliefID         uuid.UUID `json:"belief_id"`
	BeliefContent    string    `json:"belief_content"`
	BeliefConfidence float32   `json:"belief_confidence"`
	OtherID          uuid.UUID `json:"other_id"`
	OtherContent     string    `json:"other_content"`
	OtherConfidence  float32   `json:"other_confidence"`
	DetectedAt       time.Time `json:"detected_at"`
}

type ContradictionStore interface {
	Create(ctx context.Context, beliefID, contradictedByID uuid.UUID) error
	GetByBeliefID(ctx context.Context, beliefID uuid.UUID) ([]BeliefContradiction, error)
	GetByContradictedByID(ctx context.Context, contradictedByID uuid.UUID) ([]BeliefContradiction, error)
	CountByAgent(ctx context.Context, agentID, tenantID uuid.UUID) (int, error)
	ListByAgent(ctx context.Context, agentID, tenantID uuid.UUID, limit int) ([]ContradictionPair, error)
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ExtractedMemory struct {
	Type         MemoryType   `json:"type"`
	Content      string       `json:"content"`
	Confidence   float32      `json:"confidence"`
	EvidenceType EvidenceType `json:"evidence_type,omitempty"`
}

// EpisodeExtraction represents structured information extracted from an episode.
type EpisodeExtraction struct {
	Entities           []string     `json:"entities"`
	Topics             []string     `json:"topics"`
	CausalLinks        []CausalLink `json:"causal_links"`
	EmotionalValence   *float32     `json:"emotional_valence"`
	EmotionalIntensity *float32     `json:"emotional_intensity"`
	ImportanceScore    float32      `json:"importance_score"`
}

type EmbeddingClient interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

type LLMClient interface {
	Classify(ctx context.Context, content string) (MemoryType, error)
	Extract(ctx context.Context, conversation []Message) ([]ExtractedMemory, error)
	IngestConversation(ctx context.Context, messages []Message) ([]ExtractedConversationMemory, error)
	Summarize(ctx context.Context, memories []Memory) (string, error)
	Answer(ctx context.Context, question string, memories []Memory) (string, error)
	CheckContradiction(ctx context.Context, stmtA, stmtB string) (bool, error)
	CheckTension(ctx context.Context, stmtA, stmtB string) (*TensionResult, error)
	ExtractEpisodeStructure(ctx context.Context, content string) (*EpisodeExtraction, error)
	ExtractProcedure(ctx context.Context, content string) (*ProcedureExtraction, error)
	DetectSchemaPattern(ctx context.Context, memories []Memory) (*SchemaExtraction, error)
	DetectImplicitFeedback(ctx context.Context, memories []Memory, conversation []Message) ([]ImplicitFeedback, error)
	ExtractEntities(ctx context.Context, content string) ([]ExtractedEntity, error)
	DetectRelationships(ctx context.Context, memory *Memory, similarMemories []MemoryWithScore) ([]DetectedRelationship, error)
}

type PolicyStore interface {
	Upsert(ctx context.Context, p *Policy) error
	GetByAgentID(ctx context.Context, agentID uuid.UUID) ([]Policy, error)
	GetByAgentIDAndType(ctx context.Context, agentID uuid.UUID, memType MemoryType) (*Policy, error)
}

type FeedbackStore interface {
	Create(ctx context.Context, f *Feedback) error
	GetByAgentID(ctx context.Context, agentID uuid.UUID) ([]Feedback, error)
	GetByMemoryID(ctx context.Context, memoryID uuid.UUID) ([]Feedback, error)
	GetAggregatesByAgentID(ctx context.Context, agentID uuid.UUID) ([]FeedbackAggregate, error)
	CountByAgentID(ctx context.Context, agentID uuid.UUID) (int, error)
	ListDistinctAgentIDs(ctx context.Context) ([]uuid.UUID, error)
}

type FeedbackAggregate struct {
	AgentID    uuid.UUID
	MemoryType MemoryType
	SignalType FeedbackType
	Count      int
}

// EpisodeStore handles storage and retrieval of episodic memories.
type EpisodeStore interface {
	// Core CRUD
	Create(ctx context.Context, e *Episode) error
	GetByID(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) (*Episode, error)

	// Retrieval
	GetByConversationID(ctx context.Context, conversationID uuid.UUID, tenantID uuid.UUID) ([]Episode, error)
	GetByTimeRange(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, start, end time.Time) ([]Episode, error)
	GetByImportance(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, minImportance float32, limit int) ([]Episode, error)
	FindSimilar(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, embedding []float32, threshold float32, limit int) ([]EpisodeWithScore, error)

	// Consolidation
	GetUnconsolidated(ctx context.Context, agentID uuid.UUID, limit int) ([]Episode, error)
	GetByConsolidationStatus(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, status ConsolidationStatus, limit int) ([]Episode, error)
	UpdateConsolidationStatus(ctx context.Context, id uuid.UUID, status ConsolidationStatus) error
	LinkDerivedMemory(ctx context.Context, episodeID uuid.UUID, memoryID uuid.UUID, memoryType string) error

	// Decay
	ApplyDecay(ctx context.Context, agentID uuid.UUID) (int64, error)
	GetWeakMemories(ctx context.Context, agentID uuid.UUID, threshold float32) ([]Episode, error)
	Archive(ctx context.Context, id uuid.UUID) error
	UpdateStrength(ctx context.Context, id uuid.UUID, strength float32) error

	// Access tracking
	RecordAccess(ctx context.Context, id uuid.UUID) error

	// Outcome
	UpdateOutcome(ctx context.Context, id uuid.UUID, tenantID uuid.UUID, outcome OutcomeType, description string) error

	// Associations
	CreateAssociation(ctx context.Context, a *EpisodeAssociation) error
	GetAssociations(ctx context.Context, episodeID uuid.UUID) ([]EpisodeAssociation, error)

	// For decay operations
	GetByAgentForDecay(ctx context.Context, agentID uuid.UUID) ([]Episode, error)
}

// ProcedureStore handles storage and retrieval of procedural memories (skills & patterns).
type ProcedureStore interface {
	// Core CRUD
	Create(ctx context.Context, p *Procedure) error
	GetByID(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) (*Procedure, error)
	GetByAgent(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID) ([]Procedure, error)

	// Similarity search
	FindByTriggerSimilarity(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, embedding []float32, threshold float32, limit int) ([]ProcedureWithScore, error)

	// Effectiveness tracking
	RecordUse(ctx context.Context, id uuid.UUID, success bool) error
	Reinforce(ctx context.Context, id uuid.UUID, episodeID uuid.UUID, confidenceBoost float32) error

	// Decay and archival
	UpdateConfidence(ctx context.Context, id uuid.UUID, confidence float32) error
	Archive(ctx context.Context, id uuid.UUID) error
	GetByAgentForDecay(ctx context.Context, agentID uuid.UUID) ([]Procedure, error)

	// Versioning
	CreateNewVersion(ctx context.Context, p *Procedure) error
}

// SchemaStore handles storage and retrieval of schemas (mental models).
type SchemaStore interface {
	// Core CRUD
	Create(ctx context.Context, s *Schema) error
	GetByID(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) (*Schema, error)
	GetByAgent(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID) ([]Schema, error)
	GetByName(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, schemaType SchemaType, name string) (*Schema, error)
	Delete(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) error

	// Similarity search
	FindSimilar(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID, embedding []float32, threshold float32, limit int) ([]SchemaWithScore, error)

	// Evidence tracking
	AddEvidence(ctx context.Context, id uuid.UUID, memoryID *uuid.UUID, episodeID *uuid.UUID) error
	RemoveEvidence(ctx context.Context, id uuid.UUID, memoryID *uuid.UUID, episodeID *uuid.UUID) error

	// Confidence and validation
	UpdateConfidence(ctx context.Context, id uuid.UUID, confidence float32) error
	IncrementContradiction(ctx context.Context, id uuid.UUID) error
	UpdateValidation(ctx context.Context, id uuid.UUID) error

	// Updates
	Update(ctx context.Context, s *Schema) error
}

// WorkingMemoryStore handles storage of working memory sessions and activations.
type WorkingMemoryStore interface {
	// Session management
	CreateSession(ctx context.Context, s *WorkingMemorySession) error
	GetSession(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID) (*WorkingMemorySession, error)
	GetSessionByID(ctx context.Context, id uuid.UUID, tenantID uuid.UUID) (*WorkingMemorySession, error)
	UpdateSession(ctx context.Context, s *WorkingMemorySession) error
	DeleteSession(ctx context.Context, agentID uuid.UUID, tenantID uuid.UUID) error
	UpdateLastActivity(ctx context.Context, sessionID uuid.UUID) error

	// Memory activations
	CreateActivation(ctx context.Context, a *WorkingMemoryActivation) error
	GetActivations(ctx context.Context, sessionID uuid.UUID) ([]WorkingMemoryActivation, error)
	ClearActivations(ctx context.Context, sessionID uuid.UUID) error
	DeleteActivation(ctx context.Context, sessionID uuid.UUID, memoryType ActivatedMemoryType, memoryID uuid.UUID) error

	// Schema activations
	CreateSchemaActivation(ctx context.Context, a *SchemaActivation) error
	GetSchemaActivations(ctx context.Context, sessionID uuid.UUID) ([]SchemaActivation, error)
	ClearSchemaActivations(ctx context.Context, sessionID uuid.UUID) error

	// Session expiration
	DeleteExpiredSessions(ctx context.Context) (int64, error)
}

// MemoryAssociationStore handles cross-memory associations for spreading activation.
type MemoryAssociationStore interface {
	Create(ctx context.Context, a *MemoryAssociation) error
	GetBySource(ctx context.Context, tenantID uuid.UUID, sourceType ActivatedMemoryType, sourceID uuid.UUID) ([]MemoryAssociation, error)
	GetByTarget(ctx context.Context, tenantID uuid.UUID, targetType ActivatedMemoryType, targetID uuid.UUID) ([]MemoryAssociation, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStrength(ctx context.Context, id uuid.UUID, strength float32) error
}

// MutationLogStore handles logging of all memory mutations for explainability.
type MutationLogStore interface {
	Create(ctx context.Context, m *MutationLog) error
	GetByMemoryID(ctx context.Context, memoryID uuid.UUID, tenantID uuid.UUID, limit int) ([]MutationLog, error)
	GetByAgentID(ctx context.Context, agentID uuid.UUID, since time.Time, limit int) ([]MutationLog, error)
	CalibrationSamples(ctx context.Context, tenantID uuid.UUID, agentID *uuid.UUID) ([]CalibrationSample, error)
}

// EpisodeMemoryUsageStore tracks which memories were used per episode.
type EpisodeMemoryUsageStore interface {
	Create(ctx context.Context, u *EpisodeMemoryUsage) error
	GetByEpisodeID(ctx context.Context, episodeID uuid.UUID) ([]EpisodeMemoryUsage, error)
	GetByMemoryID(ctx context.Context, memoryID uuid.UUID) ([]EpisodeMemoryUsage, error)
}

// LearningStatsStore handles aggregated learning statistics.
type LearningStatsStore interface {
	Upsert(ctx context.Context, s *LearningStats) error
	GetByAgentID(ctx context.Context, agentID uuid.UUID, limit int) ([]LearningStats, error)
	GetLatest(ctx context.Context, agentID uuid.UUID) (*LearningStats, error)
}
