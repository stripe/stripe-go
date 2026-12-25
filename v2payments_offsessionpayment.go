//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// The code of the error that occurred when validating the current amount details.
type V2PaymentsOffSessionPaymentAmountDetailsErrorCode string

// List of values that V2PaymentsOffSessionPaymentAmountDetailsErrorCode can take
const (
	V2PaymentsOffSessionPaymentAmountDetailsErrorCodeAmountDetailsAmountMismatch                       V2PaymentsOffSessionPaymentAmountDetailsErrorCode = "amount_details_amount_mismatch"
	V2PaymentsOffSessionPaymentAmountDetailsErrorCodeAmountDetailsAmountGreaterThanTaxShippingDiscount V2PaymentsOffSessionPaymentAmountDetailsErrorCode = "amount_details_amount_greater_than_tax_shipping_discount"
)

// The type of account liable for tax.
type V2PaymentsOffSessionPaymentAutomaticTaxLiabilityType string

// List of values that V2PaymentsOffSessionPaymentAutomaticTaxLiabilityType can take
const (
	V2PaymentsOffSessionPaymentAutomaticTaxLiabilityTypeSelf V2PaymentsOffSessionPaymentAutomaticTaxLiabilityType = "self"
)

// The reason why the OffSessionPayment failed.
type V2PaymentsOffSessionPaymentFailureReason string

// List of values that V2PaymentsOffSessionPaymentFailureReason can take
const (
	V2PaymentsOffSessionPaymentFailureReasonCustomerInvalid              V2PaymentsOffSessionPaymentFailureReason = "customer_invalid"
	V2PaymentsOffSessionPaymentFailureReasonExceededRetryWindow          V2PaymentsOffSessionPaymentFailureReason = "exceeded_retry_window"
	V2PaymentsOffSessionPaymentFailureReasonNoValidPaymentMethod         V2PaymentsOffSessionPaymentFailureReason = "no_valid_payment_method"
	V2PaymentsOffSessionPaymentFailureReasonPaymentMethodCurrencyInvalid V2PaymentsOffSessionPaymentFailureReason = "payment_method_currency_invalid"
	V2PaymentsOffSessionPaymentFailureReasonRejectedByPartner            V2PaymentsOffSessionPaymentFailureReason = "rejected_by_partner"
	V2PaymentsOffSessionPaymentFailureReasonRetriesExhausted             V2PaymentsOffSessionPaymentFailureReason = "retries_exhausted"
)

// The type of item. Currently, only `one_time_price` is supported.
type V2PaymentsOffSessionPaymentItemType string

// List of values that V2PaymentsOffSessionPaymentItemType can take
const (
	V2PaymentsOffSessionPaymentItemTypeOneTimePrice V2PaymentsOffSessionPaymentItemType = "one_time_price"
)

// Status of this OffSessionPayment, one of `pending_initial_attempt`, `pending_retry`,
// `processing`, `failed`, `canceled`, `succeeded`, or `paused`.
type V2PaymentsOffSessionPaymentStatus string

// List of values that V2PaymentsOffSessionPaymentStatus can take
const (
	V2PaymentsOffSessionPaymentStatusCanceled              V2PaymentsOffSessionPaymentStatus = "canceled"
	V2PaymentsOffSessionPaymentStatusFailed                V2PaymentsOffSessionPaymentStatus = "failed"
	V2PaymentsOffSessionPaymentStatusPaused                V2PaymentsOffSessionPaymentStatus = "paused"
	V2PaymentsOffSessionPaymentStatusPendingInitialAttempt V2PaymentsOffSessionPaymentStatus = "pending_initial_attempt"
	V2PaymentsOffSessionPaymentStatusPendingRetry          V2PaymentsOffSessionPaymentStatus = "pending_retry"
	V2PaymentsOffSessionPaymentStatusProcessing            V2PaymentsOffSessionPaymentStatus = "processing"
	V2PaymentsOffSessionPaymentStatusSucceeded             V2PaymentsOffSessionPaymentStatus = "succeeded"
)

