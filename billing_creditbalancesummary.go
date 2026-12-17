//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "github.com/shopspring/decimal"

// The type of this amount. We currently only support `monetary` billing credits.
type BillingCreditBalanceSummaryBalanceAvailableBalanceType string

// List of values that BillingCreditBalanceSummaryBalanceAvailableBalanceType can take
const (
	BillingCreditBalanceSummaryBalanceAvailableBalanceTypeCustomPricingUnit BillingCreditBalanceSummaryBalanceAvailableBalanceType = "custom_pricing_unit"
	BillingCreditBalanceSummaryBalanceAvailableBalanceTypeMonetary          BillingCreditBalanceSummaryBalanceAvailableBalanceType = "monetary"
)

// The type of this amount. We currently only support `monetary` billing credits.
type BillingCreditBalanceSummaryBalanceLedgerBalanceType string

// List of values that BillingCreditBalanceSummaryBalanceLedgerBalanceType can take
const (
	BillingCreditBalanceSummaryBalanceLedgerBalanceTypeCustomPricingUnit BillingCreditBalanceSummaryBalanceLedgerBalanceType = "custom_pricing_unit"
	BillingCreditBalanceSummaryBalanceLedgerBalanceTypeMonetary          BillingCreditBalanceSummaryBalanceLedgerBalanceType = "monetary"
)

// A list of billable items that the credit grant can apply to. We currently only support metered billable items. Cannot be used in combination with `price_type` or `prices`.
type BillingCreditBalanceSummaryFilterApplicabilityScopeBillableItemParams struct {
	// The billable item ID this credit grant should apply to.
	ID *string `form:"id" json:"id"`
}

// A list of prices that the credit grant can apply to. We currently only support the `metered` prices. Cannot be used in combination with `price_type`. Limit 20 prices.
type BillingCreditBalanceSummaryFilterApplicabilityScopePriceParams struct {
	// The price ID this credit grant should apply to.
	ID *string `form:"id" json:"id"`
}

// A list of rate cards that the credit grant can apply to. The credit grant applies to any metered item billed under one of these rate cards. Cannot be used in combination with `price_type`, `prices`, or `billable_items`.
type BillingCreditBalanceSummaryFilterApplicabilityScopeRateCardParams struct {
	// The rate card ID this credit grant should apply to.
	ID *string `form:"id" json:"id"`
}

// The billing credit applicability scope for which to fetch credit balance summary.
type BillingCreditBalanceSummaryFilterApplicabilityScopeParams struct {
	// A list of billable items that the credit grant can apply to. We currently only support metered billable items. Cannot be used in combination with `price_type` or `prices`.
	BillableItems []*BillingCreditBalanceSummaryFilterApplicabilityScopeBillableItemParams `form:"billable_items" json:"billable_items,omitempty"`
	// A list of prices that the credit grant can apply to. We currently only support the `metered` prices. Cannot be used in combination with `price_type`. Limit 20 prices.
	Prices []*BillingCreditBalanceSummaryFilterApplicabilityScopePriceParams `form:"prices" json:"prices,omitempty"`
	// The price type that credit grants can apply to. We currently only support the `metered` price type. Cannot be used in combination with `prices`.
	PriceType *string `form:"price_type" json:"price_type,omitempty"`
	// A list of rate cards that the credit grant can apply to. The credit grant applies to any metered item billed under one of these rate cards. Cannot be used in combination with `price_type`, `prices`, or `billable_items`.
	RateCards []*BillingCreditBalanceSummaryFilterApplicabilityScopeRateCardParams `form:"rate_cards" json:"rate_cards,omitempty"`
}

// The filter criteria for the credit balance summary.
type BillingCreditBalanceSummaryFilterParams struct {
	// The billing credit applicability scope for which to fetch credit balance summary.
	ApplicabilityScope *BillingCreditBalanceSummaryFilterApplicabilityScopeParams `form:"applicability_scope" json:"applicability_scope,omitempty"`
	// The credit grant for which to fetch credit balance summary.
	CreditGrant *string `form:"credit_grant" json:"credit_grant,omitempty"`
	// Specify the type of this filter.
	Type *string `form:"type" json:"type"`
}

