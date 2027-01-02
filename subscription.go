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

// If Stripe disabled automatic tax, this enum describes why.
type SubscriptionAutomaticTaxDisabledReason string

// List of values that SubscriptionAutomaticTaxDisabledReason can take
const (
	SubscriptionAutomaticTaxDisabledReasonRequiresLocationInputs SubscriptionAutomaticTaxDisabledReason = "requires_location_inputs"
)

// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
type SubscriptionAutomaticTaxEnablementDetailsSource string

// List of values that SubscriptionAutomaticTaxEnablementDetailsSource can take
const (
	SubscriptionAutomaticTaxEnablementDetailsSourceExplicit                    SubscriptionAutomaticTaxEnablementDetailsSource = "explicit"
	SubscriptionAutomaticTaxEnablementDetailsSourceManagedPayments             SubscriptionAutomaticTaxEnablementDetailsSource = "managed_payments"
	SubscriptionAutomaticTaxEnablementDetailsSourceTaxIntegrationConfiguration SubscriptionAutomaticTaxEnablementDetailsSource = "tax_integration_configuration"
)

// Type of the account referenced.
type SubscriptionAutomaticTaxLiabilityType string

// List of values that SubscriptionAutomaticTaxLiabilityType can take
const (
	SubscriptionAutomaticTaxLiabilityTypeAccount     SubscriptionAutomaticTaxLiabilityType = "account"
	SubscriptionAutomaticTaxLiabilityTypeApplication SubscriptionAutomaticTaxLiabilityType = "application"
	SubscriptionAutomaticTaxLiabilityTypeSelf        SubscriptionAutomaticTaxLiabilityType = "self"
)

// Controls how invoices and invoice items display proration amounts and discount amounts.
type SubscriptionBillingModeFlexibleProrationDiscounts string

// List of values that SubscriptionBillingModeFlexibleProrationDiscounts can take
const (
	SubscriptionBillingModeFlexibleProrationDiscountsIncluded SubscriptionBillingModeFlexibleProrationDiscounts = "included"
	SubscriptionBillingModeFlexibleProrationDiscountsItemized SubscriptionBillingModeFlexibleProrationDiscounts = "itemized"
)

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type SubscriptionBillingModeType string

// List of values that SubscriptionBillingModeType can take
const (
	SubscriptionBillingModeTypeClassic  SubscriptionBillingModeType = "classic"
	SubscriptionBillingModeTypeFlexible SubscriptionBillingModeType = "flexible"
)

// Controls which subscription items the billing schedule applies to.
type SubscriptionBillingScheduleAppliesToType string

// List of values that SubscriptionBillingScheduleAppliesToType can take
const (
	SubscriptionBillingScheduleAppliesToTypePrice SubscriptionBillingScheduleAppliesToType = "price"
)

// Specifies billing duration. Either `day`, `week`, `month` or `year`.
type SubscriptionBillingScheduleBillUntilDurationInterval string

// List of values that SubscriptionBillingScheduleBillUntilDurationInterval can take
const (
	SubscriptionBillingScheduleBillUntilDurationIntervalDay   SubscriptionBillingScheduleBillUntilDurationInterval = "day"
	SubscriptionBillingScheduleBillUntilDurationIntervalMonth SubscriptionBillingScheduleBillUntilDurationInterval = "month"
	SubscriptionBillingScheduleBillUntilDurationIntervalWeek  SubscriptionBillingScheduleBillUntilDurationInterval = "week"
	SubscriptionBillingScheduleBillUntilDurationIntervalYear  SubscriptionBillingScheduleBillUntilDurationInterval = "year"
)

// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
type SubscriptionBillingScheduleBillUntilType string

// List of values that SubscriptionBillingScheduleBillUntilType can take
const (
	SubscriptionBillingScheduleBillUntilTypeDuration  SubscriptionBillingScheduleBillUntilType = "duration"
	SubscriptionBillingScheduleBillUntilTypeTimestamp SubscriptionBillingScheduleBillUntilType = "timestamp"
)

// The customer submitted reason for why they canceled, if the subscription was canceled explicitly by the user.
type SubscriptionCancellationDetailsFeedback string

// List of values that SubscriptionCancellationDetailsFeedback can take
const (
	SubscriptionCancellationDetailsFeedbackCustomerService SubscriptionCancellationDetailsFeedback = "customer_service"
	SubscriptionCancellationDetailsFeedbackLowQuality      SubscriptionCancellationDetailsFeedback = "low_quality"
	SubscriptionCancellationDetailsFeedbackMissingFeatures SubscriptionCancellationDetailsFeedback = "missing_features"
	SubscriptionCancellationDetailsFeedbackOther           SubscriptionCancellationDetailsFeedback = "other"
	SubscriptionCancellationDetailsFeedbackSwitchedService SubscriptionCancellationDetailsFeedback = "switched_service"
	SubscriptionCancellationDetailsFeedbackTooComplex      SubscriptionCancellationDetailsFeedback = "too_complex"
	SubscriptionCancellationDetailsFeedbackTooExpensive    SubscriptionCancellationDetailsFeedback = "too_expensive"
	SubscriptionCancellationDetailsFeedbackUnused          SubscriptionCancellationDetailsFeedback = "unused"
)

// Why this subscription was canceled.
type SubscriptionCancellationDetailsReason string

// List of values that SubscriptionCancellationDetailsReason can take
const (
	SubscriptionCancellationDetailsReasonCanceledByRetentionPolicy SubscriptionCancellationDetailsReason = "canceled_by_retention_policy"
	SubscriptionCancellationDetailsReasonCancellationRequested     SubscriptionCancellationDetailsReason = "cancellation_requested"
	SubscriptionCancellationDetailsReasonPaymentDisputed           SubscriptionCancellationDetailsReason = "payment_disputed"
	SubscriptionCancellationDetailsReasonPaymentFailed             SubscriptionCancellationDetailsReason = "payment_failed"
)

// Reason collection requires attention.
type SubscriptionCollectionDetailsRequiresAttentionReason string

// List of values that SubscriptionCollectionDetailsRequiresAttentionReason can take
const (
	SubscriptionCollectionDetailsRequiresAttentionReasonFailedInvoiceFinalization SubscriptionCollectionDetailsRequiresAttentionReason = "failed_invoice_finalization"
)

// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this subscription at the end of the cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`.
type SubscriptionCollectionMethod string

// List of values that SubscriptionCollectionMethod can take
const (
	SubscriptionCollectionMethodChargeAutomatically SubscriptionCollectionMethod = "charge_automatically"
	SubscriptionCollectionMethodSendInvoice         SubscriptionCollectionMethod = "send_invoice"
)

// Type of the account referenced.
type SubscriptionInvoiceSettingsIssuerType string

// List of values that SubscriptionInvoiceSettingsIssuerType can take
const (
	SubscriptionInvoiceSettingsIssuerTypeAccount     SubscriptionInvoiceSettingsIssuerType = "account"
	SubscriptionInvoiceSettingsIssuerTypeApplication SubscriptionInvoiceSettingsIssuerType = "application"
	SubscriptionInvoiceSettingsIssuerTypeSelf        SubscriptionInvoiceSettingsIssuerType = "self"
)

// The type of error encountered by the price migration.
type SubscriptionLastPriceMigrationErrorType string

// List of values that SubscriptionLastPriceMigrationErrorType can take
const (
	SubscriptionLastPriceMigrationErrorTypePriceUniquenessViolation SubscriptionLastPriceMigrationErrorType = "price_uniqueness_violation"
)

// The payment collection behavior for this subscription while paused.
type SubscriptionPauseCollectionBehavior string

// List of values that SubscriptionPauseCollectionBehavior can take
const (
	SubscriptionPauseCollectionBehaviorKeepAsDraft       SubscriptionPauseCollectionBehavior = "keep_as_draft"
	SubscriptionPauseCollectionBehaviorMarkUncollectible SubscriptionPauseCollectionBehavior = "mark_uncollectible"
	SubscriptionPauseCollectionBehaviorVoid              SubscriptionPauseCollectionBehavior = "void"
)

// Transaction type of the mandate.
type SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypeBusiness SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "business"
	SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypePersonal SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "personal"
)

// Bank account verification method. The default value is `automatic`.
type SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodAutomatic     SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "automatic"
	SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodInstant       SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "instant"
	SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodMicrodeposits SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "microdeposits"
)

type SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethodAutomatic             SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod = "automatic"
	SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethodInstant               SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod = "instant"
	SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethodPayerNameVerification SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod = "payer_name_verification"
)

// Type of registration the company or entity holds in their registered country.
type SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeChEin       SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "ch_ein"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeDEHrb       SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "de_hrb"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeDkCvr       SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "dk_cvr"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeESCIF       SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "es_cif"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeFITunnus    SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "fi_tunnus"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeFRSiren     SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "fr_siren"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeFRSiret     SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "fr_siret"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeITRea       SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "it_rea"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeNLKvk       SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "nl_kvk"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeNoOrgNumber SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "no_org_number"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeNoPno       SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "no_pno"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeSeOrgNumber SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "se_org_number"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeSePno       SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "se_pno"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeUkCrn       SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "uk_crn"
)

// Indicates the mandate amount type.
type SubscriptionPaymentSettingsPaymentMethodOptionsBizumMandateOptionsAmountType string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsBizumMandateOptionsAmountType can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsBizumMandateOptionsAmountTypeFixed SubscriptionPaymentSettingsPaymentMethodOptionsBizumMandateOptionsAmountType = "fixed"
)

// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
type SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptionsAmountType string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptionsAmountType can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptionsAmountTypeFixed   SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptionsAmountType = "fixed"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptionsAmountTypeMaximum SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptionsAmountType = "maximum"
)

// Selected network to process this Subscription on. Depends on the available networks of the card attached to the Subscription. Can be only set confirm-time.
type SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkAmex            SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "amex"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkCartesBancaires SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "cartes_bancaires"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkDiners          SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "diners"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkDiscover        SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "discover"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkEFTPOSAU        SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "eftpos_au"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkGirocard        SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "girocard"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkInterac         SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "interac"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkJCB             SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "jcb"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkLink            SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "link"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkMastercard      SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "mastercard"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkUnionpay        SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "unionpay"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkUnknown         SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "unknown"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardNetworkVisa            SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork = "visa"
)

// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
type SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecureAny       SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure = "any"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecureAutomatic SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure = "automatic"
	SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecureChallenge SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure = "challenge"
)

// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
type SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingTypeBankTransfer SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType = "bank_transfer"
)

// Only `maximum` is supported.
type SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountTypeFixed   SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType = "fixed"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountTypeMaximum SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType = "maximum"
)

// The purpose for which payments are made. Has a default value based on your merchant category code.
type SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeDependantSupport SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "dependant_support"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeGovernment       SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "government"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeLoan             SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "loan"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeMortgage         SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "mortgage"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeOther            SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "other"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposePension          SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "pension"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposePersonal         SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "personal"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeRetail           SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "retail"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeSalary           SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "salary"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeTax              SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "tax"
	SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeUtility          SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "utility"
)

// Determines if the amount includes the IOF tax.
type SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsAmountIncludesIof string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsAmountIncludesIof can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsAmountIncludesIofAlways SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsAmountIncludesIof = "always"
	SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsAmountIncludesIofNever  SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsAmountIncludesIof = "never"
)

// Schedule at which the future payments will be charged.
type SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentSchedule string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentSchedule can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentScheduleHalfyearly SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "halfyearly"
	SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentScheduleMonthly    SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "monthly"
	SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentScheduleQuarterly  SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "quarterly"
	SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentScheduleWeekly     SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "weekly"
	SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentScheduleYearly     SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "yearly"
)

// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
type SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountTypeFixed   SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType = "fixed"
	SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountTypeMaximum SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType = "maximum"
)

// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategoryChecking SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "checking"
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategorySavings  SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "savings"
)

// The list of permissions to request. The `payment_method` permission must be included.
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionBalances      SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "balances"
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionOwnership     SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "ownership"
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionPaymentMethod SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "payment_method"
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionTransactions  SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "transactions"
)

// Data features requested to be retrieved upon account creation.
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchBalances         SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "balances"
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchInferredBalances SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "inferred_balances"
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchOwnership        SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "ownership"
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchTransactions     SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "transactions"
)

// Bank account verification method. The default value is `automatic`.
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethodAutomatic     SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod = "automatic"
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethodInstant       SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod = "instant"
	SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethodMicrodeposits SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod = "microdeposits"
)

// The client type that the end customer will pay from.
type SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClient string

// List of values that SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClient can take
const (
	SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClientAndroid   SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClient = "android"
	SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClientIOS       SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClient = "ios"
	SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClientMobileWeb SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClient = "mobile_web"
	SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClientWeb       SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClient = "web"
)

// The list of payment method types to provide to every invoice created by the subscription. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice).
type SubscriptionPaymentSettingsPaymentMethodType string

// List of values that SubscriptionPaymentSettingsPaymentMethodType can take
const (
	SubscriptionPaymentSettingsPaymentMethodTypeACHCreditTransfer  SubscriptionPaymentSettingsPaymentMethodType = "ach_credit_transfer"
	SubscriptionPaymentSettingsPaymentMethodTypeACHDebit           SubscriptionPaymentSettingsPaymentMethodType = "ach_debit"
	SubscriptionPaymentSettingsPaymentMethodTypeACSSDebit          SubscriptionPaymentSettingsPaymentMethodType = "acss_debit"
	SubscriptionPaymentSettingsPaymentMethodTypeAffirm             SubscriptionPaymentSettingsPaymentMethodType = "affirm"
	SubscriptionPaymentSettingsPaymentMethodTypeAlipay             SubscriptionPaymentSettingsPaymentMethodType = "alipay"
	SubscriptionPaymentSettingsPaymentMethodTypeAmazonPay          SubscriptionPaymentSettingsPaymentMethodType = "amazon_pay"
	SubscriptionPaymentSettingsPaymentMethodTypeAUBECSDebit        SubscriptionPaymentSettingsPaymentMethodType = "au_becs_debit"
	SubscriptionPaymentSettingsPaymentMethodTypeBACSDebit          SubscriptionPaymentSettingsPaymentMethodType = "bacs_debit"
	SubscriptionPaymentSettingsPaymentMethodTypeBancontact         SubscriptionPaymentSettingsPaymentMethodType = "bancontact"
	SubscriptionPaymentSettingsPaymentMethodTypeBillie             SubscriptionPaymentSettingsPaymentMethodType = "billie"
	SubscriptionPaymentSettingsPaymentMethodTypeBizum              SubscriptionPaymentSettingsPaymentMethodType = "bizum"
	SubscriptionPaymentSettingsPaymentMethodTypeBLIK               SubscriptionPaymentSettingsPaymentMethodType = "blik"
	SubscriptionPaymentSettingsPaymentMethodTypeBoleto             SubscriptionPaymentSettingsPaymentMethodType = "boleto"
	SubscriptionPaymentSettingsPaymentMethodTypeCard               SubscriptionPaymentSettingsPaymentMethodType = "card"
	SubscriptionPaymentSettingsPaymentMethodTypeCashApp            SubscriptionPaymentSettingsPaymentMethodType = "cashapp"
	SubscriptionPaymentSettingsPaymentMethodTypeCheckScan          SubscriptionPaymentSettingsPaymentMethodType = "check_scan"
	SubscriptionPaymentSettingsPaymentMethodTypeCrypto             SubscriptionPaymentSettingsPaymentMethodType = "crypto"
	SubscriptionPaymentSettingsPaymentMethodTypeCustom             SubscriptionPaymentSettingsPaymentMethodType = "custom"
	SubscriptionPaymentSettingsPaymentMethodTypeCustomerBalance    SubscriptionPaymentSettingsPaymentMethodType = "customer_balance"
	SubscriptionPaymentSettingsPaymentMethodTypeEPS                SubscriptionPaymentSettingsPaymentMethodType = "eps"
	SubscriptionPaymentSettingsPaymentMethodTypeFPX                SubscriptionPaymentSettingsPaymentMethodType = "fpx"
	SubscriptionPaymentSettingsPaymentMethodTypeGiropay            SubscriptionPaymentSettingsPaymentMethodType = "giropay"
	SubscriptionPaymentSettingsPaymentMethodTypeGrabpay            SubscriptionPaymentSettingsPaymentMethodType = "grabpay"
	SubscriptionPaymentSettingsPaymentMethodTypeIDBankTransfer     SubscriptionPaymentSettingsPaymentMethodType = "id_bank_transfer"
	SubscriptionPaymentSettingsPaymentMethodTypeIDEAL              SubscriptionPaymentSettingsPaymentMethodType = "ideal"
	SubscriptionPaymentSettingsPaymentMethodTypeJPCreditTransfer   SubscriptionPaymentSettingsPaymentMethodType = "jp_credit_transfer"
	SubscriptionPaymentSettingsPaymentMethodTypeKakaoPay           SubscriptionPaymentSettingsPaymentMethodType = "kakao_pay"
	SubscriptionPaymentSettingsPaymentMethodTypeKlarna             SubscriptionPaymentSettingsPaymentMethodType = "klarna"
	SubscriptionPaymentSettingsPaymentMethodTypeKonbini            SubscriptionPaymentSettingsPaymentMethodType = "konbini"
	SubscriptionPaymentSettingsPaymentMethodTypeKrCard             SubscriptionPaymentSettingsPaymentMethodType = "kr_card"
	SubscriptionPaymentSettingsPaymentMethodTypeLink               SubscriptionPaymentSettingsPaymentMethodType = "link"
	SubscriptionPaymentSettingsPaymentMethodTypeMbWay              SubscriptionPaymentSettingsPaymentMethodType = "mb_way"
	SubscriptionPaymentSettingsPaymentMethodTypeMomo               SubscriptionPaymentSettingsPaymentMethodType = "momo"
	SubscriptionPaymentSettingsPaymentMethodTypeMultibanco         SubscriptionPaymentSettingsPaymentMethodType = "multibanco"
	SubscriptionPaymentSettingsPaymentMethodTypeNaverPay           SubscriptionPaymentSettingsPaymentMethodType = "naver_pay"
	SubscriptionPaymentSettingsPaymentMethodTypeNzBankAccount      SubscriptionPaymentSettingsPaymentMethodType = "nz_bank_account"
	SubscriptionPaymentSettingsPaymentMethodTypeP24                SubscriptionPaymentSettingsPaymentMethodType = "p24"
	SubscriptionPaymentSettingsPaymentMethodTypePayByBank          SubscriptionPaymentSettingsPaymentMethodType = "pay_by_bank"
	SubscriptionPaymentSettingsPaymentMethodTypePayco              SubscriptionPaymentSettingsPaymentMethodType = "payco"
	SubscriptionPaymentSettingsPaymentMethodTypePayNow             SubscriptionPaymentSettingsPaymentMethodType = "paynow"
	SubscriptionPaymentSettingsPaymentMethodTypePaypal             SubscriptionPaymentSettingsPaymentMethodType = "paypal"
	SubscriptionPaymentSettingsPaymentMethodTypePaypay             SubscriptionPaymentSettingsPaymentMethodType = "paypay"
	SubscriptionPaymentSettingsPaymentMethodTypePayto              SubscriptionPaymentSettingsPaymentMethodType = "payto"
	SubscriptionPaymentSettingsPaymentMethodTypePix                SubscriptionPaymentSettingsPaymentMethodType = "pix"
	SubscriptionPaymentSettingsPaymentMethodTypePromptPay          SubscriptionPaymentSettingsPaymentMethodType = "promptpay"
	SubscriptionPaymentSettingsPaymentMethodTypeRevolutPay         SubscriptionPaymentSettingsPaymentMethodType = "revolut_pay"
	SubscriptionPaymentSettingsPaymentMethodTypeSatispay           SubscriptionPaymentSettingsPaymentMethodType = "satispay"
	SubscriptionPaymentSettingsPaymentMethodTypeSEPACreditTransfer SubscriptionPaymentSettingsPaymentMethodType = "sepa_credit_transfer"
	SubscriptionPaymentSettingsPaymentMethodTypeSEPADebit          SubscriptionPaymentSettingsPaymentMethodType = "sepa_debit"
	SubscriptionPaymentSettingsPaymentMethodTypeSequra             SubscriptionPaymentSettingsPaymentMethodType = "sequra"
	SubscriptionPaymentSettingsPaymentMethodTypeSofort             SubscriptionPaymentSettingsPaymentMethodType = "sofort"
	SubscriptionPaymentSettingsPaymentMethodTypeStripeBalance      SubscriptionPaymentSettingsPaymentMethodType = "stripe_balance"
	SubscriptionPaymentSettingsPaymentMethodTypeSwish              SubscriptionPaymentSettingsPaymentMethodType = "swish"
	SubscriptionPaymentSettingsPaymentMethodTypeTossPay            SubscriptionPaymentSettingsPaymentMethodType = "toss_pay"
	SubscriptionPaymentSettingsPaymentMethodTypeTouchNGo           SubscriptionPaymentSettingsPaymentMethodType = "touch_n_go"
	SubscriptionPaymentSettingsPaymentMethodTypeTruemoney          SubscriptionPaymentSettingsPaymentMethodType = "truemoney"
	SubscriptionPaymentSettingsPaymentMethodTypeTWINT              SubscriptionPaymentSettingsPaymentMethodType = "twint"
	SubscriptionPaymentSettingsPaymentMethodTypeUpi                SubscriptionPaymentSettingsPaymentMethodType = "upi"
	SubscriptionPaymentSettingsPaymentMethodTypeUSBankAccount      SubscriptionPaymentSettingsPaymentMethodType = "us_bank_account"
	SubscriptionPaymentSettingsPaymentMethodTypeVipps              SubscriptionPaymentSettingsPaymentMethodType = "vipps"
	SubscriptionPaymentSettingsPaymentMethodTypeWeChatPay          SubscriptionPaymentSettingsPaymentMethodType = "wechat_pay"
)

