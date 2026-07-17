// Package observability holds a lightweight, process-local per-tenant request
// metrics registry (counts, errors, latency histogram). It complements the
// durable usage counters with live performance signal, without requiring an
// external metrics backend. It resets on restart by design.
package observability

import (
	"sort"
	"sync"

	"github.com/google/uuid"
)

// latencyBuckets are inclusive upper bounds in milliseconds for the histogram.
var latencyBuckets = []float64{1, 2, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}

// Registry holds per-tenant request metrics in memory.
type Registry struct {
	mu      sync.Mutex
	tenants map[uuid.UUID]*tenantStat
}

func NewRegistry() *Registry {
	return &Registry{tenants: make(map[uuid.UUID]*tenantStat)}
}

type opStat struct {
	count   int64
	errors  int64
	latHist []int64 // one slot per latencyBuckets bound + a final overflow slot
	latSum  float64 // ms, for the mean
}

type tenantStat struct {
	total opStat
	ops   map[string]*opStat // "recall" | "ask" | "import" | "write" | "other"
}

// Record adds one observation: op is a coarse operation class, ms the request
// duration in milliseconds, isErr marks a server-error (5xx) response.
func (r *Registry) Record(tenantID uuid.UUID, op string, ms float64, isErr bool) {
	if tenantID == uuid.Nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	ts := r.tenants[tenantID]
	if ts == nil {
		ts = &tenantStat{ops: make(map[string]*opStat)}
		r.tenants[tenantID] = ts
	}
	observe(&ts.total, ms, isErr)
	os := ts.ops[op]
	if os == nil {
		os = &opStat{}
		ts.ops[op] = os
	}
	observe(os, ms, isErr)
}

func observe(s *opStat, ms float64, isErr bool) {
	if s.latHist == nil {
		s.latHist = make([]int64, len(latencyBuckets)+1)
	}
	s.count++
	s.latSum += ms
	if isErr {
		s.errors++
	}
	s.latHist[sort.SearchFloat64s(latencyBuckets, ms)]++
}

// OpMetrics is the read model for one operation class (or the tenant total).
type OpMetrics struct {
	Count    int64   `json:"count"`
	Errors   int64   `json:"errors"`
	ErrorPct float64 `json:"error_pct"`
	MeanMs   float64 `json:"mean_ms"`
	P50Ms    float64 `json:"p50_ms"`
	P95Ms    float64 `json:"p95_ms"`
	P99Ms    float64 `json:"p99_ms"`
}

// TenantMetrics is the per-tenant read model exposed to the observability API.
type TenantMetrics struct {
	Total OpMetrics            `json:"total"`
	ByOp  map[string]OpMetrics `json:"by_op"`
}

// Snapshot returns the current metrics for a tenant (zeroed if none seen yet).
func (r *Registry) Snapshot(tenantID uuid.UUID) TenantMetrics {
	r.mu.Lock()
	defer r.mu.Unlock()
	ts := r.tenants[tenantID]
	if ts == nil {
		return TenantMetrics{ByOp: map[string]OpMetrics{}}
	}
	out := TenantMetrics{Total: opMetrics(&ts.total), ByOp: make(map[string]OpMetrics, len(ts.ops))}
	for op, s := range ts.ops {
		out.ByOp[op] = opMetrics(s)
	}
	return out
}

func opMetrics(s *opStat) OpMetrics {
	m := OpMetrics{Count: s.count, Errors: s.errors}
	if s.count > 0 {
		m.ErrorPct = float64(s.errors) / float64(s.count) * 100
		m.MeanMs = s.latSum / float64(s.count)
		m.P50Ms = percentile(s, 0.50)
		m.P95Ms = percentile(s, 0.95)
		m.P99Ms = percentile(s, 0.99)
	}
	return m
}

// percentile returns the bucket upper-bound at quantile q — an upper-bound
// estimate, which is the honest read of a bucketed histogram.
func percentile(s *opStat, q float64) float64 {
	if s.count == 0 {
		return 0
	}
	target := int64(float64(s.count) * q)
	if target < 1 {
		target = 1
	}
	var cum int64
	for i, c := range s.latHist {
		cum += c
		if cum >= target {
			if i < len(latencyBuckets) {
				return latencyBuckets[i]
			}
			return latencyBuckets[len(latencyBuckets)-1]
		}
	}
	return latencyBuckets[len(latencyBuckets)-1]
}
