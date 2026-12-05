//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The type of disclaimer to use for a financing offer in user-facing surfaces. The corresponding disclaimer text to use for each disclaimer_variant value can be found in the [marketing docs](https://docs.stripe.com/capital/marketing).
type CapitalFinancingOfferDisclaimerVariant string

// List of values that CapitalFinancingOfferDisclaimerVariant can take
const (
	CapitalFinancingOfferDisclaimerVariantCelticUSLoan       CapitalFinancingOfferDisclaimerVariant = "celtic_us_loan"
	CapitalFinancingOfferDisclaimerVariantFundboxAuFinancing CapitalFinancingOfferDisclaimerVariant = "fundbox_au_financing"
	CapitalFinancingOfferDisclaimerVariantFundboxCaFinancing CapitalFinancingOfferDisclaimerVariant = "fundbox_ca_financing"
	CapitalFinancingOfferDisclaimerVariantYoulendDEFinancing CapitalFinancingOfferDisclaimerVariant = "youlend_de_financing"
	CapitalFinancingOfferDisclaimerVariantYoulendFRFinancing CapitalFinancingOfferDisclaimerVariant = "youlend_fr_financing"
	CapitalFinancingOfferDisclaimerVariantYoulendUkMca       CapitalFinancingOfferDisclaimerVariant = "youlend_uk_mca"
	CapitalFinancingOfferDisclaimerVariantYoulendUSMca       CapitalFinancingOfferDisclaimerVariant = "youlend_us_mca"
)

// The type of financing being offered.
type CapitalFinancingOfferFinancingType string

// List of values that CapitalFinancingOfferFinancingType can take
const (
	CapitalFinancingOfferFinancingTypeCashAdvance CapitalFinancingOfferFinancingType = "cash_advance"
	CapitalFinancingOfferFinancingTypeFlexLoan    CapitalFinancingOfferFinancingType = "flex_loan"
)

// Describes the type of user the offer is being extended to.
type CapitalFinancingOfferOfferedTermsCampaignType string

// List of values that CapitalFinancingOfferOfferedTermsCampaignType can take
const (
	CapitalFinancingOfferOfferedTermsCampaignTypeNewlyEligibleUser      CapitalFinancingOfferOfferedTermsCampaignType = "newly_eligible_user"
	CapitalFinancingOfferOfferedTermsCampaignTypePreviouslyEligibleUser CapitalFinancingOfferOfferedTermsCampaignType = "previously_eligible_user"
	CapitalFinancingOfferOfferedTermsCampaignTypeRepeatUser             CapitalFinancingOfferOfferedTermsCampaignType = "repeat_user"
)

// Financing product identifier.
type CapitalFinancingOfferProductType string

// List of values that CapitalFinancingOfferProductType can take
const (
	CapitalFinancingOfferProductTypeRefill   CapitalFinancingOfferProductType = "refill"
	CapitalFinancingOfferProductTypeStandard CapitalFinancingOfferProductType = "standard"
)

// The current status of the offer.
type CapitalFinancingOfferStatus string

// List of values that CapitalFinancingOfferStatus can take
const (
	CapitalFinancingOfferStatusAccepted    CapitalFinancingOfferStatus = "accepted"
	CapitalFinancingOfferStatusCanceled    CapitalFinancingOfferStatus = "canceled"
	CapitalFinancingOfferStatusCompleted   CapitalFinancingOfferStatus = "completed"
	CapitalFinancingOfferStatusDelivered   CapitalFinancingOfferStatus = "delivered"
	CapitalFinancingOfferStatusExpired     CapitalFinancingOfferStatus = "expired"
	CapitalFinancingOfferStatusFullyRepaid CapitalFinancingOfferStatus = "fully_repaid"
	CapitalFinancingOfferStatusPaidOut     CapitalFinancingOfferStatus = "paid_out"
	CapitalFinancingOfferStatusRejected    CapitalFinancingOfferStatus = "rejected"
	CapitalFinancingOfferStatusReplaced    CapitalFinancingOfferStatus = "replaced"
	CapitalFinancingOfferStatusUndelivered CapitalFinancingOfferStatus = "undelivered"
)