// Contains information about the error that occurred when validating the current amount details.
// This field populates when the amount details has a validation error that wasn't enforced because the [enforce_arithmetic_validation](https://docs.corp.stripe.com/api/payment_intents/create#create_payment_intent-amount_details-enforce_arithmetic_validation) parameter was set to `false`.
type V2PaymentsOffSessionPaymentAmountDetailsError struct {
	// The code of the error that occurred when validating the current amount details.
	Code V2PaymentsOffSessionPaymentAmountDetailsErrorCode `json:"code,omitempty"`
	// A message providing more details about the error.
	Message string `json:"message,omitempty"`
}

// Contains information about the tax on the item.
type V2PaymentsOffSessionPaymentAmountDetailsLineItemTax struct {
	// Total portion of the amount that is for tax.
	TotalTaxAmount int64 `json:"total_tax_amount,omitempty"`
}

// A list of line items, each containing information about a product in the PaymentIntent. There is a maximum of 100 line items.
type V2PaymentsOffSessionPaymentAmountDetailsLineItem struct {
	// The amount an item was discounted for. Positive integer.
	DiscountAmount int64 `json:"discount_amount,omitempty"`
	// Unique identifier of the product. At most 12 characters long.
	ProductCode string `json:"product_code,omitempty"`
	// Name of the product. At most 100 characters long.
	ProductName string `json:"product_name"`
	// Number of items of the product. Positive integer.
	Quantity int64 `json:"quantity"`
	// Contains information about the tax on the item.
	Tax *V2PaymentsOffSessionPaymentAmountDetailsLineItemTax `json:"tax,omitempty"`
	// Cost of the product. Non-negative integer.
	UnitCost int64 `json:"unit_cost"`
	// Unit of measure for the product. At most 12 characters long.
	UnitOfMeasure string `json:"unit_of_measure,omitempty"`
}

// Contains information about the shipping portion of the amount.
type V2PaymentsOffSessionPaymentAmountDetailsShipping struct {
	// Portion of the amount that is for shipping.
	Amount int64 `json:"amount,omitempty"`
	// The postal code that represents the shipping source.
	FromPostalCode string `json:"from_postal_code,omitempty"`
	// The postal code that represents the shipping destination.
	ToPostalCode string `json:"to_postal_code,omitempty"`
}

// Contains information about the tax portion of the amount.
type V2PaymentsOffSessionPaymentAmountDetailsTax struct {
	// Total portion of the amount that is for tax.
	TotalTaxAmount int64 `json:"total_tax_amount,omitempty"`
}

// Provides industry-specific information about the amount.
type V2PaymentsOffSessionPaymentAmountDetails struct {
	// The amount the total transaction was discounted for.
	DiscountAmount int64 `json:"discount_amount,omitempty"`
	// Contains information about the error that occurred when validating the current amount details.
	// This field populates when the amount details has a validation error that wasn't enforced because the [enforce_arithmetic_validation](https://docs.corp.stripe.com/api/payment_intents/create#create_payment_intent-amount_details-enforce_arithmetic_validation) parameter was set to `false`.
	Error *V2PaymentsOffSessionPaymentAmountDetailsError `json:"error,omitempty"`
	// A list of line items, each containing information about a product in the PaymentIntent. There is a maximum of 100 line items.
	LineItems []*V2PaymentsOffSessionPaymentAmountDetailsLineItem `json:"line_items"`
	// Contains information about the shipping portion of the amount.
	Shipping *V2PaymentsOffSessionPaymentAmountDetailsShipping `json:"shipping,omitempty"`
	// Contains information about the tax portion of the amount.
	Tax *V2PaymentsOffSessionPaymentAmountDetailsTax `json:"tax,omitempty"`
}

// The account liable for tax. Null when automatic tax is disabled; otherwise,
// an object with type set to `self`, indicating the account making the API request.
type V2PaymentsOffSessionPaymentAutomaticTaxLiability struct {
	// The type of account liable for tax.
	Type V2PaymentsOffSessionPaymentAutomaticTaxLiabilityType `json:"type"`
}