// Configure whether Stripe updates `subscription.default_payment_method` when payment succeeds. Defaults to `off`.
type SubscriptionPaymentSettingsSaveDefaultPaymentMethod string

// List of values that SubscriptionPaymentSettingsSaveDefaultPaymentMethod can take
const (
	SubscriptionPaymentSettingsSaveDefaultPaymentMethodOff            SubscriptionPaymentSettingsSaveDefaultPaymentMethod = "off"
	SubscriptionPaymentSettingsSaveDefaultPaymentMethodOnSubscription SubscriptionPaymentSettingsSaveDefaultPaymentMethod = "on_subscription"
)

// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
type SubscriptionPendingInvoiceItemIntervalInterval string

// List of values that SubscriptionPendingInvoiceItemIntervalInterval can take
const (
	SubscriptionPendingInvoiceItemIntervalIntervalDay   SubscriptionPendingInvoiceItemIntervalInterval = "day"
	SubscriptionPendingInvoiceItemIntervalIntervalMonth SubscriptionPendingInvoiceItemIntervalInterval = "month"
	SubscriptionPendingInvoiceItemIntervalIntervalWeek  SubscriptionPendingInvoiceItemIntervalInterval = "week"
	SubscriptionPendingInvoiceItemIntervalIntervalYear  SubscriptionPendingInvoiceItemIntervalInterval = "year"
)

// Whether to cancel or preserve `prebilling` if the subscription is updated during the prebilled period.
type SubscriptionPrebillingUpdateBehavior string

// List of values that SubscriptionPrebillingUpdateBehavior can take
const (
	SubscriptionPrebillingUpdateBehaviorPrebill SubscriptionPrebillingUpdateBehavior = "prebill"
	SubscriptionPrebillingUpdateBehaviorReset   SubscriptionPrebillingUpdateBehavior = "reset"
)

// Possible values are `incomplete`, `incomplete_expired`, `trialing`, `active`, `past_due`, `canceled`, `unpaid`, or `paused`.
//
// For `collection_method=charge_automatically` a subscription moves into `incomplete` if the initial payment attempt fails. A subscription in this status can only have metadata and default_source updated. Once the first invoice is paid, the subscription moves into an `active` status. If the first invoice is not paid within 23 hours, the subscription transitions to `incomplete_expired`. This is a terminal status, the open invoice will be voided and no further invoices will be generated.
//
// A subscription that is currently in a trial period is `trialing` and moves to `active` when the trial period is over.
//
// A subscription can enter a `paused` status in several ways, including [when a trial ends without a payment method](https://docs.stripe.com/billing/subscriptions/trials/free-trials#create-free-trials-without-payment) or when you pause it using the [pause endpoint](https://docs.stripe.com/api/subscriptions/pause). A `paused` subscription doesn't advance to a new billing period or generate invoices until it resumes. The `paused` status is different from [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment), which still generates invoices and leaves the subscription's status unchanged.
//
// If subscription `collection_method=charge_automatically`, it becomes `past_due` when payment is required but cannot be paid (due to failed payment or awaiting additional user actions). Once Stripe has exhausted all payment retry attempts, the subscription will become `canceled` or `unpaid` (depending on your subscriptions settings).
//
// If subscription `collection_method=send_invoice` it becomes `past_due` when its invoice is not paid by the due date, and `canceled` or `unpaid` if it is still not paid by an additional deadline after that. Note that when a subscription has a status of `unpaid`, no subsequent invoices will be attempted (invoices will be created, but then immediately automatically closed). After receiving updated payment information from a customer, you may choose to reopen and pay their closed invoices.
type SubscriptionStatus string

// List of values that SubscriptionStatus can take
const (
	SubscriptionStatusActive            SubscriptionStatus = "active"
	SubscriptionStatusCanceled          SubscriptionStatus = "canceled"
	SubscriptionStatusIncomplete        SubscriptionStatus = "incomplete"
	SubscriptionStatusIncompleteExpired SubscriptionStatus = "incomplete_expired"
	SubscriptionStatusPastDue           SubscriptionStatus = "past_due"
	SubscriptionStatusPaused            SubscriptionStatus = "paused"
	SubscriptionStatusTrialing          SubscriptionStatus = "trialing"
	SubscriptionStatusUnpaid            SubscriptionStatus = "unpaid"
)

// The reason that the subscription was paused.
type SubscriptionStatusDetailsPausedSubscriptionType string

// List of values that SubscriptionStatusDetailsPausedSubscriptionType can take
const (
	SubscriptionStatusDetailsPausedSubscriptionTypeFinalPaymentFailure          SubscriptionStatusDetailsPausedSubscriptionType = "final_payment_failure"
	SubscriptionStatusDetailsPausedSubscriptionTypeFirstPaymentFailure          SubscriptionStatusDetailsPausedSubscriptionType = "first_payment_failure"
	SubscriptionStatusDetailsPausedSubscriptionTypePauseRequested               SubscriptionStatusDetailsPausedSubscriptionType = "pause_requested"
	SubscriptionStatusDetailsPausedSubscriptionTypeSystem                       SubscriptionStatusDetailsPausedSubscriptionType = "system"
	SubscriptionStatusDetailsPausedSubscriptionTypeTrialEndWithoutPaymentMethod SubscriptionStatusDetailsPausedSubscriptionType = "trial_end_without_payment_method"
)

// The type of pause.
type SubscriptionStatusDetailsPausedType string

// List of values that SubscriptionStatusDetailsPausedType can take
const (
	SubscriptionStatusDetailsPausedTypeSubscription SubscriptionStatusDetailsPausedType = "subscription"
)

// Indicates how the subscription's billing cycle anchor is reset when a trial ends. If not set, the default is `now`.
type SubscriptionTrialSettingsEndBehaviorBillingCycleAnchor string

// List of values that SubscriptionTrialSettingsEndBehaviorBillingCycleAnchor can take
const (
	SubscriptionTrialSettingsEndBehaviorBillingCycleAnchorNow       SubscriptionTrialSettingsEndBehaviorBillingCycleAnchor = "now"
	SubscriptionTrialSettingsEndBehaviorBillingCycleAnchorUnchanged SubscriptionTrialSettingsEndBehaviorBillingCycleAnchor = "unchanged"
)

// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
type SubscriptionTrialSettingsEndBehaviorMissingPaymentMethod string

// List of values that SubscriptionTrialSettingsEndBehaviorMissingPaymentMethod can take
const (
	SubscriptionTrialSettingsEndBehaviorMissingPaymentMethodCancel        SubscriptionTrialSettingsEndBehaviorMissingPaymentMethod = "cancel"
	SubscriptionTrialSettingsEndBehaviorMissingPaymentMethodCreateInvoice SubscriptionTrialSettingsEndBehaviorMissingPaymentMethod = "create_invoice"
	SubscriptionTrialSettingsEndBehaviorMissingPaymentMethodPause         SubscriptionTrialSettingsEndBehaviorMissingPaymentMethod = "pause"
)

