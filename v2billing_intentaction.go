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

// Type of the discount.
type V2BillingIntentActionApplyDiscountType string

// List of values that V2BillingIntentActionApplyDiscountType can take
const (
	V2BillingIntentActionApplyDiscountTypeCoupon        V2BillingIntentActionApplyDiscountType = "coupon"
	V2BillingIntentActionApplyDiscountTypePromotionCode V2BillingIntentActionApplyDiscountType = "promotion_code"
)

// When the apply action takes effect.
type V2BillingIntentActionApplyEffectiveAtType string

// List of values that V2BillingIntentActionApplyEffectiveAtType can take
const (
	V2BillingIntentActionApplyEffectiveAtTypeCurrentBillingPeriodEnd   V2BillingIntentActionApplyEffectiveAtType = "current_billing_period_end"
	V2BillingIntentActionApplyEffectiveAtTypeCurrentBillingPeriodStart V2BillingIntentActionApplyEffectiveAtType = "current_billing_period_start"
	V2BillingIntentActionApplyEffectiveAtTypeNextBillingPeriodStart    V2BillingIntentActionApplyEffectiveAtType = "next_billing_period_start"
	V2BillingIntentActionApplyEffectiveAtTypeOnReserve                 V2BillingIntentActionApplyEffectiveAtType = "on_reserve"
	V2BillingIntentActionApplyEffectiveAtTypeTimestamp                 V2BillingIntentActionApplyEffectiveAtType = "timestamp"
)

// The entity that the discount rule applies to, for example, the Billing Group.
type V2BillingIntentActionApplyInvoiceDiscountRuleAppliesTo string

// List of values that V2BillingIntentActionApplyInvoiceDiscountRuleAppliesTo can take
const (
	V2BillingIntentActionApplyInvoiceDiscountRuleAppliesToCadence V2BillingIntentActionApplyInvoiceDiscountRuleAppliesTo = "cadence"
	V2BillingIntentActionApplyInvoiceDiscountRuleAppliesToGroup   V2BillingIntentActionApplyInvoiceDiscountRuleAppliesTo = "group"
)

// The type of maximum applications configuration.
type V2BillingIntentActionApplyInvoiceDiscountRulePercentOffMaximumApplicationsType string

// List of values that V2BillingIntentActionApplyInvoiceDiscountRulePercentOffMaximumApplicationsType can take
const (
	V2BillingIntentActionApplyInvoiceDiscountRulePercentOffMaximumApplicationsTypeIndefinite V2BillingIntentActionApplyInvoiceDiscountRulePercentOffMaximumApplicationsType = "indefinite"
)

// Type of the discount rule.
type V2BillingIntentActionApplyInvoiceDiscountRuleType string

// List of values that V2BillingIntentActionApplyInvoiceDiscountRuleType can take
const (
	V2BillingIntentActionApplyInvoiceDiscountRuleTypePercentOff V2BillingIntentActionApplyInvoiceDiscountRuleType = "percent_off"
)

// What the spend modifier applies to.
type V2BillingIntentActionApplySpendModifierRuleAppliesTo string

// List of values that V2BillingIntentActionApplySpendModifierRuleAppliesTo can take
const (
	V2BillingIntentActionApplySpendModifierRuleAppliesToCadence V2BillingIntentActionApplySpendModifierRuleAppliesTo = "cadence"
)

// The type of the amount.
type V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendAmountType string

// List of values that V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendAmountType can take
const (
	V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendAmountTypeCustomPricingUnit V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendAmountType = "custom_pricing_unit"
)

// Type of the spend modifier.
type V2BillingIntentActionApplySpendModifierRuleType string

// List of values that V2BillingIntentActionApplySpendModifierRuleType can take
const (
	V2BillingIntentActionApplySpendModifierRuleTypeMaxBillingPeriodSpend V2BillingIntentActionApplySpendModifierRuleType = "max_billing_period_spend"
)

// Type of the apply action details.
type V2BillingIntentActionApplyType string

// List of values that V2BillingIntentActionApplyType can take
const (
	V2BillingIntentActionApplyTypeDiscount            V2BillingIntentActionApplyType = "discount"
	V2BillingIntentActionApplyTypeInvoiceDiscountRule V2BillingIntentActionApplyType = "invoice_discount_rule"
	V2BillingIntentActionApplyTypeSpendModifierRule   V2BillingIntentActionApplyType = "spend_modifier_rule"
)

