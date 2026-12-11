//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Describes whether the quote line is affecting a new schedule or an existing schedule.
type QuotePreviewSubscriptionScheduleAppliesToType string

// List of values that QuotePreviewSubscriptionScheduleAppliesToType can take
const (
	QuotePreviewSubscriptionScheduleAppliesToTypeNewReference         QuotePreviewSubscriptionScheduleAppliesToType = "new_reference"
	QuotePreviewSubscriptionScheduleAppliesToTypeSubscriptionSchedule QuotePreviewSubscriptionScheduleAppliesToType = "subscription_schedule"
)

// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
type QuotePreviewSubscriptionScheduleBillingBehavior string

// List of values that QuotePreviewSubscriptionScheduleBillingBehavior can take
const (
	QuotePreviewSubscriptionScheduleBillingBehaviorProrateOnNextPhase QuotePreviewSubscriptionScheduleBillingBehavior = "prorate_on_next_phase"
	QuotePreviewSubscriptionScheduleBillingBehaviorProrateUpFront     QuotePreviewSubscriptionScheduleBillingBehavior = "prorate_up_front"
)

// Controls how invoices and invoice items display proration amounts and discount amounts.
type QuotePreviewSubscriptionScheduleBillingModeFlexibleProrationDiscounts string

// List of values that QuotePreviewSubscriptionScheduleBillingModeFlexibleProrationDiscounts can take
const (
	QuotePreviewSubscriptionScheduleBillingModeFlexibleProrationDiscountsIncluded QuotePreviewSubscriptionScheduleBillingModeFlexibleProrationDiscounts = "included"
	QuotePreviewSubscriptionScheduleBillingModeFlexibleProrationDiscountsItemized QuotePreviewSubscriptionScheduleBillingModeFlexibleProrationDiscounts = "itemized"
)

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type QuotePreviewSubscriptionScheduleBillingModeType string

// List of values that QuotePreviewSubscriptionScheduleBillingModeType can take
const (
	QuotePreviewSubscriptionScheduleBillingModeTypeClassic  QuotePreviewSubscriptionScheduleBillingModeType = "classic"
	QuotePreviewSubscriptionScheduleBillingModeTypeFlexible QuotePreviewSubscriptionScheduleBillingModeType = "flexible"
)

// Controls which subscription items the billing schedule applies to.
type QuotePreviewSubscriptionScheduleBillingScheduleAppliesToType string

// List of values that QuotePreviewSubscriptionScheduleBillingScheduleAppliesToType can take
const (
	QuotePreviewSubscriptionScheduleBillingScheduleAppliesToTypePrice QuotePreviewSubscriptionScheduleBillingScheduleAppliesToType = "price"
)

// Specifies billing duration. Either `day`, `week`, `month` or `year`.
type QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationInterval string

// List of values that QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationInterval can take
const (
	QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationIntervalDay   QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationInterval = "day"
	QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationIntervalMonth QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationInterval = "month"
	QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationIntervalWeek  QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationInterval = "week"
	QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationIntervalYear  QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationInterval = "year"
)

// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
type QuotePreviewSubscriptionScheduleBillingScheduleBillUntilType string

// List of values that QuotePreviewSubscriptionScheduleBillingScheduleBillUntilType can take
const (
	QuotePreviewSubscriptionScheduleBillingScheduleBillUntilTypeDuration  QuotePreviewSubscriptionScheduleBillingScheduleBillUntilType = "duration"
	QuotePreviewSubscriptionScheduleBillingScheduleBillUntilTypeTimestamp QuotePreviewSubscriptionScheduleBillingScheduleBillUntilType = "timestamp"
)

// If Stripe disabled automatic tax, this enum describes why.
type QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxDisabledReason string

// List of values that QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxDisabledReason can take
const (
	QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxDisabledReasonRequiresLocationInputs QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxDisabledReason = "requires_location_inputs"
)

// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
type QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsSource string

// List of values that QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsSource can take
const (
	QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsSourceExplicit                    QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsSource = "explicit"
	QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsSourceManagedPayments             QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsSource = "managed_payments"
	QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsSourceTaxIntegrationConfiguration QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsSource = "tax_integration_configuration"
)

// Type of the account referenced.
type QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiabilityType string

// List of values that QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiabilityType can take
const (
	QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiabilityTypeAccount     QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiabilityType = "account"
	QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiabilityTypeApplication QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiabilityType = "application"
	QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiabilityTypeSelf        QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiabilityType = "self"
)

// Possible values are `phase_start` or `automatic`. If `phase_start` then billing cycle anchor of the subscription is set to the start of the phase when entering the phase. If `automatic` then the billing cycle anchor is automatically modified as needed when entering the phase. For more information, see the billing cycle [documentation](https://docs.stripe.com/billing/subscriptions/billing-cycle).
type QuotePreviewSubscriptionScheduleDefaultSettingsBillingCycleAnchor string

// List of values that QuotePreviewSubscriptionScheduleDefaultSettingsBillingCycleAnchor can take
const (
	QuotePreviewSubscriptionScheduleDefaultSettingsBillingCycleAnchorAutomatic  QuotePreviewSubscriptionScheduleDefaultSettingsBillingCycleAnchor = "automatic"
	QuotePreviewSubscriptionScheduleDefaultSettingsBillingCycleAnchorPhaseStart QuotePreviewSubscriptionScheduleDefaultSettingsBillingCycleAnchor = "phase_start"
)

// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay the underlying subscription at the end of each billing cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`.
type QuotePreviewSubscriptionScheduleDefaultSettingsCollectionMethod string

// List of values that QuotePreviewSubscriptionScheduleDefaultSettingsCollectionMethod can take
const (
	QuotePreviewSubscriptionScheduleDefaultSettingsCollectionMethodChargeAutomatically QuotePreviewSubscriptionScheduleDefaultSettingsCollectionMethod = "charge_automatically"
	QuotePreviewSubscriptionScheduleDefaultSettingsCollectionMethodSendInvoice         QuotePreviewSubscriptionScheduleDefaultSettingsCollectionMethod = "send_invoice"
)

// Type of the account referenced.
type QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuerType string

// List of values that QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuerType can take
const (
	QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuerTypeAccount     QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuerType = "account"
	QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuerTypeApplication QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuerType = "application"
	QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuerTypeSelf        QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuerType = "self"
)

// Configures how the subscription schedule handles billing for phase transitions. Possible values are `phase_start` (default) or `billing_period_start`. `phase_start` bills based on the current state of the subscription, ignoring changes scheduled in future phases. `billing_period_start` bills predictively for upcoming phase transitions within the current billing cycle, including pricing changes and service period adjustments that will occur before the next invoice.
type QuotePreviewSubscriptionScheduleDefaultSettingsPhaseEffectiveAt string

// List of values that QuotePreviewSubscriptionScheduleDefaultSettingsPhaseEffectiveAt can take
const (
	QuotePreviewSubscriptionScheduleDefaultSettingsPhaseEffectiveAtBillingPeriodStart QuotePreviewSubscriptionScheduleDefaultSettingsPhaseEffectiveAt = "billing_period_start"
	QuotePreviewSubscriptionScheduleDefaultSettingsPhaseEffectiveAtPhaseStart         QuotePreviewSubscriptionScheduleDefaultSettingsPhaseEffectiveAt = "phase_start"
)

