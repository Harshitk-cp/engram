package observability

import (
	"testing"

	"github.com/google/uuid"
)

func TestRegistry_RecordAndSnapshot(t *testing.T) {
	r := NewRegistry()
	tid := uuid.New()

	for i := 0; i < 100; i++ {
		r.Record(tid, "recall", 5, false) // 100 fast recalls
	}
	r.Record(tid, "recall", 3000, false) // one slow recall (outlier)
	r.Record(tid, "ask", 800, true)      // one errored ask

	snap := r.Snapshot(tid)

	if snap.Total.Count != 102 {
		t.Fatalf("total count: want 102, got %d", snap.Total.Count)
	}
	if snap.Total.Errors != 1 {
		t.Fatalf("total errors: want 1, got %d", snap.Total.Errors)
	}

	recall := snap.ByOp["recall"]
	if recall.Count != 101 {
		t.Fatalf("recall count: want 101, got %d", recall.Count)
	}
	if recall.P50Ms > 10 {
		t.Errorf("recall p50 should be ~5ms, got %v", recall.P50Ms)
	}
	if recall.MeanMs < 20 {
		t.Errorf("recall mean should reflect the 3000ms outlier, got %v", recall.MeanMs)
	}

	ask := snap.ByOp["ask"]
	if ask.ErrorPct != 100 {
		t.Errorf("ask error pct: want 100, got %v", ask.ErrorPct)
	}

	if z := r.Snapshot(uuid.New()); z.Total.Count != 0 {
		t.Errorf("unknown tenant should be zeroed, got %d", z.Total.Count)
	}
	r.Record(uuid.Nil, "recall", 1, false) // nil tenant is ignored (no panic)
}