// The customer submitted reason for why they canceled, if the subscription was canceled explicitly by the user.
type V2BillingIntentActionDeactivateCancellationDetailsFeedback string

// List of values that V2BillingIntentActionDeactivateCancellationDetailsFeedback can take
const (
	V2BillingIntentActionDeactivateCancellationDetailsFeedbackCustomerService V2BillingIntentActionDeactivateCancellationDetailsFeedback = "customer_service"
	V2BillingIntentActionDeactivateCancellationDetailsFeedbackLowQuality      V2BillingIntentActionDeactivateCancellationDetailsFeedback = "low_quality"
	V2BillingIntentActionDeactivateCancellationDetailsFeedbackMissingFeatures V2BillingIntentActionDeactivateCancellationDetailsFeedback = "missing_features"
	V2BillingIntentActionDeactivateCancellationDetailsFeedbackOther           V2BillingIntentActionDeactivateCancellationDetailsFeedback = "other"
	V2BillingIntentActionDeactivateCancellationDetailsFeedbackSwitchedService V2BillingIntentActionDeactivateCancellationDetailsFeedback = "switched_service"
	V2BillingIntentActionDeactivateCancellationDetailsFeedbackTooComplex      V2BillingIntentActionDeactivateCancellationDetailsFeedback = "too_complex"
	V2BillingIntentActionDeactivateCancellationDetailsFeedbackTooExpensive    V2BillingIntentActionDeactivateCancellationDetailsFeedback = "too_expensive"
	V2BillingIntentActionDeactivateCancellationDetailsFeedbackUnused          V2BillingIntentActionDeactivateCancellationDetailsFeedback = "unused"
)

// Allows users to override the collect at behavior.
type V2BillingIntentActionDeactivateCollectAt string

// List of values that V2BillingIntentActionDeactivateCollectAt can take
const (
	V2BillingIntentActionDeactivateCollectAtNextBillingDate V2BillingIntentActionDeactivateCollectAt = "next_billing_date"
	V2BillingIntentActionDeactivateCollectAtOnEffectiveAt   V2BillingIntentActionDeactivateCollectAt = "on_effective_at"
)

// When the deactivate action takes effect.
type V2BillingIntentActionDeactivateEffectiveAtType string

// List of values that V2BillingIntentActionDeactivateEffectiveAtType can take
const (
	V2BillingIntentActionDeactivateEffectiveAtTypeCurrentBillingPeriodEnd   V2BillingIntentActionDeactivateEffectiveAtType = "current_billing_period_end"
	V2BillingIntentActionDeactivateEffectiveAtTypeCurrentBillingPeriodStart V2BillingIntentActionDeactivateEffectiveAtType = "current_billing_period_start"
	V2BillingIntentActionDeactivateEffectiveAtTypeOnReserve                 V2BillingIntentActionDeactivateEffectiveAtType = "on_reserve"
	V2BillingIntentActionDeactivateEffectiveAtTypeTimestamp                 V2BillingIntentActionDeactivateEffectiveAtType = "timestamp"
)

// The proration behavior for the partial servicing period. Defines how we prorate the license fee when the user is deactivating. If not specified, defaults to none.
type V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior string

// List of values that V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior can take
const (
	V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehaviorNone     V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior = "none"
	V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehaviorProrated V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior = "prorated"
)

// The type of behavior to override.
type V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType string

// List of values that V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType can take
const (
	V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorTypeLicenseFee           V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType = "license_fee"
	V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorTypeRecurringCreditGrant V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType = "recurring_credit_grant"
)

// Type of the action details.
type V2BillingIntentActionDeactivateType string

// List of values that V2BillingIntentActionDeactivateType can take
const (
	V2BillingIntentActionDeactivateTypePricingPlanSubscriptionDetails V2BillingIntentActionDeactivateType = "pricing_plan_subscription_details"
	V2BillingIntentActionDeactivateTypeSubscriptionDetails            V2BillingIntentActionDeactivateType = "subscription_details"
)

// Allows users to override the collect at behavior.
type V2BillingIntentActionModifyCollectAt string