// Details about why this subscription was cancelled
type SubscriptionCancelCancellationDetailsParams struct {
	// Additional comments about why the user canceled the subscription, if the subscription was canceled explicitly by the user.
	Comment *string `form:"comment" json:"comment,omitempty"`
	// The customer submitted reason for why they canceled, if the subscription was canceled explicitly by the user.
	Feedback *string `form:"feedback" json:"feedback,omitempty"`
	// Customized feedback options that provide deeper insight into why the subscription was canceled, if the subscription was canceled explicitly by the user.
	FeedbackOption *string                                                 `form:"feedback_option" json:"feedback_option,omitempty"`
	UnsetFields    []SubscriptionCancelCancellationDetailsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionCancelCancellationDetailsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCancelCancellationDetailsParams.
type SubscriptionCancelCancellationDetailsParamsUnsetField string

const (
	SubscriptionCancelCancellationDetailsParamsUnsetFieldComment  SubscriptionCancelCancellationDetailsParamsUnsetField = "comment"
	SubscriptionCancelCancellationDetailsParamsUnsetFieldFeedback SubscriptionCancelCancellationDetailsParamsUnsetField = "feedback"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCancelCancellationDetailsParams) AddUnsetField(field SubscriptionCancelCancellationDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Cancels a customer's subscription immediately. The customer won't be charged again for the subscription. After it's canceled, the subscription is largely immutable. You can still update its [metadata](https://docs.stripe.com/metadata) and cancellation_details.
//
// Pending invoice items are included on a final invoice if you generate one. Otherwise, they remain pending and can be billed on another invoice for the customer. To prevent billing, manually [delete](https://docs.stripe.com/api/invoiceitems/delete) them. If you've set the subscription to cancel at the end of the period, any pending prorations are also left in place and collected at the end of the period. But if the subscription is set to cancel immediately, pending prorations are removed if invoice_now and prorate are both set to false.
//
// By default, upon subscription cancellation, Stripe stops automatic collection of all finalized invoices for the customer. This is intended to prevent unexpected payment attempts after the customer has canceled a subscription. However, you can resume automatic collection of the invoices manually after subscription cancellation to have us proceed. Or, you could check for unpaid invoices before allowing the customer to cancel the subscription at all.
type SubscriptionCancelParams struct {
	Params `form:"*"`
	// Details about why this subscription was cancelled
	CancellationDetails *SubscriptionCancelCancellationDetailsParams `form:"cancellation_details" json:"cancellation_details,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Will generate a final invoice that invoices for any un-invoiced metered usage and new/pending proration invoice items. Defaults to `false`.
	InvoiceNow *bool `form:"invoice_now" json:"invoice_now,omitempty"`
	// Will generate a proration invoice item that credits remaining unused time until the subscription period end. Defaults to `false`.
	Prorate *bool `form:"prorate" json:"prorate,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SubscriptionCancelParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves the subscription with the given ID.
type SubscriptionParams struct {
	Params `form:"*"`
	// A list of prices and quantities that will generate invoice items appended to the next invoice for this subscription. You may pass up to 20 items.
	AddInvoiceItems []*SubscriptionAddInvoiceItemParams `form:"add_invoice_items" json:"add_invoice_items,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. The request must be made by a platform account on a connected account in order to set an application fee percentage. For more information, see the application fees [documentation](https://docs.stripe.com/connect/subscriptions#collect-fees).
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
	// Automatic tax settings for this subscription. We recommend you only include this parameter when the existing value is being changed.
	AutomaticTax *SubscriptionAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// A past timestamp to backdate the subscription's start date to. If set, the first invoice will contain line items for the timespan between the start date and the current time. Can be combined with trials and the billing cycle anchor.
	BackdateStartDate *int64 `form:"backdate_start_date" json:"backdate_start_date,omitempty"`
	// A future timestamp in UTC format to anchor the subscription's [billing cycle](https://docs.stripe.com/subscriptions/billing-cycle). The anchor is the reference point that aligns future billing cycle dates. It sets the day of week for `week` intervals, the day of month for `month` and `year` intervals, and the month of year for `year` intervals.
	BillingCycleAnchor *int64 `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Mutually exclusive with billing_cycle_anchor and only valid with monthly and yearly price intervals. When provided, the billing_cycle_anchor is set to the next occurrence of the day_of_month at the hour, minute, and second UTC.
	BillingCycleAnchorConfig    *SubscriptionBillingCycleAnchorConfigParams `form:"billing_cycle_anchor_config" json:"billing_cycle_anchor_config,omitempty"`
	BillingCycleAnchorNow       *bool                                       `form:"-"` // See custom AppendTo
	BillingCycleAnchorUnchanged *bool                                       `form:"-"` // See custom AppendTo
	// The Billing Group which controls the timing of recurring invoice generation for this subscription. If unset, the subscription will bill according to its own configured schedule and create its own invoices. If set, this subscription will be billed by the cadence instead, potentially sharing invoices with the other subscriptions linked to that Cadence.
	BillingGroup *string `form:"billing_group" json:"billing_group,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *SubscriptionBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// An array of billing schedules, which allow you to bill customers in advance for multiple service periods. Requires flexible billing mode and API version 2026-05-27.dahlia or later. Learn more about [prebilling](https://docs.stripe.com/billing/subscriptions/prebilling).
	BillingSchedules []*SubscriptionBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. When updating, pass an empty string to remove previously-defined thresholds.
	BillingThresholds *SubscriptionBillingThresholdsParams `form:"billing_thresholds" json:"billing_thresholds,omitempty"`
	// A timestamp at which the subscription should cancel. If set to a date before the current period ends, this will cause a proration if prorations have been enabled using `proration_behavior`. If set during a future period, this will always cause a proration for that period.
	CancelAt               *int64 `form:"cancel_at" json:"cancel_at,omitempty"`
	CancelAtMaxBilledUntil *bool  `form:"-"` // See custom AppendTo
	CancelAtMaxPeriodEnd   *bool  `form:"-"` // See custom AppendTo
	CancelAtMinPeriodEnd   *bool  `form:"-"` // See custom AppendTo
	// Indicate whether this subscription should cancel at the end of the current period (`current_period_end`). Defaults to `false`.
	CancelAtPeriodEnd *bool `form:"cancel_at_period_end" json:"cancel_at_period_end,omitempty"`
	// Details about why this subscription was cancelled
	CancellationDetails *SubscriptionCancellationDetailsParams `form:"cancellation_details" json:"cancellation_details,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this subscription at the end of the cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The identifier of the customer to subscribe.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The identifier of the account representing the customer to subscribe.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Number of days a customer has to pay invoices generated by this subscription. Valid only for subscriptions where `collection_method` is set to `send_invoice`.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// ID of the default payment method for the subscription. It must belong to the customer associated with the subscription. This takes precedence over `default_source`. If neither are set, invoices will use the customer's [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/object#customer_object-invoice_settings-default_payment_method) or [default_source](https://docs.stripe.com/api/customers/object#customer_object-default_source). For subscriptions created by Checkout Sessions with Managed Payments enabled, you can't update this field directly through the API. Customers can update it through the Customer Portal.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// ID of the default payment source for the subscription. It must belong to the customer associated with the subscription and be in a chargeable state. If `default_payment_method` is also set, `default_payment_method` will take precedence. If neither are set, invoices will use the customer's [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/object#customer_object-invoice_settings-default_payment_method) or [default_source](https://docs.stripe.com/api/customers/object#customer_object-default_source).
	DefaultSource *string `form:"default_source" json:"default_source,omitempty"`
	// The tax rates that will apply to any subscription item that does not have `tax_rates` set. Invoices created will have their `default_tax_rates` populated from the subscription. Pass an empty string to remove previously-defined tax rates.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// The coupons to redeem into discounts for the subscription. A populated array overwrites the existing discounts on the subscription. If not specified or empty array, it leaves the subscription's discounts unchanged. If empty string, it clears the subscription's discounts.
	Discounts []*SubscriptionDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// All invoices will be billed using the specified settings.
	InvoiceSettings *SubscriptionInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// A list of up to 20 subscription items, each with an attached price.
	Items []*SubscriptionItemsParams `form:"items" json:"items,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Indicates if a customer is on or off-session while an invoice payment is attempted. Defaults to `false` (on-session).
	OffSession *bool `form:"off_session" json:"off_session,omitempty"`
	// The account on behalf of which to charge, for each of the subscription's invoices.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
	PauseCollection *SubscriptionPauseCollectionParams `form:"pause_collection" json:"pause_collection,omitempty"`
	// Controls how Stripe handles the first invoice when payment is required and `collection_method=charge_automatically`. Subscriptions with `collection_method=send_invoice` are automatically activated regardless of the first Invoice status.
	PaymentBehavior *string `form:"payment_behavior" json:"payment_behavior,omitempty"`
	// Payment settings to pass to invoices created by the subscription.
	PaymentSettings *SubscriptionPaymentSettingsParams `form:"payment_settings" json:"payment_settings,omitempty"`
	// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api/invoices/create) for the given subscription at the specified interval.
	PendingInvoiceItemInterval *SubscriptionPendingInvoiceItemIntervalParams `form:"pending_invoice_item_interval" json:"pending_invoice_item_interval,omitempty"`
	// If specified, the invoicing for the given billing cycle iterations will be processed now.
	Prebilling *SubscriptionPrebillingParams `form:"prebilling" json:"prebilling,omitempty"`
	// Token used to resolve the presentment currency and FX rate applied to this subscription's adaptive pricing.
	PricingToken *string `form:"pricing_token" json:"pricing_token,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/billing/subscriptions/prorations) when the billing cycle changes (e.g., when switching plans, resetting `billing_cycle_anchor=now`, or starting a trial), or if an item's `quantity` changes. The default value is `create_prorations`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// If set, prorations will be calculated as though the subscription was updated at the given time. This can be used to apply exactly the same prorations that were previewed with the [create preview](https://stripe.com/docs/api/invoices/create_preview) endpoint. `proration_date` can also be used to implement custom proration logic, such as prorating by day instead of by second, by providing the time that you wish to use for proration calculations.
	ProrationDate *int64 `form:"proration_date" json:"proration_date,omitempty"`
	// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges. This will be unset if you POST an empty value.
	TransferData *SubscriptionTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// Unix timestamp representing the end of the trial period the customer will get before being charged for the first time. This will always overwrite any trials that might apply via a subscribed plan. If set, `trial_end` will override the default trial period of the plan the customer is being subscribed to. The `billing_cycle_anchor` will be updated to the `trial_end` value. The special value `now` can be provided to end the customer's trial immediately. Can be at most two years from `billing_cycle_anchor`.
	TrialEnd    *int64 `form:"trial_end" json:"trial_end,omitempty"`
	TrialEndNow *bool  `form:"-"` // See custom AppendTo
	// Indicates whether the subscription inherits a plan's `trial_period_days` or the trial period of a price specified in `items[].price`. Setting `trial_end` per subscription is preferred, and this defaults to `false`. Setting this flag to `true` together with `trial_end` is not allowed. See [Using trial periods on subscriptions](https://docs.stripe.com/billing/subscriptions/trials/free-trials) to learn more.
	TrialFromPlan *bool `form:"trial_from_plan" json:"trial_from_plan,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time. This will always overwrite any trials that might apply via a subscribed plan. See [Using trial periods on subscriptions](https://docs.stripe.com/billing/subscriptions/trials/free-trials) to learn more.
	TrialPeriodDays *int64 `form:"trial_period_days" json:"trial_period_days,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *SubscriptionTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
	UnsetFields   []SubscriptionParamsUnsetField   `form:"-" json:"-"`
}

// SubscriptionParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionParams.
type SubscriptionParamsUnsetField string

const (
	SubscriptionParamsUnsetFieldApplicationFeePercent      SubscriptionParamsUnsetField = "application_fee_percent"
	SubscriptionParamsUnsetFieldBillingSchedules           SubscriptionParamsUnsetField = "billing_schedules"
	SubscriptionParamsUnsetFieldBillingThresholds          SubscriptionParamsUnsetField = "billing_thresholds"
	SubscriptionParamsUnsetFieldCancelAt                   SubscriptionParamsUnsetField = "cancel_at"
	SubscriptionParamsUnsetFieldDefaultSource              SubscriptionParamsUnsetField = "default_source"
	SubscriptionParamsUnsetFieldDefaultTaxRates            SubscriptionParamsUnsetField = "default_tax_rates"
	SubscriptionParamsUnsetFieldDescription                SubscriptionParamsUnsetField = "description"
	SubscriptionParamsUnsetFieldDiscounts                  SubscriptionParamsUnsetField = "discounts"
	SubscriptionParamsUnsetFieldMetadata                   SubscriptionParamsUnsetField = "metadata"
	SubscriptionParamsUnsetFieldOnBehalfOf                 SubscriptionParamsUnsetField = "on_behalf_of"
	SubscriptionParamsUnsetFieldPauseCollection            SubscriptionParamsUnsetField = "pause_collection"
	SubscriptionParamsUnsetFieldPendingInvoiceItemInterval SubscriptionParamsUnsetField = "pending_invoice_item_interval"
	SubscriptionParamsUnsetFieldTransferData               SubscriptionParamsUnsetField = "transfer_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionParams) AddUnsetField(field SubscriptionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *SubscriptionParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SubscriptionParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// AppendTo implements custom encoding logic for SubscriptionParams.
func (p *SubscriptionParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.BillingCycleAnchorNow) {
		body.Add(form.FormatKey(append(keyParts, "billing_cycle_anchor")), "now")
	}
	if BoolValue(p.BillingCycleAnchorUnchanged) {
		body.Add(form.FormatKey(append(keyParts, "billing_cycle_anchor")), "unchanged")
	}
	if BoolValue(p.CancelAtMaxBilledUntil) {
		body.Add(form.FormatKey(append(keyParts, "cancel_at")), "max_billed_until")
	}
	if BoolValue(p.CancelAtMaxPeriodEnd) {
		body.Add(form.FormatKey(append(keyParts, "cancel_at")), "max_period_end")
	}
	if BoolValue(p.CancelAtMinPeriodEnd) {
		body.Add(form.FormatKey(append(keyParts, "cancel_at")), "min_period_end")
	}
	if BoolValue(p.TrialEndNow) {
		body.Add(form.FormatKey(append(keyParts, "trial_end")), "now")
	}
}

// Time span for the redeemed discount.
type SubscriptionAddInvoiceItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type SubscriptionAddInvoiceItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *SubscriptionAddInvoiceItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons to redeem into discounts for the item.
type SubscriptionAddInvoiceItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *SubscriptionAddInvoiceItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// End of the invoice item period.
type SubscriptionAddInvoiceItemPeriodEndParams struct {
	// A precise Unix timestamp for the end of the invoice item period. Must be greater than or equal to `period.start`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select how to calculate the end of the invoice item period.
	Type *string `form:"type" json:"type"`
}

// Start of the invoice item period.
type SubscriptionAddInvoiceItemPeriodStartParams struct {
	// A precise Unix timestamp for the start of the invoice item period. Must be less than or equal to `period.end`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select how to calculate the start of the invoice item period.
	Type *string `form:"type" json:"type"`
}

// The period associated with this invoice item. If not set, `period.start.type` defaults to `max_item_period_start` and `period.end.type` defaults to `min_item_period_end`.
type SubscriptionAddInvoiceItemPeriodParams struct {
	// End of the invoice item period.
	End *SubscriptionAddInvoiceItemPeriodEndParams `form:"end" json:"end"`
	// Start of the invoice item period.
	Start *SubscriptionAddInvoiceItemPeriodStartParams `form:"start" json:"start"`
}

// A list of prices and quantities that will generate invoice items appended to the next invoice for this subscription. You may pass up to 20 items.
type SubscriptionAddInvoiceItemParams struct {
	// Controls whether discounts apply to this invoice item. Defaults to true if no value is provided.
	Discountable *bool `form:"discountable" json:"discountable,omitempty"`
	// The coupons to redeem into discounts for the item.
	Discounts []*SubscriptionAddInvoiceItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The period associated with this invoice item. If not set, `period.start.type` defaults to `max_item_period_start` and `period.end.type` defaults to `min_item_period_end`.
	Period *SubscriptionAddInvoiceItemPeriodParams `form:"period" json:"period,omitempty"`
	// The ID of the price object. One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
	PriceData *InvoiceItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item. Defaults to 1.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates which apply to the item. When set, the `default_tax_rates` do not apply to this item.
	TaxRates    []*string                                    `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []SubscriptionAddInvoiceItemParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionAddInvoiceItemParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionAddInvoiceItemParams.
type SubscriptionAddInvoiceItemParamsUnsetField string

const (
	SubscriptionAddInvoiceItemParamsUnsetFieldTaxRates SubscriptionAddInvoiceItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionAddInvoiceItemParams) AddUnsetField(field SubscriptionAddInvoiceItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SubscriptionAddInvoiceItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type SubscriptionAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Automatic tax settings for this subscription. We recommend you only include this parameter when the existing value is being changed.
type SubscriptionAutomaticTaxParams struct {
	// Enabled automatic tax calculation which will automatically compute tax rates on all invoices generated by the subscription.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *SubscriptionAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// Configure billing schedule differently for individual subscription items.
type SubscriptionBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Specifies the billing period.
type SubscriptionBillingScheduleBillUntilDurationParams struct {
	// Specifies billing duration. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
type SubscriptionBillingScheduleBillUntilParams struct {
	// Specifies the billing period.
	Duration *SubscriptionBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// The end date of the billing schedule.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
	Type *string `form:"type" json:"type"`
}

// An array of billing schedules, which allow you to bill customers in advance for multiple service periods. Requires flexible billing mode and API version 2026-05-27.dahlia or later. Learn more about [prebilling](https://docs.stripe.com/billing/subscriptions/prebilling).
type SubscriptionBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*SubscriptionBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
	BillUntil *SubscriptionBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. When updating, pass an empty string to remove previously-defined thresholds.
type SubscriptionBillingThresholdsParams struct {
	// Monetary threshold that triggers the subscription to advance to a new billing period
	AmountGTE *int64 `form:"amount_gte" json:"amount_gte,omitempty"`
	// Indicates if the `billing_cycle_anchor` should be reset when a threshold is reached. If true, `billing_cycle_anchor` will be updated to the date/time the threshold was last reached; otherwise, the value will remain unchanged.
	ResetBillingCycleAnchor *bool `form:"reset_billing_cycle_anchor" json:"reset_billing_cycle_anchor,omitempty"`
}

// Details about why this subscription was cancelled
type SubscriptionCancellationDetailsParams struct {
	// Additional comments about why the user canceled the subscription, if the subscription was canceled explicitly by the user.
	Comment *string `form:"comment" json:"comment,omitempty"`
	// The customer submitted reason for why they canceled, if the subscription was canceled explicitly by the user.
	Feedback *string `form:"feedback" json:"feedback,omitempty"`
	// Customized feedback options that provide deeper insight into why the subscription was canceled, if the subscription was canceled explicitly by the user.
	FeedbackOption *string                                           `form:"feedback_option" json:"feedback_option,omitempty"`
	UnsetFields    []SubscriptionCancellationDetailsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionCancellationDetailsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCancellationDetailsParams.
type SubscriptionCancellationDetailsParamsUnsetField string

const (
	SubscriptionCancellationDetailsParamsUnsetFieldComment  SubscriptionCancellationDetailsParamsUnsetField = "comment"
	SubscriptionCancellationDetailsParamsUnsetFieldFeedback SubscriptionCancellationDetailsParamsUnsetField = "feedback"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCancellationDetailsParams) AddUnsetField(field SubscriptionCancellationDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Time span for the redeemed discount.
type SubscriptionDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type SubscriptionDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *SubscriptionDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type SubscriptionDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type SubscriptionDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *SubscriptionDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `subscription_service_cycle_anchor` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type SubscriptionDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *SubscriptionDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `now` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The coupons to redeem into discounts for the subscription. A populated array overwrites the existing discounts on the subscription. If not specified or empty array, it leaves the subscription's discounts unchanged. If empty string, it clears the subscription's discounts.
type SubscriptionDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *SubscriptionDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *SubscriptionDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type SubscriptionInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type SubscriptionInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type SubscriptionInvoiceSettingsParams struct {
	// The account tax IDs associated with the subscription. Will be set on invoices generated by the subscription.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*SubscriptionInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer      *SubscriptionInvoiceSettingsIssuerParams      `form:"issuer" json:"issuer,omitempty"`
	UnsetFields []SubscriptionInvoiceSettingsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionInvoiceSettingsParams.
type SubscriptionInvoiceSettingsParamsUnsetField string

const (
	SubscriptionInvoiceSettingsParamsUnsetFieldAccountTaxIDs SubscriptionInvoiceSettingsParamsUnsetField = "account_tax_ids"
	SubscriptionInvoiceSettingsParamsUnsetFieldCustomFields  SubscriptionInvoiceSettingsParamsUnsetField = "custom_fields"
	SubscriptionInvoiceSettingsParamsUnsetFieldDescription   SubscriptionInvoiceSettingsParamsUnsetField = "description"
	SubscriptionInvoiceSettingsParamsUnsetFieldFooter        SubscriptionInvoiceSettingsParamsUnsetField = "footer"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionInvoiceSettingsParams) AddUnsetField(field SubscriptionInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// A list of up to 20 subscription items, each with an attached price.
type SubscriptionItemsParams struct {
	Params `form:"*"`
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
	BillingThresholds *SubscriptionItemBillingThresholdsParams `form:"billing_thresholds" json:"billing_thresholds,omitempty"`
	// Delete all usage for a given subscription item. You must pass this when deleting a usage records subscription item. `clear_usage` has no effect if the plan has a billing meter attached.
	ClearUsage *bool `form:"clear_usage" json:"clear_usage,omitempty"`
	// The trial offer to apply to this subscription item.
	CurrentTrial *SubscriptionItemCurrentTrialParams `form:"current_trial" json:"current_trial,omitempty"`
	// A flag that, if set to `true`, will delete the specified item.
	Deleted *bool `form:"deleted" json:"deleted,omitempty"`
	// The coupons to redeem into discounts for the subscription item.
	Discounts []*SubscriptionItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Subscription item to update. If you omit `id`, the API adds a new subscription item rather than updating the existing one. See [Changing a subscription's price](https://docs.stripe.com/billing/subscriptions/change-price#changing).
	ID *string `form:"id" json:"id,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Plan ID for this item, as a string.
	Plan *string `form:"plan" json:"plan,omitempty"`
	// The ID of the price object. You can use either `price` or `price_data`, but not both, to set or change this item's price. If you're updating an existing item without changing its price, omit both. When changing a subscription item's price, `quantity` is set to 1 unless a `quantity` parameter is provided.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. You can use either `price` or `price_data`, but not both, to set or change this item's price. If you're updating an existing item without changing its price, omit both.
	PriceData *SubscriptionItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// A list of [Tax Rate](https://docs.stripe.com/api/tax_rates) ids. These Tax Rates will override the [`default_tax_rates`](https://docs.stripe.com/api/subscriptions/create#create_subscription-default_tax_rates) on the Subscription. When updating, pass an empty string to remove previously-defined tax rates.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// Define options to configure the trial on the subscription item.
	Trial       *SubscriptionItemTrialParams        `form:"trial" json:"trial,omitempty"`
	UnsetFields []SubscriptionItemsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionItemsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionItemsParams.
type SubscriptionItemsParamsUnsetField string

const (
	SubscriptionItemsParamsUnsetFieldBillingThresholds SubscriptionItemsParamsUnsetField = "billing_thresholds"
	SubscriptionItemsParamsUnsetFieldDiscounts         SubscriptionItemsParamsUnsetField = "discounts"
	SubscriptionItemsParamsUnsetFieldMetadata          SubscriptionItemsParamsUnsetField = "metadata"
	SubscriptionItemsParamsUnsetFieldTaxRates          SubscriptionItemsParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionItemsParams) AddUnsetField(field SubscriptionItemsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SubscriptionItemsParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
type SubscriptionPauseCollectionParams struct {
	// The payment collection behavior for this subscription while paused.
	Behavior *string `form:"behavior" json:"behavior"`
	// The time after which the subscription will resume collecting payments.
	ResumesAt *int64 `form:"resumes_at" json:"resumes_at,omitempty"`
}

// Additional fields for Mandate creation
type SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// Transaction type of the mandate.
	TransactionType *string `form:"transaction_type" json:"transaction_type,omitempty"`
}

// This sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// This sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitParams struct {
	// Controls when the funds will be captured from the customer's account.
	DebitBehavior      *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// This sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsBancontactParams struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
}

// Registration details about the buyer's organization.
type SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams struct {
	// The address the company or entity is registered with.
	RegisteredAddress *AddressParams `form:"registered_address" json:"registered_address,omitempty"`
	// Company or entity name.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
	// The official registration number for the given registration type.
	RegistrationNumber *string `form:"registration_number" json:"registration_number,omitempty"`
	// Type of registration the company or entity holds in their registered country.
	RegistrationType *string `form:"registration_type" json:"registration_type,omitempty"`
	// VAT ID number.
	VAT         *string                                                                               `form:"vat" json:"vat,omitempty"`
	UnsetFields []SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams.
type SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField string

const (
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegisteredAddress SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registered_address"
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegistrationType  SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registration_type"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams) AddUnsetField(field SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// This sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsBillieParams struct {
	// Registration details about the buyer's organization.
	CompanyDetails *SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams `form:"company_details" json:"company_details,omitempty"`
	UnsetFields    []SubscriptionPaymentSettingsPaymentMethodOptionsBillieParamsUnsetField    `form:"-" json:"-"`
}

// SubscriptionPaymentSettingsPaymentMethodOptionsBillieParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionPaymentSettingsPaymentMethodOptionsBillieParams.
type SubscriptionPaymentSettingsPaymentMethodOptionsBillieParamsUnsetField string

const (
	SubscriptionPaymentSettingsPaymentMethodOptionsBillieParamsUnsetFieldCompanyDetails SubscriptionPaymentSettingsPaymentMethodOptionsBillieParamsUnsetField = "company_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionPaymentSettingsPaymentMethodOptionsBillieParams) AddUnsetField(field SubscriptionPaymentSettingsPaymentMethodOptionsBillieParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration options for setting up a mandate
type SubscriptionPaymentSettingsPaymentMethodOptionsBizumMandateOptionsParams struct {
	// Amount to be charged for future payments. Required when `amount_type=fixed`.
	Amount *int64 `form:"amount" json:"amount"`
	// Indicates the mandate amount type.
	AmountType *string `form:"amount_type" json:"amount_type"`
}

// This sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsBizumParams struct {
	// Configuration options for setting up a mandate
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsBizumMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up a mandate
type SubscriptionPaymentSettingsPaymentMethodOptionsBLIKMandateOptionsParams struct {
	// Date when the mandate expires and no further payments will be charged. If not provided, the mandate will be set to be indefinite.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
}

// This sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsBLIKParams struct {
	// Configuration options for setting up a mandate
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsBLIKMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate for cards issued in India.
type SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptionsParams struct {
	// Amount to be charged for future payments, specified in the presentment currency.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
}

// This sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsCardParams struct {
	// Controls early collection for eligible recurring payments on India-issued cards. Target-date billing aims to debit on the billing-cycle date but does not guarantee that date.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	// Configuration options for setting up an eMandate for cards issued in India.
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Selected network to process this Subscription on. Depends on the available networks of the card attached to the Subscription. Can be only set confirm-time.
	Network *string `form:"network" json:"network,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
}

// This sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsCheckScanParams struct{}

// Configuration for eu_bank_transfer funding type.
type SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for eu_bank_transfer funding type.
	EUBankTransfer *SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// The bank transfer type that can be used for funding. Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type *string `form:"type" json:"type,omitempty"`
}

// This sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
}

// This sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsIDBankTransferParams struct{}

// This sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsKonbiniParams struct{}

// Additional fields for Mandate creation.
type SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams struct {
	// The maximum amount that can be collected in a single invoice. If you don't specify a maximum, then there is no limit.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
}

// This sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation.
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up a mandate
type SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsParams struct {
	// Amount to be charged for future payments. If not provided, defaults to 40000.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`. If not provided, the mandate will be active until canceled.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged. Defaults to the subscription servicing interval.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
}

// This sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsPixParams struct {
	// Timing configuration for collecting funds from the customer's account.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds *int64 `form:"expires_after_seconds" json:"expires_after_seconds,omitempty"`
	// Configuration options for setting up a mandate
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// This sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsSEPADebitParams struct {
	// Controls when the funds will be captured from the customer's account.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
}

// Configuration options for setting up an eMandate
type SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// This sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsUpiParams struct {
	// Controls when the funds will be captured from the customer's account. Defaults to `not_specified`. Omit this parameter on an update to preserve the saved value; pass `not_specified` to clear it. Early collection is best effort and doesn't guarantee an exact debit date.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	// Configuration options for setting up an eMandate
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Provide filters for the linked accounts that the customer can select for the payment method.
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams struct {
	// The account subcategories to use to filter for selectable accounts. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []*string `form:"account_subcategories" json:"account_subcategories,omitempty"`
	// ID of the institution to use to filter for selectable accounts.
	Institution *string `form:"institution" json:"institution,omitempty"`
}

// Additional fields for Financial Connections Session creation
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// Provide filters for the linked accounts that the customer can select for the payment method.
	Filters *SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams `form:"filters" json:"filters,omitempty"`
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
}

// This sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// This sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
type SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is `ios` or `android`.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The client type that the end customer will pay from.
	Client *string `form:"client" json:"client,omitempty"`
}

// Payment-method-specific configuration to provide to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsParams struct {
	// This sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
	ACSSDebit *SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// This sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
	BACSDebit *SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// This sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
	Bancontact *SubscriptionPaymentSettingsPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// This sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
	Billie *SubscriptionPaymentSettingsPaymentMethodOptionsBillieParams `form:"billie" json:"billie,omitempty"`
	// This sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
	Bizum *SubscriptionPaymentSettingsPaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// This sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
	BLIK *SubscriptionPaymentSettingsPaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// This sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
	Card *SubscriptionPaymentSettingsPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// This sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
	CheckScan *SubscriptionPaymentSettingsPaymentMethodOptionsCheckScanParams `form:"check_scan" json:"check_scan,omitempty"`
	// This sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
	CustomerBalance *SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// This sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
	IDBankTransfer *SubscriptionPaymentSettingsPaymentMethodOptionsIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// This sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
	Konbini *SubscriptionPaymentSettingsPaymentMethodOptionsKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// This sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
	Payto *SubscriptionPaymentSettingsPaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// This sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
	Pix *SubscriptionPaymentSettingsPaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// This sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
	SEPADebit *SubscriptionPaymentSettingsPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// This sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
	Upi *SubscriptionPaymentSettingsPaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// This sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
	USBankAccount *SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// This sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
	WeChatPay   *SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayParams   `form:"wechat_pay" json:"wechat_pay,omitempty"`
	UnsetFields []SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionPaymentSettingsPaymentMethodOptionsParams.
type SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField string

const (
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldACSSDebit       SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "acss_debit"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldBACSDebit       SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "bacs_debit"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldBancontact      SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "bancontact"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldBillie          SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "billie"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldBizum           SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "bizum"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldBLIK            SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "blik"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldCard            SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "card"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldCheckScan       SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "check_scan"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldCustomerBalance SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "customer_balance"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldIDBankTransfer  SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "id_bank_transfer"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldKonbini         SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "konbini"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldPayto           SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "payto"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldPix             SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "pix"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldSEPADebit       SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "sepa_debit"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldUpi             SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "upi"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldUSBankAccount   SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "us_bank_account"
	SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetFieldWeChatPay       SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField = "wechat_pay"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionPaymentSettingsPaymentMethodOptionsParams) AddUnsetField(field SubscriptionPaymentSettingsPaymentMethodOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Payment settings to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsParams struct {
	// The ID of the mandate to use for the subscription's default payment method.
	Mandate *string `form:"mandate" json:"mandate,omitempty"`
	// Payment-method-specific configuration to provide to invoices created by the subscription.
	PaymentMethodOptions *SubscriptionPaymentSettingsPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice). Should not be specified with payment_method_configuration
	PaymentMethodTypes []*string `form:"payment_method_types" json:"payment_method_types,omitempty"`
	// Configure whether Stripe updates `subscription.default_payment_method` when payment succeeds. Defaults to `off` if unspecified.
	SaveDefaultPaymentMethod *string                                       `form:"save_default_payment_method" json:"save_default_payment_method,omitempty"`
	UnsetFields              []SubscriptionPaymentSettingsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionPaymentSettingsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionPaymentSettingsParams.
type SubscriptionPaymentSettingsParamsUnsetField string

const (
	SubscriptionPaymentSettingsParamsUnsetFieldPaymentMethodTypes SubscriptionPaymentSettingsParamsUnsetField = "payment_method_types"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionPaymentSettingsParams) AddUnsetField(field SubscriptionPaymentSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api/invoices/create) for the given subscription at the specified interval.
type SubscriptionPendingInvoiceItemIntervalParams struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// If specified, the invoicing for the given billing cycle iterations will be processed now.
type SubscriptionPrebillingParams struct {
	// This is used to determine the number of billing cycles to prebill.
	Iterations *int64 `form:"iterations" json:"iterations"`
	// Whether to cancel or preserve `prebilling` if the subscription is updated during the prebilled period. The default value is `reset`.
	UpdateBehavior *string `form:"update_behavior" json:"update_behavior,omitempty"`
}

// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges. This will be unset if you POST an empty value.
type SubscriptionTransferDataParams struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination.
	AmountPercent *float64 `form:"amount_percent" json:"amount_percent,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// Defines how the subscription should behave when the user's free trial ends.
type SubscriptionTrialSettingsEndBehaviorParams struct {
	// Indicates how the subscription's billing cycle anchor is reset when a trial ends. Defaults to `now`.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
	MissingPaymentMethod *string `form:"missing_payment_method" json:"missing_payment_method,omitempty"`
}

// Settings related to subscription trials.
type SubscriptionTrialSettingsParams struct {
	// Defines how the subscription should behave when the user's free trial ends.
	EndBehavior *SubscriptionTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior"`
}

// Removes the currently applied discount on a subscription.
type SubscriptionDeleteDiscountParams struct {
	Params `form:"*"`
}

// Filter subscriptions by their automatic tax settings.
type SubscriptionListAutomaticTaxParams struct {
	// Enabled automatic tax calculation which will automatically compute tax rates on all invoices generated by the subscription.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// By default, returns a list of subscriptions that have not been canceled. In order to list canceled subscriptions, specify status=canceled.
type SubscriptionListParams struct {
	ListParams `form:"*"`
	// Filter subscriptions by their automatic tax settings.
	AutomaticTax *SubscriptionListAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Filter for subscriptions that have the specified billing group.
	BillingGroup *string `form:"billing_group" json:"billing_group,omitempty"`
	// The collection method of the subscriptions to retrieve. Either `charge_automatically` or `send_invoice`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// Only return subscriptions that were created during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return subscriptions that were created during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Only return subscriptions whose minimum item current_period_end falls within the given date interval.
	CurrentPeriodEnd *int64 `form:"current_period_end" json:"current_period_end,omitempty"`
	// Only return subscriptions whose minimum item current_period_end falls within the given date interval.
	CurrentPeriodEndRange *RangeQueryParams `form:"current_period_end" json:"-"`
	// Only return subscriptions whose maximum item current_period_start falls within the given date interval.
	CurrentPeriodStart *int64 `form:"current_period_start" json:"current_period_start,omitempty"`
	// Only return subscriptions whose maximum item current_period_start falls within the given date interval.
	CurrentPeriodStartRange *RangeQueryParams `form:"current_period_start" json:"-"`
	// The ID of the customer whose subscriptions you're retrieving.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The ID of the account representing the customer whose subscriptions you're retrieving.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The ID of the plan whose subscriptions will be retrieved.
	Plan *string `form:"plan" json:"plan,omitempty"`
	// Filter for subscriptions that contain this recurring price ID.
	Price *string `form:"price" json:"price,omitempty"`
	// The status of the subscriptions to retrieve. Passing in a value of `canceled` will return all canceled subscriptions, including those belonging to deleted customers. Pass `ended` to find subscriptions that are canceled and subscriptions that are expired due to [incomplete payment](https://docs.stripe.com/billing/subscriptions/overview#subscription-statuses). Passing in a value of `all` will return subscriptions of all statuses. If no value is supplied, all subscriptions that have not been canceled are returned.
	Status *string `form:"status" json:"status,omitempty"`
	// Filter for subscriptions that are associated with the specified test clock. The response will not include subscriptions with test clocks if this and the customer parameter is not set.
	TestClock *string `form:"test_clock" json:"test_clock,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SubscriptionListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Mutually exclusive with billing_cycle_anchor and only valid with monthly and yearly price intervals. When provided, the billing_cycle_anchor is set to the next occurrence of the day_of_month at the hour, minute, and second UTC.
type SubscriptionBillingCycleAnchorConfigParams struct {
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

// Configure behavior for flexible billing mode.
type SubscriptionBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type SubscriptionBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *SubscriptionBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// Search for subscriptions you've previously created using Stripe's [Search Query Language](https://docs.stripe.com/docs/search#search-query-language).
// Don't use search in read-after-write flows where strict consistency is necessary. Under normal operating
// conditions, data is searchable in less than a minute. Occasionally, propagation of new or updated data can be up
// to an hour behind during outages. Search functionality is not available to merchants in India.
type SubscriptionSearchParams struct {
	SearchParams `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A cursor for pagination across multiple pages of results. Don't include this parameter on the first call. Use the next_page value returned in a previous response to request subsequent results.
	Page *string `form:"page" json:"page,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SubscriptionSearchParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Configure behavior for flexible billing mode.
type SubscriptionMigrateBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type SubscriptionMigrateBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *SubscriptionMigrateBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions.
	Type *string `form:"type" json:"type"`
}

// Upgrade the billing_mode of an existing subscription.
type SubscriptionMigrateParams struct {
	Params `form:"*"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *SubscriptionMigrateBillingModeParams `form:"billing_mode" json:"billing_mode"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SubscriptionMigrateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Controls when to bill for metered usage in the current period. Defaults to `{ type: "now" }`.
type SubscriptionPauseBillForOutstandingUsageThroughParams struct {
	// When to bill metered usage in the current period.
	Type *string `form:"type" json:"type"`
}

// Controls when to credit for unused time on licensed items. Defaults to `{ type: "now" }`.
type SubscriptionPauseBillForUnusedTimeFromParams struct {
	// When to credit for unused time.
	Type *string `form:"type" json:"type"`
}

// Controls what to bill for when pausing the subscription.
type SubscriptionPauseBillForParams struct {
	// Controls when to bill for metered usage in the current period. Defaults to `{ type: "now" }`.
	OutstandingUsageThrough *SubscriptionPauseBillForOutstandingUsageThroughParams `form:"outstanding_usage_through" json:"outstanding_usage_through,omitempty"`
	// Controls when to credit for unused time on licensed items. Defaults to `{ type: "now" }`.
	UnusedTimeFrom *SubscriptionPauseBillForUnusedTimeFromParams `form:"unused_time_from" json:"unused_time_from,omitempty"`
}

// Pauses a subscription by transitioning it to the paused status. A paused subscription does not generate invoices and will not advance to new billing periods. The subscription can be resumed later using the resume endpoint. Cannot pause subscriptions with attached schedules.
type SubscriptionPauseParams struct {
	Params `form:"*"`
	// Controls what to bill for when pausing the subscription.
	BillFor *SubscriptionPauseBillForParams `form:"bill_for" json:"bill_for,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Determines how to handle debits and credits when pausing. Defaults to `pending_invoice_item`.
	InvoicingBehavior *string `form:"invoicing_behavior" json:"invoicing_behavior,omitempty"`
	// The type of pause to apply. Defaults to `subscription`.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SubscriptionPauseParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The billing cycle anchor that applies when the subscription is resumed. Either `now` or `unchanged`. The default is `now`. For more information, see the billing cycle [documentation](https://docs.stripe.com/billing/subscriptions/billing-cycle).
type SubscriptionResumeBillingCycleAnchorParams struct {
	// A Unix timestamp within one price interval of the current time. For subscriptions with multiple items, Stripe considers the smallest interval among recurring prices. Only valid when `type` is `timestamp`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Determines how the billing cycle anchor changes when the subscription resumes.
	Type *string `form:"type" json:"type"`
}

// Initiates resumption of a paused subscription, optionally resetting the billing cycle anchor and creating prorations. Resume is only available for subscriptions that use charge_automatically collection. If Stripe doesn't generate a resumption invoice, the subscription becomes active immediately. When a resumption invoice is generated, Stripe finalizes it immediately. If the invoice is paid or marked uncollectible, the subscription becomes active. If the invoice is manually voided, the subscription stays paused. If there is no payment attempt within 23 hours, Stripe voids the invoice and the subscription stays paused. Learn more about [resuming subscriptions](https://docs.stripe.com/docs/billing/subscriptions/pause#resume-subscriptions).
type SubscriptionResumeParams struct {
	Params `form:"*"`
	// The billing cycle anchor that applies when the subscription is resumed. Either `now` or `unchanged`. The default is `now`. For more information, see the billing cycle [documentation](https://docs.stripe.com/billing/subscriptions/billing-cycle).
	BillingCycleAnchor *SubscriptionResumeBillingCycleAnchorParams `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Controls whether Stripe attempts payment on the resumption invoice in the resume request, and how payment on that invoice affects the subscription's status. The default is `resume_on_payment_attempt`.
	PaymentBehavior *string `form:"payment_behavior" json:"payment_behavior,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/billing/subscriptions/prorations) resulting from the `billing_cycle_anchor` being `unchanged`. When the `billing_cycle_anchor` is set to `now` (default value), no prorations are generated. If no value is passed, the default is `create_prorations`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// If set, prorations will be calculated as though the subscription was resumed at the given time. This can be used to apply exactly the same prorations that were previewed with the [create preview](https://stripe.com/docs/api/invoices/create_preview) endpoint.
	ProrationDate *int64 `form:"proration_date" json:"proration_date,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SubscriptionResumeParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves the subscription with the given ID.
type SubscriptionRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SubscriptionRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Time span for the redeemed discount.
type SubscriptionUpdateAddInvoiceItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type SubscriptionUpdateAddInvoiceItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *SubscriptionUpdateAddInvoiceItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons to redeem into discounts for the item.
type SubscriptionUpdateAddInvoiceItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *SubscriptionUpdateAddInvoiceItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// End of the invoice item period.
type SubscriptionUpdateAddInvoiceItemPeriodEndParams struct {
	// A precise Unix timestamp for the end of the invoice item period. Must be greater than or equal to `period.start`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select how to calculate the end of the invoice item period.
	Type *string `form:"type" json:"type"`
}

// Start of the invoice item period.
type SubscriptionUpdateAddInvoiceItemPeriodStartParams struct {
	// A precise Unix timestamp for the start of the invoice item period. Must be less than or equal to `period.end`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select how to calculate the start of the invoice item period.
	Type *string `form:"type" json:"type"`
}

// The period associated with this invoice item. If not set, `period.start.type` defaults to `max_item_period_start` and `period.end.type` defaults to `min_item_period_end`.
type SubscriptionUpdateAddInvoiceItemPeriodParams struct {
	// End of the invoice item period.
	End *SubscriptionUpdateAddInvoiceItemPeriodEndParams `form:"end" json:"end"`
	// Start of the invoice item period.
	Start *SubscriptionUpdateAddInvoiceItemPeriodStartParams `form:"start" json:"start"`
}

// A list of prices and quantities that will generate invoice items appended to the next invoice for this subscription. You may pass up to 20 items.
type SubscriptionUpdateAddInvoiceItemParams struct {
	// Controls whether discounts apply to this invoice item. Defaults to true if no value is provided.
	Discountable *bool `form:"discountable" json:"discountable,omitempty"`
	// The coupons to redeem into discounts for the item.
	Discounts []*SubscriptionUpdateAddInvoiceItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The period associated with this invoice item. If not set, `period.start.type` defaults to `max_item_period_start` and `period.end.type` defaults to `min_item_period_end`.
	Period *SubscriptionUpdateAddInvoiceItemPeriodParams `form:"period" json:"period,omitempty"`
	// The ID of the price object. One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
	PriceData *InvoiceItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item. Defaults to 1.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates which apply to the item. When set, the `default_tax_rates` do not apply to this item.
	TaxRates    []*string                                          `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []SubscriptionUpdateAddInvoiceItemParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionUpdateAddInvoiceItemParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionUpdateAddInvoiceItemParams.
type SubscriptionUpdateAddInvoiceItemParamsUnsetField string

const (
	SubscriptionUpdateAddInvoiceItemParamsUnsetFieldTaxRates SubscriptionUpdateAddInvoiceItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionUpdateAddInvoiceItemParams) AddUnsetField(field SubscriptionUpdateAddInvoiceItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SubscriptionUpdateAddInvoiceItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type SubscriptionUpdateAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Automatic tax settings for this subscription. We recommend you only include this parameter when the existing value is being changed.
type SubscriptionUpdateAutomaticTaxParams struct {
	// Enabled automatic tax calculation which will automatically compute tax rates on all invoices generated by the subscription.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *SubscriptionUpdateAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// Configure billing schedule differently for individual subscription items.
type SubscriptionUpdateBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Specifies the billing period.
type SubscriptionUpdateBillingScheduleBillUntilDurationParams struct {
	// Specifies billing duration. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
type SubscriptionUpdateBillingScheduleBillUntilParams struct {
	// Specifies the billing period.
	Duration *SubscriptionUpdateBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// The end date of the billing schedule.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
	Type *string `form:"type" json:"type"`
}

// An array of billing schedules, which allow you to bill customers in advance for multiple service periods. Requires flexible billing mode and API version 2026-05-27.dahlia or later. Learn more about [prebilling](https://docs.stripe.com/billing/subscriptions/prebilling).
type SubscriptionUpdateBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*SubscriptionUpdateBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
	BillUntil *SubscriptionUpdateBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. When updating, pass an empty string to remove previously-defined thresholds.
type SubscriptionUpdateBillingThresholdsParams struct {
	// Monetary threshold that triggers the subscription to advance to a new billing period
	AmountGTE *int64 `form:"amount_gte" json:"amount_gte,omitempty"`
	// Indicates if the `billing_cycle_anchor` should be reset when a threshold is reached. If true, `billing_cycle_anchor` will be updated to the date/time the threshold was last reached; otherwise, the value will remain unchanged.
	ResetBillingCycleAnchor *bool `form:"reset_billing_cycle_anchor" json:"reset_billing_cycle_anchor,omitempty"`
}

// Details about why this subscription was cancelled
type SubscriptionUpdateCancellationDetailsParams struct {
	// Additional comments about why the user canceled the subscription, if the subscription was canceled explicitly by the user.
	Comment *string `form:"comment" json:"comment,omitempty"`
	// The customer submitted reason for why they canceled, if the subscription was canceled explicitly by the user.
	Feedback *string `form:"feedback" json:"feedback,omitempty"`
	// Customized feedback options that provide deeper insight into why the subscription was canceled, if the subscription was canceled explicitly by the user.
	FeedbackOption *string                                                 `form:"feedback_option" json:"feedback_option,omitempty"`
	UnsetFields    []SubscriptionUpdateCancellationDetailsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionUpdateCancellationDetailsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionUpdateCancellationDetailsParams.
type SubscriptionUpdateCancellationDetailsParamsUnsetField string

const (
	SubscriptionUpdateCancellationDetailsParamsUnsetFieldComment  SubscriptionUpdateCancellationDetailsParamsUnsetField = "comment"
	SubscriptionUpdateCancellationDetailsParamsUnsetFieldFeedback SubscriptionUpdateCancellationDetailsParamsUnsetField = "feedback"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionUpdateCancellationDetailsParams) AddUnsetField(field SubscriptionUpdateCancellationDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Time span for the redeemed discount.
type SubscriptionUpdateDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type SubscriptionUpdateDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *SubscriptionUpdateDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type SubscriptionUpdateDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type SubscriptionUpdateDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *SubscriptionUpdateDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `subscription_service_cycle_anchor` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type SubscriptionUpdateDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *SubscriptionUpdateDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `now` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The coupons to redeem into discounts for the subscription. A populated array overwrites the existing discounts on the subscription. If not specified or empty array, it leaves the subscription's discounts unchanged. If empty string, it clears the subscription's discounts.
type SubscriptionUpdateDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *SubscriptionUpdateDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *SubscriptionUpdateDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type SubscriptionUpdateInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type SubscriptionUpdateInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type SubscriptionUpdateInvoiceSettingsParams struct {
	// The account tax IDs associated with the subscription. Will be set on invoices generated by the subscription.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*SubscriptionUpdateInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer      *SubscriptionUpdateInvoiceSettingsIssuerParams      `form:"issuer" json:"issuer,omitempty"`
	UnsetFields []SubscriptionUpdateInvoiceSettingsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionUpdateInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionUpdateInvoiceSettingsParams.
type SubscriptionUpdateInvoiceSettingsParamsUnsetField string

const (
	SubscriptionUpdateInvoiceSettingsParamsUnsetFieldAccountTaxIDs SubscriptionUpdateInvoiceSettingsParamsUnsetField = "account_tax_ids"
	SubscriptionUpdateInvoiceSettingsParamsUnsetFieldCustomFields  SubscriptionUpdateInvoiceSettingsParamsUnsetField = "custom_fields"
	SubscriptionUpdateInvoiceSettingsParamsUnsetFieldDescription   SubscriptionUpdateInvoiceSettingsParamsUnsetField = "description"
	SubscriptionUpdateInvoiceSettingsParamsUnsetFieldFooter        SubscriptionUpdateInvoiceSettingsParamsUnsetField = "footer"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionUpdateInvoiceSettingsParams) AddUnsetField(field SubscriptionUpdateInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
type SubscriptionUpdateItemBillingThresholdsParams struct {
	// Number of units that meets the billing threshold to advance the subscription to a new billing period (e.g., it takes 10 $5 units to meet a $50 [monetary threshold](https://docs.stripe.com/api/subscriptions/update#update_subscription-billing_thresholds-amount_gte))
	UsageGTE *int64 `form:"usage_gte" json:"usage_gte"`
}

// The trial offer to apply to this subscription item.
type SubscriptionUpdateItemCurrentTrialParams struct {
	// Unix timestamp representing the end of the trial offer period. Required when the trial offer has `duration.type=timestamp`. Cannot be specified when `duration.type=relative`.
	TrialEnd *int64 `form:"trial_end" json:"trial_end,omitempty"`
	// The ID of the trial offer to apply to the subscription item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer"`
}

// Time span for the redeemed discount.
type SubscriptionUpdateItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type SubscriptionUpdateItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *SubscriptionUpdateItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type SubscriptionUpdateItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type SubscriptionUpdateItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *SubscriptionUpdateItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `subscription_service_cycle_anchor` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type SubscriptionUpdateItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *SubscriptionUpdateItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `now` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The coupons to redeem into discounts for the subscription item.
type SubscriptionUpdateItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *SubscriptionUpdateItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *SubscriptionUpdateItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The recurring components of a price such as `interval` and `interval_count`.
type SubscriptionUpdateItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. You can use either `price` or `price_data`, but not both, to set or change this item's price. If you're updating an existing item without changing its price, omit both.
type SubscriptionUpdateItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to.
	Product *string `form:"product" json:"product"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *SubscriptionUpdateItemPriceDataRecurringParams `form:"recurring" json:"recurring"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// A list of up to 20 subscription items, each with an attached price.
type SubscriptionUpdateItemParams struct {
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
	BillingThresholds *SubscriptionUpdateItemBillingThresholdsParams `form:"billing_thresholds" json:"billing_thresholds,omitempty"`
	// Delete all usage for a given subscription item. You must pass this when deleting a usage records subscription item. `clear_usage` has no effect if the plan has a billing meter attached.
	ClearUsage *bool `form:"clear_usage" json:"clear_usage,omitempty"`
	// The trial offer to apply to this subscription item.
	CurrentTrial *SubscriptionUpdateItemCurrentTrialParams `form:"current_trial" json:"current_trial,omitempty"`
	// A flag that, if set to `true`, will delete the specified item.
	Deleted *bool `form:"deleted" json:"deleted,omitempty"`
	// The coupons to redeem into discounts for the subscription item.
	Discounts []*SubscriptionUpdateItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Subscription item to update. If you omit `id`, the API adds a new subscription item rather than updating the existing one. See [Changing a subscription's price](https://docs.stripe.com/billing/subscriptions/change-price#changing).
	ID *string `form:"id" json:"id,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Plan ID for this item, as a string.
	Plan *string `form:"plan" json:"plan,omitempty"`
	// The ID of the price object. You can use either `price` or `price_data`, but not both, to set or change this item's price. If you're updating an existing item without changing its price, omit both. When changing a subscription item's price, `quantity` is set to 1 unless a `quantity` parameter is provided.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. You can use either `price` or `price_data`, but not both, to set or change this item's price. If you're updating an existing item without changing its price, omit both.
	PriceData *SubscriptionUpdateItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// A list of [Tax Rate](https://docs.stripe.com/api/tax_rates) ids. These Tax Rates will override the [`default_tax_rates`](https://docs.stripe.com/api/subscriptions/create#create_subscription-default_tax_rates) on the Subscription. When updating, pass an empty string to remove previously-defined tax rates.
	TaxRates    []*string                                `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []SubscriptionUpdateItemParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionUpdateItemParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionUpdateItemParams.
type SubscriptionUpdateItemParamsUnsetField string

const (
	SubscriptionUpdateItemParamsUnsetFieldBillingThresholds SubscriptionUpdateItemParamsUnsetField = "billing_thresholds"
	SubscriptionUpdateItemParamsUnsetFieldDiscounts         SubscriptionUpdateItemParamsUnsetField = "discounts"
	SubscriptionUpdateItemParamsUnsetFieldMetadata          SubscriptionUpdateItemParamsUnsetField = "metadata"
	SubscriptionUpdateItemParamsUnsetFieldTaxRates          SubscriptionUpdateItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionUpdateItemParams) AddUnsetField(field SubscriptionUpdateItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SubscriptionUpdateItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
type SubscriptionUpdatePauseCollectionParams struct {
	// The payment collection behavior for this subscription while paused.
	Behavior *string `form:"behavior" json:"behavior"`
	// The time after which the subscription will resume collecting payments.
	ResumesAt *int64 `form:"resumes_at" json:"resumes_at,omitempty"`
}

// Additional fields for Mandate creation
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// Transaction type of the mandate.
	TransactionType *string `form:"transaction_type" json:"transaction_type,omitempty"`
}

// This sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// This sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBACSDebitParams struct {
	// Controls when the funds will be captured from the customer's account.
	DebitBehavior      *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// This sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBancontactParams struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
}

// Registration details about the buyer's organization.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams struct {
	// The address the company or entity is registered with.
	RegisteredAddress *AddressParams `form:"registered_address" json:"registered_address,omitempty"`
	// Company or entity name.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
	// The official registration number for the given registration type.
	RegistrationNumber *string `form:"registration_number" json:"registration_number,omitempty"`
	// Type of registration the company or entity holds in their registered country.
	RegistrationType *string `form:"registration_type" json:"registration_type,omitempty"`
	// VAT ID number.
	VAT         *string                                                                                     `form:"vat" json:"vat,omitempty"`
	UnsetFields []SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField string

const (
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegisteredAddress SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registered_address"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegistrationType  SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registration_type"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams) AddUnsetField(field SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// This sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParams struct {
	// Registration details about the buyer's organization.
	CompanyDetails *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams `form:"company_details" json:"company_details,omitempty"`
	UnsetFields    []SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField    `form:"-" json:"-"`
}

// SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParams.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField string

const (
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetFieldCompanyDetails SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField = "company_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParams) AddUnsetField(field SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration options for setting up a mandate
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBizumMandateOptionsParams struct {
	// Amount to be charged for future payments. Required when `amount_type=fixed`.
	Amount *int64 `form:"amount" json:"amount"`
	// Indicates the mandate amount type.
	AmountType *string `form:"amount_type" json:"amount_type"`
}

// This sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBizumParams struct {
	// Configuration options for setting up a mandate
	MandateOptions *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBizumMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up a mandate
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBLIKMandateOptionsParams struct {
	// Date when the mandate expires and no further payments will be charged. If not provided, the mandate will be set to be indefinite.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
}

// This sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBLIKParams struct {
	// Configuration options for setting up a mandate
	MandateOptions *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBLIKMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate for cards issued in India.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCardMandateOptionsParams struct {
	// Amount to be charged for future payments, specified in the presentment currency.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
}

// This sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCardParams struct {
	// Controls early collection for eligible recurring payments on India-issued cards. Target-date billing aims to debit on the billing-cycle date but does not guarantee that date.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	// Configuration options for setting up an eMandate for cards issued in India.
	MandateOptions *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCardMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Selected network to process this Subscription on. Depends on the available networks of the card attached to the Subscription. Can be only set confirm-time.
	Network *string `form:"network" json:"network,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
}

// This sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCheckScanParams struct{}

// Configuration for eu_bank_transfer funding type.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for eu_bank_transfer funding type.
	EUBankTransfer *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// The bank transfer type that can be used for funding. Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type *string `form:"type" json:"type,omitempty"`
}

// This sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
}

// This sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsIDBankTransferParams struct{}

// This sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsKonbiniParams struct{}

// Additional fields for Mandate creation.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams struct {
	// The maximum amount that can be collected in a single invoice. If you don't specify a maximum, then there is no limit.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
}

// This sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation.
	MandateOptions *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up a mandate
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsPixMandateOptionsParams struct {
	// Amount to be charged for future payments. If not provided, defaults to 40000.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`. If not provided, the mandate will be active until canceled.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged. Defaults to the subscription servicing interval.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
}

// This sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsPixParams struct {
	// Timing configuration for collecting funds from the customer's account.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds *int64 `form:"expires_after_seconds" json:"expires_after_seconds,omitempty"`
	// Configuration options for setting up a mandate
	MandateOptions *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsPixMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// This sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParams struct {
	// Controls when the funds will be captured from the customer's account.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
}

// Configuration options for setting up an eMandate
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// This sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUpiParams struct {
	// Controls when the funds will be captured from the customer's account. Defaults to `not_specified`. Omit this parameter on an update to preserve the saved value; pass `not_specified` to clear it. Early collection is best effort and doesn't guarantee an exact debit date.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	// Configuration options for setting up an eMandate
	MandateOptions *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Provide filters for the linked accounts that the customer can select for the payment method.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams struct {
	// The account subcategories to use to filter for selectable accounts. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []*string `form:"account_subcategories" json:"account_subcategories,omitempty"`
	// ID of the institution to use to filter for selectable accounts.
	Institution *string `form:"institution" json:"institution,omitempty"`
}

// Additional fields for Financial Connections Session creation
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// Provide filters for the linked accounts that the customer can select for the payment method.
	Filters *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams `form:"filters" json:"filters,omitempty"`
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
}

// This sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// This sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is `ios` or `android`.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The client type that the end customer will pay from.
	Client *string `form:"client" json:"client,omitempty"`
}

// Payment-method-specific configuration to provide to invoices created by the subscription.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParams struct {
	// This sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
	ACSSDebit *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// This sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
	BACSDebit *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// This sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
	Bancontact *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// This sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
	Billie *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBillieParams `form:"billie" json:"billie,omitempty"`
	// This sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
	Bizum *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// This sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
	BLIK *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// This sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
	Card *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// This sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
	CheckScan *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCheckScanParams `form:"check_scan" json:"check_scan,omitempty"`
	// This sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
	CustomerBalance *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// This sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
	IDBankTransfer *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// This sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
	Konbini *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// This sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
	Payto *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// This sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
	Pix *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// This sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
	SEPADebit *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// This sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
	Upi *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// This sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
	USBankAccount *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// This sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
	WeChatPay   *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsWeChatPayParams   `form:"wechat_pay" json:"wechat_pay,omitempty"`
	UnsetFields []SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParams.
type SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField string

const (
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldACSSDebit       SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "acss_debit"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBACSDebit       SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bacs_debit"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBancontact      SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bancontact"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBillie          SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "billie"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBizum           SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bizum"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBLIK            SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "blik"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCard            SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "card"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCheckScan       SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "check_scan"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCustomerBalance SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "customer_balance"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldIDBankTransfer  SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "id_bank_transfer"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldKonbini         SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "konbini"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPayto           SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "payto"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPix             SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "pix"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldSEPADebit       SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "sepa_debit"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUpi             SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "upi"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUSBankAccount   SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "us_bank_account"
	SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldWeChatPay       SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "wechat_pay"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParams) AddUnsetField(field SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Payment settings to pass to invoices created by the subscription.
type SubscriptionUpdatePaymentSettingsParams struct {
	// The ID of the mandate to use for the subscription's default payment method.
	Mandate *string `form:"mandate" json:"mandate,omitempty"`
	// Payment-method-specific configuration to provide to invoices created by the subscription.
	PaymentMethodOptions *SubscriptionUpdatePaymentSettingsPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice). Should not be specified with payment_method_configuration
	PaymentMethodTypes []*string `form:"payment_method_types" json:"payment_method_types,omitempty"`
	// Configure whether Stripe updates `subscription.default_payment_method` when payment succeeds. Defaults to `off` if unspecified.
	SaveDefaultPaymentMethod *string                                             `form:"save_default_payment_method" json:"save_default_payment_method,omitempty"`
	UnsetFields              []SubscriptionUpdatePaymentSettingsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionUpdatePaymentSettingsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionUpdatePaymentSettingsParams.
type SubscriptionUpdatePaymentSettingsParamsUnsetField string

const (
	SubscriptionUpdatePaymentSettingsParamsUnsetFieldPaymentMethodTypes SubscriptionUpdatePaymentSettingsParamsUnsetField = "payment_method_types"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionUpdatePaymentSettingsParams) AddUnsetField(field SubscriptionUpdatePaymentSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api/invoices/create) for the given subscription at the specified interval.
type SubscriptionUpdatePendingInvoiceItemIntervalParams struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// If specified, the invoicing for the given billing cycle iterations will be processed now.
type SubscriptionUpdatePrebillingParams struct {
	// This is used to determine the number of billing cycles to prebill.
	Iterations *int64 `form:"iterations" json:"iterations"`
	// Whether to cancel or preserve `prebilling` if the subscription is updated during the prebilled period. The default value is `reset`.
	UpdateBehavior *string `form:"update_behavior" json:"update_behavior,omitempty"`
}

// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges. This will be unset if you POST an empty value.
type SubscriptionUpdateTransferDataParams struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination.
	AmountPercent *float64 `form:"amount_percent" json:"amount_percent,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// Defines how the subscription should behave when the user's free trial ends.
type SubscriptionUpdateTrialSettingsEndBehaviorParams struct {
	// Indicates how the subscription's billing cycle anchor is reset when a trial ends. Defaults to `now`.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
	MissingPaymentMethod *string `form:"missing_payment_method" json:"missing_payment_method,omitempty"`
}

// Settings related to subscription trials.
type SubscriptionUpdateTrialSettingsParams struct {
	// Defines how the subscription should behave when the user's free trial ends.
	EndBehavior *SubscriptionUpdateTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior"`
}

// Updates an existing subscription to match the specified parameters.
// When changing prices or quantities, we optionally prorate the price we charge next month to make up for any price changes.
// To preview how the proration is calculated, use the [create preview](https://docs.stripe.com/docs/api/invoices/create_preview) endpoint.
//
// By default, we prorate subscription changes. For example, if a customer signs up on May 1 for a 100 price, they'll be billed 100 immediately. If on May 15 they switch to a 200 price, then on June 1 they'll be billed 250 (200 for a renewal of her subscription, plus a 50 prorating adjustment for half of the previous month's 100 difference). Similarly, a downgrade generates a credit that is applied to the next invoice. We also prorate when you make quantity changes. You can also [use scripts to prorate your billing. To learn more, see <a href="/billing/subscriptions/prorations">Prorations](https://docs.stripe.com/billing/scripts/stripe-authored/proration).
//
// Switching prices does not normally change the billing date or generate an immediate charge unless:
//
// The billing interval is changed (for example, from monthly to yearly).
// The subscription moves from free to paid.
// A trial starts or ends.
//
// In these cases, we apply a credit for the unused time on the previous price, immediately charge the customer using the new price, and reset the billing date. Learn about how [Stripe immediately attempts payment for subscription changes](https://docs.stripe.com/docs/billing/subscriptions/upgrade-downgrade#immediate-payment).
//
// If you want to charge for an upgrade immediately, pass proration_behavior as always_invoice to create prorations, automatically invoice the customer for those proration adjustments, and attempt to collect payment. If you pass create_prorations, the prorations are created but not automatically invoiced. If you want to bill the customer for the prorations before the subscription's renewal date, you need to manually [invoice the customer](https://docs.stripe.com/docs/api/invoices/create).
//
// If you don't want to prorate, set the proration_behavior option to none. With this option, the customer is billed 100 on May 1 and 200 on June 1. Similarly, if you set proration_behavior to none when switching between different billing intervals (for example, from monthly to yearly), we don't generate any credits for the old subscription's unused time. We still reset the billing date and bill immediately for the new subscription.
//
// Updating the quantity on a subscription many times in an hour may result in [rate limiting. If you need to bill for a frequently changing quantity, consider integrating <a href="/docs/billing/subscriptions/usage-based">usage-based billing](https://docs.stripe.com/docs/rate-limits) instead.
type SubscriptionUpdateParams struct {
	Params `form:"*"`
	// A list of prices and quantities that will generate invoice items appended to the next invoice for this subscription. You may pass up to 20 items.
	AddInvoiceItems []*SubscriptionUpdateAddInvoiceItemParams `form:"add_invoice_items" json:"add_invoice_items,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. The request must be made by a platform account on a connected account in order to set an application fee percentage. For more information, see the application fees [documentation](https://docs.stripe.com/connect/subscriptions#collect-fees).
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
	// Automatic tax settings for this subscription. We recommend you only include this parameter when the existing value is being changed.
	AutomaticTax *SubscriptionUpdateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Controls how the subscription's billing cycle anchor changes. Set `type` to `now` to reset the billing cycle anchor to the current time (in UTC), or `unchanged` to preserve it. For more information, see the billing cycle [documentation](https://docs.stripe.com/billing/subscriptions/billing-cycle).
	BillingCycleAnchor          *int64 `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	BillingCycleAnchorNow       *bool  `form:"-"` // See custom AppendTo
	BillingCycleAnchorUnchanged *bool  `form:"-"` // See custom AppendTo
	// The Billing Group which controls the timing of recurring invoice generation for this subscription. If unset, the subscription will bill according to its own configured schedule and create its own invoices. If set, this subscription will be billed by the cadence instead, potentially sharing invoices with the other subscriptions linked to that Cadence.
	BillingGroup *string `form:"billing_group" json:"billing_group,omitempty"`
	// An array of billing schedules, which allow you to bill customers in advance for multiple service periods. Requires flexible billing mode and API version 2026-05-27.dahlia or later. Learn more about [prebilling](https://docs.stripe.com/billing/subscriptions/prebilling).
	BillingSchedules []*SubscriptionUpdateBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. When updating, pass an empty string to remove previously-defined thresholds.
	BillingThresholds *SubscriptionUpdateBillingThresholdsParams `form:"billing_thresholds" json:"billing_thresholds,omitempty"`
	// A timestamp at which the subscription should cancel. If set to a date before the current period ends, this will cause a proration if prorations have been enabled using `proration_behavior`. If set during a future period, this will always cause a proration for that period.
	CancelAt               *int64 `form:"cancel_at" json:"cancel_at,omitempty"`
	CancelAtMaxBilledUntil *bool  `form:"-"` // See custom AppendTo
	CancelAtMaxPeriodEnd   *bool  `form:"-"` // See custom AppendTo
	CancelAtMinPeriodEnd   *bool  `form:"-"` // See custom AppendTo
	// Indicate whether this subscription should cancel at the end of the current period (`current_period_end`).
	CancelAtPeriodEnd *bool `form:"cancel_at_period_end" json:"cancel_at_period_end,omitempty"`
	// Details about why this subscription was cancelled
	CancellationDetails *SubscriptionUpdateCancellationDetailsParams `form:"cancellation_details" json:"cancellation_details,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this subscription at the end of the cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// Number of days a customer has to pay invoices generated by this subscription. Valid only for subscriptions where `collection_method` is set to `send_invoice`.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// ID of the default payment method for the subscription. It must belong to the customer associated with the subscription. This takes precedence over `default_source`. If neither are set, invoices will use the customer's [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/object#customer_object-invoice_settings-default_payment_method) or [default_source](https://docs.stripe.com/api/customers/object#customer_object-default_source). For subscriptions created by Checkout Sessions with Managed Payments enabled, you can't update this field directly through the API. Customers can update it through the Customer Portal.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// ID of the default payment source for the subscription. It must belong to the customer associated with the subscription and be in a chargeable state. If `default_payment_method` is also set, `default_payment_method` will take precedence. If neither are set, invoices will use the customer's [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/object#customer_object-invoice_settings-default_payment_method) or [default_source](https://docs.stripe.com/api/customers/object#customer_object-default_source).
	DefaultSource *string `form:"default_source" json:"default_source,omitempty"`
	// The tax rates that will apply to any subscription item that does not have `tax_rates` set. Invoices created will have their `default_tax_rates` populated from the subscription. Pass an empty string to remove previously-defined tax rates.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// The coupons to redeem into discounts for the subscription. A populated array overwrites the existing discounts on the subscription. If not specified or empty array, it leaves the subscription's discounts unchanged. If empty string, it clears the subscription's discounts.
	Discounts []*SubscriptionUpdateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// All invoices will be billed using the specified settings.
	InvoiceSettings *SubscriptionUpdateInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// A list of up to 20 subscription items, each with an attached price.
	Items []*SubscriptionUpdateItemParams `form:"items" json:"items,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Indicates if a customer is on or off-session while an invoice payment is attempted. Defaults to `false` (on-session).
	OffSession *bool `form:"off_session" json:"off_session,omitempty"`
	// The account on behalf of which to charge, for each of the subscription's invoices.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
	PauseCollection *SubscriptionUpdatePauseCollectionParams `form:"pause_collection" json:"pause_collection,omitempty"`
	// Controls how Stripe handles payment when a subscription update requires payment and `collection_method=charge_automatically`.
	PaymentBehavior *string `form:"payment_behavior" json:"payment_behavior,omitempty"`
	// Payment settings to pass to invoices created by the subscription.
	PaymentSettings *SubscriptionUpdatePaymentSettingsParams `form:"payment_settings" json:"payment_settings,omitempty"`
	// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api/invoices/create) for the given subscription at the specified interval.
	PendingInvoiceItemInterval *SubscriptionUpdatePendingInvoiceItemIntervalParams `form:"pending_invoice_item_interval" json:"pending_invoice_item_interval,omitempty"`
	// If specified, the invoicing for the given billing cycle iterations will be processed now.
	Prebilling *SubscriptionUpdatePrebillingParams `form:"prebilling" json:"prebilling,omitempty"`
	// Token used to resolve the presentment currency and FX rate applied to this subscription's adaptive pricing.
	PricingToken *string `form:"pricing_token" json:"pricing_token,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/billing/subscriptions/prorations) when the billing cycle changes (e.g., when switching plans, resetting `billing_cycle_anchor=now`, or starting a trial), or if an item's `quantity` changes. The default value is `create_prorations`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// If set, prorations will be calculated as though the subscription was updated at the given time. This can be used to apply exactly the same prorations that were previewed with the [create preview](https://stripe.com/docs/api/invoices/create_preview) endpoint. `proration_date` can also be used to implement custom proration logic, such as prorating by day instead of by second, by providing the time that you wish to use for proration calculations.
	ProrationDate *int64 `form:"proration_date" json:"proration_date,omitempty"`
	// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges. This will be unset if you POST an empty value.
	TransferData *SubscriptionUpdateTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// Unix timestamp representing the end of the trial period the customer will get before being charged for the first time. This will always overwrite any trials that might apply via a subscribed plan. If set, `trial_end` will override the default trial period of the plan the customer is being subscribed to. The `billing_cycle_anchor` will be updated to the `trial_end` value. The special value `now` can be provided to end the customer's trial immediately. Can be at most two years from `billing_cycle_anchor`.
	TrialEnd    *int64 `form:"trial_end" json:"trial_end,omitempty"`
	TrialEndNow *bool  `form:"-"` // See custom AppendTo
	// Indicates whether the subscription inherits a plan's `trial_period_days` or the trial period of a price specified in `items[].price`. Setting `trial_end` per subscription is preferred, and this defaults to `false`. Setting this flag to `true` together with `trial_end` is not allowed. See [Using trial periods on subscriptions](https://docs.stripe.com/billing/subscriptions/trials/free-trials) to learn more.
	TrialFromPlan *bool `form:"trial_from_plan" json:"trial_from_plan,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *SubscriptionUpdateTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
	UnsetFields   []SubscriptionUpdateParamsUnsetField   `form:"-" json:"-"`
}

// SubscriptionUpdateParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionUpdateParams.
type SubscriptionUpdateParamsUnsetField string

const (
	SubscriptionUpdateParamsUnsetFieldApplicationFeePercent      SubscriptionUpdateParamsUnsetField = "application_fee_percent"
	SubscriptionUpdateParamsUnsetFieldBillingSchedules           SubscriptionUpdateParamsUnsetField = "billing_schedules"
	SubscriptionUpdateParamsUnsetFieldBillingThresholds          SubscriptionUpdateParamsUnsetField = "billing_thresholds"
	SubscriptionUpdateParamsUnsetFieldCancelAt                   SubscriptionUpdateParamsUnsetField = "cancel_at"
	SubscriptionUpdateParamsUnsetFieldDefaultSource              SubscriptionUpdateParamsUnsetField = "default_source"
	SubscriptionUpdateParamsUnsetFieldDefaultTaxRates            SubscriptionUpdateParamsUnsetField = "default_tax_rates"
	SubscriptionUpdateParamsUnsetFieldDescription                SubscriptionUpdateParamsUnsetField = "description"
	SubscriptionUpdateParamsUnsetFieldDiscounts                  SubscriptionUpdateParamsUnsetField = "discounts"
	SubscriptionUpdateParamsUnsetFieldMetadata                   SubscriptionUpdateParamsUnsetField = "metadata"
	SubscriptionUpdateParamsUnsetFieldOnBehalfOf                 SubscriptionUpdateParamsUnsetField = "on_behalf_of"
	SubscriptionUpdateParamsUnsetFieldPauseCollection            SubscriptionUpdateParamsUnsetField = "pause_collection"
	SubscriptionUpdateParamsUnsetFieldPendingInvoiceItemInterval SubscriptionUpdateParamsUnsetField = "pending_invoice_item_interval"
	SubscriptionUpdateParamsUnsetFieldTransferData               SubscriptionUpdateParamsUnsetField = "transfer_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionUpdateParams) AddUnsetField(field SubscriptionUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *SubscriptionUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SubscriptionUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// AppendTo implements custom encoding logic for SubscriptionUpdateParams.
func (p *SubscriptionUpdateParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.BillingCycleAnchorNow) {
		body.Add(form.FormatKey(append(keyParts, "billing_cycle_anchor")), "now")
	}
	if BoolValue(p.BillingCycleAnchorUnchanged) {
		body.Add(form.FormatKey(append(keyParts, "billing_cycle_anchor")), "unchanged")
	}
	if BoolValue(p.CancelAtMaxBilledUntil) {
		body.Add(form.FormatKey(append(keyParts, "cancel_at")), "max_billed_until")
	}
	if BoolValue(p.CancelAtMaxPeriodEnd) {
		body.Add(form.FormatKey(append(keyParts, "cancel_at")), "max_period_end")
	}
	if BoolValue(p.CancelAtMinPeriodEnd) {
		body.Add(form.FormatKey(append(keyParts, "cancel_at")), "min_period_end")
	}
	if BoolValue(p.TrialEndNow) {
		body.Add(form.FormatKey(append(keyParts, "trial_end")), "now")
	}
}

// Time span for the redeemed discount.
type SubscriptionCreateAddInvoiceItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type SubscriptionCreateAddInvoiceItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *SubscriptionCreateAddInvoiceItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons to redeem into discounts for the item.
type SubscriptionCreateAddInvoiceItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *SubscriptionCreateAddInvoiceItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// End of the invoice item period.
type SubscriptionCreateAddInvoiceItemPeriodEndParams struct {
	// A precise Unix timestamp for the end of the invoice item period. Must be greater than or equal to `period.start`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select how to calculate the end of the invoice item period.
	Type *string `form:"type" json:"type"`
}

// Start of the invoice item period.
type SubscriptionCreateAddInvoiceItemPeriodStartParams struct {
	// A precise Unix timestamp for the start of the invoice item period. Must be less than or equal to `period.end`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select how to calculate the start of the invoice item period.
	Type *string `form:"type" json:"type"`
}

// The period associated with this invoice item. If not set, `period.start.type` defaults to `max_item_period_start` and `period.end.type` defaults to `min_item_period_end`.
type SubscriptionCreateAddInvoiceItemPeriodParams struct {
	// End of the invoice item period.
	End *SubscriptionCreateAddInvoiceItemPeriodEndParams `form:"end" json:"end"`
	// Start of the invoice item period.
	Start *SubscriptionCreateAddInvoiceItemPeriodStartParams `form:"start" json:"start"`
}

// A list of prices and quantities that will generate invoice items appended to the next invoice for this subscription. You may pass up to 20 items.
type SubscriptionCreateAddInvoiceItemParams struct {
	// Controls whether discounts apply to this invoice item. Defaults to true if no value is provided.
	Discountable *bool `form:"discountable" json:"discountable,omitempty"`
	// The coupons to redeem into discounts for the item.
	Discounts []*SubscriptionCreateAddInvoiceItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The period associated with this invoice item. If not set, `period.start.type` defaults to `max_item_period_start` and `period.end.type` defaults to `min_item_period_end`.
	Period *SubscriptionCreateAddInvoiceItemPeriodParams `form:"period" json:"period,omitempty"`
	// The ID of the price object. One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
	PriceData *InvoiceItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item. Defaults to 1.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates which apply to the item. When set, the `default_tax_rates` do not apply to this item.
	TaxRates    []*string                                          `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []SubscriptionCreateAddInvoiceItemParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionCreateAddInvoiceItemParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCreateAddInvoiceItemParams.
type SubscriptionCreateAddInvoiceItemParamsUnsetField string

const (
	SubscriptionCreateAddInvoiceItemParamsUnsetFieldTaxRates SubscriptionCreateAddInvoiceItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCreateAddInvoiceItemParams) AddUnsetField(field SubscriptionCreateAddInvoiceItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SubscriptionCreateAddInvoiceItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type SubscriptionCreateAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Automatic tax settings for this subscription.
type SubscriptionCreateAutomaticTaxParams struct {
	// Enabled automatic tax calculation which will automatically compute tax rates on all invoices generated by the subscription.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *SubscriptionCreateAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// Mutually exclusive with billing_cycle_anchor and only valid with monthly and yearly price intervals. When provided, the billing_cycle_anchor is set to the next occurrence of the day_of_month at the hour, minute, and second UTC.
type SubscriptionCreateBillingCycleAnchorConfigParams struct {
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

// Configure behavior for flexible billing mode.
type SubscriptionCreateBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type SubscriptionCreateBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *SubscriptionCreateBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// Configure billing schedule differently for individual subscription items.
type SubscriptionCreateBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Specifies the billing period.
type SubscriptionCreateBillingScheduleBillUntilDurationParams struct {
	// Specifies billing duration. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
type SubscriptionCreateBillingScheduleBillUntilParams struct {
	// Specifies the billing period.
	Duration *SubscriptionCreateBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// The end date of the billing schedule.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
	Type *string `form:"type" json:"type"`
}

// An array of billing schedules, which allow you to bill customers in advance for multiple service periods. Requires flexible billing mode and API version 2026-05-27.dahlia or later. Learn more about [prebilling](https://docs.stripe.com/billing/subscriptions/prebilling).
type SubscriptionCreateBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*SubscriptionCreateBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
	BillUntil *SubscriptionCreateBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. When updating, pass an empty string to remove previously-defined thresholds.
type SubscriptionCreateBillingThresholdsParams struct {
	// Monetary threshold that triggers the subscription to advance to a new billing period
	AmountGTE *int64 `form:"amount_gte" json:"amount_gte,omitempty"`
	// Indicates if the `billing_cycle_anchor` should be reset when a threshold is reached. If true, `billing_cycle_anchor` will be updated to the date/time the threshold was last reached; otherwise, the value will remain unchanged.
	ResetBillingCycleAnchor *bool `form:"reset_billing_cycle_anchor" json:"reset_billing_cycle_anchor,omitempty"`
}

// Time span for the redeemed discount.
type SubscriptionCreateDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type SubscriptionCreateDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *SubscriptionCreateDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type SubscriptionCreateDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type SubscriptionCreateDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *SubscriptionCreateDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `subscription_service_cycle_anchor` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type SubscriptionCreateDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *SubscriptionCreateDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `now` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The coupons to redeem into discounts for the subscription. If not specified or empty, inherits the discount from the subscription's customer.
type SubscriptionCreateDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *SubscriptionCreateDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *SubscriptionCreateDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type SubscriptionCreateInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type SubscriptionCreateInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type SubscriptionCreateInvoiceSettingsParams struct {
	// The account tax IDs associated with the subscription. Will be set on invoices generated by the subscription.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*SubscriptionCreateInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer      *SubscriptionCreateInvoiceSettingsIssuerParams      `form:"issuer" json:"issuer,omitempty"`
	UnsetFields []SubscriptionCreateInvoiceSettingsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionCreateInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCreateInvoiceSettingsParams.
type SubscriptionCreateInvoiceSettingsParamsUnsetField string

const (
	SubscriptionCreateInvoiceSettingsParamsUnsetFieldAccountTaxIDs SubscriptionCreateInvoiceSettingsParamsUnsetField = "account_tax_ids"
	SubscriptionCreateInvoiceSettingsParamsUnsetFieldCustomFields  SubscriptionCreateInvoiceSettingsParamsUnsetField = "custom_fields"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCreateInvoiceSettingsParams) AddUnsetField(field SubscriptionCreateInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
type SubscriptionCreateItemBillingThresholdsParams struct {
	// Number of units that meets the billing threshold to advance the subscription to a new billing period (e.g., it takes 10 $5 units to meet a $50 [monetary threshold](https://docs.stripe.com/api/subscriptions/update#update_subscription-billing_thresholds-amount_gte))
	UsageGTE *int64 `form:"usage_gte" json:"usage_gte"`
}

// The trial offer to apply to this subscription item.
type SubscriptionCreateItemCurrentTrialParams struct {
	// Unix timestamp representing the end of the trial offer period. Required when the trial offer has `duration.type=timestamp`. Cannot be specified when `duration.type=relative`.
	TrialEnd *int64 `form:"trial_end" json:"trial_end,omitempty"`
	// The ID of the trial offer to apply to the subscription item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer"`
}

// Time span for the redeemed discount.
type SubscriptionCreateItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type SubscriptionCreateItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *SubscriptionCreateItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type SubscriptionCreateItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type SubscriptionCreateItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *SubscriptionCreateItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `subscription_service_cycle_anchor` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type SubscriptionCreateItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *SubscriptionCreateItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `now` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The coupons to redeem into discounts for the subscription item.
type SubscriptionCreateItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *SubscriptionCreateItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *SubscriptionCreateItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The recurring components of a price such as `interval` and `interval_count`.
type SubscriptionCreateItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
type SubscriptionCreateItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to.
	Product *string `form:"product" json:"product"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *SubscriptionCreateItemPriceDataRecurringParams `form:"recurring" json:"recurring"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// Define options to configure the trial on the subscription item.
type SubscriptionCreateItemTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// A list of up to 20 subscription items, each with an attached price.
type SubscriptionCreateItemParams struct {
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
	BillingThresholds *SubscriptionCreateItemBillingThresholdsParams `form:"billing_thresholds" json:"billing_thresholds,omitempty"`
	// The trial offer to apply to this subscription item.
	CurrentTrial *SubscriptionCreateItemCurrentTrialParams `form:"current_trial" json:"current_trial,omitempty"`
	// The coupons to redeem into discounts for the subscription item.
	Discounts []*SubscriptionCreateItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Plan ID for this item, as a string.
	Plan *string `form:"plan" json:"plan,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
	PriceData *SubscriptionCreateItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// A list of [Tax Rate](https://docs.stripe.com/api/tax_rates) ids. These Tax Rates will override the [`default_tax_rates`](https://docs.stripe.com/api/subscriptions/create#create_subscription-default_tax_rates) on the Subscription. When updating, pass an empty string to remove previously-defined tax rates.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// Define options to configure the trial on the subscription item.
	Trial       *SubscriptionCreateItemTrialParams       `form:"trial" json:"trial,omitempty"`
	UnsetFields []SubscriptionCreateItemParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionCreateItemParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCreateItemParams.
type SubscriptionCreateItemParamsUnsetField string

const (
	SubscriptionCreateItemParamsUnsetFieldBillingThresholds SubscriptionCreateItemParamsUnsetField = "billing_thresholds"
	SubscriptionCreateItemParamsUnsetFieldDiscounts         SubscriptionCreateItemParamsUnsetField = "discounts"
	SubscriptionCreateItemParamsUnsetFieldTaxRates          SubscriptionCreateItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCreateItemParams) AddUnsetField(field SubscriptionCreateItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SubscriptionCreateItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Additional fields for Mandate creation
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// Transaction type of the mandate.
	TransactionType *string `form:"transaction_type" json:"transaction_type,omitempty"`
}

// This sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsACSSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *SubscriptionCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// This sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBACSDebitParams struct {
	// Controls when the funds will be captured from the customer's account.
	DebitBehavior      *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// This sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBancontactParams struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
}

// Registration details about the buyer's organization.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams struct {
	// The address the company or entity is registered with.
	RegisteredAddress *AddressParams `form:"registered_address" json:"registered_address,omitempty"`
	// Company or entity name.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
	// The official registration number for the given registration type.
	RegistrationNumber *string `form:"registration_number" json:"registration_number,omitempty"`
	// Type of registration the company or entity holds in their registered country.
	RegistrationType *string `form:"registration_type" json:"registration_type,omitempty"`
	// VAT ID number.
	VAT         *string                                                                                     `form:"vat" json:"vat,omitempty"`
	UnsetFields []SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField string

const (
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegisteredAddress SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registered_address"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegistrationType  SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registration_type"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams) AddUnsetField(field SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// This sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParams struct {
	// Registration details about the buyer's organization.
	CompanyDetails *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams `form:"company_details" json:"company_details,omitempty"`
	UnsetFields    []SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField    `form:"-" json:"-"`
}

// SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParams.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField string

const (
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetFieldCompanyDetails SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField = "company_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParams) AddUnsetField(field SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration options for setting up a mandate
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBizumMandateOptionsParams struct {
	// Amount to be charged for future payments. Required when `amount_type=fixed`.
	Amount *int64 `form:"amount" json:"amount"`
	// Indicates the mandate amount type.
	AmountType *string `form:"amount_type" json:"amount_type"`
}

// This sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBizumParams struct {
	// Configuration options for setting up a mandate
	MandateOptions *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBizumMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up a mandate
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBLIKMandateOptionsParams struct {
	// Date when the mandate expires and no further payments will be charged. If not provided, the mandate will be set to be indefinite.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
}

// This sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsBLIKParams struct {
	// Configuration options for setting up a mandate
	MandateOptions *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBLIKMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate for cards issued in India.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsCardMandateOptionsParams struct {
	// Amount to be charged for future payments, specified in the presentment currency.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
}

// This sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsCardParams struct {
	// Controls early collection for eligible recurring payments on India-issued cards. Target-date billing aims to debit on the billing-cycle date but does not guarantee that date.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	// Configuration options for setting up an eMandate for cards issued in India.
	MandateOptions *SubscriptionCreatePaymentSettingsPaymentMethodOptionsCardMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Selected network to process this Subscription on. Depends on the available networks of the card attached to the Subscription. Can be only set confirm-time.
	Network *string `form:"network" json:"network,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
}

// This sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsCheckScanParams struct{}

// Configuration for eu_bank_transfer funding type.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for eu_bank_transfer funding type.
	EUBankTransfer *SubscriptionCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// The bank transfer type that can be used for funding. Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type *string `form:"type" json:"type,omitempty"`
}

// This sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *SubscriptionCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
}

// This sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsIDBankTransferParams struct{}

// This sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsKonbiniParams struct{}

// Additional fields for Mandate creation.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams struct {
	// The maximum amount that can be collected in a single invoice. If you don't specify a maximum, then there is no limit.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
}

// This sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation.
	MandateOptions *SubscriptionCreatePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up a mandate
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsPixMandateOptionsParams struct {
	// Amount to be charged for future payments. If not provided, defaults to 40000.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`. If not provided, the mandate will be active until canceled.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged. Defaults to the subscription servicing interval.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
}

// This sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsPixParams struct {
	// Timing configuration for collecting funds from the customer's account.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds *int64 `form:"expires_after_seconds" json:"expires_after_seconds,omitempty"`
	// Configuration options for setting up a mandate
	MandateOptions *SubscriptionCreatePaymentSettingsPaymentMethodOptionsPixMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// This sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsSEPADebitParams struct {
	// Controls when the funds will be captured from the customer's account.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
}

// Configuration options for setting up an eMandate
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// This sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsUpiParams struct {
	// Controls when the funds will be captured from the customer's account. Defaults to `not_specified`. Omit this parameter on an update to preserve the saved value; pass `not_specified` to clear it. Early collection is best effort and doesn't guarantee an exact debit date.
	DebitBehavior *string `form:"debit_behavior" json:"debit_behavior,omitempty"`
	// Configuration options for setting up an eMandate
	MandateOptions *SubscriptionCreatePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Provide filters for the linked accounts that the customer can select for the payment method.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams struct {
	// The account subcategories to use to filter for selectable accounts. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []*string `form:"account_subcategories" json:"account_subcategories,omitempty"`
	// ID of the institution to use to filter for selectable accounts.
	Institution *string `form:"institution" json:"institution,omitempty"`
}

// Additional fields for Financial Connections Session creation
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// Provide filters for the linked accounts that the customer can select for the payment method.
	Filters *SubscriptionCreatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams `form:"filters" json:"filters,omitempty"`
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
}

// This sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *SubscriptionCreatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// This sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is `ios` or `android`.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The client type that the end customer will pay from.
	Client *string `form:"client" json:"client,omitempty"`
}

// Payment-method-specific configuration to provide to invoices created by the subscription.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsParams struct {
	// This sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
	ACSSDebit *SubscriptionCreatePaymentSettingsPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// This sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
	BACSDebit *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// This sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
	Bancontact *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// This sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
	Billie *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBillieParams `form:"billie" json:"billie,omitempty"`
	// This sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
	Bizum *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// This sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
	BLIK *SubscriptionCreatePaymentSettingsPaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// This sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
	Card *SubscriptionCreatePaymentSettingsPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// This sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
	CheckScan *SubscriptionCreatePaymentSettingsPaymentMethodOptionsCheckScanParams `form:"check_scan" json:"check_scan,omitempty"`
	// This sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
	CustomerBalance *SubscriptionCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// This sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
	IDBankTransfer *SubscriptionCreatePaymentSettingsPaymentMethodOptionsIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// This sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
	Konbini *SubscriptionCreatePaymentSettingsPaymentMethodOptionsKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// This sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
	Payto *SubscriptionCreatePaymentSettingsPaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// This sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
	Pix *SubscriptionCreatePaymentSettingsPaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// This sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
	SEPADebit *SubscriptionCreatePaymentSettingsPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// This sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
	Upi *SubscriptionCreatePaymentSettingsPaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// This sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
	USBankAccount *SubscriptionCreatePaymentSettingsPaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// This sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
	WeChatPay   *SubscriptionCreatePaymentSettingsPaymentMethodOptionsWeChatPayParams   `form:"wechat_pay" json:"wechat_pay,omitempty"`
	UnsetFields []SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCreatePaymentSettingsPaymentMethodOptionsParams.
type SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField string

const (
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldACSSDebit       SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "acss_debit"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBACSDebit       SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bacs_debit"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBancontact      SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bancontact"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBillie          SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "billie"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBizum           SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bizum"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBLIK            SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "blik"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCard            SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "card"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCheckScan       SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "check_scan"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCustomerBalance SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "customer_balance"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldIDBankTransfer  SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "id_bank_transfer"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldKonbini         SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "konbini"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPayto           SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "payto"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPix             SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "pix"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldSEPADebit       SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "sepa_debit"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUpi             SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "upi"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUSBankAccount   SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "us_bank_account"
	SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldWeChatPay       SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "wechat_pay"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCreatePaymentSettingsPaymentMethodOptionsParams) AddUnsetField(field SubscriptionCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Payment settings to pass to invoices created by the subscription.
type SubscriptionCreatePaymentSettingsParams struct {
	// The ID of the mandate to use for the subscription's default payment method.
	Mandate *string `form:"mandate" json:"mandate,omitempty"`
	// Payment-method-specific configuration to provide to invoices created by the subscription.
	PaymentMethodOptions *SubscriptionCreatePaymentSettingsPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice). Should not be specified with payment_method_configuration
	PaymentMethodTypes []*string `form:"payment_method_types" json:"payment_method_types,omitempty"`
	// Configure whether Stripe updates `subscription.default_payment_method` when payment succeeds. Defaults to `off` if unspecified.
	SaveDefaultPaymentMethod *string                                             `form:"save_default_payment_method" json:"save_default_payment_method,omitempty"`
	UnsetFields              []SubscriptionCreatePaymentSettingsParamsUnsetField `form:"-" json:"-"`
}

// SubscriptionCreatePaymentSettingsParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCreatePaymentSettingsParams.
type SubscriptionCreatePaymentSettingsParamsUnsetField string

const (
	SubscriptionCreatePaymentSettingsParamsUnsetFieldPaymentMethodTypes SubscriptionCreatePaymentSettingsParamsUnsetField = "payment_method_types"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCreatePaymentSettingsParams) AddUnsetField(field SubscriptionCreatePaymentSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api/invoices/create) for the given subscription at the specified interval.
type SubscriptionCreatePendingInvoiceItemIntervalParams struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// If specified, the invoicing for the given billing cycle iterations will be processed now.
type SubscriptionCreatePrebillingParams struct {
	// This is used to determine the number of billing cycles to prebill.
	Iterations *int64 `form:"iterations" json:"iterations"`
	// Whether to cancel or preserve `prebilling` if the subscription is updated during the prebilled period. The default value is `reset`.
	UpdateBehavior *string `form:"update_behavior" json:"update_behavior,omitempty"`
}

// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges.
type SubscriptionCreateTransferDataParams struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination.
	AmountPercent *float64 `form:"amount_percent" json:"amount_percent,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// Defines how the subscription should behave when the user's free trial ends.
type SubscriptionCreateTrialSettingsEndBehaviorParams struct {
	// Indicates how the subscription's billing cycle anchor is reset when a trial ends. Defaults to `now`.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
	MissingPaymentMethod *string `form:"missing_payment_method" json:"missing_payment_method,omitempty"`
}

// Settings related to subscription trials.
type SubscriptionCreateTrialSettingsParams struct {
	// Defines how the subscription should behave when the user's free trial ends.
	EndBehavior *SubscriptionCreateTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior"`
}

// Creates a new subscription on an existing customer. Each customer can have up to 500 active or scheduled subscriptions.
//
// When you create a subscription with collection_method=charge_automatically, the first invoice is finalized as part of the request.
// The payment_behavior parameter determines the exact behavior of the initial payment.
//
// To start subscriptions where the first invoice always begins in a draft status, use [subscription schedules](https://docs.stripe.com/docs/billing/subscriptions/subscription-schedules#managing) instead.
// Schedules provide the flexibility to model more complex billing configurations that change over time.
type SubscriptionCreateParams struct {
	Params `form:"*"`
	// A list of prices and quantities that will generate invoice items appended to the next invoice for this subscription. You may pass up to 20 items.
	AddInvoiceItems []*SubscriptionCreateAddInvoiceItemParams `form:"add_invoice_items" json:"add_invoice_items,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. The request must be made by a platform account on a connected account in order to set an application fee percentage. For more information, see the application fees [documentation](https://docs.stripe.com/connect/subscriptions#collect-fees).
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
	// Automatic tax settings for this subscription.
	AutomaticTax *SubscriptionCreateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// A past timestamp to backdate the subscription's start date to. If set, the first invoice will contain line items for the timespan between the start date and the current time. Can be combined with trials and the billing cycle anchor.
	BackdateStartDate *int64 `form:"backdate_start_date" json:"backdate_start_date,omitempty"`
	// A future timestamp in UTC format to anchor the subscription's [billing cycle](https://docs.stripe.com/subscriptions/billing-cycle). The anchor is the reference point that aligns future billing cycle dates. It sets the day of week for `week` intervals, the day of month for `month` and `year` intervals, and the month of year for `year` intervals.
	BillingCycleAnchor *int64 `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Mutually exclusive with billing_cycle_anchor and only valid with monthly and yearly price intervals. When provided, the billing_cycle_anchor is set to the next occurrence of the day_of_month at the hour, minute, and second UTC.
	BillingCycleAnchorConfig    *SubscriptionCreateBillingCycleAnchorConfigParams `form:"billing_cycle_anchor_config" json:"billing_cycle_anchor_config,omitempty"`
	BillingCycleAnchorNow       *bool                                             `form:"-"` // See custom AppendTo
	BillingCycleAnchorUnchanged *bool                                             `form:"-"` // See custom AppendTo
	// The Billing Group which controls the timing of recurring invoice generation for this subscription. If unset, the subscription will bill according to its own configured schedule and create its own invoices. If set, this subscription will be billed by the cadence instead, potentially sharing invoices with the other subscriptions linked to that Cadence.
	BillingGroup *string `form:"billing_group" json:"billing_group,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *SubscriptionCreateBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// An array of billing schedules, which allow you to bill customers in advance for multiple service periods. Requires flexible billing mode and API version 2026-05-27.dahlia or later. Learn more about [prebilling](https://docs.stripe.com/billing/subscriptions/prebilling).
	BillingSchedules []*SubscriptionCreateBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. When updating, pass an empty string to remove previously-defined thresholds.
	BillingThresholds *SubscriptionCreateBillingThresholdsParams `form:"billing_thresholds" json:"billing_thresholds,omitempty"`
	// A timestamp at which the subscription should cancel. If set to a date before the current period ends, this will cause a proration if prorations have been enabled using `proration_behavior`. If set during a future period, this will always cause a proration for that period.
	CancelAt               *int64 `form:"cancel_at" json:"cancel_at,omitempty"`
	CancelAtMaxBilledUntil *bool  `form:"-"` // See custom AppendTo
	CancelAtMaxPeriodEnd   *bool  `form:"-"` // See custom AppendTo
	CancelAtMinPeriodEnd   *bool  `form:"-"` // See custom AppendTo
	// Indicate whether this subscription should cancel at the end of the current period (`current_period_end`). Defaults to `false`.
	CancelAtPeriodEnd *bool `form:"cancel_at_period_end" json:"cancel_at_period_end,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this subscription at the end of the cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The identifier of the customer to subscribe.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The identifier of the account representing the customer to subscribe.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Number of days a customer has to pay invoices generated by this subscription. Valid only for subscriptions where `collection_method` is set to `send_invoice`.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// ID of the default payment method for the subscription. It must belong to the customer associated with the subscription. This takes precedence over `default_source`. If neither are set, invoices will use the customer's [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/object#customer_object-invoice_settings-default_payment_method) or [default_source](https://docs.stripe.com/api/customers/object#customer_object-default_source).
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// ID of the default payment source for the subscription. It must belong to the customer associated with the subscription and be in a chargeable state. If `default_payment_method` is also set, `default_payment_method` will take precedence. If neither are set, invoices will use the customer's [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/object#customer_object-invoice_settings-default_payment_method) or [default_source](https://docs.stripe.com/api/customers/object#customer_object-default_source).
	DefaultSource *string `form:"default_source" json:"default_source,omitempty"`
	// The tax rates that will apply to any subscription item that does not have `tax_rates` set. Invoices created will have their `default_tax_rates` populated from the subscription.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// The coupons to redeem into discounts for the subscription. If not specified or empty, inherits the discount from the subscription's customer.
	Discounts []*SubscriptionCreateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// All invoices will be billed using the specified settings.
	InvoiceSettings *SubscriptionCreateInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// A list of up to 20 subscription items, each with an attached price.
	Items []*SubscriptionCreateItemParams `form:"items" json:"items,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Indicates if a customer is on or off-session while an invoice payment is attempted. Defaults to `false` (on-session).
	OffSession *bool `form:"off_session" json:"off_session,omitempty"`
	// The account on behalf of which to charge, for each of the subscription's invoices.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// Controls how Stripe handles the first invoice when payment is required and `collection_method=charge_automatically`. Subscriptions with `collection_method=send_invoice` are automatically activated regardless of the first Invoice status.
	PaymentBehavior *string `form:"payment_behavior" json:"payment_behavior,omitempty"`
	// Payment settings to pass to invoices created by the subscription.
	PaymentSettings *SubscriptionCreatePaymentSettingsParams `form:"payment_settings" json:"payment_settings,omitempty"`
	// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api/invoices/create) for the given subscription at the specified interval.
	PendingInvoiceItemInterval *SubscriptionCreatePendingInvoiceItemIntervalParams `form:"pending_invoice_item_interval" json:"pending_invoice_item_interval,omitempty"`
	// If specified, the invoicing for the given billing cycle iterations will be processed now.
	Prebilling *SubscriptionCreatePrebillingParams `form:"prebilling" json:"prebilling,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/billing/subscriptions/prorations) resulting from the `billing_cycle_anchor`. If no value is passed, the default is `create_prorations`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// If specified, the funds from the subscription's invoices will be transferred to the destination and the ID of the resulting transfers will be found on the resulting charges.
	TransferData *SubscriptionCreateTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// Unix timestamp representing the end of the trial period the customer will get before being charged for the first time. If set, trial_end will override the default trial period of the plan the customer is being subscribed to. The special value `now` can be provided to end the customer's trial immediately. Can be at most two years from `billing_cycle_anchor`. See [Using trial periods on subscriptions](https://docs.stripe.com/billing/subscriptions/trials/free-trials) to learn more.
	TrialEnd    *int64 `form:"trial_end" json:"trial_end,omitempty"`
	TrialEndNow *bool  `form:"-"` // See custom AppendTo
	// Indicates whether the subscription inherits a plan's `trial_period_days` or the trial period of a price specified in `items[].price`. Setting `trial_end` per subscription is preferred, and this defaults to `false`. Setting this flag to `true` together with `trial_end` is not allowed. See [Using trial periods on subscriptions](https://docs.stripe.com/billing/subscriptions/trials/free-trials) to learn more.
	TrialFromPlan *bool `form:"trial_from_plan" json:"trial_from_plan,omitempty"`
	// Integer representing the number of trial period days before the customer is charged for the first time. This will always overwrite any trials that might apply via a subscribed plan. See [Using trial periods on subscriptions](https://docs.stripe.com/billing/subscriptions/trials/free-trials) to learn more.
	TrialPeriodDays *int64 `form:"trial_period_days" json:"trial_period_days,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *SubscriptionCreateTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
	UnsetFields   []SubscriptionCreateParamsUnsetField   `form:"-" json:"-"`
}

// SubscriptionCreateParamsUnsetField is the list of fields that can be cleared/unset on SubscriptionCreateParams.
type SubscriptionCreateParamsUnsetField string

const (
	SubscriptionCreateParamsUnsetFieldApplicationFeePercent      SubscriptionCreateParamsUnsetField = "application_fee_percent"
	SubscriptionCreateParamsUnsetFieldBillingThresholds          SubscriptionCreateParamsUnsetField = "billing_thresholds"
	SubscriptionCreateParamsUnsetFieldDefaultTaxRates            SubscriptionCreateParamsUnsetField = "default_tax_rates"
	SubscriptionCreateParamsUnsetFieldDiscounts                  SubscriptionCreateParamsUnsetField = "discounts"
	SubscriptionCreateParamsUnsetFieldMetadata                   SubscriptionCreateParamsUnsetField = "metadata"
	SubscriptionCreateParamsUnsetFieldOnBehalfOf                 SubscriptionCreateParamsUnsetField = "on_behalf_of"
	SubscriptionCreateParamsUnsetFieldPendingInvoiceItemInterval SubscriptionCreateParamsUnsetField = "pending_invoice_item_interval"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SubscriptionCreateParams) AddUnsetField(field SubscriptionCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *SubscriptionCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SubscriptionCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// AppendTo implements custom encoding logic for SubscriptionCreateParams.
func (p *SubscriptionCreateParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.BillingCycleAnchorNow) {
		body.Add(form.FormatKey(append(keyParts, "billing_cycle_anchor")), "now")
	}
	if BoolValue(p.BillingCycleAnchorUnchanged) {
		body.Add(form.FormatKey(append(keyParts, "billing_cycle_anchor")), "unchanged")
	}
	if BoolValue(p.CancelAtMaxBilledUntil) {
		body.Add(form.FormatKey(append(keyParts, "cancel_at")), "max_billed_until")
	}
	if BoolValue(p.CancelAtMaxPeriodEnd) {
		body.Add(form.FormatKey(append(keyParts, "cancel_at")), "max_period_end")
	}
	if BoolValue(p.CancelAtMinPeriodEnd) {
		body.Add(form.FormatKey(append(keyParts, "cancel_at")), "min_period_end")
	}
	if BoolValue(p.TrialEndNow) {
		body.Add(form.FormatKey(append(keyParts, "trial_end")), "now")
	}
}

// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
type SubscriptionAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason struct {
	// The parameter that prevented `automatic_tax` from being enabled (for example `default_tax_rates`).
	ConflictingField string `json:"conflicting_field"`
}

// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
type SubscriptionAutomaticTaxEnablementDetails struct {
	// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
	IntegrationConfigurationDisabledReason *SubscriptionAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason `json:"integration_configuration_disabled_reason"`
	// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
	Source SubscriptionAutomaticTaxEnablementDetailsSource `json:"source"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type SubscriptionAutomaticTaxLiability struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type SubscriptionAutomaticTaxLiabilityType `json:"type"`
}
type SubscriptionAutomaticTax struct {
	// If Stripe disabled automatic tax, this enum describes why.
	DisabledReason SubscriptionAutomaticTaxDisabledReason `json:"disabled_reason"`
	// Whether Stripe automatically computes tax on this subscription.
	Enabled bool `json:"enabled"`
	// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
	EnablementDetails *SubscriptionAutomaticTaxEnablementDetails `json:"enablement_details,omitempty"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *SubscriptionAutomaticTaxLiability `json:"liability"`
}

// The fixed values used to calculate the `billing_cycle_anchor`.
type SubscriptionBillingCycleAnchorConfig struct {
	// The day of the month of the billing_cycle_anchor.
	DayOfMonth int64 `json:"day_of_month"`
	// The hour of the day of the billing_cycle_anchor.
	Hour int64 `json:"hour"`
	// The minute of the hour of the billing_cycle_anchor.
	Minute int64 `json:"minute"`
	// The month to start full cycle billing periods.
	Month int64 `json:"month"`
	// The second of the minute of the billing_cycle_anchor.
	Second int64 `json:"second"`
}

// Configure behavior for flexible billing mode
type SubscriptionBillingModeFlexible struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts SubscriptionBillingModeFlexibleProrationDiscounts `json:"proration_discounts,omitempty"`
}

// The billing mode of the subscription.
type SubscriptionBillingMode struct {
	// Configure behavior for flexible billing mode
	Flexible *SubscriptionBillingModeFlexible `json:"flexible"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	Type SubscriptionBillingModeType `json:"type"`
	// Details on when the current billing_mode was adopted.
	UpdatedAt int64 `json:"updated_at,omitempty"`
}

// Specifies which subscription items the billing schedule applies to.
type SubscriptionBillingScheduleAppliesTo struct {
	// The billing schedule will apply to the subscription item with the given price ID.
	Price *Price `json:"price"`
	// Controls which subscription items the billing schedule applies to.
	Type SubscriptionBillingScheduleAppliesToType `json:"type"`
}

// Specifies the billing period.
type SubscriptionBillingScheduleBillUntilDuration struct {
	// Specifies billing duration. Either `day`, `week`, `month` or `year`.
	Interval SubscriptionBillingScheduleBillUntilDurationInterval `json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount int64 `json:"interval_count"`
}

// Specifies the end of billing period.
type SubscriptionBillingScheduleBillUntil struct {
	// The timestamp the billing schedule will apply until.
	ComputedTimestamp int64 `json:"computed_timestamp"`
	// Specifies the billing period.
	Duration *SubscriptionBillingScheduleBillUntilDuration `json:"duration"`
	// If specified, the billing schedule will apply until the specified timestamp.
	Timestamp int64 `json:"timestamp"`
	// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
	Type SubscriptionBillingScheduleBillUntilType `json:"type"`
}

// Billing schedules for this subscription.
type SubscriptionBillingSchedule struct {
	// Specifies which subscription items the billing schedule applies to.
	AppliesTo []*SubscriptionBillingScheduleAppliesTo `json:"applies_to"`
	// Specifies the end of billing period.
	BillUntil *SubscriptionBillingScheduleBillUntil `json:"bill_until"`
	// Unique identifier for the billing schedule.
	Key string `json:"key"`
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period
type SubscriptionBillingThresholds struct {
	// Monetary threshold that triggers the subscription to create an invoice
	AmountGTE int64 `json:"amount_gte"`
	// Indicates if the `billing_cycle_anchor` should be reset when a threshold is reached. If true, `billing_cycle_anchor` will be updated to the date/time the threshold was last reached; otherwise, the value will remain unchanged. This value may not be `true` if the subscription contains items with plans that have `aggregate_usage=last_ever`.
	ResetBillingCycleAnchor bool `json:"reset_billing_cycle_anchor"`
}

// Details about why this subscription was cancelled
type SubscriptionCancellationDetails struct {
	// Additional comments about why the user canceled the subscription, if the subscription was canceled explicitly by the user.
	Comment string `json:"comment"`
	// The customer submitted reason for why they canceled, if the subscription was canceled explicitly by the user.
	Feedback SubscriptionCancellationDetailsFeedback `json:"feedback"`
	// Customized feedback options that provide deeper insight into why the subscription was canceled, if the subscription was canceled explicitly by the user.
	FeedbackOption *BillingFeedbackOption `json:"feedback_option"`
	// Why this subscription was canceled.
	Reason SubscriptionCancellationDetailsReason `json:"reason"`
}

// The invoice whose finalization failed and when it failed.
type SubscriptionCollectionDetailsRequiresAttentionFailedInvoiceFinalization struct {
	// Unix timestamp in seconds when the invoice failed finalization.
	FailedAt int64 `json:"failed_at"`
	// ID of the invoice that failed finalization.
	Invoice *Invoice `json:"invoice"`
}

// Information about a collection issue requiring attention, if any.
type SubscriptionCollectionDetailsRequiresAttention struct {
	// The invoice whose finalization failed and when it failed.
	FailedInvoiceFinalization *SubscriptionCollectionDetailsRequiresAttentionFailedInvoiceFinalization `json:"failed_invoice_finalization"`
	// Reason collection requires attention.
	Reason SubscriptionCollectionDetailsRequiresAttentionReason `json:"reason"`
}

// Details about collection issues that require attention on this subscription.
type SubscriptionCollectionDetails struct {
	// Information about a collection issue requiring attention, if any.
	RequiresAttention *SubscriptionCollectionDetailsRequiresAttention `json:"requires_attention"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type SubscriptionInvoiceSettingsCustomField struct {
	// The name of the custom field.
	Name string `json:"name"`
	// The value of the custom field.
	Value string `json:"value"`
}
type SubscriptionInvoiceSettingsIssuer struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type SubscriptionInvoiceSettingsIssuerType `json:"type"`
}
type SubscriptionInvoiceSettings struct {
	// The account tax IDs associated with the subscription. Will be set on invoices generated by the subscription.
	AccountTaxIDs []*TaxID `json:"account_tax_ids"`
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*SubscriptionInvoiceSettingsCustomField `json:"custom_fields"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Footer to be displayed on the invoice.
	Footer string                             `json:"footer"`
	Issuer *SubscriptionInvoiceSettingsIssuer `json:"issuer"`
}

// The involved price pairs in each failed transition.
type SubscriptionLastPriceMigrationErrorFailedTransition struct {
	// The original price to be migrated.
	SourcePrice string `json:"source_price"`
	// The intended resulting price of the migration.
	TargetPrice string `json:"target_price"`
}

// Details of the most recent price migration that failed for the subscription.
type SubscriptionLastPriceMigrationError struct {
	// The time at which the price migration encountered an error.
	ErroredAt int64 `json:"errored_at"`
	// The involved price pairs in each failed transition.
	FailedTransitions []*SubscriptionLastPriceMigrationErrorFailedTransition `json:"failed_transitions"`
	// The type of error encountered by the price migration.
	Type SubscriptionLastPriceMigrationErrorType `json:"type"`
}

// Settings for Managed Payments for this Subscription and resulting [Invoices](https://docs.stripe.com/api/invoices/object) and [PaymentIntents](https://docs.stripe.com/api/payment_intents/object).
type SubscriptionManagedPayments struct {
	// Set to `true` to enable [Managed Payments](https://docs.stripe.com/payments/managed-payments), Stripe's merchant of record solution, for this session.
	Enabled bool `json:"enabled"`
}

// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
type SubscriptionPauseCollection struct {
	// The payment collection behavior for this subscription while paused.
	Behavior SubscriptionPauseCollectionBehavior `json:"behavior"`
	// The time after which the subscription will resume collecting payments.
	ResumesAt int64 `json:"resumes_at"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptions struct {
	// Transaction type of the mandate.
	TransactionType SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType `json:"transaction_type"`
}

// This sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebit struct {
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptions `json:"mandate_options,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod `json:"verification_method,omitempty"`
}

// This sub-hash contains details about the Bacs Direct Debit payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebit struct {
	// Controls when the funds will be captured from the customer's account.
	DebitBehavior      string                                                                     `json:"debit_behavior"`
	VerificationMethod SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod `json:"verification_method,omitempty"`
}

// This sub-hash contains details about the Bancontact payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsBancontact struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage string `json:"preferred_language"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetails struct {
	RegisteredAddress *Address `json:"registered_address,omitempty"`
	// Company or entity name.
	RegisteredName string `json:"registered_name"`
	// The official registration number for the given registration type.
	RegistrationNumber string `json:"registration_number"`
	// Type of registration the company or entity holds in their registered country.
	RegistrationType SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType `json:"registration_type,omitempty"`
	// VAT ID number.
	VAT string `json:"vat"`
}

// This sub-hash contains details about the Billie payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsBillie struct {
	CompanyDetails *SubscriptionPaymentSettingsPaymentMethodOptionsBillieCompanyDetails `json:"company_details,omitempty"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsBizumMandateOptions struct {
	// Amount to be charged for future payments. Required when `amount_type=fixed`.
	Amount int64 `json:"amount,omitempty"`
	// Indicates the mandate amount type.
	AmountType SubscriptionPaymentSettingsPaymentMethodOptionsBizumMandateOptionsAmountType `json:"amount_type,omitempty"`
}

// This sub-hash contains details about the Bizum payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsBizum struct {
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsBizumMandateOptions `json:"mandate_options,omitempty"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsBLIKMandateOptions struct {
	// Date when the mandate expires and no further payments will be charged. If not provided, the mandate will be set to be indefinite.
	ExpiresAt int64 `json:"expires_at"`
}

// This sub-hash contains details about the Blik payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsBLIK struct {
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsBLIKMandateOptions `json:"mandate_options,omitempty"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptions struct {
	// Amount to be charged for future payments, specified in the presentment currency.
	Amount int64 `json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptionsAmountType `json:"amount_type"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description string `json:"description"`
}

// This sub-hash contains details about the Card payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsCard struct {
	// Controls early collection for eligible recurring payments on India-issued cards. Target-date billing aims to debit on the billing-cycle date but does not guarantee that date.
	DebitBehavior  string                                                             `json:"debit_behavior,omitempty"`
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsCardMandateOptions `json:"mandate_options,omitempty"`
	// Selected network to process this Subscription on. Depends on the available networks of the card attached to the Subscription. Can be only set confirm-time.
	Network SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork `json:"network"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure `json:"request_three_d_secure"`
}

// This sub-hash contains details about the Check Scan payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsCheckScan struct{}
type SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country string `json:"country"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer struct {
	EUBankTransfer *SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer `json:"eu_bank_transfer,omitempty"`
	// The bank transfer type that can be used for funding. Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type string `json:"type"`
}

// This sub-hash contains details about the Bank transfer payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalance struct {
	BankTransfer *SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer `json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType `json:"funding_type"`
}

// This sub-hash contains details about the Indonesia bank transfer payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsIDBankTransfer struct{}

// This sub-hash contains details about the Konbini payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsKonbini struct{}
type SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptions struct {
	// The maximum amount that can be collected in a single invoice. If you don't specify a maximum, then there is no limit.
	Amount int64 `json:"amount"`
	// Only `maximum` is supported.
	AmountType SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType `json:"amount_type"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose `json:"purpose"`
}

// This sub-hash contains details about the PayTo payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsPayto struct {
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsPaytoMandateOptions `json:"mandate_options,omitempty"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptions struct {
	// Amount to be charged for future payments.
	Amount int64 `json:"amount"`
	// Determines if the amount includes the IOF tax.
	AmountIncludesIof SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsAmountIncludesIof `json:"amount_includes_iof"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`.
	EndDate string `json:"end_date"`
	// Schedule at which the future payments will be charged.
	PaymentSchedule SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptionsPaymentSchedule `json:"payment_schedule"`
}

// This sub-hash contains details about the Pix payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsPix struct {
	// Timing configuration for collecting funds from the customer's account.
	DebitBehavior string `json:"debit_behavior,omitempty"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds int64                                                             `json:"expires_after_seconds,omitempty"`
	MandateOptions      *SubscriptionPaymentSettingsPaymentMethodOptionsPixMandateOptions `json:"mandate_options,omitempty"`
}

// This sub-hash contains details about the SEPA Direct Debit payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsSEPADebit struct {
	// Controls when the funds will be captured from the customer's account.
	DebitBehavior string `json:"debit_behavior,omitempty"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptions struct {
	// Amount to be charged for future payments.
	Amount int64 `json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType `json:"amount_type"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description string `json:"description"`
	// End date of the mandate or subscription.
	EndDate int64 `json:"end_date"`
}

// This sub-hash contains details about the UPI payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsUpi struct {
	// Controls when the funds will be captured from the customer's account. Defaults to `not_specified`. Omitting this parameter on an update preserves the saved value; passing `not_specified` clears it. Early collection is best effort and doesn't guarantee an exact debit date.
	DebitBehavior  string                                                            `json:"debit_behavior,omitempty"`
	MandateOptions *SubscriptionPaymentSettingsPaymentMethodOptionsUpiMandateOptions `json:"mandate_options,omitempty"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters struct {
	// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory `json:"account_subcategories,omitempty"`
	// The institution to use to filter for possible accounts to link.
	Institution string `json:"institution,omitempty"`
}
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnections struct {
	Filters *SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters `json:"filters,omitempty"`
	// The list of permissions to request. The `payment_method` permission must be included.
	Permissions []SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission `json:"permissions,omitempty"`
	// Data features requested to be retrieved upon account creation.
	Prefetch []SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch `json:"prefetch"`
}

// This sub-hash contains details about the ACH direct debit payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccount struct {
	FinancialConnections *SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnections `json:"financial_connections,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod `json:"verification_method,omitempty"`
}

// This sub-hash contains details about the WeChat Pay payment method options to pass to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPay struct {
	// The app ID registered with WeChat Pay. Only required when client is `ios` or `android`.
	AppID string `json:"app_id,omitempty"`
	// The client type that the end customer will pay from.
	Client SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPayClient `json:"client,omitempty"`
}