// Details about automatic tax calculation.
type V2PaymentsOffSessionPaymentAutomaticTax struct {
	// Whether automatic tax calculation is enabled for this OffSessionPayment.
	Enabled bool `json:"enabled"`
	// The account liable for tax. Null when automatic tax is disabled; otherwise,
	// an object with type set to `self`, indicating the account making the API request.
	Liability *V2PaymentsOffSessionPaymentAutomaticTaxLiability `json:"liability,omitempty"`
}

// The resolved price IDs and quantities in their original order.
type V2PaymentsOffSessionPaymentItemOneTimePriceItem struct {
	// An opaque key for this Price entry, unique within the Off-Session Payment.
	Key string `json:"key"`
	// The ID of the resolved one-time Price.
	Price string `json:"price"`
	// Quantity of this price in the item group.
	Quantity int64 `json:"quantity"`
}

// The persisted one-time prices in this item group.
type V2PaymentsOffSessionPaymentItemOneTimePrice struct {
	// A description of this item group.
	Description string `json:"description,omitempty"`
	// The resolved price IDs and quantities in their original order.
	Items []*V2PaymentsOffSessionPaymentItemOneTimePriceItem `json:"items"`
	// Additional information about this item group.
	Metadata map[string]string `json:"metadata,omitempty"`
}

// The persisted item groups for this OffSessionPayment, in their original order. Null for raw-amount payments.
type V2PaymentsOffSessionPaymentItem struct {
	// The persisted one-time prices in this item group.
	OneTimePrice *V2PaymentsOffSessionPaymentItemOneTimePrice `json:"one_time_price"`
	// The type of item. Currently, only `one_time_price` is supported.
	Type V2PaymentsOffSessionPaymentItemType `json:"type"`
}

// Details about the failure for the latest payment attempt.
type V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsFailureDetails struct {
	// Code for the failure.
	Code string `json:"code,omitempty"`
	// Message describing the failure.
	Message string `json:"message,omitempty"`
}

// Details about the card used for the latest payment attempt.
type V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsPaymentMethodDetailsCard struct {
	// Authorization code returned by the card network.
	AuthorizationCode string `json:"authorization_code,omitempty"`
	// Stripe decline code for the latest payment attempt.
	DeclineCode string `json:"decline_code,omitempty"`
	// Advice code returned by the card network.
	NetworkAdviceCode string `json:"network_advice_code,omitempty"`
	// Decline code returned by the card network.
	NetworkDeclineCode string `json:"network_decline_code,omitempty"`
}

// Details about the payment method for the latest payment attempt.
type V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsPaymentMethodDetails struct {
	// Details about the card used for the latest payment attempt.
	Card *V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsPaymentMethodDetailsCard `json:"card,omitempty"`
}

// Details about Stripe as the processor.
type V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsProcessorDetailsStripe struct {
	// ID of the Charge created for the latest payment attempt.
	Charge string `json:"charge,omitempty"`
}

// Details about the processor for the latest payment attempt.
type V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsProcessorDetails struct {
	// Details about Stripe as the processor.
	Stripe *V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsProcessorDetailsStripe `json:"stripe,omitempty"`
}

// Details from the latest Payment Attempt Record, if one exists.
type V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetails struct {
	// Details about the failure for the latest payment attempt.
	FailureDetails *V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsFailureDetails `json:"failure_details,omitempty"`
	// Details about the payment method for the latest payment attempt.
	PaymentMethodDetails *V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsPaymentMethodDetails `json:"payment_method_details,omitempty"`
	// Details about the processor for the latest payment attempt.
	ProcessorDetails *V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetailsProcessorDetails `json:"processor_details,omitempty"`
}

// Provides industry-specific information about the payment.
type V2PaymentsOffSessionPaymentPaymentDetails struct {
	// A unique value to identify the customer. This field is applicable only for card payments. For card payments, this field is truncated to 25 alphanumeric characters, excluding spaces, before being sent to card networks.
	CustomerReference string `json:"customer_reference,omitempty"`
	// A unique value assigned by the business to identify the transaction. Required for L2 and L3 rates.
	// For Cards, this field is truncated to 25 alphanumeric characters, excluding spaces, before being sent to card networks.
	OrderReference string `json:"order_reference,omitempty"`
}