// List of values that V2BillingIntentActionModifyCollectAt can take
const (
	V2BillingIntentActionModifyCollectAtNextBillingDate V2BillingIntentActionModifyCollectAt = "next_billing_date"
	V2BillingIntentActionModifyCollectAtOnEffectiveAt   V2BillingIntentActionModifyCollectAt = "on_effective_at"
)

// When the modify action takes effect.
type V2BillingIntentActionModifyEffectiveAtType string

// List of values that V2BillingIntentActionModifyEffectiveAtType can take
const (
	V2BillingIntentActionModifyEffectiveAtTypeCurrentBillingPeriodStart V2BillingIntentActionModifyEffectiveAtType = "current_billing_period_start"
	V2BillingIntentActionModifyEffectiveAtTypeOnReserve                 V2BillingIntentActionModifyEffectiveAtType = "on_reserve"
	V2BillingIntentActionModifyEffectiveAtTypeTimestamp                 V2BillingIntentActionModifyEffectiveAtType = "timestamp"
)

// The proration behavior for the partial servicing period. Defines how we prorate the license fee when the user modifies the subscription. If not specified, defaults to prorated.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior string

// List of values that V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior can take
const (
	V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehaviorNone     V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior = "none"
	V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehaviorProrated V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior = "prorated"
)

// The proration behavior for the partial servicing period. Defines how we prorate the license fee when the user modifies the subscription. If not specified, defaults to prorated.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior string

// List of values that V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior can take
const (
	V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehaviorNone     V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior = "none"
	V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehaviorProrated V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior = "prorated"
)

// Controls credit grant creation behavior during partial periods. If not specified, defaults to full_credits.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior string

// List of values that V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior can take
const (
	V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehaviorFullCredits V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior = "full_credits"
	V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehaviorNone        V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior = "none"
)

// The type of behavior to override.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType string

// List of values that V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType can take
const (
	V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorTypeLicenseFee           V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType = "license_fee"
	V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorTypeRecurringCreditGrant V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType = "recurring_credit_grant"
)

// Type of the action details.
type V2BillingIntentActionModifyType string

// List of values that V2BillingIntentActionModifyType can take
const (
	V2BillingIntentActionModifyTypePricingPlanSubscriptionDetails V2BillingIntentActionModifyType = "pricing_plan_subscription_details"
	V2BillingIntentActionModifyTypeSubscriptionDetails            V2BillingIntentActionModifyType = "subscription_details"
)

// When the remove action takes effect.
type V2BillingIntentActionRemoveEffectiveAtType string

// List of values that V2BillingIntentActionRemoveEffectiveAtType can take
const (
	V2BillingIntentActionRemoveEffectiveAtTypeCurrentBillingPeriodEnd V2BillingIntentActionRemoveEffectiveAtType = "current_billing_period_end"
	V2BillingIntentActionRemoveEffectiveAtTypeOnReserve               V2BillingIntentActionRemoveEffectiveAtType = "on_reserve"
)

// Type of the remove action.
type V2BillingIntentActionRemoveType string

// List of values that V2BillingIntentActionRemoveType can take
const (
	V2BillingIntentActionRemoveTypeInvoiceDiscountRule V2BillingIntentActionRemoveType = "invoice_discount_rule"
	V2BillingIntentActionRemoveTypeSpendModifierRule   V2BillingIntentActionRemoveType = "spend_modifier_rule"
)

// Allows users to override the collect at behavior.
type V2BillingIntentActionSubscribeCollectAt string

// List of values that V2BillingIntentActionSubscribeCollectAt can take
const (
	V2BillingIntentActionSubscribeCollectAtNextBillingDate V2BillingIntentActionSubscribeCollectAt = "next_billing_date"
	V2BillingIntentActionSubscribeCollectAtOnEffectiveAt   V2BillingIntentActionSubscribeCollectAt = "on_effective_at"
)

// When the subscribe action takes effect.
type V2BillingIntentActionSubscribeEffectiveAtType string