// Behavior of the subscription schedule and underlying subscription when it ends. Possible values are `release` or `cancel` with the default being `release`. `release` will end the subscription schedule and keep the underlying subscription running. `cancel` will end the subscription schedule and cancel the underlying subscription.
type QuotePreviewSubscriptionScheduleEndBehavior string

// List of values that QuotePreviewSubscriptionScheduleEndBehavior can take
const (
	QuotePreviewSubscriptionScheduleEndBehaviorCancel  QuotePreviewSubscriptionScheduleEndBehavior = "cancel"
	QuotePreviewSubscriptionScheduleEndBehaviorNone    QuotePreviewSubscriptionScheduleEndBehavior = "none"
	QuotePreviewSubscriptionScheduleEndBehaviorRelease QuotePreviewSubscriptionScheduleEndBehavior = "release"
	QuotePreviewSubscriptionScheduleEndBehaviorRenew   QuotePreviewSubscriptionScheduleEndBehavior = "renew"
)

// The type of error encountered by the price migration.
type QuotePreviewSubscriptionScheduleLastPriceMigrationErrorType string

// List of values that QuotePreviewSubscriptionScheduleLastPriceMigrationErrorType can take
const (
	QuotePreviewSubscriptionScheduleLastPriceMigrationErrorTypePriceUniquenessViolation QuotePreviewSubscriptionScheduleLastPriceMigrationErrorType = "price_uniqueness_violation"
)

// The type of outstanding usage billing behavior.
type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForOutstandingUsageThroughType string

// List of values that QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForOutstandingUsageThroughType can take
const (
	QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForOutstandingUsageThroughTypeNone    QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForOutstandingUsageThroughType = "none"
	QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForOutstandingUsageThroughTypePauseAt QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForOutstandingUsageThroughType = "pause_at"
)

// The type of unused time credit behavior.
type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFromType string

// List of values that QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFromType can take
const (
	QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFromTypeItemCurrentPeriodStart QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFromType = "item_current_period_start"
	QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFromTypeNone                   QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFromType = "none"
	QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFromTypePauseAt                QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFromType = "pause_at"
)

// Determines how to handle debits and credits when pausing.
type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsInvoicingBehavior string

// List of values that QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsInvoicingBehavior can take
const (
	QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsInvoicingBehaviorInvoice            QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsInvoicingBehavior = "invoice"
	QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsInvoicingBehaviorPendingInvoiceItem QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsInvoicingBehavior = "pending_invoice_item"
)

// The type of pause settings.
type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsType string

// List of values that QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsType can take
const (
	QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsTypeSubscription QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsType = "subscription"
)

// The lifecycle state of the pause operation.
type QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusType string

// List of values that QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusType can take
const (
	QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusTypeError     QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusType = "error"
	QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusTypeScheduled QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusType = "scheduled"
	QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusTypeSucceeded QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusType = "succeeded"
)

// The billing cycle anchor that applies when the subscription is resumed.
type QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsBillingCycleAnchor string

// List of values that QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsBillingCycleAnchor can take
const (
	QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsBillingCycleAnchorResumeAt  QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsBillingCycleAnchor = "resume_at"
	QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsBillingCycleAnchorUnchanged QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsBillingCycleAnchor = "unchanged"
)

// Controls whether Stripe attempts payment on the resumption invoice and how that affects the subscription's status.
type QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsPaymentBehavior string

// List of values that QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsPaymentBehavior can take
const (
	QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsPaymentBehaviorResumeOnPaymentAttempt QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsPaymentBehavior = "resume_on_payment_attempt"
	QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsPaymentBehaviorResumeOnPaymentSuccess QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsPaymentBehavior = "resume_on_payment_success"
)

// Determines how to handle prorations resulting from the billing_cycle_anchor change on resume.
type QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsProrationBehavior string

// List of values that QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsProrationBehavior can take
const (
	QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsProrationBehaviorAlwaysInvoice    QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsProrationBehavior = "always_invoice"
	QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsProrationBehaviorCreateProrations QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsProrationBehavior = "create_prorations"
	QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsProrationBehaviorNone             QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsProrationBehavior = "none"
)

// The lifecycle state of the resume operation.
type QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusType string

// List of values that QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusType can take
const (
	QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusTypeError          QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusType = "error"
	QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusTypePending        QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusType = "pending"
	QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusTypeRequiresAction QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusType = "requires_action"
	QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusTypeScheduled      QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusType = "scheduled"
	QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusTypeSucceeded      QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusType = "succeeded"
)

// The discount end type.
type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemDiscountDiscountEndType string

// List of values that QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemDiscountDiscountEndType can take
const (
	QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemDiscountDiscountEndTypeTimestamp QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemDiscountDiscountEndType = "timestamp"
)

// Select how to calculate the end of the invoice item period.
type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEndType string

// List of values that QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEndType can take
const (
	QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEndTypeMinItemPeriodEnd QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEndType = "min_item_period_end"
	QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEndTypePhaseEnd         QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEndType = "phase_end"
	QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEndTypeTimestamp        QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEndType = "timestamp"
)

// Select how to calculate the start of the invoice item period.
type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStartType string

// List of values that QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStartType can take
const (
	QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStartTypeMaxItemPeriodStart QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStartType = "max_item_period_start"
	QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStartTypePhaseStart         QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStartType = "phase_start"
	QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStartTypeTimestamp          QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStartType = "timestamp"
)

// If Stripe disabled automatic tax, this enum describes why.
type QuotePreviewSubscriptionSchedulePhaseAutomaticTaxDisabledReason string

// List of values that QuotePreviewSubscriptionSchedulePhaseAutomaticTaxDisabledReason can take
const (
	QuotePreviewSubscriptionSchedulePhaseAutomaticTaxDisabledReasonRequiresLocationInputs QuotePreviewSubscriptionSchedulePhaseAutomaticTaxDisabledReason = "requires_location_inputs"
)

// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
type QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsSource string

// List of values that QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsSource can take
const (
	QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsSourceExplicit                    QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsSource = "explicit"
	QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsSourceManagedPayments             QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsSource = "managed_payments"
	QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsSourceTaxIntegrationConfiguration QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsSource = "tax_integration_configuration"
)

// Type of the account referenced.
type QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiabilityType string

// List of values that QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiabilityType can take
const (
	QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiabilityTypeAccount     QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiabilityType = "account"
	QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiabilityTypeApplication QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiabilityType = "application"
	QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiabilityTypeSelf        QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiabilityType = "self"
)

// Possible values are `phase_start` or `automatic`. If `phase_start` then billing cycle anchor of the subscription is set to the start of the phase when entering the phase. If `automatic` then the billing cycle anchor is automatically modified as needed when entering the phase. For more information, see the billing cycle [documentation](https://docs.stripe.com/billing/subscriptions/billing-cycle).
type QuotePreviewSubscriptionSchedulePhaseBillingCycleAnchor string