// Details about the payments orchestration configuration.
type V2PaymentsOffSessionPaymentPaymentsOrchestration struct {
	// True when you want to enable payments orchestration for this off-session payment. False otherwise.
	Enabled bool `json:"enabled"`
}

// Presentment currency configured on the associated FuturePaymentContext, available regardless of payment progress. Null when the context has no Adaptive Pricing configuration.
type V2PaymentsOffSessionPaymentPresentmentDetails struct {
	// Three-letter ISO currency code configured on the associated FuturePaymentContext, in lowercase, for example, cad.
	PresentmentCurrency Currency `json:"presentment_currency"`
}

// Retry configuration and attempts for this OffSessionPayment.
type V2PaymentsOffSessionPaymentRetries struct {
	// Number of authorization attempts so far.
	Attempts int64 `json:"attempts"`
	// Whether Stripe retries this payment if an attempt fails, following the retry settings in your Dashboard. If `false`, the payment fails after a single unsuccessful attempt.
	Enabled bool `json:"enabled"`
	// The pre-configured retry policy to use for the payment.
	RetryPolicy string `json:"retry_policy,omitempty"`
}

// Subtotal and tax for an itemized OffSessionPayment. Null for raw-amount payments.
type V2PaymentsOffSessionPaymentTotalDetails struct {
	// The subtotal of the items, including any inclusive tax and excluding exclusive tax.
	AmountSubtotal Amount `json:"amount_subtotal"`
	// The calculated tax amount, including zero. Null when automatic tax was disabled.
	AmountTax Amount `json:"amount_tax,omitempty"`
}

// The data that automatically creates a Transfer after the payment finalizes. Learn more about the use case for [connected accounts](https://docs.stripe.com/payments/connected-accounts).
type V2PaymentsOffSessionPaymentTransferData struct {
	// The amount transferred to the destination account. This transfer will occur
	// automatically after the payment succeeds. If no amount is specified, by default
	// the entire payment amount is transferred to the destination account. The amount
	// must be less than or equal to the
	// [amount_requested](https://docs.stripe.com/api/v2/off-session-payments/object?api-version=2025-05-28.preview#v2_off_session_payment_object-amount_requested),
	// and must be a positive integer representing how much to transfer in the smallest
	// currency unit (e.g., 100 cents to charge $1.00).
	Amount int64 `json:"amount,omitempty"`
	// The account (if any) that the payment is attributed to for tax reporting, and
	// where funds from the payment are transferred to after payment success.
	Destination string `json:"destination"`
}

