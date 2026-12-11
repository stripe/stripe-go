//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Returns the quantity history of a `recurring_price` term that uses a licensed (per-seat) price.
// Each entry shows a quantity and the time it takes effect, ordered by `effective_at`. For example, a term that
// started with 50 seats and later grew to 60 seats has two entries.
type V2BillingContractsTermsQuantityChangeListContractTermQuantityChangesParams struct {
	Params `form:"*"`
	// The ID of a `recurring_price` term that uses a licensed (per-seat) price.
	Term *string `form:"-" json:"-"` // Included in URL
	// The ID of the contract that the term belongs to.
	ContractID *string `form:"-" json:"-"` // Included in URL
	// The maximum number of quantity changes to return on one page.
	Limit *int64 `form:"limit" json:"limit,omitempty"`
}
