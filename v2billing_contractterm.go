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

// Whether the rule selects terms (`include`) or removes them from the selection (`exclude`).
type V2BillingContractTermPricingOverrideCriterionType string

// List of values that V2BillingContractTermPricingOverrideCriterionType can take
const (
	V2BillingContractTermPricingOverrideCriterionTypeExclude V2BillingContractTermPricingOverrideCriterionType = "exclude"
	V2BillingContractTermPricingOverrideCriterionTypeInclude V2BillingContractTermPricingOverrideCriterionType = "include"
)

// How the new price calculates the amount. With `per_unit`, each unit costs `unit_amount_decimal`. With `tiered`, the
// price depends on the quantity, as set in `tiers`.
type V2BillingContractTermPricingOverrideOverwriteBillingScheme string

// List of values that V2BillingContractTermPricingOverrideOverwriteBillingScheme can take
const (
	V2BillingContractTermPricingOverrideOverwriteBillingSchemePerUnit V2BillingContractTermPricingOverrideOverwriteBillingScheme = "per_unit"
	V2BillingContractTermPricingOverrideOverwriteBillingSchemeTiered  V2BillingContractTermPricingOverrideOverwriteBillingScheme = "tiered"
)

// How Stripe uses `tiers`: `graduated` or `volume`. For more information, see [tiered
// pricing](https://docs.stripe.com/docs/subscriptions/pricing-models/tiered-pricing).
type V2BillingContractTermPricingOverrideOverwriteTiersMode string

// List of values that V2BillingContractTermPricingOverrideOverwriteTiersMode can take
const (
	V2BillingContractTermPricingOverrideOverwriteTiersModeGraduated V2BillingContractTermPricingOverrideOverwriteTiersMode = "graduated"
	V2BillingContractTermPricingOverrideOverwriteTiersModeVolume    V2BillingContractTermPricingOverrideOverwriteTiersMode = "volume"
)

// How the override changes the price. With `multiply`, Stripe multiplies the original price by a factor, for example
// `0.8` for 20% off. With `overwrite`, Stripe replaces the original price with a new price.
type V2BillingContractTermPricingOverrideType string

// List of values that V2BillingContractTermPricingOverrideType can take
const (
	V2BillingContractTermPricingOverrideTypeMultiply  V2BillingContractTermPricingOverrideType = "multiply"
	V2BillingContractTermPricingOverrideTypeOverwrite V2BillingContractTermPricingOverrideType = "overwrite"
)

// The kind of schedule. With `custom`, each payment is listed in `custom`.
type V2BillingContractTermScheduledFeeBillScheduleType string

// List of values that V2BillingContractTermScheduledFeeBillScheduleType can take
const (
	V2BillingContractTermScheduledFeeBillScheduleTypeCustom V2BillingContractTermScheduledFeeBillScheduleType = "custom"
)

// The interval type of notice period commitment.
type V2BillingContractTermTimeCommitmentNoticePeriodInterval string

// List of values that V2BillingContractTermTimeCommitmentNoticePeriodInterval can take
const (
	V2BillingContractTermTimeCommitmentNoticePeriodIntervalDay   V2BillingContractTermTimeCommitmentNoticePeriodInterval = "day"
	V2BillingContractTermTimeCommitmentNoticePeriodIntervalMonth V2BillingContractTermTimeCommitmentNoticePeriodInterval = "month"
	V2BillingContractTermTimeCommitmentNoticePeriodIntervalWeek  V2BillingContractTermTimeCommitmentNoticePeriodInterval = "week"
	V2BillingContractTermTimeCommitmentNoticePeriodIntervalYear  V2BillingContractTermTimeCommitmentNoticePeriodInterval = "year"
)

// The interval type of recurring interval commitment.
type V2BillingContractTermTimeCommitmentRecurringIntervalInterval string

