//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// How Stripe collects payment. With `charge_automatically`, Stripe charges the customer's payment method. With
// `send_invoice`, Stripe emails the invoice and the customer pays it by the due date.
type V2BillingContractBillingSettingsCollectionMethod string

// List of values that V2BillingContractBillingSettingsCollectionMethod can take
const (
	V2BillingContractBillingSettingsCollectionMethodChargeAutomatically V2BillingContractBillingSettingsCollectionMethod = "charge_automatically"
	V2BillingContractBillingSettingsCollectionMethodSendInvoice         V2BillingContractBillingSettingsCollectionMethod = "send_invoice"
)

// The unit of time: `day`, `week`, `month`, or `year`.
type V2BillingContractBillingSettingsInvoiceTimeUntilDueInterval string

// List of values that V2BillingContractBillingSettingsInvoiceTimeUntilDueInterval can take
const (
	V2BillingContractBillingSettingsInvoiceTimeUntilDueIntervalDay   V2BillingContractBillingSettingsInvoiceTimeUntilDueInterval = "day"
	V2BillingContractBillingSettingsInvoiceTimeUntilDueIntervalMonth V2BillingContractBillingSettingsInvoiceTimeUntilDueInterval = "month"
	V2BillingContractBillingSettingsInvoiceTimeUntilDueIntervalWeek  V2BillingContractBillingSettingsInvoiceTimeUntilDueInterval = "week"
	V2BillingContractBillingSettingsInvoiceTimeUntilDueIntervalYear  V2BillingContractBillingSettingsInvoiceTimeUntilDueInterval = "year"
)

// How Stripe calculates tax. With `automatic`, Stripe Tax calculates tax automatically based on the customer's
// information.
type V2BillingContractBillingSettingsTaxType string

// List of values that V2BillingContractBillingSettingsTaxType can take
const (
	V2BillingContractBillingSettingsTaxTypeAutomatic V2BillingContractBillingSettingsTaxType = "automatic"
	V2BillingContractBillingSettingsTaxTypeOff       V2BillingContractBillingSettingsTaxType = "off"
)

// Feedback supplied by the user.
type V2BillingContractCancellationFeedback string

// List of values that V2BillingContractCancellationFeedback can take
const (
	V2BillingContractCancellationFeedbackCustomerService V2BillingContractCancellationFeedback = "customer_service"
	V2BillingContractCancellationFeedbackLowQuality      V2BillingContractCancellationFeedback = "low_quality"
	V2BillingContractCancellationFeedbackMissingFeatures V2BillingContractCancellationFeedback = "missing_features"
	V2BillingContractCancellationFeedbackOther           V2BillingContractCancellationFeedback = "other"
	V2BillingContractCancellationFeedbackSwitchedService V2BillingContractCancellationFeedback = "switched_service"
	V2BillingContractCancellationFeedbackTooComplex      V2BillingContractCancellationFeedback = "too_complex"
	V2BillingContractCancellationFeedbackTooExpensive    V2BillingContractCancellationFeedback = "too_expensive"
	V2BillingContractCancellationFeedbackUnused          V2BillingContractCancellationFeedback = "unused"
)

// Why the contract was canceled or scheduled for cancellation.
type V2BillingContractCancellationReason string

// List of values that V2BillingContractCancellationReason can take
const (
	V2BillingContractCancellationReasonCanceledByRetentionPolicy V2BillingContractCancellationReason = "canceled_by_retention_policy"
	V2BillingContractCancellationReasonCancellationRequested     V2BillingContractCancellationReason = "cancellation_requested"
)

// Whether the customer is up to date with payments for the contract's invoices.
type V2BillingContractCollectionStatus string

// List of values that V2BillingContractCollectionStatus can take
const (
	V2BillingContractCollectionStatusBlocked V2BillingContractCollectionStatus = "blocked"
	V2BillingContractCollectionStatusCurrent V2BillingContractCollectionStatus = "current"
	V2BillingContractCollectionStatusPastDue V2BillingContractCollectionStatus = "past_due"
	V2BillingContractCollectionStatusUnpaid  V2BillingContractCollectionStatus = "unpaid"
)

// The lifecycle status of the contract: `draft`, `active`, `ended`, or `canceled`. Stripe bills the customer only
// while the contract is `active`.
type V2BillingContractStatus string