// List of values that V2BillingIntentActionSubscribeEffectiveAtType can take
const (
	V2BillingIntentActionSubscribeEffectiveAtTypeCurrentBillingPeriodStart V2BillingIntentActionSubscribeEffectiveAtType = "current_billing_period_start"
	V2BillingIntentActionSubscribeEffectiveAtTypeOnReserve                 V2BillingIntentActionSubscribeEffectiveAtType = "on_reserve"
	V2BillingIntentActionSubscribeEffectiveAtTypeTimestamp                 V2BillingIntentActionSubscribeEffectiveAtType = "timestamp"
)

// The proration behavior for the partial servicing period. Defines how we prorate the license fee when the user is subscribing. If not specified, defaults to prorated.
type V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior string

// List of values that V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior can take
const (
	V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehaviorNone     V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior = "none"
	V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehaviorProrated V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior = "prorated"
)

// Controls credit grant creation behavior during partial periods. If not specified, defaults to full_credits.
type V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior string

// List of values that V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior can take
const (
	V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehaviorFullCredits V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior = "full_credits"
	V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehaviorNone        V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior = "none"
)

// The type of behavior to override.
type V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType string

// List of values that V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType can take
const (
	V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorTypeLicenseFee           V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType = "license_fee"
	V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorTypeRecurringCreditGrant V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType = "recurring_credit_grant"
)

// Type of the action details.
type V2BillingIntentActionSubscribeType string

// List of values that V2BillingIntentActionSubscribeType can take
const (
	V2BillingIntentActionSubscribeTypePricingPlanSubscriptionDetails V2BillingIntentActionSubscribeType = "pricing_plan_subscription_details"
	V2BillingIntentActionSubscribeTypeSubscriptionDetails            V2BillingIntentActionSubscribeType = "subscription_details"
)

// Type of the Billing Intent Action.
type V2BillingIntentActionType string

// List of values that V2BillingIntentActionType can take
const (
	V2BillingIntentActionTypeApply      V2BillingIntentActionType = "apply"
	V2BillingIntentActionTypeDeactivate V2BillingIntentActionType = "deactivate"
	V2BillingIntentActionTypeModify     V2BillingIntentActionType = "modify"
	V2BillingIntentActionTypeRemove     V2BillingIntentActionType = "remove"
	V2BillingIntentActionTypeSubscribe  V2BillingIntentActionType = "subscribe"
)

// Details for applying a discount.
type V2BillingIntentActionApplyDiscount struct {
	// The ID of the Coupon applied.
	Coupon string `json:"coupon,omitempty"`
	// The ID of the created Discount.
	Discount string `json:"discount,omitempty"`
	// The ID of the PromotionCode applied.
	PromotionCode string `json:"promotion_code,omitempty"`
	// Type of the discount.
	Type V2BillingIntentActionApplyDiscountType `json:"type"`
}

// When the apply action takes effect. If not specified, defaults to on_reserve.
type V2BillingIntentActionApplyEffectiveAt struct {
	// The timestamp at which the apply action takes effect. Only present if type is timestamp. Only allowed for discount actions.
	Timestamp time.Time `json:"timestamp,omitempty"`
	// When the apply action takes effect.
	Type V2BillingIntentActionApplyEffectiveAtType `json:"type"`
}

// The maximum number of times this discount can be applied for this billing group.
type V2BillingIntentActionApplyInvoiceDiscountRulePercentOffMaximumApplications struct {
	// The type of maximum applications configuration.
	Type V2BillingIntentActionApplyInvoiceDiscountRulePercentOffMaximumApplicationsType `json:"type"`
}

// Configuration for percentage off discount.
type V2BillingIntentActionApplyInvoiceDiscountRulePercentOff struct {
	// The maximum number of times this discount can be applied for this billing group.
	MaximumApplications *V2BillingIntentActionApplyInvoiceDiscountRulePercentOffMaximumApplications `json:"maximum_applications"`
	// Percent that is taken off the amount. For example, a percent_off of 50.0 reduces a 100 USD amount to 50 USD.
	PercentOff decimal.Decimal `json:"percent_off"`
}