// An OffSessionPayment allows you to create your own payment flow for recurring and unscheduled payments. In a single API request, you can
// initiate a payment and leverage Stripe's AI-powered [Smart Retries](https://docs.stripe.com/payments/off-session-payments/smart-retries)
// to choose the best times to retry failures to increase the chance of a successful payment.
// To properly interface with OffSessionPayments, we recommend setting up an event destination to listen to webhook notifications, as the
// OffSessionPayment will transition through its lifecycle asynchronously.
// Related guide: [Off-Session Payments API](https://docs.stripe.com/payments/off-session-payments).
type V2PaymentsOffSessionPayment struct {
	APIResource
	// Provides industry-specific information about the amount.
	AmountDetails *V2PaymentsOffSessionPaymentAmountDetails `json:"amount_details,omitempty"`
	// The total amount to collect, including tax when applicable.
	AmountTotal Amount `json:"amount_total"`
	// The application associated with this OffSessionPayment.
	Application string `json:"application,omitempty"`
	// The amount of the application fee requested to be applied to the payment.
	ApplicationFeeAmountRequested Amount `json:"application_fee_amount_requested,omitempty"`
	// Details about automatic tax calculation.
	AutomaticTax *V2PaymentsOffSessionPaymentAutomaticTax `json:"automatic_tax,omitempty"`
	// Creation time of the OffSessionPayment. Represented as a RFC 3339 date & time UTC
	// value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Created time.Time `json:"created"`
	// Three-letter ISO currency code, in lowercase.
	Currency Currency `json:"currency"`
	// ID of the Customer to which this OffSessionPayment belongs, if one exists.
	Customer string `json:"customer,omitempty"`
	// ID of the Account representing the customer to which this OffSessionPayment belongs, if one exists.
	CustomerAccount string `json:"customer_account,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description,omitempty"`
	// The reason why the OffSessionPayment failed.
	FailureReason V2PaymentsOffSessionPaymentFailureReason `json:"failure_reason,omitempty"`
	// ID of the FuturePaymentContext associated with this OffSessionPayment, if one exists.
	FuturePaymentContext string `json:"future_payment_context,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// The persisted item groups for this OffSessionPayment, in their original order. Null for raw-amount payments.
	Items []*V2PaymentsOffSessionPaymentItem `json:"items,omitempty"`
	// Payment attempt record for the latest attempt, if one exists.
	LatestPaymentAttemptRecord string `json:"latest_payment_attempt_record,omitempty"`
	// Details from the latest Payment Attempt Record, if one exists.
	LatestPaymentAttemptRecordDetails *V2PaymentsOffSessionPaymentLatestPaymentAttemptRecordDetails `json:"latest_payment_attempt_record_details,omitempty"`
	// Has the value true if the object exists in live mode or the value false if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can
	// attach to an object. This can be useful for storing additional information about
	// the object in a structured format. Learn more about
	// [storing information in metadata](https://docs.stripe.com/payments/payment-intents#storing-information-in-metadata).
	Metadata map[string]string `json:"metadata"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// The account (if any) for which the funds of the OffSessionPayment are intended.
	OnBehalfOf string `json:"on_behalf_of,omitempty"`
	// Provides industry-specific information about the payment.
	PaymentDetails *V2PaymentsOffSessionPaymentPaymentDetails `json:"payment_details,omitempty"`
	// ID of the payment method used in this OffSessionPayment.
	PaymentMethod string `json:"payment_method"`
	// Payment record associated with the OffSessionPayment.
	PaymentRecord string `json:"payment_record,omitempty"`
	// Details about the payments orchestration configuration.
	PaymentsOrchestration *V2PaymentsOffSessionPaymentPaymentsOrchestration `json:"payments_orchestration"`
	// Presentment currency configured on the associated FuturePaymentContext, available regardless of payment progress. Null when the context has no Adaptive Pricing configuration.
	PresentmentDetails *V2PaymentsOffSessionPaymentPresentmentDetails `json:"presentment_details,omitempty"`
	// Retry configuration and attempts for this OffSessionPayment.
	Retries *V2PaymentsOffSessionPaymentRetries `json:"retries"`
	// Text that appears on the customer's statement as the statement descriptor for a
	// non-card charge. This value overrides the account's default statement descriptor.
	// For information about requirements, including the 22-character limit, see the
	// [Statement Descriptor docs](https://docs.stripe.com/get-started/account/statement-descriptors).
	StatementDescriptor string `json:"statement_descriptor,omitempty"`
	// Provides information about a card charge. Concatenated to the account's
	// [statement descriptor prefix](https://docs.stripe.com/get-started/account/statement-descriptors#static)
	// to form the complete statement descriptor that appears on the customer's statement.
	StatementDescriptorSuffix string `json:"statement_descriptor_suffix,omitempty"`
	// Status of this OffSessionPayment, one of `pending_initial_attempt`, `pending_retry`,
	// `processing`, `failed`, `canceled`, `succeeded`, or `paused`.
	Status V2PaymentsOffSessionPaymentStatus `json:"status"`
	// Provides a way to schedule deferred payments for cards and debits, in YYYY-MM-DD format.
	TargetDate string `json:"target_date,omitempty"`
	// Test clock that can be used to advance the retry attempts in a sandbox.
	TestClock string `json:"test_clock,omitempty"`
	// Subtotal and tax for an itemized OffSessionPayment. Null for raw-amount payments.
	TotalDetails *V2PaymentsOffSessionPaymentTotalDetails `json:"total_details,omitempty"`
	// The data that automatically creates a Transfer after the payment finalizes. Learn more about the use case for [connected accounts](https://docs.stripe.com/payments/connected-accounts).
	TransferData *V2PaymentsOffSessionPaymentTransferData `json:"transfer_data,omitempty"`
}