// List of values that QuotePreviewSubscriptionSchedulePhaseBillingCycleAnchor can take
const (
	QuotePreviewSubscriptionSchedulePhaseBillingCycleAnchorAutomatic  QuotePreviewSubscriptionSchedulePhaseBillingCycleAnchor = "automatic"
	QuotePreviewSubscriptionSchedulePhaseBillingCycleAnchorPhaseStart QuotePreviewSubscriptionSchedulePhaseBillingCycleAnchor = "phase_start"
)

// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay the underlying subscription at the end of each billing cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`.
type QuotePreviewSubscriptionSchedulePhaseCollectionMethod string

// List of values that QuotePreviewSubscriptionSchedulePhaseCollectionMethod can take
const (
	QuotePreviewSubscriptionSchedulePhaseCollectionMethodChargeAutomatically QuotePreviewSubscriptionSchedulePhaseCollectionMethod = "charge_automatically"
	QuotePreviewSubscriptionSchedulePhaseCollectionMethodSendInvoice         QuotePreviewSubscriptionSchedulePhaseCollectionMethod = "send_invoice"
)

// The discount end type.
type QuotePreviewSubscriptionSchedulePhaseDiscountDiscountEndType string

// List of values that QuotePreviewSubscriptionSchedulePhaseDiscountDiscountEndType can take
const (
	QuotePreviewSubscriptionSchedulePhaseDiscountDiscountEndTypeTimestamp QuotePreviewSubscriptionSchedulePhaseDiscountDiscountEndType = "timestamp"
)

// The type of service period anchor config.
type QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfigType string

// List of values that QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfigType can take
const (
	QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfigTypeCustom  QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfigType = "custom"
	QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfigTypeInherit QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfigType = "inherit"
)

// The start date of the discount's service period when applying a coupon or promotion code with a service period duration.
type QuotePreviewSubscriptionSchedulePhaseDiscountSettingsStartDate string

// List of values that QuotePreviewSubscriptionSchedulePhaseDiscountSettingsStartDate can take
const (
	QuotePreviewSubscriptionSchedulePhaseDiscountSettingsStartDateCurrentPeriodEnd   QuotePreviewSubscriptionSchedulePhaseDiscountSettingsStartDate = "current_period_end"
	QuotePreviewSubscriptionSchedulePhaseDiscountSettingsStartDateCurrentPeriodStart QuotePreviewSubscriptionSchedulePhaseDiscountSettingsStartDate = "current_period_start"
	QuotePreviewSubscriptionSchedulePhaseDiscountSettingsStartDatePhaseStart         QuotePreviewSubscriptionSchedulePhaseDiscountSettingsStartDate = "phase_start"
)

// Configures how the subscription schedule handles billing for phase transitions. Possible values are `phase_start` (default) or `billing_period_start`. `phase_start` bills based on the current state of the subscription, ignoring changes scheduled in future phases. `billing_period_start` bills predictively for upcoming phase transitions within the current billing cycle, including pricing changes and service period adjustments that will occur before the next invoice.
type QuotePreviewSubscriptionSchedulePhaseEffectiveAt string

// List of values that QuotePreviewSubscriptionSchedulePhaseEffectiveAt can take
const (
	QuotePreviewSubscriptionSchedulePhaseEffectiveAtBillingPeriodStart QuotePreviewSubscriptionSchedulePhaseEffectiveAt = "billing_period_start"
	QuotePreviewSubscriptionSchedulePhaseEffectiveAtPhaseStart         QuotePreviewSubscriptionSchedulePhaseEffectiveAt = "phase_start"
)

// Type of the account referenced.
type QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuerType string

// List of values that QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuerType can take
const (
	QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuerTypeAccount     QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuerType = "account"
	QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuerTypeApplication QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuerType = "application"
	QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuerTypeSelf        QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuerType = "self"
)

// The discount end type.
type QuotePreviewSubscriptionSchedulePhaseItemDiscountDiscountEndType string

// List of values that QuotePreviewSubscriptionSchedulePhaseItemDiscountDiscountEndType can take
const (
	QuotePreviewSubscriptionSchedulePhaseItemDiscountDiscountEndTypeTimestamp QuotePreviewSubscriptionSchedulePhaseItemDiscountDiscountEndType = "timestamp"
)

// The type of service period anchor config.
type QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfigType string

// List of values that QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfigType can take
const (
	QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfigTypeCustom  QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfigType = "custom"
	QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfigTypeInherit QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfigType = "inherit"
)

// The start date of the discount's service period when applying a coupon or promotion code with a service period duration.
type QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsStartDate string

// List of values that QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsStartDate can take
const (
	QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsStartDateCurrentPeriodEnd   QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsStartDate = "current_period_end"
	QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsStartDateCurrentPeriodStart QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsStartDate = "current_period_start"
	QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsStartDatePhaseStart         QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsStartDate = "phase_start"
)

// Determines the type of trial for this item.
type QuotePreviewSubscriptionSchedulePhaseItemTrialType string

// List of values that QuotePreviewSubscriptionSchedulePhaseItemTrialType can take
const (
	QuotePreviewSubscriptionSchedulePhaseItemTrialTypeFree QuotePreviewSubscriptionSchedulePhaseItemTrialType = "free"
	QuotePreviewSubscriptionSchedulePhaseItemTrialTypePaid QuotePreviewSubscriptionSchedulePhaseItemTrialType = "paid"
)

// The payment collection behavior for this subscription while paused.
type QuotePreviewSubscriptionSchedulePhasePauseCollectionBehavior string

// List of values that QuotePreviewSubscriptionSchedulePhasePauseCollectionBehavior can take
const (
	QuotePreviewSubscriptionSchedulePhasePauseCollectionBehaviorKeepAsDraft       QuotePreviewSubscriptionSchedulePhasePauseCollectionBehavior = "keep_as_draft"
	QuotePreviewSubscriptionSchedulePhasePauseCollectionBehaviorMarkUncollectible QuotePreviewSubscriptionSchedulePhasePauseCollectionBehavior = "mark_uncollectible"
	QuotePreviewSubscriptionSchedulePhasePauseCollectionBehaviorVoid              QuotePreviewSubscriptionSchedulePhasePauseCollectionBehavior = "void"
)

// When transitioning phases, controls how prorations are handled (if any). Possible values are `create_prorations`, `none`, and `always_invoice`.
type QuotePreviewSubscriptionSchedulePhaseProrationBehavior string

// List of values that QuotePreviewSubscriptionSchedulePhaseProrationBehavior can take
const (
	QuotePreviewSubscriptionSchedulePhaseProrationBehaviorAlwaysInvoice    QuotePreviewSubscriptionSchedulePhaseProrationBehavior = "always_invoice"
	QuotePreviewSubscriptionSchedulePhaseProrationBehaviorCreateProrations QuotePreviewSubscriptionSchedulePhaseProrationBehavior = "create_prorations"
	QuotePreviewSubscriptionSchedulePhaseProrationBehaviorNone             QuotePreviewSubscriptionSchedulePhaseProrationBehavior = "none"
)

// Specify behavior of the trial when crossing schedule phase boundaries
type QuotePreviewSubscriptionSchedulePhaseTrialContinuation string