// Details for applying a discount rule to future invoices.
type V2BillingIntentActionApplyInvoiceDiscountRule struct {
	// The entity that the discount rule applies to, for example, the Billing Group.
	AppliesTo V2BillingIntentActionApplyInvoiceDiscountRuleAppliesTo `json:"applies_to"`
	// The ID of the created discount rule. This is only present once the Billing Intent is committed and the discount rule is created.
	InvoiceDiscountRule string `json:"invoice_discount_rule,omitempty"`
	// Configuration for percentage off discount.
	PercentOff *V2BillingIntentActionApplyInvoiceDiscountRulePercentOff `json:"percent_off,omitempty"`
	// Type of the discount rule.
	Type V2BillingIntentActionApplyInvoiceDiscountRuleType `json:"type"`
}

// The custom pricing unit amount.
type V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendAmountCustomPricingUnit struct {
	// The id of the custom pricing unit.
	ID string `json:"id,omitempty"`
	// The value of the custom pricing unit.
	Value string `json:"value"`
}

// The maximum amount allowed for the billing period.
type V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendAmount struct {
	// The custom pricing unit amount.
	CustomPricingUnit *V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendAmountCustomPricingUnit `json:"custom_pricing_unit,omitempty"`
	// The type of the amount.
	Type V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendAmountType `json:"type"`
}

// The configuration for the overage rate for the custom pricing unit.
type V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendCustomPricingUnitOverageRate struct {
	// ID of the custom pricing unit overage rate.
	ID string `json:"id"`
}

// Details for max billing period spend modifier. Only present if type is max_billing_period_spend.
type V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpend struct {
	// The maximum amount allowed for the billing period.
	Amount *V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendAmount `json:"amount"`
	// The configuration for the overage rate for the custom pricing unit.
	CustomPricingUnitOverageRate *V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpendCustomPricingUnitOverageRate `json:"custom_pricing_unit_overage_rate"`
}

// Details for applying a spend modifier rule. Only present if type is spend_modifier_rule.
type V2BillingIntentActionApplySpendModifierRule struct {
	// What the spend modifier applies to.
	AppliesTo V2BillingIntentActionApplySpendModifierRuleAppliesTo `json:"applies_to"`
	// The ID of the spend modifier.
	ID string `json:"id"`
	// Details for max billing period spend modifier. Only present if type is max_billing_period_spend.
	MaxBillingPeriodSpend *V2BillingIntentActionApplySpendModifierRuleMaxBillingPeriodSpend `json:"max_billing_period_spend,omitempty"`
	// Type of the spend modifier.
	Type V2BillingIntentActionApplySpendModifierRuleType `json:"type"`
}

// Details for an apply action.
type V2BillingIntentActionApply struct {
	// Details for applying a discount.
	Discount *V2BillingIntentActionApplyDiscount `json:"discount,omitempty"`
	// When the apply action takes effect. If not specified, defaults to on_reserve.
	EffectiveAt *V2BillingIntentActionApplyEffectiveAt `json:"effective_at,omitempty"`
	// Details for applying a discount rule to future invoices.
	InvoiceDiscountRule *V2BillingIntentActionApplyInvoiceDiscountRule `json:"invoice_discount_rule,omitempty"`
	// Details for applying a spend modifier rule. Only present if type is spend_modifier_rule.
	SpendModifierRule *V2BillingIntentActionApplySpendModifierRule `json:"spend_modifier_rule,omitempty"`
	// Type of the apply action details.
	Type V2BillingIntentActionApplyType `json:"type"`
}

// Details about why the cancellation was requested by the user.
type V2BillingIntentActionDeactivateCancellationDetails struct {
	// Additional comments about why the user canceled the subscription, if the subscription was canceled explicitly by the user.
	Comment string `json:"comment,omitempty"`
	// The customer submitted reason for why they canceled, if the subscription was canceled explicitly by the user.
	Feedback V2BillingIntentActionDeactivateCancellationDetailsFeedback `json:"feedback,omitempty"`
}

// When the deactivate action takes effect. If not specified, the default behavior is on_reserve.
type V2BillingIntentActionDeactivateEffectiveAt struct {
	// The timestamp at which the deactivate action takes effect. Only present if type is timestamp.
	Timestamp time.Time `json:"timestamp,omitempty"`
	// When the deactivate action takes effect.
	Type V2BillingIntentActionDeactivateEffectiveAtType `json:"type"`
}

// Overrides the behavior for license fee components when the action takes effect during the service period.
type V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFee struct {
	// The proration behavior for the partial servicing period. Defines how we prorate the license fee when the user is deactivating. If not specified, defaults to none.
	CreditProrationBehavior V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior `json:"credit_proration_behavior"`
}