// Payment-method-specific configuration to provide to invoices created by the subscription.
type SubscriptionPaymentSettingsPaymentMethodOptions struct {
	// This sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to invoices created by the subscription.
	ACSSDebit *SubscriptionPaymentSettingsPaymentMethodOptionsACSSDebit `json:"acss_debit"`
	// This sub-hash contains details about the Bacs Direct Debit payment method options to pass to invoices created by the subscription.
	BACSDebit *SubscriptionPaymentSettingsPaymentMethodOptionsBACSDebit `json:"bacs_debit,omitempty"`
	// This sub-hash contains details about the Bancontact payment method options to pass to invoices created by the subscription.
	Bancontact *SubscriptionPaymentSettingsPaymentMethodOptionsBancontact `json:"bancontact"`
	// This sub-hash contains details about the Billie payment method options to pass to invoices created by the subscription.
	Billie *SubscriptionPaymentSettingsPaymentMethodOptionsBillie `json:"billie,omitempty"`
	// This sub-hash contains details about the Bizum payment method options to pass to invoices created by the subscription.
	Bizum *SubscriptionPaymentSettingsPaymentMethodOptionsBizum `json:"bizum,omitempty"`
	// This sub-hash contains details about the Blik payment method options to pass to invoices created by the subscription.
	BLIK *SubscriptionPaymentSettingsPaymentMethodOptionsBLIK `json:"blik,omitempty"`
	// This sub-hash contains details about the Card payment method options to pass to invoices created by the subscription.
	Card *SubscriptionPaymentSettingsPaymentMethodOptionsCard `json:"card"`
	// This sub-hash contains details about the Check Scan payment method options to pass to invoices created by the subscription.
	CheckScan *SubscriptionPaymentSettingsPaymentMethodOptionsCheckScan `json:"check_scan,omitempty"`
	// This sub-hash contains details about the Bank transfer payment method options to pass to invoices created by the subscription.
	CustomerBalance *SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalance `json:"customer_balance"`
	// This sub-hash contains details about the Indonesia bank transfer payment method options to pass to invoices created by the subscription.
	IDBankTransfer *SubscriptionPaymentSettingsPaymentMethodOptionsIDBankTransfer `json:"id_bank_transfer,omitempty"`
	// This sub-hash contains details about the Konbini payment method options to pass to invoices created by the subscription.
	Konbini *SubscriptionPaymentSettingsPaymentMethodOptionsKonbini `json:"konbini"`
	// This sub-hash contains details about the PayTo payment method options to pass to invoices created by the subscription.
	Payto *SubscriptionPaymentSettingsPaymentMethodOptionsPayto `json:"payto"`
	// This sub-hash contains details about the Pix payment method options to pass to invoices created by the subscription.
	Pix *SubscriptionPaymentSettingsPaymentMethodOptionsPix `json:"pix"`
	// This sub-hash contains details about the SEPA Direct Debit payment method options to pass to invoices created by the subscription.
	SEPADebit *SubscriptionPaymentSettingsPaymentMethodOptionsSEPADebit `json:"sepa_debit"`
	// This sub-hash contains details about the UPI payment method options to pass to invoices created by the subscription.
	Upi *SubscriptionPaymentSettingsPaymentMethodOptionsUpi `json:"upi"`
	// This sub-hash contains details about the ACH direct debit payment method options to pass to invoices created by the subscription.
	USBankAccount *SubscriptionPaymentSettingsPaymentMethodOptionsUSBankAccount `json:"us_bank_account"`
	// This sub-hash contains details about the WeChat Pay payment method options to pass to invoices created by the subscription.
	WeChatPay *SubscriptionPaymentSettingsPaymentMethodOptionsWeChatPay `json:"wechat_pay,omitempty"`
}

