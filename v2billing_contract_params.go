//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"github.com/shopspring/decimal"
	"time"
)

// Returns a list of your contracts, with the most recently created contracts first. To get the contracts of one
// customer, pass the customer's ID in `customer`.
// By default, the response doesn't contain the terms or billing settings of the contracts. To get them, pass `terms`
// or `billing_settings` in the `include` parameter.
type V2BillingContractListParams struct {
	Params `form:"*"`
	// Only return contracts for this customer, for example `cus_123`.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Extra data to add to the response. The response doesn't contain the contract's terms or billing settings unless you
	// include them. For example, pass `include: ["terms"]` to get the terms.
	Include []*string `form:"include" json:"include,omitempty"`
	// The maximum number of contracts to return on one page.
	Limit *int64 `form:"limit" json:"limit,omitempty"`
}

// Calendar values for the anchor, for example `{day_of_month: 1}` to bill on the first day of each month. Required
// when `type` is `config`.
type V2BillingContractBillingCycleAnchorConfigParams struct {
	// The day of the month to bill on, from 1 to 31. In months with fewer days, Stripe bills on the last day of the
	// month. For example, `31` bills on February 28 in a non-leap year.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day to bill at, from 0 to 23, in UTC.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour to bill at, from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month of the year to bill on, from 1 (January) to 12 (December). Use this for yearly prices.
	MonthOfYear *int64 `form:"month_of_year" json:"month_of_year,omitempty"`
	// The second of the minute to bill at, from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// The reference time that sets the billing times of the contract's recurring prices. For example, use `{type:
// "config", config: {day_of_month: 1}}` to bill on the first day of each month. If you omit it, each recurring price
// term bills from its own start time. The anchor applies to all `recurring_price` terms of the contract.
type V2BillingContractBillingCycleAnchorParams struct {
	// Calendar values for the anchor, for example `{day_of_month: 1}` to bill on the first day of each month. Required
	// when `type` is `config`.
	Config *V2BillingContractBillingCycleAnchorConfigParams `form:"config" json:"config,omitempty"`
	// The exact anchor time. It must be within one billing interval of the contract's start. Required when `type` is
	// `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How you set the anchor: `timestamp` for an exact time, or `config` for calendar values.
	Type *string `form:"type" json:"type"`
}

// How long the customer has to pay an invoice before it's past due. For example, `{interval: "day", interval_count:
// 30}` gives the customer 30 days. You can set this only when `collection_method` is `send_invoice`.
type V2BillingContractBillingSettingsInvoiceTimeUntilDueParams struct {
	// The unit of time: `day`, `week`, `month`, or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of units. For example, `30` with an `interval` of `day` is 30 days.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// How Stripe calculates tax on the contract's invoices. For example, use `{type: "automatic"}` to let Stripe Tax
// calculate tax. Defaults to `off` when omitted.
type V2BillingContractBillingSettingsTaxParams struct {
	// How Stripe calculates tax. Use `automatic` to let Stripe Tax calculate tax based on the customer's information.
	Type *string `form:"type" json:"type"`
}

// Customize how Stripe calculates and collects the contract's invoices. All settings are optional. If you omit
// `collection_method`, Stripe charges the customer's payment method automatically (`charge_automatically`). Settings
// that you omit fall back to the defaults of the customer and your account, where they apply. If you omit `tax`,
// Stripe doesn't calculate tax (`off`).
type V2BillingContractBillingSettingsParams struct {
	// How Stripe collects payment. With `charge_automatically`, Stripe charges the customer's payment method, so the
	// contract or the customer must have a default payment method. With `send_invoice`, Stripe emails the invoice and the
	// customer pays it by the due date. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// The ID of the payment method to charge for the contract's invoices, for example `pm_123`. To fall back to the
	// customer's default payment method, set this to `null` or an empty string. Omitted values stay unchanged.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// How long the customer has to pay an invoice before it's past due. For example, `{interval: "day", interval_count:
	// 30}` gives the customer 30 days. You can set this only when `collection_method` is `send_invoice`.
	InvoiceTimeUntilDue *V2BillingContractBillingSettingsInvoiceTimeUntilDueParams `form:"invoice_time_until_due" json:"invoice_time_until_due,omitempty"`
	// The ID of a payment method configuration, for example `pmc_123`. It controls which payment methods the customer can
	// use to pay invoices. To fall back to the customer's setting or your account's default, set this to `null` or an
	// empty string.
	PaymentMethodConfiguration *string `form:"payment_method_configuration" json:"payment_method_configuration,omitempty"`
	// How Stripe calculates tax on the contract's invoices. For example, use `{type: "automatic"}` to let Stripe Tax
	// calculate tax. Defaults to `off` when omitted.
	Tax *V2BillingContractBillingSettingsTaxParams `form:"tax" json:"tax,omitempty"`
}

// The terms that the rule names, by ID or `lookup_key`. For example, `[{type: "lookup_key", lookup_key: "seats"}]`.
// Each entry must name a `recurring_price` or `scheduled_fee` term. A pricing override can't apply to another pricing
// override. If you omit it, the rule selects all `recurring_price` and `scheduled_fee` terms.
type V2BillingContractTermPricingOverrideCriterionTermParams struct {
	// The ID of the term, for example `ctrm_123`. Required when `type` is `id`.
	ID *string `form:"id" json:"id,omitempty"`
	// The `lookup_key` of the term, for example `seats`. Required when `type` is `lookup_key`.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// How you identify the term: `id` or `lookup_key`.
	Type *string `form:"type" json:"type"`
}

// Rules that choose which terms the override applies to. For example, `[{type: "include", terms: [{type:
// "lookup_key", lookup_key: "seats"}]}]` applies the override to the term with the lookup key `seats` only. If you
// omit it, the override applies to all `recurring_price` and `scheduled_fee` terms on the contract. You can't change
// it after you create the term.
type V2BillingContractTermPricingOverrideCriterionParams struct {
	// The terms that the rule names, by ID or `lookup_key`. For example, `[{type: "lookup_key", lookup_key: "seats"}]`.
	// Each entry must name a `recurring_price` or `scheduled_fee` term. A pricing override can't apply to another pricing
	// override. If you omit it, the rule selects all `recurring_price` and `scheduled_fee` terms.
	Terms []*V2BillingContractTermPricingOverrideCriterionTermParams `form:"terms" json:"terms,omitempty"`
	// Whether the rule selects terms (`include`) or removes them from the selection (`exclude`).
	Type *string `form:"type" json:"type"`
}

// When the override stops changing prices. For example, to give a discount for the first three months, set a
// timestamp three months after `starts_at`. If you omit it, the override is open-ended.
type V2BillingContractTermPricingOverrideEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// How much to multiply the price by. Required when `type` is `multiply`. You can't change it after you create the
// term.
type V2BillingContractTermPricingOverrideMultiplyParams struct {
	// The number to multiply the original price by, as a decimal string. For example, `"0.85"` gives 15% off, `"1.1"`
	// adds 10%, and `"0"` makes the item free. Must not be negative.
	Factor *decimal.Decimal `form:"factor" json:"factor"`
}

// The price tiers, from the lowest quantity to the highest. Leave out `up_to` on the last tier.
type V2BillingContractTermPricingOverrideOverwriteTierParams struct {
	// A fixed amount for the tier in the smallest currency unit, as a decimal string. With `graduated`, Stripe adds the
	// flat amount of each tier that the quantity reaches. With `volume`, Stripe adds only the flat amount of the selected
	// tier. Must not be negative.
	FlatAmountDecimal *decimal.Decimal `form:"flat_amount_decimal" json:"flat_amount_decimal,omitempty"`
	// The price of each unit in this tier in the smallest currency unit, as a decimal string. Must not be negative.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
	// The largest quantity in this tier, as a positive whole number. The tier includes this quantity. Leave it out on the
	// last tier, which has no upper limit.
	UpTo *int64 `form:"up_to" json:"up_to,string,omitempty"`
}

// The new price. Required when `type` is `overwrite`. You can't change it after you create the term.
type V2BillingContractTermPricingOverrideOverwriteParams struct {
	// How the new price calculates the amount. With `per_unit`, each unit costs `unit_amount_decimal`. With `tiered`, the
	// price depends on the quantity, as set in `tiers`.
	BillingScheme *string `form:"billing_scheme" json:"billing_scheme,omitempty"`
	// The price tiers, from the lowest quantity to the highest. Leave out `up_to` on the last tier.
	Tiers []*V2BillingContractTermPricingOverrideOverwriteTierParams `form:"tiers" json:"tiers,omitempty"`
	// How Stripe uses `tiers`: `graduated` or `volume`. Required when `billing_scheme` is `tiered`. For more information,
	// see [tiered pricing](https://docs.stripe.com/docs/subscriptions/pricing-models/tiered-pricing).
	TiersMode *string `form:"tiers_mode" json:"tiers_mode,omitempty"`
	// The new price of one unit in the smallest currency unit, as a decimal string. For example, `"1500"` in `usd` is
	// $15.00 per unit. Must not be negative.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// When the override starts to change prices. Use `now` or `timestamp`.
type V2BillingContractTermPricingOverrideStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Details of the pricing override. Required when `type` is `pricing_override`.
type V2BillingContractTermPricingOverrideParams struct {
	// Rules that choose which terms the override applies to. For example, `[{type: "include", terms: [{type:
	// "lookup_key", lookup_key: "seats"}]}]` applies the override to the term with the lookup key `seats` only. If you
	// omit it, the override applies to all `recurring_price` and `scheduled_fee` terms on the contract. You can't change
	// it after you create the term.
	Criteria []*V2BillingContractTermPricingOverrideCriterionParams `form:"criteria" json:"criteria,omitempty"`
	// When the override stops changing prices. For example, to give a discount for the first three months, set a
	// timestamp three months after `starts_at`. If you omit it, the override is open-ended.
	EndsAt *V2BillingContractTermPricingOverrideEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// How much to multiply the price by. Required when `type` is `multiply`. You can't change it after you create the
	// term.
	Multiply *V2BillingContractTermPricingOverrideMultiplyParams `form:"multiply" json:"multiply,omitempty"`
	// The new price. Required when `type` is `overwrite`. You can't change it after you create the term.
	Overwrite *V2BillingContractTermPricingOverrideOverwriteParams `form:"overwrite" json:"overwrite,omitempty"`
	// Decides which override wins when more than one override applies to the same term at the same time. Lower numbers
	// win, so `1` wins over `50`. Must be from 0 to 100. If you omit it, Stripe treats the override as having the lowest
	// priority: it loses to any override that has a priority. Overrides don't combine: only the winning override changes
	// the price. You can't change it after you create the term.
	Priority *int64 `form:"priority" json:"priority,omitempty"`
	// When the override starts to change prices. Use `now` or `timestamp`.
	StartsAt *V2BillingContractTermPricingOverrideStartsAtParams `form:"starts_at" json:"starts_at"`
	// How the override changes the price: `multiply` or `overwrite`. You must also send the attribute with the same name.
	// You can't change it after you create the term.
	Type *string `form:"type" json:"type"`
}

// When the term ends. If you omit it, the term is open-ended and continues until you manually end it or cancel the
// contract.
type V2BillingContractTermRecurringPriceEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// When the term starts. Use `now` to start at the current time, or `timestamp` to start at a specific time.
type V2BillingContractTermRecurringPriceStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Details of the recurring price. Required when `type` is `recurring_price`.
type V2BillingContractTermRecurringPriceParams struct {
	// When the term ends. If you omit it, the term is open-ended and continues until you manually end it or cancel the
	// contract.
	EndsAt *V2BillingContractTermRecurringPriceEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// The ID of a recurring price, for example `price_123`. The price sets the amount and the billing interval, such as
	// $20 per seat each month. The price must support the contract's currency. You can't change the price after you
	// create the term. To bill a different price, add a new term and end this one.
	Price *string `form:"price" json:"price"`
	// The number of units, for example `"50"` for 50 seats. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// When the term starts. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	StartsAt *V2BillingContractTermRecurringPriceStartsAtParams `form:"starts_at" json:"starts_at"`
}

// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
type V2BillingContractTermScheduledFeeBillScheduleCustomBillAtParams struct {
	// The timestamp at which the entry should be billed. Required if `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the bill time. Use `now` to bill at the current time, or `timestamp` to bill at a specific time.
	Type *string `form:"type" json:"type"`
}

// The payments, from 1 to 10. Each payment has an amount and a bill time.
type V2BillingContractTermScheduledFeeBillScheduleCustomParams struct {
	// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
	// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
	BillAt *V2BillingContractTermScheduledFeeBillScheduleCustomBillAtParams `form:"bill_at" json:"bill_at"`
	// The number of units, as a decimal string. Must be greater than zero. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// The price of one unit in the smallest currency unit, as a decimal string. For example, `"250000"` in `usd` is
	// $2,500.00. Must be greater than zero.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal"`
}

// The payments of the fee, with the amount and bill time of each.
type V2BillingContractTermScheduledFeeBillScheduleParams struct {
	// The payments, from 1 to 10. Each payment has an amount and a bill time.
	Custom []*V2BillingContractTermScheduledFeeBillScheduleCustomParams `form:"custom" json:"custom,omitempty"`
	// The kind of schedule. Use `custom` and list each payment in `custom`.
	Type *string `form:"type" json:"type"`
}

// The exclusive end of the service period. Must be after `starts_at`.
type V2BillingContractTermScheduledFeeServicePeriodEndsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The inclusive start of the service period.
type V2BillingContractTermScheduledFeeServicePeriodStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
// this period on the invoice and uses it for revenue recognition.
type V2BillingContractTermScheduledFeeServicePeriodParams struct {
	// The exclusive end of the service period. Must be after `starts_at`.
	EndsAt *V2BillingContractTermScheduledFeeServicePeriodEndsAtParams `form:"ends_at" json:"ends_at"`
	// The inclusive start of the service period.
	StartsAt *V2BillingContractTermScheduledFeeServicePeriodStartsAtParams `form:"starts_at" json:"starts_at"`
}

// Details of the scheduled fee. Required when `type` is `scheduled_fee`.
type V2BillingContractTermScheduledFeeParams struct {
	// The payments of the fee, with the amount and bill time of each.
	BillSchedule *V2BillingContractTermScheduledFeeBillScheduleParams `form:"bill_schedule" json:"bill_schedule"`
	// The ID of the product to bill, for example `prod_123`. You can't change the product after you create the term.
	Product *string `form:"product" json:"product"`
	// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
	// this period on the invoice and uses it for revenue recognition.
	ServicePeriod *V2BillingContractTermScheduledFeeServicePeriodParams `form:"service_period" json:"service_period,omitempty"`
}

// When the commitment ends. Omission means no end.
type V2BillingContractTermTimeCommitmentEndsAtParams struct {
	// The end timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `ends_at`.
	Type *string `form:"type" json:"type"`
}

// Required when `type` is `notice_period`.
type V2BillingContractTermTimeCommitmentNoticePeriodParams struct {
	// The interval type of notice period commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the notice period. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Required when `type` is `recurring_interval`.
type V2BillingContractTermTimeCommitmentRecurringIntervalParams struct {
	// The interval type of recurring interval commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the recurring interval. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// When the commitment starts.
type V2BillingContractTermTimeCommitmentStartsAtParams struct {
	// The start timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `starts_at`.
	Type *string `form:"type" json:"type"`
}

// Required when `type` is `time_commitment`.
type V2BillingContractTermTimeCommitmentParams struct {
	// When the commitment ends. Omission means no end.
	EndsAt *V2BillingContractTermTimeCommitmentEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// Required when `type` is `notice_period`.
	NoticePeriod *V2BillingContractTermTimeCommitmentNoticePeriodParams `form:"notice_period" json:"notice_period,omitempty"`
	// Required when `type` is `recurring_interval`.
	RecurringInterval *V2BillingContractTermTimeCommitmentRecurringIntervalParams `form:"recurring_interval" json:"recurring_interval,omitempty"`
	// When the commitment starts.
	StartsAt *V2BillingContractTermTimeCommitmentStartsAtParams `form:"starts_at" json:"starts_at"`
	// The type of cancellation restriction to impose.
	Type *string `form:"type" json:"type"`
}

// The terms of the agreement. Each term is one part of the deal. For example, to bill 50 seats at a monthly price for
// one year with 20% off the first three months, send two terms: a `recurring_price` term with a `quantity` of `"50"`
// that ends one year after it starts, and a `pricing_override` term of type `multiply` with a `factor` of `"0.8"`
// that ends three months after it starts. You can add, change, and remove terms later with the Update contract
// endpoint.
type V2BillingContractTermParams struct {
	// Your own unique name for the term, for example `platform_fee`. It must be unique among all terms on the contract.
	// You can use it instead of the term ID to refer to the term in later requests, such as in an `update_term` action or
	// in pricing override `criteria`. You can't change it after you create the term.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Details of the pricing override. Required when `type` is `pricing_override`.
	PricingOverride *V2BillingContractTermPricingOverrideParams `form:"pricing_override" json:"pricing_override,omitempty"`
	// Details of the recurring price. Required when `type` is `recurring_price`.
	RecurringPrice *V2BillingContractTermRecurringPriceParams `form:"recurring_price" json:"recurring_price,omitempty"`
	// Details of the scheduled fee. Required when `type` is `scheduled_fee`.
	ScheduledFee *V2BillingContractTermScheduledFeeParams `form:"scheduled_fee" json:"scheduled_fee,omitempty"`
	// Required when `type` is `time_commitment`.
	TimeCommitment *V2BillingContractTermTimeCommitmentParams `form:"time_commitment" json:"time_commitment,omitempty"`
	// The kind of term. You must also send the attribute with the same name. For example, if `type` is `scheduled_fee`,
	// send `scheduled_fee`. You can't change it after you create the term.
	Type *string `form:"type" json:"type"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2BillingContractTermParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Creates a contract in `draft` status.
// A contract records what you agreed to sell a customer: which prices they pay, how much, and for how long. You
// describe the agreement with `terms`, and each term is one part of the deal. For example, a contract can have three
// terms: a `recurring_price` term that bills 50 seats of a monthly price for one year, a `scheduled_fee` term that
// bills a one-time setup fee, and a `pricing_override` term of type `multiply` that gives the customer 20% off for
// the first three months.
// A draft contract doesn't bill the customer. You can review it, change it, or delete it. When it's ready, activate
// it to start billing.
type V2BillingContractParams struct {
	Params `form:"*"`
	// Changes to the contract's terms. Stripe applies all actions together: if one action fails, Stripe applies none of
	// them. For example, to add 10 seats and end a pricing override term early in one request, send two `update_term`
	// actions: one that sets the seat term's `recurring_price.quantity` to the new total, and one that sets the pricing
	// override term's `pricing_override.ends_at` to `{type: "now"}`.
	Actions []*V2BillingContractActionParams `form:"actions" json:"actions,omitempty"`
	// The reference time that sets the billing times of the contract's recurring prices. For example, use `{type:
	// "config", config: {day_of_month: 1}}` to bill on the first day of each month. If you omit it, each recurring price
	// term bills from its own start time. The anchor applies to all `recurring_price` terms of the contract.
	BillingCycleAnchor *V2BillingContractBillingCycleAnchorParams `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Customize how Stripe calculates and collects the contract's invoices. All settings are optional. If you omit
	// `collection_method`, Stripe charges the customer's payment method automatically (`charge_automatically`). Settings
	// that you omit fall back to the defaults of the customer and your account, where they apply. If you omit `tax`,
	// Stripe doesn't calculate tax (`off`).
	BillingSettings *V2BillingContractBillingSettingsParams `form:"billing_settings" json:"billing_settings,omitempty"`
	// Update scheduled cancellation. Applies before term actions.
	Cancellation *V2BillingContractCancellationParams `form:"cancellation" json:"cancellation,omitempty"`
	// Your own reference number for the contract, for example `C-2026-0001`. It must be unique among your `draft` and
	// `active` contracts. When a contract ends or is canceled, you can use its number again. Maximum length of 200
	// characters.
	ContractNumber *string `form:"contract_number" json:"contract_number,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase, for example
	// `usd`. All prices on the contract must support this currency. You can't change it later.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The contract's customer ID, for example `cus_123`.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Extra data to add to the response. The response doesn't contain the contract's terms or billing settings unless you
	// include them. For example, pass `include: ["terms"]` to get the terms.
	Include []*string `form:"include" json:"include,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object. To remove a key, set its value to `null`. Omitted keys stay unchanged.
	Metadata map[string]*string `form:"metadata" json:"metadata,omitempty"`
	// The terms of the agreement. Each term is one part of the deal. For example, to bill 50 seats at a monthly price for
	// one year with 20% off the first three months, send two terms: a `recurring_price` term with a `quantity` of `"50"`
	// that ends one year after it starts, and a `pricing_override` term of type `multiply` with a `factor` of `"0.8"`
	// that ends three months after it starts. You can add, change, and remove terms later with the Update contract
	// endpoint.
	Terms []*V2BillingContractTermParams `form:"terms" json:"terms,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2BillingContractParams) AddMetadata(key string, value *string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]*string)
	}

	p.Metadata[key] = value
}

// The terms that the rule names, by ID or `lookup_key`. For example, `[{type: "lookup_key", lookup_key: "seats"}]`.
// Each entry must name a `recurring_price` or `scheduled_fee` term. A pricing override can't apply to another pricing
// override. If you omit it, the rule selects all `recurring_price` and `scheduled_fee` terms.
type V2BillingContractActionAddTermPricingOverrideCriterionTermParams struct {
	// The ID of the term, for example `ctrm_123`. Required when `type` is `id`.
	ID *string `form:"id" json:"id,omitempty"`
	// The `lookup_key` of the term, for example `seats`. Required when `type` is `lookup_key`.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// How you identify the term: `id` or `lookup_key`.
	Type *string `form:"type" json:"type"`
}

// Rules that choose which terms the override applies to. For example, `[{type: "include", terms: [{type:
// "lookup_key", lookup_key: "seats"}]}]` applies the override to the term with the lookup key `seats` only. If you
// omit it, the override applies to all `recurring_price` and `scheduled_fee` terms on the contract. You can't change
// it after you create the term.
type V2BillingContractActionAddTermPricingOverrideCriterionParams struct {
	// The terms that the rule names, by ID or `lookup_key`. For example, `[{type: "lookup_key", lookup_key: "seats"}]`.
	// Each entry must name a `recurring_price` or `scheduled_fee` term. A pricing override can't apply to another pricing
	// override. If you omit it, the rule selects all `recurring_price` and `scheduled_fee` terms.
	Terms []*V2BillingContractActionAddTermPricingOverrideCriterionTermParams `form:"terms" json:"terms,omitempty"`
	// Whether the rule selects terms (`include`) or removes them from the selection (`exclude`).
	Type *string `form:"type" json:"type"`
}

// When the override stops changing prices. For example, to give a discount for the first three months, set a
// timestamp three months after `starts_at`. If you omit it, the override has no end date.
type V2BillingContractActionAddTermPricingOverrideEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// How much to multiply the price by. Required when `type` is `multiply`. You can't change it after you create the
// term.
type V2BillingContractActionAddTermPricingOverrideMultiplyParams struct {
	// The number to multiply the original price by, as a decimal string. For example, `"0.85"` gives 15% off, `"1.1"`
	// adds 10%, and `"0"` makes the item free. Must not be negative.
	Factor *decimal.Decimal `form:"factor" json:"factor"`
}

// The price tiers, from the lowest quantity to the highest. Leave out `up_to` on the last tier.
type V2BillingContractActionAddTermPricingOverrideOverwriteTierParams struct {
	// A fixed amount for the tier in the smallest currency unit, as a decimal string. With `graduated`, Stripe adds the
	// flat amount of each tier that the quantity reaches. With `volume`, Stripe adds only the flat amount of the selected
	// tier. Must not be negative.
	FlatAmountDecimal *decimal.Decimal `form:"flat_amount_decimal" json:"flat_amount_decimal,omitempty"`
	// The price of each unit in this tier in the smallest currency unit, as a decimal string. Must not be negative.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
	// The largest quantity in this tier, as a positive whole number. The tier includes this quantity. Leave it out on the
	// last tier, which has no upper limit.
	UpTo *int64 `form:"up_to" json:"up_to,string,omitempty"`
}

// The new price. Required when `type` is `overwrite`. You can't change it after you create the term.
type V2BillingContractActionAddTermPricingOverrideOverwriteParams struct {
	// How the new price calculates the amount. With `per_unit`, each unit costs `unit_amount_decimal`. With `tiered`, the
	// price depends on the quantity, as set in `tiers`.
	BillingScheme *string `form:"billing_scheme" json:"billing_scheme,omitempty"`
	// The price tiers, from the lowest quantity to the highest. Leave out `up_to` on the last tier.
	Tiers []*V2BillingContractActionAddTermPricingOverrideOverwriteTierParams `form:"tiers" json:"tiers,omitempty"`
	// How Stripe uses `tiers`: `graduated` or `volume`. Required when `billing_scheme` is `tiered`. For more information,
	// see [tiered pricing](https://docs.stripe.com/docs/subscriptions/pricing-models/tiered-pricing).
	TiersMode *string `form:"tiers_mode" json:"tiers_mode,omitempty"`
	// The new price of one unit in the smallest currency unit, as a decimal string. For example, `"1500"` in `usd` is
	// $15.00 per unit. Must not be negative.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// When the override starts to change prices. Use `now` or `timestamp`.
type V2BillingContractActionAddTermPricingOverrideStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Details of the pricing override. Required when `type` is `pricing_override`.
type V2BillingContractActionAddTermPricingOverrideParams struct {
	// Rules that choose which terms the override applies to. For example, `[{type: "include", terms: [{type:
	// "lookup_key", lookup_key: "seats"}]}]` applies the override to the term with the lookup key `seats` only. If you
	// omit it, the override applies to all `recurring_price` and `scheduled_fee` terms on the contract. You can't change
	// it after you create the term.
	Criteria []*V2BillingContractActionAddTermPricingOverrideCriterionParams `form:"criteria" json:"criteria,omitempty"`
	// When the override stops changing prices. For example, to give a discount for the first three months, set a
	// timestamp three months after `starts_at`. If you omit it, the override has no end date.
	EndsAt *V2BillingContractActionAddTermPricingOverrideEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// How much to multiply the price by. Required when `type` is `multiply`. You can't change it after you create the
	// term.
	Multiply *V2BillingContractActionAddTermPricingOverrideMultiplyParams `form:"multiply" json:"multiply,omitempty"`
	// The new price. Required when `type` is `overwrite`. You can't change it after you create the term.
	Overwrite *V2BillingContractActionAddTermPricingOverrideOverwriteParams `form:"overwrite" json:"overwrite,omitempty"`
	// Decides which override wins when more than one override applies to the same term at the same time. Lower numbers
	// win, so `1` wins over `50`. Must be from 0 to 100. If you omit it, Stripe treats the override as having the lowest
	// priority: it loses to any override that has a priority. Overrides don't combine: only the winning override changes
	// the price. You can't change it after you create the term.
	Priority *int64 `form:"priority" json:"priority,omitempty"`
	// When the override starts to change prices. Use `now` or `timestamp`.
	StartsAt *V2BillingContractActionAddTermPricingOverrideStartsAtParams `form:"starts_at" json:"starts_at"`
	// How the override changes the price: `multiply` or `overwrite`. You must also send the attribute with the same name.
	// You can't change it after you create the term.
	Type *string `form:"type" json:"type"`
}

// When the term ends. If you omit it, the term is open-ended and continues until you manually end it or cancel the
// contract.
type V2BillingContractActionAddTermRecurringPriceEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// When the term starts. Use `now` to start at the current time, or `timestamp` to start at a specific time.
type V2BillingContractActionAddTermRecurringPriceStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Details of the recurring price. Required when `type` is `recurring_price`.
type V2BillingContractActionAddTermRecurringPriceParams struct {
	// When the term ends. If you omit it, the term is open-ended and continues until you manually end it or cancel the
	// contract.
	EndsAt *V2BillingContractActionAddTermRecurringPriceEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// The ID of a recurring price, for example `price_123`. The price sets the amount and the billing interval, such as
	// $20 per seat each month. The price must support the contract's currency. You can't change the price after you
	// create the term. To bill a different price, add a new term and end this one.
	Price *string `form:"price" json:"price"`
	// The number of units, for example `"50"` for 50 seats. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// When the term starts. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	StartsAt *V2BillingContractActionAddTermRecurringPriceStartsAtParams `form:"starts_at" json:"starts_at"`
}

// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
type V2BillingContractActionAddTermScheduledFeeBillScheduleCustomBillAtParams struct {
	// The timestamp at which the entry should be billed. Required if `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the bill time. Use `now` to bill at the current time, or `timestamp` to bill at a specific time.
	Type *string `form:"type" json:"type"`
}

// The payments, from 1 to 10. Each payment has an amount and a bill time.
type V2BillingContractActionAddTermScheduledFeeBillScheduleCustomParams struct {
	// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
	// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
	BillAt *V2BillingContractActionAddTermScheduledFeeBillScheduleCustomBillAtParams `form:"bill_at" json:"bill_at"`
	// The number of units, as a decimal string. Must be greater than zero. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// The price of one unit in the smallest currency unit, as a decimal string. For example, `"250000"` in `usd` is
	// $2,500.00. Must be greater than zero.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal"`
}

// The payments of the fee, with the amount and bill time of each.
type V2BillingContractActionAddTermScheduledFeeBillScheduleParams struct {
	// The payments, from 1 to 10. Each payment has an amount and a bill time.
	Custom []*V2BillingContractActionAddTermScheduledFeeBillScheduleCustomParams `form:"custom" json:"custom,omitempty"`
	// The kind of schedule. Use `custom` and list each payment in `custom`.
	Type *string `form:"type" json:"type"`
}

// The exclusive end of the service period. Must be after `starts_at`.
type V2BillingContractActionAddTermScheduledFeeServicePeriodEndsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The inclusive start of the service period.
type V2BillingContractActionAddTermScheduledFeeServicePeriodStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
// this period on the invoice and uses it for revenue recognition.
type V2BillingContractActionAddTermScheduledFeeServicePeriodParams struct {
	// The exclusive end of the service period. Must be after `starts_at`.
	EndsAt *V2BillingContractActionAddTermScheduledFeeServicePeriodEndsAtParams `form:"ends_at" json:"ends_at"`
	// The inclusive start of the service period.
	StartsAt *V2BillingContractActionAddTermScheduledFeeServicePeriodStartsAtParams `form:"starts_at" json:"starts_at"`
}

// Details of the scheduled fee. Required when `type` is `scheduled_fee`.
type V2BillingContractActionAddTermScheduledFeeParams struct {
	// The payments of the fee, with the amount and bill time of each.
	BillSchedule *V2BillingContractActionAddTermScheduledFeeBillScheduleParams `form:"bill_schedule" json:"bill_schedule"`
	// The ID of the product to bill, for example `prod_123`. You can't change the product after you create the term.
	Product *string `form:"product" json:"product"`
	// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
	// this period on the invoice and uses it for revenue recognition.
	ServicePeriod *V2BillingContractActionAddTermScheduledFeeServicePeriodParams `form:"service_period" json:"service_period,omitempty"`
}

// When the commitment ends. Omission means no end.
type V2BillingContractActionAddTermTimeCommitmentEndsAtParams struct {
	// The end timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `ends_at`.
	Type *string `form:"type" json:"type"`
}

// Required when `type` is `notice_period`.
type V2BillingContractActionAddTermTimeCommitmentNoticePeriodParams struct {
	// The interval type of notice period commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the notice period. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Required when `type` is `recurring_interval`.
type V2BillingContractActionAddTermTimeCommitmentRecurringIntervalParams struct {
	// The interval type of recurring interval commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the recurring interval. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// When the commitment starts.
type V2BillingContractActionAddTermTimeCommitmentStartsAtParams struct {
	// The start timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `starts_at`.
	Type *string `form:"type" json:"type"`
}

// Required when `type` is `time_commitment`.
type V2BillingContractActionAddTermTimeCommitmentParams struct {
	// When the commitment ends. Omission means no end.
	EndsAt *V2BillingContractActionAddTermTimeCommitmentEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// Required when `type` is `notice_period`.
	NoticePeriod *V2BillingContractActionAddTermTimeCommitmentNoticePeriodParams `form:"notice_period" json:"notice_period,omitempty"`
	// Required when `type` is `recurring_interval`.
	RecurringInterval *V2BillingContractActionAddTermTimeCommitmentRecurringIntervalParams `form:"recurring_interval" json:"recurring_interval,omitempty"`
	// When the commitment starts.
	StartsAt *V2BillingContractActionAddTermTimeCommitmentStartsAtParams `form:"starts_at" json:"starts_at"`
	// The type of cancellation restriction to impose.
	Type *string `form:"type" json:"type"`
}

// A new term to add.
type V2BillingContractActionAddTermParams struct {
	// Your own unique name for the term, for example `platform_fee`. It must be unique among all terms on the contract.
	// You can use it instead of the term ID to refer to the term in later requests, such as in an `update_term` action or
	// in pricing override `criteria`. You can't change it after you create the term.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Details of the pricing override. Required when `type` is `pricing_override`.
	PricingOverride *V2BillingContractActionAddTermPricingOverrideParams `form:"pricing_override" json:"pricing_override,omitempty"`
	// Details of the recurring price. Required when `type` is `recurring_price`.
	RecurringPrice *V2BillingContractActionAddTermRecurringPriceParams `form:"recurring_price" json:"recurring_price,omitempty"`
	// Details of the scheduled fee. Required when `type` is `scheduled_fee`.
	ScheduledFee *V2BillingContractActionAddTermScheduledFeeParams `form:"scheduled_fee" json:"scheduled_fee,omitempty"`
	// Required when `type` is `time_commitment`.
	TimeCommitment *V2BillingContractActionAddTermTimeCommitmentParams `form:"time_commitment" json:"time_commitment,omitempty"`
	// The kind of term. You must also send the attribute with the same name. For example, if `type` is `scheduled_fee`,
	// send `scheduled_fee`. You can't change it after you create the term.
	Type *string `form:"type" json:"type"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2BillingContractActionAddTermParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The term to remove, by ID or `lookup_key`. On a `draft` contract, you can remove any `recurring_price`,
// `pricing_override`, or `scheduled_fee` term. On an `active` contract, you can remove a `recurring_price` or
// `pricing_override` term only before it starts, and a `scheduled_fee` term only before its first bill time.
type V2BillingContractActionRemoveTermTermParams struct {
	// The ID of the term, for example `ctrm_123`. Required when `type` is `id`.
	ID *string `form:"id" json:"id,omitempty"`
	// The `lookup_key` of the term, for example `seats`. Required when `type` is `lookup_key`.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// How you identify the term: `id` or `lookup_key`.
	Type *string `form:"type" json:"type"`
}

// A term to remove. On a `draft` contract, you can remove any `recurring_price`, `pricing_override`, or
// `scheduled_fee` term. On an `active` contract, you can remove a `recurring_price` or `pricing_override` term only
// before it starts, and a `scheduled_fee` term only before its first bill time.
type V2BillingContractActionRemoveTermParams struct {
	// The term to remove, by ID or `lookup_key`. On a `draft` contract, you can remove any `recurring_price`,
	// `pricing_override`, or `scheduled_fee` term. On an `active` contract, you can remove a `recurring_price` or
	// `pricing_override` term only before it starts, and a `scheduled_fee` term only before its first bill time.
	Term *V2BillingContractActionRemoveTermTermParams `form:"term" json:"term"`
}

// A new end time. For example, use `{type: "now"}` to end a pricing override term early, or `{type: "never"}` to
// remove its end date.
type V2BillingContractActionUpdateTermPricingOverrideEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// A new start time: `now` or `timestamp`. You can change it only before the override starts.
type V2BillingContractActionUpdateTermPricingOverrideStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Changes to a `pricing_override` term. You can change only its dates. To change the price, criteria, or priority
// of an override that hasn't started, remove it and add a new one. For an override that has started, set its
// `ends_at` to `{type: "now"}` and add a new override.
type V2BillingContractActionUpdateTermPricingOverrideParams struct {
	// A new end time. For example, use `{type: "now"}` to end a pricing override term early, or `{type: "never"}` to
	// remove its end date.
	EndsAt *V2BillingContractActionUpdateTermPricingOverrideEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// A new start time: `now` or `timestamp`. You can change it only before the override starts.
	StartsAt *V2BillingContractActionUpdateTermPricingOverrideStartsAtParams `form:"starts_at" json:"starts_at,omitempty"`
}

// A new end time. For example, use `{type: "now"}` to end the term at the current time, or `{type: "never"}` to
// remove its end date.
type V2BillingContractActionUpdateTermRecurringPriceEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// A new start time. You can change it only before the term starts.
type V2BillingContractActionUpdateTermRecurringPriceStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Changes to a `recurring_price` term.
type V2BillingContractActionUpdateTermRecurringPriceParams struct {
	// A new end time. For example, use `{type: "now"}` to end the term at the current time, or `{type: "never"}` to
	// remove its end date.
	EndsAt *V2BillingContractActionUpdateTermRecurringPriceEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// The new number of units, for example `"60"` for 60 seats. For a term that has started, the new quantity takes
	// effect at the current time, and Stripe prorates the change. For a term that hasn't started, this changes its
	// starting quantity. You can't change the quantity of a term that has ended.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// A new start time. You can change it only before the term starts.
	StartsAt *V2BillingContractActionUpdateTermRecurringPriceStartsAtParams `form:"starts_at" json:"starts_at,omitempty"`
}

// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
type V2BillingContractActionUpdateTermScheduledFeeBillScheduleCustomBillAtParams struct {
	// The timestamp at which the entry should be billed. Required if `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the bill time. Use `now` to bill at the current time, or `timestamp` to bill at a specific time.
	Type *string `form:"type" json:"type"`
}

// Up to 10 payments that replace all unbilled payments. Payments that Stripe already billed stay unchanged. To cancel
// all unbilled payments, send an empty list.
type V2BillingContractActionUpdateTermScheduledFeeBillScheduleCustomParams struct {
	// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
	// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
	BillAt *V2BillingContractActionUpdateTermScheduledFeeBillScheduleCustomBillAtParams `form:"bill_at" json:"bill_at"`
	// The number of units, as a decimal string. Must be greater than zero. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// The price of one unit in the smallest currency unit, as a decimal string. For example, `"250000"` in `usd` is
	// $2,500.00. Must be greater than zero.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal"`
}

// A new list of the payments that Stripe hasn't billed yet. It replaces all unbilled payments. Payments that Stripe
// already billed can't change.
type V2BillingContractActionUpdateTermScheduledFeeBillScheduleParams struct {
	// Up to 10 payments that replace all unbilled payments. Payments that Stripe already billed stay unchanged. To cancel
	// all unbilled payments, send an empty list.
	Custom []*V2BillingContractActionUpdateTermScheduledFeeBillScheduleCustomParams `form:"custom" json:"custom,omitempty"`
	// The kind of schedule. Use `custom` and list each payment in `custom`.
	Type *string `form:"type" json:"type"`
}

// The exclusive end of the service period. Must be after `starts_at`.
type V2BillingContractActionUpdateTermScheduledFeeServicePeriodEndsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The inclusive start of the service period.
type V2BillingContractActionUpdateTermScheduledFeeServicePeriodStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// A new service period.
type V2BillingContractActionUpdateTermScheduledFeeServicePeriodParams struct {
	// The exclusive end of the service period. Must be after `starts_at`.
	EndsAt *V2BillingContractActionUpdateTermScheduledFeeServicePeriodEndsAtParams `form:"ends_at" json:"ends_at"`
	// The inclusive start of the service period.
	StartsAt *V2BillingContractActionUpdateTermScheduledFeeServicePeriodStartsAtParams `form:"starts_at" json:"starts_at"`
}

// Changes to a `scheduled_fee` term.
type V2BillingContractActionUpdateTermScheduledFeeParams struct {
	// A new list of the payments that Stripe hasn't billed yet. It replaces all unbilled payments. Payments that Stripe
	// already billed can't change.
	BillSchedule *V2BillingContractActionUpdateTermScheduledFeeBillScheduleParams `form:"bill_schedule" json:"bill_schedule,omitempty"`
	// A new service period.
	ServicePeriod *V2BillingContractActionUpdateTermScheduledFeeServicePeriodParams `form:"service_period" json:"service_period,omitempty"`
}

// The term to update, by ID or `lookup_key`.
type V2BillingContractActionUpdateTermTermParams struct {
	// The ID of the term, for example `ctrm_123`. Required when `type` is `id`.
	ID *string `form:"id" json:"id,omitempty"`
	// The `lookup_key` of the term, for example `seats`. Required when `type` is `lookup_key`.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// How you identify the term: `id` or `lookup_key`.
	Type *string `form:"type" json:"type"`
}

// When the commitment ends. `null` means the commitment has no end.
type V2BillingContractActionUpdateTermTimeCommitmentEndsAtParams struct {
	// The end timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `ends_at`.
	Type *string `form:"type" json:"type"`
}

// Update the `notice_period` commitment.
type V2BillingContractActionUpdateTermTimeCommitmentNoticePeriodParams struct {
	// The interval type of notice period commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the notice period. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Update the `recurring_interval` commitment.
type V2BillingContractActionUpdateTermTimeCommitmentRecurringIntervalParams struct {
	// The interval type of recurring interval commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the recurring interval. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// When the commitment starts.
type V2BillingContractActionUpdateTermTimeCommitmentStartsAtParams struct {
	// The start timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `starts_at`.
	Type *string `form:"type" json:"type"`
}

// Must match the existing term's type. The time commitment type is immutable.
type V2BillingContractActionUpdateTermTimeCommitmentParams struct {
	// When the commitment ends. `null` means the commitment has no end.
	EndsAt *V2BillingContractActionUpdateTermTimeCommitmentEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// Update the `notice_period` commitment.
	NoticePeriod *V2BillingContractActionUpdateTermTimeCommitmentNoticePeriodParams `form:"notice_period" json:"notice_period,omitempty"`
	// Update the `recurring_interval` commitment.
	RecurringInterval *V2BillingContractActionUpdateTermTimeCommitmentRecurringIntervalParams `form:"recurring_interval" json:"recurring_interval,omitempty"`
	// When the commitment starts.
	StartsAt *V2BillingContractActionUpdateTermTimeCommitmentStartsAtParams `form:"starts_at" json:"starts_at,omitempty"`
}

// Changes to an existing term.
type V2BillingContractActionUpdateTermParams struct {
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object. To remove a key, set its value to `null`. Omitted keys stay unchanged.
	Metadata map[string]*string `form:"metadata" json:"metadata,omitempty"`
	// Changes to a `pricing_override` term. You can change only its dates. To change the price, criteria, or priority
	// of an override that hasn't started, remove it and add a new one. For an override that has started, set its
	// `ends_at` to `{type: "now"}` and add a new override.
	PricingOverride *V2BillingContractActionUpdateTermPricingOverrideParams `form:"pricing_override" json:"pricing_override,omitempty"`
	// Changes to a `recurring_price` term.
	RecurringPrice *V2BillingContractActionUpdateTermRecurringPriceParams `form:"recurring_price" json:"recurring_price,omitempty"`
	// Changes to a `scheduled_fee` term.
	ScheduledFee *V2BillingContractActionUpdateTermScheduledFeeParams `form:"scheduled_fee" json:"scheduled_fee,omitempty"`
	// The term to update, by ID or `lookup_key`.
	Term *V2BillingContractActionUpdateTermTermParams `form:"term" json:"term"`
	// Must match the existing term's type. The time commitment type is immutable.
	TimeCommitment *V2BillingContractActionUpdateTermTimeCommitmentParams `form:"time_commitment" json:"time_commitment,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2BillingContractActionUpdateTermParams) AddMetadata(key string, value *string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]*string)
	}

	p.Metadata[key] = value
}

// Changes to the contract's terms. Stripe applies all actions together: if one action fails, Stripe applies none of
// them. For example, to add 10 seats and end a pricing override term early in one request, send two `update_term`
// actions: one that sets the seat term's `recurring_price.quantity` to the new total, and one that sets the pricing
// override term's `pricing_override.ends_at` to `{type: "now"}`.
type V2BillingContractActionParams struct {
	// A new term to add.
	AddTerm *V2BillingContractActionAddTermParams `form:"add_term" json:"add_term,omitempty"`
	// A term to remove. On a `draft` contract, you can remove any `recurring_price`, `pricing_override`, or
	// `scheduled_fee` term. On an `active` contract, you can remove a `recurring_price` or `pricing_override` term only
	// before it starts, and a `scheduled_fee` term only before its first bill time.
	RemoveTerm *V2BillingContractActionRemoveTermParams `form:"remove_term" json:"remove_term,omitempty"`
	// The kind of change: `add_term`, `update_term`, or `remove_term`. You must also send the attribute with the same
	// name.
	Type *string `form:"type" json:"type"`
	// Changes to an existing term.
	UpdateTerm *V2BillingContractActionUpdateTermParams `form:"update_term" json:"update_term,omitempty"`
}

// Set `type` to `none` to remove a pending cancellation. Omission leaves it unchanged.
type V2BillingContractCancellationEffectiveAtParams struct {
	// The cancellation update to apply.
	Type *string `form:"type" json:"type"`
}

// Update scheduled cancellation. Applies before term actions.
type V2BillingContractCancellationParams struct {
	// Set `type` to `none` to remove a pending cancellation. Omission leaves it unchanged.
	EffectiveAt *V2BillingContractCancellationEffectiveAtParams `form:"effective_at" json:"effective_at,omitempty"`
}

// Activates a `draft` contract so that it starts billing the customer.
// After activation, the contract status changes to `active` and Stripe creates invoices on the schedule that the
// contract's terms define. You can only activate a contract in `draft` status, and the contract must have at least
// one `recurring_price` or `scheduled_fee` term.
type V2BillingContractActivateParams struct {
	Params `form:"*"`
	// Extra data to add to the response. The response doesn't contain the contract's terms or billing settings unless you
	// include them. For example, pass `include: ["terms"]` to get the terms.
	Include []*string `form:"include" json:"include,omitempty"`
}

// When cancellation takes effect. Requests immediate cancellation if omitted.
type V2BillingContractCancelEffectiveAtParams struct {
	// The cancellation timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to determine the cancellation timestamp.
	Type *string `form:"type" json:"type"`
}

// The term that this setting applies to, by ID or `lookup_key`.
type V2BillingContractCancelTermTermParams struct {
	// The ID of the term, for example `ctrm_123`. Required when `type` is `id`.
	ID *string `form:"id" json:"id,omitempty"`
	// The `lookup_key` of the term, for example `seats`. Required when `type` is `lookup_key`.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// How you identify the term: `id` or `lookup_key`.
	Type *string `form:"type" json:"type"`
}

// Proration settings for specific terms. Each entry overrides the top-level `proration_behavior` for one term. For
// example, set `proration_behavior: "none"` for a term to not give a credit for that term only.
type V2BillingContractCancelTermParams struct {
	// Whether Stripe prorates charges for partial service periods of this term: `prorated` or `none`. If you omit it,
	// Stripe uses the top-level `proration_behavior` of the request.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// The term that this setting applies to, by ID or `lookup_key`.
	Term *V2BillingContractCancelTermTermParams `form:"term" json:"term"`
}

// Cancels an `active` contract. The contract status changes to `canceled`, and the contract stops billing.
// By default, Stripe prorates partial service periods when the cancellation takes effect. For example, it credits the
// unused part of a period that the customer already paid for. Use `proration_behavior` to turn off proration for the
// whole contract or for specific terms.
type V2BillingContractCancelParams struct {
	Params `form:"*"`
	// Optional cancellation comment.
	Comment *string `form:"comment" json:"comment,omitempty"`
	// When cancellation takes effect. Requests immediate cancellation if omitted.
	EffectiveAt *V2BillingContractCancelEffectiveAtParams `form:"effective_at" json:"effective_at,omitempty"`
	// Optional cancellation feedback.
	Feedback *string `form:"feedback" json:"feedback,omitempty"`
	// Extra data to add to the response. The response doesn't contain the contract's terms or billing settings unless you
	// include them. For example, pass `include: ["terms"]` to get the terms.
	Include []*string `form:"include" json:"include,omitempty"`
	// Whether Stripe prorates charges for partial service periods when the cancellation takes effect. With `prorated`,
	// Stripe credits the unused part of a period that the customer already paid for. With `none`, Stripe doesn't create
	// debits or credits. Defaults to `prorated`. To specify per-term proration behavior, use `terms`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Proration settings for specific terms. Each entry overrides the top-level `proration_behavior` for one term. For
	// example, set `proration_behavior: "none"` for a term to not give a credit for that term only.
	Terms []*V2BillingContractCancelTermParams `form:"terms" json:"terms,omitempty"`
}

// Calendar values for the anchor, for example `{day_of_month: 1}` to bill on the first day of each month. Required
// when `type` is `config`.
type V2BillingContractCreateBillingCycleAnchorConfigParams struct {
	// The day of the month to bill on, from 1 to 31. In months with fewer days, Stripe bills on the last day of the
	// month. For example, `31` bills on February 28 in a non-leap year.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day to bill at, from 0 to 23, in UTC.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour to bill at, from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month of the year to bill on, from 1 (January) to 12 (December). Use this for yearly prices.
	MonthOfYear *int64 `form:"month_of_year" json:"month_of_year,omitempty"`
	// The second of the minute to bill at, from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// The reference time that sets the billing times of the contract's recurring prices. For example, use `{type:
// "config", config: {day_of_month: 1}}` to bill on the first day of each month. If you omit it, each recurring price
// term bills from its own start time. The anchor applies to all `recurring_price` terms of the contract.
type V2BillingContractCreateBillingCycleAnchorParams struct {
	// Calendar values for the anchor, for example `{day_of_month: 1}` to bill on the first day of each month. Required
	// when `type` is `config`.
	Config *V2BillingContractCreateBillingCycleAnchorConfigParams `form:"config" json:"config,omitempty"`
	// The exact anchor time. It must be within one billing interval of the contract's start. Required when `type` is
	// `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How you set the anchor: `timestamp` for an exact time, or `config` for calendar values.
	Type *string `form:"type" json:"type"`
}

// How long the customer has to pay an invoice before it's past due. For example, `{interval: "day", interval_count:
// 30}` gives the customer 30 days. You can set this only when `collection_method` is `send_invoice`.
type V2BillingContractCreateBillingSettingsInvoiceTimeUntilDueParams struct {
	// The unit of time: `day`, `week`, `month`, or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of units. For example, `30` with an `interval` of `day` is 30 days.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// How Stripe calculates tax on the contract's invoices. For example, use `{type: "automatic"}` to let Stripe Tax
// calculate tax. Defaults to `off` when omitted.
type V2BillingContractCreateBillingSettingsTaxParams struct {
	// How Stripe calculates tax. Use `automatic` to let Stripe Tax calculate tax based on the customer's information.
	Type *string `form:"type" json:"type"`
}

// Customize how Stripe calculates and collects the contract's invoices. All settings are optional. If you omit
// `collection_method`, Stripe charges the customer's payment method automatically (`charge_automatically`). Settings
// that you omit fall back to the defaults of the customer and your account, where they apply. If you omit `tax`,
// Stripe doesn't calculate tax (`off`).
type V2BillingContractCreateBillingSettingsParams struct {
	// How Stripe collects payment. With `charge_automatically`, Stripe charges the customer's payment method, so the
	// contract or the customer must have a default payment method. With `send_invoice`, Stripe emails the invoice and the
	// customer pays it by the due date. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// The ID of the payment method to charge for the contract's invoices, for example `pm_123`. It must belong to the
	// contract's customer. If you omit it, Stripe uses the customer's default payment method.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// How long the customer has to pay an invoice before it's past due. For example, `{interval: "day", interval_count:
	// 30}` gives the customer 30 days. You can set this only when `collection_method` is `send_invoice`.
	InvoiceTimeUntilDue *V2BillingContractCreateBillingSettingsInvoiceTimeUntilDueParams `form:"invoice_time_until_due" json:"invoice_time_until_due,omitempty"`
	// The ID of a payment method configuration, for example `pmc_123`. It controls which payment methods the customer can
	// use to pay invoices.
	PaymentMethodConfiguration *string `form:"payment_method_configuration" json:"payment_method_configuration,omitempty"`
	// How Stripe calculates tax on the contract's invoices. For example, use `{type: "automatic"}` to let Stripe Tax
	// calculate tax. Defaults to `off` when omitted.
	Tax *V2BillingContractCreateBillingSettingsTaxParams `form:"tax" json:"tax,omitempty"`
}

// The terms that the rule names, by ID or `lookup_key`. For example, `[{type: "lookup_key", lookup_key: "seats"}]`.
// Each entry must name a `recurring_price` or `scheduled_fee` term. A pricing override can't apply to another pricing
// override. If you omit it, the rule selects all `recurring_price` and `scheduled_fee` terms.
type V2BillingContractCreateTermPricingOverrideCriterionTermParams struct {
	// The ID of the term, for example `ctrm_123`. Required when `type` is `id`.
	ID *string `form:"id" json:"id,omitempty"`
	// The `lookup_key` of the term, for example `seats`. Required when `type` is `lookup_key`.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// How you identify the term: `id` or `lookup_key`.
	Type *string `form:"type" json:"type"`
}

// Rules that choose which terms the override applies to. For example, `[{type: "include", terms: [{type:
// "lookup_key", lookup_key: "seats"}]}]` applies the override to the term with the lookup key `seats` only. If you
// omit it, the override applies to all `recurring_price` and `scheduled_fee` terms on the contract. You can't change
// it after you create the term.
type V2BillingContractCreateTermPricingOverrideCriterionParams struct {
	// The terms that the rule names, by ID or `lookup_key`. For example, `[{type: "lookup_key", lookup_key: "seats"}]`.
	// Each entry must name a `recurring_price` or `scheduled_fee` term. A pricing override can't apply to another pricing
	// override. If you omit it, the rule selects all `recurring_price` and `scheduled_fee` terms.
	Terms []*V2BillingContractCreateTermPricingOverrideCriterionTermParams `form:"terms" json:"terms,omitempty"`
	// Whether the rule selects terms (`include`) or removes them from the selection (`exclude`).
	Type *string `form:"type" json:"type"`
}

// When the override stops changing prices. For example, to give a discount for the first three months, set a
// timestamp three months after `starts_at`. If you omit it, the override is open-ended.
type V2BillingContractCreateTermPricingOverrideEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// How much to multiply the price by. Required when `type` is `multiply`. You can't change it after you create the
// term.
type V2BillingContractCreateTermPricingOverrideMultiplyParams struct {
	// The number to multiply the original price by, as a decimal string. For example, `"0.85"` gives 15% off, `"1.1"`
	// adds 10%, and `"0"` makes the item free. Must not be negative.
	Factor *decimal.Decimal `form:"factor" json:"factor"`
}

// The price tiers, from the lowest quantity to the highest. Leave out `up_to` on the last tier.
type V2BillingContractCreateTermPricingOverrideOverwriteTierParams struct {
	// A fixed amount for the tier in the smallest currency unit, as a decimal string. With `graduated`, Stripe adds the
	// flat amount of each tier that the quantity reaches. With `volume`, Stripe adds only the flat amount of the selected
	// tier. Must not be negative.
	FlatAmountDecimal *decimal.Decimal `form:"flat_amount_decimal" json:"flat_amount_decimal,omitempty"`
	// The price of each unit in this tier in the smallest currency unit, as a decimal string. Must not be negative.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
	// The largest quantity in this tier, as a positive whole number. The tier includes this quantity. Leave it out on the
	// last tier, which has no upper limit.
	UpTo *int64 `form:"up_to" json:"up_to,string,omitempty"`
}

// The new price. Required when `type` is `overwrite`. You can't change it after you create the term.
type V2BillingContractCreateTermPricingOverrideOverwriteParams struct {
	// How the new price calculates the amount. With `per_unit`, each unit costs `unit_amount_decimal`. With `tiered`, the
	// price depends on the quantity, as set in `tiers`.
	BillingScheme *string `form:"billing_scheme" json:"billing_scheme,omitempty"`
	// The price tiers, from the lowest quantity to the highest. Leave out `up_to` on the last tier.
	Tiers []*V2BillingContractCreateTermPricingOverrideOverwriteTierParams `form:"tiers" json:"tiers,omitempty"`
	// How Stripe uses `tiers`: `graduated` or `volume`. Required when `billing_scheme` is `tiered`. For more information,
	// see [tiered pricing](https://docs.stripe.com/docs/subscriptions/pricing-models/tiered-pricing).
	TiersMode *string `form:"tiers_mode" json:"tiers_mode,omitempty"`
	// The new price of one unit in the smallest currency unit, as a decimal string. For example, `"1500"` in `usd` is
	// $15.00 per unit. Must not be negative.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// When the override starts to change prices. Use `now` or `timestamp`.
type V2BillingContractCreateTermPricingOverrideStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Details of the pricing override. Required when `type` is `pricing_override`.
type V2BillingContractCreateTermPricingOverrideParams struct {
	// Rules that choose which terms the override applies to. For example, `[{type: "include", terms: [{type:
	// "lookup_key", lookup_key: "seats"}]}]` applies the override to the term with the lookup key `seats` only. If you
	// omit it, the override applies to all `recurring_price` and `scheduled_fee` terms on the contract. You can't change
	// it after you create the term.
	Criteria []*V2BillingContractCreateTermPricingOverrideCriterionParams `form:"criteria" json:"criteria,omitempty"`
	// When the override stops changing prices. For example, to give a discount for the first three months, set a
	// timestamp three months after `starts_at`. If you omit it, the override is open-ended.
	EndsAt *V2BillingContractCreateTermPricingOverrideEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// How much to multiply the price by. Required when `type` is `multiply`. You can't change it after you create the
	// term.
	Multiply *V2BillingContractCreateTermPricingOverrideMultiplyParams `form:"multiply" json:"multiply,omitempty"`
	// The new price. Required when `type` is `overwrite`. You can't change it after you create the term.
	Overwrite *V2BillingContractCreateTermPricingOverrideOverwriteParams `form:"overwrite" json:"overwrite,omitempty"`
	// Decides which override wins when more than one override applies to the same term at the same time. Lower numbers
	// win, so `1` wins over `50`. Must be from 0 to 100. If you omit it, Stripe treats the override as having the lowest
	// priority: it loses to any override that has a priority. Overrides don't combine: only the winning override changes
	// the price. You can't change it after you create the term.
	Priority *int64 `form:"priority" json:"priority,omitempty"`
	// When the override starts to change prices. Use `now` or `timestamp`.
	StartsAt *V2BillingContractCreateTermPricingOverrideStartsAtParams `form:"starts_at" json:"starts_at"`
	// How the override changes the price: `multiply` or `overwrite`. You must also send the attribute with the same name.
	// You can't change it after you create the term.
	Type *string `form:"type" json:"type"`
}

// When the term ends. If you omit it, the term is open-ended and continues until you manually end it or cancel the
// contract.
type V2BillingContractCreateTermRecurringPriceEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// When the term starts. Use `now` to start at the current time, or `timestamp` to start at a specific time.
type V2BillingContractCreateTermRecurringPriceStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Details of the recurring price. Required when `type` is `recurring_price`.
type V2BillingContractCreateTermRecurringPriceParams struct {
	// When the term ends. If you omit it, the term is open-ended and continues until you manually end it or cancel the
	// contract.
	EndsAt *V2BillingContractCreateTermRecurringPriceEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// The ID of a recurring price, for example `price_123`. The price sets the amount and the billing interval, such as
	// $20 per seat each month. The price must support the contract's currency. You can't change the price after you
	// create the term. To bill a different price, add a new term and end this one.
	Price *string `form:"price" json:"price"`
	// The number of units, for example `"50"` for 50 seats. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// When the term starts. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	StartsAt *V2BillingContractCreateTermRecurringPriceStartsAtParams `form:"starts_at" json:"starts_at"`
}

// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
type V2BillingContractCreateTermScheduledFeeBillScheduleCustomBillAtParams struct {
	// The timestamp at which the entry should be billed. Required if `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the bill time. Use `now` to bill at the current time, or `timestamp` to bill at a specific time.
	Type *string `form:"type" json:"type"`
}

// The payments, from 1 to 10. Each payment has an amount and a bill time.
type V2BillingContractCreateTermScheduledFeeBillScheduleCustomParams struct {
	// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
	// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
	BillAt *V2BillingContractCreateTermScheduledFeeBillScheduleCustomBillAtParams `form:"bill_at" json:"bill_at"`
	// The number of units, as a decimal string. Must be greater than zero. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// The price of one unit in the smallest currency unit, as a decimal string. For example, `"250000"` in `usd` is
	// $2,500.00. Must be greater than zero.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal"`
}

// The payments of the fee, with the amount and bill time of each.
type V2BillingContractCreateTermScheduledFeeBillScheduleParams struct {
	// The payments, from 1 to 10. Each payment has an amount and a bill time.
	Custom []*V2BillingContractCreateTermScheduledFeeBillScheduleCustomParams `form:"custom" json:"custom,omitempty"`
	// The kind of schedule. Use `custom` and list each payment in `custom`.
	Type *string `form:"type" json:"type"`
}

// The exclusive end of the service period. Must be after `starts_at`.
type V2BillingContractCreateTermScheduledFeeServicePeriodEndsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The inclusive start of the service period.
type V2BillingContractCreateTermScheduledFeeServicePeriodStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
// this period on the invoice and uses it for revenue recognition.
type V2BillingContractCreateTermScheduledFeeServicePeriodParams struct {
	// The exclusive end of the service period. Must be after `starts_at`.
	EndsAt *V2BillingContractCreateTermScheduledFeeServicePeriodEndsAtParams `form:"ends_at" json:"ends_at"`
	// The inclusive start of the service period.
	StartsAt *V2BillingContractCreateTermScheduledFeeServicePeriodStartsAtParams `form:"starts_at" json:"starts_at"`
}

// Details of the scheduled fee. Required when `type` is `scheduled_fee`.
type V2BillingContractCreateTermScheduledFeeParams struct {
	// The payments of the fee, with the amount and bill time of each.
	BillSchedule *V2BillingContractCreateTermScheduledFeeBillScheduleParams `form:"bill_schedule" json:"bill_schedule"`
	// The ID of the product to bill, for example `prod_123`. You can't change the product after you create the term.
	Product *string `form:"product" json:"product"`
	// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
	// this period on the invoice and uses it for revenue recognition.
	ServicePeriod *V2BillingContractCreateTermScheduledFeeServicePeriodParams `form:"service_period" json:"service_period,omitempty"`
}

// When the commitment ends. Omission means no end.
type V2BillingContractCreateTermTimeCommitmentEndsAtParams struct {
	// The end timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `ends_at`.
	Type *string `form:"type" json:"type"`
}

// Required when `type` is `notice_period`.
type V2BillingContractCreateTermTimeCommitmentNoticePeriodParams struct {
	// The interval type of notice period commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the notice period. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Required when `type` is `recurring_interval`.
type V2BillingContractCreateTermTimeCommitmentRecurringIntervalParams struct {
	// The interval type of recurring interval commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the recurring interval. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// When the commitment starts.
type V2BillingContractCreateTermTimeCommitmentStartsAtParams struct {
	// The start timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `starts_at`.
	Type *string `form:"type" json:"type"`
}

// Required when `type` is `time_commitment`.
type V2BillingContractCreateTermTimeCommitmentParams struct {
	// When the commitment ends. Omission means no end.
	EndsAt *V2BillingContractCreateTermTimeCommitmentEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// Required when `type` is `notice_period`.
	NoticePeriod *V2BillingContractCreateTermTimeCommitmentNoticePeriodParams `form:"notice_period" json:"notice_period,omitempty"`
	// Required when `type` is `recurring_interval`.
	RecurringInterval *V2BillingContractCreateTermTimeCommitmentRecurringIntervalParams `form:"recurring_interval" json:"recurring_interval,omitempty"`
	// When the commitment starts.
	StartsAt *V2BillingContractCreateTermTimeCommitmentStartsAtParams `form:"starts_at" json:"starts_at"`
	// The type of cancellation restriction to impose.
	Type *string `form:"type" json:"type"`
}

// The terms of the agreement. Each term is one part of the deal. For example, to bill 50 seats at a monthly price for
// one year with 20% off the first three months, send two terms: a `recurring_price` term with a `quantity` of `"50"`
// that ends one year after it starts, and a `pricing_override` term of type `multiply` with a `factor` of `"0.8"`
// that ends three months after it starts. You can add, change, and remove terms later with the Update contract
// endpoint.
type V2BillingContractCreateTermParams struct {
	// Your own unique name for the term, for example `platform_fee`. It must be unique among all terms on the contract.
	// You can use it instead of the term ID to refer to the term in later requests, such as in an `update_term` action or
	// in pricing override `criteria`. You can't change it after you create the term.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Details of the pricing override. Required when `type` is `pricing_override`.
	PricingOverride *V2BillingContractCreateTermPricingOverrideParams `form:"pricing_override" json:"pricing_override,omitempty"`
	// Details of the recurring price. Required when `type` is `recurring_price`.
	RecurringPrice *V2BillingContractCreateTermRecurringPriceParams `form:"recurring_price" json:"recurring_price,omitempty"`
	// Details of the scheduled fee. Required when `type` is `scheduled_fee`.
	ScheduledFee *V2BillingContractCreateTermScheduledFeeParams `form:"scheduled_fee" json:"scheduled_fee,omitempty"`
	// Required when `type` is `time_commitment`.
	TimeCommitment *V2BillingContractCreateTermTimeCommitmentParams `form:"time_commitment" json:"time_commitment,omitempty"`
	// The kind of term. You must also send the attribute with the same name. For example, if `type` is `scheduled_fee`,
	// send `scheduled_fee`. You can't change it after you create the term.
	Type *string `form:"type" json:"type"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2BillingContractCreateTermParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Creates a contract in `draft` status.
// A contract records what you agreed to sell a customer: which prices they pay, how much, and for how long. You
// describe the agreement with `terms`, and each term is one part of the deal. For example, a contract can have three
// terms: a `recurring_price` term that bills 50 seats of a monthly price for one year, a `scheduled_fee` term that
// bills a one-time setup fee, and a `pricing_override` term of type `multiply` that gives the customer 20% off for
// the first three months.
// A draft contract doesn't bill the customer. You can review it, change it, or delete it. When it's ready, activate
// it to start billing.
type V2BillingContractCreateParams struct {
	Params `form:"*"`
	// The reference time that sets the billing times of the contract's recurring prices. For example, use `{type:
	// "config", config: {day_of_month: 1}}` to bill on the first day of each month. If you omit it, each recurring price
	// term bills from its own start time. The anchor applies to all `recurring_price` terms of the contract.
	BillingCycleAnchor *V2BillingContractCreateBillingCycleAnchorParams `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Customize how Stripe calculates and collects the contract's invoices. All settings are optional. If you omit
	// `collection_method`, Stripe charges the customer's payment method automatically (`charge_automatically`). Settings
	// that you omit fall back to the defaults of the customer and your account, where they apply. If you omit `tax`,
	// Stripe doesn't calculate tax (`off`).
	BillingSettings *V2BillingContractCreateBillingSettingsParams `form:"billing_settings" json:"billing_settings,omitempty"`
	// Your own reference number for the contract, for example `C-2026-0001`. It must be unique among your `draft` and
	// `active` contracts. When a contract ends or is canceled, you can use its number again. Maximum length of 200
	// characters.
	ContractNumber *string `form:"contract_number" json:"contract_number"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase, for example
	// `usd`. All prices on the contract must support this currency. You can't change it later.
	Currency *string `form:"currency" json:"currency"`
	// The contract's customer ID, for example `cus_123`.
	Customer *string `form:"customer" json:"customer"`
	// Extra data to add to the response. The response doesn't contain the contract's terms or billing settings unless you
	// include them. For example, pass `include: ["terms"]` to get the terms.
	Include []*string `form:"include" json:"include,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The terms of the agreement. Each term is one part of the deal. For example, to bill 50 seats at a monthly price for
	// one year with 20% off the first three months, send two terms: a `recurring_price` term with a `quantity` of `"50"`
	// that ends one year after it starts, and a `pricing_override` term of type `multiply` with a `factor` of `"0.8"`
	// that ends three months after it starts. You can add, change, and remove terms later with the Update contract
	// endpoint.
	Terms []*V2BillingContractCreateTermParams `form:"terms" json:"terms,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2BillingContractCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Permanently deletes a contract. You can delete a contract only when its status is `draft`. You can't undo this.
// To stop billing an `active` contract, cancel it instead.
type V2BillingContractDeleteParams struct {
	Params `form:"*"`
}

// Retrieves a contract by its ID.
// By default, the response doesn't contain the contract's terms. To get them, pass `terms` in the `include`
// parameter.
type V2BillingContractRetrieveParams struct {
	Params `form:"*"`
	// Extra data to add to the response. The response doesn't contain the contract's terms or billing settings unless you
	// include them. For example, pass `include: ["terms"]` to get the terms.
	Include []*string `form:"include" json:"include,omitempty"`
}

// The terms that the rule names, by ID or `lookup_key`. For example, `[{type: "lookup_key", lookup_key: "seats"}]`.
// Each entry must name a `recurring_price` or `scheduled_fee` term. A pricing override can't apply to another pricing
// override. If you omit it, the rule selects all `recurring_price` and `scheduled_fee` terms.
type V2BillingContractUpdateActionAddTermPricingOverrideCriterionTermParams struct {
	// The ID of the term, for example `ctrm_123`. Required when `type` is `id`.
	ID *string `form:"id" json:"id,omitempty"`
	// The `lookup_key` of the term, for example `seats`. Required when `type` is `lookup_key`.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// How you identify the term: `id` or `lookup_key`.
	Type *string `form:"type" json:"type"`
}

// Rules that choose which terms the override applies to. For example, `[{type: "include", terms: [{type:
// "lookup_key", lookup_key: "seats"}]}]` applies the override to the term with the lookup key `seats` only. If you
// omit it, the override applies to all `recurring_price` and `scheduled_fee` terms on the contract. You can't change
// it after you create the term.
type V2BillingContractUpdateActionAddTermPricingOverrideCriterionParams struct {
	// The terms that the rule names, by ID or `lookup_key`. For example, `[{type: "lookup_key", lookup_key: "seats"}]`.
	// Each entry must name a `recurring_price` or `scheduled_fee` term. A pricing override can't apply to another pricing
	// override. If you omit it, the rule selects all `recurring_price` and `scheduled_fee` terms.
	Terms []*V2BillingContractUpdateActionAddTermPricingOverrideCriterionTermParams `form:"terms" json:"terms,omitempty"`
	// Whether the rule selects terms (`include`) or removes them from the selection (`exclude`).
	Type *string `form:"type" json:"type"`
}

// When the override stops changing prices. For example, to give a discount for the first three months, set a
// timestamp three months after `starts_at`. If you omit it, the override has no end date.
type V2BillingContractUpdateActionAddTermPricingOverrideEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// How much to multiply the price by. Required when `type` is `multiply`. You can't change it after you create the
// term.
type V2BillingContractUpdateActionAddTermPricingOverrideMultiplyParams struct {
	// The number to multiply the original price by, as a decimal string. For example, `"0.85"` gives 15% off, `"1.1"`
	// adds 10%, and `"0"` makes the item free. Must not be negative.
	Factor *decimal.Decimal `form:"factor" json:"factor"`
}

// The price tiers, from the lowest quantity to the highest. Leave out `up_to` on the last tier.
type V2BillingContractUpdateActionAddTermPricingOverrideOverwriteTierParams struct {
	// A fixed amount for the tier in the smallest currency unit, as a decimal string. With `graduated`, Stripe adds the
	// flat amount of each tier that the quantity reaches. With `volume`, Stripe adds only the flat amount of the selected
	// tier. Must not be negative.
	FlatAmountDecimal *decimal.Decimal `form:"flat_amount_decimal" json:"flat_amount_decimal,omitempty"`
	// The price of each unit in this tier in the smallest currency unit, as a decimal string. Must not be negative.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
	// The largest quantity in this tier, as a positive whole number. The tier includes this quantity. Leave it out on the
	// last tier, which has no upper limit.
	UpTo *int64 `form:"up_to" json:"up_to,string,omitempty"`
}

// The new price. Required when `type` is `overwrite`. You can't change it after you create the term.
type V2BillingContractUpdateActionAddTermPricingOverrideOverwriteParams struct {
	// How the new price calculates the amount. With `per_unit`, each unit costs `unit_amount_decimal`. With `tiered`, the
	// price depends on the quantity, as set in `tiers`.
	BillingScheme *string `form:"billing_scheme" json:"billing_scheme,omitempty"`
	// The price tiers, from the lowest quantity to the highest. Leave out `up_to` on the last tier.
	Tiers []*V2BillingContractUpdateActionAddTermPricingOverrideOverwriteTierParams `form:"tiers" json:"tiers,omitempty"`
	// How Stripe uses `tiers`: `graduated` or `volume`. Required when `billing_scheme` is `tiered`. For more information,
	// see [tiered pricing](https://docs.stripe.com/docs/subscriptions/pricing-models/tiered-pricing).
	TiersMode *string `form:"tiers_mode" json:"tiers_mode,omitempty"`
	// The new price of one unit in the smallest currency unit, as a decimal string. For example, `"1500"` in `usd` is
	// $15.00 per unit. Must not be negative.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// When the override starts to change prices. Use `now` or `timestamp`.
type V2BillingContractUpdateActionAddTermPricingOverrideStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Details of the pricing override. Required when `type` is `pricing_override`.
type V2BillingContractUpdateActionAddTermPricingOverrideParams struct {
	// Rules that choose which terms the override applies to. For example, `[{type: "include", terms: [{type:
	// "lookup_key", lookup_key: "seats"}]}]` applies the override to the term with the lookup key `seats` only. If you
	// omit it, the override applies to all `recurring_price` and `scheduled_fee` terms on the contract. You can't change
	// it after you create the term.
	Criteria []*V2BillingContractUpdateActionAddTermPricingOverrideCriterionParams `form:"criteria" json:"criteria,omitempty"`
	// When the override stops changing prices. For example, to give a discount for the first three months, set a
	// timestamp three months after `starts_at`. If you omit it, the override has no end date.
	EndsAt *V2BillingContractUpdateActionAddTermPricingOverrideEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// How much to multiply the price by. Required when `type` is `multiply`. You can't change it after you create the
	// term.
	Multiply *V2BillingContractUpdateActionAddTermPricingOverrideMultiplyParams `form:"multiply" json:"multiply,omitempty"`
	// The new price. Required when `type` is `overwrite`. You can't change it after you create the term.
	Overwrite *V2BillingContractUpdateActionAddTermPricingOverrideOverwriteParams `form:"overwrite" json:"overwrite,omitempty"`
	// Decides which override wins when more than one override applies to the same term at the same time. Lower numbers
	// win, so `1` wins over `50`. Must be from 0 to 100. If you omit it, Stripe treats the override as having the lowest
	// priority: it loses to any override that has a priority. Overrides don't combine: only the winning override changes
	// the price. You can't change it after you create the term.
	Priority *int64 `form:"priority" json:"priority,omitempty"`
	// When the override starts to change prices. Use `now` or `timestamp`.
	StartsAt *V2BillingContractUpdateActionAddTermPricingOverrideStartsAtParams `form:"starts_at" json:"starts_at"`
	// How the override changes the price: `multiply` or `overwrite`. You must also send the attribute with the same name.
	// You can't change it after you create the term.
	Type *string `form:"type" json:"type"`
}

// When the term ends. If you omit it, the term is open-ended and continues until you manually end it or cancel the
// contract.
type V2BillingContractUpdateActionAddTermRecurringPriceEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// When the term starts. Use `now` to start at the current time, or `timestamp` to start at a specific time.
type V2BillingContractUpdateActionAddTermRecurringPriceStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Details of the recurring price. Required when `type` is `recurring_price`.
type V2BillingContractUpdateActionAddTermRecurringPriceParams struct {
	// When the term ends. If you omit it, the term is open-ended and continues until you manually end it or cancel the
	// contract.
	EndsAt *V2BillingContractUpdateActionAddTermRecurringPriceEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// The ID of a recurring price, for example `price_123`. The price sets the amount and the billing interval, such as
	// $20 per seat each month. The price must support the contract's currency. You can't change the price after you
	// create the term. To bill a different price, add a new term and end this one.
	Price *string `form:"price" json:"price"`
	// The number of units, for example `"50"` for 50 seats. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// When the term starts. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	StartsAt *V2BillingContractUpdateActionAddTermRecurringPriceStartsAtParams `form:"starts_at" json:"starts_at"`
}

// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
type V2BillingContractUpdateActionAddTermScheduledFeeBillScheduleCustomBillAtParams struct {
	// The timestamp at which the entry should be billed. Required if `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the bill time. Use `now` to bill at the current time, or `timestamp` to bill at a specific time.
	Type *string `form:"type" json:"type"`
}

// The payments, from 1 to 10. Each payment has an amount and a bill time.
type V2BillingContractUpdateActionAddTermScheduledFeeBillScheduleCustomParams struct {
	// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
	// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
	BillAt *V2BillingContractUpdateActionAddTermScheduledFeeBillScheduleCustomBillAtParams `form:"bill_at" json:"bill_at"`
	// The number of units, as a decimal string. Must be greater than zero. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// The price of one unit in the smallest currency unit, as a decimal string. For example, `"250000"` in `usd` is
	// $2,500.00. Must be greater than zero.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal"`
}

// The payments of the fee, with the amount and bill time of each.
type V2BillingContractUpdateActionAddTermScheduledFeeBillScheduleParams struct {
	// The payments, from 1 to 10. Each payment has an amount and a bill time.
	Custom []*V2BillingContractUpdateActionAddTermScheduledFeeBillScheduleCustomParams `form:"custom" json:"custom,omitempty"`
	// The kind of schedule. Use `custom` and list each payment in `custom`.
	Type *string `form:"type" json:"type"`
}

// The exclusive end of the service period. Must be after `starts_at`.
type V2BillingContractUpdateActionAddTermScheduledFeeServicePeriodEndsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The inclusive start of the service period.
type V2BillingContractUpdateActionAddTermScheduledFeeServicePeriodStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
// this period on the invoice and uses it for revenue recognition.
type V2BillingContractUpdateActionAddTermScheduledFeeServicePeriodParams struct {
	// The exclusive end of the service period. Must be after `starts_at`.
	EndsAt *V2BillingContractUpdateActionAddTermScheduledFeeServicePeriodEndsAtParams `form:"ends_at" json:"ends_at"`
	// The inclusive start of the service period.
	StartsAt *V2BillingContractUpdateActionAddTermScheduledFeeServicePeriodStartsAtParams `form:"starts_at" json:"starts_at"`
}

// Details of the scheduled fee. Required when `type` is `scheduled_fee`.
type V2BillingContractUpdateActionAddTermScheduledFeeParams struct {
	// The payments of the fee, with the amount and bill time of each.
	BillSchedule *V2BillingContractUpdateActionAddTermScheduledFeeBillScheduleParams `form:"bill_schedule" json:"bill_schedule"`
	// The ID of the product to bill, for example `prod_123`. You can't change the product after you create the term.
	Product *string `form:"product" json:"product"`
	// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
	// this period on the invoice and uses it for revenue recognition.
	ServicePeriod *V2BillingContractUpdateActionAddTermScheduledFeeServicePeriodParams `form:"service_period" json:"service_period,omitempty"`
}

// When the commitment ends. Omission means no end.
type V2BillingContractUpdateActionAddTermTimeCommitmentEndsAtParams struct {
	// The end timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `ends_at`.
	Type *string `form:"type" json:"type"`
}

// Required when `type` is `notice_period`.
type V2BillingContractUpdateActionAddTermTimeCommitmentNoticePeriodParams struct {
	// The interval type of notice period commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the notice period. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Required when `type` is `recurring_interval`.
type V2BillingContractUpdateActionAddTermTimeCommitmentRecurringIntervalParams struct {
	// The interval type of recurring interval commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the recurring interval. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// When the commitment starts.
type V2BillingContractUpdateActionAddTermTimeCommitmentStartsAtParams struct {
	// The start timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `starts_at`.
	Type *string `form:"type" json:"type"`
}

// Required when `type` is `time_commitment`.
type V2BillingContractUpdateActionAddTermTimeCommitmentParams struct {
	// When the commitment ends. Omission means no end.
	EndsAt *V2BillingContractUpdateActionAddTermTimeCommitmentEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// Required when `type` is `notice_period`.
	NoticePeriod *V2BillingContractUpdateActionAddTermTimeCommitmentNoticePeriodParams `form:"notice_period" json:"notice_period,omitempty"`
	// Required when `type` is `recurring_interval`.
	RecurringInterval *V2BillingContractUpdateActionAddTermTimeCommitmentRecurringIntervalParams `form:"recurring_interval" json:"recurring_interval,omitempty"`
	// When the commitment starts.
	StartsAt *V2BillingContractUpdateActionAddTermTimeCommitmentStartsAtParams `form:"starts_at" json:"starts_at"`
	// The type of cancellation restriction to impose.
	Type *string `form:"type" json:"type"`
}

// A new term to add.
type V2BillingContractUpdateActionAddTermParams struct {
	// Your own unique name for the term, for example `platform_fee`. It must be unique among all terms on the contract.
	// You can use it instead of the term ID to refer to the term in later requests, such as in an `update_term` action or
	// in pricing override `criteria`. You can't change it after you create the term.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Details of the pricing override. Required when `type` is `pricing_override`.
	PricingOverride *V2BillingContractUpdateActionAddTermPricingOverrideParams `form:"pricing_override" json:"pricing_override,omitempty"`
	// Details of the recurring price. Required when `type` is `recurring_price`.
	RecurringPrice *V2BillingContractUpdateActionAddTermRecurringPriceParams `form:"recurring_price" json:"recurring_price,omitempty"`
	// Details of the scheduled fee. Required when `type` is `scheduled_fee`.
	ScheduledFee *V2BillingContractUpdateActionAddTermScheduledFeeParams `form:"scheduled_fee" json:"scheduled_fee,omitempty"`
	// Required when `type` is `time_commitment`.
	TimeCommitment *V2BillingContractUpdateActionAddTermTimeCommitmentParams `form:"time_commitment" json:"time_commitment,omitempty"`
	// The kind of term. You must also send the attribute with the same name. For example, if `type` is `scheduled_fee`,
	// send `scheduled_fee`. You can't change it after you create the term.
	Type *string `form:"type" json:"type"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2BillingContractUpdateActionAddTermParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The term to remove, by ID or `lookup_key`. On a `draft` contract, you can remove any `recurring_price`,
// `pricing_override`, or `scheduled_fee` term. On an `active` contract, you can remove a `recurring_price` or
// `pricing_override` term only before it starts, and a `scheduled_fee` term only before its first bill time.
type V2BillingContractUpdateActionRemoveTermTermParams struct {
	// The ID of the term, for example `ctrm_123`. Required when `type` is `id`.
	ID *string `form:"id" json:"id,omitempty"`
	// The `lookup_key` of the term, for example `seats`. Required when `type` is `lookup_key`.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// How you identify the term: `id` or `lookup_key`.
	Type *string `form:"type" json:"type"`
}

// A term to remove. On a `draft` contract, you can remove any `recurring_price`, `pricing_override`, or
// `scheduled_fee` term. On an `active` contract, you can remove a `recurring_price` or `pricing_override` term only
// before it starts, and a `scheduled_fee` term only before its first bill time.
type V2BillingContractUpdateActionRemoveTermParams struct {
	// The term to remove, by ID or `lookup_key`. On a `draft` contract, you can remove any `recurring_price`,
	// `pricing_override`, or `scheduled_fee` term. On an `active` contract, you can remove a `recurring_price` or
	// `pricing_override` term only before it starts, and a `scheduled_fee` term only before its first bill time.
	Term *V2BillingContractUpdateActionRemoveTermTermParams `form:"term" json:"term"`
}

// A new end time. For example, use `{type: "now"}` to end a pricing override term early, or `{type: "never"}` to
// remove its end date.
type V2BillingContractUpdateActionUpdateTermPricingOverrideEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// A new start time: `now` or `timestamp`. You can change it only before the override starts.
type V2BillingContractUpdateActionUpdateTermPricingOverrideStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Changes to a `pricing_override` term. You can change only its dates. To change the price, criteria, or priority
// of an override that hasn't started, remove it and add a new one. For an override that has started, set its
// `ends_at` to `{type: "now"}` and add a new override.
type V2BillingContractUpdateActionUpdateTermPricingOverrideParams struct {
	// A new end time. For example, use `{type: "now"}` to end a pricing override term early, or `{type: "never"}` to
	// remove its end date.
	EndsAt *V2BillingContractUpdateActionUpdateTermPricingOverrideEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// A new start time: `now` or `timestamp`. You can change it only before the override starts.
	StartsAt *V2BillingContractUpdateActionUpdateTermPricingOverrideStartsAtParams `form:"starts_at" json:"starts_at,omitempty"`
}

// A new end time. For example, use `{type: "now"}` to end the term at the current time, or `{type: "never"}` to
// remove its end date.
type V2BillingContractUpdateActionUpdateTermRecurringPriceEndsAtParams struct {
	// The end time. The term stops immediately before this time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the end time. Use `timestamp` to end at a specific time, `now` to end at the current time, or `never`
	// for no end date.
	Type *string `form:"type" json:"type"`
}

// A new start time. You can change it only before the term starts.
type V2BillingContractUpdateActionUpdateTermRecurringPriceStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// Changes to a `recurring_price` term.
type V2BillingContractUpdateActionUpdateTermRecurringPriceParams struct {
	// A new end time. For example, use `{type: "now"}` to end the term at the current time, or `{type: "never"}` to
	// remove its end date.
	EndsAt *V2BillingContractUpdateActionUpdateTermRecurringPriceEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// The new number of units, for example `"60"` for 60 seats. For a term that has started, the new quantity takes
	// effect at the current time, and Stripe prorates the change. For a term that hasn't started, this changes its
	// starting quantity. You can't change the quantity of a term that has ended.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// A new start time. You can change it only before the term starts.
	StartsAt *V2BillingContractUpdateActionUpdateTermRecurringPriceStartsAtParams `form:"starts_at" json:"starts_at,omitempty"`
}

// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
type V2BillingContractUpdateActionUpdateTermScheduledFeeBillScheduleCustomBillAtParams struct {
	// The timestamp at which the entry should be billed. Required if `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the bill time. Use `now` to bill at the current time, or `timestamp` to bill at a specific time.
	Type *string `form:"type" json:"type"`
}

// Up to 10 payments that replace all unbilled payments. Payments that Stripe already billed stay unchanged. To cancel
// all unbilled payments, send an empty list.
type V2BillingContractUpdateActionUpdateTermScheduledFeeBillScheduleCustomParams struct {
	// When Stripe bills this payment. Use type `now` to bill at the current time, or provide a specific timestamp.
	// Stripe sets the time once per request, so a retry with the same idempotency key keeps the same time.
	BillAt *V2BillingContractUpdateActionUpdateTermScheduledFeeBillScheduleCustomBillAtParams `form:"bill_at" json:"bill_at"`
	// The number of units, as a decimal string. Must be greater than zero. Defaults to `"1"`.
	Quantity *decimal.Decimal `form:"quantity" json:"quantity,omitempty"`
	// The price of one unit in the smallest currency unit, as a decimal string. For example, `"250000"` in `usd` is
	// $2,500.00. Must be greater than zero.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal"`
}

// A new list of the payments that Stripe hasn't billed yet. It replaces all unbilled payments. Payments that Stripe
// already billed can't change.
type V2BillingContractUpdateActionUpdateTermScheduledFeeBillScheduleParams struct {
	// Up to 10 payments that replace all unbilled payments. Payments that Stripe already billed stay unchanged. To cancel
	// all unbilled payments, send an empty list.
	Custom []*V2BillingContractUpdateActionUpdateTermScheduledFeeBillScheduleCustomParams `form:"custom" json:"custom,omitempty"`
	// The kind of schedule. Use `custom` and list each payment in `custom`.
	Type *string `form:"type" json:"type"`
}

// The exclusive end of the service period. Must be after `starts_at`.
type V2BillingContractUpdateActionUpdateTermScheduledFeeServicePeriodEndsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// The inclusive start of the service period.
type V2BillingContractUpdateActionUpdateTermScheduledFeeServicePeriodStartsAtParams struct {
	// The start time. Required when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// How to set the start time. Use `now` to start at the current time, or `timestamp` to start at a specific time.
	Type *string `form:"type" json:"type"`
}

// A new service period.
type V2BillingContractUpdateActionUpdateTermScheduledFeeServicePeriodParams struct {
	// The exclusive end of the service period. Must be after `starts_at`.
	EndsAt *V2BillingContractUpdateActionUpdateTermScheduledFeeServicePeriodEndsAtParams `form:"ends_at" json:"ends_at"`
	// The inclusive start of the service period.
	StartsAt *V2BillingContractUpdateActionUpdateTermScheduledFeeServicePeriodStartsAtParams `form:"starts_at" json:"starts_at"`
}

// Changes to a `scheduled_fee` term.
type V2BillingContractUpdateActionUpdateTermScheduledFeeParams struct {
	// A new list of the payments that Stripe hasn't billed yet. It replaces all unbilled payments. Payments that Stripe
	// already billed can't change.
	BillSchedule *V2BillingContractUpdateActionUpdateTermScheduledFeeBillScheduleParams `form:"bill_schedule" json:"bill_schedule,omitempty"`
	// A new service period.
	ServicePeriod *V2BillingContractUpdateActionUpdateTermScheduledFeeServicePeriodParams `form:"service_period" json:"service_period,omitempty"`
}

// The term to update, by ID or `lookup_key`.
type V2BillingContractUpdateActionUpdateTermTermParams struct {
	// The ID of the term, for example `ctrm_123`. Required when `type` is `id`.
	ID *string `form:"id" json:"id,omitempty"`
	// The `lookup_key` of the term, for example `seats`. Required when `type` is `lookup_key`.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// How you identify the term: `id` or `lookup_key`.
	Type *string `form:"type" json:"type"`
}

// When the commitment ends. `null` means the commitment has no end.
type V2BillingContractUpdateActionUpdateTermTimeCommitmentEndsAtParams struct {
	// The end timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `ends_at`.
	Type *string `form:"type" json:"type"`
}

// Update the `notice_period` commitment.
type V2BillingContractUpdateActionUpdateTermTimeCommitmentNoticePeriodParams struct {
	// The interval type of notice period commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the notice period. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Update the `recurring_interval` commitment.
type V2BillingContractUpdateActionUpdateTermTimeCommitmentRecurringIntervalParams struct {
	// The interval type of recurring interval commitment.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals in the recurring interval. Defaults to 1 when omitted.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// When the commitment starts.
type V2BillingContractUpdateActionUpdateTermTimeCommitmentStartsAtParams struct {
	// The start timestamp. Required only when `type` is `timestamp`.
	Timestamp *time.Time `form:"timestamp" json:"timestamp,omitempty"`
	// The type of `starts_at`.
	Type *string `form:"type" json:"type"`
}

// Must match the existing term's type. The time commitment type is immutable.
type V2BillingContractUpdateActionUpdateTermTimeCommitmentParams struct {
	// When the commitment ends. `null` means the commitment has no end.
	EndsAt *V2BillingContractUpdateActionUpdateTermTimeCommitmentEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// Update the `notice_period` commitment.
	NoticePeriod *V2BillingContractUpdateActionUpdateTermTimeCommitmentNoticePeriodParams `form:"notice_period" json:"notice_period,omitempty"`
	// Update the `recurring_interval` commitment.
	RecurringInterval *V2BillingContractUpdateActionUpdateTermTimeCommitmentRecurringIntervalParams `form:"recurring_interval" json:"recurring_interval,omitempty"`
	// When the commitment starts.
	StartsAt *V2BillingContractUpdateActionUpdateTermTimeCommitmentStartsAtParams `form:"starts_at" json:"starts_at,omitempty"`
}

// Changes to an existing term.
type V2BillingContractUpdateActionUpdateTermParams struct {
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object. To remove a key, set its value to `null`. Omitted keys stay unchanged.
	Metadata map[string]*string `form:"metadata" json:"metadata,omitempty"`
	// Changes to a `pricing_override` term. You can change only its dates. To change the price, criteria, or priority
	// of an override that hasn't started, remove it and add a new one. For an override that has started, set its
	// `ends_at` to `{type: "now"}` and add a new override.
	PricingOverride *V2BillingContractUpdateActionUpdateTermPricingOverrideParams `form:"pricing_override" json:"pricing_override,omitempty"`
	// Changes to a `recurring_price` term.
	RecurringPrice *V2BillingContractUpdateActionUpdateTermRecurringPriceParams `form:"recurring_price" json:"recurring_price,omitempty"`
	// Changes to a `scheduled_fee` term.
	ScheduledFee *V2BillingContractUpdateActionUpdateTermScheduledFeeParams `form:"scheduled_fee" json:"scheduled_fee,omitempty"`
	// The term to update, by ID or `lookup_key`.
	Term *V2BillingContractUpdateActionUpdateTermTermParams `form:"term" json:"term"`
	// Must match the existing term's type. The time commitment type is immutable.
	TimeCommitment *V2BillingContractUpdateActionUpdateTermTimeCommitmentParams `form:"time_commitment" json:"time_commitment,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2BillingContractUpdateActionUpdateTermParams) AddMetadata(key string, value *string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]*string)
	}

	p.Metadata[key] = value
}

// Changes to the contract's terms. Stripe applies all actions together: if one action fails, Stripe applies none of
// them. For example, to add 10 seats and end a pricing override term early in one request, send two `update_term`
// actions: one that sets the seat term's `recurring_price.quantity` to the new total, and one that sets the pricing
// override term's `pricing_override.ends_at` to `{type: "now"}`.
type V2BillingContractUpdateActionParams struct {
	// A new term to add.
	AddTerm *V2BillingContractUpdateActionAddTermParams `form:"add_term" json:"add_term,omitempty"`
	// A term to remove. On a `draft` contract, you can remove any `recurring_price`, `pricing_override`, or
	// `scheduled_fee` term. On an `active` contract, you can remove a `recurring_price` or `pricing_override` term only
	// before it starts, and a `scheduled_fee` term only before its first bill time.
	RemoveTerm *V2BillingContractUpdateActionRemoveTermParams `form:"remove_term" json:"remove_term,omitempty"`
	// The kind of change: `add_term`, `update_term`, or `remove_term`. You must also send the attribute with the same
	// name.
	Type *string `form:"type" json:"type"`
	// Changes to an existing term.
	UpdateTerm *V2BillingContractUpdateActionUpdateTermParams `form:"update_term" json:"update_term,omitempty"`
}

// How long the customer has to pay an invoice before it's past due. For example, `{interval: "day", interval_count:
// 30}` gives the customer 30 days. You can set this only when `collection_method` is `send_invoice`.
type V2BillingContractUpdateBillingSettingsInvoiceTimeUntilDueParams struct {
	// The unit of time: `day`, `week`, `month`, or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of units. For example, `30` with an `interval` of `day` is 30 days.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// How Stripe calculates tax on the contract's invoices. For example, use `{type: "automatic"}` to let Stripe Tax
// calculate tax.
type V2BillingContractUpdateBillingSettingsTaxParams struct {
	// How Stripe calculates tax. Use `automatic` to let Stripe Tax calculate tax based on the customer's information.
	Type *string `form:"type" json:"type"`
}

// Changes to how Stripe calculates and collects the contract's invoices. Omitted settings stay unchanged.
type V2BillingContractUpdateBillingSettingsParams struct {
	// How Stripe collects payment. With `charge_automatically`, Stripe charges the customer's payment method. With
	// `send_invoice`, Stripe emails the invoice and the customer pays it by the due date.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// The ID of the payment method to charge for the contract's invoices, for example `pm_123`. To fall back to the
	// customer's default payment method, set this to `null` or an empty string. Omitted values stay unchanged.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// How long the customer has to pay an invoice before it's past due. For example, `{interval: "day", interval_count:
	// 30}` gives the customer 30 days. You can set this only when `collection_method` is `send_invoice`.
	InvoiceTimeUntilDue *V2BillingContractUpdateBillingSettingsInvoiceTimeUntilDueParams `form:"invoice_time_until_due" json:"invoice_time_until_due,omitempty"`
	// The ID of a payment method configuration, for example `pmc_123`. It controls which payment methods the customer can
	// use to pay invoices. To fall back to the customer's setting or your account's default, set this to `null` or an
	// empty string.
	PaymentMethodConfiguration *string `form:"payment_method_configuration" json:"payment_method_configuration,omitempty"`
	// How Stripe calculates tax on the contract's invoices. For example, use `{type: "automatic"}` to let Stripe Tax
	// calculate tax.
	Tax *V2BillingContractUpdateBillingSettingsTaxParams `form:"tax" json:"tax,omitempty"`
}

// Set `type` to `none` to remove a pending cancellation. Omission leaves it unchanged.
type V2BillingContractUpdateCancellationEffectiveAtParams struct {
	// The cancellation update to apply.
	Type *string `form:"type" json:"type"`
}

// Update scheduled cancellation. Applies before term actions.
type V2BillingContractUpdateCancellationParams struct {
	// Set `type` to `none` to remove a pending cancellation. Omission leaves it unchanged.
	EffectiveAt *V2BillingContractUpdateCancellationEffectiveAtParams `form:"effective_at" json:"effective_at,omitempty"`
}

// Updates a `draft` or `active` contract.
// You can change the contract's details (such as `metadata` or `billing_settings`) and change its terms with
// `actions`. For example, you can add a recurring price term, change a seat quantity, or end a pricing override term
// early. Stripe applies all actions in one request together: if one action fails, Stripe applies none of them.
// Updating a term is more limited than adding one. You can change some attributes of a term but not others. For
// example, you can change the `quantity` of a `recurring_price` term, but not its `price`. For details, see
// `update_term`.
// Stripe prorates changes to an `active` contract. You can't update a contract that is `ended` or `canceled`.
type V2BillingContractUpdateParams struct {
	Params `form:"*"`
	// Changes to the contract's terms. Stripe applies all actions together: if one action fails, Stripe applies none of
	// them. For example, to add 10 seats and end a pricing override term early in one request, send two `update_term`
	// actions: one that sets the seat term's `recurring_price.quantity` to the new total, and one that sets the pricing
	// override term's `pricing_override.ends_at` to `{type: "now"}`.
	Actions []*V2BillingContractUpdateActionParams `form:"actions" json:"actions,omitempty"`
	// Changes to how Stripe calculates and collects the contract's invoices. Omitted settings stay unchanged.
	BillingSettings *V2BillingContractUpdateBillingSettingsParams `form:"billing_settings" json:"billing_settings,omitempty"`
	// Update scheduled cancellation. Applies before term actions.
	Cancellation *V2BillingContractUpdateCancellationParams `form:"cancellation" json:"cancellation,omitempty"`
	// Your own reference number for the contract, for example `C-2026-0001`. You can change it only while the contract is
	// a `draft`. It must be unique among your `draft` and `active` contracts. Maximum length of 200 characters.
	ContractNumber *string `form:"contract_number" json:"contract_number,omitempty"`
	// Extra data to add to the response. The response doesn't contain the contract's terms or billing settings unless you
	// include them. For example, pass `include: ["terms"]` to get the terms.
	Include []*string `form:"include" json:"include,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object. To remove a key, set its value to `null`. Omitted keys stay unchanged.
	Metadata map[string]*string `form:"metadata" json:"metadata,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2BillingContractUpdateParams) AddMetadata(key string, value *string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]*string)
	}

	p.Metadata[key] = value
}
