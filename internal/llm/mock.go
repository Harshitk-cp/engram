package llm

import (
	"context"

	"github.com/Harshitk-cp/engram/internal/domain"
)

// MockClient is a configurable LLM client for testing.
// Set the response fields to control what each method returns.
type MockClient struct {
	ClassifyResponse                domain.MemoryType
	ClassifyError                   error
	ExtractResponse                 []domain.ExtractedMemory
	ExtractError                    error
	SummarizeResponse               string
	SummarizeError                  error
	CheckContradictionResponse      bool
	CheckContradictionError         error
	CheckTensionResponse            *domain.TensionResult
	CheckTensionError               error
	ExtractEpisodeStructureResponse *domain.EpisodeExtraction
	ExtractEpisodeStructureError    error
	ExtractProcedureResponse        *domain.ProcedureExtraction
	ExtractProcedureError           error
	DetectSchemaPatternResponse     *domain.SchemaExtraction
	DetectSchemaPatternError        error
	DetectImplicitFeedbackResponse  []domain.ImplicitFeedback
	DetectImplicitFeedbackError     error
	ExtractEntitiesResponse         []domain.ExtractedEntity
	ExtractEntitiesError            error
	DetectRelationshipsResponse     []domain.DetectedRelationship
	DetectRelationshipsError        error
	IngestConversationResponse      []domain.ExtractedConversationMemory
	IngestConversationError         error
	AnswerResponse                  string
	AnswerError                     error

	// Call tracking for assertions
	ClassifyCalls                []string
	ExtractCalls                 [][]domain.Message
	SummarizeCalls               [][]domain.Memory
	CheckContradictionCalls      []struct{ A, B string }
	CheckTensionCalls            []struct{ A, B string }
	ExtractEpisodeStructureCalls []string
	ExtractProcedureCalls        []string
	DetectSchemaPatternCalls     [][]domain.Memory
	DetectImplicitFeedbackCalls  []struct {
		Memories     []domain.Memory
		Conversation []domain.Message
	}
	ExtractEntitiesCalls     []string
	DetectRelationshipsCalls []struct {
		Memory  *domain.Memory
		Similar []domain.MemoryWithScore
	}
	IngestConversationCalls [][]domain.Message
}

func NewMockClient() *MockClient {
	return &MockClient{
		ClassifyResponse:  domain.MemoryTypeFact,
		SummarizeResponse: "Mock summary",
		AnswerResponse:    "Mock answer",
		ExtractResponse:   []domain.ExtractedMemory{},
		CheckTensionResponse: &domain.TensionResult{
			Type:         domain.ContradictionNone,
			TensionScore: 0,
			Explanation:  "No tension detected",
		},
		ExtractEpisodeStructureResponse: &domain.EpisodeExtraction{
			Entities:        []string{},
			Topics:          []string{},
			CausalLinks:     []domain.CausalLink{},
			ImportanceScore: 0.5,
		},
		ExtractProcedureResponse: &domain.ProcedureExtraction{
			TriggerPattern:  "When user asks about X",
			TriggerKeywords: []string{"X"},
			ActionTemplate:  "Respond with Y",
			ActionType:      domain.ActionTypeResponseStyle,
		},
		DetectSchemaPatternResponse: &domain.SchemaExtraction{
			SchemaType:         domain.SchemaTypeUserArchetype,
			Name:               "Mock Schema",
			Description:        "A mock schema for testing",
			Attributes:         map[string]any{"mock": true},
			ApplicableContexts: []string{"testing"},
			Confidence:         0.8,
		},
	}
}

func (c *MockClient) Classify(ctx context.Context, content string) (domain.MemoryType, error) {
	c.ClassifyCalls = append(c.ClassifyCalls, content)
	if c.ClassifyError != nil {
		return "", c.ClassifyError
	}
	return c.ClassifyResponse, nil
}

func (c *MockClient) Extract(ctx context.Context, conversation []domain.Message) ([]domain.ExtractedMemory, error) {
	c.ExtractCalls = append(c.ExtractCalls, conversation)
	if c.ExtractError != nil {
		return nil, c.ExtractError
	}
	return c.ExtractResponse, nil
}

func (c *MockClient) Summarize(ctx context.Context, memories []domain.Memory) (string, error) {
	c.SummarizeCalls = append(c.SummarizeCalls, memories)
	if c.SummarizeError != nil {
		return "", c.SummarizeError
	}
	return c.SummarizeResponse, nil
}

func (c *MockClient) Answer(ctx context.Context, question string, memories []domain.Memory) (string, error) {
	if c.AnswerError != nil {
		return "", c.AnswerError
	}
	return c.AnswerResponse, nil
}

func (c *MockClient) CheckContradiction(ctx context.Context, stmtA, stmtB string) (bool, error) {
	c.CheckContradictionCalls = append(c.CheckContradictionCalls, struct{ A, B string }{stmtA, stmtB})
	if c.CheckContradictionError != nil {
		return false, c.CheckContradictionError
	}
	return c.CheckContradictionResponse, nil
}

func (c *MockClient) CheckTension(ctx context.Context, stmtA, stmtB string) (*domain.TensionResult, error) {
	c.CheckTensionCalls = append(c.CheckTensionCalls, struct{ A, B string }{stmtA, stmtB})
	if c.CheckTensionError != nil {
		return nil, c.CheckTensionError
	}
	return c.CheckTensionResponse, nil
}