// Configurations for behaviors when the action takes effect during the service period.
type V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehavior struct {
	// Overrides the behavior for license fee components when the action takes effect during the service period.
	LicenseFee *V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFee `json:"license_fee,omitempty"`
	// The type of behavior to override.
	Type V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType `json:"type"`
}

// Configurations for overriding behaviors related to the subscription.
type V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverrides struct {
	// Configurations for behaviors when the action takes effect during the service period.
	PartialPeriodBehaviors []*V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverridesPartialPeriodBehavior `json:"partial_period_behaviors"`
}

// Details for deactivating a Pricing Plan Subscription.
type V2BillingIntentActionDeactivatePricingPlanSubscriptionDetails struct {
	// Configurations for overriding behaviors related to the subscription.
	Overrides *V2BillingIntentActionDeactivatePricingPlanSubscriptionDetailsOverrides `json:"overrides,omitempty"`
	// ID of the Pricing Plan Subscription to deactivate.
	PricingPlanSubscription string `json:"pricing_plan_subscription"`
}

// Details for a deactivate action.
type V2BillingIntentActionDeactivate struct {
	// Details about why the cancellation was requested by the user.
	CancellationDetails *V2BillingIntentActionDeactivateCancellationDetails `json:"cancellation_details,omitempty"`
	// Allows users to override the collect at behavior.
	CollectAt V2BillingIntentActionDeactivateCollectAt `json:"collect_at"`
	// When the deactivate action takes effect. If not specified, the default behavior is on_reserve.
	EffectiveAt *V2BillingIntentActionDeactivateEffectiveAt `json:"effective_at"`
	// Details for deactivating a Pricing Plan Subscription.
	PricingPlanSubscriptionDetails *V2BillingIntentActionDeactivatePricingPlanSubscriptionDetails `json:"pricing_plan_subscription_details,omitempty"`
	// Type of the action details.
	Type V2BillingIntentActionDeactivateType `json:"type"`
}

// When the modify action takes effect. If not specified, the default behavior is on_reserve.
type V2BillingIntentActionModifyEffectiveAt struct {
	// The timestamp at which the modify action takes effect. Only present if type is timestamp.
	Timestamp time.Time `json:"timestamp,omitempty"`
	// When the modify action takes effect.
	Type V2BillingIntentActionModifyEffectiveAtType `json:"type"`
}

// New configurations for the components of the Pricing Plan.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsComponentConfiguration struct {
	// Lookup key for the pricing plan component.
	LookupKey string `json:"lookup_key,omitempty"`
	// ID of the pricing plan component.
	PricingPlanComponent string `json:"pricing_plan_component,omitempty"`
	// Quantity of the component to be used.
	Quantity int64 `json:"quantity,omitempty"`
}

// Overrides the behavior for license fee components when the action takes effect during the service period.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFee struct {
	// The proration behavior for the partial servicing period. Defines how we prorate the license fee when the user modifies the subscription. If not specified, defaults to prorated.
	CreditProrationBehavior V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeCreditProrationBehavior `json:"credit_proration_behavior"`
	// The proration behavior for the partial servicing period. Defines how we prorate the license fee when the user modifies the subscription. If not specified, defaults to prorated.
	DebitProrationBehavior V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior `json:"debit_proration_behavior"`
}

// Overrides the behavior for recurring credit grant components when the action takes effect during the service period.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrant struct {
	// Controls credit grant creation behavior during partial periods. If not specified, defaults to full_credits.
	CreateBehavior V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior `json:"create_behavior"`
}

// Configurations for behaviors when the action takes effect during the service period.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehavior struct {
	// Overrides the behavior for license fee components when the action takes effect during the service period.
	LicenseFee *V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFee `json:"license_fee,omitempty"`
	// Overrides the behavior for recurring credit grant components when the action takes effect during the service period.
	RecurringCreditGrant *V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrant `json:"recurring_credit_grant,omitempty"`
	// The type of behavior to override.
	Type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType `json:"type"`
}

// Configurations for overriding behaviors related to the subscription.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverrides struct {
	// Configurations for behaviors when the action takes effect during the service period.
	PartialPeriodBehaviors []*V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverridesPartialPeriodBehavior `json:"partial_period_behaviors"`
}