// List of values that V2BillingContractTermTimeCommitmentRecurringIntervalInterval can take
const (
	V2BillingContractTermTimeCommitmentRecurringIntervalIntervalDay   V2BillingContractTermTimeCommitmentRecurringIntervalInterval = "day"
	V2BillingContractTermTimeCommitmentRecurringIntervalIntervalMonth V2BillingContractTermTimeCommitmentRecurringIntervalInterval = "month"
	V2BillingContractTermTimeCommitmentRecurringIntervalIntervalWeek  V2BillingContractTermTimeCommitmentRecurringIntervalInterval = "week"
	V2BillingContractTermTimeCommitmentRecurringIntervalIntervalYear  V2BillingContractTermTimeCommitmentRecurringIntervalInterval = "year"
)

// The type of `starts_at`.
type V2BillingContractTermTimeCommitmentStartsAtType string

// List of values that V2BillingContractTermTimeCommitmentStartsAtType can take
const (
	V2BillingContractTermTimeCommitmentStartsAtTypeActivation V2BillingContractTermTimeCommitmentStartsAtType = "activation"
	V2BillingContractTermTimeCommitmentStartsAtTypeTimestamp  V2BillingContractTermTimeCommitmentStartsAtType = "timestamp"
)

// The type of cancellation restriction imposed by this commitment.
type V2BillingContractTermTimeCommitmentType string

// List of values that V2BillingContractTermTimeCommitmentType can take
const (
	V2BillingContractTermTimeCommitmentTypeBillingPeriod     V2BillingContractTermTimeCommitmentType = "billing_period"
	V2BillingContractTermTimeCommitmentTypeFullTerm          V2BillingContractTermTimeCommitmentType = "full_term"
	V2BillingContractTermTimeCommitmentTypeNoticePeriod      V2BillingContractTermTimeCommitmentType = "notice_period"
	V2BillingContractTermTimeCommitmentTypeRecurringInterval V2BillingContractTermTimeCommitmentType = "recurring_interval"
)

// The kind of term. The attribute with the same name as the type holds the term's details. For example, if `type` is
// `recurring_price`, then `recurring_price` holds the details of the term.
type V2BillingContractTermType string

// List of values that V2BillingContractTermType can take
const (
	V2BillingContractTermTypePricingOverride V2BillingContractTermType = "pricing_override"
	V2BillingContractTermTypeRecurringPrice  V2BillingContractTermType = "recurring_price"
	V2BillingContractTermTypeScheduledFee    V2BillingContractTermType = "scheduled_fee"
	V2BillingContractTermTypeTimeCommitment  V2BillingContractTermType = "time_commitment"
)

// Rules that choose which terms the override applies to. If this is empty, the override applies to all
// `recurring_price` and `scheduled_fee` terms on the contract.
type V2BillingContractTermPricingOverrideCriterion struct {
	// The IDs of the `recurring_price` and `scheduled_fee` terms that the rule names.
	Terms []string `json:"terms,omitempty"`
	// Whether the rule selects terms (`include`) or removes them from the selection (`exclude`).
	Type V2BillingContractTermPricingOverrideCriterionType `json:"type"`
}

// When the override stops changing prices. Empty if the override is open-ended.
type V2BillingContractTermPricingOverrideEndsAt struct {
	// The exclusive end time.
	Timestamp time.Time `json:"timestamp"`
}

// How much to multiply the price by. Present when `type` is `multiply`.
type V2BillingContractTermPricingOverrideMultiply struct {
	// The number to multiply the original price by, as a decimal string. For example, `"0.85"` gives 15% off, and `"1.1"`
	// adds 10%.
	Factor decimal.Decimal `json:"factor"`
}

