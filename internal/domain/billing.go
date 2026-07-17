package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Plan is a managed-cloud subscription tier.
type Plan string

const (
	PlanFree       Plan = "free"
	PlanDeveloper  Plan = "developer"
	PlanTeam       Plan = "team"
	PlanGrowth     Plan = "growth"
	PlanEnterprise Plan = "enterprise"
)

// PlanLimits are the hard caps enforced per org per billing period. A limit of
// -1 means unlimited. PriceUSD is the monthly list price, used for console display
// only — the authoritative price lives in the Razorpay plan.
type PlanLimits struct {
	MaxAgents           int   `json:"max_agents"`
	MaxMemoriesPerMonth int64 `json:"max_memories_per_month"`
	MaxAsksPerMonth     int64 `json:"max_asks_per_month"`
	MaxImportsPerMonth  int64 `json:"max_imports_per_month"`
	// Observability gates the enterprise observability dashboard + API (per-tenant
	// usage/cost/latency/health analytics). A boolean plan feature, not metered.
	Observability bool `json:"observability"`
	PriceUSD      int   `json:"price_usd"`
}

// Unlimited is the sentinel used by PlanLimits for "no cap".
const Unlimited = -1

var planLimits = map[Plan]PlanLimits{
	PlanFree:       {MaxAgents: 1, MaxMemoriesPerMonth: 1_000, MaxAsksPerMonth: 0, MaxImportsPerMonth: 0, PriceUSD: 0},
	PlanDeveloper:  {MaxAgents: 5, MaxMemoriesPerMonth: 50_000, MaxAsksPerMonth: 500, MaxImportsPerMonth: 100, PriceUSD: 29},
	PlanTeam:       {MaxAgents: 25, MaxMemoriesPerMonth: 500_000, MaxAsksPerMonth: 5_000, MaxImportsPerMonth: 1_000, Observability: true, PriceUSD: 149},
	PlanGrowth:     {MaxAgents: 100, MaxMemoriesPerMonth: 5_000_000, MaxAsksPerMonth: 50_000, MaxImportsPerMonth: 10_000, Observability: true, PriceUSD: 499},
	PlanEnterprise: {MaxAgents: Unlimited, MaxMemoriesPerMonth: Unlimited, MaxAsksPerMonth: Unlimited, MaxImportsPerMonth: Unlimited, Observability: true, PriceUSD: 0},
}

// LimitsFor returns the caps for a plan, falling back to the free tier for any
// unknown value so a malformed plan column never grants unlimited usage.
func LimitsFor(p Plan) PlanLimits {
	if l, ok := planLimits[p]; ok {
		return l
	}
	return planLimits[PlanFree]
}

// Valid reports whether p is a known plan.
func (p Plan) Valid() bool {
	_, ok := planLimits[p]
	return ok
}

// SelfServe reports whether a plan can be purchased via Razorpay Checkout. Free is
// the default (no purchase) and Enterprise is sales-assisted (set manually).
func (p Plan) SelfServe() bool {
	return p == PlanDeveloper || p == PlanTeam || p == PlanGrowth
}

// Billing is an org's subscription state.
type Billing struct {
	TenantID               uuid.UUID `json:"tenant_id"`
	Plan                   Plan      `json:"plan"`
	SubscriptionStatus     string    `json:"subscription_status"`
	RazorpayCustomerID     string    `json:"-"`
	RazorpaySubscriptionID string    `json:"-"`
}

// Usage is an org's metered consumption for a single billing period.
type Usage struct {
	PeriodMonth     time.Time `json:"period_month"`
	MemoriesWritten int64     `json:"memories_written"`
	Recalls         int64     `json:"recalls"`
	Asks            int64     `json:"asks"`
	Imports         int64     `json:"imports"`
}

// BillingStore persists per-org plan state and monthly usage counters.
type BillingStore interface {
	// GetBilling returns the org's current plan + Razorpay references.
	GetBilling(ctx context.Context, tenantID uuid.UUID) (*Billing, error)
	// SetRazorpayCustomer records the Razorpay customer id seen on a webhook.
	SetRazorpayCustomer(ctx context.Context, tenantID uuid.UUID, customerID string) error
	// SetSubscription updates plan + status + subscription id from a Razorpay event.
	SetSubscription(ctx context.Context, tenantID uuid.UUID, plan Plan, status, subscriptionID string) error
	// SetPlan sets the plan directly without Razorpay (manual/enterprise contracts).
	SetPlan(ctx context.Context, tenantID uuid.UUID, plan Plan, status string) error

	// CurrentUsage returns usage for the current UTC month (zeroed if none yet).
	CurrentUsage(ctx context.Context, tenantID uuid.UUID) (*Usage, error)
	// IncrementMemories atomically adds to the current month's memory write count.
	IncrementMemories(ctx context.Context, tenantID uuid.UUID, n int64) error
	// IncrementRecalls atomically adds to the current month's recall count.
	IncrementRecalls(ctx context.Context, tenantID uuid.UUID, n int64) error
	// IncrementAsks atomically adds to the current month's Ask (Studio) count.
	IncrementAsks(ctx context.Context, tenantID uuid.UUID, n int64) error
	// IncrementImports atomically adds to the current month's document-import count.
	IncrementImports(ctx context.Context, tenantID uuid.UUID, n int64) error
	// CountAgents returns the org's live (non-archived) agent count.
	CountAgents(ctx context.Context, tenantID uuid.UUID) (int, error)
}
