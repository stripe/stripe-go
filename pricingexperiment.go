//
//
// File generated from our OpenAPI spec
//
//

package stripe

// `in_progress` while running, then `completed` once it reaches its scheduled end or is ended early.
type PricingExperimentStatus string

// List of values that PricingExperimentStatus can take
const (
	PricingExperimentStatusCompleted  PricingExperimentStatus = "completed"
	PricingExperimentStatusInProgress PricingExperimentStatus = "in_progress"
)

// The variant's name.
type PricingExperimentVariantName string

// List of values that PricingExperimentVariantName can take
const (
	PricingExperimentVariantNameControl   PricingExperimentVariantName = "control"
	PricingExperimentVariantNameTreatment PricingExperimentVariantName = "treatment"
)

// Retrieves a pricing experiment, including its status, end time, and variants.
type PricingExperimentParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PricingExperimentParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Resolves a visitor's assignment for a pricing experiment and returns the Price to show. The first qualified
// resolution records the visitor's exposure, and repeat calls with the same visitor return the same assignment
// until the experiment ends.
type PricingExperimentResolveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A stable, opaque identifier for the visitor, such as a first-party cookie value. Don't send direct
	// identifiers such as email addresses. Stripe stores only a keyed hash scoped to your account, mode and this
	// experiment, and never returns the value.
	Visitor *string `form:"visitor" json:"visitor"`
}

// AddExpand appends a new field to expand.
func (p *PricingExperimentResolveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves a pricing experiment, including its status, end time, and variants.
type PricingExperimentRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PricingExperimentRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The control and treatment variants. Each visitor is assigned one.
type PricingExperimentVariant struct {
	// Share of visitors assigned this variant, from 0.0 to 100.0.
	AllocationPercent float64 `json:"allocation_percent"`
	// The variant's name.
	Name PricingExperimentVariantName `json:"name"`
	// Prices define the unit cost, currency, and (optional) billing cycle for both recurring and one-time purchases of products.
	// [Products](https://docs.stripe.com/api#products) help you track inventory or provisioning, and prices help you track payment terms. Different physical goods or levels of service should be represented by products, and pricing options should be represented by prices. This approach lets you change prices without having to change your provisioning scheme.
	//
	// For example, you might have a single "gold" product that has prices for $10/month, $100/year, and €9 once.
	//
	// Related guides: [Set up a subscription](https://docs.stripe.com/billing/subscriptions/set-up-subscription), [create an invoice](https://docs.stripe.com/billing/invoices/create), and more about [products and prices](https://docs.stripe.com/products-prices/overview).
	Price *Price `json:"price"`
}

// A pricing experiment tests a control Price against a treatment Price for one Product. Stripe assigns each visitor a variant and reports which Price performs better.
type PricingExperiment struct {
	APIResource
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// When the experiment ended. Null while in progress, or when the end time is unknown.
	EndedAt int64 `json:"ended_at"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// The experiment's name, or null if it has none.
	Name   string `json:"name"`
	Object string `json:"object"`
	// ID of the Product this experiment tests.
	Product string `json:"product"`
	// `in_progress` while running, then `completed` once it reaches its scheduled end or is ended early.
	Status PricingExperimentStatus `json:"status"`
	// The control and treatment variants. Each visitor is assigned one.
	Variants []*PricingExperimentVariant `json:"variants"`
}