// See [financing_type](https://docs.stripe.com/api/capital/connect_financing_object#financing_offer_object-financing_type).
type CapitalFinancingOfferType string

// List of values that CapitalFinancingOfferType can take
const (
	CapitalFinancingOfferTypeCashAdvance   CapitalFinancingOfferType = "cash_advance"
	CapitalFinancingOfferTypeFixedTermLoan CapitalFinancingOfferType = "fixed_term_loan"
	CapitalFinancingOfferTypeFlexLoan      CapitalFinancingOfferType = "flex_loan"
)

// Retrieves the financing offers available for Connected accounts that belong to your platform.
type CapitalFinancingOfferListParams struct {
	ListParams `form:"*"`
	// limit list to offers belonging to given connected account
	ConnectedAccount *string `form:"connected_account" json:"connected_account,omitempty"`
	// Only return offers that were created during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return offers that were created during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// limit list to offers with given status
	Status *string `form:"status" json:"status,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CapitalFinancingOfferListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Get the details of the financing offer
type CapitalFinancingOfferParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CapitalFinancingOfferParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Acknowledges that platform has received and delivered the financing_offer to
// the intended merchant recipient.
type CapitalFinancingOfferMarkDeliveredParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CapitalFinancingOfferMarkDeliveredParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Get the details of the financing offer
type CapitalFinancingOfferRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CapitalFinancingOfferRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// This is an object representing the terms of an offer of financing from
// Stripe Capital to a Connected account. This resource represents
// the terms accepted by the Connected account, which may differ from those
// offered.
type CapitalFinancingOfferAcceptedTerms struct {
	// Amount of financing offered, in minor units. For example, 1,000 USD is represented as 100000.
	AdvanceAmount int64 `json:"advance_amount"`
	// Currency that the financing offer is transacted in. For example, `usd`.
	Currency Currency `json:"currency"`
	// Fixed fee amount, in minor units. For example, 100 USD is represented as 10000.
	FeeAmount int64 `json:"fee_amount"`
	// Populated when the `product_type` of the `financingoffer` is `refill`.
	// Represents the discount amount on remaining premium for the existing loan at payout time.
	PreviousFinancingFeeDiscountAmount int64 `json:"previous_financing_fee_discount_amount"`
	// Total amount due for the financing independent of what's already been paid, in minor units. For example, 100 USD is represented as 10000.
	TotalDueAmount int64 `json:"total_due_amount,omitempty"`
	// Per-transaction rate at which Stripe withholds funds to repay the financing.
	WithholdRate float64 `json:"withhold_rate"`
}

// Documents associated with a financing offer.
type CapitalFinancingOfferFinancingDocuments struct {
	// The primary contract that defines the financing provided to the connected account, including the funded amount, repayment terms, fees, and each party's obligations. Only available once the financing offer has been paid out.
	FinancingAgreement *File `json:"financing_agreement"`
	// A state-specific disclosure required by certain US states for sales-based financing. It supplements the main financing agreement and may be generated by Stripe or supplied by a financing partner, depending on the product.
	StateSalesBasedFinancingAgreement *File `json:"state_sales_based_financing_agreement"`
	// A partner-provided contract documenting the transfer or assignment of rights associated with the financing. It is separate from the main financing agreement, and a single financing may have multiple transfer agreements.
	TransferAgreements []*File `json:"transfer_agreements"`
}

// This is an object representing the terms of an offer of financing from
// Stripe Capital to a Connected account. This resource represents
// both the terms offered to the Connected account.
type CapitalFinancingOfferOfferedTerms struct {
	// Amount of financing offered, in minor units. For example, 1,000 USD is represented as 100000.
	AdvanceAmount int64 `json:"advance_amount"`
	// Describes the type of user the offer is being extended to.
	CampaignType CapitalFinancingOfferOfferedTermsCampaignType `json:"campaign_type"`
	// Currency that the financing offer is transacted in. For example, `usd`.
	Currency Currency `json:"currency"`
	// Fixed fee amount, in minor units. For example, 100 USD is represented as 10000.
	FeeAmount int64 `json:"fee_amount"`
	// Populated when the `product_type` of the `financingoffer` is `refill`.
	// Represents the discount rate percentage on remaining fee on the existing loan. When the `financing_offer`
	// is paid out, the `previous_financing_fee_discount_amount` will be computed as the multiple of this rate
	// and the remaining fee.
	PreviousFinancingFeeDiscountRate float64 `json:"previous_financing_fee_discount_rate"`
	// Per-transaction rate at which Stripe withholds funds to repay the financing.
	WithholdRate float64 `json:"withhold_rate"`
}

// This is an object representing an offer of financing from
// Stripe Capital to a Connect subaccount.
type CapitalFinancingOffer struct {
	APIResource
	// This is an object representing the terms of an offer of financing from
	// Stripe Capital to a Connected account. This resource represents
	// the terms accepted by the Connected account, which may differ from those
	// offered.
	AcceptedTerms *CapitalFinancingOfferAcceptedTerms `json:"accepted_terms,omitempty"`
	// The ID of the merchant associated with this financing object.
	Account string `json:"account"`
	// The time at which this financing offer was charged off, if applicable. Given in seconds since unix epoch.
	ChargedOffAt int64 `json:"charged_off_at,omitempty"`
	// Two-letter ISO 3166-1 alpha-2 country code of the connected account when the financing offer was created.
	Country string `json:"country,omitempty"`
	// Time at which the offer was created. Given in seconds since unix epoch.
	Created int64 `json:"created"`
	// The type of disclaimer to use for a financing offer in user-facing surfaces. The corresponding disclaimer text to use for each disclaimer_variant value can be found in the [marketing docs](https://docs.stripe.com/capital/marketing).
	DisclaimerVariant CapitalFinancingOfferDisclaimerVariant `json:"disclaimer_variant,omitempty"`
	// Time at which the offer expires. Given in seconds since unix epoch.
	ExpiresAfter float64 `json:"expires_after"`
	// Documents associated with a financing offer.
	FinancingDocuments *CapitalFinancingOfferFinancingDocuments `json:"financing_documents,omitempty"`
	// The type of financing being offered.
	FinancingType CapitalFinancingOfferFinancingType `json:"financing_type,omitempty"`
	// A unique identifier for the financing object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// The object type: financing_offer.
	Object string `json:"object"`
	// This is an object representing the terms of an offer of financing from
	// Stripe Capital to a Connected account. This resource represents
	// both the terms offered to the Connected account.
	OfferedTerms *CapitalFinancingOfferOfferedTerms `json:"offered_terms,omitempty"`
	// Financing product identifier.
	ProductType CapitalFinancingOfferProductType `json:"product_type,omitempty"`
	// The ID of the financing offer that replaced this offer.
	Replacement string `json:"replacement,omitempty"`
	// The ID of the financing offer that this offer is a replacement for.
	ReplacementFor string `json:"replacement_for,omitempty"`
	// The current status of the offer.
	Status CapitalFinancingOfferStatus `json:"status"`
	// See [financing_type](https://docs.stripe.com/api/capital/connect_financing_object#financing_offer_object-financing_type).
	Type CapitalFinancingOfferType `json:"type,omitempty"`
}

// CapitalFinancingOfferList is a list of FinancingOffers as retrieved from a list endpoint.
type CapitalFinancingOfferList struct {
	APIResource
	ListMeta
	Data []*CapitalFinancingOffer `json:"data"`
}