func (c *MockClient) ExtractEpisodeStructure(ctx context.Context, content string) (*domain.EpisodeExtraction, error) {
	c.ExtractEpisodeStructureCalls = append(c.ExtractEpisodeStructureCalls, content)
	if c.ExtractEpisodeStructureError != nil {
		return nil, c.ExtractEpisodeStructureError
	}
	return c.ExtractEpisodeStructureResponse, nil
}

func (c *MockClient) ExtractProcedure(ctx context.Context, content string) (*domain.ProcedureExtraction, error) {
	c.ExtractProcedureCalls = append(c.ExtractProcedureCalls, content)
	if c.ExtractProcedureError != nil {
		return nil, c.ExtractProcedureError
	}
	return c.ExtractProcedureResponse, nil
}

func (c *MockClient) DetectSchemaPattern(ctx context.Context, memories []domain.Memory) (*domain.SchemaExtraction, error) {
	c.DetectSchemaPatternCalls = append(c.DetectSchemaPatternCalls, memories)
	if c.DetectSchemaPatternError != nil {
		return nil, c.DetectSchemaPatternError
	}
	return c.DetectSchemaPatternResponse, nil
}

func (c *MockClient) DetectImplicitFeedback(ctx context.Context, memories []domain.Memory, conversation []domain.Message) ([]domain.ImplicitFeedback, error) {
	c.DetectImplicitFeedbackCalls = append(c.DetectImplicitFeedbackCalls, struct {
		Memories     []domain.Memory
		Conversation []domain.Message
	}{memories, conversation})
	if c.DetectImplicitFeedbackError != nil {
		return nil, c.DetectImplicitFeedbackError
	}
	return c.DetectImplicitFeedbackResponse, nil
}

func (c *MockClient) ExtractEntities(ctx context.Context, content string) ([]domain.ExtractedEntity, error) {
	c.ExtractEntitiesCalls = append(c.ExtractEntitiesCalls, content)
	if c.ExtractEntitiesError != nil {
		return nil, c.ExtractEntitiesError
	}
	return c.ExtractEntitiesResponse, nil
}

func (c *MockClient) DetectRelationships(ctx context.Context, memory *domain.Memory, similarMemories []domain.MemoryWithScore) ([]domain.DetectedRelationship, error) {
	c.DetectRelationshipsCalls = append(c.DetectRelationshipsCalls, struct {
		Memory  *domain.Memory
		Similar []domain.MemoryWithScore
	}{memory, similarMemories})
	if c.DetectRelationshipsError != nil {
		return nil, c.DetectRelationshipsError
	}
	return c.DetectRelationshipsResponse, nil
}

func (c *MockClient) IngestConversation(ctx context.Context, messages []domain.Message) ([]domain.ExtractedConversationMemory, error) {
	c.IngestConversationCalls = append(c.IngestConversationCalls, messages)
	if c.IngestConversationError != nil {
		return nil, c.IngestConversationError
	}
	return c.IngestConversationResponse, nil
}

// Reset clears all recorded calls and resets responses to defaults.
func (c *MockClient) Reset() {
	c.ClassifyResponse = domain.MemoryTypeFact
	c.ClassifyError = nil
	c.ExtractResponse = []domain.ExtractedMemory{}
	c.ExtractError = nil
	c.SummarizeResponse = "Mock summary"
	c.SummarizeError = nil
	c.AnswerResponse = "Mock answer"
	c.AnswerError = nil
	c.CheckContradictionResponse = false
	c.CheckContradictionError = nil
	c.CheckTensionResponse = &domain.TensionResult{
		Type:         domain.ContradictionNone,
		TensionScore: 0,
		Explanation:  "No tension detected",
	}
	c.CheckTensionError = nil
	c.ExtractEpisodeStructureResponse = &domain.EpisodeExtraction{
		Entities:        []string{},
		Topics:          []string{},
		CausalLinks:     []domain.CausalLink{},
		ImportanceScore: 0.5,
	}
	c.ExtractEpisodeStructureError = nil
	c.ExtractProcedureResponse = &domain.ProcedureExtraction{
		TriggerPattern:  "When user asks about X",
		TriggerKeywords: []string{"X"},
		ActionTemplate:  "Respond with Y",
		ActionType:      domain.ActionTypeResponseStyle,
	}
	c.ExtractProcedureError = nil
	c.DetectSchemaPatternResponse = &domain.SchemaExtraction{
		SchemaType:         domain.SchemaTypeUserArchetype,
		Name:               "Mock Schema",
		Description:        "A mock schema for testing",
		Attributes:         map[string]any{"mock": true},
		ApplicableContexts: []string{"testing"},
		Confidence:         0.8,
	}
	c.DetectSchemaPatternError = nil
	c.DetectImplicitFeedbackResponse = nil
	c.DetectImplicitFeedbackError = nil
	c.ExtractEntitiesResponse = nil
	c.ExtractEntitiesError = nil
	c.DetectRelationshipsResponse = nil
	c.DetectRelationshipsError = nil
	c.ClassifyCalls = nil
	c.ExtractCalls = nil
	c.SummarizeCalls = nil
	c.CheckContradictionCalls = nil
	c.CheckTensionCalls = nil
	c.ExtractEpisodeStructureCalls = nil
	c.ExtractProcedureCalls = nil
	c.DetectSchemaPatternCalls = nil
	c.DetectImplicitFeedbackCalls = nil
	c.ExtractEntitiesCalls = nil
	c.DetectRelationshipsCalls = nil
}