// The price tiers, from the lowest quantity to the highest.
type V2BillingContractTermPricingOverrideOverwriteTier struct {
	// A fixed amount for the tier in the smallest currency unit, as a decimal string. With `graduated`, Stripe adds the
	// flat amount of each tier that the quantity reaches. With `volume`, Stripe adds only the flat amount of the selected
	// tier.
	FlatAmountDecimal decimal.Decimal `json:"flat_amount_decimal,omitempty"`
	// The price of each unit in this tier in the smallest currency unit, as a decimal string.
	UnitAmountDecimal decimal.Decimal `json:"unit_amount_decimal,omitempty"`
	// The largest quantity in this tier. The tier includes this quantity. Empty for the last tier, which has no upper
	// limit.
	UpTo int64 `json:"up_to,string,omitempty"`
}

// The new price. Present when `type` is `overwrite`.
type V2BillingContractTermPricingOverrideOverwrite struct {
	// How the new price calculates the amount. With `per_unit`, each unit costs `unit_amount_decimal`. With `tiered`, the
	// price depends on the quantity, as set in `tiers`.
	BillingScheme V2BillingContractTermPricingOverrideOverwriteBillingScheme `json:"billing_scheme,omitempty"`
	// The price tiers, from the lowest quantity to the highest.
	Tiers []*V2BillingContractTermPricingOverrideOverwriteTier `json:"tiers,omitempty"`
	// How Stripe uses `tiers`: `graduated` or `volume`. For more information, see [tiered
	// pricing](https://docs.stripe.com/docs/subscriptions/pricing-models/tiered-pricing).
	TiersMode V2BillingContractTermPricingOverrideOverwriteTiersMode `json:"tiers_mode,omitempty"`
	// The new price of one unit in the smallest currency unit, as a decimal string. For example, `"1500"` in `usd` is
	// $15.00 per unit.
	UnitAmountDecimal decimal.Decimal `json:"unit_amount_decimal,omitempty"`
}

// When the override starts to change prices.
type V2BillingContractTermPricingOverrideStartsAt struct {
	// The start time. The period includes this exact time.
	Timestamp time.Time `json:"timestamp"`
}

// Details of the pricing override. Present when `type` is `pricing_override`.
type V2BillingContractTermPricingOverride struct {
	// Rules that choose which terms the override applies to. If this is empty, the override applies to all
	// `recurring_price` and `scheduled_fee` terms on the contract.
	Criteria []*V2BillingContractTermPricingOverrideCriterion `json:"criteria"`
	// When the override stops changing prices. Empty if the override is open-ended.
	EndsAt *V2BillingContractTermPricingOverrideEndsAt `json:"ends_at,omitempty"`
	// How much to multiply the price by. Present when `type` is `multiply`.
	Multiply *V2BillingContractTermPricingOverrideMultiply `json:"multiply,omitempty"`
	// The new price. Present when `type` is `overwrite`.
	Overwrite *V2BillingContractTermPricingOverrideOverwrite `json:"overwrite,omitempty"`
	// Decides which override wins when more than one override applies to the same term at the same time. Lower numbers
	// win. An override without a priority loses to any override that has one. If two overrides have the same priority, or
	// neither has one, an `overwrite` override wins over a `multiply` override. If they're also the same type, the
	// override that comes first in the contract's list of terms wins. Overrides don't combine: only the winning override
	// changes the price.
	Priority int64 `json:"priority,omitempty"`
	// When the override starts to change prices.
	StartsAt *V2BillingContractTermPricingOverrideStartsAt `json:"starts_at"`
	// How the override changes the price. With `multiply`, Stripe multiplies the original price by a factor, for example
	// `0.8` for 20% off. With `overwrite`, Stripe replaces the original price with a new price.
	Type V2BillingContractTermPricingOverrideType `json:"type"`
}

// The exclusive end of the term. Empty if the term is open-ended.
type V2BillingContractTermRecurringPriceEndsAt struct {
	// The exclusive end time.
	Timestamp time.Time `json:"timestamp"`
}

// When the term starts.
type V2BillingContractTermRecurringPriceStartsAt struct {
	// The start time. The period includes this exact time.
	Timestamp time.Time `json:"timestamp"`
}