// Details for modifying a Pricing Plan Subscription.
type V2BillingIntentActionModifyPricingPlanSubscriptionDetails struct {
	// New configurations for the components of the Pricing Plan.
	ComponentConfigurations []*V2BillingIntentActionModifyPricingPlanSubscriptionDetailsComponentConfiguration `json:"component_configurations"`
	// ID of the new Pricing Plan.
	NewPricingPlan string `json:"new_pricing_plan"`
	// Version of the Pricing Plan to use.
	NewPricingPlanVersion string `json:"new_pricing_plan_version"`
	// Configurations for overriding behaviors related to the subscription.
	Overrides *V2BillingIntentActionModifyPricingPlanSubscriptionDetailsOverrides `json:"overrides,omitempty"`
	// ID of the Pricing Plan Subscription to modify.
	PricingPlanSubscription string `json:"pricing_plan_subscription"`
}

// Details for a modify action.
type V2BillingIntentActionModify struct {
	// Allows users to override the collect at behavior.
	CollectAt V2BillingIntentActionModifyCollectAt `json:"collect_at"`
	// When the modify action takes effect. If not specified, the default behavior is on_reserve.
	EffectiveAt *V2BillingIntentActionModifyEffectiveAt `json:"effective_at"`
	// Details for modifying a Pricing Plan Subscription.
	PricingPlanSubscriptionDetails *V2BillingIntentActionModifyPricingPlanSubscriptionDetails `json:"pricing_plan_subscription_details,omitempty"`
	// Type of the action details.
	Type V2BillingIntentActionModifyType `json:"type"`
}

// When the remove action takes effect. If not specified, defaults to on_reserve.
type V2BillingIntentActionRemoveEffectiveAt struct {
	// When the remove action takes effect.
	Type V2BillingIntentActionRemoveEffectiveAtType `json:"type"`
}

// Details for a remove action.
type V2BillingIntentActionRemove struct {
	// When the remove action takes effect. If not specified, defaults to on_reserve.
	EffectiveAt *V2BillingIntentActionRemoveEffectiveAt `json:"effective_at,omitempty"`
	// The ID of the discount rule to remove for future invoices.
	InvoiceDiscountRule string `json:"invoice_discount_rule,omitempty"`
	// The ID of the spend modifier rule removed.
	SpendModifierRule string `json:"spend_modifier_rule,omitempty"`
	// Type of the remove action.
	Type V2BillingIntentActionRemoveType `json:"type"`
}

// When the subscribe action takes effect. If not specified, the default behavior is on_reserve.
type V2BillingIntentActionSubscribeEffectiveAt struct {
	// The timestamp at which the subscribe action takes effect. Only present if type is timestamp.
	Timestamp time.Time `json:"timestamp,omitempty"`
	// When the subscribe action takes effect.
	Type V2BillingIntentActionSubscribeEffectiveAtType `json:"type"`
}

// Configurations for the components of the Pricing Plan.
type V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsComponentConfiguration struct {
	// Lookup key for the pricing plan component.
	LookupKey string `json:"lookup_key,omitempty"`
	// ID of the pricing plan component.
	PricingPlanComponent string `json:"pricing_plan_component,omitempty"`
	// Quantity of the component to be used.
	Quantity int64 `json:"quantity,omitempty"`
}

// Overrides the behavior for license fee components when the action takes effect during the service period.
type V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFee struct {
	// The proration behavior for the partial servicing period. Defines how we prorate the license fee when the user is subscribing. If not specified, defaults to prorated.
	DebitProrationBehavior V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFeeDebitProrationBehavior `json:"debit_proration_behavior"`
}

// Overrides the behavior for recurring credit grant components when the action takes effect during the service period.
type V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrant struct {
	// Controls credit grant creation behavior during partial periods. If not specified, defaults to full_credits.
	CreateBehavior V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrantCreateBehavior `json:"create_behavior"`
}

