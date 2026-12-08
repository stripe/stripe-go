//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"encoding/json"
	"github.com/shopspring/decimal"
	"github.com/stripe/stripe-go/v87/form"
)

// Type of the account referenced.
type QuoteAutomaticTaxLiabilityType string

// List of values that QuoteAutomaticTaxLiabilityType can take
const (
	QuoteAutomaticTaxLiabilityTypeAccount     QuoteAutomaticTaxLiabilityType = "account"
	QuoteAutomaticTaxLiabilityTypeApplication QuoteAutomaticTaxLiabilityType = "application"
	QuoteAutomaticTaxLiabilityTypeSelf        QuoteAutomaticTaxLiabilityType = "self"
)

// The status of the most recent automated tax calculation for this quote.
type QuoteAutomaticTaxStatus string

// List of values that QuoteAutomaticTaxStatus can take
const (
	QuoteAutomaticTaxStatusComplete               QuoteAutomaticTaxStatus = "complete"
	QuoteAutomaticTaxStatusFailed                 QuoteAutomaticTaxStatus = "failed"
	QuoteAutomaticTaxStatusRequiresLocationInputs QuoteAutomaticTaxStatus = "requires_location_inputs"
)

// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay invoices at the end of the subscription cycle or on finalization using the default payment method attached to the subscription or customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`. Defaults to `charge_automatically`.
type QuoteCollectionMethod string

// List of values that QuoteCollectionMethod can take
const (
	QuoteCollectionMethodChargeAutomatically QuoteCollectionMethod = "charge_automatically"
	QuoteCollectionMethodSendInvoice         QuoteCollectionMethod = "send_invoice"
)

// The reason the reestimation failed.
type QuoteComputedLastReestimationDetailsFailedReason string

// List of values that QuoteComputedLastReestimationDetailsFailedReason can take
const (
	QuoteComputedLastReestimationDetailsFailedReasonAutomationFailure QuoteComputedLastReestimationDetailsFailedReason = "automation_failure"
	QuoteComputedLastReestimationDetailsFailedReasonInternalError     QuoteComputedLastReestimationDetailsFailedReason = "internal_error"
)

// Latest status of the reestimation.
type QuoteComputedLastReestimationDetailsStatus string

// List of values that QuoteComputedLastReestimationDetailsStatus can take
const (
	QuoteComputedLastReestimationDetailsStatusFailed     QuoteComputedLastReestimationDetailsStatus = "failed"
	QuoteComputedLastReestimationDetailsStatusInProgress QuoteComputedLastReestimationDetailsStatus = "in_progress"
	QuoteComputedLastReestimationDetailsStatusSucceeded  QuoteComputedLastReestimationDetailsStatus = "succeeded"
)

// The frequency at which a subscription is billed. One of `day`, `week`, `month` or `year`.
type QuoteComputedRecurringInterval string