// Retrieves the credit balance summary for a customer.
type BillingCreditBalanceSummaryParams struct {
	Params `form:"*"`
	// The customer whose credit balance summary you're retrieving.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The account representing the customer whose credit balance summary you're retrieving.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The filter criteria for the credit balance summary.
	Filter *BillingCreditBalanceSummaryFilterParams `form:"filter" json:"filter"`
}

// AddExpand appends a new field to expand.
func (p *BillingCreditBalanceSummaryParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// A list of billable items that the credit grant can apply to. We currently only support metered billable items. Cannot be used in combination with `price_type` or `prices`.
type BillingCreditBalanceSummaryRetrieveFilterApplicabilityScopeBillableItemParams struct {
	// The billable item ID this credit grant should apply to.
	ID *string `form:"id" json:"id"`
}

// A list of prices that the credit grant can apply to. We currently only support the `metered` prices. Cannot be used in combination with `price_type`. Limit 20 prices.
type BillingCreditBalanceSummaryRetrieveFilterApplicabilityScopePriceParams struct {
	// The price ID this credit grant should apply to.
	ID *string `form:"id" json:"id"`
}

// A list of rate cards that the credit grant can apply to. The credit grant applies to any metered item billed under one of these rate cards. Cannot be used in combination with `price_type`, `prices`, or `billable_items`.
type BillingCreditBalanceSummaryRetrieveFilterApplicabilityScopeRateCardParams struct {
	// The rate card ID this credit grant should apply to.
	ID *string `form:"id" json:"id"`
}

// The billing credit applicability scope for which to fetch credit balance summary.
type BillingCreditBalanceSummaryRetrieveFilterApplicabilityScopeParams struct {
	// A list of billable items that the credit grant can apply to. We currently only support metered billable items. Cannot be used in combination with `price_type` or `prices`.
	BillableItems []*BillingCreditBalanceSummaryRetrieveFilterApplicabilityScopeBillableItemParams `form:"billable_items" json:"billable_items,omitempty"`
	// A list of prices that the credit grant can apply to. We currently only support the `metered` prices. Cannot be used in combination with `price_type`. Limit 20 prices.
	Prices []*BillingCreditBalanceSummaryRetrieveFilterApplicabilityScopePriceParams `form:"prices" json:"prices,omitempty"`
	// The price type that credit grants can apply to. We currently only support the `metered` price type. Cannot be used in combination with `prices`.
	PriceType *string `form:"price_type" json:"price_type,omitempty"`
	// A list of rate cards that the credit grant can apply to. The credit grant applies to any metered item billed under one of these rate cards. Cannot be used in combination with `price_type`, `prices`, or `billable_items`.
	RateCards []*BillingCreditBalanceSummaryRetrieveFilterApplicabilityScopeRateCardParams `form:"rate_cards" json:"rate_cards,omitempty"`
}

// The filter criteria for the credit balance summary.
type BillingCreditBalanceSummaryRetrieveFilterParams struct {
	// The billing credit applicability scope for which to fetch credit balance summary.
	ApplicabilityScope *BillingCreditBalanceSummaryRetrieveFilterApplicabilityScopeParams `form:"applicability_scope" json:"applicability_scope,omitempty"`
	// The credit grant for which to fetch credit balance summary.
	CreditGrant *string `form:"credit_grant" json:"credit_grant,omitempty"`
	// Specify the type of this filter.
	Type *string `form:"type" json:"type"`
}

// Retrieves the credit balance summary for a customer.
type BillingCreditBalanceSummaryRetrieveParams struct {
	Params `form:"*"`
	// The customer whose credit balance summary you're retrieving.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The account representing the customer whose credit balance summary you're retrieving.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The filter criteria for the credit balance summary.
	Filter *BillingCreditBalanceSummaryRetrieveFilterParams `form:"filter" json:"filter"`
}

// AddExpand appends a new field to expand.
func (p *BillingCreditBalanceSummaryRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The custom pricing unit object.
type BillingCreditBalanceSummaryBalanceAvailableBalanceCustomPricingUnitCustomPricingUnitDetails struct {
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// The name of the custom pricing unit.
	DisplayName string `json:"display_name"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// A lookup key for the custom pricing unit.
	LookupKey string `json:"lookup_key"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// The status of the custom pricing unit.
	Status string `json:"status"`
}

// The custom pricing unit amount.
type BillingCreditBalanceSummaryBalanceAvailableBalanceCustomPricingUnit struct {
	// The custom pricing unit object.
	CustomPricingUnitDetails *BillingCreditBalanceSummaryBalanceAvailableBalanceCustomPricingUnitCustomPricingUnitDetails `json:"custom_pricing_unit_details"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// A positive integer representing the amount.
	Value decimal.Decimal `json:"value"`
}

// The monetary amount.
type BillingCreditBalanceSummaryBalanceAvailableBalanceMonetary struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A non-negative integer representing the amount.
	Value int64 `json:"value"`
}
type BillingCreditBalanceSummaryBalanceAvailableBalance struct {
	// The custom pricing unit amount.
	CustomPricingUnit *BillingCreditBalanceSummaryBalanceAvailableBalanceCustomPricingUnit `json:"custom_pricing_unit,omitempty"`
	// The monetary amount.
	Monetary *BillingCreditBalanceSummaryBalanceAvailableBalanceMonetary `json:"monetary"`
	// The type of this amount. We currently only support `monetary` billing credits.
	Type BillingCreditBalanceSummaryBalanceAvailableBalanceType `json:"type"`
}

// The details of the most recent meter event included in the balance update.
type BillingCreditBalanceSummaryBalanceBalanceUpdateDetailsLatestMeterEvent struct {
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created,omitempty"`
	// Maximum event time across all meter events that were processed and included in the balance update. Measured in seconds since the Unix epoch.
	Timestamp int64 `json:"timestamp,omitempty"`
}
type BillingCreditBalanceSummaryBalanceBalanceUpdateDetails struct {
	// The details of the most recent meter event included in the balance update.
	LatestMeterEvent *BillingCreditBalanceSummaryBalanceBalanceUpdateDetailsLatestMeterEvent `json:"latest_meter_event"`
}

// The custom pricing unit object.
type BillingCreditBalanceSummaryBalanceLedgerBalanceCustomPricingUnitCustomPricingUnitDetails struct {
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// The name of the custom pricing unit.
	DisplayName string `json:"display_name"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// A lookup key for the custom pricing unit.
	LookupKey string `json:"lookup_key"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// The status of the custom pricing unit.
	Status string `json:"status"`
}

// The custom pricing unit amount.
type BillingCreditBalanceSummaryBalanceLedgerBalanceCustomPricingUnit struct {
	// The custom pricing unit object.
	CustomPricingUnitDetails *BillingCreditBalanceSummaryBalanceLedgerBalanceCustomPricingUnitCustomPricingUnitDetails `json:"custom_pricing_unit_details"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// A positive integer representing the amount.
	Value decimal.Decimal `json:"value"`
}

// The monetary amount.
type BillingCreditBalanceSummaryBalanceLedgerBalanceMonetary struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A non-negative integer representing the amount.
	Value int64 `json:"value"`
}
type BillingCreditBalanceSummaryBalanceLedgerBalance struct {
	// The custom pricing unit amount.
	CustomPricingUnit *BillingCreditBalanceSummaryBalanceLedgerBalanceCustomPricingUnit `json:"custom_pricing_unit,omitempty"`
	// The monetary amount.
	Monetary *BillingCreditBalanceSummaryBalanceLedgerBalanceMonetary `json:"monetary"`
	// The type of this amount. We currently only support `monetary` billing credits.
	Type BillingCreditBalanceSummaryBalanceLedgerBalanceType `json:"type"`
}

// The billing credit balances. One entry per credit grant currency. If a customer only has credit grants in a single currency, then this will have a single balance entry.
type BillingCreditBalanceSummaryBalance struct {
	AvailableBalance     *BillingCreditBalanceSummaryBalanceAvailableBalance     `json:"available_balance"`
	BalanceUpdateDetails *BillingCreditBalanceSummaryBalanceBalanceUpdateDetails `json:"balance_update_details,omitempty"`
	LedgerBalance        *BillingCreditBalanceSummaryBalanceLedgerBalance        `json:"ledger_balance"`
}

// Indicates the billing credit balance for billing credits granted to a customer.
type BillingCreditBalanceSummary struct {
	APIResource
	// The billing credit balances. One entry per credit grant currency. If a customer only has credit grants in a single currency, then this will have a single balance entry.
	Balances []*BillingCreditBalanceSummaryBalance `json:"balances"`
	// The customer the balance is for.
	Customer *Customer `json:"customer"`
	// The account the balance is for.
	CustomerAccount string `json:"customer_account"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
}
