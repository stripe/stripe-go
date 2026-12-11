//
//
// File generated from our OpenAPI spec
//
//

package stripe

// BalanceSourceType is the list of allowed values for the balance amount's source_type field keys.
type BalanceSourceType string

// List of values that BalanceSourceType can take.
const (
	BalanceSourceTypeBankAccount BalanceSourceType = "bank_account"
	BalanceSourceTypeCard        BalanceSourceType = "card"
	BalanceSourceTypeFPX         BalanceSourceType = "fpx"
)

// Retrieves the current account balance, based on the authentication that was used to make the request.
//
//	For a sample request, see [Accounting for negative balances](https://docs.stripe.com/docs/connect/account-balances#accounting-for-negative-balances).
type BalanceParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *BalanceParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves the current account balance, based on the authentication that was used to make the request.
//
//	For a sample request, see [Accounting for negative balances](https://docs.stripe.com/docs/connect/account-balances#accounting-for-negative-balances).
type BalanceRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *BalanceRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Funds eligible for [currency conversion](https://docs.stripe.com/api/v2/money-management/currency-conversions?api-version=preview).
type BalanceAvailableForCurrencyConversion struct {
	// Balance amount eligible for conversion.
	Amount int64 `json:"amount"`
	// Supported destination currencies.
	ToCurrencies []Currency `json:"to_currencies"`
}

// Available funds that you can transfer or pay out automatically by Stripe or explicitly through the [Transfers API](https://docs.stripe.com/api#transfers) or [Payouts API](https://docs.stripe.com/api#payouts). You can find the available balance for each currency and payment type in the `source_types` property.
type BalanceAmount struct {
	// Balance amount.
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// Funds eligible for [currency conversion](https://docs.stripe.com/api/v2/money-management/currency-conversions?api-version=preview).
	ForCurrencyConversion *BalanceAvailableForCurrencyConversion `json:"for_currency_conversion,omitempty"`
	// Breakdown of balance by destination.
	NetAvailable []*BalanceInstantAvailableNetAvailable `json:"net_available,omitempty"`
	SourceTypes  map[BalanceSourceType]int64            `json:"source_types,omitempty"`
}
type BalanceInstantAvailableNetAvailableSourceTypes struct {
	// Amount coming from [legacy US ACH payments](https://docs.stripe.com/ach-deprecated).
	BankAccount int64 `json:"bank_account,omitempty"`
	// Amount coming from most payment methods, including cards as well as [non-legacy bank debits](https://docs.stripe.com/payments/bank-debits).
	Card int64 `json:"card,omitempty"`
	// Amount coming from [FPX](https://docs.stripe.com/payments/fpx), a Malaysian payment method.
	FPX int64 `json:"fpx,omitempty"`
}

// Breakdown of balance by destination.
type BalanceInstantAvailableNetAvailable struct {
	// Net balance amount, subtracting fees from platform-set pricing.
	Amount int64 `json:"amount"`
	// ID of the external account for this net balance (not expandable).
	Destination string `json:"destination"`
	// ID of the v2 Payout Method for this net balance (not expandable).
	PayoutMethod string                                          `json:"payout_method,omitempty"`
	SourceTypes  *BalanceInstantAvailableNetAvailableSourceTypes `json:"source_types,omitempty"`
}
type BalanceIssuing struct {
	// Funds that are available for use.
	Available []*BalanceAmount `json:"available"`
}
type BalanceRefundAndDisputePrefundingAvailableSourceTypes struct {
	// Amount coming from [legacy US ACH payments](https://docs.stripe.com/ach-deprecated).
	BankAccount int64 `json:"bank_account,omitempty"`
	// Amount coming from most payment methods, including cards as well as [non-legacy bank debits](https://docs.stripe.com/payments/bank-debits).
	Card int64 `json:"card,omitempty"`
	// Amount coming from [FPX](https://docs.stripe.com/payments/fpx), a Malaysian payment method.
	FPX int64 `json:"fpx,omitempty"`
}

// Funds that are available for use.
type BalanceRefundAndDisputePrefundingAvailable struct {
	// Balance amount.
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency    Currency                                               `json:"currency"`
	SourceTypes *BalanceRefundAndDisputePrefundingAvailableSourceTypes `json:"source_types,omitempty"`
}
type BalanceRefundAndDisputePrefundingPendingSourceTypes struct {
	// Amount coming from [legacy US ACH payments](https://docs.stripe.com/ach-deprecated).
	BankAccount int64 `json:"bank_account,omitempty"`
	// Amount coming from most payment methods, including cards as well as [non-legacy bank debits](https://docs.stripe.com/payments/bank-debits).
	Card int64 `json:"card,omitempty"`
	// Amount coming from [FPX](https://docs.stripe.com/payments/fpx), a Malaysian payment method.
	FPX int64 `json:"fpx,omitempty"`
}

// Funds that are pending
type BalanceRefundAndDisputePrefundingPending struct {
	// Balance amount.
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency    Currency                                             `json:"currency"`
	SourceTypes *BalanceRefundAndDisputePrefundingPendingSourceTypes `json:"source_types,omitempty"`
}
type BalanceRefundAndDisputePrefunding struct {
	// Funds that are available for use.
	Available []*BalanceRefundAndDisputePrefundingAvailable `json:"available"`
	// Funds that are pending
	Pending []*BalanceRefundAndDisputePrefundingPending `json:"pending"`
}
type BalanceRiskReservedAvailableSourceTypes struct {
	// Amount coming from [legacy US ACH payments](https://docs.stripe.com/ach-deprecated).
	BankAccount int64 `json:"bank_account,omitempty"`
	// Amount coming from most payment methods, including cards as well as [non-legacy bank debits](https://docs.stripe.com/payments/bank-debits).
	Card int64 `json:"card,omitempty"`
	// Amount coming from [FPX](https://docs.stripe.com/payments/fpx), a Malaysian payment method.
	FPX int64 `json:"fpx,omitempty"`
}

// Funds that are available for use.
type BalanceRiskReservedAvailable struct {
	// Balance amount.
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency    Currency                                 `json:"currency"`
	SourceTypes *BalanceRiskReservedAvailableSourceTypes `json:"source_types,omitempty"`
}
type BalanceRiskReservedPendingSourceTypes struct {
	// Amount coming from [legacy US ACH payments](https://docs.stripe.com/ach-deprecated).
	BankAccount int64 `json:"bank_account,omitempty"`
	// Amount coming from most payment methods, including cards as well as [non-legacy bank debits](https://docs.stripe.com/payments/bank-debits).
	Card int64 `json:"card,omitempty"`
	// Amount coming from [FPX](https://docs.stripe.com/payments/fpx), a Malaysian payment method.
	FPX int64 `json:"fpx,omitempty"`
}

// Funds that are pending
type BalanceRiskReservedPending struct {
	// Balance amount.
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency    Currency                               `json:"currency"`
	SourceTypes *BalanceRiskReservedPendingSourceTypes `json:"source_types,omitempty"`
}
type BalanceRiskReserved struct {
	// Funds that are available for use.
	Available []*BalanceRiskReservedAvailable `json:"available"`
	// Funds that are pending
	Pending []*BalanceRiskReservedPending `json:"pending"`
}
type BalanceSettlementReservedAvailableSourceTypes struct {
	// Amount coming from [legacy US ACH payments](https://docs.stripe.com/ach-deprecated).
	BankAccount int64 `json:"bank_account,omitempty"`
	// Amount coming from most payment methods, including cards as well as [non-legacy bank debits](https://docs.stripe.com/payments/bank-debits).
	Card int64 `json:"card,omitempty"`
	// Amount coming from [FPX](https://docs.stripe.com/payments/fpx), a Malaysian payment method.
	FPX int64 `json:"fpx,omitempty"`
}

// Funds that are available for use.
type BalanceSettlementReservedAvailable struct {
	// Balance amount.
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency    Currency                                       `json:"currency"`
	SourceTypes *BalanceSettlementReservedAvailableSourceTypes `json:"source_types,omitempty"`
}
type BalanceSettlementReservedPendingSourceTypes struct {
	// Amount coming from [legacy US ACH payments](https://docs.stripe.com/ach-deprecated).
	BankAccount int64 `json:"bank_account,omitempty"`
	// Amount coming from most payment methods, including cards as well as [non-legacy bank debits](https://docs.stripe.com/payments/bank-debits).
	Card int64 `json:"card,omitempty"`
	// Amount coming from [FPX](https://docs.stripe.com/payments/fpx), a Malaysian payment method.
	FPX int64 `json:"fpx,omitempty"`
}

// Funds that are pending
type BalanceSettlementReservedPending struct {
	// Balance amount.
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency    Currency                                     `json:"currency"`
	SourceTypes *BalanceSettlementReservedPendingSourceTypes `json:"source_types,omitempty"`
}
type BalanceSettlementReserved struct {
	// Funds that are available for use.
	Available []*BalanceSettlementReservedAvailable `json:"available"`
	// Funds that are pending
	Pending []*BalanceSettlementReservedPending `json:"pending"`
}
type BalanceTransitBalancesTotalAvailableSourceTypes struct {
	// Amount coming from [legacy US ACH payments](https://docs.stripe.com/ach-deprecated).
	BankAccount int64 `json:"bank_account,omitempty"`
	// Amount coming from most payment methods, including cards as well as [non-legacy bank debits](https://docs.stripe.com/payments/bank-debits).
	Card int64 `json:"card,omitempty"`
	// Amount coming from [FPX](https://docs.stripe.com/payments/fpx), a Malaysian payment method.
	FPX int64 `json:"fpx,omitempty"`
}

// Funds that are available for use.
type BalanceTransitBalancesTotalAvailable struct {
	// Balance amount.
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency    Currency                                         `json:"currency"`
	SourceTypes *BalanceTransitBalancesTotalAvailableSourceTypes `json:"source_types,omitempty"`
}
type BalanceTransitBalancesTotalPendingSourceTypes struct {
	// Amount coming from [legacy US ACH payments](https://docs.stripe.com/ach-deprecated).
	BankAccount int64 `json:"bank_account,omitempty"`
	// Amount coming from most payment methods, including cards as well as [non-legacy bank debits](https://docs.stripe.com/payments/bank-debits).
	Card int64 `json:"card,omitempty"`
	// Amount coming from [FPX](https://docs.stripe.com/payments/fpx), a Malaysian payment method.
	FPX int64 `json:"fpx,omitempty"`
}

// Funds that are pending
type BalanceTransitBalancesTotalPending struct {
	// Balance amount.
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency    Currency                                       `json:"currency"`
	SourceTypes *BalanceTransitBalancesTotalPendingSourceTypes `json:"source_types,omitempty"`
}
type BalanceTransitBalancesTotal struct {
	// Funds that are available for use.
	Available []*BalanceTransitBalancesTotalAvailable `json:"available"`
	// Funds that are pending
	Pending []*BalanceTransitBalancesTotalPending `json:"pending"`
}

// This is an object representing your Stripe balance. You can retrieve it to see
// the balance currently on your Stripe account.
//
// The top-level `available` and `pending` comprise your "payments balance."
//
// Related guide: [Balances and settlement time](https://docs.stripe.com/payments/balances), [Understanding Connect account balances](https://docs.stripe.com/connect/account-balances)
type Balance struct {
	APIResource
	// Available funds that you can transfer or pay out automatically by Stripe or explicitly through the [Transfers API](https://docs.stripe.com/api#transfers) or [Payouts API](https://docs.stripe.com/api#payouts). You can find the available balance for each currency and payment type in the `source_types` property.
	Available []*BalanceAmount `json:"available"`
	// Funds held due to negative balances on connected accounts where [account.controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts. You can find the connect reserve balance for each currency and payment type in the `source_types` property.
	ConnectReserved []*BalanceAmount `json:"connect_reserved,omitempty"`
	// Funds that you can pay out using Instant Payouts.
	InstantAvailable []*BalanceAmount `json:"instant_available,omitempty"`
	Issuing          *BalanceIssuing  `json:"issuing,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Funds that aren't available in the balance yet. You can find the pending balance for each currency and each payment type in the `source_types` property.
	Pending                    []*BalanceAmount                   `json:"pending"`
	RefundAndDisputePrefunding *BalanceRefundAndDisputePrefunding `json:"refund_and_dispute_prefunding,omitempty"`
	RiskReserved               *BalanceRiskReserved               `json:"risk_reserved,omitempty"`
	SettlementReserved         *BalanceSettlementReserved         `json:"settlement_reserved,omitempty"`
	TransitBalancesTotal       *BalanceTransitBalancesTotal       `json:"transit_balances_total,omitempty"`
}