// List of values that QuotePreviewSubscriptionSchedulePhaseTrialContinuation can take
const (
	QuotePreviewSubscriptionSchedulePhaseTrialContinuationContinue QuotePreviewSubscriptionSchedulePhaseTrialContinuation = "continue"
	QuotePreviewSubscriptionSchedulePhaseTrialContinuationNone     QuotePreviewSubscriptionSchedulePhaseTrialContinuation = "none"
)

// Configure how an opt-in following a paid trial is billed when using `billing_behavior: prorate_up_front`.
type QuotePreviewSubscriptionSchedulePhaseTrialSettingsEndBehaviorProrateUpFront string

// List of values that QuotePreviewSubscriptionSchedulePhaseTrialSettingsEndBehaviorProrateUpFront can take
const (
	QuotePreviewSubscriptionSchedulePhaseTrialSettingsEndBehaviorProrateUpFrontDefer   QuotePreviewSubscriptionSchedulePhaseTrialSettingsEndBehaviorProrateUpFront = "defer"
	QuotePreviewSubscriptionSchedulePhaseTrialSettingsEndBehaviorProrateUpFrontInclude QuotePreviewSubscriptionSchedulePhaseTrialSettingsEndBehaviorProrateUpFront = "include"
)

// Whether to cancel or preserve `prebilling` if the subscription is updated during the prebilled period.
type QuotePreviewSubscriptionSchedulePrebillingUpdateBehavior string

// List of values that QuotePreviewSubscriptionSchedulePrebillingUpdateBehavior can take
const (
	QuotePreviewSubscriptionSchedulePrebillingUpdateBehaviorPrebill QuotePreviewSubscriptionSchedulePrebillingUpdateBehavior = "prebill"
	QuotePreviewSubscriptionSchedulePrebillingUpdateBehaviorReset   QuotePreviewSubscriptionSchedulePrebillingUpdateBehavior = "reset"
)

// The present status of the subscription schedule. Possible values are `not_started`, `active`, `completed`, `released`, and `canceled`. You can read more about the different states in our [behavior guide](https://docs.stripe.com/billing/subscriptions/subscription-schedules).
type QuotePreviewSubscriptionScheduleStatus string

// List of values that QuotePreviewSubscriptionScheduleStatus can take
const (
	QuotePreviewSubscriptionScheduleStatusActive     QuotePreviewSubscriptionScheduleStatus = "active"
	QuotePreviewSubscriptionScheduleStatusCanceled   QuotePreviewSubscriptionScheduleStatus = "canceled"
	QuotePreviewSubscriptionScheduleStatusCompleted  QuotePreviewSubscriptionScheduleStatus = "completed"
	QuotePreviewSubscriptionScheduleStatusNotStarted QuotePreviewSubscriptionScheduleStatus = "not_started"
	QuotePreviewSubscriptionScheduleStatusReleased   QuotePreviewSubscriptionScheduleStatus = "released"
)

// Preview the schedules that would be generated by accepting the quote
type QuotePreviewSubscriptionScheduleListParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Quote *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuotePreviewSubscriptionScheduleListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

type QuotePreviewSubscriptionScheduleAppliesTo struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference string `json:"new_reference"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule string `json:"subscription_schedule"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type QuotePreviewSubscriptionScheduleAppliesToType `json:"type"`
}

// Configure behavior for flexible billing mode
type QuotePreviewSubscriptionScheduleBillingModeFlexible struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts QuotePreviewSubscriptionScheduleBillingModeFlexibleProrationDiscounts `json:"proration_discounts,omitempty"`
}

// The billing mode of the subscription.
type QuotePreviewSubscriptionScheduleBillingMode struct {
	// Configure behavior for flexible billing mode
	Flexible *QuotePreviewSubscriptionScheduleBillingModeFlexible `json:"flexible"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	Type QuotePreviewSubscriptionScheduleBillingModeType `json:"type"`
	// Details on when the current billing_mode was adopted.
	UpdatedAt int64 `json:"updated_at,omitempty"`
}

// Specifies which subscription items the billing schedule applies to.
type QuotePreviewSubscriptionScheduleBillingScheduleAppliesTo struct {
	// The billing schedule will apply to the subscription item with the given price ID.
	Price *Price `json:"price"`
	// Controls which subscription items the billing schedule applies to.
	Type QuotePreviewSubscriptionScheduleBillingScheduleAppliesToType `json:"type"`
}

// Specifies the billing period.
type QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDuration struct {
	// Specifies billing duration. Either `day`, `week`, `month` or `year`.
	Interval QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDurationInterval `json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount int64 `json:"interval_count"`
}

// Specifies the end of billing period.
type QuotePreviewSubscriptionScheduleBillingScheduleBillUntil struct {
	// The timestamp the billing schedule will apply until.
	ComputedTimestamp int64 `json:"computed_timestamp"`
	// Specifies the billing period.
	Duration *QuotePreviewSubscriptionScheduleBillingScheduleBillUntilDuration `json:"duration"`
	// If specified, the billing schedule will apply until the specified timestamp.
	Timestamp int64 `json:"timestamp"`
	// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
	Type QuotePreviewSubscriptionScheduleBillingScheduleBillUntilType `json:"type"`
}

// Billing schedules for this subscription schedule.
type QuotePreviewSubscriptionScheduleBillingSchedule struct {
	// Specifies which subscription items the billing schedule applies to.
	AppliesTo []*QuotePreviewSubscriptionScheduleBillingScheduleAppliesTo `json:"applies_to"`
	// Specifies the end of billing period.
	BillUntil *QuotePreviewSubscriptionScheduleBillingScheduleBillUntil `json:"bill_until"`
	// Unique identifier for the billing schedule.
	Key string `json:"key"`
}

// Object representing the start and end dates for the current phase of the subscription schedule, if it is `active`.
type QuotePreviewSubscriptionScheduleCurrentPhase struct {
	// The end of this phase of the subscription schedule.
	EndDate int64 `json:"end_date"`
	// The start of this phase of the subscription schedule.
	StartDate int64 `json:"start_date"`
}

// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
type QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason struct {
	// The parameter that prevented `automatic_tax` from being enabled (for example `default_tax_rates`).
	ConflictingField string `json:"conflicting_field"`
}

// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
type QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetails struct {
	// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
	IntegrationConfigurationDisabledReason *QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason `json:"integration_configuration_disabled_reason"`
	// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
	Source QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetailsSource `json:"source"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiability struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiabilityType `json:"type"`
}
type QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTax struct {
	// If Stripe disabled automatic tax, this enum describes why.
	DisabledReason QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxDisabledReason `json:"disabled_reason"`
	// Whether Stripe automatically computes tax on invoices created during this phase.
	Enabled bool `json:"enabled"`
	// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
	EnablementDetails *QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxEnablementDetails `json:"enablement_details,omitempty"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTaxLiability `json:"liability"`
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period
type QuotePreviewSubscriptionScheduleDefaultSettingsBillingThresholds struct {
	// Monetary threshold that triggers the subscription to create an invoice
	AmountGTE int64 `json:"amount_gte"`
	// Indicates if the `billing_cycle_anchor` should be reset when a threshold is reached. If true, `billing_cycle_anchor` will be updated to the date/time the threshold was last reached; otherwise, the value will remain unchanged. This value may not be `true` if the subscription contains items with plans that have `aggregate_usage=last_ever`.
	ResetBillingCycleAnchor bool `json:"reset_billing_cycle_anchor"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsCustomField struct {
	// The name of the custom field.
	Name string `json:"name"`
	// The value of the custom field.
	Value string `json:"value"`
}
type QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuer struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuerType `json:"type"`
}
type QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettings struct {
	// The account tax IDs associated with the subscription schedule. Will be set on invoices generated by the subscription schedule.
	AccountTaxIDs []*TaxID `json:"account_tax_ids"`
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsCustomField `json:"custom_fields"`
	// Number of days within which a customer must pay invoices generated by this subscription schedule. This value will be `null` for subscription schedules where `collection_method=charge_automatically`.
	DaysUntilDue int64 `json:"days_until_due"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Footer to be displayed on the invoice.
	Footer string                                                                `json:"footer"`
	Issuer *QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettingsIssuer `json:"issuer"`
}

// The account (if any) the associated subscription's payments will be attributed to for tax reporting, and where funds from each payment will be transferred to for each of the subscription's invoices.
type QuotePreviewSubscriptionScheduleDefaultSettingsTransferData struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination.
	AmountPercent float64 `json:"amount_percent"`
	// The account where funds from the payment will be transferred to upon payment success.
	Destination *Account `json:"destination"`
}
type QuotePreviewSubscriptionScheduleDefaultSettings struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account during this phase of the schedule.
	ApplicationFeePercent float64                                                      `json:"application_fee_percent"`
	AutomaticTax          *QuotePreviewSubscriptionScheduleDefaultSettingsAutomaticTax `json:"automatic_tax,omitempty"`
	// Possible values are `phase_start` or `automatic`. If `phase_start` then billing cycle anchor of the subscription is set to the start of the phase when entering the phase. If `automatic` then the billing cycle anchor is automatically modified as needed when entering the phase. For more information, see the billing cycle [documentation](https://docs.stripe.com/billing/subscriptions/billing-cycle).
	BillingCycleAnchor QuotePreviewSubscriptionScheduleDefaultSettingsBillingCycleAnchor `json:"billing_cycle_anchor"`
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period
	BillingThresholds *QuotePreviewSubscriptionScheduleDefaultSettingsBillingThresholds `json:"billing_thresholds"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay the underlying subscription at the end of each billing cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`.
	CollectionMethod QuotePreviewSubscriptionScheduleDefaultSettingsCollectionMethod `json:"collection_method"`
	// ID of the default payment method for the subscription schedule. If not set, invoices will use the default payment method in the customer's invoice settings.
	DefaultPaymentMethod *PaymentMethod `json:"default_payment_method"`
	// Subscription description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description     string                                                          `json:"description"`
	InvoiceSettings *QuotePreviewSubscriptionScheduleDefaultSettingsInvoiceSettings `json:"invoice_settings"`
	// The account (if any) the charge was made on behalf of for charges associated with the schedule's subscription. See the Connect documentation for details.
	OnBehalfOf *Account `json:"on_behalf_of"`
	// Configures how the subscription schedule handles billing for phase transitions. Possible values are `phase_start` (default) or `billing_period_start`. `phase_start` bills based on the current state of the subscription, ignoring changes scheduled in future phases. `billing_period_start` bills predictively for upcoming phase transitions within the current billing cycle, including pricing changes and service period adjustments that will occur before the next invoice.
	PhaseEffectiveAt QuotePreviewSubscriptionScheduleDefaultSettingsPhaseEffectiveAt `json:"phase_effective_at,omitempty"`
	// The account (if any) the associated subscription's payments will be attributed to for tax reporting, and where funds from each payment will be transferred to for each of the subscription's invoices.
	TransferData *QuotePreviewSubscriptionScheduleDefaultSettingsTransferData `json:"transfer_data"`
}

// The involved price pairs in each failed transition.
type QuotePreviewSubscriptionScheduleLastPriceMigrationErrorFailedTransition struct {
	// The original price to be migrated.
	SourcePrice string `json:"source_price"`
	// The intended resulting price of the migration.
	TargetPrice string `json:"target_price"`
}