// List of values that QuoteComputedRecurringInterval can take
const (
	QuoteComputedRecurringIntervalDay   QuoteComputedRecurringInterval = "day"
	QuoteComputedRecurringIntervalMonth QuoteComputedRecurringInterval = "month"
	QuoteComputedRecurringIntervalWeek  QuoteComputedRecurringInterval = "week"
	QuoteComputedRecurringIntervalYear  QuoteComputedRecurringInterval = "year"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason string

// List of values that QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason can take
const (
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonCustomerExempt       QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "customer_exempt"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonNotCollecting        QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "not_collecting"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonNotSubjectToTax      QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "not_subject_to_tax"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonNotSupported         QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "not_supported"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonPortionProductExempt QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "portion_product_exempt"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonPortionReducedRated  QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "portion_reduced_rated"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonPortionStandardRated QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "portion_standard_rated"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonProductExempt        QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonProductExemptHoliday QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt_holiday"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonProportionallyRated  QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "proportionally_rated"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonReducedRated         QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "reduced_rated"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonReverseCharge        QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "reverse_charge"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonStandardRated        QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "standard_rated"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonTaxableBasisReduced  QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "taxable_basis_reduced"
	QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonZeroRated            QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason = "zero_rated"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason string

// List of values that QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason can take
const (
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonCustomerExempt       QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "customer_exempt"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonNotCollecting        QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "not_collecting"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonNotSubjectToTax      QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "not_subject_to_tax"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonNotSupported         QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "not_supported"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonPortionProductExempt QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "portion_product_exempt"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonPortionReducedRated  QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "portion_reduced_rated"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonPortionStandardRated QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "portion_standard_rated"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonProductExempt        QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonProductExemptHoliday QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt_holiday"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonProportionallyRated  QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "proportionally_rated"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonReducedRated         QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "reduced_rated"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonReverseCharge        QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "reverse_charge"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonStandardRated        QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "standard_rated"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonTaxableBasisReduced  QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "taxable_basis_reduced"
	QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonZeroRated            QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason = "zero_rated"
)

// Type of the account referenced.
type QuoteInvoiceSettingsIssuerType string

// List of values that QuoteInvoiceSettingsIssuerType can take
const (
	QuoteInvoiceSettingsIssuerTypeAccount     QuoteInvoiceSettingsIssuerType = "account"
	QuoteInvoiceSettingsIssuerTypeApplication QuoteInvoiceSettingsIssuerType = "application"
	QuoteInvoiceSettingsIssuerTypeSelf        QuoteInvoiceSettingsIssuerType = "self"
)

// The status of the quote.
type QuoteStatus string

// List of values that QuoteStatus can take
const (
	QuoteStatusAccepted  QuoteStatus = "accepted"
	QuoteStatusAccepting QuoteStatus = "accepting"
	QuoteStatusCanceled  QuoteStatus = "canceled"
	QuoteStatusDraft     QuoteStatus = "draft"
	QuoteStatusOpen      QuoteStatus = "open"
	QuoteStatusStale     QuoteStatus = "stale"
)

// The reason this quote was marked as canceled.
type QuoteStatusDetailsCanceledReason string

// List of values that QuoteStatusDetailsCanceledReason can take
const (
	QuoteStatusDetailsCanceledReasonCanceled             QuoteStatusDetailsCanceledReason = "canceled"
	QuoteStatusDetailsCanceledReasonQuoteAccepted        QuoteStatusDetailsCanceledReason = "quote_accepted"
	QuoteStatusDetailsCanceledReasonQuoteExpired         QuoteStatusDetailsCanceledReason = "quote_expired"
	QuoteStatusDetailsCanceledReasonQuoteSuperseded      QuoteStatusDetailsCanceledReason = "quote_superseded"
	QuoteStatusDetailsCanceledReasonSubscriptionCanceled QuoteStatusDetailsCanceledReason = "subscription_canceled"
)

// The reason the quote was marked as stale.
type QuoteStatusDetailsStaleLastReasonType string

// List of values that QuoteStatusDetailsStaleLastReasonType can take
const (
	QuoteStatusDetailsStaleLastReasonTypeAcceptFailedValidations      QuoteStatusDetailsStaleLastReasonType = "accept_failed_validations"
	QuoteStatusDetailsStaleLastReasonTypeBillOnAcceptanceInvalid      QuoteStatusDetailsStaleLastReasonType = "bill_on_acceptance_invalid"
	QuoteStatusDetailsStaleLastReasonTypeBillingSchedulesInvalid      QuoteStatusDetailsStaleLastReasonType = "billing_schedules_invalid"
	QuoteStatusDetailsStaleLastReasonTypeLineInvalid                  QuoteStatusDetailsStaleLastReasonType = "line_invalid"
	QuoteStatusDetailsStaleLastReasonTypeLinesInvalid                 QuoteStatusDetailsStaleLastReasonType = "lines_invalid"
	QuoteStatusDetailsStaleLastReasonTypeMarkedStale                  QuoteStatusDetailsStaleLastReasonType = "marked_stale"
	QuoteStatusDetailsStaleLastReasonTypeSubscriptionCanceled         QuoteStatusDetailsStaleLastReasonType = "subscription_canceled"
	QuoteStatusDetailsStaleLastReasonTypeSubscriptionChanged          QuoteStatusDetailsStaleLastReasonType = "subscription_changed"
	QuoteStatusDetailsStaleLastReasonTypeSubscriptionExpired          QuoteStatusDetailsStaleLastReasonType = "subscription_expired"
	QuoteStatusDetailsStaleLastReasonTypeSubscriptionScheduleCanceled QuoteStatusDetailsStaleLastReasonType = "subscription_schedule_canceled"
	QuoteStatusDetailsStaleLastReasonTypeSubscriptionScheduleChanged  QuoteStatusDetailsStaleLastReasonType = "subscription_schedule_changed"
	QuoteStatusDetailsStaleLastReasonTypeSubscriptionScheduleReleased QuoteStatusDetailsStaleLastReasonType = "subscription_schedule_released"
)

// The type of method to specify the `bill_from` time.
type QuoteSubscriptionDataBillOnAcceptanceBillFromType string

// List of values that QuoteSubscriptionDataBillOnAcceptanceBillFromType can take
const (
	QuoteSubscriptionDataBillOnAcceptanceBillFromTypeLineStartsAt         QuoteSubscriptionDataBillOnAcceptanceBillFromType = "line_starts_at"
	QuoteSubscriptionDataBillOnAcceptanceBillFromTypeNow                  QuoteSubscriptionDataBillOnAcceptanceBillFromType = "now"
	QuoteSubscriptionDataBillOnAcceptanceBillFromTypePauseCollectionStart QuoteSubscriptionDataBillOnAcceptanceBillFromType = "pause_collection_start"
	QuoteSubscriptionDataBillOnAcceptanceBillFromTypeQuoteAcceptanceDate  QuoteSubscriptionDataBillOnAcceptanceBillFromType = "quote_acceptance_date"
	QuoteSubscriptionDataBillOnAcceptanceBillFromTypeTimestamp            QuoteSubscriptionDataBillOnAcceptanceBillFromType = "timestamp"
)

// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
type QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationInterval string

// List of values that QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationInterval can take
const (
	QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationIntervalDay   QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationInterval = "day"
	QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationIntervalMonth QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationInterval = "month"
	QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationIntervalWeek  QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationInterval = "week"
	QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationIntervalYear  QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationInterval = "year"
)

// The type of method to specify the `bill_until` time.
type QuoteSubscriptionDataBillOnAcceptanceBillUntilType string

// List of values that QuoteSubscriptionDataBillOnAcceptanceBillUntilType can take
const (
	QuoteSubscriptionDataBillOnAcceptanceBillUntilTypeDuration        QuoteSubscriptionDataBillOnAcceptanceBillUntilType = "duration"
	QuoteSubscriptionDataBillOnAcceptanceBillUntilTypeLineEndsAt      QuoteSubscriptionDataBillOnAcceptanceBillUntilType = "line_ends_at"
	QuoteSubscriptionDataBillOnAcceptanceBillUntilTypeScheduleEnd     QuoteSubscriptionDataBillOnAcceptanceBillUntilType = "schedule_end"
	QuoteSubscriptionDataBillOnAcceptanceBillUntilTypeTimestamp       QuoteSubscriptionDataBillOnAcceptanceBillUntilType = "timestamp"
	QuoteSubscriptionDataBillOnAcceptanceBillUntilTypeUpcomingInvoice QuoteSubscriptionDataBillOnAcceptanceBillUntilType = "upcoming_invoice"
)

// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
type QuoteSubscriptionDataBillingBehavior string

// List of values that QuoteSubscriptionDataBillingBehavior can take
const (
	QuoteSubscriptionDataBillingBehaviorProrateOnNextPhase QuoteSubscriptionDataBillingBehavior = "prorate_on_next_phase"
	QuoteSubscriptionDataBillingBehaviorProrateUpFront     QuoteSubscriptionDataBillingBehavior = "prorate_up_front"
)

// Whether the subscription will always start a new billing period when the quote is accepted.
type QuoteSubscriptionDataBillingCycleAnchor string

// List of values that QuoteSubscriptionDataBillingCycleAnchor can take
const (
	QuoteSubscriptionDataBillingCycleAnchorReset QuoteSubscriptionDataBillingCycleAnchor = "reset"
)

// Controls how invoices and invoice items display proration amounts and discount amounts.
type QuoteSubscriptionDataBillingModeFlexibleProrationDiscounts string

// List of values that QuoteSubscriptionDataBillingModeFlexibleProrationDiscounts can take
const (
	QuoteSubscriptionDataBillingModeFlexibleProrationDiscountsIncluded QuoteSubscriptionDataBillingModeFlexibleProrationDiscounts = "included"
	QuoteSubscriptionDataBillingModeFlexibleProrationDiscountsItemized QuoteSubscriptionDataBillingModeFlexibleProrationDiscounts = "itemized"
)

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type QuoteSubscriptionDataBillingModeType string

// List of values that QuoteSubscriptionDataBillingModeType can take
const (
	QuoteSubscriptionDataBillingModeTypeClassic  QuoteSubscriptionDataBillingModeType = "classic"
	QuoteSubscriptionDataBillingModeTypeFlexible QuoteSubscriptionDataBillingModeType = "flexible"
)

// Controls which subscription items the billing schedule applies to.
type QuoteSubscriptionDataBillingScheduleAppliesToType string

// List of values that QuoteSubscriptionDataBillingScheduleAppliesToType can take
const (
	QuoteSubscriptionDataBillingScheduleAppliesToTypePrice QuoteSubscriptionDataBillingScheduleAppliesToType = "price"
)

// Describes how the billing schedule determines the start date. Possible values are `timestamp`, `relative`, `amendment_start`, `now`, `quote_acceptance_date`, `line_starts_at`, or `pause_collection_start`.
type QuoteSubscriptionDataBillingScheduleBillFromType string

// List of values that QuoteSubscriptionDataBillingScheduleBillFromType can take
const (
	QuoteSubscriptionDataBillingScheduleBillFromTypeLineStartsAt         QuoteSubscriptionDataBillingScheduleBillFromType = "line_starts_at"
	QuoteSubscriptionDataBillingScheduleBillFromTypePauseCollectionStart QuoteSubscriptionDataBillingScheduleBillFromType = "pause_collection_start"
	QuoteSubscriptionDataBillingScheduleBillFromTypeQuoteAcceptanceDate  QuoteSubscriptionDataBillingScheduleBillFromType = "quote_acceptance_date"
	QuoteSubscriptionDataBillingScheduleBillFromTypeTimestamp            QuoteSubscriptionDataBillingScheduleBillFromType = "timestamp"
)

// Specifies billing duration. Either `day`, `week`, `month` or `year`.
type QuoteSubscriptionDataBillingScheduleBillUntilDurationInterval string

// List of values that QuoteSubscriptionDataBillingScheduleBillUntilDurationInterval can take
const (
	QuoteSubscriptionDataBillingScheduleBillUntilDurationIntervalDay   QuoteSubscriptionDataBillingScheduleBillUntilDurationInterval = "day"
	QuoteSubscriptionDataBillingScheduleBillUntilDurationIntervalMonth QuoteSubscriptionDataBillingScheduleBillUntilDurationInterval = "month"
	QuoteSubscriptionDataBillingScheduleBillUntilDurationIntervalWeek  QuoteSubscriptionDataBillingScheduleBillUntilDurationInterval = "week"
	QuoteSubscriptionDataBillingScheduleBillUntilDurationIntervalYear  QuoteSubscriptionDataBillingScheduleBillUntilDurationInterval = "year"
)

// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
type QuoteSubscriptionDataBillingScheduleBillUntilType string

// List of values that QuoteSubscriptionDataBillingScheduleBillUntilType can take
const (
	QuoteSubscriptionDataBillingScheduleBillUntilTypeDuration        QuoteSubscriptionDataBillingScheduleBillUntilType = "duration"
	QuoteSubscriptionDataBillingScheduleBillUntilTypeLineEndsAt      QuoteSubscriptionDataBillingScheduleBillUntilType = "line_ends_at"
	QuoteSubscriptionDataBillingScheduleBillUntilTypeScheduleEnd     QuoteSubscriptionDataBillingScheduleBillUntilType = "schedule_end"
	QuoteSubscriptionDataBillingScheduleBillUntilTypeTimestamp       QuoteSubscriptionDataBillingScheduleBillUntilType = "timestamp"
	QuoteSubscriptionDataBillingScheduleBillUntilTypeUpcomingInvoice QuoteSubscriptionDataBillingScheduleBillUntilType = "upcoming_invoice"
)

// Behavior of the subscription schedule and underlying subscription when it ends.
type QuoteSubscriptionDataEndBehavior string

// List of values that QuoteSubscriptionDataEndBehavior can take
const (
	QuoteSubscriptionDataEndBehaviorCancel  QuoteSubscriptionDataEndBehavior = "cancel"
	QuoteSubscriptionDataEndBehaviorRelease QuoteSubscriptionDataEndBehavior = "release"
)

// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
type QuoteSubscriptionDataPhaseEffectiveAt string

// List of values that QuoteSubscriptionDataPhaseEffectiveAt can take
const (
	QuoteSubscriptionDataPhaseEffectiveAtBillingPeriodStart QuoteSubscriptionDataPhaseEffectiveAt = "billing_period_start"
	QuoteSubscriptionDataPhaseEffectiveAtPhaseStart         QuoteSubscriptionDataPhaseEffectiveAt = "phase_start"
)

// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations) when the quote is accepted.
type QuoteSubscriptionDataProrationBehavior string

// List of values that QuoteSubscriptionDataProrationBehavior can take
const (
	QuoteSubscriptionDataProrationBehaviorAlwaysInvoice    QuoteSubscriptionDataProrationBehavior = "always_invoice"
	QuoteSubscriptionDataProrationBehaviorCreateProrations QuoteSubscriptionDataProrationBehavior = "create_prorations"
	QuoteSubscriptionDataProrationBehaviorNone             QuoteSubscriptionDataProrationBehavior = "none"
)

// Describes whether the quote line is affecting a new schedule or an existing schedule.
type QuoteSubscriptionDataOverrideAppliesToType string

// List of values that QuoteSubscriptionDataOverrideAppliesToType can take
const (
	QuoteSubscriptionDataOverrideAppliesToTypeNewReference         QuoteSubscriptionDataOverrideAppliesToType = "new_reference"
	QuoteSubscriptionDataOverrideAppliesToTypeSubscriptionSchedule QuoteSubscriptionDataOverrideAppliesToType = "subscription_schedule"
)

// The type of method to specify the `bill_from` time.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromType string

// List of values that QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromType can take
const (
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromTypeLineStartsAt         QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromType = "line_starts_at"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromTypeNow                  QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromType = "now"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromTypePauseCollectionStart QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromType = "pause_collection_start"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromTypeQuoteAcceptanceDate  QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromType = "quote_acceptance_date"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromTypeTimestamp            QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromType = "timestamp"
)

// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationInterval string

// List of values that QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationInterval can take
const (
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationIntervalDay   QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationInterval = "day"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationIntervalMonth QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationInterval = "month"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationIntervalWeek  QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationInterval = "week"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationIntervalYear  QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationInterval = "year"
)

// The type of method to specify the `bill_until` time.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilType string

// List of values that QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilType can take
const (
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilTypeDuration        QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilType = "duration"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilTypeLineEndsAt      QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilType = "line_ends_at"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilTypeScheduleEnd     QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilType = "schedule_end"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilTypeTimestamp       QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilType = "timestamp"
	QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilTypeUpcomingInvoice QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilType = "upcoming_invoice"
)

// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
type QuoteSubscriptionDataOverrideBillingBehavior string

// List of values that QuoteSubscriptionDataOverrideBillingBehavior can take
const (
	QuoteSubscriptionDataOverrideBillingBehaviorProrateOnNextPhase QuoteSubscriptionDataOverrideBillingBehavior = "prorate_on_next_phase"
	QuoteSubscriptionDataOverrideBillingBehaviorProrateUpFront     QuoteSubscriptionDataOverrideBillingBehavior = "prorate_up_front"
)

// Controls which subscription items the billing schedule applies to.
type QuoteSubscriptionDataOverrideBillingScheduleAppliesToType string

// List of values that QuoteSubscriptionDataOverrideBillingScheduleAppliesToType can take
const (
	QuoteSubscriptionDataOverrideBillingScheduleAppliesToTypePrice QuoteSubscriptionDataOverrideBillingScheduleAppliesToType = "price"
)

// Describes how the billing schedule determines the start date. Possible values are `timestamp`, `relative`, `amendment_start`, `now`, `quote_acceptance_date`, `line_starts_at`, or `pause_collection_start`.
type QuoteSubscriptionDataOverrideBillingScheduleBillFromType string

// List of values that QuoteSubscriptionDataOverrideBillingScheduleBillFromType can take
const (
	QuoteSubscriptionDataOverrideBillingScheduleBillFromTypeLineStartsAt         QuoteSubscriptionDataOverrideBillingScheduleBillFromType = "line_starts_at"
	QuoteSubscriptionDataOverrideBillingScheduleBillFromTypePauseCollectionStart QuoteSubscriptionDataOverrideBillingScheduleBillFromType = "pause_collection_start"
	QuoteSubscriptionDataOverrideBillingScheduleBillFromTypeQuoteAcceptanceDate  QuoteSubscriptionDataOverrideBillingScheduleBillFromType = "quote_acceptance_date"
	QuoteSubscriptionDataOverrideBillingScheduleBillFromTypeTimestamp            QuoteSubscriptionDataOverrideBillingScheduleBillFromType = "timestamp"
)

// Specifies billing duration. Either `day`, `week`, `month` or `year`.
type QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationInterval string

// List of values that QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationInterval can take
const (
	QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationIntervalDay   QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationInterval = "day"
	QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationIntervalMonth QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationInterval = "month"
	QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationIntervalWeek  QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationInterval = "week"
	QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationIntervalYear  QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationInterval = "year"
)

// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
type QuoteSubscriptionDataOverrideBillingScheduleBillUntilType string

// List of values that QuoteSubscriptionDataOverrideBillingScheduleBillUntilType can take
const (
	QuoteSubscriptionDataOverrideBillingScheduleBillUntilTypeDuration        QuoteSubscriptionDataOverrideBillingScheduleBillUntilType = "duration"
	QuoteSubscriptionDataOverrideBillingScheduleBillUntilTypeLineEndsAt      QuoteSubscriptionDataOverrideBillingScheduleBillUntilType = "line_ends_at"
	QuoteSubscriptionDataOverrideBillingScheduleBillUntilTypeScheduleEnd     QuoteSubscriptionDataOverrideBillingScheduleBillUntilType = "schedule_end"
	QuoteSubscriptionDataOverrideBillingScheduleBillUntilTypeTimestamp       QuoteSubscriptionDataOverrideBillingScheduleBillUntilType = "timestamp"
	QuoteSubscriptionDataOverrideBillingScheduleBillUntilTypeUpcomingInvoice QuoteSubscriptionDataOverrideBillingScheduleBillUntilType = "upcoming_invoice"
)

// Behavior of the subscription schedule and underlying subscription when it ends.
type QuoteSubscriptionDataOverrideEndBehavior string

// List of values that QuoteSubscriptionDataOverrideEndBehavior can take
const (
	QuoteSubscriptionDataOverrideEndBehaviorCancel  QuoteSubscriptionDataOverrideEndBehavior = "cancel"
	QuoteSubscriptionDataOverrideEndBehaviorRelease QuoteSubscriptionDataOverrideEndBehavior = "release"
)

// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
type QuoteSubscriptionDataOverridePhaseEffectiveAt string

// List of values that QuoteSubscriptionDataOverridePhaseEffectiveAt can take
const (
	QuoteSubscriptionDataOverridePhaseEffectiveAtBillingPeriodStart QuoteSubscriptionDataOverridePhaseEffectiveAt = "billing_period_start"
	QuoteSubscriptionDataOverridePhaseEffectiveAtPhaseStart         QuoteSubscriptionDataOverridePhaseEffectiveAt = "phase_start"
)

// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations) when the quote is accepted.
type QuoteSubscriptionDataOverrideProrationBehavior string

// List of values that QuoteSubscriptionDataOverrideProrationBehavior can take
const (
	QuoteSubscriptionDataOverrideProrationBehaviorAlwaysInvoice    QuoteSubscriptionDataOverrideProrationBehavior = "always_invoice"
	QuoteSubscriptionDataOverrideProrationBehaviorCreateProrations QuoteSubscriptionDataOverrideProrationBehavior = "create_prorations"
	QuoteSubscriptionDataOverrideProrationBehaviorNone             QuoteSubscriptionDataOverrideProrationBehavior = "none"
)

// Describes whether the quote line is affecting a new schedule or an existing schedule.
type QuoteSubscriptionScheduleAppliesToType string

// List of values that QuoteSubscriptionScheduleAppliesToType can take
const (
	QuoteSubscriptionScheduleAppliesToTypeNewReference         QuoteSubscriptionScheduleAppliesToType = "new_reference"
	QuoteSubscriptionScheduleAppliesToTypeSubscriptionSchedule QuoteSubscriptionScheduleAppliesToType = "subscription_schedule"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type QuoteTotalDetailsBreakdownTaxTaxabilityReason string

// List of values that QuoteTotalDetailsBreakdownTaxTaxabilityReason can take
const (
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonCustomerExempt       QuoteTotalDetailsBreakdownTaxTaxabilityReason = "customer_exempt"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonNotCollecting        QuoteTotalDetailsBreakdownTaxTaxabilityReason = "not_collecting"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonNotSubjectToTax      QuoteTotalDetailsBreakdownTaxTaxabilityReason = "not_subject_to_tax"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonNotSupported         QuoteTotalDetailsBreakdownTaxTaxabilityReason = "not_supported"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonPortionProductExempt QuoteTotalDetailsBreakdownTaxTaxabilityReason = "portion_product_exempt"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonPortionReducedRated  QuoteTotalDetailsBreakdownTaxTaxabilityReason = "portion_reduced_rated"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonPortionStandardRated QuoteTotalDetailsBreakdownTaxTaxabilityReason = "portion_standard_rated"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonProductExempt        QuoteTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonProductExemptHoliday QuoteTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt_holiday"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonProportionallyRated  QuoteTotalDetailsBreakdownTaxTaxabilityReason = "proportionally_rated"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonReducedRated         QuoteTotalDetailsBreakdownTaxTaxabilityReason = "reduced_rated"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonReverseCharge        QuoteTotalDetailsBreakdownTaxTaxabilityReason = "reverse_charge"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonStandardRated        QuoteTotalDetailsBreakdownTaxTaxabilityReason = "standard_rated"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonTaxableBasisReduced  QuoteTotalDetailsBreakdownTaxTaxabilityReason = "taxable_basis_reduced"
	QuoteTotalDetailsBreakdownTaxTaxabilityReasonZeroRated            QuoteTotalDetailsBreakdownTaxTaxabilityReason = "zero_rated"
)

// Returns a list of your quotes.
type QuoteListParams struct {
	ListParams `form:"*"`
	// The ID of the customer whose quotes you're retrieving.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The ID of the account representing the customer whose quotes you're retrieving.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The subscription which the quote updates.
	FromSubscription *string `form:"from_subscription" json:"from_subscription,omitempty"`
	// The status of the quote.
	Status *string `form:"status" json:"status,omitempty"`
	// Provides a list of quotes that are associated with the specified test clock. The response will not include quotes with test clocks if this and the customer parameter is not set.
	TestClock *string `form:"test_clock" json:"test_clock,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type QuoteAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this quote and resulting invoices and subscriptions.
type QuoteAutomaticTaxParams struct {
	// Controls whether Stripe will automatically compute tax on the resulting invoices or subscriptions as well as the quote itself.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *QuoteAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// Time span for the redeemed discount.
type QuoteDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The discounts applied to the quote.
type QuoteDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// Clone an existing quote. The new quote will be created in `status=draft`. When using this parameter, you cannot specify any other parameters except for `expires_at`.
type QuoteFromQuoteParams struct {
	// Whether this quote is a revision of the previous quote.
	IsRevision *bool `form:"is_revision" json:"is_revision,omitempty"`
	// The `id` of the quote that will be cloned.
	Quote *string `form:"quote" json:"quote"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type QuoteInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type QuoteInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type QuoteInvoiceSettingsParams struct {
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*QuoteInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// Number of days within which a customer must pay the invoice generated by this quote. This value will be `null` for quotes where `collection_method=charge_automatically`.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer      *QuoteInvoiceSettingsIssuerParams      `form:"issuer" json:"issuer,omitempty"`
	UnsetFields []QuoteInvoiceSettingsParamsUnsetField `form:"-" json:"-"`
}

// QuoteInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on QuoteInvoiceSettingsParams.
type QuoteInvoiceSettingsParamsUnsetField string

const (
	QuoteInvoiceSettingsParamsUnsetFieldCustomFields QuoteInvoiceSettingsParamsUnsetField = "custom_fields"
	QuoteInvoiceSettingsParamsUnsetFieldDescription  QuoteInvoiceSettingsParamsUnsetField = "description"
	QuoteInvoiceSettingsParamsUnsetFieldFooter       QuoteInvoiceSettingsParamsUnsetField = "footer"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteInvoiceSettingsParams) AddUnsetField(field QuoteInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Time span for the redeemed discount.
type QuoteLineItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteLineItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteLineItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The discounts applied to this line item. Repeating coupons are only supported for recurring prices.
type QuoteLineItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteLineItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The recurring components of a price such as `interval` and `interval_count`.
type QuoteLineItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
type QuoteLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to.
	Product *string `form:"product" json:"product"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *QuoteLineItemPriceDataRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// A list of line items the customer is being quoted for. Each line item includes information about the product, the quantity, and the resulting cost.
type QuoteLineItemParams struct {
	// The discounts applied to this line item. Repeating coupons are only supported for recurring prices.
	Discounts []*QuoteLineItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The ID of an existing line item on the quote.
	ID *string `form:"id" json:"id,omitempty"`
	// The ID of the price object. One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
	PriceData *QuoteLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The quantity of the line item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates which apply to the line item. When set, the `default_tax_rates` on the quote do not apply to this line item.
	TaxRates    []*string                       `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []QuoteLineItemParamsUnsetField `form:"-" json:"-"`
}

// QuoteLineItemParamsUnsetField is the list of fields that can be cleared/unset on QuoteLineItemParams.
type QuoteLineItemParamsUnsetField string

const (
	QuoteLineItemParamsUnsetFieldDiscounts QuoteLineItemParamsUnsetField = "discounts"
	QuoteLineItemParamsUnsetFieldTaxRates  QuoteLineItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteLineItemParams) AddUnsetField(field QuoteLineItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details to determine how long the discount should be applied for.
type QuoteLineActionAddDiscountDiscountEndParams struct {
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteLineActionAddDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteLineActionAddDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteLineActionAddDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteLineActionAddDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteLineActionAddDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// Details for the `add_discount` type.
type QuoteLineActionAddDiscountParams struct {
	// The coupon code to redeem.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// An ID of an existing discount for a coupon that was already redeemed.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteLineActionAddDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// The index, starting at 0, at which to position the new discount. When not supplied, Stripe defaults to appending the discount to the end of the `discounts` array.
	Index *int64 `form:"index" json:"index,omitempty"`
	// The promotion code to redeem.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteLineActionAddDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Time span for the redeemed discount.
type QuoteLineActionAddItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteLineActionAddItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteLineActionAddItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteLineActionAddItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteLineActionAddItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteLineActionAddItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteLineActionAddItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteLineActionAddItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The discounts applied to the item. Subscription item discounts are applied before subscription discounts.
type QuoteLineActionAddItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteLineActionAddItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteLineActionAddItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Options that configure the trial on the subscription item.
type QuoteLineActionAddItemTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// Details for the `add_item` type.
type QuoteLineActionAddItemParams struct {
	// The discounts applied to the item. Subscription item discounts are applied before subscription discounts.
	Discounts []*QuoteLineActionAddItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates that apply to this subscription item. When set, the `default_tax_rates` on the subscription do not apply to this `subscription_item`.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// Options that configure the trial on the subscription item.
	Trial *QuoteLineActionAddItemTrialParams `form:"trial" json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteLineActionAddItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Details for the `remove_discount` type.
type QuoteLineActionRemoveDiscountParams struct {
	// The coupon code to remove from the `discounts` array.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// The ID of a discount to remove from the `discounts` array.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// The ID of a promotion code to remove from the `discounts` array.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// Details for the `remove_item` type.
type QuoteLineActionRemoveItemParams struct {
	// ID of a price to remove.
	Price *string `form:"price" json:"price"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteLineActionSetDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteLineActionSetDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteLineActionSetDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteLineActionSetDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteLineActionSetDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// Details for the `set_discounts` type.
type QuoteLineActionSetDiscountParams struct {
	// The coupon code to replace the `discounts` array with.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// An ID of an existing discount to replace the `discounts` array with.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// An ID of an existing promotion code to replace the `discounts` array with.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteLineActionSetDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Time span for the redeemed discount.
type QuoteLineActionSetItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteLineActionSetItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteLineActionSetItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteLineActionSetItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteLineActionSetItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteLineActionSetItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteLineActionSetItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteLineActionSetItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// If an item with the `price` already exists, passing this will override the `discounts` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `discounts`.
type QuoteLineActionSetItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteLineActionSetItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteLineActionSetItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// If an item with the `price` already exists, passing this will override the `trial` configuration on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `trial`.
type QuoteLineActionSetItemTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// Details for the `set_items` type.
type QuoteLineActionSetItemParams struct {
	// If an item with the `price` already exists, passing this will override the `discounts` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `discounts`.
	Discounts []*QuoteLineActionSetItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// If an item with the `price` already exists, passing this will override the `metadata` on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price"`
	// If an item with the `price` already exists, passing this will override the quantity on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `quantity`.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// If an item with the `price` already exists, passing this will override the `tax_rates` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `tax_rates`.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// If an item with the `price` already exists, passing this will override the `trial` configuration on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `trial`.
	Trial *QuoteLineActionSetItemTrialParams `form:"trial" json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteLineActionSetItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// An array of operations the quote line performs.
type QuoteLineActionParams struct {
	// Details for the `add_discount` type.
	AddDiscount *QuoteLineActionAddDiscountParams `form:"add_discount" json:"add_discount,omitempty"`
	// Details for the `add_item` type.
	AddItem *QuoteLineActionAddItemParams `form:"add_item" json:"add_item,omitempty"`
	// Details for the `add_metadata` type: specify a hash of key-value pairs.
	AddMetadata map[string]string `form:"add_metadata" json:"add_metadata,omitempty"`
	// Details for the `remove_discount` type.
	RemoveDiscount *QuoteLineActionRemoveDiscountParams `form:"remove_discount" json:"remove_discount,omitempty"`
	// Details for the `remove_item` type.
	RemoveItem *QuoteLineActionRemoveItemParams `form:"remove_item" json:"remove_item,omitempty"`
	// Details for the `remove_metadata` type: specify an array of metadata keys.
	RemoveMetadata []*string `form:"remove_metadata" json:"remove_metadata,omitempty"`
	// Details for the `set_discounts` type.
	SetDiscounts []*QuoteLineActionSetDiscountParams `form:"set_discounts" json:"set_discounts,omitempty"`
	// Details for the `set_items` type.
	SetItems []*QuoteLineActionSetItemParams `form:"set_items" json:"set_items,omitempty"`
	// Details for the `set_metadata` type: specify an array of key-value pairs.
	SetMetadata map[string]string `form:"set_metadata" json:"set_metadata,omitempty"`
	// The type of action the quote line performs.
	Type        *string                           `form:"type" json:"type"`
	UnsetFields []QuoteLineActionParamsUnsetField `form:"-" json:"-"`
}

// QuoteLineActionParamsUnsetField is the list of fields that can be cleared/unset on QuoteLineActionParams.
type QuoteLineActionParamsUnsetField string

const (
	QuoteLineActionParamsUnsetFieldSetMetadata QuoteLineActionParamsUnsetField = "set_metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteLineActionParams) AddUnsetField(field QuoteLineActionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details to identify the subscription schedule the quote line applies to.
type QuoteLineAppliesToParams struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference *string `form:"new_reference" json:"new_reference,omitempty"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule *string `form:"subscription_schedule" json:"subscription_schedule,omitempty"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type *string `form:"type" json:"type"`
}

// A point-in-time operation that cancels an existing subscription schedule at the line's starts_at timestamp. Currently only compatible with `quote_acceptance_date` for `starts_at`. When using cancel_subscription_schedule, the subscription schedule on the quote remains unalterable, except for modifications to the metadata, collection_method or invoice_settings.
type QuoteLineCancelSubscriptionScheduleParams struct {
	// Timestamp helper to cancel the underlying schedule on the accompanying line's start date. Must be set to `line_starts_at`.
	CancelAt *string `form:"cancel_at" json:"cancel_at"`
	// If the subscription schedule is `active`, indicates if a final invoice will be generated that contains any un-invoiced metered usage and new/pending proration invoice items. Boolean that defaults to `true`.
	InvoiceNow *bool `form:"invoice_now" json:"invoice_now,omitempty"`
	// If the subscription schedule is `active`, indicates if the cancellation should be prorated. Boolean that defaults to `true`.
	Prorate *bool `form:"prorate" json:"prorate,omitempty"`
}

// Use the `end` time of a given discount.
type QuoteLineEndsAtDiscountEndParams struct {
	// The ID of a specific discount.
	Discount *string `form:"discount" json:"discount"`
}

// Time span for the quote line starting from the `starts_at` date.
type QuoteLineEndsAtDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to identify the end of the time range modified by the proposed change. If not supplied, the quote line is considered a point-in-time operation that only affects the exact timestamp at `starts_at`, and a restricted set of attributes is supported on the quote line.
type QuoteLineEndsAtParams struct {
	// Use the `end` time of a given discount.
	DiscountEnd *QuoteLineEndsAtDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// Time span for the quote line starting from the `starts_at` date.
	Duration *QuoteLineEndsAtDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select a way to pass in `ends_at`.
	Type *string `form:"type" json:"type"`
}

// Details of the pause_collection behavior to apply to the amendment.
type QuoteLineSetPauseCollectionSetParams struct {
	// The payment collection behavior for this subscription while paused.
	Behavior *string `form:"behavior" json:"behavior"`
}

// Defines how to pause collection for the underlying subscription throughout the duration of the amendment.
type QuoteLineSetPauseCollectionParams struct {
	// Details of the pause_collection behavior to apply to the amendment.
	Set *QuoteLineSetPauseCollectionSetParams `form:"set" json:"set,omitempty"`
	// Determines the type of the pause_collection amendment.
	Type *string `form:"type" json:"type"`
}

// Use the `end` time of a given discount.
type QuoteLineStartsAtDiscountEndParams struct {
	// The ID of a specific discount.
	Discount *string `form:"discount" json:"discount"`
}

// The timestamp the given line ends at.
type QuoteLineStartsAtLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// Details to identify the earliest timestamp where the proposed change should take effect.
type QuoteLineStartsAtParams struct {
	// Use the `end` time of a given discount.
	DiscountEnd *QuoteLineStartsAtDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// The timestamp the given line ends at.
	LineEndsAt *QuoteLineStartsAtLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select a way to pass in `starts_at`.
	Type *string `form:"type" json:"type"`
}

// Defines how the subscription should behave when a trial ends.
type QuoteLineTrialSettingsEndBehaviorParams struct {
	// Configure how an opt-in following a paid trial is billed when using `billing_behavior: prorate_up_front`.
	ProrateUpFront *string `form:"prorate_up_front" json:"prorate_up_front,omitempty"`
}

// Settings related to subscription trials.
type QuoteLineTrialSettingsParams struct {
	// Defines how the subscription should behave when a trial ends.
	EndBehavior *QuoteLineTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior,omitempty"`
}

// A list of [quote lines](https://docs.stripe.com/api/quote_lines) on the quote. These lines describe changes, in the order provided, that will be used to create new subscription schedules or update existing subscription schedules when the quote is accepted.
type QuoteLineParams struct {
	// An array of operations the quote line performs.
	Actions []*QuoteLineActionParams `form:"actions" json:"actions,omitempty"`
	// Details to identify the subscription schedule the quote line applies to.
	AppliesTo *QuoteLineAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// For point-in-time quote lines (having no `ends_at` timestamp), this attribute lets you set or remove whether the subscription's billing cycle anchor is reset at the Quote Line `starts_at` timestamp. For time-span based quote lines (having both `starts_at` and `ends_at`), the only valid value is `automatic`, which removes any previously configured billing cycle anchor resets during the window of time spanning the quote line.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// A point-in-time operation that cancels an existing subscription schedule at the line's starts_at timestamp. Currently only compatible with `quote_acceptance_date` for `starts_at`. When using cancel_subscription_schedule, the subscription schedule on the quote remains unalterable, except for modifications to the metadata, collection_method or invoice_settings.
	CancelSubscriptionSchedule *QuoteLineCancelSubscriptionScheduleParams `form:"cancel_subscription_schedule" json:"cancel_subscription_schedule,omitempty"`
	// Configures how the quote handles billing for line transitions.
	EffectiveAt *string `form:"effective_at" json:"effective_at,omitempty"`
	// Details to identify the end of the time range modified by the proposed change. If not supplied, the quote line is considered a point-in-time operation that only affects the exact timestamp at `starts_at`, and a restricted set of attributes is supported on the quote line.
	EndsAt *QuoteLineEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// The ID of an existing line on the quote.
	ID *string `form:"id" json:"id,omitempty"`
	// Changes to how Stripe handles prorations during the quote line's time span. Affects if and how prorations are created when a future phase starts.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Defines how to pause collection for the underlying subscription throughout the duration of the amendment.
	SetPauseCollection *QuoteLineSetPauseCollectionParams `form:"set_pause_collection" json:"set_pause_collection,omitempty"`
	// Timestamp helper to end the underlying schedule early, based on the acompanying line's start or end date.
	SetScheduleEnd *string `form:"set_schedule_end" json:"set_schedule_end,omitempty"`
	// Details to identify the earliest timestamp where the proposed change should take effect.
	StartsAt *QuoteLineStartsAtParams `form:"starts_at" json:"starts_at,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *QuoteLineTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
}

// Details of a Quote line to start the bill period from.
type QuoteSubscriptionDataBillOnAcceptanceBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteSubscriptionDataBillOnAcceptanceBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteSubscriptionDataBillOnAcceptanceBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteSubscriptionDataBillOnAcceptanceBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteSubscriptionDataBillOnAcceptanceBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteSubscriptionDataBillOnAcceptanceBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Describes the period to bill for upon accepting the quote.
type QuoteSubscriptionDataBillOnAcceptanceParams struct {
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteSubscriptionDataBillOnAcceptanceBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteSubscriptionDataBillOnAcceptanceBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
}

// Configure behavior for flexible billing mode.
type QuoteSubscriptionDataBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type QuoteSubscriptionDataBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *QuoteSubscriptionDataBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// Configure billing schedule differently for individual subscription items.
type QuoteSubscriptionDataBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Details of a Quote line to start the bill period from.
type QuoteSubscriptionDataBillingScheduleBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteSubscriptionDataBillingScheduleBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteSubscriptionDataBillingScheduleBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteSubscriptionDataBillingScheduleBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteSubscriptionDataBillingScheduleBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteSubscriptionDataBillingScheduleBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteSubscriptionDataBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteSubscriptionDataBillingScheduleBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
type QuoteSubscriptionDataBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*QuoteSubscriptionDataBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteSubscriptionDataBillingScheduleBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteSubscriptionDataBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// If specified, the invoicing for the given billing cycle iterations will be processed when the quote is accepted. Cannot be used with `effective_date`.
type QuoteSubscriptionDataPrebillingParams struct {
	// This is used to determine the number of billing cycles to prebill.
	Iterations *int64 `form:"iterations" json:"iterations"`
}

// When creating a subscription or subscription schedule, the specified configuration data will be used. There must be at least one line item with a recurring price for a subscription or subscription schedule to be created. A subscription schedule is created if `subscription_data[effective_date]` is present and in the future, otherwise a subscription is created.
type QuoteSubscriptionDataParams struct {
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior *string `form:"billing_behavior" json:"billing_behavior,omitempty"`
	// When specified as `reset`, the subscription will always start a new billing period when the quote is accepted.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *QuoteSubscriptionDataBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
	BillingSchedules []*QuoteSubscriptionDataBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Describes the period to bill for upon accepting the quote.
	BillOnAcceptance *QuoteSubscriptionDataBillOnAcceptanceParams `form:"bill_on_acceptance" json:"bill_on_acceptance,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// When creating a new subscription, the date of which the subscription schedule will start after the quote is accepted. When updating a subscription, the date of which the subscription will be updated using a subscription schedule. The special value `current_period_end` can be provided to update a subscription at the end of its current period. The `effective_date` is ignored if it is in the past when the quote is accepted.
	EffectiveDate                 *int64 `form:"effective_date" json:"effective_date,omitempty"`
	EffectiveDateCurrentPeriodEnd *bool  `form:"-"` // See custom AppendTo
	// Behavior of the subscription schedule and underlying subscription when it ends.
	EndBehavior *string `form:"end_behavior" json:"end_behavior,omitempty"`
	// The id of a subscription that the quote will update. By default, the quote will contain the state of the subscription (such as line items, collection method and billing thresholds) unless overridden.
	FromSubscription *string `form:"from_subscription" json:"from_subscription,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that will set metadata on the subscription or subscription schedule when the quote is accepted. If a recurring price is included in `line_items`, this field will be passed to the resulting subscription's `metadata` field. If `subscription_data.effective_date` is used, this field will be passed to the resulting subscription schedule's `phases.metadata` field. Unlike object-level metadata, this field is declarative. Updates will clear prior values.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
	PhaseEffectiveAt *string `form:"phase_effective_at" json:"phase_effective_at,omitempty"`
	// If specified, the invoicing for the given billing cycle iterations will be processed when the quote is accepted. Cannot be used with `effective_date`.
	Prebilling *QuoteSubscriptionDataPrebillingParams `form:"prebilling" json:"prebilling,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations). When creating a subscription, valid values are `create_prorations` or `none`.
	//
	// When updating a subscription, valid values are `create_prorations`, `none`, or `always_invoice`.
	//
	// Passing `create_prorations` will cause proration invoice items to be created when applicable. These proration items will only be invoiced immediately under [certain conditions](https://docs.stripe.com/subscriptions/upgrading-downgrading#immediate-payment). In order to always invoice immediately for prorations, pass `always_invoice`.
	//
	// Prorations can be disabled by passing `none`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time.
	TrialPeriodDays *int64                                  `form:"trial_period_days" json:"trial_period_days,omitempty"`
	UnsetFields     []QuoteSubscriptionDataParamsUnsetField `form:"-" json:"-"`
}

// QuoteSubscriptionDataParamsUnsetField is the list of fields that can be cleared/unset on QuoteSubscriptionDataParams.
type QuoteSubscriptionDataParamsUnsetField string

const (
	QuoteSubscriptionDataParamsUnsetFieldBillOnAcceptance   QuoteSubscriptionDataParamsUnsetField = "bill_on_acceptance"
	QuoteSubscriptionDataParamsUnsetFieldBillingCycleAnchor QuoteSubscriptionDataParamsUnsetField = "billing_cycle_anchor"
	QuoteSubscriptionDataParamsUnsetFieldBillingSchedules   QuoteSubscriptionDataParamsUnsetField = "billing_schedules"
	QuoteSubscriptionDataParamsUnsetFieldDescription        QuoteSubscriptionDataParamsUnsetField = "description"
	QuoteSubscriptionDataParamsUnsetFieldEffectiveDate      QuoteSubscriptionDataParamsUnsetField = "effective_date"
	QuoteSubscriptionDataParamsUnsetFieldPrebilling         QuoteSubscriptionDataParamsUnsetField = "prebilling"
	QuoteSubscriptionDataParamsUnsetFieldTrialPeriodDays    QuoteSubscriptionDataParamsUnsetField = "trial_period_days"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteSubscriptionDataParams) AddUnsetField(field QuoteSubscriptionDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteSubscriptionDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// AppendTo implements custom encoding logic for QuoteSubscriptionDataParams.
func (p *QuoteSubscriptionDataParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.EffectiveDateCurrentPeriodEnd) {
		body.Add(form.FormatKey(append(keyParts, "effective_date")), "current_period_end")
	}
}

// Whether the override applies to an existing Subscription Schedule or a new Subscription Schedule.
type QuoteSubscriptionDataOverrideAppliesToParams struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference *string `form:"new_reference" json:"new_reference,omitempty"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule *string `form:"subscription_schedule" json:"subscription_schedule,omitempty"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type *string `form:"type" json:"type"`
}

// Details of a Quote line to start the bill period from.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Describes the period to bill for upon accepting the quote.
type QuoteSubscriptionDataOverrideBillOnAcceptanceParams struct {
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
}

// Configure billing schedule differently for individual subscription items.
type QuoteSubscriptionDataOverrideBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Details of a Quote line to start the bill period from.
type QuoteSubscriptionDataOverrideBillingScheduleBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteSubscriptionDataOverrideBillingScheduleBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteSubscriptionDataOverrideBillingScheduleBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteSubscriptionDataOverrideBillingScheduleBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteSubscriptionDataOverrideBillingScheduleBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteSubscriptionDataOverrideBillingScheduleBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
type QuoteSubscriptionDataOverrideBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*QuoteSubscriptionDataOverrideBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteSubscriptionDataOverrideBillingScheduleBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteSubscriptionDataOverrideBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// List representing overrides for `subscription_data` configurations for specific subscription schedules.
type QuoteSubscriptionDataOverrideParams struct {
	// Whether the override applies to an existing Subscription Schedule or a new Subscription Schedule.
	AppliesTo *QuoteSubscriptionDataOverrideAppliesToParams `form:"applies_to" json:"applies_to"`
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior *string `form:"billing_behavior" json:"billing_behavior,omitempty"`
	// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
	BillingSchedules []*QuoteSubscriptionDataOverrideBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Describes the period to bill for upon accepting the quote.
	BillOnAcceptance *QuoteSubscriptionDataOverrideBillOnAcceptanceParams `form:"bill_on_acceptance" json:"bill_on_acceptance,omitempty"`
	// The customer the Subscription Data override applies to. This is only relevant when `applies_to.type=new_reference`.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// Behavior of the subscription schedule and underlying subscription when it ends.
	EndBehavior *string `form:"end_behavior" json:"end_behavior,omitempty"`
	// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
	PhaseEffectiveAt *string `form:"phase_effective_at" json:"phase_effective_at,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations). When creating a subscription, valid values are `create_prorations` or `none`.
	//
	// When updating a subscription, valid values are `create_prorations`, `none`, or `always_invoice`.
	//
	// Passing `create_prorations` will cause proration invoice items to be created when applicable. These proration items will only be invoiced immediately under [certain conditions](https://docs.stripe.com/subscriptions/upgrading-downgrading#immediate-payment). In order to always invoice immediately for prorations, pass `always_invoice`.
	//
	// Prorations can be disabled by passing `none`.
	ProrationBehavior *string                                         `form:"proration_behavior" json:"proration_behavior,omitempty"`
	UnsetFields       []QuoteSubscriptionDataOverrideParamsUnsetField `form:"-" json:"-"`
}

// QuoteSubscriptionDataOverrideParamsUnsetField is the list of fields that can be cleared/unset on QuoteSubscriptionDataOverrideParams.
type QuoteSubscriptionDataOverrideParamsUnsetField string

const (
	QuoteSubscriptionDataOverrideParamsUnsetFieldBillOnAcceptance QuoteSubscriptionDataOverrideParamsUnsetField = "bill_on_acceptance"
	QuoteSubscriptionDataOverrideParamsUnsetFieldDescription      QuoteSubscriptionDataOverrideParamsUnsetField = "description"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteSubscriptionDataOverrideParams) AddUnsetField(field QuoteSubscriptionDataOverrideParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The data with which to automatically create a Transfer for each of the invoices.
type QuoteTransferDataParams struct {
	// The amount that will be transferred automatically when the invoice is paid. If no amount is set, the full amount is transferred. There cannot be any line items with recurring prices when using this field.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination. There must be at least 1 line item with a recurring price to use this field.
	AmountPercent *float64 `form:"amount_percent" json:"amount_percent,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// A quote models prices and services for a customer. Default options for header, description, footer, and expires_at can be set in the dashboard via the [quote template](https://dashboard.stripe.com/settings/billing/quote).
type QuoteParams struct {
	Params `form:"*"`
	// Set to true to allow quote lines to have `starts_at` in the past if collection is paused between `starts_at` and now.
	AllowBackdatedLines *bool `form:"allow_backdated_lines" json:"allow_backdated_lines,omitempty"`
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account. There cannot be any line items with recurring prices when using this field.
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. There must be at least 1 line item with a recurring price to use this field.
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
	// Settings for automatic tax lookup for this quote and resulting invoices and subscriptions.
	AutomaticTax *QuoteAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay invoices at the end of the subscription cycle or at invoice finalization using the default payment method attached to the subscription or customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// The customer for which this quote belongs to. A customer is required before finalizing the quote. Once specified, it cannot be changed.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The account for which this quote belongs to. A customer or account is required before finalizing the quote. Once specified, it cannot be changed.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// The tax rates that will apply to any line item that does not have `tax_rates` set.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// A description that will be displayed on the quote PDF. If no value is passed, the default description configured in your [quote template settings](https://dashboard.stripe.com/settings/billing/quote) will be used.
	Description *string `form:"description" json:"description,omitempty"`
	// The discounts applied to the quote.
	Discounts []*QuoteDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A future timestamp on which the quote will be canceled if in `open` or `draft` status. Measured in seconds since the Unix epoch. If no value is passed, the default expiration date configured in your [quote template settings](https://dashboard.stripe.com/settings/billing/quote) will be used.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
	// A footer that will be displayed on the quote PDF. If no value is passed, the default footer configured in your [quote template settings](https://dashboard.stripe.com/settings/billing/quote) will be used.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Clone an existing quote. The new quote will be created in `status=draft`. When using this parameter, you cannot specify any other parameters except for `expires_at`.
	FromQuote *QuoteFromQuoteParams `form:"from_quote" json:"from_quote,omitempty"`
	// A header that will be displayed on the quote PDF. If no value is passed, the default header configured in your [quote template settings](https://dashboard.stripe.com/settings/billing/quote) will be used.
	Header *string `form:"header" json:"header,omitempty"`
	// All invoices will be billed using the specified settings.
	InvoiceSettings *QuoteInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// A list of line items the customer is being quoted for. Each line item includes information about the product, the quantity, and the resulting cost.
	LineItems []*QuoteLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// A list of [quote lines](https://docs.stripe.com/api/quote_lines) on the quote. These lines describe changes, in the order provided, that will be used to create new subscription schedules or update existing subscription schedules when the quote is accepted.
	Lines []*QuoteLineParams `form:"lines" json:"lines,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The account on behalf of which to charge.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// When creating a subscription or subscription schedule, the specified configuration data will be used. There must be at least one line item with a recurring price for a subscription or subscription schedule to be created. A subscription schedule is created if `subscription_data[effective_date]` is present and in the future, otherwise a subscription is created.
	SubscriptionData *QuoteSubscriptionDataParams `form:"subscription_data" json:"subscription_data,omitempty"`
	// List representing overrides for `subscription_data` configurations for specific subscription schedules.
	SubscriptionDataOverrides []*QuoteSubscriptionDataOverrideParams `form:"subscription_data_overrides" json:"subscription_data_overrides,omitempty"`
	// ID of the test clock to attach to the quote.
	TestClock *string `form:"test_clock" json:"test_clock,omitempty"`
	// The data with which to automatically create a Transfer for each of the invoices.
	TransferData *QuoteTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	UnsetFields  []QuoteParamsUnsetField  `form:"-" json:"-"`
}

// QuoteParamsUnsetField is the list of fields that can be cleared/unset on QuoteParams.
type QuoteParamsUnsetField string

const (
	QuoteParamsUnsetFieldApplicationFeeAmount      QuoteParamsUnsetField = "application_fee_amount"
	QuoteParamsUnsetFieldApplicationFeePercent     QuoteParamsUnsetField = "application_fee_percent"
	QuoteParamsUnsetFieldDefaultTaxRates           QuoteParamsUnsetField = "default_tax_rates"
	QuoteParamsUnsetFieldDescription               QuoteParamsUnsetField = "description"
	QuoteParamsUnsetFieldDiscounts                 QuoteParamsUnsetField = "discounts"
	QuoteParamsUnsetFieldFooter                    QuoteParamsUnsetField = "footer"
	QuoteParamsUnsetFieldHeader                    QuoteParamsUnsetField = "header"
	QuoteParamsUnsetFieldOnBehalfOf                QuoteParamsUnsetField = "on_behalf_of"
	QuoteParamsUnsetFieldSubscriptionDataOverrides QuoteParamsUnsetField = "subscription_data_overrides"
	QuoteParamsUnsetFieldTransferData              QuoteParamsUnsetField = "transfer_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteParams) AddUnsetField(field QuoteParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *QuoteParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// When retrieving a quote, there is an includable [computed.upfront.line_items](https://stripe.com/docs/api/quotes/object#quote_object-computed-upfront-line_items) property containing the first handful of those items. There is also a URL where you can retrieve the full (paginated) list of upfront line items.
type QuoteListComputedUpfrontLineItemsParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Quote *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteListComputedUpfrontLineItemsParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// When retrieving a quote, there is an includable line_items property containing the first handful of those items. There is also a URL where you can retrieve the full (paginated) list of line items.
type QuoteListLineItemsParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Quote *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteListLineItemsParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves a paginated list of lines for a quote. These lines describe changes that will be used to create new subscription schedules or update existing subscription schedules when the quote is accepted.
type QuoteListLinesParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Quote *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteListLinesParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Accepts the specified quote.
type QuoteAcceptParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteAcceptParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Cancels the quote.
type QuoteCancelParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteCancelParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Finalizes the quote.
type QuoteFinalizeQuoteParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A future timestamp on which the quote will be canceled if in `open` or `draft` status. Measured in seconds since the Unix epoch.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteFinalizeQuoteParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Converts a stale quote to draft.
type QuoteMarkDraftParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteMarkDraftParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Converts a draft or open quote to stale.
type QuoteMarkStaleParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Reason the Quote is being marked stale.
	Reason *string `form:"reason" json:"reason,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteMarkStaleParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Recompute the upcoming invoice estimate for the quote.
type QuoteReestimateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteReestimateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Download the PDF for a finalized quote. Explanation for special handling can be found [here](https://docs.stripe.com/quotes/overview#quote_pdf)
type QuotePDFParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuotePDFParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Preview the invoice line items that would be generated by accepting the quote.
type QuoteListPreviewInvoiceLinesParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	PreviewInvoice *string `form:"-"` // Included in URL
	// Unique identifier for the object.
	Quote *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteListPreviewInvoiceLinesParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type QuoteCreateAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this quote and resulting invoices and subscriptions.
type QuoteCreateAutomaticTaxParams struct {
	// Controls whether Stripe will automatically compute tax on the resulting invoices or subscriptions as well as the quote itself.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *QuoteCreateAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// Time span for the redeemed discount.
type QuoteCreateDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteCreateDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteCreateDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The discounts applied to the quote.
type QuoteCreateDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteCreateDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// Clone an existing quote. The new quote will be created in `status=draft`. When using this parameter, you cannot specify any other parameters except for `expires_at`.
type QuoteCreateFromQuoteParams struct {
	// Whether this quote is a revision of the previous quote.
	IsRevision *bool `form:"is_revision" json:"is_revision,omitempty"`
	// The `id` of the quote that will be cloned.
	Quote *string `form:"quote" json:"quote"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type QuoteCreateInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type QuoteCreateInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type QuoteCreateInvoiceSettingsParams struct {
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*QuoteCreateInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// Number of days within which a customer must pay the invoice generated by this quote. This value will be `null` for quotes where `collection_method=charge_automatically`.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer      *QuoteCreateInvoiceSettingsIssuerParams      `form:"issuer" json:"issuer,omitempty"`
	UnsetFields []QuoteCreateInvoiceSettingsParamsUnsetField `form:"-" json:"-"`
}

// QuoteCreateInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on QuoteCreateInvoiceSettingsParams.
type QuoteCreateInvoiceSettingsParamsUnsetField string

const (
	QuoteCreateInvoiceSettingsParamsUnsetFieldCustomFields QuoteCreateInvoiceSettingsParamsUnsetField = "custom_fields"
	QuoteCreateInvoiceSettingsParamsUnsetFieldDescription  QuoteCreateInvoiceSettingsParamsUnsetField = "description"
	QuoteCreateInvoiceSettingsParamsUnsetFieldFooter       QuoteCreateInvoiceSettingsParamsUnsetField = "footer"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteCreateInvoiceSettingsParams) AddUnsetField(field QuoteCreateInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Time span for the redeemed discount.
type QuoteCreateLineItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteCreateLineItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteCreateLineItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The discounts applied to this line item. Repeating coupons are only supported for recurring prices.
type QuoteCreateLineItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteCreateLineItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The recurring components of a price such as `interval` and `interval_count`.
type QuoteCreateLineItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
type QuoteCreateLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to.
	Product *string `form:"product" json:"product"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *QuoteCreateLineItemPriceDataRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// A list of line items the customer is being quoted for. Each line item includes information about the product, the quantity, and the resulting cost.
type QuoteCreateLineItemParams struct {
	// The discounts applied to this line item. Repeating coupons are only supported for recurring prices.
	Discounts []*QuoteCreateLineItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The ID of the price object. One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
	PriceData *QuoteCreateLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The quantity of the line item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates which apply to the line item. When set, the `default_tax_rates` on the quote do not apply to this line item.
	TaxRates    []*string                             `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []QuoteCreateLineItemParamsUnsetField `form:"-" json:"-"`
}

// QuoteCreateLineItemParamsUnsetField is the list of fields that can be cleared/unset on QuoteCreateLineItemParams.
type QuoteCreateLineItemParamsUnsetField string

const (
	QuoteCreateLineItemParamsUnsetFieldDiscounts QuoteCreateLineItemParamsUnsetField = "discounts"
	QuoteCreateLineItemParamsUnsetFieldTaxRates  QuoteCreateLineItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteCreateLineItemParams) AddUnsetField(field QuoteCreateLineItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details to determine how long the discount should be applied for.
type QuoteCreateLineActionAddDiscountDiscountEndParams struct {
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteCreateLineActionAddDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteCreateLineActionAddDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteCreateLineActionAddDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteCreateLineActionAddDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteCreateLineActionAddDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// Details for the `add_discount` type.
type QuoteCreateLineActionAddDiscountParams struct {
	// The coupon code to redeem.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// An ID of an existing discount for a coupon that was already redeemed.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteCreateLineActionAddDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// The index, starting at 0, at which to position the new discount. When not supplied, Stripe defaults to appending the discount to the end of the `discounts` array.
	Index *int64 `form:"index" json:"index,omitempty"`
	// The promotion code to redeem.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteCreateLineActionAddDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Time span for the redeemed discount.
type QuoteCreateLineActionAddItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteCreateLineActionAddItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteCreateLineActionAddItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteCreateLineActionAddItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteCreateLineActionAddItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteCreateLineActionAddItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteCreateLineActionAddItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteCreateLineActionAddItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The discounts applied to the item. Subscription item discounts are applied before subscription discounts.
type QuoteCreateLineActionAddItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteCreateLineActionAddItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteCreateLineActionAddItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Options that configure the trial on the subscription item.
type QuoteCreateLineActionAddItemTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// Details for the `add_item` type.
type QuoteCreateLineActionAddItemParams struct {
	// The discounts applied to the item. Subscription item discounts are applied before subscription discounts.
	Discounts []*QuoteCreateLineActionAddItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates that apply to this subscription item. When set, the `default_tax_rates` on the subscription do not apply to this `subscription_item`.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// Options that configure the trial on the subscription item.
	Trial *QuoteCreateLineActionAddItemTrialParams `form:"trial" json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteCreateLineActionAddItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Details for the `remove_discount` type.
type QuoteCreateLineActionRemoveDiscountParams struct {
	// The coupon code to remove from the `discounts` array.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// The ID of a discount to remove from the `discounts` array.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// The ID of a promotion code to remove from the `discounts` array.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// Details for the `remove_item` type.
type QuoteCreateLineActionRemoveItemParams struct {
	// ID of a price to remove.
	Price *string `form:"price" json:"price"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteCreateLineActionSetDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteCreateLineActionSetDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteCreateLineActionSetDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteCreateLineActionSetDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteCreateLineActionSetDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// Details for the `set_discounts` type.
type QuoteCreateLineActionSetDiscountParams struct {
	// The coupon code to replace the `discounts` array with.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// An ID of an existing discount to replace the `discounts` array with.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// An ID of an existing promotion code to replace the `discounts` array with.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteCreateLineActionSetDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Time span for the redeemed discount.
type QuoteCreateLineActionSetItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteCreateLineActionSetItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteCreateLineActionSetItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteCreateLineActionSetItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteCreateLineActionSetItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteCreateLineActionSetItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteCreateLineActionSetItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteCreateLineActionSetItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// If an item with the `price` already exists, passing this will override the `discounts` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `discounts`.
type QuoteCreateLineActionSetItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteCreateLineActionSetItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteCreateLineActionSetItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// If an item with the `price` already exists, passing this will override the `trial` configuration on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `trial`.
type QuoteCreateLineActionSetItemTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// Details for the `set_items` type.
type QuoteCreateLineActionSetItemParams struct {
	// If an item with the `price` already exists, passing this will override the `discounts` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `discounts`.
	Discounts []*QuoteCreateLineActionSetItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// If an item with the `price` already exists, passing this will override the `metadata` on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price"`
	// If an item with the `price` already exists, passing this will override the quantity on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `quantity`.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// If an item with the `price` already exists, passing this will override the `tax_rates` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `tax_rates`.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// If an item with the `price` already exists, passing this will override the `trial` configuration on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `trial`.
	Trial *QuoteCreateLineActionSetItemTrialParams `form:"trial" json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteCreateLineActionSetItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// An array of operations the quote line performs.
type QuoteCreateLineActionParams struct {
	// Details for the `add_discount` type.
	AddDiscount *QuoteCreateLineActionAddDiscountParams `form:"add_discount" json:"add_discount,omitempty"`
	// Details for the `add_item` type.
	AddItem *QuoteCreateLineActionAddItemParams `form:"add_item" json:"add_item,omitempty"`
	// Details for the `add_metadata` type: specify a hash of key-value pairs.
	AddMetadata map[string]string `form:"add_metadata" json:"add_metadata,omitempty"`
	// Details for the `remove_discount` type.
	RemoveDiscount *QuoteCreateLineActionRemoveDiscountParams `form:"remove_discount" json:"remove_discount,omitempty"`
	// Details for the `remove_item` type.
	RemoveItem *QuoteCreateLineActionRemoveItemParams `form:"remove_item" json:"remove_item,omitempty"`
	// Details for the `remove_metadata` type: specify an array of metadata keys.
	RemoveMetadata []*string `form:"remove_metadata" json:"remove_metadata,omitempty"`
	// Details for the `set_discounts` type.
	SetDiscounts []*QuoteCreateLineActionSetDiscountParams `form:"set_discounts" json:"set_discounts,omitempty"`
	// Details for the `set_items` type.
	SetItems []*QuoteCreateLineActionSetItemParams `form:"set_items" json:"set_items,omitempty"`
	// Details for the `set_metadata` type: specify an array of key-value pairs.
	SetMetadata map[string]string `form:"set_metadata" json:"set_metadata,omitempty"`
	// The type of action the quote line performs.
	Type        *string                                 `form:"type" json:"type"`
	UnsetFields []QuoteCreateLineActionParamsUnsetField `form:"-" json:"-"`
}

// QuoteCreateLineActionParamsUnsetField is the list of fields that can be cleared/unset on QuoteCreateLineActionParams.
type QuoteCreateLineActionParamsUnsetField string

const (
	QuoteCreateLineActionParamsUnsetFieldSetMetadata QuoteCreateLineActionParamsUnsetField = "set_metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteCreateLineActionParams) AddUnsetField(field QuoteCreateLineActionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details to identify the subscription schedule the quote line applies to.
type QuoteCreateLineAppliesToParams struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference *string `form:"new_reference" json:"new_reference,omitempty"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule *string `form:"subscription_schedule" json:"subscription_schedule,omitempty"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type *string `form:"type" json:"type"`
}

// A point-in-time operation that cancels an existing subscription schedule at the line's starts_at timestamp. Currently only compatible with `quote_acceptance_date` for `starts_at`. When using cancel_subscription_schedule, the subscription schedule on the quote remains unalterable, except for modifications to the metadata, collection_method or invoice_settings.
type QuoteCreateLineCancelSubscriptionScheduleParams struct {
	// Timestamp helper to cancel the underlying schedule on the accompanying line's start date. Must be set to `line_starts_at`.
	CancelAt *string `form:"cancel_at" json:"cancel_at"`
	// If the subscription schedule is `active`, indicates if a final invoice will be generated that contains any un-invoiced metered usage and new/pending proration invoice items. Boolean that defaults to `true`.
	InvoiceNow *bool `form:"invoice_now" json:"invoice_now,omitempty"`
	// If the subscription schedule is `active`, indicates if the cancellation should be prorated. Boolean that defaults to `true`.
	Prorate *bool `form:"prorate" json:"prorate,omitempty"`
}

// Use the `end` time of a given discount.
type QuoteCreateLineEndsAtDiscountEndParams struct {
	// The ID of a specific discount.
	Discount *string `form:"discount" json:"discount"`
}

// Time span for the quote line starting from the `starts_at` date.
type QuoteCreateLineEndsAtDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to identify the end of the time range modified by the proposed change. If not supplied, the quote line is considered a point-in-time operation that only affects the exact timestamp at `starts_at`, and a restricted set of attributes is supported on the quote line.
type QuoteCreateLineEndsAtParams struct {
	// Use the `end` time of a given discount.
	DiscountEnd *QuoteCreateLineEndsAtDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// Time span for the quote line starting from the `starts_at` date.
	Duration *QuoteCreateLineEndsAtDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select a way to pass in `ends_at`.
	Type *string `form:"type" json:"type"`
}

// Details of the pause_collection behavior to apply to the amendment.
type QuoteCreateLineSetPauseCollectionSetParams struct {
	// The payment collection behavior for this subscription while paused.
	Behavior *string `form:"behavior" json:"behavior"`
}

// Defines how to pause collection for the underlying subscription throughout the duration of the amendment.
type QuoteCreateLineSetPauseCollectionParams struct {
	// Details of the pause_collection behavior to apply to the amendment.
	Set *QuoteCreateLineSetPauseCollectionSetParams `form:"set" json:"set,omitempty"`
	// Determines the type of the pause_collection amendment.
	Type *string `form:"type" json:"type"`
}

// Use the `end` time of a given discount.
type QuoteCreateLineStartsAtDiscountEndParams struct {
	// The ID of a specific discount.
	Discount *string `form:"discount" json:"discount"`
}

// The timestamp the given line ends at.
type QuoteCreateLineStartsAtLineEndsAtParams struct {
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// Details to identify the earliest timestamp where the proposed change should take effect.
type QuoteCreateLineStartsAtParams struct {
	// Use the `end` time of a given discount.
	DiscountEnd *QuoteCreateLineStartsAtDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// The timestamp the given line ends at.
	LineEndsAt *QuoteCreateLineStartsAtLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select a way to pass in `starts_at`.
	Type *string `form:"type" json:"type"`
}

// Defines how the subscription should behave when a trial ends.
type QuoteCreateLineTrialSettingsEndBehaviorParams struct {
	// Configure how an opt-in following a paid trial is billed when using `billing_behavior: prorate_up_front`.
	ProrateUpFront *string `form:"prorate_up_front" json:"prorate_up_front,omitempty"`
}

// Settings related to subscription trials.
type QuoteCreateLineTrialSettingsParams struct {
	// Defines how the subscription should behave when a trial ends.
	EndBehavior *QuoteCreateLineTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior,omitempty"`
}

// A list of [quote lines](https://docs.stripe.com/api/quote_lines) on the quote. These lines describe changes, in the order provided, that will be used to create new subscription schedules or update existing subscription schedules when the quote is accepted.
type QuoteCreateLineParams struct {
	// An array of operations the quote line performs.
	Actions []*QuoteCreateLineActionParams `form:"actions" json:"actions,omitempty"`
	// Details to identify the subscription schedule the quote line applies to.
	AppliesTo *QuoteCreateLineAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// For point-in-time quote lines (having no `ends_at` timestamp), this attribute lets you set or remove whether the subscription's billing cycle anchor is reset at the Quote Line `starts_at` timestamp. For time-span based quote lines (having both `starts_at` and `ends_at`), the only valid value is `automatic`, which removes any previously configured billing cycle anchor resets during the window of time spanning the quote line.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// A point-in-time operation that cancels an existing subscription schedule at the line's starts_at timestamp. Currently only compatible with `quote_acceptance_date` for `starts_at`. When using cancel_subscription_schedule, the subscription schedule on the quote remains unalterable, except for modifications to the metadata, collection_method or invoice_settings.
	CancelSubscriptionSchedule *QuoteCreateLineCancelSubscriptionScheduleParams `form:"cancel_subscription_schedule" json:"cancel_subscription_schedule,omitempty"`
	// Configures how the quote handles billing for line transitions.
	EffectiveAt *string `form:"effective_at" json:"effective_at,omitempty"`
	// Details to identify the end of the time range modified by the proposed change. If not supplied, the quote line is considered a point-in-time operation that only affects the exact timestamp at `starts_at`, and a restricted set of attributes is supported on the quote line.
	EndsAt *QuoteCreateLineEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// Changes to how Stripe handles prorations during the quote line's time span. Affects if and how prorations are created when a future phase starts.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Defines how to pause collection for the underlying subscription throughout the duration of the amendment.
	SetPauseCollection *QuoteCreateLineSetPauseCollectionParams `form:"set_pause_collection" json:"set_pause_collection,omitempty"`
	// Timestamp helper to end the underlying schedule early, based on the acompanying line's start or end date.
	SetScheduleEnd *string `form:"set_schedule_end" json:"set_schedule_end,omitempty"`
	// Details to identify the earliest timestamp where the proposed change should take effect.
	StartsAt *QuoteCreateLineStartsAtParams `form:"starts_at" json:"starts_at,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *QuoteCreateLineTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
}

// Details of a Quote line to start the bill period from.
type QuoteCreateSubscriptionDataBillOnAcceptanceBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteCreateSubscriptionDataBillOnAcceptanceBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteCreateSubscriptionDataBillOnAcceptanceBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteCreateSubscriptionDataBillOnAcceptanceBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteCreateSubscriptionDataBillOnAcceptanceBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteCreateSubscriptionDataBillOnAcceptanceBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteCreateSubscriptionDataBillOnAcceptanceBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteCreateSubscriptionDataBillOnAcceptanceBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Describes the period to bill for upon accepting the quote.
type QuoteCreateSubscriptionDataBillOnAcceptanceParams struct {
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteCreateSubscriptionDataBillOnAcceptanceBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteCreateSubscriptionDataBillOnAcceptanceBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
}

// Configure behavior for flexible billing mode.
type QuoteCreateSubscriptionDataBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type QuoteCreateSubscriptionDataBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *QuoteCreateSubscriptionDataBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// Configure billing schedule differently for individual subscription items.
type QuoteCreateSubscriptionDataBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Details of a Quote line to start the bill period from.
type QuoteCreateSubscriptionDataBillingScheduleBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteCreateSubscriptionDataBillingScheduleBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteCreateSubscriptionDataBillingScheduleBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteCreateSubscriptionDataBillingScheduleBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteCreateSubscriptionDataBillingScheduleBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteCreateSubscriptionDataBillingScheduleBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteCreateSubscriptionDataBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteCreateSubscriptionDataBillingScheduleBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
type QuoteCreateSubscriptionDataBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*QuoteCreateSubscriptionDataBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteCreateSubscriptionDataBillingScheduleBillFromParams `form:"bill_from" json:"bill_from"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteCreateSubscriptionDataBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// If specified, the invoicing for the given billing cycle iterations will be processed when the quote is accepted. Cannot be used with `effective_date`.
type QuoteCreateSubscriptionDataPrebillingParams struct {
	// This is used to determine the number of billing cycles to prebill.
	Iterations *int64 `form:"iterations" json:"iterations"`
}

// When creating a subscription or subscription schedule, the specified configuration data will be used. There must be at least one line item with a recurring price for a subscription or subscription schedule to be created. A subscription schedule is created if `subscription_data[effective_date]` is present and in the future, otherwise a subscription is created.
type QuoteCreateSubscriptionDataParams struct {
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior *string `form:"billing_behavior" json:"billing_behavior,omitempty"`
	// When specified as `reset`, the subscription will always start a new billing period when the quote is accepted.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *QuoteCreateSubscriptionDataBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
	BillingSchedules []*QuoteCreateSubscriptionDataBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Describes the period to bill for upon accepting the quote.
	BillOnAcceptance *QuoteCreateSubscriptionDataBillOnAcceptanceParams `form:"bill_on_acceptance" json:"bill_on_acceptance,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// When creating a new subscription, the date of which the subscription schedule will start after the quote is accepted. When updating a subscription, the date of which the subscription will be updated using a subscription schedule. The special value `current_period_end` can be provided to update a subscription at the end of its current period. The `effective_date` is ignored if it is in the past when the quote is accepted.
	EffectiveDate                 *int64 `form:"effective_date" json:"effective_date,omitempty"`
	EffectiveDateCurrentPeriodEnd *bool  `form:"-"` // See custom AppendTo
	// Behavior of the subscription schedule and underlying subscription when it ends.
	EndBehavior *string `form:"end_behavior" json:"end_behavior,omitempty"`
	// The id of a subscription that the quote will update. By default, the quote will contain the state of the subscription (such as line items, collection method and billing thresholds) unless overridden.
	FromSubscription *string `form:"from_subscription" json:"from_subscription,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that will set metadata on the subscription or subscription schedule when the quote is accepted. If a recurring price is included in `line_items`, this field will be passed to the resulting subscription's `metadata` field. If `subscription_data.effective_date` is used, this field will be passed to the resulting subscription schedule's `phases.metadata` field. Unlike object-level metadata, this field is declarative. Updates will clear prior values.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
	PhaseEffectiveAt *string `form:"phase_effective_at" json:"phase_effective_at,omitempty"`
	// If specified, the invoicing for the given billing cycle iterations will be processed when the quote is accepted. Cannot be used with `effective_date`.
	Prebilling *QuoteCreateSubscriptionDataPrebillingParams `form:"prebilling" json:"prebilling,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations). When creating a subscription, valid values are `create_prorations` or `none`.
	//
	// When updating a subscription, valid values are `create_prorations`, `none`, or `always_invoice`.
	//
	// Passing `create_prorations` will cause proration invoice items to be created when applicable. These proration items will only be invoiced immediately under [certain conditions](https://docs.stripe.com/subscriptions/upgrading-downgrading#immediate-payment). In order to always invoice immediately for prorations, pass `always_invoice`.
	//
	// Prorations can be disabled by passing `none`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time.
	TrialPeriodDays *int64                                        `form:"trial_period_days" json:"trial_period_days,omitempty"`
	UnsetFields     []QuoteCreateSubscriptionDataParamsUnsetField `form:"-" json:"-"`
}

// QuoteCreateSubscriptionDataParamsUnsetField is the list of fields that can be cleared/unset on QuoteCreateSubscriptionDataParams.
type QuoteCreateSubscriptionDataParamsUnsetField string

const (
	QuoteCreateSubscriptionDataParamsUnsetFieldBillingCycleAnchor QuoteCreateSubscriptionDataParamsUnsetField = "billing_cycle_anchor"
	QuoteCreateSubscriptionDataParamsUnsetFieldEffectiveDate      QuoteCreateSubscriptionDataParamsUnsetField = "effective_date"
	QuoteCreateSubscriptionDataParamsUnsetFieldPrebilling         QuoteCreateSubscriptionDataParamsUnsetField = "prebilling"
	QuoteCreateSubscriptionDataParamsUnsetFieldTrialPeriodDays    QuoteCreateSubscriptionDataParamsUnsetField = "trial_period_days"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteCreateSubscriptionDataParams) AddUnsetField(field QuoteCreateSubscriptionDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteCreateSubscriptionDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// AppendTo implements custom encoding logic for QuoteCreateSubscriptionDataParams.
func (p *QuoteCreateSubscriptionDataParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.EffectiveDateCurrentPeriodEnd) {
		body.Add(form.FormatKey(append(keyParts, "effective_date")), "current_period_end")
	}
}

// Whether the override applies to an existing Subscription Schedule or a new Subscription Schedule.
type QuoteCreateSubscriptionDataOverrideAppliesToParams struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference *string `form:"new_reference" json:"new_reference,omitempty"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule *string `form:"subscription_schedule" json:"subscription_schedule,omitempty"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type *string `form:"type" json:"type"`
}

// Details of a Quote line to start the bill period from.
type QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Describes the period to bill for upon accepting the quote.
type QuoteCreateSubscriptionDataOverrideBillOnAcceptanceParams struct {
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteCreateSubscriptionDataOverrideBillOnAcceptanceBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
}

// Configure billing schedule differently for individual subscription items.
type QuoteCreateSubscriptionDataOverrideBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Details of a Quote line to start the bill period from.
type QuoteCreateSubscriptionDataOverrideBillingScheduleBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteCreateSubscriptionDataOverrideBillingScheduleBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteCreateSubscriptionDataOverrideBillingScheduleBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteCreateSubscriptionDataOverrideBillingScheduleBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteCreateSubscriptionDataOverrideBillingScheduleBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteCreateSubscriptionDataOverrideBillingScheduleBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteCreateSubscriptionDataOverrideBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteCreateSubscriptionDataOverrideBillingScheduleBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
type QuoteCreateSubscriptionDataOverrideBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*QuoteCreateSubscriptionDataOverrideBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteCreateSubscriptionDataOverrideBillingScheduleBillFromParams `form:"bill_from" json:"bill_from"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteCreateSubscriptionDataOverrideBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// List representing overrides for `subscription_data` configurations for specific subscription schedules.
type QuoteCreateSubscriptionDataOverrideParams struct {
	// Whether the override applies to an existing Subscription Schedule or a new Subscription Schedule.
	AppliesTo *QuoteCreateSubscriptionDataOverrideAppliesToParams `form:"applies_to" json:"applies_to"`
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior *string `form:"billing_behavior" json:"billing_behavior,omitempty"`
	// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
	BillingSchedules []*QuoteCreateSubscriptionDataOverrideBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Describes the period to bill for upon accepting the quote.
	BillOnAcceptance *QuoteCreateSubscriptionDataOverrideBillOnAcceptanceParams `form:"bill_on_acceptance" json:"bill_on_acceptance,omitempty"`
	// The customer the Subscription Data override applies to. This is only relevant when `applies_to.type=new_reference`.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// Behavior of the subscription schedule and underlying subscription when it ends.
	EndBehavior *string `form:"end_behavior" json:"end_behavior,omitempty"`
	// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
	PhaseEffectiveAt *string `form:"phase_effective_at" json:"phase_effective_at,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations). When creating a subscription, valid values are `create_prorations` or `none`.
	//
	// When updating a subscription, valid values are `create_prorations`, `none`, or `always_invoice`.
	//
	// Passing `create_prorations` will cause proration invoice items to be created when applicable. These proration items will only be invoiced immediately under [certain conditions](https://docs.stripe.com/subscriptions/upgrading-downgrading#immediate-payment). In order to always invoice immediately for prorations, pass `always_invoice`.
	//
	// Prorations can be disabled by passing `none`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
}

// The data with which to automatically create a Transfer for each of the invoices.
type QuoteCreateTransferDataParams struct {
	// The amount that will be transferred automatically when the invoice is paid. If no amount is set, the full amount is transferred. There cannot be any line items with recurring prices when using this field.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination. There must be at least 1 line item with a recurring price to use this field.
	AmountPercent *float64 `form:"amount_percent" json:"amount_percent,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// A quote models prices and services for a customer. Default options for header, description, footer, and expires_at can be set in the dashboard via the [quote template](https://dashboard.stripe.com/settings/billing/quote).
type QuoteCreateParams struct {
	Params `form:"*"`
	// Set to true to allow quote lines to have `starts_at` in the past if collection is paused between `starts_at` and now.
	AllowBackdatedLines *bool `form:"allow_backdated_lines" json:"allow_backdated_lines,omitempty"`
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account. There cannot be any line items with recurring prices when using this field.
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. There must be at least 1 line item with a recurring price to use this field.
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
	// Settings for automatic tax lookup for this quote and resulting invoices and subscriptions.
	AutomaticTax *QuoteCreateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay invoices at the end of the subscription cycle or at invoice finalization using the default payment method attached to the subscription or customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// The customer for which this quote belongs to. A customer is required before finalizing the quote. Once specified, it cannot be changed.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The account for which this quote belongs to. A customer or account is required before finalizing the quote. Once specified, it cannot be changed.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// The tax rates that will apply to any line item that does not have `tax_rates` set.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// A description that will be displayed on the quote PDF. If no value is passed, the default description configured in your [quote template settings](https://dashboard.stripe.com/settings/billing/quote) will be used.
	Description *string `form:"description" json:"description,omitempty"`
	// The discounts applied to the quote.
	Discounts []*QuoteCreateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A future timestamp on which the quote will be canceled if in `open` or `draft` status. Measured in seconds since the Unix epoch. If no value is passed, the default expiration date configured in your [quote template settings](https://dashboard.stripe.com/settings/billing/quote) will be used.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
	// A footer that will be displayed on the quote PDF. If no value is passed, the default footer configured in your [quote template settings](https://dashboard.stripe.com/settings/billing/quote) will be used.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Clone an existing quote. The new quote will be created in `status=draft`. When using this parameter, you cannot specify any other parameters except for `expires_at`.
	FromQuote *QuoteCreateFromQuoteParams `form:"from_quote" json:"from_quote,omitempty"`
	// A header that will be displayed on the quote PDF. If no value is passed, the default header configured in your [quote template settings](https://dashboard.stripe.com/settings/billing/quote) will be used.
	Header *string `form:"header" json:"header,omitempty"`
	// All invoices will be billed using the specified settings.
	InvoiceSettings *QuoteCreateInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// A list of line items the customer is being quoted for. Each line item includes information about the product, the quantity, and the resulting cost.
	LineItems []*QuoteCreateLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// A list of [quote lines](https://docs.stripe.com/api/quote_lines) on the quote. These lines describe changes, in the order provided, that will be used to create new subscription schedules or update existing subscription schedules when the quote is accepted.
	Lines []*QuoteCreateLineParams `form:"lines" json:"lines,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The account on behalf of which to charge.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// When creating a subscription or subscription schedule, the specified configuration data will be used. There must be at least one line item with a recurring price for a subscription or subscription schedule to be created. A subscription schedule is created if `subscription_data[effective_date]` is present and in the future, otherwise a subscription is created.
	SubscriptionData *QuoteCreateSubscriptionDataParams `form:"subscription_data" json:"subscription_data,omitempty"`
	// List representing overrides for `subscription_data` configurations for specific subscription schedules.
	SubscriptionDataOverrides []*QuoteCreateSubscriptionDataOverrideParams `form:"subscription_data_overrides" json:"subscription_data_overrides,omitempty"`
	// ID of the test clock to attach to the quote.
	TestClock *string `form:"test_clock" json:"test_clock,omitempty"`
	// The data with which to automatically create a Transfer for each of the invoices.
	TransferData *QuoteCreateTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	UnsetFields  []QuoteCreateParamsUnsetField  `form:"-" json:"-"`
}

// QuoteCreateParamsUnsetField is the list of fields that can be cleared/unset on QuoteCreateParams.
type QuoteCreateParamsUnsetField string

const (
	QuoteCreateParamsUnsetFieldApplicationFeeAmount  QuoteCreateParamsUnsetField = "application_fee_amount"
	QuoteCreateParamsUnsetFieldApplicationFeePercent QuoteCreateParamsUnsetField = "application_fee_percent"
	QuoteCreateParamsUnsetFieldDefaultTaxRates       QuoteCreateParamsUnsetField = "default_tax_rates"
	QuoteCreateParamsUnsetFieldDescription           QuoteCreateParamsUnsetField = "description"
	QuoteCreateParamsUnsetFieldDiscounts             QuoteCreateParamsUnsetField = "discounts"
	QuoteCreateParamsUnsetFieldFooter                QuoteCreateParamsUnsetField = "footer"
	QuoteCreateParamsUnsetFieldHeader                QuoteCreateParamsUnsetField = "header"
	QuoteCreateParamsUnsetFieldOnBehalfOf            QuoteCreateParamsUnsetField = "on_behalf_of"
	QuoteCreateParamsUnsetFieldTransferData          QuoteCreateParamsUnsetField = "transfer_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteCreateParams) AddUnsetField(field QuoteCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *QuoteCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves the quote with the given ID.
type QuoteRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuoteRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type QuoteUpdateAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this quote and resulting invoices and subscriptions.
type QuoteUpdateAutomaticTaxParams struct {
	// Controls whether Stripe will automatically compute tax on the resulting invoices or subscriptions as well as the quote itself.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *QuoteUpdateAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// Time span for the redeemed discount.
type QuoteUpdateDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteUpdateDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteUpdateDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The discounts applied to the quote.
type QuoteUpdateDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteUpdateDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type QuoteUpdateInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type QuoteUpdateInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type QuoteUpdateInvoiceSettingsParams struct {
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*QuoteUpdateInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// Number of days within which a customer must pay the invoice generated by this quote. This value will be `null` for quotes where `collection_method=charge_automatically`.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer      *QuoteUpdateInvoiceSettingsIssuerParams      `form:"issuer" json:"issuer,omitempty"`
	UnsetFields []QuoteUpdateInvoiceSettingsParamsUnsetField `form:"-" json:"-"`
}

// QuoteUpdateInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on QuoteUpdateInvoiceSettingsParams.
type QuoteUpdateInvoiceSettingsParamsUnsetField string

const (
	QuoteUpdateInvoiceSettingsParamsUnsetFieldCustomFields QuoteUpdateInvoiceSettingsParamsUnsetField = "custom_fields"
	QuoteUpdateInvoiceSettingsParamsUnsetFieldDescription  QuoteUpdateInvoiceSettingsParamsUnsetField = "description"
	QuoteUpdateInvoiceSettingsParamsUnsetFieldFooter       QuoteUpdateInvoiceSettingsParamsUnsetField = "footer"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteUpdateInvoiceSettingsParams) AddUnsetField(field QuoteUpdateInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Time span for the redeemed discount.
type QuoteUpdateLineItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteUpdateLineItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteUpdateLineItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The discounts applied to this line item. Repeating coupons are only supported for recurring prices.
type QuoteUpdateLineItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteUpdateLineItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The recurring components of a price such as `interval` and `interval_count`.
type QuoteUpdateLineItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
type QuoteUpdateLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to.
	Product *string `form:"product" json:"product"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *QuoteUpdateLineItemPriceDataRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// A list of line items the customer is being quoted for. Each line item includes information about the product, the quantity, and the resulting cost.
type QuoteUpdateLineItemParams struct {
	// The discounts applied to this line item. Repeating coupons are only supported for recurring prices.
	Discounts []*QuoteUpdateLineItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The ID of an existing line item on the quote.
	ID *string `form:"id" json:"id,omitempty"`
	// The ID of the price object. One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
	PriceData *QuoteUpdateLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The quantity of the line item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates which apply to the line item. When set, the `default_tax_rates` on the quote do not apply to this line item.
	TaxRates    []*string                             `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []QuoteUpdateLineItemParamsUnsetField `form:"-" json:"-"`
}

// QuoteUpdateLineItemParamsUnsetField is the list of fields that can be cleared/unset on QuoteUpdateLineItemParams.
type QuoteUpdateLineItemParamsUnsetField string

const (
	QuoteUpdateLineItemParamsUnsetFieldDiscounts QuoteUpdateLineItemParamsUnsetField = "discounts"
	QuoteUpdateLineItemParamsUnsetFieldTaxRates  QuoteUpdateLineItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteUpdateLineItemParams) AddUnsetField(field QuoteUpdateLineItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details to determine how long the discount should be applied for.
type QuoteUpdateLineActionAddDiscountDiscountEndParams struct {
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteUpdateLineActionAddDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteUpdateLineActionAddDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteUpdateLineActionAddDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteUpdateLineActionAddDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteUpdateLineActionAddDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// Details for the `add_discount` type.
type QuoteUpdateLineActionAddDiscountParams struct {
	// The coupon code to redeem.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// An ID of an existing discount for a coupon that was already redeemed.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteUpdateLineActionAddDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// The index, starting at 0, at which to position the new discount. When not supplied, Stripe defaults to appending the discount to the end of the `discounts` array.
	Index *int64 `form:"index" json:"index,omitempty"`
	// The promotion code to redeem.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteUpdateLineActionAddDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Time span for the redeemed discount.
type QuoteUpdateLineActionAddItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteUpdateLineActionAddItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteUpdateLineActionAddItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteUpdateLineActionAddItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteUpdateLineActionAddItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteUpdateLineActionAddItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteUpdateLineActionAddItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteUpdateLineActionAddItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The discounts applied to the item. Subscription item discounts are applied before subscription discounts.
type QuoteUpdateLineActionAddItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteUpdateLineActionAddItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteUpdateLineActionAddItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Options that configure the trial on the subscription item.
type QuoteUpdateLineActionAddItemTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// Details for the `add_item` type.
type QuoteUpdateLineActionAddItemParams struct {
	// The discounts applied to the item. Subscription item discounts are applied before subscription discounts.
	Discounts []*QuoteUpdateLineActionAddItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates that apply to this subscription item. When set, the `default_tax_rates` on the subscription do not apply to this `subscription_item`.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// Options that configure the trial on the subscription item.
	Trial *QuoteUpdateLineActionAddItemTrialParams `form:"trial" json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteUpdateLineActionAddItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Details for the `remove_discount` type.
type QuoteUpdateLineActionRemoveDiscountParams struct {
	// The coupon code to remove from the `discounts` array.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// The ID of a discount to remove from the `discounts` array.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// The ID of a promotion code to remove from the `discounts` array.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// Details for the `remove_item` type.
type QuoteUpdateLineActionRemoveItemParams struct {
	// ID of a price to remove.
	Price *string `form:"price" json:"price"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteUpdateLineActionSetDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteUpdateLineActionSetDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteUpdateLineActionSetDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteUpdateLineActionSetDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteUpdateLineActionSetDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// Details for the `set_discounts` type.
type QuoteUpdateLineActionSetDiscountParams struct {
	// The coupon code to replace the `discounts` array with.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// An ID of an existing discount to replace the `discounts` array with.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// An ID of an existing promotion code to replace the `discounts` array with.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteUpdateLineActionSetDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Time span for the redeemed discount.
type QuoteUpdateLineActionSetItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type QuoteUpdateLineActionSetItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *QuoteUpdateLineActionSetItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type QuoteUpdateLineActionSetItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth *int64 `form:"day_of_month" json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour *int64 `form:"hour" json:"hour,omitempty"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute *int64 `form:"minute" json:"minute,omitempty"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month *int64 `form:"month" json:"month,omitempty"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second *int64 `form:"second" json:"second,omitempty"`
}

// Configures service period cycle anchoring.
type QuoteUpdateLineActionSetItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *QuoteUpdateLineActionSetItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type QuoteUpdateLineActionSetItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *QuoteUpdateLineActionSetItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `line_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// If an item with the `price` already exists, passing this will override the `discounts` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `discounts`.
type QuoteUpdateLineActionSetItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuoteUpdateLineActionSetItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *QuoteUpdateLineActionSetItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// If an item with the `price` already exists, passing this will override the `trial` configuration on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `trial`.
type QuoteUpdateLineActionSetItemTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// Details for the `set_items` type.
type QuoteUpdateLineActionSetItemParams struct {
	// If an item with the `price` already exists, passing this will override the `discounts` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `discounts`.
	Discounts []*QuoteUpdateLineActionSetItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// If an item with the `price` already exists, passing this will override the `metadata` on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price"`
	// If an item with the `price` already exists, passing this will override the quantity on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `quantity`.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// If an item with the `price` already exists, passing this will override the `tax_rates` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `tax_rates`.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// If an item with the `price` already exists, passing this will override the `trial` configuration on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `trial`.
	Trial *QuoteUpdateLineActionSetItemTrialParams `form:"trial" json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteUpdateLineActionSetItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// An array of operations the quote line performs.
type QuoteUpdateLineActionParams struct {
	// Details for the `add_discount` type.
	AddDiscount *QuoteUpdateLineActionAddDiscountParams `form:"add_discount" json:"add_discount,omitempty"`
	// Details for the `add_item` type.
	AddItem *QuoteUpdateLineActionAddItemParams `form:"add_item" json:"add_item,omitempty"`
	// Details for the `add_metadata` type: specify a hash of key-value pairs.
	AddMetadata map[string]string `form:"add_metadata" json:"add_metadata,omitempty"`
	// Details for the `remove_discount` type.
	RemoveDiscount *QuoteUpdateLineActionRemoveDiscountParams `form:"remove_discount" json:"remove_discount,omitempty"`
	// Details for the `remove_item` type.
	RemoveItem *QuoteUpdateLineActionRemoveItemParams `form:"remove_item" json:"remove_item,omitempty"`
	// Details for the `remove_metadata` type: specify an array of metadata keys.
	RemoveMetadata []*string `form:"remove_metadata" json:"remove_metadata,omitempty"`
	// Details for the `set_discounts` type.
	SetDiscounts []*QuoteUpdateLineActionSetDiscountParams `form:"set_discounts" json:"set_discounts,omitempty"`
	// Details for the `set_items` type.
	SetItems []*QuoteUpdateLineActionSetItemParams `form:"set_items" json:"set_items,omitempty"`
	// Details for the `set_metadata` type: specify an array of key-value pairs.
	SetMetadata map[string]string `form:"set_metadata" json:"set_metadata,omitempty"`
	// The type of action the quote line performs.
	Type        *string                                 `form:"type" json:"type"`
	UnsetFields []QuoteUpdateLineActionParamsUnsetField `form:"-" json:"-"`
}

// QuoteUpdateLineActionParamsUnsetField is the list of fields that can be cleared/unset on QuoteUpdateLineActionParams.
type QuoteUpdateLineActionParamsUnsetField string

const (
	QuoteUpdateLineActionParamsUnsetFieldSetMetadata QuoteUpdateLineActionParamsUnsetField = "set_metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteUpdateLineActionParams) AddUnsetField(field QuoteUpdateLineActionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details to identify the subscription schedule the quote line applies to.
type QuoteUpdateLineAppliesToParams struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference *string `form:"new_reference" json:"new_reference,omitempty"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule *string `form:"subscription_schedule" json:"subscription_schedule,omitempty"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type *string `form:"type" json:"type"`
}

// A point-in-time operation that cancels an existing subscription schedule at the line's starts_at timestamp. Currently only compatible with `quote_acceptance_date` for `starts_at`. When using cancel_subscription_schedule, the subscription schedule on the quote remains unalterable, except for modifications to the metadata, collection_method or invoice_settings.
type QuoteUpdateLineCancelSubscriptionScheduleParams struct {
	// Timestamp helper to cancel the underlying schedule on the accompanying line's start date. Must be set to `line_starts_at`.
	CancelAt *string `form:"cancel_at" json:"cancel_at"`
	// If the subscription schedule is `active`, indicates if a final invoice will be generated that contains any un-invoiced metered usage and new/pending proration invoice items. Boolean that defaults to `true`.
	InvoiceNow *bool `form:"invoice_now" json:"invoice_now,omitempty"`
	// If the subscription schedule is `active`, indicates if the cancellation should be prorated. Boolean that defaults to `true`.
	Prorate *bool `form:"prorate" json:"prorate,omitempty"`
}

// Use the `end` time of a given discount.
type QuoteUpdateLineEndsAtDiscountEndParams struct {
	// The ID of a specific discount.
	Discount *string `form:"discount" json:"discount"`
}

// Time span for the quote line starting from the `starts_at` date.
type QuoteUpdateLineEndsAtDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to identify the end of the time range modified by the proposed change. If not supplied, the quote line is considered a point-in-time operation that only affects the exact timestamp at `starts_at`, and a restricted set of attributes is supported on the quote line.
type QuoteUpdateLineEndsAtParams struct {
	// Use the `end` time of a given discount.
	DiscountEnd *QuoteUpdateLineEndsAtDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// Time span for the quote line starting from the `starts_at` date.
	Duration *QuoteUpdateLineEndsAtDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select a way to pass in `ends_at`.
	Type *string `form:"type" json:"type"`
}

// Details of the pause_collection behavior to apply to the amendment.
type QuoteUpdateLineSetPauseCollectionSetParams struct {
	// The payment collection behavior for this subscription while paused.
	Behavior *string `form:"behavior" json:"behavior"`
}

// Defines how to pause collection for the underlying subscription throughout the duration of the amendment.
type QuoteUpdateLineSetPauseCollectionParams struct {
	// Details of the pause_collection behavior to apply to the amendment.
	Set *QuoteUpdateLineSetPauseCollectionSetParams `form:"set" json:"set,omitempty"`
	// Determines the type of the pause_collection amendment.
	Type *string `form:"type" json:"type"`
}

// Use the `end` time of a given discount.
type QuoteUpdateLineStartsAtDiscountEndParams struct {
	// The ID of a specific discount.
	Discount *string `form:"discount" json:"discount"`
}

// The timestamp the given line ends at.
type QuoteUpdateLineStartsAtLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// Details to identify the earliest timestamp where the proposed change should take effect.
type QuoteUpdateLineStartsAtParams struct {
	// Use the `end` time of a given discount.
	DiscountEnd *QuoteUpdateLineStartsAtDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// The timestamp the given line ends at.
	LineEndsAt *QuoteUpdateLineStartsAtLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select a way to pass in `starts_at`.
	Type *string `form:"type" json:"type"`
}

// Defines how the subscription should behave when a trial ends.
type QuoteUpdateLineTrialSettingsEndBehaviorParams struct {
	// Configure how an opt-in following a paid trial is billed when using `billing_behavior: prorate_up_front`.
	ProrateUpFront *string `form:"prorate_up_front" json:"prorate_up_front,omitempty"`
}

// Settings related to subscription trials.
type QuoteUpdateLineTrialSettingsParams struct {
	// Defines how the subscription should behave when a trial ends.
	EndBehavior *QuoteUpdateLineTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior,omitempty"`
}

// A list of [quote lines](https://docs.stripe.com/api/quote_lines) on the quote. These lines describe changes, in the order provided, that will be used to create new subscription schedules or update existing subscription schedules when the quote is accepted.
type QuoteUpdateLineParams struct {
	// An array of operations the quote line performs.
	Actions []*QuoteUpdateLineActionParams `form:"actions" json:"actions,omitempty"`
	// Details to identify the subscription schedule the quote line applies to.
	AppliesTo *QuoteUpdateLineAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// For point-in-time quote lines (having no `ends_at` timestamp), this attribute lets you set or remove whether the subscription's billing cycle anchor is reset at the Quote Line `starts_at` timestamp. For time-span based quote lines (having both `starts_at` and `ends_at`), the only valid value is `automatic`, which removes any previously configured billing cycle anchor resets during the window of time spanning the quote line.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// A point-in-time operation that cancels an existing subscription schedule at the line's starts_at timestamp. Currently only compatible with `quote_acceptance_date` for `starts_at`. When using cancel_subscription_schedule, the subscription schedule on the quote remains unalterable, except for modifications to the metadata, collection_method or invoice_settings.
	CancelSubscriptionSchedule *QuoteUpdateLineCancelSubscriptionScheduleParams `form:"cancel_subscription_schedule" json:"cancel_subscription_schedule,omitempty"`
	// Configures how the quote handles billing for line transitions.
	EffectiveAt *string `form:"effective_at" json:"effective_at,omitempty"`
	// Details to identify the end of the time range modified by the proposed change. If not supplied, the quote line is considered a point-in-time operation that only affects the exact timestamp at `starts_at`, and a restricted set of attributes is supported on the quote line.
	EndsAt *QuoteUpdateLineEndsAtParams `form:"ends_at" json:"ends_at,omitempty"`
	// The ID of an existing line on the quote.
	ID *string `form:"id" json:"id,omitempty"`
	// Changes to how Stripe handles prorations during the quote line's time span. Affects if and how prorations are created when a future phase starts.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Defines how to pause collection for the underlying subscription throughout the duration of the amendment.
	SetPauseCollection *QuoteUpdateLineSetPauseCollectionParams `form:"set_pause_collection" json:"set_pause_collection,omitempty"`
	// Timestamp helper to end the underlying schedule early, based on the acompanying line's start or end date.
	SetScheduleEnd *string `form:"set_schedule_end" json:"set_schedule_end,omitempty"`
	// Details to identify the earliest timestamp where the proposed change should take effect.
	StartsAt *QuoteUpdateLineStartsAtParams `form:"starts_at" json:"starts_at,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *QuoteUpdateLineTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
}

// Details of a Quote line to start the bill period from.
type QuoteUpdateSubscriptionDataBillOnAcceptanceBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteUpdateSubscriptionDataBillOnAcceptanceBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteUpdateSubscriptionDataBillOnAcceptanceBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteUpdateSubscriptionDataBillOnAcceptanceBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteUpdateSubscriptionDataBillOnAcceptanceBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteUpdateSubscriptionDataBillOnAcceptanceBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteUpdateSubscriptionDataBillOnAcceptanceBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteUpdateSubscriptionDataBillOnAcceptanceBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Describes the period to bill for upon accepting the quote.
type QuoteUpdateSubscriptionDataBillOnAcceptanceParams struct {
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteUpdateSubscriptionDataBillOnAcceptanceBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteUpdateSubscriptionDataBillOnAcceptanceBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
}

// Configure billing schedule differently for individual subscription items.
type QuoteUpdateSubscriptionDataBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Details of a Quote line to start the bill period from.
type QuoteUpdateSubscriptionDataBillingScheduleBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteUpdateSubscriptionDataBillingScheduleBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteUpdateSubscriptionDataBillingScheduleBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteUpdateSubscriptionDataBillingScheduleBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteUpdateSubscriptionDataBillingScheduleBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteUpdateSubscriptionDataBillingScheduleBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteUpdateSubscriptionDataBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteUpdateSubscriptionDataBillingScheduleBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
type QuoteUpdateSubscriptionDataBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*QuoteUpdateSubscriptionDataBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteUpdateSubscriptionDataBillingScheduleBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteUpdateSubscriptionDataBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// If specified, the invoicing for the given billing cycle iterations will be processed when the quote is accepted. Cannot be used with `effective_date`.
type QuoteUpdateSubscriptionDataPrebillingParams struct {
	// This is used to determine the number of billing cycles to prebill.
	Iterations *int64 `form:"iterations" json:"iterations"`
}

// When creating a subscription or subscription schedule, the specified configuration data will be used. There must be at least one line item with a recurring price for a subscription or subscription schedule to be created. A subscription schedule is created if `subscription_data[effective_date]` is present and in the future, otherwise a subscription is created.
type QuoteUpdateSubscriptionDataParams struct {
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior *string `form:"billing_behavior" json:"billing_behavior,omitempty"`
	// When specified as `reset`, the subscription will always start a new billing period when the quote is accepted.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
	BillingSchedules []*QuoteUpdateSubscriptionDataBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Describes the period to bill for upon accepting the quote.
	BillOnAcceptance *QuoteUpdateSubscriptionDataBillOnAcceptanceParams `form:"bill_on_acceptance" json:"bill_on_acceptance,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// When creating a new subscription, the date of which the subscription schedule will start after the quote is accepted. When updating a subscription, the date of which the subscription will be updated using a subscription schedule. The special value `current_period_end` can be provided to update a subscription at the end of its current period. The `effective_date` is ignored if it is in the past when the quote is accepted.
	EffectiveDate                 *int64 `form:"effective_date" json:"effective_date,omitempty"`
	EffectiveDateCurrentPeriodEnd *bool  `form:"-"` // See custom AppendTo
	// Behavior of the subscription schedule and underlying subscription when it ends.
	EndBehavior *string `form:"end_behavior" json:"end_behavior,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that will set metadata on the subscription or subscription schedule when the quote is accepted. If a recurring price is included in `line_items`, this field will be passed to the resulting subscription's `metadata` field. If `subscription_data.effective_date` is used, this field will be passed to the resulting subscription schedule's `phases.metadata` field. Unlike object-level metadata, this field is declarative. Updates will clear prior values.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
	PhaseEffectiveAt *string `form:"phase_effective_at" json:"phase_effective_at,omitempty"`
	// If specified, the invoicing for the given billing cycle iterations will be processed when the quote is accepted. Cannot be used with `effective_date`.
	Prebilling *QuoteUpdateSubscriptionDataPrebillingParams `form:"prebilling" json:"prebilling,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations). When creating a subscription, valid values are `create_prorations` or `none`.
	//
	// When updating a subscription, valid values are `create_prorations`, `none`, or `always_invoice`.
	//
	// Passing `create_prorations` will cause proration invoice items to be created when applicable. These proration items will only be invoiced immediately under [certain conditions](https://docs.stripe.com/subscriptions/upgrading-downgrading#immediate-payment). In order to always invoice immediately for prorations, pass `always_invoice`.
	//
	// Prorations can be disabled by passing `none`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time.
	TrialPeriodDays *int64                                        `form:"trial_period_days" json:"trial_period_days,omitempty"`
	UnsetFields     []QuoteUpdateSubscriptionDataParamsUnsetField `form:"-" json:"-"`
}

// QuoteUpdateSubscriptionDataParamsUnsetField is the list of fields that can be cleared/unset on QuoteUpdateSubscriptionDataParams.
type QuoteUpdateSubscriptionDataParamsUnsetField string

const (
	QuoteUpdateSubscriptionDataParamsUnsetFieldBillOnAcceptance   QuoteUpdateSubscriptionDataParamsUnsetField = "bill_on_acceptance"
	QuoteUpdateSubscriptionDataParamsUnsetFieldBillingCycleAnchor QuoteUpdateSubscriptionDataParamsUnsetField = "billing_cycle_anchor"
	QuoteUpdateSubscriptionDataParamsUnsetFieldBillingSchedules   QuoteUpdateSubscriptionDataParamsUnsetField = "billing_schedules"
	QuoteUpdateSubscriptionDataParamsUnsetFieldDescription        QuoteUpdateSubscriptionDataParamsUnsetField = "description"
	QuoteUpdateSubscriptionDataParamsUnsetFieldEffectiveDate      QuoteUpdateSubscriptionDataParamsUnsetField = "effective_date"
	QuoteUpdateSubscriptionDataParamsUnsetFieldPrebilling         QuoteUpdateSubscriptionDataParamsUnsetField = "prebilling"
	QuoteUpdateSubscriptionDataParamsUnsetFieldTrialPeriodDays    QuoteUpdateSubscriptionDataParamsUnsetField = "trial_period_days"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteUpdateSubscriptionDataParams) AddUnsetField(field QuoteUpdateSubscriptionDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteUpdateSubscriptionDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// AppendTo implements custom encoding logic for QuoteUpdateSubscriptionDataParams.
func (p *QuoteUpdateSubscriptionDataParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.EffectiveDateCurrentPeriodEnd) {
		body.Add(form.FormatKey(append(keyParts, "effective_date")), "current_period_end")
	}
}

// Whether the override applies to an existing Subscription Schedule or a new Subscription Schedule.
type QuoteUpdateSubscriptionDataOverrideAppliesToParams struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference *string `form:"new_reference" json:"new_reference,omitempty"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule *string `form:"subscription_schedule" json:"subscription_schedule,omitempty"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type *string `form:"type" json:"type"`
}

// Details of a Quote line to start the bill period from.
type QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Describes the period to bill for upon accepting the quote.
type QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceParams struct {
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
}

// Configure billing schedule differently for individual subscription items.
type QuoteUpdateSubscriptionDataOverrideBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Details of a Quote line to start the bill period from.
type QuoteUpdateSubscriptionDataOverrideBillingScheduleBillFromLineStartsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteUpdateSubscriptionDataOverrideBillingScheduleBillFromParams struct {
	// Details of a Quote line to start the bill period from.
	LineStartsAt *QuoteUpdateSubscriptionDataOverrideBillingScheduleBillFromLineStartsAtParams `form:"line_starts_at" json:"line_starts_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_from` time.
	Type *string `form:"type" json:"type"`
}

// Details of the duration over which to bill.
type QuoteUpdateSubscriptionDataOverrideBillingScheduleBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details of a Quote line item from which to bill until.
type QuoteUpdateSubscriptionDataOverrideBillingScheduleBillUntilLineEndsAtParams struct {
	// The ID of a quote line.
	ID *string `form:"id" json:"id,omitempty"`
	// The position of the previous quote line in the `lines` array after which this line should begin. Indexes start from 0 and must be less than the index of the current line in the array.
	Index *int64 `form:"index" json:"index,omitempty"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteUpdateSubscriptionDataOverrideBillingScheduleBillUntilParams struct {
	// Details of the duration over which to bill.
	Duration *QuoteUpdateSubscriptionDataOverrideBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// Details of a Quote line item from which to bill until.
	LineEndsAt *QuoteUpdateSubscriptionDataOverrideBillingScheduleBillUntilLineEndsAtParams `form:"line_ends_at" json:"line_ends_at,omitempty"`
	// A precise Unix timestamp.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of method to specify the `bill_until` time.
	Type *string `form:"type" json:"type"`
}

// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
type QuoteUpdateSubscriptionDataOverrideBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*QuoteUpdateSubscriptionDataOverrideBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteUpdateSubscriptionDataOverrideBillingScheduleBillFromParams `form:"bill_from" json:"bill_from,omitempty"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteUpdateSubscriptionDataOverrideBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// List representing overrides for `subscription_data` configurations for specific subscription schedules.
type QuoteUpdateSubscriptionDataOverrideParams struct {
	// Whether the override applies to an existing Subscription Schedule or a new Subscription Schedule.
	AppliesTo *QuoteUpdateSubscriptionDataOverrideAppliesToParams `form:"applies_to" json:"applies_to"`
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior *string `form:"billing_behavior" json:"billing_behavior,omitempty"`
	// Billing schedules that will be applied to the subscription or subscription schedule created when the quote is accepted.
	BillingSchedules []*QuoteUpdateSubscriptionDataOverrideBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Describes the period to bill for upon accepting the quote.
	BillOnAcceptance *QuoteUpdateSubscriptionDataOverrideBillOnAcceptanceParams `form:"bill_on_acceptance" json:"bill_on_acceptance,omitempty"`
	// The customer the Subscription Data override applies to.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// Behavior of the subscription schedule and underlying subscription when it ends.
	EndBehavior *string `form:"end_behavior" json:"end_behavior,omitempty"`
	// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
	PhaseEffectiveAt *string `form:"phase_effective_at" json:"phase_effective_at,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations). When creating a subscription, valid values are `create_prorations` or `none`.
	//
	// When updating a subscription, valid values are `create_prorations`, `none`, or `always_invoice`.
	//
	// Passing `create_prorations` will cause proration invoice items to be created when applicable. These proration items will only be invoiced immediately under [certain conditions](https://docs.stripe.com/subscriptions/upgrading-downgrading#immediate-payment). In order to always invoice immediately for prorations, pass `always_invoice`.
	//
	// Prorations can be disabled by passing `none`.
	ProrationBehavior *string                                               `form:"proration_behavior" json:"proration_behavior,omitempty"`
	UnsetFields       []QuoteUpdateSubscriptionDataOverrideParamsUnsetField `form:"-" json:"-"`
}

// QuoteUpdateSubscriptionDataOverrideParamsUnsetField is the list of fields that can be cleared/unset on QuoteUpdateSubscriptionDataOverrideParams.
type QuoteUpdateSubscriptionDataOverrideParamsUnsetField string

const (
	QuoteUpdateSubscriptionDataOverrideParamsUnsetFieldBillOnAcceptance QuoteUpdateSubscriptionDataOverrideParamsUnsetField = "bill_on_acceptance"
	QuoteUpdateSubscriptionDataOverrideParamsUnsetFieldDescription      QuoteUpdateSubscriptionDataOverrideParamsUnsetField = "description"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteUpdateSubscriptionDataOverrideParams) AddUnsetField(field QuoteUpdateSubscriptionDataOverrideParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The data with which to automatically create a Transfer for each of the invoices.
type QuoteUpdateTransferDataParams struct {
	// The amount that will be transferred automatically when the invoice is paid. If no amount is set, the full amount is transferred. There cannot be any line items with recurring prices when using this field.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination. There must be at least 1 line item with a recurring price to use this field.
	AmountPercent *float64 `form:"amount_percent" json:"amount_percent,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// A quote models prices and services for a customer.
type QuoteUpdateParams struct {
	Params `form:"*"`
	// Set to true to allow quote lines to have `starts_at` in the past if collection is paused between `starts_at` and now.
	AllowBackdatedLines *bool `form:"allow_backdated_lines" json:"allow_backdated_lines,omitempty"`
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account. There cannot be any line items with recurring prices when using this field.
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. There must be at least 1 line item with a recurring price to use this field.
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
	// Settings for automatic tax lookup for this quote and resulting invoices and subscriptions.
	AutomaticTax *QuoteUpdateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay invoices at the end of the subscription cycle or at invoice finalization using the default payment method attached to the subscription or customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// The customer for which this quote belongs to. A customer is required before finalizing the quote. Once specified, it cannot be changed.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The account for which this quote belongs to. A customer or account is required before finalizing the quote. Once specified, it cannot be changed.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// The tax rates that will apply to any line item that does not have `tax_rates` set.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// A description that will be displayed on the quote PDF.
	Description *string `form:"description" json:"description,omitempty"`
	// The discounts applied to the quote.
	Discounts []*QuoteUpdateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A future timestamp on which the quote will be canceled if in `open` or `draft` status. Measured in seconds since the Unix epoch.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
	// A footer that will be displayed on the quote PDF.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// A header that will be displayed on the quote PDF.
	Header *string `form:"header" json:"header,omitempty"`
	// All invoices will be billed using the specified settings.
	InvoiceSettings *QuoteUpdateInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// A list of line items the customer is being quoted for. Each line item includes information about the product, the quantity, and the resulting cost.
	LineItems []*QuoteUpdateLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// A list of [quote lines](https://docs.stripe.com/api/quote_lines) on the quote. These lines describe changes, in the order provided, that will be used to create new subscription schedules or update existing subscription schedules when the quote is accepted.
	Lines []*QuoteUpdateLineParams `form:"lines" json:"lines,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The account on behalf of which to charge.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// When creating a subscription or subscription schedule, the specified configuration data will be used. There must be at least one line item with a recurring price for a subscription or subscription schedule to be created. A subscription schedule is created if `subscription_data[effective_date]` is present and in the future, otherwise a subscription is created.
	SubscriptionData *QuoteUpdateSubscriptionDataParams `form:"subscription_data" json:"subscription_data,omitempty"`
	// List representing overrides for `subscription_data` configurations for specific subscription schedules.
	SubscriptionDataOverrides []*QuoteUpdateSubscriptionDataOverrideParams `form:"subscription_data_overrides" json:"subscription_data_overrides,omitempty"`
	// The data with which to automatically create a Transfer for each of the invoices.
	TransferData *QuoteUpdateTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	UnsetFields  []QuoteUpdateParamsUnsetField  `form:"-" json:"-"`
}

// QuoteUpdateParamsUnsetField is the list of fields that can be cleared/unset on QuoteUpdateParams.
type QuoteUpdateParamsUnsetField string

const (
	QuoteUpdateParamsUnsetFieldApplicationFeeAmount      QuoteUpdateParamsUnsetField = "application_fee_amount"
	QuoteUpdateParamsUnsetFieldApplicationFeePercent     QuoteUpdateParamsUnsetField = "application_fee_percent"
	QuoteUpdateParamsUnsetFieldDefaultTaxRates           QuoteUpdateParamsUnsetField = "default_tax_rates"
	QuoteUpdateParamsUnsetFieldDescription               QuoteUpdateParamsUnsetField = "description"
	QuoteUpdateParamsUnsetFieldDiscounts                 QuoteUpdateParamsUnsetField = "discounts"
	QuoteUpdateParamsUnsetFieldFooter                    QuoteUpdateParamsUnsetField = "footer"
	QuoteUpdateParamsUnsetFieldHeader                    QuoteUpdateParamsUnsetField = "header"
	QuoteUpdateParamsUnsetFieldOnBehalfOf                QuoteUpdateParamsUnsetField = "on_behalf_of"
	QuoteUpdateParamsUnsetFieldSubscriptionDataOverrides QuoteUpdateParamsUnsetField = "subscription_data_overrides"
	QuoteUpdateParamsUnsetFieldTransferData              QuoteUpdateParamsUnsetField = "transfer_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *QuoteUpdateParams) AddUnsetField(field QuoteUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *QuoteUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *QuoteUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type QuoteAutomaticTaxLiability struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type QuoteAutomaticTaxLiabilityType `json:"type"`
}
type QuoteAutomaticTax struct {
	// Automatically calculate taxes
	Enabled bool `json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *QuoteAutomaticTaxLiability `json:"liability"`
	// The tax provider powering automatic tax.
	Provider string `json:"provider"`
	// The status of the most recent automated tax calculation for this quote.
	Status QuoteAutomaticTaxStatus `json:"status"`
}

// When `status` is `failed`, provides details about the quote reestimation failure.
type QuoteComputedLastReestimationDetailsFailed struct {
	// The failure `code` is more granular than the `reason` provided and may correspond to a Stripe error code. For automation errors, this field is one of: `reverse_api_failure`, `reverse_api_deadline_exceeeded`, or `reverse_api_response_validation_error`, which are Stripe error codes and map to the error `message` field.
	FailureCode string `json:"failure_code"`
	// Information derived from the `failure_code` or a freeform message that explains the error as a human-readable English string. For example, "margin ID is not a valid ID".
	Message string `json:"message"`
	// The reason the reestimation failed.
	Reason QuoteComputedLastReestimationDetailsFailedReason `json:"reason"`
}

// Details of the most recent reestimate of the quote's preview schedules and upcoming invoices, including the status of Stripe's calculation.
type QuoteComputedLastReestimationDetails struct {
	// When `status` is `failed`, provides details about the quote reestimation failure.
	Failed *QuoteComputedLastReestimationDetailsFailed `json:"failed"`
	// Latest status of the reestimation.
	Status QuoteComputedLastReestimationDetailsStatus `json:"status"`
}

// The aggregated discounts.
type QuoteComputedRecurringTotalDetailsBreakdownDiscount struct {
	// The amount discounted.
	Amount int64 `json:"amount"`
	// A discount represents the actual application of a [coupon](https://docs.stripe.com/api#coupons) or [promotion code](https://docs.stripe.com/api#promotion_codes).
	// It contains information about when the discount began, when it will end, and what it is applied to.
	//
	// Related guide: [Applying discounts to subscriptions](https://docs.stripe.com/billing/subscriptions/discounts)
	Discount *Discount `json:"discount"`
}

// The aggregated tax amounts by rate.
type QuoteComputedRecurringTotalDetailsBreakdownTax struct {
	// Amount of tax applied for this rate.
	Amount int64 `json:"amount"`
	// Tax rates can be applied to [invoices](https://docs.stripe.com/invoicing/taxes/tax-rates), [subscriptions](https://docs.stripe.com/billing/taxes/tax-rates) and [Checkout Sessions](https://docs.stripe.com/payments/checkout/use-manual-tax-rates) to collect tax.
	//
	// Related guide: [Tax rates](https://docs.stripe.com/billing/taxes/tax-rates)
	Rate *TaxRate `json:"rate"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
}
type QuoteComputedRecurringTotalDetailsBreakdown struct {
	// The aggregated discounts.
	Discounts []*QuoteComputedRecurringTotalDetailsBreakdownDiscount `json:"discounts"`
	// The aggregated tax amounts by rate.
	Taxes []*QuoteComputedRecurringTotalDetailsBreakdownTax `json:"taxes"`
}
type QuoteComputedRecurringTotalDetails struct {
	// This is the sum of all the discounts.
	AmountDiscount int64 `json:"amount_discount"`
	// This is the sum of all the shipping amounts.
	AmountShipping int64 `json:"amount_shipping"`
	// This is the sum of all the tax amounts.
	AmountTax int64                                        `json:"amount_tax"`
	Breakdown *QuoteComputedRecurringTotalDetailsBreakdown `json:"breakdown,omitempty"`
}

// The definitive totals and line items the customer will be charged on a recurring basis. Takes into account the line items with recurring prices and discounts with `duration=forever` coupons only. Defaults to `null` if no inputted line items with recurring prices.
type QuoteComputedRecurring struct {
	// Total before any discounts or taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total after discounts and taxes are applied.
	AmountTotal int64 `json:"amount_total"`
	// The frequency at which a subscription is billed. One of `day`, `week`, `month` or `year`.
	Interval QuoteComputedRecurringInterval `json:"interval"`
	// The number of intervals (specified in the `interval` attribute) between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months.
	IntervalCount int64                               `json:"interval_count"`
	TotalDetails  *QuoteComputedRecurringTotalDetails `json:"total_details"`
}

// The aggregated discounts.
type QuoteComputedUpfrontTotalDetailsBreakdownDiscount struct {
	// The amount discounted.
	Amount int64 `json:"amount"`
	// A discount represents the actual application of a [coupon](https://docs.stripe.com/api#coupons) or [promotion code](https://docs.stripe.com/api#promotion_codes).
	// It contains information about when the discount began, when it will end, and what it is applied to.
	//
	// Related guide: [Applying discounts to subscriptions](https://docs.stripe.com/billing/subscriptions/discounts)
	Discount *Discount `json:"discount"`
}

// The aggregated tax amounts by rate.
type QuoteComputedUpfrontTotalDetailsBreakdownTax struct {
	// Amount of tax applied for this rate.
	Amount int64 `json:"amount"`
	// Tax rates can be applied to [invoices](https://docs.stripe.com/invoicing/taxes/tax-rates), [subscriptions](https://docs.stripe.com/billing/taxes/tax-rates) and [Checkout Sessions](https://docs.stripe.com/payments/checkout/use-manual-tax-rates) to collect tax.
	//
	// Related guide: [Tax rates](https://docs.stripe.com/billing/taxes/tax-rates)
	Rate *TaxRate `json:"rate"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
}
type QuoteComputedUpfrontTotalDetailsBreakdown struct {
	// The aggregated discounts.
	Discounts []*QuoteComputedUpfrontTotalDetailsBreakdownDiscount `json:"discounts"`
	// The aggregated tax amounts by rate.
	Taxes []*QuoteComputedUpfrontTotalDetailsBreakdownTax `json:"taxes"`
}
type QuoteComputedUpfrontTotalDetails struct {
	// This is the sum of all the discounts.
	AmountDiscount int64 `json:"amount_discount"`
	// This is the sum of all the shipping amounts.
	AmountShipping int64 `json:"amount_shipping"`
	// This is the sum of all the tax amounts.
	AmountTax int64                                      `json:"amount_tax"`
	Breakdown *QuoteComputedUpfrontTotalDetailsBreakdown `json:"breakdown,omitempty"`
}
type QuoteComputedUpfront struct {
	// Total before any discounts or taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total after discounts and taxes are applied.
	AmountTotal int64 `json:"amount_total"`
	// The line items that will appear on the next invoice after this quote is accepted. This does not include pending invoice items that exist on the customer but may still be included in the next invoice.
	LineItems    *LineItemList                     `json:"line_items,omitempty"`
	TotalDetails *QuoteComputedUpfrontTotalDetails `json:"total_details"`
}
type QuoteComputed struct {
	// Details of the most recent reestimate of the quote's preview schedules and upcoming invoices, including the status of Stripe's calculation.
	LastReestimationDetails *QuoteComputedLastReestimationDetails `json:"last_reestimation_details,omitempty"`
	// The definitive totals and line items the customer will be charged on a recurring basis. Takes into account the line items with recurring prices and discounts with `duration=forever` coupons only. Defaults to `null` if no inputted line items with recurring prices.
	Recurring *QuoteComputedRecurring `json:"recurring"`
	// The time at which the quote's estimated schedules and upcoming invoices were generated.
	UpdatedAt int64                 `json:"updated_at,omitempty"`
	Upfront   *QuoteComputedUpfront `json:"upfront"`
}

// Details of the quote that was cloned. See the [cloning documentation](https://docs.stripe.com/quotes/clone) for more details.
type QuoteFromQuote struct {
	// Whether this quote is a revision of a different quote.
	IsRevision bool `json:"is_revision"`
	// The quote that was cloned.
	Quote *Quote `json:"quote"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type QuoteInvoiceSettingsCustomField struct {
	// The name of the custom field.
	Name string `json:"name"`
	// The value of the custom field.
	Value string `json:"value"`
}
type QuoteInvoiceSettingsIssuer struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type QuoteInvoiceSettingsIssuerType `json:"type"`
}
type QuoteInvoiceSettings struct {
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*QuoteInvoiceSettingsCustomField `json:"custom_fields"`
	// Number of days within which a customer must pay invoices generated by this quote. This value will be `null` for quotes where `collection_method=charge_automatically`.
	DaysUntilDue int64 `json:"days_until_due"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Footer to be displayed on the invoice.
	Footer string                      `json:"footer"`
	Issuer *QuoteInvoiceSettingsIssuer `json:"issuer"`
}
type QuoteStatusDetailsCanceled struct {
	// The reason this quote was marked as canceled.
	Reason QuoteStatusDetailsCanceledReason `json:"reason"`
	// Time at which the quote was marked as canceled. Measured in seconds since the Unix epoch.
	TransitionedAt int64 `json:"transitioned_at"`
}

// The IDs of the lines that are invalid if the stale reason type is `lines_invalid`.
type QuoteStatusDetailsStaleLastReasonLinesInvalid struct {
	// The timestamp at which the lines were marked as invalid.
	InvalidAt int64 `json:"invalid_at"`
	// The list of lines that became invalid at the given timestamp.
	Lines []string `json:"lines"`
}
type QuoteStatusDetailsStaleLastReasonSubscriptionChanged struct {
	// The subscription's state before the quote was marked as stale.
	PreviousSubscription *Subscription `json:"previous_subscription"`
}
type QuoteStatusDetailsStaleLastReasonSubscriptionScheduleChanged struct {
	// The subscription schedule's state before the quote was marked as stale.
	PreviousSubscriptionSchedule *SubscriptionSchedule `json:"previous_subscription_schedule"`
}

// The most recent reason this quote was marked as stale.
type QuoteStatusDetailsStaleLastReason struct {
	// The ID of the line that is invalid if the stale reason type is `line_invalid`.
	LineInvalid string `json:"line_invalid,omitempty"`
	// The IDs of the lines that are invalid if the stale reason type is `lines_invalid`.
	LinesInvalid []*QuoteStatusDetailsStaleLastReasonLinesInvalid `json:"lines_invalid,omitempty"`
	// The user supplied mark stale reason.
	MarkedStale string `json:"marked_stale,omitempty"`
	// The ID of the subscription that was canceled.
	SubscriptionCanceled string                                                `json:"subscription_canceled,omitempty"`
	SubscriptionChanged  *QuoteStatusDetailsStaleLastReasonSubscriptionChanged `json:"subscription_changed,omitempty"`
	// The ID of the subscription that was expired.
	SubscriptionExpired string `json:"subscription_expired,omitempty"`
	// The ID of the subscription schedule that was canceled.
	SubscriptionScheduleCanceled string                                                        `json:"subscription_schedule_canceled,omitempty"`
	SubscriptionScheduleChanged  *QuoteStatusDetailsStaleLastReasonSubscriptionScheduleChanged `json:"subscription_schedule_changed,omitempty"`
	// The ID of the subscription schedule that was released.
	SubscriptionScheduleReleased string `json:"subscription_schedule_released,omitempty"`
	// The reason the quote was marked as stale.
	Type QuoteStatusDetailsStaleLastReasonType `json:"type"`
}
type QuoteStatusDetailsStale struct {
	// Time at which the quote expires. Measured in seconds since the Unix epoch.
	ExpiresAt int64 `json:"expires_at"`
	// The most recent reason this quote was marked as stale.
	LastReason *QuoteStatusDetailsStaleLastReason `json:"last_reason"`
	// Time at which the stale reason was updated. Measured in seconds since the Unix epoch.
	LastUpdatedAt int64 `json:"last_updated_at"`
	// Time at which the quote was marked as stale. Measured in seconds since the Unix epoch.
	TransitionedAt int64 `json:"transitioned_at"`
}

// Details on when and why a quote has been marked as stale or canceled.
type QuoteStatusDetails struct {
	Canceled *QuoteStatusDetailsCanceled `json:"canceled,omitempty"`
	Stale    *QuoteStatusDetailsStale    `json:"stale,omitempty"`
}
type QuoteStatusTransitions struct {
	// The time that the quote was accepted. Measured in seconds since Unix epoch.
	AcceptedAt int64 `json:"accepted_at"`
	// The time that the quote was canceled. Measured in seconds since Unix epoch.
	CanceledAt int64 `json:"canceled_at"`
	// The time that the quote was finalized. Measured in seconds since Unix epoch.
	FinalizedAt int64 `json:"finalized_at"`
}

// The timestamp the given line starts at.
type QuoteSubscriptionDataBillOnAcceptanceBillFromLineStartsAt struct {
	// Unique identifier for the object.
	ID string `json:"id"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteSubscriptionDataBillOnAcceptanceBillFrom struct {
	// The materialized time.
	Computed int64 `json:"computed"`
	// The timestamp the given line starts at.
	LineStartsAt *QuoteSubscriptionDataBillOnAcceptanceBillFromLineStartsAt `json:"line_starts_at"`
	// A precise Unix timestamp.
	Timestamp int64 `json:"timestamp"`
	// The type of method to specify the `bill_from` time.
	Type QuoteSubscriptionDataBillOnAcceptanceBillFromType `json:"type"`
}

// Time span for the quote line starting from the `starts_at` date.
type QuoteSubscriptionDataBillOnAcceptanceBillUntilDuration struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval QuoteSubscriptionDataBillOnAcceptanceBillUntilDurationInterval `json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount int64 `json:"interval_count"`
}

// The timestamp the given line ends at.
type QuoteSubscriptionDataBillOnAcceptanceBillUntilLineEndsAt struct {
	// Unique identifier for the object.
	ID string `json:"id"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteSubscriptionDataBillOnAcceptanceBillUntil struct {
	// The materialized time.
	Computed int64 `json:"computed"`
	// Time span for the quote line starting from the `starts_at` date.
	Duration *QuoteSubscriptionDataBillOnAcceptanceBillUntilDuration `json:"duration"`
	// The timestamp the given line ends at.
	LineEndsAt *QuoteSubscriptionDataBillOnAcceptanceBillUntilLineEndsAt `json:"line_ends_at"`
	// A precise Unix timestamp.
	Timestamp int64 `json:"timestamp"`
	// The type of method to specify the `bill_until` time.
	Type QuoteSubscriptionDataBillOnAcceptanceBillUntilType `json:"type"`
}

// Describes the period to bill for upon accepting the quote.
type QuoteSubscriptionDataBillOnAcceptance struct {
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteSubscriptionDataBillOnAcceptanceBillFrom `json:"bill_from"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteSubscriptionDataBillOnAcceptanceBillUntil `json:"bill_until"`
}
type QuoteSubscriptionDataBillingModeFlexible struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts QuoteSubscriptionDataBillingModeFlexibleProrationDiscounts `json:"proration_discounts,omitempty"`
}

// The billing mode of the quote.
type QuoteSubscriptionDataBillingMode struct {
	Flexible *QuoteSubscriptionDataBillingModeFlexible `json:"flexible,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	Type QuoteSubscriptionDataBillingModeType `json:"type"`
}

// Specifies which subscription items the billing schedule applies to.
type QuoteSubscriptionDataBillingScheduleAppliesTo struct {
	// The billing schedule will apply to the subscription item with the given price ID.
	Price *Price `json:"price"`
	// Controls which subscription items the billing schedule applies to.
	Type QuoteSubscriptionDataBillingScheduleAppliesToType `json:"type"`
}

// Lets you bill the period starting from a particular Quote line.
type QuoteSubscriptionDataBillingScheduleBillFromLineStartsAt struct {
	// Unique identifier for the object.
	ID string `json:"id"`
}

// Specifies the start of the billing period.
type QuoteSubscriptionDataBillingScheduleBillFrom struct {
	// The time the billing schedule applies from.
	ComputedTimestamp int64 `json:"computed_timestamp"`
	// Lets you bill the period starting from a particular Quote line.
	LineStartsAt *QuoteSubscriptionDataBillingScheduleBillFromLineStartsAt `json:"line_starts_at"`
	// Use a precise Unix timestamp for prebilling to start. Must be earlier than `bill_until`.
	Timestamp int64 `json:"timestamp"`
	// Describes how the billing schedule determines the start date. Possible values are `timestamp`, `relative`, `amendment_start`, `now`, `quote_acceptance_date`, `line_starts_at`, or `pause_collection_start`.
	Type QuoteSubscriptionDataBillingScheduleBillFromType `json:"type"`
}

// Specifies the billing period.
type QuoteSubscriptionDataBillingScheduleBillUntilDuration struct {
	// Specifies billing duration. Either `day`, `week`, `month` or `year`.
	Interval QuoteSubscriptionDataBillingScheduleBillUntilDurationInterval `json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount int64 `json:"interval_count"`
}

// Lets you bill the period ending at a particular Quote line.
type QuoteSubscriptionDataBillingScheduleBillUntilLineEndsAt struct {
	// Unique identifier for the object.
	ID string `json:"id"`
}
type QuoteSubscriptionDataBillingScheduleBillUntil struct {
	// The timestamp the billing schedule will apply until.
	ComputedTimestamp int64 `json:"computed_timestamp"`
	// Specifies the billing period.
	Duration *QuoteSubscriptionDataBillingScheduleBillUntilDuration `json:"duration"`
	// Lets you bill the period ending at a particular Quote line.
	LineEndsAt *QuoteSubscriptionDataBillingScheduleBillUntilLineEndsAt `json:"line_ends_at,omitempty"`
	// If specified, the billing schedule will apply until the specified timestamp.
	Timestamp int64 `json:"timestamp"`
	// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
	Type QuoteSubscriptionDataBillingScheduleBillUntilType `json:"type"`
}

// Billing schedules that will be applied to the subscription or subscription schedule created from this quote.
type QuoteSubscriptionDataBillingSchedule struct {
	// Specifies which subscription items the billing schedule applies to.
	AppliesTo []*QuoteSubscriptionDataBillingScheduleAppliesTo `json:"applies_to"`
	// Specifies the start of the billing period.
	BillFrom  *QuoteSubscriptionDataBillingScheduleBillFrom  `json:"bill_from,omitempty"`
	BillUntil *QuoteSubscriptionDataBillingScheduleBillUntil `json:"bill_until"`
	// Unique identifier for the billing schedule.
	Key string `json:"key"`
}

// If specified, the invoicing for the given billing cycle iterations will be processed when the quote is accepted. Cannot be used with `effective_date`.
type QuoteSubscriptionDataPrebilling struct {
	Iterations int64 `json:"iterations"`
}
type QuoteSubscriptionData struct {
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior QuoteSubscriptionDataBillingBehavior `json:"billing_behavior,omitempty"`
	// Whether the subscription will always start a new billing period when the quote is accepted.
	BillingCycleAnchor QuoteSubscriptionDataBillingCycleAnchor `json:"billing_cycle_anchor,omitempty"`
	// The billing mode of the quote.
	BillingMode *QuoteSubscriptionDataBillingMode `json:"billing_mode"`
	// Billing schedules that will be applied to the subscription or subscription schedule created from this quote.
	BillingSchedules []*QuoteSubscriptionDataBillingSchedule `json:"billing_schedules,omitempty"`
	// Describes the period to bill for upon accepting the quote.
	BillOnAcceptance *QuoteSubscriptionDataBillOnAcceptance `json:"bill_on_acceptance,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description string `json:"description"`
	// When creating a new subscription, the date of which the subscription schedule will start after the quote is accepted. This date is ignored if it is in the past when the quote is accepted. Measured in seconds since the Unix epoch.
	EffectiveDate int64 `json:"effective_date"`
	// Behavior of the subscription schedule and underlying subscription when it ends.
	EndBehavior QuoteSubscriptionDataEndBehavior `json:"end_behavior,omitempty"`
	// The id of the subscription that will be updated when the quote is accepted.
	FromSubscription *Subscription `json:"from_subscription,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that will set metadata on the subscription or subscription schedule when the quote is accepted. If a recurring price is included in `line_items`, this field will be passed to the resulting subscription's `metadata` field. If `subscription_data.effective_date` is used, this field will be passed to the resulting subscription schedule's `phases.metadata` field. Unlike object-level metadata, this field is declarative. Updates will clear prior values.
	Metadata map[string]string `json:"metadata"`
	// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
	PhaseEffectiveAt QuoteSubscriptionDataPhaseEffectiveAt `json:"phase_effective_at,omitempty"`
	// If specified, the invoicing for the given billing cycle iterations will be processed when the quote is accepted. Cannot be used with `effective_date`.
	Prebilling *QuoteSubscriptionDataPrebilling `json:"prebilling,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations) when the quote is accepted.
	ProrationBehavior QuoteSubscriptionDataProrationBehavior `json:"proration_behavior,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time.
	TrialPeriodDays int64 `json:"trial_period_days"`
}
type QuoteSubscriptionDataOverrideAppliesTo struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference string `json:"new_reference"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule string `json:"subscription_schedule"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type QuoteSubscriptionDataOverrideAppliesToType `json:"type"`
}

// The timestamp the given line starts at.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromLineStartsAt struct {
	// Unique identifier for the object.
	ID string `json:"id"`
}

// The start of the period to bill from when the Quote is accepted.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillFrom struct {
	// The materialized time.
	Computed int64 `json:"computed"`
	// The timestamp the given line starts at.
	LineStartsAt *QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromLineStartsAt `json:"line_starts_at"`
	// A precise Unix timestamp.
	Timestamp int64 `json:"timestamp"`
	// The type of method to specify the `bill_from` time.
	Type QuoteSubscriptionDataOverrideBillOnAcceptanceBillFromType `json:"type"`
}

// Time span for the quote line starting from the `starts_at` date.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDuration struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDurationInterval `json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount int64 `json:"interval_count"`
}

// The timestamp the given line ends at.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilLineEndsAt struct {
	// Unique identifier for the object.
	ID string `json:"id"`
}

// The end of the period to bill until when the Quote is accepted.
type QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntil struct {
	// The materialized time.
	Computed int64 `json:"computed"`
	// Time span for the quote line starting from the `starts_at` date.
	Duration *QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilDuration `json:"duration"`
	// The timestamp the given line ends at.
	LineEndsAt *QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilLineEndsAt `json:"line_ends_at"`
	// A precise Unix timestamp.
	Timestamp int64 `json:"timestamp"`
	// The type of method to specify the `bill_until` time.
	Type QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntilType `json:"type"`
}

// Describes the period to bill for upon accepting the quote.
type QuoteSubscriptionDataOverrideBillOnAcceptance struct {
	// The start of the period to bill from when the Quote is accepted.
	BillFrom *QuoteSubscriptionDataOverrideBillOnAcceptanceBillFrom `json:"bill_from"`
	// The end of the period to bill until when the Quote is accepted.
	BillUntil *QuoteSubscriptionDataOverrideBillOnAcceptanceBillUntil `json:"bill_until"`
}

// Specifies which subscription items the billing schedule applies to.
type QuoteSubscriptionDataOverrideBillingScheduleAppliesTo struct {
	// The billing schedule will apply to the subscription item with the given price ID.
	Price *Price `json:"price"`
	// Controls which subscription items the billing schedule applies to.
	Type QuoteSubscriptionDataOverrideBillingScheduleAppliesToType `json:"type"`
}

// Lets you bill the period starting from a particular Quote line.
type QuoteSubscriptionDataOverrideBillingScheduleBillFromLineStartsAt struct {
	// Unique identifier for the object.
	ID string `json:"id"`
}

// Specifies the start of the billing period.
type QuoteSubscriptionDataOverrideBillingScheduleBillFrom struct {
	// The time the billing schedule applies from.
	ComputedTimestamp int64 `json:"computed_timestamp"`
	// Lets you bill the period starting from a particular Quote line.
	LineStartsAt *QuoteSubscriptionDataOverrideBillingScheduleBillFromLineStartsAt `json:"line_starts_at"`
	// Use a precise Unix timestamp for prebilling to start. Must be earlier than `bill_until`.
	Timestamp int64 `json:"timestamp"`
	// Describes how the billing schedule determines the start date. Possible values are `timestamp`, `relative`, `amendment_start`, `now`, `quote_acceptance_date`, `line_starts_at`, or `pause_collection_start`.
	Type QuoteSubscriptionDataOverrideBillingScheduleBillFromType `json:"type"`
}

// Specifies the billing period.
type QuoteSubscriptionDataOverrideBillingScheduleBillUntilDuration struct {
	// Specifies billing duration. Either `day`, `week`, `month` or `year`.
	Interval QuoteSubscriptionDataOverrideBillingScheduleBillUntilDurationInterval `json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount int64 `json:"interval_count"`
}

// Lets you bill the period ending at a particular Quote line.
type QuoteSubscriptionDataOverrideBillingScheduleBillUntilLineEndsAt struct {
	// Unique identifier for the object.
	ID string `json:"id"`
}
type QuoteSubscriptionDataOverrideBillingScheduleBillUntil struct {
	// The timestamp the billing schedule will apply until.
	ComputedTimestamp int64 `json:"computed_timestamp"`
	// Specifies the billing period.
	Duration *QuoteSubscriptionDataOverrideBillingScheduleBillUntilDuration `json:"duration"`
	// Lets you bill the period ending at a particular Quote line.
	LineEndsAt *QuoteSubscriptionDataOverrideBillingScheduleBillUntilLineEndsAt `json:"line_ends_at,omitempty"`
	// If specified, the billing schedule will apply until the specified timestamp.
	Timestamp int64 `json:"timestamp"`
	// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
	Type QuoteSubscriptionDataOverrideBillingScheduleBillUntilType `json:"type"`
}

// Billing schedules that will be applied to the subscription or subscription schedule created from this quote.
type QuoteSubscriptionDataOverrideBillingSchedule struct {
	// Specifies which subscription items the billing schedule applies to.
	AppliesTo []*QuoteSubscriptionDataOverrideBillingScheduleAppliesTo `json:"applies_to"`
	// Specifies the start of the billing period.
	BillFrom  *QuoteSubscriptionDataOverrideBillingScheduleBillFrom  `json:"bill_from,omitempty"`
	BillUntil *QuoteSubscriptionDataOverrideBillingScheduleBillUntil `json:"bill_until"`
	// Unique identifier for the billing schedule.
	Key string `json:"key"`
}

// List representing overrides for `subscription_data` configurations for specific subscription schedules.
type QuoteSubscriptionDataOverride struct {
	AppliesTo *QuoteSubscriptionDataOverrideAppliesTo `json:"applies_to"`
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior QuoteSubscriptionDataOverrideBillingBehavior `json:"billing_behavior,omitempty"`
	// Billing schedules that will be applied to the subscription or subscription schedule created from this quote.
	BillingSchedules []*QuoteSubscriptionDataOverrideBillingSchedule `json:"billing_schedules,omitempty"`
	// Describes the period to bill for upon accepting the quote.
	BillOnAcceptance *QuoteSubscriptionDataOverrideBillOnAcceptance `json:"bill_on_acceptance,omitempty"`
	// The customer who received this quote. A customer is required to finalize the quote. Once specified, you can't change it.
	Customer string `json:"customer"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description string `json:"description"`
	// Behavior of the subscription schedule and underlying subscription when it ends.
	EndBehavior QuoteSubscriptionDataOverrideEndBehavior `json:"end_behavior,omitempty"`
	// Configures how the subscription schedule handles billing for phase transitions when the quote is accepted.
	PhaseEffectiveAt QuoteSubscriptionDataOverridePhaseEffectiveAt `json:"phase_effective_at,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/subscriptions/billing-cycle#prorations) when the quote is accepted.
	ProrationBehavior QuoteSubscriptionDataOverrideProrationBehavior `json:"proration_behavior,omitempty"`
}
type QuoteSubscriptionScheduleAppliesTo struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference string `json:"new_reference"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule string `json:"subscription_schedule"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type QuoteSubscriptionScheduleAppliesToType `json:"type"`
}

// The subscription schedule that was created or updated from this quote.
type QuoteSubscriptionSchedule struct {
	AppliesTo *QuoteSubscriptionScheduleAppliesTo `json:"applies_to"`
	// The subscription schedule that was created or updated from this quote.
	SubscriptionSchedule string `json:"subscription_schedule"`
}

// The aggregated discounts.
type QuoteTotalDetailsBreakdownDiscount struct {
	// The amount discounted.
	Amount int64 `json:"amount"`
	// A discount represents the actual application of a [coupon](https://docs.stripe.com/api#coupons) or [promotion code](https://docs.stripe.com/api#promotion_codes).
	// It contains information about when the discount began, when it will end, and what it is applied to.
	//
	// Related guide: [Applying discounts to subscriptions](https://docs.stripe.com/billing/subscriptions/discounts)
	Discount *Discount `json:"discount"`
}

// The aggregated tax amounts by rate.
type QuoteTotalDetailsBreakdownTax struct {
	// Amount of tax applied for this rate.
	Amount int64 `json:"amount"`
	// Tax rates can be applied to [invoices](https://docs.stripe.com/invoicing/taxes/tax-rates), [subscriptions](https://docs.stripe.com/billing/taxes/tax-rates) and [Checkout Sessions](https://docs.stripe.com/payments/checkout/use-manual-tax-rates) to collect tax.
	//
	// Related guide: [Tax rates](https://docs.stripe.com/billing/taxes/tax-rates)
	Rate *TaxRate `json:"rate"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason QuoteTotalDetailsBreakdownTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
}
type QuoteTotalDetailsBreakdown struct {
	// The aggregated discounts.
	Discounts []*QuoteTotalDetailsBreakdownDiscount `json:"discounts"`
	// The aggregated tax amounts by rate.
	Taxes []*QuoteTotalDetailsBreakdownTax `json:"taxes"`
}
type QuoteTotalDetails struct {
	// This is the sum of all the discounts.
	AmountDiscount int64 `json:"amount_discount"`
	// This is the sum of all the shipping amounts.
	AmountShipping int64 `json:"amount_shipping"`
	// This is the sum of all the tax amounts.
	AmountTax int64                       `json:"amount_tax"`
	Breakdown *QuoteTotalDetailsBreakdown `json:"breakdown,omitempty"`
}

// The account (if any) the payments will be attributed to for tax reporting, and where funds from each payment will be transferred to for each of the invoices.
type QuoteTransferData struct {
	// The amount in cents (or local equivalent) that will be transferred to the destination account when the invoice is paid. By default, the entire amount is transferred to the destination.
	Amount int64 `json:"amount"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount will be transferred to the destination.
	AmountPercent float64 `json:"amount_percent"`
	// The account where funds from the payment will be transferred to upon payment success.
	Destination *Account `json:"destination"`
}

// A Quote is a way to model prices that you'd like to provide to a customer.
// Once accepted, it will automatically create an invoice, subscription or subscription schedule.
type Quote struct {
	APIResource
	// Allow quote lines to have `starts_at` in the past if collection is paused between `starts_at` and now.
	AllowBackdatedLines bool `json:"allow_backdated_lines,omitempty"`
	// Total before any discounts or taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total after discounts and taxes are applied.
	AmountTotal int64 `json:"amount_total"`
	// ID of the Connect Application that created the quote.
	Application *Application `json:"application"`
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account. Only applicable if there are no line items with recurring prices on the quote.
	ApplicationFeeAmount int64 `json:"application_fee_amount"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. Only applicable if there are line items with recurring prices on the quote.
	ApplicationFeePercent float64            `json:"application_fee_percent"`
	AutomaticTax          *QuoteAutomaticTax `json:"automatic_tax"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay invoices at the end of the subscription cycle or on finalization using the default payment method attached to the subscription or customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`. Defaults to `charge_automatically`.
	CollectionMethod QuoteCollectionMethod `json:"collection_method"`
	Computed         *QuoteComputed        `json:"computed"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// The customer who received this quote. A customer is required to finalize the quote. Once specified, you can't change it.
	Customer *Customer `json:"customer"`
	// The account representing the customer who received this quote. A customer or account is required to finalize the quote. Once specified, you can't change it.
	CustomerAccount string `json:"customer_account"`
	// The tax rates applied to this quote.
	DefaultTaxRates []*TaxRate `json:"default_tax_rates,omitempty"`
	// A description that will be displayed on the quote PDF.
	Description string `json:"description"`
	// The discounts applied to this quote.
	Discounts []*Discount `json:"discounts"`
	// The date on which the quote will be canceled if in `open` or `draft` status. Measured in seconds since the Unix epoch.
	ExpiresAt int64 `json:"expires_at"`
	// A footer that will be displayed on the quote PDF.
	Footer string `json:"footer"`
	// Details of the quote that was cloned. See the [cloning documentation](https://docs.stripe.com/quotes/clone) for more details.
	FromQuote *QuoteFromQuote `json:"from_quote"`
	// A header that will be displayed on the quote PDF.
	Header string `json:"header"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// The invoice that was created from this quote.
	Invoice         *Invoice              `json:"invoice"`
	InvoiceSettings *QuoteInvoiceSettings `json:"invoice_settings"`
	// A list of items the customer is being quoted for.
	LineItems *LineItemList `json:"line_items,omitempty"`
	// A list of [quote lines](https://docs.stripe.com/api/quote_lines) on the quote. These lines describe changes, in the order provided, that will be used to create new subscription schedules or update existing subscription schedules when the quote is accepted.
	Lines []string `json:"lines,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// A unique number that identifies this particular quote. This number is assigned once the quote is [finalized](https://docs.stripe.com/quotes/overview#finalize).
	Number string `json:"number"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The account on behalf of which to charge. See the [Connect documentation](https://support.stripe.com/questions/sending-invoices-on-behalf-of-connected-accounts) for details.
	OnBehalfOf *Account `json:"on_behalf_of"`
	// The status of the quote.
	Status QuoteStatus `json:"status"`
	// Details on when and why a quote has been marked as stale or canceled.
	StatusDetails     *QuoteStatusDetails     `json:"status_details,omitempty"`
	StatusTransitions *QuoteStatusTransitions `json:"status_transitions"`
	// The subscription that was created or updated from this quote.
	Subscription     *Subscription          `json:"subscription"`
	SubscriptionData *QuoteSubscriptionData `json:"subscription_data"`
	// List representing overrides for `subscription_data` configurations for specific subscription schedules.
	SubscriptionDataOverrides []*QuoteSubscriptionDataOverride `json:"subscription_data_overrides,omitempty"`
	// The subscription schedule that was created or updated from this quote.
	SubscriptionSchedule *SubscriptionSchedule `json:"subscription_schedule"`
	// The subscription schedules that were created or updated from this quote.
	SubscriptionSchedules []*QuoteSubscriptionSchedule `json:"subscription_schedules,omitempty"`
	// ID of the test clock this quote belongs to.
	TestClock    *TestHelpersTestClock `json:"test_clock"`
	TotalDetails *QuoteTotalDetails    `json:"total_details"`
	// The account (if any) the payments will be attributed to for tax reporting, and where funds from each payment will be transferred to for each of the invoices.
	TransferData *QuoteTransferData `json:"transfer_data"`
}

// QuoteList is a list of Quotes as retrieved from a list endpoint.
type QuoteList struct {
	APIResource
	ListMeta
	Data []*Quote `json:"data"`
}

// UnmarshalJSON handles deserialization of a Quote.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (q *Quote) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		q.ID = id
		return nil
	}

	type quote Quote
	var v quote
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*q = Quote(v)
	return nil
}
