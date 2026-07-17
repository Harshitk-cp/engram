package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/Harshitk-cp/engram/internal/domain"
	"github.com/google/uuid"
)

// quotaResponseWriter captures the status code so post-success metering only
// counts writes that actually succeeded.
type quotaResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *quotaResponseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Unwrap exposes the underlying writer so http.ResponseController can reach
// optional interfaces (e.g. http.Flusher) for streaming handlers behind this wrap.
func (w *quotaResponseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *quotaResponseWriter) ok() bool {
	// Default to 200 when the handler never explicitly set a status.
	if w.status == 0 {
		return true
	}
	return w.status >= 200 && w.status < 300
}

// writeQuotaError emits a 402 with the structured upgrade hint the console reads.
func writeQuotaError(w http.ResponseWriter, resource string, limit, used int64) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusPaymentRequired)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":    "plan limit reached for " + resource + " — upgrade your plan to continue",
		"resource": resource,
		"limit":    limit,
		"used":     used,
		"code":     "quota_exceeded",
	})
}

// EnforceMemoryQuota blocks memory writes once the org hits its monthly cap and,
// on a successful write, increments the counter. When enabled is false (no Razorpay
// configured) it is a pass-through, so self-hosted/OSS runs unmetered.
func EnforceMemoryQuota(billing domain.BillingStore, enabled bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if !enabled || billing == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenant := TenantFromContext(r.Context())
			if tenant == nil {
				next.ServeHTTP(w, r)
				return
			}
			b, err := billing.GetBilling(r.Context(), tenant.ID)
			if err != nil {
				// Fail open on a lookup error rather than block a paying customer.
				next.ServeHTTP(w, r)
				return
			}
			limits := domain.LimitsFor(b.Plan)
			if limits.MaxMemoriesPerMonth != domain.Unlimited {
				usage, err := billing.CurrentUsage(r.Context(), tenant.ID)
				if err == nil && usage.MemoriesWritten >= limits.MaxMemoriesPerMonth {
					writeQuotaError(w, "memories", limits.MaxMemoriesPerMonth, usage.MemoriesWritten)
					return
				}
			}

			qw := &quotaResponseWriter{ResponseWriter: w}
			next.ServeHTTP(qw, r)
			if qw.ok() {
				go func() { _ = billing.IncrementMemories(context.Background(), tenant.ID, 1) }()
			}
		})
	}
}

// EnforceAgentQuota blocks agent creation once the org hits its plan's agent cap.
func EnforceAgentQuota(billing domain.BillingStore, enabled bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if !enabled || billing == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenant := TenantFromContext(r.Context())
			if tenant == nil {
				next.ServeHTTP(w, r)
				return
			}
			b, err := billing.GetBilling(r.Context(), tenant.ID)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			limits := domain.LimitsFor(b.Plan)
			if limits.MaxAgents != domain.Unlimited {
				count, err := billing.CountAgents(r.Context(), tenant.ID)
				if err == nil && count >= limits.MaxAgents {
					writeQuotaError(w, "agents", int64(limits.MaxAgents), int64(count))
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// MeterRecall counts successful recalls without ever blocking them — recall is on
// the agent's hot path and a soft limit there would break live deployments.
func MeterRecall(billing domain.BillingStore, enabled bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if !enabled || billing == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenant := TenantFromContext(r.Context())
			if tenant == nil {
				next.ServeHTTP(w, r)
				return
			}
			qw := &quotaResponseWriter{ResponseWriter: w}
			next.ServeHTTP(qw, r)
			if qw.ok() {
				go func() { _ = billing.IncrementRecalls(context.Background(), tenant.ID, 1) }()
			}
		})
	}
}

// writeFeatureGate emits a 402 telling the client the feature is not included in
// their plan — distinct from quota_exceeded, which means "included but used up".
func writeFeatureGate(w http.ResponseWriter, feature, requiredPlan string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusPaymentRequired)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":         "feature '" + feature + "' is not included in your plan — upgrade to " + requiredPlan + " or higher",
		"feature":       feature,
		"required_plan": requiredPlan,
		"code":          "feature_unavailable",
	})
}

// featureQuota gates + meters a managed-compute feature. Allowance 0 => not on the
// plan (402 feature_unavailable); a positive allowance is a monthly cap (402
// quota_exceeded past it); Unlimited never blocks. On a successful call it bumps
// the usage counter. Pass-through when billing is disabled (self-host runs free).
func featureQuota(
	billing domain.BillingStore, enabled bool,
	feature, requiredPlan string,
	allowanceOf func(domain.PlanLimits) int64,
	usedOf func(*domain.Usage) int64,
	increment func(context.Context, uuid.UUID, int64) error,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if !enabled || billing == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenant := TenantFromContext(r.Context())
			if tenant == nil {
				next.ServeHTTP(w, r)
				return
			}
			b, err := billing.GetBilling(r.Context(), tenant.ID)
			if err != nil {
				next.ServeHTTP(w, r) // fail open rather than block a paying customer
				return
			}
			allowance := allowanceOf(domain.LimitsFor(b.Plan))
			if allowance == 0 {
				writeFeatureGate(w, feature, requiredPlan)
				return
			}
			if allowance != domain.Unlimited {
				if usage, err := billing.CurrentUsage(r.Context(), tenant.ID); err == nil && usedOf(usage) >= allowance {
					writeQuotaError(w, feature+"s", allowance, usedOf(usage))
					return
				}
			}
			qw := &quotaResponseWriter{ResponseWriter: w}
			next.ServeHTTP(qw, r)
			if qw.ok() {
				go func() { _ = increment(context.Background(), tenant.ID, 1) }()
			}
		})
	}
}

// EnforceAskQuota gates + meters the Studio Ask feature.
func EnforceAskQuota(billing domain.BillingStore, enabled bool) func(http.Handler) http.Handler {
	return featureQuota(billing, enabled, "ask", string(domain.PlanDeveloper),
		func(l domain.PlanLimits) int64 { return l.MaxAsksPerMonth },
		func(u *domain.Usage) int64 { return u.Asks },
		billing.IncrementAsks)
}

// EnforceImportQuota gates + meters the Studio document-import feature.
func EnforceImportQuota(billing domain.BillingStore, enabled bool) func(http.Handler) http.Handler {
	return featureQuota(billing, enabled, "import", string(domain.PlanDeveloper),
		func(l domain.PlanLimits) int64 { return l.MaxImportsPerMonth },
		func(u *domain.Usage) int64 { return u.Imports },
		billing.IncrementImports)
}

// EnforceFeature gates a boolean plan feature (no metering): 402 feature_unavailable
// when the plan doesn't include it. Pass-through when billing is disabled (self-host).
func EnforceFeature(billing domain.BillingStore, enabled bool, feature, requiredPlan string, isEnabled func(domain.PlanLimits) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if !enabled || billing == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenant := TenantFromContext(r.Context())
			if tenant == nil {
				next.ServeHTTP(w, r)
				return
			}
			b, err := billing.GetBilling(r.Context(), tenant.ID)
			if err != nil {
				next.ServeHTTP(w, r) // fail open rather than block a paying customer
				return
			}
			if !isEnabled(domain.LimitsFor(b.Plan)) {
				writeFeatureGate(w, feature, requiredPlan)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// EnforceObservability gates the enterprise observability dashboard/API behind a plan.
func EnforceObservability(billing domain.BillingStore, enabled bool) func(http.Handler) http.Handler {
	return EnforceFeature(billing, enabled, "observability", string(domain.PlanTeam),
		func(l domain.PlanLimits) bool { return l.Observability })
}