// Details of the most recent price migration that failed for the subscription schedule.
type QuotePreviewSubscriptionScheduleLastPriceMigrationError struct {
	// The time at which the price migration encountered an error.
	ErroredAt int64 `json:"errored_at"`
	// The involved price pairs in each failed transition.
	FailedTransitions []*QuotePreviewSubscriptionScheduleLastPriceMigrationErrorFailedTransition `json:"failed_transitions"`
	// The type of error encountered by the price migration.
	Type QuotePreviewSubscriptionScheduleLastPriceMigrationErrorType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForOutstandingUsageThrough struct {
	// The type of outstanding usage billing behavior.
	Type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForOutstandingUsageThroughType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFrom struct {
	// The type of unused time credit behavior.
	Type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFromType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillFor struct {
	OutstandingUsageThrough *QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForOutstandingUsageThrough `json:"outstanding_usage_through"`
	UnusedTimeFrom          *QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillForUnusedTimeFrom          `json:"unused_time_from"`
}

// Settings controlling billing behavior during the pause.
type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettings struct {
	BillFor *QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsBillFor `json:"bill_for"`
	// Determines how to handle debits and credits when pausing.
	InvoicingBehavior QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsInvoicingBehavior `json:"invoicing_behavior"`
	// The type of pause settings.
	Type QuotePreviewSubscriptionSchedulePauseSchedulePauseSettingsType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusError struct {
	// A machine-readable error code.
	Code string `json:"code,omitempty"`
	// A description of the error.
	Message string `json:"message"`
}
type QuotePreviewSubscriptionSchedulePauseSchedulePauseStatus struct {
	Error *QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusError `json:"error,omitempty"`
	// The lifecycle state of the pause operation.
	Type QuotePreviewSubscriptionSchedulePauseSchedulePauseStatusType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePauseSchedulePause struct {
	// Time at which the subscription pauses.
	PauseAt int64 `json:"pause_at"`
	// Settings controlling billing behavior during the pause.
	Settings *QuotePreviewSubscriptionSchedulePauseSchedulePauseSettings `json:"settings"`
	Status   *QuotePreviewSubscriptionSchedulePauseSchedulePauseStatus   `json:"status"`
}
type QuotePreviewSubscriptionSchedulePauseScheduleResumeSettings struct {
	// The billing cycle anchor that applies when the subscription is resumed.
	BillingCycleAnchor QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsBillingCycleAnchor `json:"billing_cycle_anchor"`
	// Controls whether Stripe attempts payment on the resumption invoice and how that affects the subscription's status.
	PaymentBehavior QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsPaymentBehavior `json:"payment_behavior"`
	// Determines how to handle prorations resulting from the billing_cycle_anchor change on resume.
	ProrationBehavior QuotePreviewSubscriptionSchedulePauseScheduleResumeSettingsProrationBehavior `json:"proration_behavior"`
}
type QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusError struct {
	// A machine-readable error code.
	Code string `json:"code,omitempty"`
	// A description of the error.
	Message string `json:"message"`
}
type QuotePreviewSubscriptionSchedulePauseScheduleResumeStatus struct {
	Error *QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusError `json:"error,omitempty"`
	// The lifecycle state of the resume operation.
	Type QuotePreviewSubscriptionSchedulePauseScheduleResumeStatusType `json:"type"`
}

// Details about when and how the subscription resumes.
type QuotePreviewSubscriptionSchedulePauseScheduleResume struct {
	// Time at which the subscription resumes.
	ResumeAt int64                                                        `json:"resume_at"`
	Settings *QuotePreviewSubscriptionSchedulePauseScheduleResumeSettings `json:"settings"`
	Status   *QuotePreviewSubscriptionSchedulePauseScheduleResumeStatus   `json:"status"`
}

// The pause schedules for this subscription schedule.
type QuotePreviewSubscriptionSchedulePauseSchedule struct {
	// A unique identifier for this pause schedule.
	Key   string                                              `json:"key"`
	Pause *QuotePreviewSubscriptionSchedulePauseSchedulePause `json:"pause"`
	// Details about when and how the subscription resumes.
	Resume *QuotePreviewSubscriptionSchedulePauseScheduleResume `json:"resume"`
}

// Details to determine how long the discount should be applied for.
type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemDiscountDiscountEnd struct {
	// The discount end timestamp.
	Timestamp int64 `json:"timestamp"`
	// The discount end type.
	Type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemDiscountDiscountEndType `json:"type"`
}

// The stackable discounts that will be applied to the item.
type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemDiscount struct {
	// ID of the coupon to create a new discount for.
	Coupon *Coupon `json:"coupon"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *Discount `json:"discount"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemDiscountDiscountEnd `json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *PromotionCode `json:"promotion_code"`
}
type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEnd struct {
	// A precise Unix timestamp for the end of the invoice item period. Must be greater than or equal to `period.start`.
	Timestamp int64 `json:"timestamp,omitempty"`
	// Select how to calculate the end of the invoice item period.
	Type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEndType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStart struct {
	// A precise Unix timestamp for the start of the invoice item period. Must be less than or equal to `period.end`.
	Timestamp int64 `json:"timestamp,omitempty"`
	// Select how to calculate the start of the invoice item period.
	Type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStartType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriod struct {
	End   *QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodEnd   `json:"end"`
	Start *QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriodStart `json:"start"`
}

// A list of prices and quantities that will generate invoice items appended to the next invoice for this phase.
type QuotePreviewSubscriptionSchedulePhaseAddInvoiceItem struct {
	// Controls whether discounts apply to this invoice item. Defaults to true if no value is provided.
	Discountable bool `json:"discountable"`
	// The stackable discounts that will be applied to the item.
	Discounts []*QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemDiscount `json:"discounts"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string                                          `json:"metadata"`
	Period   *QuotePreviewSubscriptionSchedulePhaseAddInvoiceItemPeriod `json:"period"`
	// ID of the price used to generate the invoice item.
	Price *Price `json:"price"`
	// The quantity of the invoice item.
	Quantity int64 `json:"quantity"`
	// The tax rates which apply to the item. When set, the `default_tax_rates` do not apply to this item.
	TaxRates []*TaxRate `json:"tax_rates,omitempty"`
}

// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
type QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason struct {
	// The parameter that prevented `automatic_tax` from being enabled (for example `default_tax_rates`).
	ConflictingField string `json:"conflicting_field"`
}

// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
type QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetails struct {
	// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
	IntegrationConfigurationDisabledReason *QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason `json:"integration_configuration_disabled_reason"`
	// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
	Source QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetailsSource `json:"source"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiability struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiabilityType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePhaseAutomaticTax struct {
	// If Stripe disabled automatic tax, this enum describes why.
	DisabledReason QuotePreviewSubscriptionSchedulePhaseAutomaticTaxDisabledReason `json:"disabled_reason"`
	// Whether Stripe automatically computes tax on invoices created during this phase.
	Enabled bool `json:"enabled"`
	// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
	EnablementDetails *QuotePreviewSubscriptionSchedulePhaseAutomaticTaxEnablementDetails `json:"enablement_details,omitempty"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *QuotePreviewSubscriptionSchedulePhaseAutomaticTaxLiability `json:"liability"`
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period
type QuotePreviewSubscriptionSchedulePhaseBillingThresholds struct {
	// Monetary threshold that triggers the subscription to create an invoice
	AmountGTE int64 `json:"amount_gte"`
	// Indicates if the `billing_cycle_anchor` should be reset when a threshold is reached. If true, `billing_cycle_anchor` will be updated to the date/time the threshold was last reached; otherwise, the value will remain unchanged. This value may not be `true` if the subscription contains items with plans that have `aggregate_usage=last_ever`.
	ResetBillingCycleAnchor bool `json:"reset_billing_cycle_anchor"`
}

// Details to determine how long the discount should be applied for.
type QuotePreviewSubscriptionSchedulePhaseDiscountDiscountEnd struct {
	// The discount end timestamp.
	Timestamp int64 `json:"timestamp"`
	// The discount end type.
	Type QuotePreviewSubscriptionSchedulePhaseDiscountDiscountEndType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfigCustom struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth int64 `json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour int64 `json:"hour"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute int64 `json:"minute"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month int64 `json:"month"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second int64 `json:"second"`
}
type QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfig struct {
	Custom *QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfigCustom `json:"custom,omitempty"`
	// The type of service period anchor config.
	Type QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfigType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePhaseDiscountSettings struct {
	ServicePeriodAnchorConfig *QuotePreviewSubscriptionSchedulePhaseDiscountSettingsServicePeriodAnchorConfig `json:"service_period_anchor_config"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration.
	StartDate QuotePreviewSubscriptionSchedulePhaseDiscountSettingsStartDate `json:"start_date"`
}

// The stackable discounts that will be applied to the subscription on this phase. Subscription item discounts are applied before subscription discounts.
type QuotePreviewSubscriptionSchedulePhaseDiscount struct {
	// ID of the coupon to create a new discount for.
	Coupon *Coupon `json:"coupon"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *Discount `json:"discount"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuotePreviewSubscriptionSchedulePhaseDiscountDiscountEnd `json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *PromotionCode                                         `json:"promotion_code"`
	Settings      *QuotePreviewSubscriptionSchedulePhaseDiscountSettings `json:"settings,omitempty"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsCustomField struct {
	// The name of the custom field.
	Name string `json:"name"`
	// The value of the custom field.
	Value string `json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuer struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuerType `json:"type"`
}

// The invoice settings applicable during this phase.
type QuotePreviewSubscriptionSchedulePhaseInvoiceSettings struct {
	// The account tax IDs associated with this phase of the subscription schedule. Will be set on invoices generated by this phase of the subscription schedule.
	AccountTaxIDs []*TaxID `json:"account_tax_ids"`
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsCustomField `json:"custom_fields"`
	// Number of days within which a customer must pay invoices generated by this subscription schedule. This value will be `null` for subscription schedules where `collection_method=charge_automatically`.
	DaysUntilDue int64 `json:"days_until_due"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Footer to be displayed on the invoice.
	Footer string `json:"footer"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *QuotePreviewSubscriptionSchedulePhaseInvoiceSettingsIssuer `json:"issuer"`
}

// Define thresholds at which an invoice will be sent, and the related subscription advanced to a new billing period
type QuotePreviewSubscriptionSchedulePhaseItemBillingThresholds struct {
	// Usage threshold that triggers the subscription to create an invoice
	UsageGTE int64 `json:"usage_gte"`
}

// Details to determine how long the discount should be applied for.
type QuotePreviewSubscriptionSchedulePhaseItemDiscountDiscountEnd struct {
	// The discount end timestamp.
	Timestamp int64 `json:"timestamp"`
	// The discount end type.
	Type QuotePreviewSubscriptionSchedulePhaseItemDiscountDiscountEndType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfigCustom struct {
	// The day of the month the anchor should be. Ranges from 1 to 31.
	DayOfMonth int64 `json:"day_of_month"`
	// The hour of the day the anchor should be. Ranges from 0 to 23.
	Hour int64 `json:"hour"`
	// The minute of the hour the anchor should be. Ranges from 0 to 59.
	Minute int64 `json:"minute"`
	// The month to start full cycle periods. Ranges from 1 to 12.
	Month int64 `json:"month"`
	// The second of the minute the anchor should be. Ranges from 0 to 59.
	Second int64 `json:"second"`
}
type QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfig struct {
	Custom *QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfigCustom `json:"custom,omitempty"`
	// The type of service period anchor config.
	Type QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfigType `json:"type"`
}
type QuotePreviewSubscriptionSchedulePhaseItemDiscountSettings struct {
	ServicePeriodAnchorConfig *QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsServicePeriodAnchorConfig `json:"service_period_anchor_config"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration.
	StartDate QuotePreviewSubscriptionSchedulePhaseItemDiscountSettingsStartDate `json:"start_date"`
}

// The discounts applied to the subscription item. Subscription item discounts are applied before subscription discounts. Use `expand[]=discounts` to expand each discount.
type QuotePreviewSubscriptionSchedulePhaseItemDiscount struct {
	// ID of the coupon to create a new discount for.
	Coupon *Coupon `json:"coupon"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *Discount `json:"discount"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *QuotePreviewSubscriptionSchedulePhaseItemDiscountDiscountEnd `json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *PromotionCode                                             `json:"promotion_code"`
	Settings      *QuotePreviewSubscriptionSchedulePhaseItemDiscountSettings `json:"settings,omitempty"`
}

// Options that configure the trial on the subscription item.
type QuotePreviewSubscriptionSchedulePhaseItemTrial struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial.
	ConvertsTo []string `json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type QuotePreviewSubscriptionSchedulePhaseItemTrialType `json:"type"`
}

// Subscription items to configure the subscription to during this phase of the subscription schedule.
type QuotePreviewSubscriptionSchedulePhaseItem struct {
	// Define thresholds at which an invoice will be sent, and the related subscription advanced to a new billing period
	BillingThresholds *QuotePreviewSubscriptionSchedulePhaseItemBillingThresholds `json:"billing_thresholds"`
	// The discounts applied to the subscription item. Subscription item discounts are applied before subscription discounts. Use `expand[]=discounts` to expand each discount.
	Discounts []*QuotePreviewSubscriptionSchedulePhaseItemDiscount `json:"discounts"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an item. Metadata on this item will update the underlying subscription item's `metadata` when the phase is entered.
	Metadata map[string]string `json:"metadata"`
	// ID of the plan to which the customer should be subscribed.
	Plan *Plan `json:"plan"`
	// ID of the price to which the customer should be subscribed.
	Price *Price `json:"price"`
	// Quantity of the plan to which the customer should be subscribed.
	Quantity int64 `json:"quantity,omitempty"`
	// The tax rates which apply to this `phase_item`. When set, the `default_tax_rates` on the phase do not apply to this `phase_item`.
	TaxRates []*TaxRate `json:"tax_rates,omitempty"`
	// Options that configure the trial on the subscription item.
	Trial *QuotePreviewSubscriptionSchedulePhaseItemTrial `json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer string `json:"trial_offer,omitempty"`
}

// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
type QuotePreviewSubscriptionSchedulePhasePauseCollection struct {
	// The payment collection behavior for this subscription while paused.
	Behavior QuotePreviewSubscriptionSchedulePhasePauseCollectionBehavior `json:"behavior"`
}

// The account (if any) the associated subscription's payments will be attributed to for tax reporting, and where funds from each payment will be transferred to for each of the subscription's invoices.
type QuotePreviewSubscriptionSchedulePhaseTransferData struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination.
	AmountPercent float64 `json:"amount_percent"`
	// The account where funds from the payment will be transferred to upon payment success.
	Destination *Account `json:"destination"`
}

// Defines how the subscription should behave when a trial ends.
type QuotePreviewSubscriptionSchedulePhaseTrialSettingsEndBehavior struct {
	// Configure how an opt-in following a paid trial is billed when using `billing_behavior: prorate_up_front`.
	ProrateUpFront QuotePreviewSubscriptionSchedulePhaseTrialSettingsEndBehaviorProrateUpFront `json:"prorate_up_front"`
}

// Settings related to any trials on the subscription during this phase.
type QuotePreviewSubscriptionSchedulePhaseTrialSettings struct {
	// Defines how the subscription should behave when a trial ends.
	EndBehavior *QuotePreviewSubscriptionSchedulePhaseTrialSettingsEndBehavior `json:"end_behavior"`
}

// Configuration for the subscription schedule's phases.
type QuotePreviewSubscriptionSchedulePhase struct {
	// A list of prices and quantities that will generate invoice items appended to the next invoice for this phase.
	AddInvoiceItems []*QuotePreviewSubscriptionSchedulePhaseAddInvoiceItem `json:"add_invoice_items"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account during this phase of the schedule.
	ApplicationFeePercent float64                                            `json:"application_fee_percent"`
	AutomaticTax          *QuotePreviewSubscriptionSchedulePhaseAutomaticTax `json:"automatic_tax,omitempty"`
	// Possible values are `phase_start` or `automatic`. If `phase_start` then billing cycle anchor of the subscription is set to the start of the phase when entering the phase. If `automatic` then the billing cycle anchor is automatically modified as needed when entering the phase. For more information, see the billing cycle [documentation](https://docs.stripe.com/billing/subscriptions/billing-cycle).
	BillingCycleAnchor QuotePreviewSubscriptionSchedulePhaseBillingCycleAnchor `json:"billing_cycle_anchor"`
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period
	BillingThresholds *QuotePreviewSubscriptionSchedulePhaseBillingThresholds `json:"billing_thresholds"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay the underlying subscription at the end of each billing cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`.
	CollectionMethod QuotePreviewSubscriptionSchedulePhaseCollectionMethod `json:"collection_method"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// ID of the default payment method for the subscription schedule. It must belong to the customer associated with the subscription schedule. If not set, invoices will use the default payment method in the customer's invoice settings.
	DefaultPaymentMethod *PaymentMethod `json:"default_payment_method"`
	// The default tax rates to apply to the subscription during this phase of the subscription schedule.
	DefaultTaxRates []*TaxRate `json:"default_tax_rates,omitempty"`
	// Subscription description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description string `json:"description"`
	// The stackable discounts that will be applied to the subscription on this phase. Subscription item discounts are applied before subscription discounts.
	Discounts []*QuotePreviewSubscriptionSchedulePhaseDiscount `json:"discounts"`
	// Configures how the subscription schedule handles billing for phase transitions. Possible values are `phase_start` (default) or `billing_period_start`. `phase_start` bills based on the current state of the subscription, ignoring changes scheduled in future phases. `billing_period_start` bills predictively for upcoming phase transitions within the current billing cycle, including pricing changes and service period adjustments that will occur before the next invoice.
	EffectiveAt QuotePreviewSubscriptionSchedulePhaseEffectiveAt `json:"effective_at,omitempty"`
	// The end of this phase of the subscription schedule.
	EndDate int64 `json:"end_date"`
	// The invoice settings applicable during this phase.
	InvoiceSettings *QuotePreviewSubscriptionSchedulePhaseInvoiceSettings `json:"invoice_settings"`
	// Subscription items to configure the subscription to during this phase of the subscription schedule.
	Items []*QuotePreviewSubscriptionSchedulePhaseItem `json:"items"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to a phase. Metadata on a schedule's phase will update the underlying subscription's `metadata` when the phase is entered. Updating the underlying subscription's `metadata` directly will not affect the current phase's `metadata`.
	Metadata map[string]string `json:"metadata"`
	// The account (if any) the charge was made on behalf of for charges associated with the schedule's subscription. See the Connect documentation for details.
	OnBehalfOf *Account `json:"on_behalf_of"`
	// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
	PauseCollection *QuotePreviewSubscriptionSchedulePhasePauseCollection `json:"pause_collection,omitempty"`
	// When transitioning phases, controls how prorations are handled (if any). Possible values are `create_prorations`, `none`, and `always_invoice`.
	ProrationBehavior QuotePreviewSubscriptionSchedulePhaseProrationBehavior `json:"proration_behavior"`
	// The start of this phase of the subscription schedule.
	StartDate int64 `json:"start_date"`
	// The account (if any) the associated subscription's payments will be attributed to for tax reporting, and where funds from each payment will be transferred to for each of the subscription's invoices.
	TransferData *QuotePreviewSubscriptionSchedulePhaseTransferData `json:"transfer_data"`
	// If set to true the entire phase is counted as a trial and the customer will not be charged for any fees.
	Trial bool `json:"trial,omitempty"`
	// Specify behavior of the trial when crossing schedule phase boundaries
	TrialContinuation QuotePreviewSubscriptionSchedulePhaseTrialContinuation `json:"trial_continuation,omitempty"`
	// When the trial ends within the phase.
	TrialEnd int64 `json:"trial_end"`
	// Settings related to any trials on the subscription during this phase.
	TrialSettings *QuotePreviewSubscriptionSchedulePhaseTrialSettings `json:"trial_settings,omitempty"`
}

// Time period and invoice for a Subscription billed in advance.
type QuotePreviewSubscriptionSchedulePrebilling struct {
	// ID of the prebilling invoice.
	Invoice *Invoice `json:"invoice"`
	// The end of the last period for which the invoice pre-bills.
	PeriodEnd int64 `json:"period_end"`
	// The start of the first period for which the invoice pre-bills.
	PeriodStart int64 `json:"period_start"`
	// Whether to cancel or preserve `prebilling` if the subscription is updated during the prebilled period.
	UpdateBehavior QuotePreviewSubscriptionSchedulePrebillingUpdateBehavior `json:"update_behavior,omitempty"`
}

// A subscription schedule allows you to create and manage the lifecycle of a subscription by
// predefining expected changes. A quote preview subscription schedule shows the subscription schedule
// that would be created by accepting the quote.
type QuotePreviewSubscriptionSchedule struct {
	// ID of the Connect Application that created the schedule.
	Application *Application                               `json:"application"`
	AppliesTo   *QuotePreviewSubscriptionScheduleAppliesTo `json:"applies_to"`
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior QuotePreviewSubscriptionScheduleBillingBehavior `json:"billing_behavior,omitempty"`
	// The billing mode of the subscription.
	BillingMode *QuotePreviewSubscriptionScheduleBillingMode `json:"billing_mode"`
	// Billing schedules for this subscription schedule.
	BillingSchedules []*QuotePreviewSubscriptionScheduleBillingSchedule `json:"billing_schedules,omitempty"`
	// Time at which the subscription schedule was canceled. Measured in seconds since the Unix epoch.
	CanceledAt int64 `json:"canceled_at"`
	// Time at which the subscription schedule was completed. Measured in seconds since the Unix epoch.
	CompletedAt int64 `json:"completed_at"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Object representing the start and end dates for the current phase of the subscription schedule, if it is `active`.
	CurrentPhase *QuotePreviewSubscriptionScheduleCurrentPhase `json:"current_phase"`
	// ID of the customer who owns the subscription schedule.
	Customer *Customer `json:"customer"`
	// ID of the account who owns the subscription schedule.
	CustomerAccount string                                           `json:"customer_account"`
	DefaultSettings *QuotePreviewSubscriptionScheduleDefaultSettings `json:"default_settings"`
	// Behavior of the subscription schedule and underlying subscription when it ends. Possible values are `release` or `cancel` with the default being `release`. `release` will end the subscription schedule and keep the underlying subscription running. `cancel` will end the subscription schedule and cancel the underlying subscription.
	EndBehavior QuotePreviewSubscriptionScheduleEndBehavior `json:"end_behavior"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Details of the most recent price migration that failed for the subscription schedule.
	LastPriceMigrationError *QuotePreviewSubscriptionScheduleLastPriceMigrationError `json:"last_price_migration_error,omitempty"`
	// The most recent invoice this subscription schedule has generated.
	LatestInvoice *Invoice `json:"latest_invoice,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The pause schedules for this subscription schedule.
	PauseSchedules []*QuotePreviewSubscriptionSchedulePauseSchedule `json:"pause_schedules"`
	// Configuration for the subscription schedule's phases.
	Phases []*QuotePreviewSubscriptionSchedulePhase `json:"phases"`
	// Time period and invoice for a Subscription billed in advance.
	Prebilling *QuotePreviewSubscriptionSchedulePrebilling `json:"prebilling,omitempty"`
	// Time at which the subscription schedule was released. Measured in seconds since the Unix epoch.
	ReleasedAt int64 `json:"released_at"`
	// ID of the subscription once managed by the subscription schedule (if it is released).
	ReleasedSubscription string `json:"released_subscription"`
	// The present status of the subscription schedule. Possible values are `not_started`, `active`, `completed`, `released`, and `canceled`. You can read more about the different states in our [behavior guide](https://docs.stripe.com/billing/subscriptions/subscription-schedules).
	Status QuotePreviewSubscriptionScheduleStatus `json:"status"`
	// ID of the subscription managed by the subscription schedule.
	Subscription *Subscription `json:"subscription"`
	// ID of the test clock this subscription schedule belongs to.
	TestClock *TestHelpersTestClock `json:"test_clock"`
}

// QuotePreviewSubscriptionScheduleList is a list of QuotePreviewSubscriptionSchedules as retrieved from a list endpoint.
type QuotePreviewSubscriptionScheduleList struct {
	APIResource
	ListMeta
	Data []*QuotePreviewSubscriptionSchedule `json:"data"`
}