// Details of the recurring price. Present when `type` is `recurring_price`.
type V2BillingContractTermRecurringPrice struct {
	// The exclusive end of the term. Empty if the term is open-ended.
	EndsAt *V2BillingContractTermRecurringPriceEndsAt `json:"ends_at,omitempty"`
	// The ID of the recurring price to bill, for example `price_123`. The price sets the amount and the billing interval,
	// such as $20 per seat each month.
	Price string `json:"price"`
	// The current number of units, as a decimal string. For example, `"50"` for 50 seats. To see how the quantity changed
	// over time, use the List contract term quantity changes endpoint.
	Quantity decimal.Decimal `json:"quantity,omitempty"`
	// When the term starts.
	StartsAt *V2BillingContractTermRecurringPriceStartsAt `json:"starts_at"`
}

// When Stripe bills this payment.
type V2BillingContractTermScheduledFeeBillScheduleCustomBillAt struct {
	// The time at which Stripe bills the amount.
	Timestamp time.Time `json:"timestamp"`
}

// The payments, with the amount and bill time of each. Payments that Stripe already billed stay in the list.
type V2BillingContractTermScheduledFeeBillScheduleCustom struct {
	// When Stripe bills this payment.
	BillAt *V2BillingContractTermScheduledFeeBillScheduleCustomBillAt `json:"bill_at"`
	// The number of units, as a decimal string. For example, a `unit_amount_decimal` of `"10000"` and a `quantity` of
	// `"3"` bills $300.00 in `usd`.
	Quantity decimal.Decimal `json:"quantity"`
	// The price of one unit in the smallest currency unit, as a decimal string. For example, `"250000"` in `usd` is
	// $2,500.00.
	UnitAmountDecimal decimal.Decimal `json:"unit_amount_decimal"`
}

// The payments of the fee, with the amount and bill time of each. Payments that Stripe already billed stay in the
// list.
type V2BillingContractTermScheduledFeeBillSchedule struct {
	// The payments, with the amount and bill time of each. Payments that Stripe already billed stay in the list.
	Custom []*V2BillingContractTermScheduledFeeBillScheduleCustom `json:"custom"`
	// The kind of schedule. With `custom`, each payment is listed in `custom`.
	Type V2BillingContractTermScheduledFeeBillScheduleType `json:"type"`
}

// The exclusive end of the service period.
type V2BillingContractTermScheduledFeeServicePeriodEndsAt struct {
	// The exclusive end time.
	Timestamp time.Time `json:"timestamp"`
}

// The inclusive start of the service period.
type V2BillingContractTermScheduledFeeServicePeriodStartsAt struct {
	// The start time. The period includes this exact time.
	Timestamp time.Time `json:"timestamp"`
}

// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
// this period on the invoice and uses it for revenue recognition.
type V2BillingContractTermScheduledFeeServicePeriod struct {
	// The exclusive end of the service period.
	EndsAt *V2BillingContractTermScheduledFeeServicePeriodEndsAt `json:"ends_at"`
	// The inclusive start of the service period.
	StartsAt *V2BillingContractTermScheduledFeeServicePeriodStartsAt `json:"starts_at"`
}

// Details of the scheduled fee. Present when `type` is `scheduled_fee`.
type V2BillingContractTermScheduledFee struct {
	// The payments of the fee, with the amount and bill time of each. Payments that Stripe already billed stay in the
	// list.
	BillSchedule *V2BillingContractTermScheduledFeeBillSchedule `json:"bill_schedule"`
	// The ID of the product that the fee bills, for example `prod_123`.
	Product string `json:"product"`
	// The period that the fee pays for, for example the year of onboarding support that a setup fee covers. Stripe shows
	// this period on the invoice and uses it for revenue recognition.
	ServicePeriod *V2BillingContractTermScheduledFeeServicePeriod `json:"service_period,omitempty"`
}

// When the commitment ends. `null` means the commitment has no end.
type V2BillingContractTermTimeCommitmentEndsAt struct {
	// The exclusive end time.
	Timestamp time.Time `json:"timestamp"`
}

