package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/Harshitk-cp/engram/internal/observability"
)

// TenantMetrics records per-tenant request count/errors/latency into the registry.
// Mount inside the authenticated group (after SessionOrAPIKey) so the tenant is in
// context; it classifies each request into a coarse operation for per-op latency.
func TenantMetrics(reg *observability.Registry) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if reg == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &quotaResponseWriter{ResponseWriter: w}
			next.ServeHTTP(sw, r)
			tenant := TenantFromContext(r.Context())
			if tenant == nil {
				return
			}
			ms := float64(time.Since(start).Microseconds()) / 1000.0
			reg.Record(tenant.ID, classifyOp(r.Method, r.URL.Path), ms, sw.status >= 500)
		})
	}
}

// classifyOp buckets a request into a coarse operation class for per-op latency.
func classifyOp(method, path string) string {
	switch {
	case strings.HasSuffix(path, "/memories/recall"):
		return "recall"
	case strings.HasSuffix(path, "/ask"):
		return "ask"
	case strings.HasSuffix(path, "/documents/ingest"):
		return "import"
	case method == http.MethodPost && strings.HasSuffix(path, "/memories"):
		return "write"
	default:
		return "other"
	}
}