// Configurations for behaviors when the action takes effect during the service period.
type V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehavior struct {
	// Overrides the behavior for license fee components when the action takes effect during the service period.
	LicenseFee *V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorLicenseFee `json:"license_fee,omitempty"`
	// Overrides the behavior for recurring credit grant components when the action takes effect during the service period.
	RecurringCreditGrant *V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorRecurringCreditGrant `json:"recurring_credit_grant,omitempty"`
	// The type of behavior to override.
	Type V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehaviorType `json:"type"`
}

// Configurations for overriding behaviors related to the subscription.
type V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverrides struct {
	// Configurations for behaviors when the action takes effect during the service period.
	PartialPeriodBehaviors []*V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverridesPartialPeriodBehavior `json:"partial_period_behaviors"`
}

// Details for subscribing to a Pricing Plan.
type V2BillingIntentActionSubscribePricingPlanSubscriptionDetails struct {
	// Configurations for the components of the Pricing Plan.
	ComponentConfigurations []*V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsComponentConfiguration `json:"component_configurations"`
	// Set of [key-value pairs](https://docs.stripe.com/docs/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// Configurations for overriding behaviors related to the subscription.
	Overrides *V2BillingIntentActionSubscribePricingPlanSubscriptionDetailsOverrides `json:"overrides,omitempty"`
	// ID of the Pricing Plan to subscribe to.
	PricingPlan string `json:"pricing_plan"`
	// ID of the created Pricing Plan Subscription. This is only present once the Billing Intent is committed and the Pricing Plan Subscription is created.
	PricingPlanSubscription string `json:"pricing_plan_subscription,omitempty"`
	// Version of the Pricing Plan to use.
	PricingPlanVersion string `json:"pricing_plan_version"`
}

// A list of up to 20 subscription items, each with an attached price.
type V2BillingIntentActionSubscribeSubscriptionDetailsItem struct {
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// The ID of the price object.
	Price string `json:"price"`
	// Quantity for this item. If not provided, defaults to 1.
	Quantity int64 `json:"quantity,omitempty"`
}

// Details for subscribing to a subscription.
type V2BillingIntentActionSubscribeSubscriptionDetails struct {
	// The subscription's description, meant to be displayable to the customer.
	// Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description string `json:"description,omitempty"`
	// A list of up to 20 subscription items, each with an attached price.
	Items []*V2BillingIntentActionSubscribeSubscriptionDetailsItem `json:"items"`
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// The ID of the created Subscription. This is only present once the
	// Billing Intent is committed and the Subscription is created.
	Subscription string `json:"subscription,omitempty"`
}

// Details for a subscribe action.
type V2BillingIntentActionSubscribe struct {
	// Allows users to override the collect at behavior.
	CollectAt V2BillingIntentActionSubscribeCollectAt `json:"collect_at"`
	// When the subscribe action takes effect. If not specified, the default behavior is on_reserve.
	EffectiveAt *V2BillingIntentActionSubscribeEffectiveAt `json:"effective_at"`
	// Details for subscribing to a Pricing Plan.
	PricingPlanSubscriptionDetails *V2BillingIntentActionSubscribePricingPlanSubscriptionDetails `json:"pricing_plan_subscription_details,omitempty"`
	// Details for subscribing to a subscription.
	SubscriptionDetails *V2BillingIntentActionSubscribeSubscriptionDetails `json:"subscription_details,omitempty"`
	// Type of the action details.
	Type V2BillingIntentActionSubscribeType `json:"type"`
}

// A Billing Intent Action represents a specific operation within a Billing Intent, such as subscribing to a Pricing Plan,
// modifying a subscription's quantity, or deactivating service. Each action has a specific type and associated details that
// define what change will be made when the Intent is committed.
type V2BillingIntentAction struct {
	APIResource
	// Details for an apply action.
	Apply *V2BillingIntentActionApply `json:"apply,omitempty"`
	// Time at which the object was created.
	Created time.Time `json:"created"`
	// Details for a deactivate action.
	Deactivate *V2BillingIntentActionDeactivate `json:"deactivate,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// Details for a modify action.
	Modify *V2BillingIntentActionModify `json:"modify,omitempty"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// Details for a remove action.
	Remove *V2BillingIntentActionRemove `json:"remove,omitempty"`
	// Details for a subscribe action.
	Subscribe *V2BillingIntentActionSubscribe `json:"subscribe,omitempty"`
	// Type of the Billing Intent Action.
	Type V2BillingIntentActionType `json:"type"`
}
