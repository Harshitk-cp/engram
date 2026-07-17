package domain

// TenantHealth is a tenant-wide rollup of memory/belief health, computed in one
// query for the observability layer.
type TenantHealth struct {
	TotalMemories int64   `json:"total_memories"`
	Active        int64   `json:"active"`
	Archived      int64   `json:"archived"`
	Quarantined   int64   `json:"quarantined"`
	AtRisk        int64   `json:"at_risk"`
	NeedsReview   int64   `json:"needs_review"`
	AvgConfidence float64 `json:"avg_confidence"`
}

// ActivityPoint is one day's belief-affecting mutation count, used to render the
// activity sparkline on the console overview. Routine decay is excluded so the
// series reflects real learning/governance activity.
type ActivityPoint struct {
	Date  string `json:"date"` // YYYY-MM-DD
	Count int64  `json:"count"`
}