// Payment settings passed on to invoices created by the subscription.
type SubscriptionPaymentSettings struct {
	// The ID of the mandate for the subscription's default payment method.
	Mandate string `json:"mandate,omitempty"`
	// Payment-method-specific configuration to provide to invoices created by the subscription.
	PaymentMethodOptions *SubscriptionPaymentSettingsPaymentMethodOptions `json:"payment_method_options"`
	// The list of payment method types to provide to every invoice created by the subscription. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice).
	PaymentMethodTypes []SubscriptionPaymentSettingsPaymentMethodType `json:"payment_method_types"`
	// Configure whether Stripe updates `subscription.default_payment_method` when payment succeeds. Defaults to `off`.
	SaveDefaultPaymentMethod SubscriptionPaymentSettingsSaveDefaultPaymentMethod `json:"save_default_payment_method"`
}

// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api/invoices/create) for the given subscription at the specified interval.
type SubscriptionPendingInvoiceItemInterval struct {
	// Specifies invoicing frequency. Either `day`, `week`, `month` or `year`.
	Interval SubscriptionPendingInvoiceItemIntervalInterval `json:"interval"`
	// The number of intervals between invoices. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks).
	IntervalCount int64 `json:"interval_count"`
}
type SubscriptionPendingUpdatePresentmentDetails struct {
	// Currency used for customer payments.
	PresentmentCurrency Currency `json:"presentment_currency"`
}