// List of values that V2BillingContractStatus can take
const (
	V2BillingContractStatusActive   V2BillingContractStatus = "active"
	V2BillingContractStatusCanceled V2BillingContractStatus = "canceled"
	V2BillingContractStatusDraft    V2BillingContractStatus = "draft"
	V2BillingContractStatusEnded    V2BillingContractStatus = "ended"
)

// The reference time that sets the billing times of the contract's recurring prices. For example, a monthly price with
// an anchor on the 15th bills on the 15th of each month. If this is empty, each recurring price term anchors to its
// own start time.
type V2BillingContractBillingCycleAnchor struct {
	// The anchor time. Recurring prices bill at this time of day, on the same day of each interval. For example, a monthly
	// price with an anchor on the 15th bills on the 15th of each month.
	Timestamp time.Time `json:"timestamp"`
}

// How long the customer has to pay an invoice before it's past due. For example, `{interval: "day", interval_count:
// 30}` gives the customer 30 days. Applies when `collection_method` is `send_invoice`.
type V2BillingContractBillingSettingsInvoiceTimeUntilDue struct {
	// The unit of time: `day`, `week`, `month`, or `year`.
	Interval V2BillingContractBillingSettingsInvoiceTimeUntilDueInterval `json:"interval"`
	// The number of units. For example, `30` with an `interval` of `day` is 30 days.
	IntervalCount int64 `json:"interval_count"`
}

// How Stripe calculates tax on the contract's invoices.
type V2BillingContractBillingSettingsTax struct {
	// How Stripe calculates tax. With `automatic`, Stripe Tax calculates tax automatically based on the customer's
	// information.
	Type V2BillingContractBillingSettingsTaxType `json:"type"`
}

// How Stripe creates and collects the contract's invoices, such as the payment method and the tax settings.
type V2BillingContractBillingSettings struct {
	// How Stripe collects payment. With `charge_automatically`, Stripe charges the customer's payment method. With
	// `send_invoice`, Stripe emails the invoice and the customer pays it by the due date.
	CollectionMethod V2BillingContractBillingSettingsCollectionMethod `json:"collection_method"`
	// The ID of the payment method that Stripe charges for the contract's invoices, for example `pm_123`. This is the
	// contract's own payment method, or the customer's default payment method if the contract doesn't set one. Empty if
	// neither is set.
	DefaultPaymentMethod string `json:"default_payment_method,omitempty"`
	// How long the customer has to pay an invoice before it's past due. For example, `{interval: "day", interval_count:
	// 30}` gives the customer 30 days. Applies when `collection_method` is `send_invoice`.
	InvoiceTimeUntilDue *V2BillingContractBillingSettingsInvoiceTimeUntilDue `json:"invoice_time_until_due,omitempty"`
	// The ID of the payment method configuration that controls which payment methods the customer can use to pay
	// invoices, for example `pmc_123`. This is the contract's own configuration, or the one that the contract inherits
	// from the customer or your account.
	PaymentMethodConfiguration string `json:"payment_method_configuration,omitempty"`
	// How Stripe calculates tax on the contract's invoices.
	Tax *V2BillingContractBillingSettingsTax `json:"tax,omitempty"`
}

// When cancellation takes effect.
type V2BillingContractCancellationEffectiveAt struct {
	// The effective timestamp.
	Timestamp time.Time `json:"timestamp"`
}

// When cancellation was requested.
type V2BillingContractCancellationRequestedAt struct {
	// The requested timestamp.
	Timestamp time.Time `json:"timestamp"`
}

// Details around the contract's cancellation, if applicable.
type V2BillingContractCancellation struct {
	// Cancellation comment supplied by the user.
	Comment string `json:"comment,omitempty"`
	// When cancellation takes effect.
	EffectiveAt *V2BillingContractCancellationEffectiveAt `json:"effective_at,omitempty"`
	// Feedback supplied by the user.
	Feedback V2BillingContractCancellationFeedback `json:"feedback,omitempty"`
	// Why the contract was canceled or scheduled for cancellation.
	Reason V2BillingContractCancellationReason `json:"reason,omitempty"`
	// When cancellation was requested.
	RequestedAt *V2BillingContractCancellationRequestedAt `json:"requested_at,omitempty"`
}

