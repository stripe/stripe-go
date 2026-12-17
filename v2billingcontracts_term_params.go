//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Returns the terms of a contract. To list only one kind of term, set `type`. For example, set `type` to
// `pricing_override` to list only the pricing override terms.
type V2BillingContractsTermListContractTermsParams struct {
	Params `form:"*"`
	// The ID of the contract whose terms to list.
	ContractID *string `form:"-" json:"-"` // Included in URL
	// The maximum number of terms to return on one page.
	Limit *int64 `form:"limit" json:"limit,omitempty"`
	// Only return terms of this type, for example `pricing_override`.
	Type *string `form:"type" json:"type,omitempty"`
}

// Retrieves a term of a contract by its ID.
type V2BillingContractsTermRetrieveContractTermParams struct {
	Params `form:"*"`
	// The ID of the contract that the term belongs to.
	ContractID *string `form:"-" json:"-"` // Included in URL
}