// If specified, [pending updates](https://docs.stripe.com/billing/subscriptions/pending-updates) that will be applied to the subscription once the `latest_invoice` has been paid.
type SubscriptionPendingUpdate struct {
	// If the update is applied, determines the date of the first full invoice, and, for plans with `month` or `year` intervals, the day of the month for subsequent invoices. The timestamp is in UTC format.
	BillingCycleAnchor int64 `json:"billing_cycle_anchor"`
	// Indicates whether this subscription should cancel at the end of the current period if the update is applied.
	CancelAtPeriodEnd bool `json:"cancel_at_period_end"`
	// The pending subscription-level discount that will be applied when the pending update is applied.
	Discount *Discount `json:"discount"`
	// The discounts that will be applied to the subscription when the pending update is applied. Use `expand[]=discounts` to expand each discount.
	Discounts []*Discount `json:"discounts"`
	// The point after which the changes reflected by this update will be discarded and no longer applied.
	ExpiresAt int64 `json:"expires_at"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// The number of iterations of prebilling to apply.
	PrebillingIterations int64                                        `json:"prebilling_iterations,omitempty"`
	PresentmentDetails   *SubscriptionPendingUpdatePresentmentDetails `json:"presentment_details,omitempty"`
	// List of subscription items, each with an attached plan, that will be set if the update is applied.
	SubscriptionItems []*SubscriptionItem `json:"subscription_items"`
	// Unix timestamp representing the end of the trial period the customer will get before being charged for the first time, if the update is applied.
	TrialEnd int64 `json:"trial_end"`
	// Indicates whether the subscription inherits a plan's `trial_period_days` or the trial period of a price specified in `items[].price`. Setting `trial_end` per subscription is preferred, and this defaults to `false`. Setting this flag to `true` together with `trial_end` is not allowed. See [Using trial periods on subscriptions](https://docs.stripe.com/billing/subscriptions/trials/free-trials) to learn more.
	TrialFromPlan bool `json:"trial_from_plan"`
}

// Time period and invoice for a Subscription billed in advance.
type SubscriptionPrebilling struct {
	// ID of the prebilling invoice.
	Invoice *Invoice `json:"invoice"`
	// The end of the last period for which the invoice pre-bills.
	PeriodEnd int64 `json:"period_end"`
	// The start of the first period for which the invoice pre-bills.
	PeriodStart int64 `json:"period_start"`
	// Whether to cancel or preserve `prebilling` if the subscription is updated during the prebilled period.
	UpdateBehavior SubscriptionPrebillingUpdateBehavior `json:"update_behavior,omitempty"`
}
type SubscriptionPresentmentDetails struct {
	// Currency used for customer payments.
	PresentmentCurrency Currency `json:"presentment_currency"`
}

// Information on the `type=subscription` pause.
type SubscriptionStatusDetailsPausedSubscription struct {
	// The reason that the subscription was paused.
	Type SubscriptionStatusDetailsPausedSubscriptionType `json:"type"`
}

// Indicates when and why the subscription transitioned to the paused status.
type SubscriptionStatusDetailsPaused struct {
	// Information on the `type=subscription` pause.
	Subscription *SubscriptionStatusDetailsPausedSubscription `json:"subscription"`
	// Unix timestamp in seconds of when the subscription status transitioned to `paused`.
	TransitionedAt int64 `json:"transitioned_at"`
	// The type of pause.
	Type SubscriptionStatusDetailsPausedType `json:"type"`
}

// Describes changes to the subscription's status.
type SubscriptionStatusDetails struct {
	// Indicates when and why the subscription transitioned to the paused status.
	Paused *SubscriptionStatusDetailsPaused `json:"paused"`
}

// The account (if any) the subscription's payments will be attributed to for tax reporting, and where funds from each payment will be transferred to for each of the subscription's invoices.
type SubscriptionTransferData struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination.
	AmountPercent float64 `json:"amount_percent"`
	// The account where funds from the payment will be transferred to upon payment success.
	Destination *Account `json:"destination"`
}

// Defines how a subscription behaves when a trial ends.
type SubscriptionTrialSettingsEndBehavior struct {
	// Indicates how the subscription's billing cycle anchor is reset when a trial ends. If not set, the default is `now`.
	BillingCycleAnchor SubscriptionTrialSettingsEndBehaviorBillingCycleAnchor `json:"billing_cycle_anchor"`
	// Indicates how the subscription should change when the trial ends if the user did not provide a payment method.
	MissingPaymentMethod SubscriptionTrialSettingsEndBehaviorMissingPaymentMethod `json:"missing_payment_method"`
}

// Settings related to subscription trials.
type SubscriptionTrialSettings struct {
	// Defines how a subscription behaves when a trial ends.
	EndBehavior *SubscriptionTrialSettingsEndBehavior `json:"end_behavior"`
}

// Subscriptions allow you to charge a customer on a recurring basis.
//
// Related guide: [Creating subscriptions](https://docs.stripe.com/billing/subscriptions/creating)
type Subscription struct {
	APIResource
	// ID of the Connect Application that created the subscription.
	Application *Application `json:"application"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account.
	ApplicationFeePercent float64                   `json:"application_fee_percent"`
	AutomaticTax          *SubscriptionAutomaticTax `json:"automatic_tax"`
	// The reference point that aligns future [billing cycle](https://docs.stripe.com/subscriptions/billing-cycle) dates. It sets the day of week for `week` intervals, the day of month for `month` and `year` intervals, and the month of year for `year` intervals. The timestamp is in UTC format.
	BillingCycleAnchor int64 `json:"billing_cycle_anchor"`
	// The fixed values used to calculate the `billing_cycle_anchor`.
	BillingCycleAnchorConfig *SubscriptionBillingCycleAnchorConfig `json:"billing_cycle_anchor_config"`
	// The Billing Group which controls the timing of recurring invoice generation for this subscription.If unset, the subscription will bill according to its own configured schedule and create its own invoices.If set, this subscription will be billed by the cadence instead, potentially sharing invoices with the other subscriptions linked to that Cadence.
	BillingGroup string `json:"billing_group,omitempty"`
	// The billing mode of the subscription.
	BillingMode *SubscriptionBillingMode `json:"billing_mode"`
	// Billing schedules for this subscription.
	BillingSchedules []*SubscriptionBillingSchedule `json:"billing_schedules"`
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period
	BillingThresholds *SubscriptionBillingThresholds `json:"billing_thresholds"`
	// A date in the future at which the subscription will automatically get canceled
	CancelAt int64 `json:"cancel_at"`
	// Whether this subscription will (if `status=active`) or did (if `status=canceled`) cancel at the end of the current billing period.
	CancelAtPeriodEnd bool `json:"cancel_at_period_end"`
	// If the subscription has been canceled, the date of that cancellation. If the subscription was canceled with `cancel_at_period_end`, `canceled_at` will reflect the time of the most recent update request, not the end of the subscription period when the subscription is automatically moved to a canceled state.
	CanceledAt int64 `json:"canceled_at"`
	// Details about why this subscription was cancelled
	CancellationDetails *SubscriptionCancellationDetails `json:"cancellation_details"`
	// Details about collection issues that require attention on this subscription.
	CollectionDetails *SubscriptionCollectionDetails `json:"collection_details,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this subscription at the end of the cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`.
	CollectionMethod SubscriptionCollectionMethod `json:"collection_method"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// ID of the customer who owns the subscription.
	Customer *Customer `json:"customer"`
	// ID of the account representing the customer who owns the subscription.
	CustomerAccount string `json:"customer_account"`
	// Number of days a customer has to pay invoices generated by this subscription. This value will be `null` for subscriptions where `collection_method=charge_automatically`.
	DaysUntilDue int64 `json:"days_until_due"`
	// ID of the default payment method for the subscription. It must belong to the customer associated with the subscription. This takes precedence over `default_source`. If neither are set, invoices will use the customer's [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/object#customer_object-invoice_settings-default_payment_method) or [default_source](https://docs.stripe.com/api/customers/object#customer_object-default_source).
	DefaultPaymentMethod *PaymentMethod `json:"default_payment_method"`
	// ID of the default payment source for the subscription. It must belong to the customer associated with the subscription and be in a chargeable state. If `default_payment_method` is also set, `default_payment_method` will take precedence. If neither are set, invoices will use the customer's [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/object#customer_object-invoice_settings-default_payment_method) or [default_source](https://docs.stripe.com/api/customers/object#customer_object-default_source).
	DefaultSource *PaymentSource `json:"default_source"`
	// The tax rates that will apply to any subscription item that does not have `tax_rates` set. Invoices created will have their `default_tax_rates` populated from the subscription.
	DefaultTaxRates []*TaxRate `json:"default_tax_rates,omitempty"`
	// The subscription's description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description string `json:"description"`
	// The discounts applied to the subscription. Subscription item discounts are applied before subscription discounts. Use `expand[]=discounts` to expand each discount.
	Discounts []*Discount `json:"discounts"`
	// If the subscription has ended, the date the subscription ended.
	EndedAt int64 `json:"ended_at"`
	// Unique identifier for the object.
	ID              string                       `json:"id"`
	InvoiceSettings *SubscriptionInvoiceSettings `json:"invoice_settings"`
	// List of subscription items, each with an attached price.
	Items *SubscriptionItemList `json:"items"`
	// Details of the most recent price migration that failed for the subscription.
	LastPriceMigrationError *SubscriptionLastPriceMigrationError `json:"last_price_migration_error,omitempty"`
	// The most recent invoice this subscription has generated over its lifecycle (for example, when it cycles or is updated).
	//
	// If the latest invoice is revised using invoice revisions, then the revised invoice will be attached as the latest invoice when it is finalized.
	LatestInvoice *Invoice `json:"latest_invoice"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Settings for Managed Payments for this Subscription and resulting [Invoices](https://docs.stripe.com/api/invoices/object) and [PaymentIntents](https://docs.stripe.com/api/payment_intents/object).
	ManagedPayments *SubscriptionManagedPayments `json:"managed_payments"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// Specifies the approximate timestamp on which any pending invoice items will be billed according to the schedule provided at `pending_invoice_item_interval`.
	NextPendingInvoiceItemInvoice int64 `json:"next_pending_invoice_item_invoice"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The account (if any) the charge was made on behalf of for charges associated with this subscription. See the [Connect documentation](https://docs.stripe.com/connect/subscriptions#on-behalf-of) for details.
	OnBehalfOf *Account `json:"on_behalf_of"`
	// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
	PauseCollection *SubscriptionPauseCollection `json:"pause_collection"`
	// Payment settings passed on to invoices created by the subscription.
	PaymentSettings *SubscriptionPaymentSettings `json:"payment_settings"`
	// Specifies an interval for how often to bill for any pending invoice items. It is analogous to calling [Create an invoice](https://docs.stripe.com/api/invoices/create) for the given subscription at the specified interval.
	PendingInvoiceItemInterval *SubscriptionPendingInvoiceItemInterval `json:"pending_invoice_item_interval"`
	// You can use this [SetupIntent](https://docs.stripe.com/api/setup_intents) to collect user authentication when creating a subscription without immediate payment or updating a subscription's payment method, allowing you to optimize for off-session payments. Learn more in the [SCA Migration Guide](https://docs.stripe.com/billing/migration/strong-customer-authentication#scenario-2).
	PendingSetupIntent *SetupIntent `json:"pending_setup_intent"`
	// If specified, [pending updates](https://docs.stripe.com/billing/subscriptions/pending-updates) that will be applied to the subscription once the `latest_invoice` has been paid.
	PendingUpdate *SubscriptionPendingUpdate `json:"pending_update"`
	// Time period and invoice for a Subscription billed in advance.
	Prebilling         *SubscriptionPrebilling         `json:"prebilling,omitempty"`
	PresentmentDetails *SubscriptionPresentmentDetails `json:"presentment_details,omitempty"`
	// The schedule attached to the subscription
	Schedule *SubscriptionSchedule `json:"schedule"`
	// Date when the subscription was first created. The date might differ from the `created` date due to backdating.
	StartDate int64 `json:"start_date"`
	// Possible values are `incomplete`, `incomplete_expired`, `trialing`, `active`, `past_due`, `canceled`, `unpaid`, or `paused`.
	//
	// For `collection_method=charge_automatically` a subscription moves into `incomplete` if the initial payment attempt fails. A subscription in this status can only have metadata and default_source updated. Once the first invoice is paid, the subscription moves into an `active` status. If the first invoice is not paid within 23 hours, the subscription transitions to `incomplete_expired`. This is a terminal status, the open invoice will be voided and no further invoices will be generated.
	//
	// A subscription that is currently in a trial period is `trialing` and moves to `active` when the trial period is over.
	//
	// A subscription can enter a `paused` status in several ways, including [when a trial ends without a payment method](https://docs.stripe.com/billing/subscriptions/trials/free-trials#create-free-trials-without-payment) or when you pause it using the [pause endpoint](https://docs.stripe.com/api/subscriptions/pause). A `paused` subscription doesn't advance to a new billing period or generate invoices until it resumes. The `paused` status is different from [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment), which still generates invoices and leaves the subscription's status unchanged.
	//
	// If subscription `collection_method=charge_automatically`, it becomes `past_due` when payment is required but cannot be paid (due to failed payment or awaiting additional user actions). Once Stripe has exhausted all payment retry attempts, the subscription will become `canceled` or `unpaid` (depending on your subscriptions settings).
	//
	// If subscription `collection_method=send_invoice` it becomes `past_due` when its invoice is not paid by the due date, and `canceled` or `unpaid` if it is still not paid by an additional deadline after that. Note that when a subscription has a status of `unpaid`, no subsequent invoices will be attempted (invoices will be created, but then immediately automatically closed). After receiving updated payment information from a customer, you may choose to reopen and pay their closed invoices.
	Status SubscriptionStatus `json:"status"`
	// Describes changes to the subscription's status.
	StatusDetails *SubscriptionStatusDetails `json:"status_details,omitempty"`
	// ID of the test clock this subscription belongs to.
	TestClock *TestHelpersTestClock `json:"test_clock"`
	// The account (if any) the subscription's payments will be attributed to for tax reporting, and where funds from each payment will be transferred to for each of the subscription's invoices.
	TransferData *SubscriptionTransferData `json:"transfer_data"`
	// If the subscription has a trial, the end of that trial.
	TrialEnd int64 `json:"trial_end"`
	// Settings related to subscription trials.
	TrialSettings *SubscriptionTrialSettings `json:"trial_settings"`
	// If the subscription has a trial, the beginning of that trial.
	TrialStart int64 `json:"trial_start"`
}

// SubscriptionList is a list of Subscriptions as retrieved from a list endpoint.
type SubscriptionList struct {
	APIResource
	ListMeta
	Data []*Subscription `json:"data"`
}

// SubscriptionSearchResult is a list of Subscription search results as retrieved from a search endpoint.
type SubscriptionSearchResult struct {
	APIResource
	SearchMeta
	Data []*Subscription `json:"data"`
}

// UnmarshalJSON handles deserialization of a Subscription.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (s *Subscription) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		s.ID = id
		return nil
	}

	type subscription Subscription
	var v subscription
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*s = Subscription(v)
	return nil
}
