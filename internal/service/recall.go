package service

import (
	"sort"
	"time"

	"github.com/Harshitk-cp/engram/internal/domain"
)

const (
	DefaultFreshnessDecay  = 0.0001
	DefaultConfidenceFloor = 0.3
)

type RecallScorer struct {
	FreshnessDecay  float64
	ConfidenceFloor float64
	TypeWeights     map[domain.MemoryType]float64
}

// ScoreBreakdown decomposes salience — the retrieval ranking score — into its
// independent axes: Evidence (how strongly a belief is supported) and
// Currency (how fresh it is). Salience = similarity x evidence x currency x type.
// The legacy Confidence / Freshness / FinalScore fields are retained as aliases
// so existing API/SDK consumers keep working.
type ScoreBreakdown struct {
	Similarity float64 `json:"similarity"`
	Evidence   float64 `json:"evidence"`
	Confidence float64 `json:"confidence"` // alias of Evidence (compat)
	Currency   float64 `json:"currency"`
	Freshness  float64 `json:"freshness"` // alias of Currency (compat)
	TypeWeight float64 `json:"type_weight,omitempty"`
	Salience   float64 `json:"salience"`
	FinalScore float64 `json:"final_score"` // alias of Salience (compat)
}

type ScoredMemory struct {
	domain.MemoryWithScore
	Breakdown *ScoreBreakdown `json:"score_breakdown,omitempty"`
}

func NewRecallScorer() *RecallScorer {
	return &RecallScorer{
		FreshnessDecay:  DefaultFreshnessDecay,
		ConfidenceFloor: DefaultConfidenceFloor,
	}
}

func (s *RecallScorer) Score(mem domain.MemoryWithScore, now time.Time) ScoredMemory {
	similarity := float64(mem.Score)
	evidence := float64(mem.Confidence)

	// Currency is the stored freshness axis (moved by decay, reset on
	// verification). Rows loaded without it — or legacy rows — default to fully
	// current so they are never unduly penalised.
	currency := float64(mem.Currency)
	if currency <= 0 {
		currency = 1.0
	}

	typeWeight := 1.0
	if s.TypeWeights != nil {
		if w, ok := s.TypeWeights[mem.Type]; ok {
			typeWeight = w
		}
	}

	salience := similarity * evidence * currency * typeWeight

	return ScoredMemory{
		MemoryWithScore: domain.MemoryWithScore{
			Memory: mem.Memory,
			Score:  float32(salience),
		},
		Breakdown: &ScoreBreakdown{
			Similarity: similarity,
			Evidence:   evidence,
			Confidence: evidence,
			Currency:   currency,
			Freshness:  currency,
			TypeWeight: typeWeight,
			Salience:   salience,
			FinalScore: salience,
		},
	}
}

func (s *RecallScorer) Rank(memories []ScoredMemory) []ScoredMemory {
	sort.Slice(memories, func(i, j int) bool {
		return memories[i].Breakdown.FinalScore > memories[j].Breakdown.FinalScore
	})
	return memories
}

func (s *RecallScorer) ScoreAndRank(memories []domain.MemoryWithScore, now time.Time) []ScoredMemory {
	scored := make([]ScoredMemory, 0, len(memories))
	for _, mem := range memories {
		scored = append(scored, s.Score(mem, now))
	}
	return s.Rank(scored)
}