// The times at which `collection_status` last changed to each value.
type V2BillingContractCollectionStatusTransitions struct {
	// Time at which `collection_status` last changed to `blocked`, meaning that Stripe couldn't finalize an invoice, so
	// payment collection required a manual action.
	BlockedAt time.Time `json:"blocked_at,omitempty"`
	// Time at which `collection_status` last changed to `current`, meaning that the customer paid all invoices that were
	// due.
	CurrentAt time.Time `json:"current_at,omitempty"`
	// Time at which `collection_status` last changed to `past_due`, meaning that an invoice remained unpaid after a
	// failed payment attempt or after its due date.
	PastDueAt time.Time `json:"past_due_at,omitempty"`
	// Time at which `collection_status` last changed to `unpaid`, meaning that all attempts to collect an invoice failed.
	UnpaidAt time.Time `json:"unpaid_at,omitempty"`
}

// The times at which the contract changed status, for example when it was activated.
type V2BillingContractStatusTransitions struct {
	// Time at which the contract was activated and started billing. Empty while the contract is a `draft`.
	ActivatedAt time.Time `json:"activated_at,omitempty"`
	// Time at which the contract was canceled. Empty if the contract isn't canceled.
	CanceledAt time.Time `json:"canceled_at,omitempty"`
	// Time at which the contract ended because nothing was left to bill. Empty if the contract hasn't ended.
	EndedAt time.Time `json:"ended_at,omitempty"`
}

// A contract is a sales agreement between you and a customer. It records what the customer buys, the price they agreed
// to pay, and how long the agreement lasts.
// You describe the agreement with terms. Each term is one part of the deal. For example, a recurring price term can
// bill 50 seats at $20 per seat each month, a scheduled fee term can bill a $5,000 setup fee in two payments, and a
// pricing override term can give 20% off the seats for the first three months.
// A contract starts in `draft` status, where you can review and change it without billing the customer. When you
// activate it, the status changes to `active` and billing starts. The contract becomes `ended` when nothing is left to
// bill, or `canceled` if you cancel it first.
type V2BillingContract struct {
	APIResource
	// The reference time that sets the billing times of the contract's recurring prices. For example, a monthly price with
	// an anchor on the 15th bills on the 15th of each month. If this is empty, each recurring price term anchors to its
	// own start time.
	BillingCycleAnchor *V2BillingContractBillingCycleAnchor `json:"billing_cycle_anchor,omitempty"`
	// How Stripe creates and collects the contract's invoices, such as the payment method and the tax settings.
	BillingSettings *V2BillingContractBillingSettings `json:"billing_settings,omitempty"`
	// Details around the contract's cancellation, if applicable.
	Cancellation *V2BillingContractCancellation `json:"cancellation"`
	// Whether the customer is up to date with payments for the contract's invoices.
	CollectionStatus V2BillingContractCollectionStatus `json:"collection_status"`
	// The times at which `collection_status` last changed to each value.
	CollectionStatusTransitions *V2BillingContractCollectionStatusTransitions `json:"collection_status_transitions"`
	// Your own reference number for the contract, for example `C-2026-0001`. It's unique among your `draft` and `active`
	// contracts.
	ContractNumber string `json:"contract_number"`
	// Time at which the contract was created.
	Created time.Time `json:"created"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase, for example
	// `usd`. All prices and amounts on the contract use this currency.
	Currency Currency `json:"currency"`
	// The ID of the contract's customer, for example `cus_123`.
	Customer string `json:"customer"`
	// Unique identifier for the contract, for example `cntrct_123`.
	ID string `json:"id"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object.
	Metadata map[string]string `json:"metadata,omitempty"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// The lifecycle status of the contract: `draft`, `active`, `ended`, or `canceled`. Stripe bills the customer only
	// while the contract is `active`.
	Status V2BillingContractStatus `json:"status"`
	// The times at which the contract changed status, for example when it was activated.
	StatusTransitions *V2BillingContractStatusTransitions `json:"status_transitions,omitempty"`
	// The terms of the contract. Each term is one part of the agreement, such as a recurring price or a pricing override.
	// Present only when you include `terms` in the `include` parameter. If the contract has more terms than the response
	// contains, use the List contract terms endpoint to get all terms.
	Terms *V2Page[*V2BillingContractTerm] `json:"terms,omitempty"`
	// The test clock this contract's customer is attached to, if any.
	TestClock string `json:"test_clock,omitempty"`
}