// Present when `type` is `notice_period`.
type V2BillingContractTermTimeCommitmentNoticePeriod struct {
	// The interval type of notice period commitment.
	Interval V2BillingContractTermTimeCommitmentNoticePeriodInterval `json:"interval"`
	// The number of intervals in the notice period.
	IntervalCount int64 `json:"interval_count"`
}

// Present when `type` is `recurring_interval`.
type V2BillingContractTermTimeCommitmentRecurringInterval struct {
	// The interval type of recurring interval commitment.
	Interval V2BillingContractTermTimeCommitmentRecurringIntervalInterval `json:"interval"`
	// The number of intervals in the recurring interval.
	IntervalCount int64 `json:"interval_count"`
}

// When the commitment starts.
type V2BillingContractTermTimeCommitmentStartsAt struct {
	// The start timestamp.
	Timestamp time.Time `json:"timestamp,omitempty"`
	// The type of `starts_at`.
	Type V2BillingContractTermTimeCommitmentStartsAtType `json:"type"`
}

// Present when `type` is `time_commitment`.
type V2BillingContractTermTimeCommitment struct {
	// When the commitment ends. `null` means the commitment has no end.
	EndsAt *V2BillingContractTermTimeCommitmentEndsAt `json:"ends_at,omitempty"`
	// Present when `type` is `notice_period`.
	NoticePeriod *V2BillingContractTermTimeCommitmentNoticePeriod `json:"notice_period,omitempty"`
	// Present when `type` is `recurring_interval`.
	RecurringInterval *V2BillingContractTermTimeCommitmentRecurringInterval `json:"recurring_interval,omitempty"`
	// When the commitment starts.
	StartsAt *V2BillingContractTermTimeCommitmentStartsAt `json:"starts_at"`
	// The type of cancellation restriction imposed by this commitment.
	Type V2BillingContractTermTimeCommitmentType `json:"type"`
}

// A term is one part of a contract's agreement. Each term has a `type`, and the attribute with the same name holds its
// details. For example, a term with `type: "recurring_price"` has its details in `recurring_price`. A `recurring_price`
// term bills a recurring price on a regular interval, such as 50 seats at $20 per seat each month. A `scheduled_fee`
// term bills a product for amounts at times that you choose, such as a $5,000 setup fee. A `pricing_override` term
// changes the price of other terms for a period of time, such as 20% off for the first three months. Terms keep a
// display order, and new terms show first. Give a term a `lookup_key` so that you can refer to it by your own name
// instead of its ID.
type V2BillingContractTerm struct {
	APIResource
	// Unique identifier for the term, for example `ctrm_123`. The ID stays the same when you update the term.
	ID string `json:"id"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// Your own unique name for the term, for example `platform_fee`. You can use it instead of the term ID to refer to
	// the term in requests. It's unique among all terms on the contract.
	LookupKey string `json:"lookup_key,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object.
	Metadata map[string]string `json:"metadata,omitempty"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// Details of the pricing override. Present when `type` is `pricing_override`.
	PricingOverride *V2BillingContractTermPricingOverride `json:"pricing_override,omitempty"`
	// Details of the recurring price. Present when `type` is `recurring_price`.
	RecurringPrice *V2BillingContractTermRecurringPrice `json:"recurring_price,omitempty"`
	// Details of the scheduled fee. Present when `type` is `scheduled_fee`.
	ScheduledFee *V2BillingContractTermScheduledFee `json:"scheduled_fee,omitempty"`
	// Present when `type` is `time_commitment`.
	TimeCommitment *V2BillingContractTermTimeCommitment `json:"time_commitment,omitempty"`
	// The kind of term. The attribute with the same name as the type holds the term's details. For example, if `type` is
	// `recurring_price`, then `recurring_price` holds the details of the term.
	Type V2BillingContractTermType `json:"type"`
}
