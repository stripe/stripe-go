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

// The status of the payment, one of `open`, `paid`, or `past_due`
type InvoiceAmountsDueStatus string

// List of values that InvoiceAmountsDueStatus can take
const (
	InvoiceAmountsDueStatusOpen    InvoiceAmountsDueStatus = "open"
	InvoiceAmountsDueStatusPaid    InvoiceAmountsDueStatus = "paid"
	InvoiceAmountsDueStatusPastDue InvoiceAmountsDueStatus = "past_due"
)

// If Stripe disabled automatic tax, this enum describes why.
type InvoiceAutomaticTaxDisabledReason string

// List of values that InvoiceAutomaticTaxDisabledReason can take
const (
	InvoiceAutomaticTaxDisabledReasonFinalizationRequiresLocationInputs InvoiceAutomaticTaxDisabledReason = "finalization_requires_location_inputs"
	InvoiceAutomaticTaxDisabledReasonFinalizationSystemError            InvoiceAutomaticTaxDisabledReason = "finalization_system_error"
)

// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
type InvoiceAutomaticTaxEnablementDetailsSource string

// List of values that InvoiceAutomaticTaxEnablementDetailsSource can take
const (
	InvoiceAutomaticTaxEnablementDetailsSourceExplicit                    InvoiceAutomaticTaxEnablementDetailsSource = "explicit"
	InvoiceAutomaticTaxEnablementDetailsSourceManagedPayments             InvoiceAutomaticTaxEnablementDetailsSource = "managed_payments"
	InvoiceAutomaticTaxEnablementDetailsSourceTaxIntegrationConfiguration InvoiceAutomaticTaxEnablementDetailsSource = "tax_integration_configuration"
)

// Type of the account referenced.
type InvoiceAutomaticTaxLiabilityType string

// List of values that InvoiceAutomaticTaxLiabilityType can take
const (
	InvoiceAutomaticTaxLiabilityTypeAccount     InvoiceAutomaticTaxLiabilityType = "account"
	InvoiceAutomaticTaxLiabilityTypeApplication InvoiceAutomaticTaxLiabilityType = "application"
	InvoiceAutomaticTaxLiabilityTypeSelf        InvoiceAutomaticTaxLiabilityType = "self"
)

// The status of the most recent automated tax calculation for this invoice.
type InvoiceAutomaticTaxStatus string

// List of values that InvoiceAutomaticTaxStatus can take
const (
	InvoiceAutomaticTaxStatusComplete               InvoiceAutomaticTaxStatus = "complete"
	InvoiceAutomaticTaxStatusFailed                 InvoiceAutomaticTaxStatus = "failed"
	InvoiceAutomaticTaxStatusRequiresLocationInputs InvoiceAutomaticTaxStatus = "requires_location_inputs"
)

// Indicates the reason why the invoice was created.
//
// * `manual`: Unrelated to a subscription, for example, created via the invoice editor.
// * `subscription`: No longer in use. Applies to subscriptions from before May 2018 where no distinction was made between updates, cycles, and thresholds.
// * `subscription_create`: A new subscription was created.
// * `subscription_cycle`: A subscription advanced into a new period.
// * `subscription_threshold`: A subscription reached a billing threshold.
// * `subscription_update`: A subscription was updated.
// * `upcoming`: Reserved for upcoming invoices created through the Create Preview Invoice API or when an `invoice.upcoming` event is generated for an upcoming invoice on a subscription.
type InvoiceBillingReason string

// List of values that InvoiceBillingReason can take
const (
	InvoiceBillingReasonAutomaticPendingInvoiceItemInvoice InvoiceBillingReason = "automatic_pending_invoice_item_invoice"
	InvoiceBillingReasonManual                             InvoiceBillingReason = "manual"
	InvoiceBillingReasonQuoteAccept                        InvoiceBillingReason = "quote_accept"
	InvoiceBillingReasonSubscription                       InvoiceBillingReason = "subscription"
	InvoiceBillingReasonSubscriptionCreate                 InvoiceBillingReason = "subscription_create"
	InvoiceBillingReasonSubscriptionCycle                  InvoiceBillingReason = "subscription_cycle"
	InvoiceBillingReasonSubscriptionThreshold              InvoiceBillingReason = "subscription_threshold"
	InvoiceBillingReasonSubscriptionUpdate                 InvoiceBillingReason = "subscription_update"
	InvoiceBillingReasonUpcoming                           InvoiceBillingReason = "upcoming"
)

// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this invoice using the default source attached to the customer. When sending an invoice, Stripe will email this invoice to the customer with payment instructions.
type InvoiceCollectionMethod string

// List of values that InvoiceCollectionMethod can take
const (
	InvoiceCollectionMethodChargeAutomatically InvoiceCollectionMethod = "charge_automatically"
	InvoiceCollectionMethodSendInvoice         InvoiceCollectionMethod = "send_invoice"
)

// Type of the account referenced.
type InvoiceIssuerType string

// List of values that InvoiceIssuerType can take
const (
	InvoiceIssuerTypeAccount     InvoiceIssuerType = "account"
	InvoiceIssuerTypeApplication InvoiceIssuerType = "application"
	InvoiceIssuerTypeSelf        InvoiceIssuerType = "self"
)

// The reason the contract generated this invoice.
type InvoiceParentContractDetailsBillingReason string

// List of values that InvoiceParentContractDetailsBillingReason can take
const (
	InvoiceParentContractDetailsBillingReasonActivate InvoiceParentContractDetailsBillingReason = "activate"
	InvoiceParentContractDetailsBillingReasonCancel   InvoiceParentContractDetailsBillingReason = "cancel"
	InvoiceParentContractDetailsBillingReasonCycle    InvoiceParentContractDetailsBillingReason = "cycle"
	InvoiceParentContractDetailsBillingReasonUpdate   InvoiceParentContractDetailsBillingReason = "update"
)

// The payment collection behavior for this subscription while paused.
type InvoiceParentSubscriptionDetailsPauseCollectionBehavior string

// List of values that InvoiceParentSubscriptionDetailsPauseCollectionBehavior can take
const (
	InvoiceParentSubscriptionDetailsPauseCollectionBehaviorKeepAsDraft       InvoiceParentSubscriptionDetailsPauseCollectionBehavior = "keep_as_draft"
	InvoiceParentSubscriptionDetailsPauseCollectionBehaviorMarkUncollectible InvoiceParentSubscriptionDetailsPauseCollectionBehavior = "mark_uncollectible"
	InvoiceParentSubscriptionDetailsPauseCollectionBehaviorVoid              InvoiceParentSubscriptionDetailsPauseCollectionBehavior = "void"
)

// The type of parent that generated this invoice
type InvoiceParentType string

// List of values that InvoiceParentType can take
const (
	InvoiceParentTypeBillingGroupDetails InvoiceParentType = "billing_group_details"
	InvoiceParentTypeContractDetails     InvoiceParentType = "contract_details"
	InvoiceParentTypeQuoteDetails        InvoiceParentType = "quote_details"
	InvoiceParentTypeScheduleDetails     InvoiceParentType = "schedule_details"
	InvoiceParentTypeSubscriptionDetails InvoiceParentType = "subscription_details"
)

// Transaction type of the mandate.
type InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypeBusiness InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "business"
	InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypePersonal InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "personal"
)

// Bank account verification method. The default value is `automatic`.
type InvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodAutomatic     InvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "automatic"
	InvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodInstant       InvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "instant"
	InvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodMicrodeposits InvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "microdeposits"
)

type InvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethodAutomatic             InvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod = "automatic"
	InvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethodInstant               InvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod = "instant"
	InvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethodPayerNameVerification InvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod = "payer_name_verification"
)

// Type of registration the company or entity holds in their registered country.
type InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeChEin       InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "ch_ein"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeDEHrb       InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "de_hrb"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeDkCvr       InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "dk_cvr"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeESCIF       InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "es_cif"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeFITunnus    InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "fi_tunnus"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeFRSiren     InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "fr_siren"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeFRSiret     InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "fr_siret"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeITRea       InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "it_rea"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeNLKvk       InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "nl_kvk"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeNoOrgNumber InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "no_org_number"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeNoPno       InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "no_pno"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeSeOrgNumber InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "se_org_number"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeSePno       InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "se_pno"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeUkCrn       InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "uk_crn"
)

// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
type InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecureAny       InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure = "any"
	InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecureAutomatic InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure = "automatic"
	InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecureChallenge InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure = "challenge"
)

// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
type InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingTypeBankTransfer InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType = "bank_transfer"
)

// Only `maximum` is supported.
type InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountTypeFixed   InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType = "fixed"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountTypeMaximum InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType = "maximum"
)

// The purpose for which payments are made. Has a default value based on your merchant category code.
type InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeDependantSupport InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "dependant_support"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeGovernment       InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "government"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeLoan             InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "loan"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeMortgage         InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "mortgage"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeOther            InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "other"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposePension          InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "pension"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposePersonal         InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "personal"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeRetail           InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "retail"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeSalary           InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "salary"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeTax              InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "tax"
	InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeUtility          InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "utility"
)

// Determines if the amount includes the IOF tax.
type InvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIofAlways InvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof = "always"
	InvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIofNever  InvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof = "never"
)

// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
type InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountTypeFixed   InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType = "fixed"
	InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountTypeMaximum InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType = "maximum"
)

// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategoryChecking InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "checking"
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategorySavings  InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "savings"
)

// The list of permissions to request. The `payment_method` permission must be included.
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionBalances      InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "balances"
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionOwnership     InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "ownership"
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionPaymentMethod InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "payment_method"
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionTransactions  InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "transactions"
)

// Data features requested to be retrieved upon account creation.
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchBalances         InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "balances"
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchInferredBalances InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "inferred_balances"
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchOwnership        InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "ownership"
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchTransactions     InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "transactions"
)

// Bank account verification method. The default value is `automatic`.
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethodAutomatic     InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod = "automatic"
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethodInstant       InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod = "instant"
	InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethodMicrodeposits InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod = "microdeposits"
)

// The client type that the end customer will pay from.
type InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient string

// List of values that InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient can take
const (
	InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClientAndroid   InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient = "android"
	InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClientIOS       InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient = "ios"
	InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClientMobileWeb InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient = "mobile_web"
	InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClientWeb       InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient = "web"
)

// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice).
type InvoicePaymentSettingsPaymentMethodType string

// List of values that InvoicePaymentSettingsPaymentMethodType can take
const (
	InvoicePaymentSettingsPaymentMethodTypeACHCreditTransfer  InvoicePaymentSettingsPaymentMethodType = "ach_credit_transfer"
	InvoicePaymentSettingsPaymentMethodTypeACHDebit           InvoicePaymentSettingsPaymentMethodType = "ach_debit"
	InvoicePaymentSettingsPaymentMethodTypeACSSDebit          InvoicePaymentSettingsPaymentMethodType = "acss_debit"
	InvoicePaymentSettingsPaymentMethodTypeAffirm             InvoicePaymentSettingsPaymentMethodType = "affirm"
	InvoicePaymentSettingsPaymentMethodTypeAlipay             InvoicePaymentSettingsPaymentMethodType = "alipay"
	InvoicePaymentSettingsPaymentMethodTypeAmazonPay          InvoicePaymentSettingsPaymentMethodType = "amazon_pay"
	InvoicePaymentSettingsPaymentMethodTypeAUBECSDebit        InvoicePaymentSettingsPaymentMethodType = "au_becs_debit"
	InvoicePaymentSettingsPaymentMethodTypeBACSDebit          InvoicePaymentSettingsPaymentMethodType = "bacs_debit"
	InvoicePaymentSettingsPaymentMethodTypeBancontact         InvoicePaymentSettingsPaymentMethodType = "bancontact"
	InvoicePaymentSettingsPaymentMethodTypeBillie             InvoicePaymentSettingsPaymentMethodType = "billie"
	InvoicePaymentSettingsPaymentMethodTypeBizum              InvoicePaymentSettingsPaymentMethodType = "bizum"
	InvoicePaymentSettingsPaymentMethodTypeBLIK               InvoicePaymentSettingsPaymentMethodType = "blik"
	InvoicePaymentSettingsPaymentMethodTypeBoleto             InvoicePaymentSettingsPaymentMethodType = "boleto"
	InvoicePaymentSettingsPaymentMethodTypeCard               InvoicePaymentSettingsPaymentMethodType = "card"
	InvoicePaymentSettingsPaymentMethodTypeCashApp            InvoicePaymentSettingsPaymentMethodType = "cashapp"
	InvoicePaymentSettingsPaymentMethodTypeCheckScan          InvoicePaymentSettingsPaymentMethodType = "check_scan"
	InvoicePaymentSettingsPaymentMethodTypeCrypto             InvoicePaymentSettingsPaymentMethodType = "crypto"
	InvoicePaymentSettingsPaymentMethodTypeCustom             InvoicePaymentSettingsPaymentMethodType = "custom"
	InvoicePaymentSettingsPaymentMethodTypeCustomerBalance    InvoicePaymentSettingsPaymentMethodType = "customer_balance"
	InvoicePaymentSettingsPaymentMethodTypeEPS                InvoicePaymentSettingsPaymentMethodType = "eps"
	InvoicePaymentSettingsPaymentMethodTypeFPX                InvoicePaymentSettingsPaymentMethodType = "fpx"
	InvoicePaymentSettingsPaymentMethodTypeGiropay            InvoicePaymentSettingsPaymentMethodType = "giropay"
	InvoicePaymentSettingsPaymentMethodTypeGrabpay            InvoicePaymentSettingsPaymentMethodType = "grabpay"
	InvoicePaymentSettingsPaymentMethodTypeIDBankTransfer     InvoicePaymentSettingsPaymentMethodType = "id_bank_transfer"
	InvoicePaymentSettingsPaymentMethodTypeIDEAL              InvoicePaymentSettingsPaymentMethodType = "ideal"
	InvoicePaymentSettingsPaymentMethodTypeJPCreditTransfer   InvoicePaymentSettingsPaymentMethodType = "jp_credit_transfer"
	InvoicePaymentSettingsPaymentMethodTypeKakaoPay           InvoicePaymentSettingsPaymentMethodType = "kakao_pay"
	InvoicePaymentSettingsPaymentMethodTypeKlarna             InvoicePaymentSettingsPaymentMethodType = "klarna"
	InvoicePaymentSettingsPaymentMethodTypeKonbini            InvoicePaymentSettingsPaymentMethodType = "konbini"
	InvoicePaymentSettingsPaymentMethodTypeKrCard             InvoicePaymentSettingsPaymentMethodType = "kr_card"
	InvoicePaymentSettingsPaymentMethodTypeLink               InvoicePaymentSettingsPaymentMethodType = "link"
	InvoicePaymentSettingsPaymentMethodTypeMbWay              InvoicePaymentSettingsPaymentMethodType = "mb_way"
	InvoicePaymentSettingsPaymentMethodTypeMomo               InvoicePaymentSettingsPaymentMethodType = "momo"
	InvoicePaymentSettingsPaymentMethodTypeMultibanco         InvoicePaymentSettingsPaymentMethodType = "multibanco"
	InvoicePaymentSettingsPaymentMethodTypeNaverPay           InvoicePaymentSettingsPaymentMethodType = "naver_pay"
	InvoicePaymentSettingsPaymentMethodTypeNzBankAccount      InvoicePaymentSettingsPaymentMethodType = "nz_bank_account"
	InvoicePaymentSettingsPaymentMethodTypeP24                InvoicePaymentSettingsPaymentMethodType = "p24"
	InvoicePaymentSettingsPaymentMethodTypePayByBank          InvoicePaymentSettingsPaymentMethodType = "pay_by_bank"
	InvoicePaymentSettingsPaymentMethodTypePayco              InvoicePaymentSettingsPaymentMethodType = "payco"
	InvoicePaymentSettingsPaymentMethodTypePayNow             InvoicePaymentSettingsPaymentMethodType = "paynow"
	InvoicePaymentSettingsPaymentMethodTypePaypal             InvoicePaymentSettingsPaymentMethodType = "paypal"
	InvoicePaymentSettingsPaymentMethodTypePaypay             InvoicePaymentSettingsPaymentMethodType = "paypay"
	InvoicePaymentSettingsPaymentMethodTypePayto              InvoicePaymentSettingsPaymentMethodType = "payto"
	InvoicePaymentSettingsPaymentMethodTypePix                InvoicePaymentSettingsPaymentMethodType = "pix"
	InvoicePaymentSettingsPaymentMethodTypePromptPay          InvoicePaymentSettingsPaymentMethodType = "promptpay"
	InvoicePaymentSettingsPaymentMethodTypeRevolutPay         InvoicePaymentSettingsPaymentMethodType = "revolut_pay"
	InvoicePaymentSettingsPaymentMethodTypeSatispay           InvoicePaymentSettingsPaymentMethodType = "satispay"
	InvoicePaymentSettingsPaymentMethodTypeSEPACreditTransfer InvoicePaymentSettingsPaymentMethodType = "sepa_credit_transfer"
	InvoicePaymentSettingsPaymentMethodTypeSEPADebit          InvoicePaymentSettingsPaymentMethodType = "sepa_debit"
	InvoicePaymentSettingsPaymentMethodTypeSequra             InvoicePaymentSettingsPaymentMethodType = "sequra"
	InvoicePaymentSettingsPaymentMethodTypeSofort             InvoicePaymentSettingsPaymentMethodType = "sofort"
	InvoicePaymentSettingsPaymentMethodTypeStripeBalance      InvoicePaymentSettingsPaymentMethodType = "stripe_balance"
	InvoicePaymentSettingsPaymentMethodTypeSwish              InvoicePaymentSettingsPaymentMethodType = "swish"
	InvoicePaymentSettingsPaymentMethodTypeTossPay            InvoicePaymentSettingsPaymentMethodType = "toss_pay"
	InvoicePaymentSettingsPaymentMethodTypeTouchNGo           InvoicePaymentSettingsPaymentMethodType = "touch_n_go"
	InvoicePaymentSettingsPaymentMethodTypeTruemoney          InvoicePaymentSettingsPaymentMethodType = "truemoney"
	InvoicePaymentSettingsPaymentMethodTypeTWINT              InvoicePaymentSettingsPaymentMethodType = "twint"
	InvoicePaymentSettingsPaymentMethodTypeUpi                InvoicePaymentSettingsPaymentMethodType = "upi"
	InvoicePaymentSettingsPaymentMethodTypeUSBankAccount      InvoicePaymentSettingsPaymentMethodType = "us_bank_account"
	InvoicePaymentSettingsPaymentMethodTypeVipps              InvoicePaymentSettingsPaymentMethodType = "vipps"
	InvoicePaymentSettingsPaymentMethodTypeWeChatPay          InvoicePaymentSettingsPaymentMethodType = "wechat_pay"
)

// Page size of invoice pdf. Options include a4, letter, and auto. If set to auto, page size will be switched to a4 or letter based on customer locale.
type InvoiceRenderingPDFPageSize string

// List of values that InvoiceRenderingPDFPageSize can take
const (
	InvoiceRenderingPDFPageSizeA4     InvoiceRenderingPDFPageSize = "a4"
	InvoiceRenderingPDFPageSizeAuto   InvoiceRenderingPDFPageSize = "auto"
	InvoiceRenderingPDFPageSizeLetter InvoiceRenderingPDFPageSize = "letter"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type InvoiceShippingCostTaxTaxabilityReason string

// List of values that InvoiceShippingCostTaxTaxabilityReason can take
const (
	InvoiceShippingCostTaxTaxabilityReasonCustomerExempt       InvoiceShippingCostTaxTaxabilityReason = "customer_exempt"
	InvoiceShippingCostTaxTaxabilityReasonNotCollecting        InvoiceShippingCostTaxTaxabilityReason = "not_collecting"
	InvoiceShippingCostTaxTaxabilityReasonNotSubjectToTax      InvoiceShippingCostTaxTaxabilityReason = "not_subject_to_tax"
	InvoiceShippingCostTaxTaxabilityReasonNotSupported         InvoiceShippingCostTaxTaxabilityReason = "not_supported"
	InvoiceShippingCostTaxTaxabilityReasonPortionProductExempt InvoiceShippingCostTaxTaxabilityReason = "portion_product_exempt"
	InvoiceShippingCostTaxTaxabilityReasonPortionReducedRated  InvoiceShippingCostTaxTaxabilityReason = "portion_reduced_rated"
	InvoiceShippingCostTaxTaxabilityReasonPortionStandardRated InvoiceShippingCostTaxTaxabilityReason = "portion_standard_rated"
	InvoiceShippingCostTaxTaxabilityReasonProductExempt        InvoiceShippingCostTaxTaxabilityReason = "product_exempt"
	InvoiceShippingCostTaxTaxabilityReasonProductExemptHoliday InvoiceShippingCostTaxTaxabilityReason = "product_exempt_holiday"
	InvoiceShippingCostTaxTaxabilityReasonProportionallyRated  InvoiceShippingCostTaxTaxabilityReason = "proportionally_rated"
	InvoiceShippingCostTaxTaxabilityReasonReducedRated         InvoiceShippingCostTaxTaxabilityReason = "reduced_rated"
	InvoiceShippingCostTaxTaxabilityReasonReverseCharge        InvoiceShippingCostTaxTaxabilityReason = "reverse_charge"
	InvoiceShippingCostTaxTaxabilityReasonStandardRated        InvoiceShippingCostTaxTaxabilityReason = "standard_rated"
	InvoiceShippingCostTaxTaxabilityReasonTaxableBasisReduced  InvoiceShippingCostTaxTaxabilityReason = "taxable_basis_reduced"
	InvoiceShippingCostTaxTaxabilityReasonZeroRated            InvoiceShippingCostTaxTaxabilityReason = "zero_rated"
)

// The status of the invoice, one of `draft`, `open`, `paid`, `uncollectible`, or `void`. [Learn more](https://docs.stripe.com/billing/invoices/workflow#workflow-overview)
type InvoiceStatus string

// List of values that InvoiceStatus can take
const (
	InvoiceStatusDraft         InvoiceStatus = "draft"
	InvoiceStatusOpen          InvoiceStatus = "open"
	InvoiceStatusPaid          InvoiceStatus = "paid"
	InvoiceStatusUncollectible InvoiceStatus = "uncollectible"
	InvoiceStatusVoid          InvoiceStatus = "void"
)

// The reason why the invoice is uncollectible.
type InvoiceStatusDetailsUncollectibleReason string

// List of values that InvoiceStatusDetailsUncollectibleReason can take
const (
	InvoiceStatusDetailsUncollectibleReasonMaxPaymentAttempts   InvoiceStatusDetailsUncollectibleReason = "max_payment_attempts"
	InvoiceStatusDetailsUncollectibleReasonPaymentNotReceived   InvoiceStatusDetailsUncollectibleReason = "payment_not_received"
	InvoiceStatusDetailsUncollectibleReasonSubscriptionCanceled InvoiceStatusDetailsUncollectibleReason = "subscription_canceled"
	InvoiceStatusDetailsUncollectibleReasonSubscriptionPaused   InvoiceStatusDetailsUncollectibleReason = "subscription_paused"
	InvoiceStatusDetailsUncollectibleReasonUserForgiven         InvoiceStatusDetailsUncollectibleReason = "user_forgiven"
)

// Type of the pretax credit amount referenced.
type InvoiceTotalPretaxCreditAmountType string

// List of values that InvoiceTotalPretaxCreditAmountType can take
const (
	InvoiceTotalPretaxCreditAmountTypeCreditBalanceTransaction InvoiceTotalPretaxCreditAmountType = "credit_balance_transaction"
	InvoiceTotalPretaxCreditAmountTypeDiscount                 InvoiceTotalPretaxCreditAmountType = "discount"
	InvoiceTotalPretaxCreditAmountTypeMargin                   InvoiceTotalPretaxCreditAmountType = "margin"
)

// Whether this tax is inclusive or exclusive.
type InvoiceTotalTaxTaxBehavior string

// List of values that InvoiceTotalTaxTaxBehavior can take
const (
	InvoiceTotalTaxTaxBehaviorExclusive InvoiceTotalTaxTaxBehavior = "exclusive"
	InvoiceTotalTaxTaxBehaviorInclusive InvoiceTotalTaxTaxBehavior = "inclusive"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type InvoiceTotalTaxTaxabilityReason string

// List of values that InvoiceTotalTaxTaxabilityReason can take
const (
	InvoiceTotalTaxTaxabilityReasonCustomerExempt       InvoiceTotalTaxTaxabilityReason = "customer_exempt"
	InvoiceTotalTaxTaxabilityReasonNotAvailable         InvoiceTotalTaxTaxabilityReason = "not_available"
	InvoiceTotalTaxTaxabilityReasonNotCollecting        InvoiceTotalTaxTaxabilityReason = "not_collecting"
	InvoiceTotalTaxTaxabilityReasonNotSubjectToTax      InvoiceTotalTaxTaxabilityReason = "not_subject_to_tax"
	InvoiceTotalTaxTaxabilityReasonNotSupported         InvoiceTotalTaxTaxabilityReason = "not_supported"
	InvoiceTotalTaxTaxabilityReasonPortionProductExempt InvoiceTotalTaxTaxabilityReason = "portion_product_exempt"
	InvoiceTotalTaxTaxabilityReasonPortionReducedRated  InvoiceTotalTaxTaxabilityReason = "portion_reduced_rated"
	InvoiceTotalTaxTaxabilityReasonPortionStandardRated InvoiceTotalTaxTaxabilityReason = "portion_standard_rated"
	InvoiceTotalTaxTaxabilityReasonProductExempt        InvoiceTotalTaxTaxabilityReason = "product_exempt"
	InvoiceTotalTaxTaxabilityReasonProductExemptHoliday InvoiceTotalTaxTaxabilityReason = "product_exempt_holiday"
	InvoiceTotalTaxTaxabilityReasonProportionallyRated  InvoiceTotalTaxTaxabilityReason = "proportionally_rated"
	InvoiceTotalTaxTaxabilityReasonReducedRated         InvoiceTotalTaxTaxabilityReason = "reduced_rated"
	InvoiceTotalTaxTaxabilityReasonReverseCharge        InvoiceTotalTaxTaxabilityReason = "reverse_charge"
	InvoiceTotalTaxTaxabilityReasonStandardRated        InvoiceTotalTaxTaxabilityReason = "standard_rated"
	InvoiceTotalTaxTaxabilityReasonTaxableBasisReduced  InvoiceTotalTaxTaxabilityReason = "taxable_basis_reduced"
	InvoiceTotalTaxTaxabilityReasonZeroRated            InvoiceTotalTaxTaxabilityReason = "zero_rated"
)

// The type of tax information.
type InvoiceTotalTaxType string

// List of values that InvoiceTotalTaxType can take
const (
	InvoiceTotalTaxTypeTaxRateDetails InvoiceTotalTaxType = "tax_rate_details"
)

// Permanently deletes a one-off invoice draft. This cannot be undone. Attempts to delete invoices that are no longer in a draft state will fail; once an invoice has been finalized or if an invoice is for a subscription, it must be [voided](https://docs.stripe.com/api/invoices/void).
type InvoiceParams struct {
	Params `form:"*"`
	// The account tax IDs associated with the invoice. Only editable when the invoice is a draft.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// List of expected payments and corresponding due dates. Valid only for invoices where `collection_method=send_invoice`.
	AmountsDue []*InvoiceAmountsDueParams `form:"amounts_due" json:"amounts_due,omitempty"`
	// A fee in cents (or local equivalent) that will be applied to the invoice and transferred to the application owner's Stripe account. The request must be made with an OAuth key or the Stripe-Account header in order to take an application fee. For more information, see the application fees [documentation](https://docs.stripe.com/billing/invoices/connect#collecting-fees).
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// Controls whether Stripe performs [automatic collection](https://docs.stripe.com/invoicing/integration/automatic-advancement-collection) of the invoice. If `false`, the invoice's state doesn't automatically advance without an explicit action. Defaults to false.
	AutoAdvance *bool `form:"auto_advance" json:"auto_advance,omitempty"`
	// The time when this invoice should be scheduled to finalize (up to 5 years in the future). The invoice is finalized at this time if it's still in draft state. To turn off automatic finalization, set `auto_advance` to false.
	AutomaticallyFinalizesAt *int64 `form:"automatically_finalizes_at" json:"automatically_finalizes_at,omitempty"`
	// Settings for automatic tax lookup for this invoice.
	AutomaticTax *InvoiceAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this invoice using the default source attached to the customer. When sending an invoice, Stripe will email this invoice to the customer with payment instructions. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// The currency to create this invoice in. Defaults to that of `customer` if not specified.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The ID of the customer to bill.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The ID of the account to bill.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// A list of up to 4 custom fields to be displayed on the invoice. If a value for `custom_fields` is specified, the list specified will replace the existing custom field list on this invoice. Pass an empty string to remove previously-defined fields.
	CustomFields []*InvoiceCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// The number of days from which the invoice is created until it is due. Only valid for invoices where `collection_method=send_invoice`. This field can only be updated on `draft` invoices.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// The ids of the margins to apply to the invoice. Can be overridden by line item `margins`.
	DefaultMargins []*string `form:"default_margins" json:"default_margins,omitempty"`
	// ID of the default payment method for the invoice. It must belong to the customer associated with the invoice. If not set, defaults to the subscription's default payment method, if any, or to the default payment method in the customer's invoice settings.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// ID of the default payment source for the invoice. It must belong to the customer associated with the invoice and be in a chargeable state. If not set, defaults to the subscription's default source, if any, or to the customer's default source.
	DefaultSource *string `form:"default_source" json:"default_source,omitempty"`
	// The tax rates that will apply to any line item that does not have `tax_rates` set. Pass an empty string to remove previously-defined tax rates.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users. Referenced as 'memo' in the Dashboard.
	Description *string `form:"description" json:"description,omitempty"`
	// The coupons and promotion codes to redeem into discounts for the invoice. If not specified, inherits the discount from the invoice's customer. Pass an empty string to avoid inheriting any discounts.
	Discounts []*InvoiceDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The date on which payment for this invoice is due. Only valid for invoices where `collection_method=send_invoice`. This field can only be updated on `draft` invoices.
	DueDate *int64 `form:"due_date" json:"due_date,omitempty"`
	// The date when this invoice is in effect. Same as `finalized_at` unless overwritten. When defined, this value replaces the system-generated 'Date of issue' printed on the invoice PDF and receipt.
	EffectiveAt *int64 `form:"effective_at" json:"effective_at,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Revise an existing invoice. The new invoice will be created in `status=draft`. See the [revision documentation](https://docs.stripe.com/invoicing/invoice-revisions) for more details.
	FromInvoice *InvoiceFromInvoiceParams `form:"from_invoice" json:"from_invoice,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *InvoiceIssuerParams `form:"issuer" json:"issuer,omitempty"`
	// Settings for Managed Payments for this invoice.
	ManagedPayments *InvoiceManagedPaymentsParams `form:"managed_payments" json:"managed_payments,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Set the number for this invoice. If no number is present then a number will be assigned automatically when the invoice is finalized. In many markets, regulations require invoices to be unique, sequential and / or gapless. You are responsible for ensuring this is true across all your different invoicing systems in the event that you edit the invoice number using our API. If you use only Stripe for your invoices and do not change invoice numbers, Stripe handles this aspect of compliance for you automatically.
	Number *string `form:"number" json:"number,omitempty"`
	// The account (if any) for which the funds of the invoice payment are intended. If set, the invoice will be presented with the branding and support information of the specified account. See the [Invoices with Connect](https://docs.stripe.com/billing/invoices/connect) documentation for details.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// Configuration settings for the PaymentIntent that is generated when the invoice is finalized.
	PaymentSettings *InvoicePaymentSettingsParams `form:"payment_settings" json:"payment_settings,omitempty"`
	// How to handle pending invoice items on invoice creation. Defaults to `exclude` if the parameter is omitted.
	PendingInvoiceItemsBehavior *string `form:"pending_invoice_items_behavior" json:"pending_invoice_items_behavior,omitempty"`
	// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
	Rendering *InvoiceRenderingParams `form:"rendering" json:"rendering,omitempty"`
	// Settings for the cost of shipping for this invoice.
	ShippingCost *InvoiceShippingCostParams `form:"shipping_cost" json:"shipping_cost,omitempty"`
	// Shipping details for the invoice. The Invoice PDF will use the `shipping_details` value if it is set, otherwise the PDF will render the shipping address from the customer.
	ShippingDetails *InvoiceShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	// Extra information about a charge for the customer's credit card statement. It must contain at least one letter. If not specified and this invoice is part of a subscription, the default `statement_descriptor` will be set to the first subscription item's product's `statement_descriptor`.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// The ID of the subscription to invoice, if any. If set, the created invoice will only include pending invoice items for that subscription. The subscription's billing cycle and regular subscription events won't be affected.
	Subscription *string `form:"subscription" json:"subscription,omitempty"`
	// If specified, the funds from the invoice will be transferred to the destination and the ID of the resulting transfer will be found on the invoice's charge. This will be unset if you POST an empty value.
	TransferData *InvoiceTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	UnsetFields  []InvoiceParamsUnsetField  `form:"-" json:"-"`
}

// InvoiceParamsUnsetField is the list of fields that can be cleared/unset on InvoiceParams.
type InvoiceParamsUnsetField string

const (
	InvoiceParamsUnsetFieldAccountTaxIDs   InvoiceParamsUnsetField = "account_tax_ids"
	InvoiceParamsUnsetFieldAmountsDue      InvoiceParamsUnsetField = "amounts_due"
	InvoiceParamsUnsetFieldCustomFields    InvoiceParamsUnsetField = "custom_fields"
	InvoiceParamsUnsetFieldDefaultMargins  InvoiceParamsUnsetField = "default_margins"
	InvoiceParamsUnsetFieldDefaultSource   InvoiceParamsUnsetField = "default_source"
	InvoiceParamsUnsetFieldDefaultTaxRates InvoiceParamsUnsetField = "default_tax_rates"
	InvoiceParamsUnsetFieldDiscounts       InvoiceParamsUnsetField = "discounts"
	InvoiceParamsUnsetFieldEffectiveAt     InvoiceParamsUnsetField = "effective_at"
	InvoiceParamsUnsetFieldMetadata        InvoiceParamsUnsetField = "metadata"
	InvoiceParamsUnsetFieldNumber          InvoiceParamsUnsetField = "number"
	InvoiceParamsUnsetFieldOnBehalfOf      InvoiceParamsUnsetField = "on_behalf_of"
	InvoiceParamsUnsetFieldShippingCost    InvoiceParamsUnsetField = "shipping_cost"
	InvoiceParamsUnsetFieldShippingDetails InvoiceParamsUnsetField = "shipping_details"
	InvoiceParamsUnsetFieldTransferData    InvoiceParamsUnsetField = "transfer_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceParams) AddUnsetField(field InvoiceParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// List of expected payments and corresponding due dates. Valid only for invoices where `collection_method=send_invoice`.
type InvoiceAmountsDueParams struct {
	// The amount in cents (or local equivalent).
	Amount *int64 `form:"amount" json:"amount"`
	// Number of days from when invoice is finalized until the payment is due.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description"`
	// Date on which a payment plan's payment is due.
	DueDate *int64 `form:"due_date" json:"due_date,omitempty"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type InvoiceAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this invoice.
type InvoiceAutomaticTaxParams struct {
	// Whether Stripe automatically computes tax on this invoice. Note that incompatible invoice items (invoice items with manually specified [tax rates](https://docs.stripe.com/api/tax_rates), negative amounts, or `tax_behavior=unspecified`) cannot be added to automatic tax invoices.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *InvoiceAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// A list of up to 4 custom fields to be displayed on the invoice. If a value for `custom_fields` is specified, the list specified will replace the existing custom field list on this invoice. Pass an empty string to remove previously-defined fields.
type InvoiceCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// Time span for the redeemed discount.
type InvoiceDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The discounts that will apply to the invoice. Pass an empty string to remove previously-defined discounts.
type InvoiceDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type InvoiceIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Additional fields for Mandate creation
type InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// Transaction type of the mandate.
	TransactionType *string `form:"transaction_type" json:"transaction_type,omitempty"`
}

// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsACSSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBACSDebitParams struct {
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate         *string `form:"target_date" json:"target_date,omitempty"`
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBancontactParams struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
}

// Registration details about the buyer's organization.
type InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams struct {
	// The address the company or entity is registered with.
	RegisteredAddress *AddressParams `form:"registered_address" json:"registered_address,omitempty"`
	// Company or entity name.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
	// The official registration number for the given registration type.
	RegistrationNumber *string `form:"registration_number" json:"registration_number,omitempty"`
	// Type of registration the company or entity holds in their registered country.
	RegistrationType *string `form:"registration_type" json:"registration_type,omitempty"`
	// VAT ID number.
	VAT         *string                                                                          `form:"vat" json:"vat,omitempty"`
	UnsetFields []InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams.
type InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField string

const (
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegisteredAddress InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registered_address"
	InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegistrationType  InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registration_type"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams) AddUnsetField(field InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBillieParams struct {
	// Registration details about the buyer's organization.
	CompanyDetails *InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams `form:"company_details" json:"company_details,omitempty"`
	// An identifier or reference that this payment corresponds to.
	Reference   *string                                                            `form:"reference" json:"reference,omitempty"`
	UnsetFields []InvoicePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField `form:"-" json:"-"`
}

// InvoicePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField is the list of fields that can be cleared/unset on InvoicePaymentSettingsPaymentMethodOptionsBillieParams.
type InvoicePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField string

const (
	InvoicePaymentSettingsPaymentMethodOptionsBillieParamsUnsetFieldCompanyDetails InvoicePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField = "company_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoicePaymentSettingsPaymentMethodOptionsBillieParams) AddUnsetField(field InvoicePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBizumParams struct{}

// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBLIKParams struct{}

// The selected installment plan to use for this invoice.
type InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsPlanParams struct {
	// For `fixed_count` installment plans, this is required. It represents the number of installment payments your customer will make to their credit card.
	Count *int64 `form:"count" json:"count,omitempty"`
	// For `fixed_count` installment plans, this is required. It represents the interval between installment payments your customer will make to their credit card.
	// One of `month`.
	Interval *string `form:"interval" json:"interval,omitempty"`
	// Type of installment plan, one of `fixed_count`, `bonus`, or `revolving`.
	Type *string `form:"type" json:"type"`
}

// Installment configuration for payments attempted on this invoice.
//
// For more information, see the [installments integration guide](https://docs.stripe.com/payments/installments).
type InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParams struct {
	// Setting to true enables installments for this invoice.
	// Setting to false will prevent any selected plan from applying to a payment.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
	// The selected installment plan to use for this invoice.
	Plan        *InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsPlanParams        `form:"plan" json:"plan,omitempty"`
	UnsetFields []InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField `form:"-" json:"-"`
}

// InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField is the list of fields that can be cleared/unset on InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParams.
type InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField string

const (
	InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetFieldPlan InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField = "plan"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParams) AddUnsetField(field InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsCardParams struct {
	// Installment configuration for payments attempted on this invoice.
	//
	// For more information, see the [installments integration guide](https://docs.stripe.com/payments/installments).
	Installments *InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsParams `form:"installments" json:"installments,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
}

// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsCheckScanParams struct{}

// Configuration for eu_bank_transfer funding type.
type InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for eu_bank_transfer funding type.
	EUBankTransfer *InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// The bank transfer type that can be used for funding. Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type *string `form:"type" json:"type,omitempty"`
}

// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
}

// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsIDBankTransferParams struct{}

// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsKonbiniParams struct{}

// Additional fields for Mandate creation.
type InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams struct {
	// The maximum amount that can be collected in a single invoice. If you don't specify a maximum, then there is no limit.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
}

// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation.
	MandateOptions *InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsPixParams struct {
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds *int64 `form:"expires_after_seconds" json:"expires_after_seconds,omitempty"`
}

// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsSEPADebitParams struct {
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
}

// Configuration options for setting up an eMandate
type InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions *InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Provide filters for the linked accounts that the customer can select for the payment method.
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams struct {
	// The account subcategories to use to filter for selectable accounts. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []*string `form:"account_subcategories" json:"account_subcategories,omitempty"`
	// ID of the institution to use to filter for selectable accounts.
	Institution *string `form:"institution" json:"institution,omitempty"`
}

// Additional fields for Financial Connections Session creation
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// Provide filters for the linked accounts that the customer can select for the payment method.
	Filters *InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams `form:"filters" json:"filters,omitempty"`
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
}

// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is `ios` or `android`.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The client type that the end customer will pay from.
	Client *string `form:"client" json:"client,omitempty"`
}

// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsParams struct {
	// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
	ACSSDebit *InvoicePaymentSettingsPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
	BACSDebit *InvoicePaymentSettingsPaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
	Bancontact *InvoicePaymentSettingsPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
	Billie *InvoicePaymentSettingsPaymentMethodOptionsBillieParams `form:"billie" json:"billie,omitempty"`
	// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
	Bizum *InvoicePaymentSettingsPaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
	BLIK *InvoicePaymentSettingsPaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
	Card *InvoicePaymentSettingsPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
	CheckScan *InvoicePaymentSettingsPaymentMethodOptionsCheckScanParams `form:"check_scan" json:"check_scan,omitempty"`
	// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
	CustomerBalance *InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
	IDBankTransfer *InvoicePaymentSettingsPaymentMethodOptionsIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
	Konbini *InvoicePaymentSettingsPaymentMethodOptionsKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
	Payto *InvoicePaymentSettingsPaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
	Pix *InvoicePaymentSettingsPaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
	SEPADebit *InvoicePaymentSettingsPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
	Upi *InvoicePaymentSettingsPaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
	USBankAccount *InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
	WeChatPay   *InvoicePaymentSettingsPaymentMethodOptionsWeChatPayParams   `form:"wechat_pay" json:"wechat_pay,omitempty"`
	UnsetFields []InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField `form:"-" json:"-"`
}

// InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField is the list of fields that can be cleared/unset on InvoicePaymentSettingsPaymentMethodOptionsParams.
type InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField string

const (
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldACSSDebit       InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "acss_debit"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBACSDebit       InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bacs_debit"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBancontact      InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bancontact"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBillie          InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "billie"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBizum           InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bizum"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBLIK            InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "blik"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCard            InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "card"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCheckScan       InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "check_scan"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCustomerBalance InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "customer_balance"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldIDBankTransfer  InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "id_bank_transfer"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldKonbini         InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "konbini"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPayto           InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "payto"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPix             InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "pix"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldSEPADebit       InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "sepa_debit"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUpi             InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "upi"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUSBankAccount   InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "us_bank_account"
	InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetFieldWeChatPay       InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField = "wechat_pay"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoicePaymentSettingsPaymentMethodOptionsParams) AddUnsetField(field InvoicePaymentSettingsPaymentMethodOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration settings for the PaymentIntent that is generated when the invoice is finalized.
type InvoicePaymentSettingsParams struct {
	// ID of the mandate to be used for this invoice. It must correspond to the payment method used to pay the invoice, including the invoice's default_payment_method or default_source, if set.
	DefaultMandate *string `form:"default_mandate" json:"default_mandate,omitempty"`
	// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
	PaymentMethodOptions *InvoicePaymentSettingsPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice).
	PaymentMethodTypes []*string                                `form:"payment_method_types" json:"payment_method_types,omitempty"`
	UnsetFields        []InvoicePaymentSettingsParamsUnsetField `form:"-" json:"-"`
}

// InvoicePaymentSettingsParamsUnsetField is the list of fields that can be cleared/unset on InvoicePaymentSettingsParams.
type InvoicePaymentSettingsParamsUnsetField string

const (
	InvoicePaymentSettingsParamsUnsetFieldDefaultMandate     InvoicePaymentSettingsParamsUnsetField = "default_mandate"
	InvoicePaymentSettingsParamsUnsetFieldPaymentMethodTypes InvoicePaymentSettingsParamsUnsetField = "payment_method_types"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoicePaymentSettingsParams) AddUnsetField(field InvoicePaymentSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Invoice pdf rendering options
type InvoiceRenderingPDFParams struct {
	// Page size for invoice PDF. Can be set to `a4`, `letter`, or `auto`.
	//  If set to `auto`, invoice PDF page size defaults to `a4` for customers with
	//  Japanese locale and `letter` for customers with other locales.
	PageSize *string `form:"page_size" json:"page_size,omitempty"`
}

// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
type InvoiceRenderingParams struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs. One of `exclude_tax` or `include_inclusive_tax`. `include_inclusive_tax` will include inclusive tax (and exclude exclusive tax) in invoice PDF amounts. `exclude_tax` will exclude all tax (inclusive and exclusive alike) from invoice PDF amounts.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// Invoice pdf rendering options
	PDF *InvoiceRenderingPDFParams `form:"pdf" json:"pdf,omitempty"`
	// ID of the invoice rendering template to use for this invoice.
	Template *string `form:"template" json:"template,omitempty"`
	// The specific version of invoice rendering template to use for this invoice.
	TemplateVersion *int64                             `form:"template_version" json:"template_version,omitempty"`
	UnsetFields     []InvoiceRenderingParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingParams.
type InvoiceRenderingParamsUnsetField string

const (
	InvoiceRenderingParamsUnsetFieldAmountTaxDisplay InvoiceRenderingParamsUnsetField = "amount_tax_display"
	InvoiceRenderingParamsUnsetFieldTemplateVersion  InvoiceRenderingParamsUnsetField = "template_version"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingParams) AddUnsetField(field InvoiceRenderingParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
type InvoiceShippingCostShippingRateDataDeliveryEstimateMaximumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The lower bound of the estimated range. If empty, represents no lower bound.
type InvoiceShippingCostShippingRateDataDeliveryEstimateMinimumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
type InvoiceShippingCostShippingRateDataDeliveryEstimateParams struct {
	// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
	Maximum *InvoiceShippingCostShippingRateDataDeliveryEstimateMaximumParams `form:"maximum" json:"maximum,omitempty"`
	// The lower bound of the estimated range. If empty, represents no lower bound.
	Minimum *InvoiceShippingCostShippingRateDataDeliveryEstimateMinimumParams `form:"minimum" json:"minimum,omitempty"`
}

// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type InvoiceShippingCostShippingRateDataFixedAmountCurrencyOptionsParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
type InvoiceShippingCostShippingRateDataFixedAmountParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*InvoiceShippingCostShippingRateDataFixedAmountCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
}

// Parameters to create a new ad-hoc shipping rate for this order.
type InvoiceShippingCostShippingRateDataParams struct {
	// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DeliveryEstimate *InvoiceShippingCostShippingRateDataDeliveryEstimateParams `form:"delivery_estimate" json:"delivery_estimate,omitempty"`
	// The name of the shipping rate, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DisplayName *string `form:"display_name" json:"display_name"`
	// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
	FixedAmount *InvoiceShippingCostShippingRateDataFixedAmountParams `form:"fixed_amount" json:"fixed_amount,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID. The Shipping tax code is `txcd_92010001`.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// The type of calculation to use on the shipping rate.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceShippingCostShippingRateDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for the cost of shipping for this invoice.
type InvoiceShippingCostParams struct {
	// The ID of the shipping rate to use for this order.
	ShippingRate *string `form:"shipping_rate" json:"shipping_rate,omitempty"`
	// Parameters to create a new ad-hoc shipping rate for this order.
	ShippingRateData *InvoiceShippingCostShippingRateDataParams `form:"shipping_rate_data" json:"shipping_rate_data,omitempty"`
}

// Shipping details for the invoice. The Invoice PDF will use the `shipping_details` value if it is set, otherwise the PDF will render the shipping address from the customer.
type InvoiceShippingDetailsParams struct {
	// Shipping address
	Address *AddressParams `form:"address" json:"address"`
	// Recipient name.
	Name *string `form:"name" json:"name"`
	// Recipient phone (including extension)
	Phone       *string                                  `form:"phone" json:"phone,omitempty"`
	UnsetFields []InvoiceShippingDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceShippingDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceShippingDetailsParams.
type InvoiceShippingDetailsParamsUnsetField string

const (
	InvoiceShippingDetailsParamsUnsetFieldPhone InvoiceShippingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceShippingDetailsParams) AddUnsetField(field InvoiceShippingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If specified, the funds from the invoice will be transferred to the destination and the ID of the resulting transfer will be found on the invoice's charge. This will be unset if you POST an empty value.
type InvoiceTransferDataParams struct {
	// The amount that will be transferred automatically when the invoice is paid. If no amount is set, the full amount is transferred.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// You can list all invoices, or list the invoices for a specific customer. The invoices are returned sorted by creation date, with the most recently created invoices appearing first.
type InvoiceListParams struct {
	ListParams `form:"*"`
	// Only return invoices for the billing group specified by this billing group ID.
	BillingGroup *string `form:"billing_group" json:"billing_group,omitempty"`
	// The collection method of the invoice to retrieve. Either `charge_automatically` or `send_invoice`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// Only return invoices for the contract specified by this contract ID.
	Contract *string `form:"contract" json:"contract,omitempty"`
	// Only return invoices that were created during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return invoices that were created during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Only return invoices for the customer specified by this customer ID.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Only return invoices for the account representing the customer specified by this account ID.
	CustomerAccount *string           `form:"customer_account" json:"customer_account,omitempty"`
	DueDate         *int64            `form:"due_date" json:"due_date,omitempty"`
	DueDateRange    *RangeQueryParams `form:"due_date" json:"-"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The status of the invoice, one of `draft`, `open`, `paid`, `uncollectible`, or `void`. [Learn more](https://docs.stripe.com/billing/invoices/workflow#workflow-overview)
	Status *string `form:"status" json:"status,omitempty"`
	// Only return invoices for the subscription specified by this subscription ID.
	Subscription *string `form:"subscription" json:"subscription,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Revise an existing invoice. The new invoice will be created in `status=draft`. See the [revision documentation](https://docs.stripe.com/invoicing/invoice-revisions) for more details.
type InvoiceFromInvoiceParams struct {
	// The relation between the new invoice and the original invoice. Currently, only 'revision' is permitted
	Action *string `form:"action" json:"action"`
	// The `id` of the invoice that will be cloned.
	Invoice *string `form:"invoice" json:"invoice"`
}

// Settings for Managed Payments for this invoice.
type InvoiceManagedPaymentsParams struct {
	// Set to `true` to enable [Managed Payments](https://docs.stripe.com/payments/managed-payments), Stripe's merchant of record solution.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
}

// Search for invoices you've previously created using Stripe's [Search Query Language](https://docs.stripe.com/docs/search#search-query-language).
// Don't use search in read-after-write flows where strict consistency is necessary. Under normal operating
// conditions, data is searchable in less than a minute. Occasionally, propagation of new or updated data can be up
// to an hour behind during outages. Search functionality is not available to merchants in India.
type InvoiceSearchParams struct {
	SearchParams `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A cursor for pagination across multiple pages of results. Don't include this parameter on the first call. Use the next_page value returned in a previous response to request subsequent results.
	Page *string `form:"page" json:"page,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceSearchParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Time span for the redeemed discount.
type InvoiceAddLinesLineDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceAddLinesLineDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceAddLinesLineDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons, promotion codes & existing discounts which apply to the line item. Item discounts are applied before invoice discounts. Pass an empty string to remove previously-defined discounts.
type InvoiceAddLinesLineDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceAddLinesLineDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
type InvoiceAddLinesLinePeriodParams struct {
	// The end of the period, which must be greater than or equal to the start. This value is inclusive.
	End *int64 `form:"end" json:"end"`
	// The start of the period. This value is inclusive.
	Start *int64 `form:"start" json:"start"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type InvoiceAddLinesLinePriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-for-tickets/reference/tax-location-performance), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                             `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []InvoiceAddLinesLinePriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceAddLinesLinePriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceAddLinesLinePriceDataProductDataTaxDetailsParams.
type InvoiceAddLinesLinePriceDataProductDataTaxDetailsParamsUnsetField string

const (
	InvoiceAddLinesLinePriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode InvoiceAddLinesLinePriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceAddLinesLinePriceDataProductDataTaxDetailsParams) AddUnsetField(field InvoiceAddLinesLinePriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type InvoiceAddLinesLinePriceDataProductDataParams struct {
	// The product's description, meant to be displayable to the customer. Use this field to optionally store a long form explanation of the product being sold for your own rendering purposes.
	Description *string `form:"description" json:"description,omitempty"`
	// A list of up to 8 URLs of images for this product, meant to be displayable to the customer.
	Images []*string `form:"images" json:"images,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The product's name, meant to be displayable to the customer.
	Name *string `form:"name" json:"name"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
	TaxDetails *InvoiceAddLinesLinePriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceAddLinesLinePriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
type InvoiceAddLinesLinePriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *InvoiceAddLinesLinePriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// The pricing information for the invoice item.
type InvoiceAddLinesLinePricingParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
}

// Data to find or create a TaxRate object.
//
// Stripe automatically creates or reuses a TaxRate object for each tax amount. If the `tax_rate_data` exactly matches a previous value, Stripe will reuse the TaxRate object. TaxRate objects created automatically by Stripe are immediately archived, do not appear in the line item's `tax_rates`, and cannot be directly added to invoices, payments, or line items.
type InvoiceAddLinesLineTaxAmountTaxRateDataParams struct {
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// An arbitrary string attached to the tax rate for your internal use only. It will not be visible to your customers.
	Description *string `form:"description" json:"description,omitempty"`
	// The display name of the tax rate, which will be shown to users.
	DisplayName *string `form:"display_name" json:"display_name"`
	// This specifies if the tax rate is inclusive or exclusive.
	Inclusive *bool `form:"inclusive" json:"inclusive"`
	// The jurisdiction for the tax rate. You can use this label field for tax reporting purposes. It also appears on your customer's invoice.
	Jurisdiction *string `form:"jurisdiction" json:"jurisdiction,omitempty"`
	// The level of the jurisdiction that imposes this tax rate.
	JurisdictionLevel *string `form:"jurisdiction_level" json:"jurisdiction_level,omitempty"`
	// The statutory tax rate percent. This field accepts decimal values between 0 and 100 inclusive with at most 4 decimal places. To accommodate fixed-amount taxes, set the percentage to zero. Stripe will not display zero percentages on the invoice unless the `amount` of the tax is also zero.
	Percentage *float64 `form:"percentage" json:"percentage"`
	// [ISO 3166-2 subdivision code](https://en.wikipedia.org/wiki/ISO_3166-2:US), without country prefix. For example, "NY" for New York, United States.
	State *string `form:"state" json:"state,omitempty"`
	// The high-level tax type, such as `vat` or `sales_tax`.
	TaxType *string `form:"tax_type" json:"tax_type,omitempty"`
}

// A list of up to 20 tax amounts for this line item. This can be useful if you calculate taxes on your own or use a third-party to calculate them. You cannot set tax amounts if any line item has [tax_rates](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-tax_rates) or if the invoice has [default_tax_rates](https://docs.stripe.com/api/invoices/object#invoice_object-default_tax_rates) or uses [automatic tax](https://docs.stripe.com/tax/invoicing). Pass an empty string to remove previously defined tax amounts.
type InvoiceAddLinesLineTaxAmountParams struct {
	// The amount, in cents (or local equivalent), of the tax.
	Amount *int64 `form:"amount" json:"amount"`
	// The reasoning behind this tax, for example, if the product is tax exempt.
	TaxabilityReason *string `form:"taxability_reason" json:"taxability_reason,omitempty"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount *int64 `form:"taxable_amount" json:"taxable_amount"`
	// Data to find or create a TaxRate object.
	//
	// Stripe automatically creates or reuses a TaxRate object for each tax amount. If the `tax_rate_data` exactly matches a previous value, Stripe will reuse the TaxRate object. TaxRate objects created automatically by Stripe are immediately archived, do not appear in the line item's `tax_rates`, and cannot be directly added to invoices, payments, or line items.
	TaxRateData *InvoiceAddLinesLineTaxAmountTaxRateDataParams `form:"tax_rate_data" json:"tax_rate_data"`
}

// The line items to add.
type InvoiceAddLinesLineParams struct {
	// The integer amount in cents (or local equivalent) of the charge to be applied to the upcoming invoice. If you want to apply a credit to the customer's account, pass a negative amount.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// An arbitrary string which you can attach to the invoice item. The description is displayed in the invoice for easy tracking.
	Description *string `form:"description" json:"description,omitempty"`
	// Controls whether discounts apply to this line item. Defaults to false for prorations or negative line items, and true for all other line items. Cannot be set to true for prorations.
	Discountable *bool `form:"discountable" json:"discountable,omitempty"`
	// The coupons, promotion codes & existing discounts which apply to the line item. Item discounts are applied before invoice discounts. Pass an empty string to remove previously-defined discounts.
	Discounts []*InvoiceAddLinesLineDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// ID of an unassigned invoice item to assign to this invoice. If not provided, a new item will be created.
	InvoiceItem *string `form:"invoice_item" json:"invoice_item,omitempty"`
	// The IDs of the margins to apply to the line item. When set, the `default_margins` on the invoice do not apply to this line item.
	Margins []*string `form:"margins" json:"margins,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
	Period *InvoiceAddLinesLinePeriodParams `form:"period" json:"period,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
	PriceData *InvoiceAddLinesLinePriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The pricing information for the invoice item.
	Pricing *InvoiceAddLinesLinePricingParams `form:"pricing" json:"pricing,omitempty"`
	// Non-negative integer. The quantity of units for the line item. Use `quantity_decimal` instead to provide decimal precision. This field will be deprecated in favor of `quantity_decimal` in a future version.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// Non-negative decimal with at most 12 decimal places. The quantity of units for the line item.
	QuantityDecimal *decimal.Decimal `form:"quantity_decimal" json:"quantity_decimal,omitempty"`
	// A list of up to 20 tax amounts for this line item. This can be useful if you calculate taxes on your own or use a third-party to calculate them. You cannot set tax amounts if any line item has [tax_rates](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-tax_rates) or if the invoice has [default_tax_rates](https://docs.stripe.com/api/invoices/object#invoice_object-default_tax_rates) or uses [automatic tax](https://docs.stripe.com/tax/invoicing). Pass an empty string to remove previously defined tax amounts.
	TaxAmounts []*InvoiceAddLinesLineTaxAmountParams `form:"tax_amounts" json:"tax_amounts,omitempty"`
	// The tax rates which apply to the line item. When set, the `default_tax_rates` on the invoice do not apply to this line item. Pass an empty string to remove previously-defined tax rates.
	TaxRates    []*string                             `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []InvoiceAddLinesLineParamsUnsetField `form:"-" json:"-"`
}

// InvoiceAddLinesLineParamsUnsetField is the list of fields that can be cleared/unset on InvoiceAddLinesLineParams.
type InvoiceAddLinesLineParamsUnsetField string

const (
	InvoiceAddLinesLineParamsUnsetFieldDiscounts  InvoiceAddLinesLineParamsUnsetField = "discounts"
	InvoiceAddLinesLineParamsUnsetFieldMargins    InvoiceAddLinesLineParamsUnsetField = "margins"
	InvoiceAddLinesLineParamsUnsetFieldMetadata   InvoiceAddLinesLineParamsUnsetField = "metadata"
	InvoiceAddLinesLineParamsUnsetFieldTaxAmounts InvoiceAddLinesLineParamsUnsetField = "tax_amounts"
	InvoiceAddLinesLineParamsUnsetFieldTaxRates   InvoiceAddLinesLineParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceAddLinesLineParams) AddUnsetField(field InvoiceAddLinesLineParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceAddLinesLineParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Adds multiple line items to an invoice. This is only possible when an invoice is still a draft.
type InvoiceAddLinesParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	InvoiceMetadata map[string]string `form:"invoice_metadata" json:"invoice_metadata,omitempty"`
	// The line items to add.
	Lines       []*InvoiceAddLinesLineParams      `form:"lines" json:"lines"`
	UnsetFields []InvoiceAddLinesParamsUnsetField `form:"-" json:"-"`
}

// InvoiceAddLinesParamsUnsetField is the list of fields that can be cleared/unset on InvoiceAddLinesParams.
type InvoiceAddLinesParamsUnsetField string

const (
	InvoiceAddLinesParamsUnsetFieldInvoiceMetadata InvoiceAddLinesParamsUnsetField = "invoice_metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceAddLinesParams) AddUnsetField(field InvoiceAddLinesParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceAddLinesParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The PaymentRecord data for attaching an out of band payment to the invoice.
type InvoiceAttachPaymentPaymentRecordDataParams struct {
	// The amount that was paid out of band.
	Amount *int64 `form:"amount" json:"amount"`
	// The currency that was paid out of band.
	Currency *string `form:"currency" json:"currency"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The type of money movement for this out of band payment record.
	MoneyMovementType *string `form:"money_movement_type" json:"money_movement_type"`
	// The timestamp when this out of band payment was paid.
	PaidAt *int64 `form:"paid_at" json:"paid_at,omitempty"`
	// The reference for this out of band payment record.
	PaymentReference *string                                                 `form:"payment_reference" json:"payment_reference,omitempty"`
	UnsetFields      []InvoiceAttachPaymentPaymentRecordDataParamsUnsetField `form:"-" json:"-"`
}

// InvoiceAttachPaymentPaymentRecordDataParamsUnsetField is the list of fields that can be cleared/unset on InvoiceAttachPaymentPaymentRecordDataParams.
type InvoiceAttachPaymentPaymentRecordDataParamsUnsetField string

const (
	InvoiceAttachPaymentPaymentRecordDataParamsUnsetFieldMetadata InvoiceAttachPaymentPaymentRecordDataParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceAttachPaymentPaymentRecordDataParams) AddUnsetField(field InvoiceAttachPaymentPaymentRecordDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceAttachPaymentPaymentRecordDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Attaches a PaymentIntent or an Out of Band Payment to the invoice, adding it to the list of payments.
//
// For the PaymentIntent, when the PaymentIntent's status changes to succeeded, the payment is credited
// to the invoice, increasing its amount_paid. When the invoice is fully paid, the
// invoice's status becomes paid.
//
// If the PaymentIntent's status is already succeeded when it's attached, it's
// credited to the invoice immediately.
//
// See: [Partial payments](https://docs.stripe.com/docs/invoicing/partial-payments) to learn more.
type InvoiceAttachPaymentParams struct {
	Params `form:"*"`
	// The portion of the `amount` on the PaymentIntent or out of band payment to apply to this invoice. It defaults to the entire amount.
	AmountRequested *int64 `form:"amount_requested" json:"amount_requested,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The ID of the PaymentIntent to attach to the invoice.
	PaymentIntent *string `form:"payment_intent" json:"payment_intent,omitempty"`
	// The ID of the PaymentRecord to attach to the invoice.
	PaymentRecord *string `form:"payment_record" json:"payment_record,omitempty"`
	// The PaymentRecord data for attaching an out of band payment to the invoice.
	PaymentRecordData *InvoiceAttachPaymentPaymentRecordDataParams `form:"payment_record_data" json:"payment_record_data,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceAttachPaymentParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Detaches a payment from the invoice, removing it from the list of payments
type InvoiceDetachPaymentParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The ID of the PaymentIntent to detach from the invoice.
	PaymentIntent *string `form:"payment_intent" json:"payment_intent,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceDetachPaymentParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Stripe automatically finalizes drafts before sending and attempting payment on invoices. However, if you'd like to finalize a draft invoice manually, you can do so using this method.
type InvoiceFinalizeInvoiceParams struct {
	Params `form:"*"`
	// Controls whether Stripe performs [automatic collection](https://docs.stripe.com/invoicing/integration/automatic-advancement-collection) of the invoice. If `false`, the invoice's state doesn't automatically advance without an explicit action.
	AutoAdvance *bool `form:"auto_advance" json:"auto_advance,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceFinalizeInvoiceParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Marking an invoice as uncollectible is useful for keeping track of bad debts that can be written off for accounting purposes.
type InvoiceMarkUncollectibleParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceMarkUncollectibleParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Stripe automatically creates and then attempts to collect payment on invoices for customers on subscriptions according to your [subscriptions settings](https://dashboard.stripe.com/account/billing/automatic). However, if you'd like to attempt payment on an invoice out of the normal collection schedule or for some other reason, you can do so.
type InvoicePayParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// In cases where the source used to pay the invoice has insufficient funds, passing `forgive=true` controls whether a charge should be attempted for the full amount available on the source, up to the amount to fully pay the invoice. This effectively forgives the difference between the amount available on the source and the amount due.
	//
	// Passing `forgive=false` will fail the charge if the source hasn't been pre-funded with the right amount. An example for this case is with ACH Credit Transfers and wires: if the amount wired is less than the amount due by a small amount, you might want to forgive the difference. Defaults to `false`.
	Forgive *bool `form:"forgive" json:"forgive,omitempty"`
	// ID of the mandate to be used for this invoice. It must correspond to the payment method used to pay the invoice, including the payment_method param or the invoice's default_payment_method or default_source, if set.
	Mandate *string `form:"mandate" json:"mandate,omitempty"`
	// Indicates if a customer is on or off-session while an invoice payment is attempted. Defaults to `true` (off-session).
	OffSession *bool `form:"off_session" json:"off_session,omitempty"`
	// Boolean representing whether an invoice is paid outside of Stripe. This will result in no charge being made. Defaults to `false`.
	PaidOutOfBand *bool `form:"paid_out_of_band" json:"paid_out_of_band,omitempty"`
	// A PaymentMethod to be charged. The PaymentMethod must be the ID of a PaymentMethod belonging to the customer associated with the invoice being paid.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// A payment source to be charged. The source must be the ID of a source belonging to the customer associated with the invoice being paid.
	Source      *string                      `form:"source" json:"source,omitempty"`
	UnsetFields []InvoicePayParamsUnsetField `form:"-" json:"-"`
}

// InvoicePayParamsUnsetField is the list of fields that can be cleared/unset on InvoicePayParams.
type InvoicePayParamsUnsetField string

const (
	InvoicePayParamsUnsetFieldMandate InvoicePayParamsUnsetField = "mandate"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoicePayParams) AddUnsetField(field InvoicePayParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoicePayParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The line items to remove.
type InvoiceRemoveLinesLineParams struct {
	// Either `delete` or `unassign`. Deleted line items are permanently deleted. Unassigned line items can be reassigned to an invoice.
	Behavior *string `form:"behavior" json:"behavior"`
	// ID of an existing line item to remove from this invoice.
	ID *string `form:"id" json:"id"`
}

// Removes multiple line items from an invoice. This is only possible when an invoice is still a draft.
type InvoiceRemoveLinesParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	InvoiceMetadata map[string]string `form:"invoice_metadata" json:"invoice_metadata,omitempty"`
	// The line items to remove.
	Lines       []*InvoiceRemoveLinesLineParams      `form:"lines" json:"lines"`
	UnsetFields []InvoiceRemoveLinesParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRemoveLinesParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRemoveLinesParams.
type InvoiceRemoveLinesParamsUnsetField string

const (
	InvoiceRemoveLinesParamsUnsetFieldInvoiceMetadata InvoiceRemoveLinesParamsUnsetField = "invoice_metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRemoveLinesParams) AddUnsetField(field InvoiceRemoveLinesParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceRemoveLinesParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Stripe will automatically send invoices to customers according to your [subscriptions settings](https://dashboard.stripe.com/account/billing/automatic). However, if you'd like to manually send an invoice to your customer out of the normal schedule, you can do so. When sending invoices that have already been paid, there will be no reference to the payment in the email.
//
// Requests made in a sandbox result in no emails being sent, despite sending an invoice.sent event.
type InvoiceSendInvoiceParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceSendInvoiceParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Time span for the redeemed discount.
type InvoiceUpdateLinesLineDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceUpdateLinesLineDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceUpdateLinesLineDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons, promotion codes & existing discounts which apply to the line item. Item discounts are applied before invoice discounts. Pass an empty string to remove previously-defined discounts.
type InvoiceUpdateLinesLineDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceUpdateLinesLineDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
type InvoiceUpdateLinesLinePeriodParams struct {
	// The end of the period, which must be greater than or equal to the start. This value is inclusive.
	End *int64 `form:"end" json:"end"`
	// The start of the period. This value is inclusive.
	Start *int64 `form:"start" json:"start"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-for-tickets/reference/tax-location-performance), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                                `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParams.
type InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParamsUnsetField string

const (
	InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParams) AddUnsetField(field InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type InvoiceUpdateLinesLinePriceDataProductDataParams struct {
	// The product's description, meant to be displayable to the customer. Use this field to optionally store a long form explanation of the product being sold for your own rendering purposes.
	Description *string `form:"description" json:"description,omitempty"`
	// A list of up to 8 URLs of images for this product, meant to be displayable to the customer.
	Images []*string `form:"images" json:"images,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The product's name, meant to be displayable to the customer.
	Name *string `form:"name" json:"name"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
	TaxDetails *InvoiceUpdateLinesLinePriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceUpdateLinesLinePriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
type InvoiceUpdateLinesLinePriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *InvoiceUpdateLinesLinePriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// The pricing information for the invoice item.
type InvoiceUpdateLinesLinePricingParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
}

// Data to find or create a TaxRate object.
//
// Stripe automatically creates or reuses a TaxRate object for each tax amount. If the `tax_rate_data` exactly matches a previous value, Stripe will reuse the TaxRate object. TaxRate objects created automatically by Stripe are immediately archived, do not appear in the line item's `tax_rates`, and cannot be directly added to invoices, payments, or line items.
type InvoiceUpdateLinesLineTaxAmountTaxRateDataParams struct {
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// An arbitrary string attached to the tax rate for your internal use only. It will not be visible to your customers.
	Description *string `form:"description" json:"description,omitempty"`
	// The display name of the tax rate, which will be shown to users.
	DisplayName *string `form:"display_name" json:"display_name"`
	// This specifies if the tax rate is inclusive or exclusive.
	Inclusive *bool `form:"inclusive" json:"inclusive"`
	// The jurisdiction for the tax rate. You can use this label field for tax reporting purposes. It also appears on your customer's invoice.
	Jurisdiction *string `form:"jurisdiction" json:"jurisdiction,omitempty"`
	// The level of the jurisdiction that imposes this tax rate.
	JurisdictionLevel *string `form:"jurisdiction_level" json:"jurisdiction_level,omitempty"`
	// The statutory tax rate percent. This field accepts decimal values between 0 and 100 inclusive with at most 4 decimal places. To accommodate fixed-amount taxes, set the percentage to zero. Stripe will not display zero percentages on the invoice unless the `amount` of the tax is also zero.
	Percentage *float64 `form:"percentage" json:"percentage"`
	// [ISO 3166-2 subdivision code](https://en.wikipedia.org/wiki/ISO_3166-2:US), without country prefix. For example, "NY" for New York, United States.
	State *string `form:"state" json:"state,omitempty"`
	// The high-level tax type, such as `vat` or `sales_tax`.
	TaxType *string `form:"tax_type" json:"tax_type,omitempty"`
}

// A list of up to 20 tax amounts for this line item. This can be useful if you calculate taxes on your own or use a third-party to calculate them. You cannot set tax amounts if any line item has [tax_rates](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-tax_rates) or if the invoice has [default_tax_rates](https://docs.stripe.com/api/invoices/object#invoice_object-default_tax_rates) or uses [automatic tax](https://docs.stripe.com/tax/invoicing). Pass an empty string to remove previously defined tax amounts.
type InvoiceUpdateLinesLineTaxAmountParams struct {
	// The amount, in cents (or local equivalent), of the tax.
	Amount *int64 `form:"amount" json:"amount"`
	// The reasoning behind this tax, for example, if the product is tax exempt.
	TaxabilityReason *string `form:"taxability_reason" json:"taxability_reason,omitempty"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount *int64 `form:"taxable_amount" json:"taxable_amount"`
	// Data to find or create a TaxRate object.
	//
	// Stripe automatically creates or reuses a TaxRate object for each tax amount. If the `tax_rate_data` exactly matches a previous value, Stripe will reuse the TaxRate object. TaxRate objects created automatically by Stripe are immediately archived, do not appear in the line item's `tax_rates`, and cannot be directly added to invoices, payments, or line items.
	TaxRateData *InvoiceUpdateLinesLineTaxAmountTaxRateDataParams `form:"tax_rate_data" json:"tax_rate_data"`
}

// The line items to update.
type InvoiceUpdateLinesLineParams struct {
	// The integer amount in cents (or local equivalent) of the charge to be applied to the upcoming invoice. If you want to apply a credit to the customer's account, pass a negative amount.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// An arbitrary string which you can attach to the invoice item. The description is displayed in the invoice for easy tracking.
	Description *string `form:"description" json:"description,omitempty"`
	// Controls whether discounts apply to this line item. Defaults to false for prorations or negative line items, and true for all other line items. Cannot be set to true for prorations.
	Discountable *bool `form:"discountable" json:"discountable,omitempty"`
	// The coupons, promotion codes & existing discounts which apply to the line item. Item discounts are applied before invoice discounts. Pass an empty string to remove previously-defined discounts.
	Discounts []*InvoiceUpdateLinesLineDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// ID of an existing line item on the invoice.
	ID *string `form:"id" json:"id"`
	// The IDs of the margins to apply to the line item. When set, the `default_margins` on the invoice do not apply to this line item.
	Margins []*string `form:"margins" json:"margins,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`. For [type=subscription](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-type) line items, the incoming metadata specified on the request is directly used to set this value, in contrast to [type=invoiceitem](api/invoices/line_item#invoice_line_item_object-type) line items, where any existing metadata on the invoice line is merged with the incoming data.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
	Period *InvoiceUpdateLinesLinePeriodParams `form:"period" json:"period,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
	PriceData *InvoiceUpdateLinesLinePriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The pricing information for the invoice item.
	Pricing *InvoiceUpdateLinesLinePricingParams `form:"pricing" json:"pricing,omitempty"`
	// Non-negative integer. The quantity of units for the line item. Use `quantity_decimal` instead to provide decimal precision. This field will be deprecated in favor of `quantity_decimal` in a future version.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// Non-negative decimal with at most 12 decimal places. The quantity of units for the line item.
	QuantityDecimal *decimal.Decimal `form:"quantity_decimal" json:"quantity_decimal,omitempty"`
	// A list of up to 20 tax amounts for this line item. This can be useful if you calculate taxes on your own or use a third-party to calculate them. You cannot set tax amounts if any line item has [tax_rates](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-tax_rates) or if the invoice has [default_tax_rates](https://docs.stripe.com/api/invoices/object#invoice_object-default_tax_rates) or uses [automatic tax](https://docs.stripe.com/tax/invoicing). Pass an empty string to remove previously defined tax amounts.
	TaxAmounts []*InvoiceUpdateLinesLineTaxAmountParams `form:"tax_amounts" json:"tax_amounts,omitempty"`
	// The tax rates which apply to the line item. When set, the `default_tax_rates` on the invoice do not apply to this line item. Pass an empty string to remove previously-defined tax rates.
	TaxRates    []*string                                `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []InvoiceUpdateLinesLineParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdateLinesLineParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdateLinesLineParams.
type InvoiceUpdateLinesLineParamsUnsetField string

const (
	InvoiceUpdateLinesLineParamsUnsetFieldDiscounts  InvoiceUpdateLinesLineParamsUnsetField = "discounts"
	InvoiceUpdateLinesLineParamsUnsetFieldMargins    InvoiceUpdateLinesLineParamsUnsetField = "margins"
	InvoiceUpdateLinesLineParamsUnsetFieldMetadata   InvoiceUpdateLinesLineParamsUnsetField = "metadata"
	InvoiceUpdateLinesLineParamsUnsetFieldTaxAmounts InvoiceUpdateLinesLineParamsUnsetField = "tax_amounts"
	InvoiceUpdateLinesLineParamsUnsetFieldTaxRates   InvoiceUpdateLinesLineParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdateLinesLineParams) AddUnsetField(field InvoiceUpdateLinesLineParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceUpdateLinesLineParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Updates multiple line items on an invoice. This is only possible when an invoice is still a draft.
type InvoiceUpdateLinesParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`. For [type=subscription](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-type) line items, the incoming metadata specified on the request is directly used to set this value, in contrast to [type=invoiceitem](api/invoices/line_item#invoice_line_item_object-type) line items, where any existing metadata on the invoice line is merged with the incoming data.
	InvoiceMetadata map[string]string `form:"invoice_metadata" json:"invoice_metadata,omitempty"`
	// The line items to update.
	Lines       []*InvoiceUpdateLinesLineParams      `form:"lines" json:"lines"`
	UnsetFields []InvoiceUpdateLinesParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdateLinesParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdateLinesParams.
type InvoiceUpdateLinesParamsUnsetField string

const (
	InvoiceUpdateLinesParamsUnsetFieldInvoiceMetadata InvoiceUpdateLinesParamsUnsetField = "invoice_metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdateLinesParams) AddUnsetField(field InvoiceUpdateLinesParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceUpdateLinesParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Mark a finalized invoice as void. This cannot be undone. Voiding an invoice is similar to [deletion](https://docs.stripe.com/api/invoices/delete), however it only applies to finalized invoices and maintains a papertrail where the invoice can still be found.
//
// Consult with local regulations to determine whether and how an invoice might be amended, canceled, or voided in the jurisdiction you're doing business in. You might need to [issue another invoice or <a href="/api/credit_notes/create">credit note](https://docs.stripe.com/api/invoices/create) instead. Stripe recommends that you consult with your legal counsel for advice specific to your business.
type InvoiceVoidInvoiceParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceVoidInvoiceParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type InvoiceCreatePreviewAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this invoice preview.
type InvoiceCreatePreviewAutomaticTaxParams struct {
	// Whether Stripe automatically computes tax on this invoice. Note that incompatible invoice items (invoice items with manually specified [tax rates](https://docs.stripe.com/api/tax_rates), negative amounts, or `tax_behavior=unspecified`) cannot be added to automatic tax invoices.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *InvoiceCreatePreviewAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// The customer's shipping information. Appears on invoices emailed to this customer.
type InvoiceCreatePreviewCustomerDetailsShippingParams struct {
	// Customer shipping address.
	Address *AddressParams `form:"address" json:"address"`
	// Customer name.
	Name *string `form:"name" json:"name"`
	// Customer phone (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Tax details about the customer.
type InvoiceCreatePreviewCustomerDetailsTaxParams struct {
	// A recent IP address of the customer used for tax reporting and tax location inference. Stripe recommends updating the IP address when a new PaymentMethod is attached or the address field on the customer is updated. We recommend against updating this field more frequently since it could result in unexpected tax location/reporting outcomes.
	IPAddress   *string                                                  `form:"ip_address" json:"ip_address,omitempty"`
	UnsetFields []InvoiceCreatePreviewCustomerDetailsTaxParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewCustomerDetailsTaxParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewCustomerDetailsTaxParams.
type InvoiceCreatePreviewCustomerDetailsTaxParamsUnsetField string

const (
	InvoiceCreatePreviewCustomerDetailsTaxParamsUnsetFieldIPAddress InvoiceCreatePreviewCustomerDetailsTaxParamsUnsetField = "ip_address"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewCustomerDetailsTaxParams) AddUnsetField(field InvoiceCreatePreviewCustomerDetailsTaxParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The customer's tax IDs.
type InvoiceCreatePreviewCustomerDetailsTaxIDParams struct {
	// Type of the tax ID, one of `ad_nrt`, `ae_trn`, `al_tin`, `am_tin`, `ao_tin`, `ar_cuit`, `au_abn`, `au_acn`, `au_arn`, `au_wpn`, `aw_tin`, `az_tin`, `ba_tin`, `bb_tin`, `bd_bin`, `bf_ifu`, `bg_uic`, `bh_vat`, `bj_ifu`, `bo_tin`, `br_cnpj`, `br_cpf`, `bs_tin`, `bw_vat`, `by_tin`, `ca_bn`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `ca_qst`, `cd_nif`, `ch_uid`, `ch_vat`, `ci_vat`, `cl_tin`, `cm_niu`, `cn_tin`, `co_nit`, `cr_tin`, `cv_nif`, `cz_dic`, `de_stn`, `do_rcn`, `ec_ruc`, `eg_tin`, `es_cif`, `et_tin`, `eu_oss_vat`, `eu_vat`, `fo_vat`, `fr_siren`, `fr_siret`, `fr_spi`, `gb_vat`, `ge_vat`, `gh_tin`, `gi_tin`, `gn_nif`, `hk_br`, `hr_oib`, `hu_tin`, `ic_nif`, `id_npwp`, `il_vat`, `in_gst`, `is_kt`, `is_vat`, `it_cf`, `jp_cn`, `jp_rn`, `jp_trn`, `ke_pin`, `kg_tin`, `kh_tin`, `kr_brn`, `kz_bin`, `la_tin`, `li_uid`, `li_vat`, `lk_vat`, `ma_vat`, `md_cf`, `md_vat`, `me_pib`, `mk_vat`, `mr_nif`, `mu_vat`, `mx_rfc`, `my_frp`, `my_itn`, `my_sst`, `mz_nuit`, `ng_tin`, `no_vat`, `no_voec`, `np_pan`, `nz_bn`, `nz_gst`, `om_vat`, `pe_ruc`, `ph_tin`, `pl_nip`, `pt_nif`, `py_ruc`, `ro_tin`, `rs_pib`, `ru_inn`, `ru_kpp`, `sa_vat`, `sg_gst`, `sg_uen`, `si_tin`, `sm_coe`, `sn_ninea`, `sr_fin`, `sv_nit`, `th_vat`, `tj_tin`, `tr_tin`, `tt_bir`, `tt_vat`, `tw_vat`, `tz_vat`, `ua_vat`, `ug_tin`, `us_ein`, `uy_ruc`, `uz_tin`, `uz_vat`, `ve_rif`, `vn_tin`, `za_vat`, `zm_tin`, or `zw_tin`
	Type *string `form:"type" json:"type"`
	// Value of the tax ID.
	Value *string `form:"value" json:"value"`
}

// Details about the customer you want to invoice or overrides for an existing customer. If `automatic_tax` is enabled then one of `customer`, `customer_details`, `subscription`, or `schedule` must be set.
type InvoiceCreatePreviewCustomerDetailsParams struct {
	// The customer's address. Learn about [country-specific requirements for calculating tax](https://docs.stripe.com/invoicing/taxes?dashboard-or-api=dashboard#set-up-customer).
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The customer's shipping information. Appears on invoices emailed to this customer.
	Shipping *InvoiceCreatePreviewCustomerDetailsShippingParams `form:"shipping" json:"shipping,omitempty"`
	// Tax details about the customer.
	Tax *InvoiceCreatePreviewCustomerDetailsTaxParams `form:"tax" json:"tax,omitempty"`
	// The customer's tax exemption. One of `none`, `exempt`, or `reverse`.
	TaxExempt *string `form:"tax_exempt" json:"tax_exempt,omitempty"`
	// The customer's tax IDs.
	TaxIDs      []*InvoiceCreatePreviewCustomerDetailsTaxIDParams     `form:"tax_ids" json:"tax_ids,omitempty"`
	UnsetFields []InvoiceCreatePreviewCustomerDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewCustomerDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewCustomerDetailsParams.
type InvoiceCreatePreviewCustomerDetailsParamsUnsetField string

const (
	InvoiceCreatePreviewCustomerDetailsParamsUnsetFieldAddress   InvoiceCreatePreviewCustomerDetailsParamsUnsetField = "address"
	InvoiceCreatePreviewCustomerDetailsParamsUnsetFieldShipping  InvoiceCreatePreviewCustomerDetailsParamsUnsetField = "shipping"
	InvoiceCreatePreviewCustomerDetailsParamsUnsetFieldTaxExempt InvoiceCreatePreviewCustomerDetailsParamsUnsetField = "tax_exempt"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewCustomerDetailsParams) AddUnsetField(field InvoiceCreatePreviewCustomerDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Time span for the redeemed discount.
type InvoiceCreatePreviewDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreatePreviewDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceCreatePreviewDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type InvoiceCreatePreviewDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type InvoiceCreatePreviewDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *InvoiceCreatePreviewDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `subscription_service_cycle_anchor` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type InvoiceCreatePreviewDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *InvoiceCreatePreviewDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `now` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The coupons to redeem into discounts for the invoice preview. If not specified, inherits the discount from the subscription or customer. This works for both coupons directly applied to an invoice and coupons applied to a subscription. Pass an empty string to avoid inheriting any discounts.
type InvoiceCreatePreviewDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreatePreviewDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *InvoiceCreatePreviewDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Time span for the redeemed discount.
type InvoiceCreatePreviewInvoiceItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreatePreviewInvoiceItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceCreatePreviewInvoiceItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons to redeem into discounts for the invoice item in the preview.
type InvoiceCreatePreviewInvoiceItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreatePreviewInvoiceItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
type InvoiceCreatePreviewInvoiceItemPeriodParams struct {
	// The end of the period, which must be greater than or equal to the start. This value is inclusive.
	End *int64 `form:"end" json:"end"`
	// The start of the period. This value is inclusive.
	Start *int64 `form:"start" json:"start"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
type InvoiceCreatePreviewInvoiceItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to.
	Product *string `form:"product" json:"product"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// List of invoice items to add or update in the upcoming invoice preview (up to 250).
type InvoiceCreatePreviewInvoiceItemParams struct {
	// The integer amount in cents (or local equivalent) of previewed invoice item.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies). Only applicable to new invoice items.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// An arbitrary string which you can attach to the invoice item. The description is displayed in the invoice for easy tracking.
	Description *string `form:"description" json:"description,omitempty"`
	// Explicitly controls whether discounts apply to this invoice item. Defaults to true, except for negative invoice items.
	Discountable *bool `form:"discountable" json:"discountable,omitempty"`
	// The coupons to redeem into discounts for the invoice item in the preview.
	Discounts []*InvoiceCreatePreviewInvoiceItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The ID of the invoice item to update in preview. If not specified, a new invoice item will be added to the preview of the upcoming invoice.
	InvoiceItem *string `form:"invoiceitem" json:"invoiceitem,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
	Period *InvoiceCreatePreviewInvoiceItemPeriodParams `form:"period" json:"period,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
	PriceData *InvoiceCreatePreviewInvoiceItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Non-negative integer. The quantity of units for the invoice item. Use `quantity_decimal` instead to provide decimal precision. This field will be deprecated in favor of `quantity_decimal` in a future version.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// Non-negative decimal with at most 12 decimal places. The quantity of units for the invoice item.
	QuantityDecimal *decimal.Decimal `form:"quantity_decimal" json:"quantity_decimal,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// The tax rates that apply to the item. When set, any `default_tax_rates` do not apply to this item.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// The integer unit amount in cents (or local equivalent) of the charge to be applied to the upcoming invoice. This unit_amount will be multiplied by the quantity to get the full amount. If you want to apply a credit to the customer's account, pass a negative unit_amount.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal                                  `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
	UnsetFields       []InvoiceCreatePreviewInvoiceItemParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewInvoiceItemParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewInvoiceItemParams.
type InvoiceCreatePreviewInvoiceItemParamsUnsetField string

const (
	InvoiceCreatePreviewInvoiceItemParamsUnsetFieldDiscounts InvoiceCreatePreviewInvoiceItemParamsUnsetField = "discounts"
	InvoiceCreatePreviewInvoiceItemParamsUnsetFieldMetadata  InvoiceCreatePreviewInvoiceItemParamsUnsetField = "metadata"
	InvoiceCreatePreviewInvoiceItemParamsUnsetFieldTaxCode   InvoiceCreatePreviewInvoiceItemParamsUnsetField = "tax_code"
	InvoiceCreatePreviewInvoiceItemParamsUnsetFieldTaxRates  InvoiceCreatePreviewInvoiceItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewInvoiceItemParams) AddUnsetField(field InvoiceCreatePreviewInvoiceItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreatePreviewInvoiceItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type InvoiceCreatePreviewIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Use the `end` time of a given discount.
type InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentEndDiscountEndParams struct {
	// The ID of a specific discount.
	Discount *string `form:"discount" json:"discount"`
}

// Time span for the amendment starting from the `amendment_start`.
type InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to identify the end of the time range modified by the proposed change. If not supplied, the amendment is considered a point-in-time operation that only affects the exact timestamp at `amendment_start`, and a restricted set of attributes is supported on the amendment.
type InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentEndParams struct {
	// Use the `end` time of a given discount.
	DiscountEnd *InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentEndDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// Time span for the amendment starting from the `amendment_start`.
	Duration *InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the amendment to end. Must be after the `amendment_start`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select one of three ways to pass the `amendment_end`.
	Type *string `form:"type" json:"type"`
}

// Details of another amendment in the same array, immediately after which this amendment should begin.
type InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentStartAmendmentEndParams struct {
	// The position of the previous amendment in the `amendments` array after which this amendment should begin. Indexes start from 0 and must be less than the index of the current amendment in the array.
	Index *int64 `form:"index" json:"index"`
}

// Use the `end` time of a given discount.
type InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentStartDiscountEndParams struct {
	// The ID of a specific discount.
	Discount *string `form:"discount" json:"discount"`
}

// Details to identify the earliest timestamp where the proposed change should take effect.
type InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentStartParams struct {
	// Details of another amendment in the same array, immediately after which this amendment should begin.
	AmendmentEnd *InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentStartAmendmentEndParams `form:"amendment_end" json:"amendment_end,omitempty"`
	// Use the `end` time of a given discount.
	DiscountEnd *InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentStartDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// A precise Unix timestamp for the amendment to start.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select one of three ways to pass the `amendment_start`.
	Type *string `form:"type" json:"type"`
}

// Specify which subscription items the billing schedule applies to.
type InvoiceCreatePreviewScheduleDetailsAmendmentBillingSchedulesActionAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Actions to apply to the billing schedules.
type InvoiceCreatePreviewScheduleDetailsAmendmentBillingSchedulesActionParams struct {
	// Specify which subscription items the billing schedule applies to.
	AppliesTo []*InvoiceCreatePreviewScheduleDetailsAmendmentBillingSchedulesActionAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// Select the action.
	Type *string `form:"type" json:"type"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddDiscountEndParams struct {
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddSettingsServicePeriodAnchorConfigCustomParams struct {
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
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `amendment_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// Details of the discount to add.
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddParams struct {
	// The coupon code to redeem.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// An ID of an existing discount for a coupon that was already redeemed.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// The index, starting at 0, at which to position the new discount. When not supplied, Stripe defaults to appending the discount to the end of the `discounts` array.
	Index *int64 `form:"index" json:"index,omitempty"`
	// The promotion code to redeem.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Details of the discount to remove.
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionRemoveParams struct {
	// The coupon code to remove from the `discounts` array.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// The ID of a discount to remove from the `discounts` array.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// The ID of a promotion code to remove from the `discounts` array.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionSetSettingsServicePeriodAnchorConfigCustomParams struct {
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
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionSetSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionSetSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionSetSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionSetSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `amendment_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// Details of the discount to replace the existing discounts with.
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionSetParams struct {
	// The coupon code to replace the `discounts` array with.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// An ID of an existing discount to replace the `discounts` array with.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// An ID of an existing promotion code to replace the `discounts` array with.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionSetSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Changes to the coupons being redeemed or discounts being applied during the amendment time span.
type InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionParams struct {
	// Details of the discount to add.
	Add *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionAddParams `form:"add" json:"add,omitempty"`
	// Details of the discount to remove.
	Remove *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionRemoveParams `form:"remove" json:"remove,omitempty"`
	// Details of the discount to replace the existing discounts with.
	Set *InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionSetParams `form:"set" json:"set,omitempty"`
	// Determines the type of discount action.
	Type *string `form:"type" json:"type"`
}

// Time span for the redeemed discount.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `amendment_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The discounts applied to the item. Subscription item discounts are applied before subscription discounts.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// Options that configure the trial on the subscription item.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// Details of the subscription item to add. If an item with the same `price` exists, it will be replaced by this new item. Otherwise, it adds the new item.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddParams struct {
	// The discounts applied to the item. Subscription item discounts are applied before subscription discounts.
	Discounts []*InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates that apply to this subscription item. When set, the `default_tax_rates` on the subscription do not apply to this `subscription_item`.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// Options that configure the trial on the subscription item.
	Trial *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddTrialParams `form:"trial" json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Details of the subscription item to remove.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionRemoveParams struct {
	// ID of a price to remove.
	Price *string `form:"price" json:"price"`
}

// Time span for the redeemed discount.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `amendment_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// If an item with the `price` already exists, passing this will override the `discounts` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `discounts`.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// If an item with the `price` already exists, passing this will override the `trial` configuration on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `trial`.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// Details of the subscription item to replace the existing items with. If an item with the `set[price]` already exists, the `items` array is not cleared. Instead, all of the other `set` properties that are passed in this request will replace the existing values for the configuration item.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetParams struct {
	// If an item with the `price` already exists, passing this will override the `discounts` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `discounts`.
	Discounts []*InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// If an item with the `price` already exists, passing this will override the `metadata` on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price"`
	// If an item with the `price` already exists, passing this will override the quantity on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `quantity`.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// If an item with the `price` already exists, passing this will override the `tax_rates` array on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `tax_rates`.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// If an item with the `price` already exists, passing this will override the `trial` configuration on the subscription item that matches that price. Otherwise, the `items` array is cleared and a single new item is added with the supplied `trial`.
	Trial *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetTrialParams `form:"trial" json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Changes to the subscription items during the amendment time span.
type InvoiceCreatePreviewScheduleDetailsAmendmentItemActionParams struct {
	// Details of the subscription item to add. If an item with the same `price` exists, it will be replaced by this new item. Otherwise, it adds the new item.
	Add *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionAddParams `form:"add" json:"add,omitempty"`
	// Details of the subscription item to remove.
	Remove *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionRemoveParams `form:"remove" json:"remove,omitempty"`
	// Details of the subscription item to replace the existing items with. If an item with the `set[price]` already exists, the `items` array is not cleared. Instead, all of the other `set` properties that are passed in this request will replace the existing values for the configuration item.
	Set *InvoiceCreatePreviewScheduleDetailsAmendmentItemActionSetParams `form:"set" json:"set,omitempty"`
	// Determines the type of item action.
	Type *string `form:"type" json:"type"`
}

// Instructions for how to modify phase metadata
type InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParams struct {
	// Key-value pairs to add to schedule phase metadata. These values will merge with existing schedule phase metadata.
	Add map[string]string `form:"add" json:"add,omitempty"`
	// Keys to remove from schedule phase metadata.
	Remove []*string `form:"remove" json:"remove,omitempty"`
	// Key-value pairs to set as schedule phase metadata. Existing schedule phase metadata will be overwritten.
	Set map[string]string `form:"set" json:"set,omitempty"`
	// Select one of three ways to update phase-level `metadata` on subscription schedules.
	Type        *string                                                                      `form:"type" json:"type"`
	UnsetFields []InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParams.
type InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParamsUnsetField string

const (
	InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParamsUnsetFieldSet InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParamsUnsetField = "set"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParams) AddUnsetField(field InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details of the pause_collection behavior to apply to the amendment.
type InvoiceCreatePreviewScheduleDetailsAmendmentSetPauseCollectionSetParams struct {
	// The payment collection behavior for this subscription while paused.
	Behavior *string `form:"behavior" json:"behavior"`
}

// Defines how to pause collection for the underlying subscription throughout the duration of the amendment.
type InvoiceCreatePreviewScheduleDetailsAmendmentSetPauseCollectionParams struct {
	// Details of the pause_collection behavior to apply to the amendment.
	Set *InvoiceCreatePreviewScheduleDetailsAmendmentSetPauseCollectionSetParams `form:"set" json:"set,omitempty"`
	// Determines the type of the pause_collection amendment.
	Type *string `form:"type" json:"type"`
}

// Defines how the subscription should behave when a trial ends.
type InvoiceCreatePreviewScheduleDetailsAmendmentTrialSettingsEndBehaviorParams struct {
	// Configure how an opt-in following a paid trial is billed when using `billing_behavior: prorate_up_front`.
	ProrateUpFront *string `form:"prorate_up_front" json:"prorate_up_front,omitempty"`
}

// Settings related to subscription trials.
type InvoiceCreatePreviewScheduleDetailsAmendmentTrialSettingsParams struct {
	// Defines how the subscription should behave when a trial ends.
	EndBehavior *InvoiceCreatePreviewScheduleDetailsAmendmentTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior,omitempty"`
}

// Changes to apply to the phases of the subscription schedule, in the order provided.
type InvoiceCreatePreviewScheduleDetailsAmendmentParams struct {
	// Details to identify the end of the time range modified by the proposed change. If not supplied, the amendment is considered a point-in-time operation that only affects the exact timestamp at `amendment_start`, and a restricted set of attributes is supported on the amendment.
	AmendmentEnd *InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentEndParams `form:"amendment_end" json:"amendment_end,omitempty"`
	// Details to identify the earliest timestamp where the proposed change should take effect.
	AmendmentStart *InvoiceCreatePreviewScheduleDetailsAmendmentAmendmentStartParams `form:"amendment_start" json:"amendment_start"`
	// For point-in-time amendments (having no `amendment_end`), this attribute lets you set or remove whether the subscription's billing cycle anchor is reset at the `amendment_start` timestamp. For time-span based amendments (having both `amendment_start` and `amendment_end`), the only value valid is `automatic`, which removes any previously configured billing cycle anchor resets scheduled to occur during the window of time spanned by the amendment.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Actions to apply to the billing schedules.
	BillingSchedulesActions []*InvoiceCreatePreviewScheduleDetailsAmendmentBillingSchedulesActionParams `form:"billing_schedules_actions" json:"billing_schedules_actions,omitempty"`
	// Changes to the coupons being redeemed or discounts being applied during the amendment time span.
	DiscountActions []*InvoiceCreatePreviewScheduleDetailsAmendmentDiscountActionParams `form:"discount_actions" json:"discount_actions,omitempty"`
	// Configures how the subscription schedule handles billing for phase transitions.
	EffectiveAt *string `form:"effective_at" json:"effective_at,omitempty"`
	// Changes to the subscription items during the amendment time span.
	ItemActions []*InvoiceCreatePreviewScheduleDetailsAmendmentItemActionParams `form:"item_actions" json:"item_actions,omitempty"`
	// Instructions for how to modify phase metadata
	MetadataActions []*InvoiceCreatePreviewScheduleDetailsAmendmentMetadataActionParams `form:"metadata_actions" json:"metadata_actions,omitempty"`
	// Changes to how Stripe handles prorations during the amendment time span. Affects if and how prorations are created when a future phase starts. In cases where the amendment changes the currently active phase, it is used to determine whether or how to prorate now, at the time of the request. Also supported as a point-in-time operation when `amendment_end` is `null`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// Defines how to pause collection for the underlying subscription throughout the duration of the amendment.
	SetPauseCollection *InvoiceCreatePreviewScheduleDetailsAmendmentSetPauseCollectionParams `form:"set_pause_collection" json:"set_pause_collection,omitempty"`
	// Ends the subscription schedule early as dictated by either the accompanying amendment's start or end.
	SetScheduleEnd *string `form:"set_schedule_end" json:"set_schedule_end,omitempty"`
	// Settings related to subscription trials.
	TrialSettings *InvoiceCreatePreviewScheduleDetailsAmendmentTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
}

// Configure behavior for flexible billing mode.
type InvoiceCreatePreviewScheduleDetailsBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type InvoiceCreatePreviewScheduleDetailsBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *InvoiceCreatePreviewScheduleDetailsBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// Configure billing schedule differently for individual subscription items.
type InvoiceCreatePreviewScheduleDetailsBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Specifies the billing period.
type InvoiceCreatePreviewScheduleDetailsBillingScheduleBillUntilDurationParams struct {
	// Specifies billing duration. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
type InvoiceCreatePreviewScheduleDetailsBillingScheduleBillUntilParams struct {
	// Specifies the billing period.
	Duration *InvoiceCreatePreviewScheduleDetailsBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// The end date of the billing schedule.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
	Type *string `form:"type" json:"type"`
}

// Sets the billing schedules for the subscription schedule.
type InvoiceCreatePreviewScheduleDetailsBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*InvoiceCreatePreviewScheduleDetailsBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
	BillUntil *InvoiceCreatePreviewScheduleDetailsBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// Object representing the subscription schedule's default settings.
type InvoiceCreatePreviewScheduleDetailsDefaultSettingsParams struct {
	// Configures how the subscription schedule handles billing for phase transitions.
	PhaseEffectiveAt *string `form:"phase_effective_at" json:"phase_effective_at,omitempty"`
}

// When to pause the subscription.
type InvoiceCreatePreviewScheduleDetailsPauseSchedulePausePauseAtParams struct {
	// The Unix timestamp at which to pause the subscription. Required when `type` is `timestamp`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// When to pause the subscription. Use `now` to pause immediately or `timestamp` to pause at a specific time.
	Type *string `form:"type" json:"type"`
}

// Controls whether to collect metered usage accrued up to the pause date.
type InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseSettingsBillForOutstandingUsageThroughParams struct {
	// Determines whether to collect metered usage accrued up to the pause date. When adding a pause schedule, defaults to `pause_at`. On updates, the existing value is preserved if not provided.
	Type *string `form:"type" json:"type,omitempty"`
}

// Controls how unused time on subscription items is credited when pausing.
type InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseSettingsBillForUnusedTimeFromParams struct {
	// Determines which point in the billing period unused time is credited from. When adding a pause schedule, defaults to `pause_at`. On updates, the existing value is preserved if not provided.
	Type *string `form:"type" json:"type,omitempty"`
}

// Controls what to bill for when pausing the subscription.
type InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseSettingsBillForParams struct {
	// Controls whether to collect metered usage accrued up to the pause date.
	OutstandingUsageThrough *InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseSettingsBillForOutstandingUsageThroughParams `form:"outstanding_usage_through" json:"outstanding_usage_through,omitempty"`
	// Controls how unused time on subscription items is credited when pausing.
	UnusedTimeFrom *InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseSettingsBillForUnusedTimeFromParams `form:"unused_time_from" json:"unused_time_from,omitempty"`
}

// Settings controlling billing behavior during the pause.
type InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseSettingsParams struct {
	// Controls what to bill for when pausing the subscription.
	BillFor *InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseSettingsBillForParams `form:"bill_for" json:"bill_for,omitempty"`
	// Determines whether to generate an invoice for outstanding amounts when pausing. When adding a pause schedule, defaults to `pending_invoice_item`. On updates, the existing value is preserved if not provided.
	InvoicingBehavior *string `form:"invoicing_behavior" json:"invoicing_behavior,omitempty"`
	// The pause type. Currently only `subscription` is supported.
	Type *string `form:"type" json:"type,omitempty"`
}

// Configuration for when and how the subscription pauses.
type InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseParams struct {
	// When to pause the subscription.
	PauseAt *InvoiceCreatePreviewScheduleDetailsPauseSchedulePausePauseAtParams `form:"pause_at" json:"pause_at,omitempty"`
	// Settings controlling billing behavior during the pause.
	Settings *InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The duration after which to resume the subscription. Required when `type` is `duration`.
type InvoiceCreatePreviewScheduleDetailsPauseScheduleResumeResumeAtDurationParams struct {
	// The time unit for the resume duration. One of `day`, `week`, `month`, or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals after which the subscription resumes.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// When to resume the subscription.
type InvoiceCreatePreviewScheduleDetailsPauseScheduleResumeResumeAtParams struct {
	// The duration after which to resume the subscription. Required when `type` is `duration`.
	Duration *InvoiceCreatePreviewScheduleDetailsPauseScheduleResumeResumeAtDurationParams `form:"duration" json:"duration,omitempty"`
	// The Unix timestamp at which to resume the subscription. Required when `type` is `timestamp`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// When to resume the subscription. Use `now` to resume immediately, `duration` to resume after a set duration, or `timestamp` to resume at a specific time.
	Type *string `form:"type" json:"type"`
}

// Settings controlling how the subscription resumes.
type InvoiceCreatePreviewScheduleDetailsPauseScheduleResumeSettingsParams struct {
	// Controls the billing cycle anchor when the subscription resumes. When adding a pause schedule, defaults to `resume_at`. On updates, the existing value is preserved if not provided.
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Controls whether Stripe attempts payment on the resumption invoice and how payment affects the subscription's status. When adding a pause schedule, defaults to `resume_on_payment_success`. On updates, the existing value is preserved if not provided.
	PaymentBehavior *string `form:"payment_behavior" json:"payment_behavior,omitempty"`
	// Determines how to handle prorations when the subscription resumes. When adding a pause schedule, defaults to `create_prorations`. On updates, the existing value is preserved if not provided.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
}

// Configuration for when and how the subscription resumes.
type InvoiceCreatePreviewScheduleDetailsPauseScheduleResumeParams struct {
	// When to resume the subscription.
	ResumeAt *InvoiceCreatePreviewScheduleDetailsPauseScheduleResumeResumeAtParams `form:"resume_at" json:"resume_at,omitempty"`
	// Settings controlling how the subscription resumes.
	Settings *InvoiceCreatePreviewScheduleDetailsPauseScheduleResumeSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The subscription's pause behavior and optional resume behavior. You can provide one entry. Include its `key` to update an existing pause schedule. Omit `pause_schedules` to leave the existing schedule unchanged, or pass an empty string (`""`) to clear it.
type InvoiceCreatePreviewScheduleDetailsPauseScheduleParams struct {
	// A unique identifier for this pause schedule entry.
	Key *string `form:"key" json:"key,omitempty"`
	// Configuration for when and how the subscription pauses.
	Pause *InvoiceCreatePreviewScheduleDetailsPauseSchedulePauseParams `form:"pause" json:"pause,omitempty"`
	// Configuration for when and how the subscription resumes.
	Resume      *InvoiceCreatePreviewScheduleDetailsPauseScheduleResumeParams      `form:"resume" json:"resume,omitempty"`
	UnsetFields []InvoiceCreatePreviewScheduleDetailsPauseScheduleParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewScheduleDetailsPauseScheduleParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewScheduleDetailsPauseScheduleParams.
type InvoiceCreatePreviewScheduleDetailsPauseScheduleParamsUnsetField string

const (
	InvoiceCreatePreviewScheduleDetailsPauseScheduleParamsUnsetFieldResume InvoiceCreatePreviewScheduleDetailsPauseScheduleParamsUnsetField = "resume"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewScheduleDetailsPauseScheduleParams) AddUnsetField(field InvoiceCreatePreviewScheduleDetailsPauseScheduleParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Time span for the redeemed discount.
type InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons to redeem into discounts for the item.
type InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// End of the invoice item period.
type InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemPeriodEndParams struct {
	// A precise Unix timestamp for the end of the invoice item period. Must be greater than or equal to `period.start`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select how to calculate the end of the invoice item period.
	Type *string `form:"type" json:"type"`
}

// Start of the invoice item period.
type InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemPeriodStartParams struct {
	// A precise Unix timestamp for the start of the invoice item period. Must be less than or equal to `period.end`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select how to calculate the start of the invoice item period.
	Type *string `form:"type" json:"type"`
}

// The period associated with this invoice item. If not set, `period.start.type` defaults to `max_item_period_start` and `period.end.type` defaults to `min_item_period_end`.
type InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemPeriodParams struct {
	// End of the invoice item period.
	End *InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemPeriodEndParams `form:"end" json:"end"`
	// Start of the invoice item period.
	Start *InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemPeriodStartParams `form:"start" json:"start"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
type InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to.
	Product *string `form:"product" json:"product"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge or a negative integer representing the amount to credit to the customer.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// A list of prices and quantities that will generate invoice items appended to the next invoice for this phase. You may pass up to 20 items.
type InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParams struct {
	// Controls whether discounts apply to this invoice item. Defaults to true if no value is provided.
	Discountable *bool `form:"discountable" json:"discountable,omitempty"`
	// The coupons to redeem into discounts for the item.
	Discounts []*InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The period associated with this invoice item. If not set, `period.start.type` defaults to `max_item_period_start` and `period.end.type` defaults to `min_item_period_end`.
	Period *InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemPeriodParams `form:"period" json:"period,omitempty"`
	// The ID of the price object. One of `price` or `price_data` is required.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. One of `price` or `price_data` is required.
	PriceData *InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item. Defaults to 1.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates which apply to the item. When set, the `default_tax_rates` do not apply to this item.
	TaxRates    []*string                                                                `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParams.
type InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParamsUnsetField string

const (
	InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParamsUnsetFieldTaxRates InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParams) AddUnsetField(field InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type InvoiceCreatePreviewScheduleDetailsPhaseAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Automatic tax settings for this phase.
type InvoiceCreatePreviewScheduleDetailsPhaseAutomaticTaxParams struct {
	// Enabled automatic tax calculation which will automatically compute tax rates on all invoices generated by the subscription.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *InvoiceCreatePreviewScheduleDetailsPhaseAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
type InvoiceCreatePreviewScheduleDetailsPhaseBillingThresholdsParams struct {
	// Monetary threshold that triggers the subscription to advance to a new billing period
	AmountGTE *int64 `form:"amount_gte" json:"amount_gte,omitempty"`
	// Indicates if the `billing_cycle_anchor` should be reset when a threshold is reached. If true, `billing_cycle_anchor` will be updated to the date/time the threshold was last reached; otherwise, the value will remain unchanged.
	ResetBillingCycleAnchor *bool `form:"reset_billing_cycle_anchor" json:"reset_billing_cycle_anchor,omitempty"`
}

// Time span for the redeemed discount.
type InvoiceCreatePreviewScheduleDetailsPhaseDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreatePreviewScheduleDetailsPhaseDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceCreatePreviewScheduleDetailsPhaseDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type InvoiceCreatePreviewScheduleDetailsPhaseDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type InvoiceCreatePreviewScheduleDetailsPhaseDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *InvoiceCreatePreviewScheduleDetailsPhaseDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type InvoiceCreatePreviewScheduleDetailsPhaseDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *InvoiceCreatePreviewScheduleDetailsPhaseDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `phase_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The coupons to redeem into discounts for the schedule phase. If not specified, inherits the discount from the subscription's customer. Pass an empty string to avoid inheriting any discounts.
type InvoiceCreatePreviewScheduleDetailsPhaseDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreatePreviewScheduleDetailsPhaseDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *InvoiceCreatePreviewScheduleDetailsPhaseDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The number of intervals the phase should last. If set, `end_date` must not be set.
type InvoiceCreatePreviewScheduleDetailsPhaseDurationParams struct {
	// Specifies phase duration. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// All invoices will be billed using the specified settings.
type InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParams struct {
	// The account tax IDs associated with this phase of the subscription schedule. Will be set on invoices generated by this phase of the subscription schedule.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// Number of days within which a customer must pay invoices generated by this subscription schedule. This value will be `null` for subscription schedules where `billing=charge_automatically`.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer      *InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsIssuerParams      `form:"issuer" json:"issuer,omitempty"`
	UnsetFields []InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParams.
type InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParamsUnsetField string

const (
	InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParamsUnsetFieldAccountTaxIDs InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParamsUnsetField = "account_tax_ids"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParams) AddUnsetField(field InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
type InvoiceCreatePreviewScheduleDetailsPhaseItemBillingThresholdsParams struct {
	// Number of units that meets the billing threshold to advance the subscription to a new billing period (e.g., it takes 10 $5 units to meet a $50 [monetary threshold](https://docs.stripe.com/api/subscriptions/update#update_subscription-billing_thresholds-amount_gte))
	UsageGTE *int64 `form:"usage_gte" json:"usage_gte"`
}

// Time span for the redeemed discount.
type InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `inherit` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `phase_start` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The coupons to redeem into discounts for the subscription item.
type InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The recurring components of a price such as `interval` and `interval_count`.
type InvoiceCreatePreviewScheduleDetailsPhaseItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
type InvoiceCreatePreviewScheduleDetailsPhaseItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to.
	Product *string `form:"product" json:"product"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *InvoiceCreatePreviewScheduleDetailsPhaseItemPriceDataRecurringParams `form:"recurring" json:"recurring"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// Options that configure the trial on the subscription item.
type InvoiceCreatePreviewScheduleDetailsPhaseItemTrialParams struct {
	// List of price IDs which, if present on the subscription following a paid trial, constitute opting-in to the paid trial. Currently only supports at most 1 price ID.
	ConvertsTo []*string `form:"converts_to" json:"converts_to,omitempty"`
	// Determines the type of trial for this item.
	Type *string `form:"type" json:"type"`
}

// List of configuration items, each with an attached price, to apply during this phase of the subscription schedule.
type InvoiceCreatePreviewScheduleDetailsPhaseItemParams struct {
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
	BillingThresholds *InvoiceCreatePreviewScheduleDetailsPhaseItemBillingThresholdsParams `form:"billing_thresholds" json:"billing_thresholds,omitempty"`
	// The coupons to redeem into discounts for the subscription item.
	Discounts []*InvoiceCreatePreviewScheduleDetailsPhaseItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to a configuration item. Metadata on a configuration item will update the underlying subscription item's `metadata` when the phase is entered, adding new keys and replacing existing keys. Individual keys in the subscription item's `metadata` can be unset by posting an empty value to them in the configuration item's `metadata`. To unset all keys in the subscription item's `metadata`, update the subscription item directly or unset every key individually from the configuration item's `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The plan ID to subscribe to. You may specify the same ID in `plan` and `price`.
	Plan *string `form:"plan" json:"plan,omitempty"`
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
	PriceData *InvoiceCreatePreviewScheduleDetailsPhaseItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for the given price. Can be set only if the price's `usage_type` is `licensed` and not `metered`.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// A list of [Tax Rate](https://docs.stripe.com/api/tax_rates) ids. These Tax Rates will override the [`default_tax_rates`](https://docs.stripe.com/api/subscriptions/create#create_subscription-default_tax_rates) on the Subscription. When updating, pass an empty string to remove previously-defined tax rates.
	TaxRates []*string `form:"tax_rates" json:"tax_rates,omitempty"`
	// Options that configure the trial on the subscription item.
	Trial *InvoiceCreatePreviewScheduleDetailsPhaseItemTrialParams `form:"trial" json:"trial,omitempty"`
	// The ID of the trial offer to apply to the configuration item.
	TrialOffer  *string                                                        `form:"trial_offer" json:"trial_offer,omitempty"`
	UnsetFields []InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewScheduleDetailsPhaseItemParams.
type InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetField string

const (
	InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetFieldBillingThresholds InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetField = "billing_thresholds"
	InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetFieldDiscounts         InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetField = "discounts"
	InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetFieldTaxRates          InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewScheduleDetailsPhaseItemParams) AddUnsetField(field InvoiceCreatePreviewScheduleDetailsPhaseItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreatePreviewScheduleDetailsPhaseItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
type InvoiceCreatePreviewScheduleDetailsPhasePauseCollectionParams struct {
	// The payment collection behavior for this subscription while paused.
	Behavior *string `form:"behavior" json:"behavior"`
}

// The data with which to automatically create a Transfer for each of the associated subscription's invoices.
type InvoiceCreatePreviewScheduleDetailsPhaseTransferDataParams struct {
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the destination account. By default, the entire amount is transferred to the destination.
	AmountPercent *float64 `form:"amount_percent" json:"amount_percent,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// Defines how the subscription should behave when a trial ends.
type InvoiceCreatePreviewScheduleDetailsPhaseTrialSettingsEndBehaviorParams struct {
	// Configure how an opt-in following a paid trial is billed when using `billing_behavior: prorate_up_front`.
	ProrateUpFront *string `form:"prorate_up_front" json:"prorate_up_front,omitempty"`
}

// Settings related to subscription trials.
type InvoiceCreatePreviewScheduleDetailsPhaseTrialSettingsParams struct {
	// Defines how the subscription should behave when a trial ends.
	EndBehavior *InvoiceCreatePreviewScheduleDetailsPhaseTrialSettingsEndBehaviorParams `form:"end_behavior" json:"end_behavior,omitempty"`
}

// List representing phases of the subscription schedule. Each phase can be customized to have different durations, plans, and coupons. If there are multiple phases, the `end_date` of one phase will always equal the `start_date` of the next phase.
type InvoiceCreatePreviewScheduleDetailsPhaseParams struct {
	// A list of prices and quantities that will generate invoice items appended to the next invoice for this phase. You may pass up to 20 items.
	AddInvoiceItems []*InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParams `form:"add_invoice_items" json:"add_invoice_items,omitempty"`
	// A non-negative decimal between 0 and 100, with at most two decimal places. This represents the percentage of the subscription invoice total that will be transferred to the application owner's Stripe account. The request must be made by a platform account on a connected account in order to set an application fee percentage. For more information, see the application fees [documentation](https://stripe.com/docs/connect/subscriptions#collecting-fees-on-subscriptions).
	ApplicationFeePercent *float64 `form:"application_fee_percent" json:"application_fee_percent,omitempty"`
	// Automatic tax settings for this phase.
	AutomaticTax *InvoiceCreatePreviewScheduleDetailsPhaseAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Can be set to `phase_start` to set the anchor to the start of the phase or `automatic` to automatically change it if needed. Cannot be set to `phase_start` if this phase specifies a trial. For more information, see the billing cycle [documentation](https://docs.stripe.com/billing/subscriptions/billing-cycle).
	BillingCycleAnchor *string `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
	BillingThresholds *InvoiceCreatePreviewScheduleDetailsPhaseBillingThresholdsParams `form:"billing_thresholds" json:"billing_thresholds,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay the underlying subscription at the end of each billing cycle using the default source attached to the customer. When sending an invoice, Stripe will email your customer an invoice with payment instructions and mark the subscription as `active`. Defaults to `charge_automatically` on creation.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// ID of the default payment method for the subscription schedule. It must belong to the customer associated with the subscription schedule. If not set, invoices will use the default payment method in the customer's invoice settings.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// A list of [Tax Rate](https://docs.stripe.com/api/tax_rates) ids. These Tax Rates will set the Subscription's [`default_tax_rates`](https://docs.stripe.com/api/subscriptions/create#create_subscription-default_tax_rates), which means they will be the Invoice's [`default_tax_rates`](https://docs.stripe.com/api/invoices/create#create_invoice-default_tax_rates) for any Invoices issued by the Subscription during this Phase.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// Subscription description, meant to be displayable to the customer. Use this field to optionally store an explanation of the subscription for rendering in Stripe surfaces and certain local payment methods UIs.
	Description *string `form:"description" json:"description,omitempty"`
	// The coupons to redeem into discounts for the schedule phase. If not specified, inherits the discount from the subscription's customer. Pass an empty string to avoid inheriting any discounts.
	Discounts []*InvoiceCreatePreviewScheduleDetailsPhaseDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The number of intervals the phase should last. If set, `end_date` must not be set.
	Duration *InvoiceCreatePreviewScheduleDetailsPhaseDurationParams `form:"duration" json:"duration,omitempty"`
	// Configures how the subscription schedule handles billing for phase transitions.
	EffectiveAt *string `form:"effective_at" json:"effective_at,omitempty"`
	// The date at which this phase of the subscription schedule ends. If set, `duration` must not be set.
	EndDate    *int64 `form:"end_date" json:"end_date,omitempty"`
	EndDateNow *bool  `form:"-"` // See custom AppendTo
	// All invoices will be billed using the specified settings.
	InvoiceSettings *InvoiceCreatePreviewScheduleDetailsPhaseInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// List of configuration items, each with an attached price, to apply during this phase of the subscription schedule.
	Items []*InvoiceCreatePreviewScheduleDetailsPhaseItemParams `form:"items" json:"items"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to a phase. Metadata on a schedule's phase will update the underlying subscription's `metadata` when the phase is entered, adding new keys and replacing existing keys in the subscription's `metadata`. Individual keys in the subscription's `metadata` can be unset by posting an empty value to them in the phase's `metadata`. To unset all keys in the subscription's `metadata`, update the subscription directly or unset every key individually from the phase's `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The account on behalf of which to charge, for each of the associated subscription's invoices.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
	PauseCollection *InvoiceCreatePreviewScheduleDetailsPhasePauseCollectionParams `form:"pause_collection" json:"pause_collection,omitempty"`
	// Controls whether the subscription schedule should create [prorations](https://docs.stripe.com/billing/subscriptions/prorations) when transitioning to this phase if there is a difference in billing configuration. It's different from the request-level [proration_behavior](https://docs.stripe.com/api/subscription_schedules/update#update_subscription_schedule-proration_behavior) parameter which controls what happens if the update request affects the billing configuration (item price, quantity, etc.) of the current phase.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// The date at which this phase of the subscription schedule starts or `now`. Must be set on the first phase. Prefer to specify `now` over an explicit timestamp when appropriate to avoid unexpected behavior due to request delays or clock skew resulting in the phase being slightly backdated or postdated.
	StartDate    *int64 `form:"start_date" json:"start_date,omitempty"`
	StartDateNow *bool  `form:"-"` // See custom AppendTo
	// The data with which to automatically create a Transfer for each of the associated subscription's invoices.
	TransferData *InvoiceCreatePreviewScheduleDetailsPhaseTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	// If set to true the entire phase is counted as a trial and the customer will not be charged for any fees.
	Trial *bool `form:"trial" json:"trial,omitempty"`
	// Specify trial behavior when crossing phase boundaries
	TrialContinuation *string `form:"trial_continuation" json:"trial_continuation,omitempty"`
	// Sets the phase to trialing from the start date to this date. Must be within the phase. When previewing an update, if combined with `trial=true`, it must match the phase end date.
	TrialEnd    *int64 `form:"trial_end" json:"trial_end,omitempty"`
	TrialEndNow *bool  `form:"-"` // See custom AppendTo
	// Settings related to subscription trials.
	TrialSettings *InvoiceCreatePreviewScheduleDetailsPhaseTrialSettingsParams `form:"trial_settings" json:"trial_settings,omitempty"`
	UnsetFields   []InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetField   `form:"-" json:"-"`
}

// InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewScheduleDetailsPhaseParams.
type InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetField string

const (
	InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetFieldBillingThresholds InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetField = "billing_thresholds"
	InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetFieldDefaultTaxRates   InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetField = "default_tax_rates"
	InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetFieldDescription       InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetField = "description"
	InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetFieldDiscounts         InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetField = "discounts"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewScheduleDetailsPhaseParams) AddUnsetField(field InvoiceCreatePreviewScheduleDetailsPhaseParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreatePreviewScheduleDetailsPhaseParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// AppendTo implements custom encoding logic for InvoiceCreatePreviewScheduleDetailsPhaseParams.
func (p *InvoiceCreatePreviewScheduleDetailsPhaseParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.EndDateNow) {
		body.Add(form.FormatKey(append(keyParts, "end_date")), "now")
	}
	if BoolValue(p.StartDateNow) {
		body.Add(form.FormatKey(append(keyParts, "start_date")), "now")
	}
	if BoolValue(p.TrialEndNow) {
		body.Add(form.FormatKey(append(keyParts, "trial_end")), "now")
	}
}

// End the prebilled period when a specified amendment ends.
type InvoiceCreatePreviewScheduleDetailsPrebillingBillUntilAmendmentEndParams struct {
	// The position of the amendment in the `amendments` array at which prebilling should end. Indexes start from 0 and must be less than the total number of supplied amendments.
	Index *int64 `form:"index" json:"index"`
}

// Time span for prebilling, starting from `bill_from`.
type InvoiceCreatePreviewScheduleDetailsPrebillingBillUntilDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// The end of the prebilled time period.
type InvoiceCreatePreviewScheduleDetailsPrebillingBillUntilParams struct {
	// End the prebilled period when a specified amendment ends.
	AmendmentEnd *InvoiceCreatePreviewScheduleDetailsPrebillingBillUntilAmendmentEndParams `form:"amendment_end" json:"amendment_end,omitempty"`
	// Time span for prebilling, starting from `bill_from`.
	Duration *InvoiceCreatePreviewScheduleDetailsPrebillingBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// End the prebilled period at a precise integer timestamp, starting from the Unix epoch.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Select one of several ways to pass the `bill_until` value.
	Type *string `form:"type" json:"type"`
}

// Provide any time periods to bill in advance.
type InvoiceCreatePreviewScheduleDetailsPrebillingParams struct {
	// The end of the prebilled time period.
	BillUntil *InvoiceCreatePreviewScheduleDetailsPrebillingBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
	// This is used to determine the number of billing cycles to prebill.
	Iterations *int64 `form:"iterations" json:"iterations,omitempty"`
}

// The schedule creation or modification params to apply as a preview. Cannot be used with `subscription` or `subscription_` prefixed fields.
type InvoiceCreatePreviewScheduleDetailsParams struct {
	// Changes to apply to the phases of the subscription schedule, in the order provided.
	Amendments []*InvoiceCreatePreviewScheduleDetailsAmendmentParams `form:"amendments" json:"amendments,omitempty"`
	// Configures when the subscription schedule generates prorations for phase transitions. Possible values are `prorate_on_next_phase` or `prorate_up_front` with the default being `prorate_on_next_phase`. `prorate_on_next_phase` will apply phase changes and generate prorations at transition time. `prorate_up_front` will bill for all phases within the current billing cycle up front.
	BillingBehavior *string `form:"billing_behavior" json:"billing_behavior,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *InvoiceCreatePreviewScheduleDetailsBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// Sets the billing schedules for the subscription schedule.
	BillingSchedules []*InvoiceCreatePreviewScheduleDetailsBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// Object representing the subscription schedule's default settings.
	DefaultSettings *InvoiceCreatePreviewScheduleDetailsDefaultSettingsParams `form:"default_settings" json:"default_settings,omitempty"`
	// Behavior of the subscription schedule and underlying subscription when it ends. Possible values are `release` or `cancel` with the default being `release`. `release` will end the subscription schedule and keep the underlying subscription running. `cancel` will end the subscription schedule and cancel the underlying subscription.
	EndBehavior *string `form:"end_behavior" json:"end_behavior,omitempty"`
	// The subscription's pause behavior and optional resume behavior. You can provide one entry. Include its `key` to update an existing pause schedule. Omit `pause_schedules` to leave the existing schedule unchanged, or pass an empty string (`""`) to clear it.
	PauseSchedules []*InvoiceCreatePreviewScheduleDetailsPauseScheduleParams `form:"pause_schedules" json:"pause_schedules,omitempty"`
	// List representing phases of the subscription schedule. Each phase can be customized to have different durations, plans, and coupons. If there are multiple phases, the `end_date` of one phase will always equal the `start_date` of the next phase.
	Phases []*InvoiceCreatePreviewScheduleDetailsPhaseParams `form:"phases" json:"phases,omitempty"`
	// Provide any time periods to bill in advance.
	Prebilling []*InvoiceCreatePreviewScheduleDetailsPrebillingParams `form:"prebilling" json:"prebilling,omitempty"`
	// In cases where the `schedule_details` params update the currently active phase, specifies if and how to prorate at the time of the request.
	ProrationBehavior *string                                               `form:"proration_behavior" json:"proration_behavior,omitempty"`
	UnsetFields       []InvoiceCreatePreviewScheduleDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewScheduleDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewScheduleDetailsParams.
type InvoiceCreatePreviewScheduleDetailsParamsUnsetField string

const (
	InvoiceCreatePreviewScheduleDetailsParamsUnsetFieldBillingSchedules InvoiceCreatePreviewScheduleDetailsParamsUnsetField = "billing_schedules"
	InvoiceCreatePreviewScheduleDetailsParamsUnsetFieldPauseSchedules   InvoiceCreatePreviewScheduleDetailsParamsUnsetField = "pause_schedules"
	InvoiceCreatePreviewScheduleDetailsParamsUnsetFieldPrebilling       InvoiceCreatePreviewScheduleDetailsParamsUnsetField = "prebilling"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewScheduleDetailsParams) AddUnsetField(field InvoiceCreatePreviewScheduleDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// For new subscriptions, a future timestamp to anchor the subscription's [billing cycle](https://docs.stripe.com/subscriptions/billing-cycle). This is used to determine the date of the first full invoice, and, for plans with `month` or `year` intervals, the day of the month for subsequent invoices. For existing subscriptions, the value can only be set to `now` or `unchanged`.
type InvoiceCreatePreviewSubscriptionDetailsBillingCycleAnchorParams struct {
	// A Unix timestamp to use as the subscription's billing cycle anchor in the preview. For a new subscription, the timestamp must be in the future. For an existing subscription, the timestamp must be within one price interval of the current time. If the existing subscription has multiple items, Stripe considers the smallest interval among the recurring prices in the preview. Only valid when `type` is `timestamp`.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Determines how the subscription's billing cycle anchor behaves for the invoice preview.
	Type *string `form:"type" json:"type"`
}

// Configure behavior for flexible billing mode.
type InvoiceCreatePreviewSubscriptionDetailsBillingModeFlexibleParams struct {
	// Controls how invoices and invoice items display proration amounts and discount amounts.
	ProrationDiscounts *string `form:"proration_discounts" json:"proration_discounts,omitempty"`
}

// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
type InvoiceCreatePreviewSubscriptionDetailsBillingModeParams struct {
	// Configure behavior for flexible billing mode.
	Flexible *InvoiceCreatePreviewSubscriptionDetailsBillingModeFlexibleParams `form:"flexible" json:"flexible,omitempty"`
	// Controls the calculation and orchestration of prorations and invoices for subscriptions. If no value is passed, the default is `flexible`.
	Type *string `form:"type" json:"type"`
}

// Configure billing schedule differently for individual subscription items.
type InvoiceCreatePreviewSubscriptionDetailsBillingScheduleAppliesToParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
	// Controls which subscription items the billing schedule applies to.
	Type *string `form:"type" json:"type"`
}

// Specifies the billing period.
type InvoiceCreatePreviewSubscriptionDetailsBillingScheduleBillUntilDurationParams struct {
	// Specifies billing duration. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The multiplier applied to the interval.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
type InvoiceCreatePreviewSubscriptionDetailsBillingScheduleBillUntilParams struct {
	// Specifies the billing period.
	Duration *InvoiceCreatePreviewSubscriptionDetailsBillingScheduleBillUntilDurationParams `form:"duration" json:"duration,omitempty"`
	// The end date of the billing schedule.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// Describes how the billing schedule will determine the end date. Either `duration` or `timestamp`.
	Type *string `form:"type" json:"type"`
}

// Sets the billing schedules for the subscription.
type InvoiceCreatePreviewSubscriptionDetailsBillingScheduleParams struct {
	// Configure billing schedule differently for individual subscription items.
	AppliesTo []*InvoiceCreatePreviewSubscriptionDetailsBillingScheduleAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// The end date for the billing schedule. You must not set this earlier than current period end for every applicable subscription item.
	BillUntil *InvoiceCreatePreviewSubscriptionDetailsBillingScheduleBillUntilParams `form:"bill_until" json:"bill_until,omitempty"`
	// Specify a key for the billing schedule. Must be unique to this field, alphanumeric, and up to 200 characters. If not provided, a unique key will be generated.
	Key *string `form:"key" json:"key,omitempty"`
}

// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
type InvoiceCreatePreviewSubscriptionDetailsItemBillingThresholdsParams struct {
	// Number of units that meets the billing threshold to advance the subscription to a new billing period (e.g., it takes 10 $5 units to meet a $50 [monetary threshold](https://docs.stripe.com/api/subscriptions/update#update_subscription-billing_thresholds-amount_gte))
	UsageGTE *int64 `form:"usage_gte" json:"usage_gte"`
}

// The trial offer to apply to this subscription item.
type InvoiceCreatePreviewSubscriptionDetailsItemCurrentTrialParams struct {
	// Unix timestamp representing the end of the trial offer period. Required when the trial offer has `duration.type=timestamp`. Cannot be specified when `duration.type=relative`.
	TrialEnd *int64 `form:"trial_end" json:"trial_end,omitempty"`
	// The ID of the trial offer to apply to the subscription item.
	TrialOffer *string `form:"trial_offer" json:"trial_offer"`
}

// Time span for the redeemed discount.
type InvoiceCreatePreviewSubscriptionDetailsItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreatePreviewSubscriptionDetailsItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceCreatePreviewSubscriptionDetailsItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// Anchor the service period to a custom date. Type must be `custom` to specify.
type InvoiceCreatePreviewSubscriptionDetailsItemDiscountSettingsServicePeriodAnchorConfigCustomParams struct {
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
type InvoiceCreatePreviewSubscriptionDetailsItemDiscountSettingsServicePeriodAnchorConfigParams struct {
	// Anchor the service period to a custom date. Type must be `custom` to specify.
	Custom *InvoiceCreatePreviewSubscriptionDetailsItemDiscountSettingsServicePeriodAnchorConfigCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of service period anchor config. Defaults to `subscription_service_cycle_anchor` if omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for discount application including service period anchoring.
type InvoiceCreatePreviewSubscriptionDetailsItemDiscountSettingsParams struct {
	// Configures service period cycle anchoring.
	ServicePeriodAnchorConfig *InvoiceCreatePreviewSubscriptionDetailsItemDiscountSettingsServicePeriodAnchorConfigParams `form:"service_period_anchor_config" json:"service_period_anchor_config,omitempty"`
	// The start date of the discount's service period when applying a coupon or promotion code with a service period duration. Defaults to `now` if omitted.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// The coupons to redeem into discounts for the subscription item.
type InvoiceCreatePreviewSubscriptionDetailsItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreatePreviewSubscriptionDetailsItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
	// Settings for discount application including service period anchoring.
	Settings *InvoiceCreatePreviewSubscriptionDetailsItemDiscountSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The recurring components of a price such as `interval` and `interval_count`.
type InvoiceCreatePreviewSubscriptionDetailsItemPriceDataRecurringParams struct {
	// Specifies billing frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between subscription billings. For example, `interval=month` and `interval_count=3` bills every 3 months. Maximum of three years interval allowed (3 years, 36 months, or 156 weeks).
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. You can use either `price` or `price_data`, but not both, to set or change this item's price. If you're updating an existing item without changing its price, omit both.
type InvoiceCreatePreviewSubscriptionDetailsItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to.
	Product *string `form:"product" json:"product"`
	// The recurring components of a price such as `interval` and `interval_count`.
	Recurring *InvoiceCreatePreviewSubscriptionDetailsItemPriceDataRecurringParams `form:"recurring" json:"recurring"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// A list of up to 20 subscription items, each with an attached price.
type InvoiceCreatePreviewSubscriptionDetailsItemParams struct {
	// Define thresholds at which an invoice will be sent, and the subscription advanced to a new billing period. Pass an empty string to remove previously-defined thresholds.
	BillingThresholds *InvoiceCreatePreviewSubscriptionDetailsItemBillingThresholdsParams `form:"billing_thresholds" json:"billing_thresholds,omitempty"`
	// Delete all usage for a given subscription item. You must pass this when deleting a usage records subscription item. `clear_usage` has no effect if the plan has a billing meter attached.
	ClearUsage *bool `form:"clear_usage" json:"clear_usage,omitempty"`
	// The trial offer to apply to this subscription item.
	CurrentTrial *InvoiceCreatePreviewSubscriptionDetailsItemCurrentTrialParams `form:"current_trial" json:"current_trial,omitempty"`
	// A flag that, if set to `true`, will delete the specified item.
	Deleted *bool `form:"deleted" json:"deleted,omitempty"`
	// The coupons to redeem into discounts for the subscription item.
	Discounts []*InvoiceCreatePreviewSubscriptionDetailsItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Subscription item to update. If you omit `id`, the API adds a new subscription item rather than updating the existing one. See [Changing a subscription's price](https://docs.stripe.com/billing/subscriptions/change-price#changing).
	ID *string `form:"id" json:"id,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Plan ID for this item, as a string.
	Plan *string `form:"plan" json:"plan,omitempty"`
	// The ID of the price object. You can use either `price` or `price_data`, but not both, to set or change this item's price. If you're updating an existing item without changing its price, omit both. When changing a subscription item's price, `quantity` is set to 1 unless a `quantity` parameter is provided.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline. You can use either `price` or `price_data`, but not both, to set or change this item's price. If you're updating an existing item without changing its price, omit both.
	PriceData *InvoiceCreatePreviewSubscriptionDetailsItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// Quantity for this item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// A list of [Tax Rate](https://docs.stripe.com/api/tax_rates) ids. These Tax Rates will override the [`default_tax_rates`](https://docs.stripe.com/api/subscriptions/create#create_subscription-default_tax_rates) on the Subscription. When updating, pass an empty string to remove previously-defined tax rates.
	TaxRates    []*string                                                     `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewSubscriptionDetailsItemParams.
type InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetField string

const (
	InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetFieldBillingThresholds InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetField = "billing_thresholds"
	InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetFieldDiscounts         InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetField = "discounts"
	InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetFieldMetadata          InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetField = "metadata"
	InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetFieldTaxRates          InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewSubscriptionDetailsItemParams) AddUnsetField(field InvoiceCreatePreviewSubscriptionDetailsItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreatePreviewSubscriptionDetailsItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Controls when to bill for metered usage in the current period. Defaults to `{ type: "now" }`.
type InvoiceCreatePreviewSubscriptionDetailsPauseBillForOutstandingUsageThroughParams struct {
	// When to bill metered usage in the current period.
	Type *string `form:"type" json:"type"`
}

// Controls when to credit for unused time on licensed items. Defaults to `{ type: "now" }`.
type InvoiceCreatePreviewSubscriptionDetailsPauseBillForUnusedTimeFromParams struct {
	// When to credit for unused time.
	Type *string `form:"type" json:"type"`
}

// Controls what to bill for when pausing the subscription.
type InvoiceCreatePreviewSubscriptionDetailsPauseBillForParams struct {
	// Controls when to bill for metered usage in the current period. Defaults to `{ type: "now" }`.
	OutstandingUsageThrough *InvoiceCreatePreviewSubscriptionDetailsPauseBillForOutstandingUsageThroughParams `form:"outstanding_usage_through" json:"outstanding_usage_through,omitempty"`
	// Controls when to credit for unused time on licensed items. Defaults to `{ type: "now" }`.
	UnusedTimeFrom *InvoiceCreatePreviewSubscriptionDetailsPauseBillForUnusedTimeFromParams `form:"unused_time_from" json:"unused_time_from,omitempty"`
}

// Previews the invoice that would be generated when pausing the subscription. Passing an empty hash won't preview pausing and instead returns the next invoice.
//
// To receive a preview invoice, set `invoicing_behavior` to `invoice`. A preview isn't available if the `bill_for` options produce no billable amounts.
//
// `pending_invoice_item` never has a preview available because pausing wouldn't generate an invoice, and paused subscriptions don't generate invoices either.
type InvoiceCreatePreviewSubscriptionDetailsPauseParams struct {
	// Controls what to bill for when pausing the subscription.
	BillFor *InvoiceCreatePreviewSubscriptionDetailsPauseBillForParams `form:"bill_for" json:"bill_for,omitempty"`
	// Determines how to handle debits and credits when pausing. Defaults to `pending_invoice_item`.
	InvoicingBehavior *string `form:"invoicing_behavior" json:"invoicing_behavior,omitempty"`
	// The type of pause to apply. Defaults to `subscription`.
	Type *string `form:"type" json:"type,omitempty"`
}

// The pre-billing to apply to the subscription as a preview.
type InvoiceCreatePreviewSubscriptionDetailsPrebillingParams struct {
	// This is used to determine the number of billing cycles to prebill.
	Iterations *int64 `form:"iterations" json:"iterations"`
}

// The subscription creation or modification params to apply as a preview. Cannot be used with `schedule` or `schedule_details` fields.
type InvoiceCreatePreviewSubscriptionDetailsParams struct {
	// For new subscriptions, a future timestamp to anchor the subscription's [billing cycle](https://docs.stripe.com/subscriptions/billing-cycle). This is used to determine the date of the first full invoice, and, for plans with `month` or `year` intervals, the day of the month for subsequent invoices. For existing subscriptions, the value can only be set to `now` or `unchanged`.
	BillingCycleAnchor *InvoiceCreatePreviewSubscriptionDetailsBillingCycleAnchorParams `form:"billing_cycle_anchor" json:"billing_cycle_anchor,omitempty"`
	// Controls how prorations and invoices for subscriptions are calculated and orchestrated.
	BillingMode *InvoiceCreatePreviewSubscriptionDetailsBillingModeParams `form:"billing_mode" json:"billing_mode,omitempty"`
	// Sets the billing schedules for the subscription.
	BillingSchedules []*InvoiceCreatePreviewSubscriptionDetailsBillingScheduleParams `form:"billing_schedules" json:"billing_schedules,omitempty"`
	// A timestamp at which the subscription should cancel. If set to a date before the current period ends, this will cause a proration if prorations have been enabled using `proration_behavior`. If set during a future period, this will always cause a proration for that period.
	CancelAt               *int64 `form:"cancel_at" json:"cancel_at,omitempty"`
	CancelAtMaxBilledUntil *bool  `form:"-"` // See custom AppendTo
	CancelAtMaxPeriodEnd   *bool  `form:"-"` // See custom AppendTo
	CancelAtMinPeriodEnd   *bool  `form:"-"` // See custom AppendTo
	// Indicate whether this subscription should cancel at the end of the current period (`current_period_end`). Defaults to `false`.
	CancelAtPeriodEnd *bool `form:"cancel_at_period_end" json:"cancel_at_period_end,omitempty"`
	// This simulates the subscription being canceled or expired immediately.
	CancelNow *bool `form:"cancel_now" json:"cancel_now,omitempty"`
	// If provided, the invoice returned will preview updating or creating a subscription with these default tax rates. The default tax rates will apply to any line item that does not have `tax_rates` set.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// A list of up to 20 subscription items, each with an attached price.
	Items []*InvoiceCreatePreviewSubscriptionDetailsItemParams `form:"items" json:"items,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Previews the invoice that would be generated when pausing the subscription. Passing an empty hash won't preview pausing and instead returns the next invoice.
	//
	// To receive a preview invoice, set `invoicing_behavior` to `invoice`. A preview isn't available if the `bill_for` options produce no billable amounts.
	//
	// `pending_invoice_item` never has a preview available because pausing wouldn't generate an invoice, and paused subscriptions don't generate invoices either.
	Pause *InvoiceCreatePreviewSubscriptionDetailsPauseParams `form:"pause" json:"pause,omitempty"`
	// The pre-billing to apply to the subscription as a preview.
	Prebilling *InvoiceCreatePreviewSubscriptionDetailsPrebillingParams `form:"prebilling" json:"prebilling,omitempty"`
	// Determines how to handle [prorations](https://docs.stripe.com/billing/subscriptions/prorations) when the billing cycle changes (e.g., when switching plans, resetting `billing_cycle_anchor=now`, or starting a trial), or if an item's `quantity` changes. The default value is `create_prorations`.
	ProrationBehavior *string `form:"proration_behavior" json:"proration_behavior,omitempty"`
	// If previewing an update to a subscription, and doing proration, `subscription_details.proration_date` forces the proration to be calculated as though the update was done at the specified time. The time given must be within the current subscription period and within the current phase of the schedule backing this subscription, if the schedule exists. If set, `subscription`, and one of `subscription_details.items`, or `subscription_details.trial_end` are required. Also, `subscription_details.proration_behavior` cannot be set to 'none'.
	ProrationDate *int64 `form:"proration_date" json:"proration_date,omitempty"`
	// For paused subscriptions, setting `subscription_details.resume_at` to `now` will preview the invoice that will be generated if the subscription is resumed.
	ResumeAt *string `form:"resume_at" json:"resume_at,omitempty"`
	// Date a subscription is intended to start (can be future or past).
	StartDate *int64 `form:"start_date" json:"start_date,omitempty"`
	// If provided, the invoice returned will preview updating or creating a subscription with that trial end. If set, one of `subscription_details.items` or `subscription` is required.
	TrialEnd    *int64                                                    `form:"trial_end" json:"trial_end,omitempty"`
	TrialEndNow *bool                                                     `form:"-"` // See custom AppendTo
	UnsetFields []InvoiceCreatePreviewSubscriptionDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePreviewSubscriptionDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewSubscriptionDetailsParams.
type InvoiceCreatePreviewSubscriptionDetailsParamsUnsetField string

const (
	InvoiceCreatePreviewSubscriptionDetailsParamsUnsetFieldBillingSchedules InvoiceCreatePreviewSubscriptionDetailsParamsUnsetField = "billing_schedules"
	InvoiceCreatePreviewSubscriptionDetailsParamsUnsetFieldCancelAt         InvoiceCreatePreviewSubscriptionDetailsParamsUnsetField = "cancel_at"
	InvoiceCreatePreviewSubscriptionDetailsParamsUnsetFieldDefaultTaxRates  InvoiceCreatePreviewSubscriptionDetailsParamsUnsetField = "default_tax_rates"
	InvoiceCreatePreviewSubscriptionDetailsParamsUnsetFieldMetadata         InvoiceCreatePreviewSubscriptionDetailsParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewSubscriptionDetailsParams) AddUnsetField(field InvoiceCreatePreviewSubscriptionDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreatePreviewSubscriptionDetailsParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// AppendTo implements custom encoding logic for InvoiceCreatePreviewSubscriptionDetailsParams.
func (p *InvoiceCreatePreviewSubscriptionDetailsParams) AppendTo(body *form.Values, keyParts []string) {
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

// At any time, you can preview the upcoming invoice for a subscription or subscription schedule. This will show you all the charges that are pending, including subscription renewal charges, invoice item charges, etc. It will also show you any discounts that are applicable to the invoice.
//
// You can also preview the effects of creating or updating a subscription or subscription schedule, including a preview of any prorations that will take place. To ensure that the actual proration is calculated exactly the same as the previewed proration, you should pass the subscription_details.proration_date parameter when doing the actual subscription update.
//
// The recommended way to get only the prorations being previewed on the invoice is to consider line items where parent.subscription_item_details.proration is true.
//
// Note that when you are viewing an upcoming invoice, you are simply viewing a preview – the invoice has not yet been created. As such, the upcoming invoice will not show up in invoice listing calls, and you cannot use the API to pay or edit the invoice. If you want to change the amount that your customer will be billed, you can add, remove, or update pending invoice items, or update the customer's discount.
//
// Note: Currency conversion calculations use the latest exchange rates. Exchange rates may vary between the time of the preview and the time of the actual invoice creation. [Learn more](https://docs.stripe.com/currencies/conversions)
type InvoiceCreatePreviewParams struct {
	Params `form:"*"`
	// Settings for automatic tax lookup for this invoice preview.
	AutomaticTax *InvoiceCreatePreviewAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// The identifier of the billing group for which you'd like to retrieve the upcoming invoice. Cannot be provided when `subscription`, `schedule`, `subscription_details` or `schedule_details` are provided.
	BillingGroup *string `form:"billing_group" json:"billing_group,omitempty"`
	// The currency to preview this invoice in. Defaults to that of `customer` if not specified.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The identifier of the customer whose upcoming invoice you're retrieving. If `automatic_tax` is enabled then one of `customer`, `customer_details`, `subscription`, or `schedule` must be set.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The identifier of the account representing the customer whose upcoming invoice you're retrieving. If `automatic_tax` is enabled then one of `customer`, `customer_account`, `customer_details`, `subscription`, or `schedule` must be set.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Details about the customer you want to invoice or overrides for an existing customer. If `automatic_tax` is enabled then one of `customer`, `customer_details`, `subscription`, or `schedule` must be set.
	CustomerDetails *InvoiceCreatePreviewCustomerDetailsParams `form:"customer_details" json:"customer_details,omitempty"`
	// The coupons to redeem into discounts for the invoice preview. If not specified, inherits the discount from the subscription or customer. This works for both coupons directly applied to an invoice and coupons applied to a subscription. Pass an empty string to avoid inheriting any discounts.
	Discounts []*InvoiceCreatePreviewDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// List of invoice items to add or update in the upcoming invoice preview (up to 250).
	InvoiceItems []*InvoiceCreatePreviewInvoiceItemParams `form:"invoice_items" json:"invoice_items,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *InvoiceCreatePreviewIssuerParams `form:"issuer" json:"issuer,omitempty"`
	// The account (if any) for which the funds of the invoice payment are intended. If set, the invoice will be presented with the branding and support information of the specified account. See the [Invoices with Connect](https://docs.stripe.com/billing/invoices/connect) documentation for details.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// Customizes the types of values to include when calculating the invoice. Defaults to `next` if unspecified.
	PreviewMode *string `form:"preview_mode" json:"preview_mode,omitempty"`
	// A pricing token whose presentment currency and exchange rate are used to convert the amounts on the previewed invoice into the customer-facing presentment currency. When omitted, amounts are returned in the settlement currency.
	PricingToken *string `form:"pricing_token" json:"pricing_token,omitempty"`
	// The identifier of the schedule whose upcoming invoice you'd like to retrieve. Cannot be used with subscription or subscription fields.
	Schedule *string `form:"schedule" json:"schedule,omitempty"`
	// The schedule creation or modification params to apply as a preview. Cannot be used with `subscription` or `subscription_` prefixed fields.
	ScheduleDetails *InvoiceCreatePreviewScheduleDetailsParams `form:"schedule_details" json:"schedule_details,omitempty"`
	// The identifier of the subscription for which you'd like to retrieve the upcoming invoice. If not provided, but a `subscription_details.items` is provided, you will preview creating a subscription with those items. If neither `subscription` nor `subscription_details.items` is provided, you will retrieve the next upcoming invoice from among the customer's subscriptions.
	Subscription *string `form:"subscription" json:"subscription,omitempty"`
	// The subscription creation or modification params to apply as a preview. Cannot be used with `schedule` or `schedule_details` fields.
	SubscriptionDetails *InvoiceCreatePreviewSubscriptionDetailsParams `form:"subscription_details" json:"subscription_details,omitempty"`
	UnsetFields         []InvoiceCreatePreviewParamsUnsetField         `form:"-" json:"-"`
}

// InvoiceCreatePreviewParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePreviewParams.
type InvoiceCreatePreviewParamsUnsetField string

const (
	InvoiceCreatePreviewParamsUnsetFieldDiscounts  InvoiceCreatePreviewParamsUnsetField = "discounts"
	InvoiceCreatePreviewParamsUnsetFieldOnBehalfOf InvoiceCreatePreviewParamsUnsetField = "on_behalf_of"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePreviewParams) AddUnsetField(field InvoiceCreatePreviewParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceCreatePreviewParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// When retrieving an invoice, you'll get a lines property containing the total count of line items and the first handful of those items. There is also a URL where you can retrieve the full (paginated) list of line items.
type InvoiceListLinesParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Invoice *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceListLinesParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Permanently deletes a one-off invoice draft. This cannot be undone. Attempts to delete invoices that are no longer in a draft state will fail; once an invoice has been finalized or if an invoice is for a subscription, it must be [voided](https://docs.stripe.com/api/invoices/void).
type InvoiceDeleteParams struct {
	Params `form:"*"`
}

// Retrieves the invoice with the given ID.
type InvoiceRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// List of expected payments and corresponding due dates. Valid only for invoices where `collection_method=send_invoice`.
type InvoiceUpdateAmountsDueParams struct {
	// The amount in cents (or local equivalent).
	Amount *int64 `form:"amount" json:"amount"`
	// Number of days from when invoice is finalized until the payment is due.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description"`
	// Date on which a payment plan's payment is due.
	DueDate *int64 `form:"due_date" json:"due_date,omitempty"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type InvoiceUpdateAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this invoice.
type InvoiceUpdateAutomaticTaxParams struct {
	// Whether Stripe automatically computes tax on this invoice. Note that incompatible invoice items (invoice items with manually specified [tax rates](https://docs.stripe.com/api/tax_rates), negative amounts, or `tax_behavior=unspecified`) cannot be added to automatic tax invoices.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *InvoiceUpdateAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// A list of up to 4 custom fields to be displayed on the invoice. If a value for `custom_fields` is specified, the list specified will replace the existing custom field list on this invoice. Pass an empty string to remove previously-defined fields.
type InvoiceUpdateCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// Time span for the redeemed discount.
type InvoiceUpdateDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceUpdateDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceUpdateDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The discounts that will apply to the invoice. Pass an empty string to remove previously-defined discounts.
type InvoiceUpdateDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceUpdateDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type InvoiceUpdateIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Additional fields for Mandate creation
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// Transaction type of the mandate.
	TransactionType *string `form:"transaction_type" json:"transaction_type,omitempty"`
}

// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *InvoiceUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsBACSDebitParams struct {
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate         *string `form:"target_date" json:"target_date,omitempty"`
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsBancontactParams struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
}

// Registration details about the buyer's organization.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams struct {
	// The address the company or entity is registered with.
	RegisteredAddress *AddressParams `form:"registered_address" json:"registered_address,omitempty"`
	// Company or entity name.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
	// The official registration number for the given registration type.
	RegistrationNumber *string `form:"registration_number" json:"registration_number,omitempty"`
	// Type of registration the company or entity holds in their registered country.
	RegistrationType *string `form:"registration_type" json:"registration_type,omitempty"`
	// VAT ID number.
	VAT         *string                                                                                `form:"vat" json:"vat,omitempty"`
	UnsetFields []InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField string

const (
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegisteredAddress InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registered_address"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegistrationType  InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registration_type"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams) AddUnsetField(field InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParams struct {
	// Registration details about the buyer's organization.
	CompanyDetails *InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams `form:"company_details" json:"company_details,omitempty"`
	// An identifier or reference that this payment corresponds to.
	Reference   *string                                                                  `form:"reference" json:"reference,omitempty"`
	UnsetFields []InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParams.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField string

const (
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetFieldCompanyDetails InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField = "company_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParams) AddUnsetField(field InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsBizumParams struct{}

// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsBLIKParams struct{}

// The selected installment plan to use for this invoice.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsPlanParams struct {
	// For `fixed_count` installment plans, this is required. It represents the number of installment payments your customer will make to their credit card.
	Count *int64 `form:"count" json:"count,omitempty"`
	// For `fixed_count` installment plans, this is required. It represents the interval between installment payments your customer will make to their credit card.
	// One of `month`.
	Interval *string `form:"interval" json:"interval,omitempty"`
	// Type of installment plan, one of `fixed_count`, `bonus`, or `revolving`.
	Type *string `form:"type" json:"type"`
}

// Installment configuration for payments attempted on this invoice.
//
// For more information, see the [installments integration guide](https://docs.stripe.com/payments/installments).
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParams struct {
	// Setting to true enables installments for this invoice.
	// Setting to false will prevent any selected plan from applying to a payment.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
	// The selected installment plan to use for this invoice.
	Plan        *InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsPlanParams        `form:"plan" json:"plan,omitempty"`
	UnsetFields []InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParams.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField string

const (
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetFieldPlan InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField = "plan"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParams) AddUnsetField(field InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardParams struct {
	// Installment configuration for payments attempted on this invoice.
	//
	// For more information, see the [installments integration guide](https://docs.stripe.com/payments/installments).
	Installments *InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardInstallmentsParams `form:"installments" json:"installments,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
}

// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsCheckScanParams struct{}

// Configuration for eu_bank_transfer funding type.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for eu_bank_transfer funding type.
	EUBankTransfer *InvoiceUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// The bank transfer type that can be used for funding. Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type *string `form:"type" json:"type,omitempty"`
}

// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *InvoiceUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
}

// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsIDBankTransferParams struct{}

// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsKonbiniParams struct{}

// Additional fields for Mandate creation.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams struct {
	// The maximum amount that can be collected in a single invoice. If you don't specify a maximum, then there is no limit.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
}

// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation.
	MandateOptions *InvoiceUpdatePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsPixParams struct {
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds *int64 `form:"expires_after_seconds" json:"expires_after_seconds,omitempty"`
}

// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParams struct {
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
}

// Configuration options for setting up an eMandate
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions *InvoiceUpdatePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Provide filters for the linked accounts that the customer can select for the payment method.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams struct {
	// The account subcategories to use to filter for selectable accounts. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []*string `form:"account_subcategories" json:"account_subcategories,omitempty"`
	// ID of the institution to use to filter for selectable accounts.
	Institution *string `form:"institution" json:"institution,omitempty"`
}

// Additional fields for Financial Connections Session creation
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// Provide filters for the linked accounts that the customer can select for the payment method.
	Filters *InvoiceUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams `form:"filters" json:"filters,omitempty"`
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
}

// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *InvoiceUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is `ios` or `android`.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The client type that the end customer will pay from.
	Client *string `form:"client" json:"client,omitempty"`
}

// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsParams struct {
	// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
	ACSSDebit *InvoiceUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
	BACSDebit *InvoiceUpdatePaymentSettingsPaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
	Bancontact *InvoiceUpdatePaymentSettingsPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
	Billie *InvoiceUpdatePaymentSettingsPaymentMethodOptionsBillieParams `form:"billie" json:"billie,omitempty"`
	// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
	Bizum *InvoiceUpdatePaymentSettingsPaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
	BLIK *InvoiceUpdatePaymentSettingsPaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
	Card *InvoiceUpdatePaymentSettingsPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
	CheckScan *InvoiceUpdatePaymentSettingsPaymentMethodOptionsCheckScanParams `form:"check_scan" json:"check_scan,omitempty"`
	// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
	CustomerBalance *InvoiceUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
	IDBankTransfer *InvoiceUpdatePaymentSettingsPaymentMethodOptionsIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
	Konbini *InvoiceUpdatePaymentSettingsPaymentMethodOptionsKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
	Payto *InvoiceUpdatePaymentSettingsPaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
	Pix *InvoiceUpdatePaymentSettingsPaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
	SEPADebit *InvoiceUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
	Upi *InvoiceUpdatePaymentSettingsPaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
	USBankAccount *InvoiceUpdatePaymentSettingsPaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
	WeChatPay   *InvoiceUpdatePaymentSettingsPaymentMethodOptionsWeChatPayParams   `form:"wechat_pay" json:"wechat_pay,omitempty"`
	UnsetFields []InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdatePaymentSettingsPaymentMethodOptionsParams.
type InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField string

const (
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldACSSDebit       InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "acss_debit"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBACSDebit       InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bacs_debit"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBancontact      InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bancontact"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBillie          InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "billie"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBizum           InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bizum"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBLIK            InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "blik"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCard            InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "card"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCheckScan       InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "check_scan"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCustomerBalance InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "customer_balance"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldIDBankTransfer  InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "id_bank_transfer"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldKonbini         InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "konbini"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPayto           InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "payto"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPix             InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "pix"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldSEPADebit       InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "sepa_debit"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUpi             InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "upi"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUSBankAccount   InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "us_bank_account"
	InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldWeChatPay       InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "wechat_pay"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdatePaymentSettingsPaymentMethodOptionsParams) AddUnsetField(field InvoiceUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration settings for the PaymentIntent that is generated when the invoice is finalized.
type InvoiceUpdatePaymentSettingsParams struct {
	// ID of the mandate to be used for this invoice. It must correspond to the payment method used to pay the invoice, including the invoice's default_payment_method or default_source, if set.
	DefaultMandate *string `form:"default_mandate" json:"default_mandate,omitempty"`
	// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
	PaymentMethodOptions *InvoiceUpdatePaymentSettingsPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice).
	PaymentMethodTypes []*string                                      `form:"payment_method_types" json:"payment_method_types,omitempty"`
	UnsetFields        []InvoiceUpdatePaymentSettingsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdatePaymentSettingsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdatePaymentSettingsParams.
type InvoiceUpdatePaymentSettingsParamsUnsetField string

const (
	InvoiceUpdatePaymentSettingsParamsUnsetFieldDefaultMandate     InvoiceUpdatePaymentSettingsParamsUnsetField = "default_mandate"
	InvoiceUpdatePaymentSettingsParamsUnsetFieldPaymentMethodTypes InvoiceUpdatePaymentSettingsParamsUnsetField = "payment_method_types"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdatePaymentSettingsParams) AddUnsetField(field InvoiceUpdatePaymentSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Invoice pdf rendering options
type InvoiceUpdateRenderingPDFParams struct {
	// Page size for invoice PDF. Can be set to `a4`, `letter`, or `auto`.
	//  If set to `auto`, invoice PDF page size defaults to `a4` for customers with
	//  Japanese locale and `letter` for customers with other locales.
	PageSize *string `form:"page_size" json:"page_size,omitempty"`
}

// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
type InvoiceUpdateRenderingParams struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs. One of `exclude_tax` or `include_inclusive_tax`. `include_inclusive_tax` will include inclusive tax (and exclude exclusive tax) in invoice PDF amounts. `exclude_tax` will exclude all tax (inclusive and exclusive alike) from invoice PDF amounts.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// Invoice pdf rendering options
	PDF *InvoiceUpdateRenderingPDFParams `form:"pdf" json:"pdf,omitempty"`
	// ID of the invoice rendering template to use for this invoice.
	Template *string `form:"template" json:"template,omitempty"`
	// The specific version of invoice rendering template to use for this invoice.
	TemplateVersion *int64                                   `form:"template_version" json:"template_version,omitempty"`
	UnsetFields     []InvoiceUpdateRenderingParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdateRenderingParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdateRenderingParams.
type InvoiceUpdateRenderingParamsUnsetField string

const (
	InvoiceUpdateRenderingParamsUnsetFieldAmountTaxDisplay InvoiceUpdateRenderingParamsUnsetField = "amount_tax_display"
	InvoiceUpdateRenderingParamsUnsetFieldTemplateVersion  InvoiceUpdateRenderingParamsUnsetField = "template_version"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdateRenderingParams) AddUnsetField(field InvoiceUpdateRenderingParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
type InvoiceUpdateShippingCostShippingRateDataDeliveryEstimateMaximumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The lower bound of the estimated range. If empty, represents no lower bound.
type InvoiceUpdateShippingCostShippingRateDataDeliveryEstimateMinimumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
type InvoiceUpdateShippingCostShippingRateDataDeliveryEstimateParams struct {
	// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
	Maximum *InvoiceUpdateShippingCostShippingRateDataDeliveryEstimateMaximumParams `form:"maximum" json:"maximum,omitempty"`
	// The lower bound of the estimated range. If empty, represents no lower bound.
	Minimum *InvoiceUpdateShippingCostShippingRateDataDeliveryEstimateMinimumParams `form:"minimum" json:"minimum,omitempty"`
}

// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type InvoiceUpdateShippingCostShippingRateDataFixedAmountCurrencyOptionsParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
type InvoiceUpdateShippingCostShippingRateDataFixedAmountParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*InvoiceUpdateShippingCostShippingRateDataFixedAmountCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
}

// Parameters to create a new ad-hoc shipping rate for this order.
type InvoiceUpdateShippingCostShippingRateDataParams struct {
	// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DeliveryEstimate *InvoiceUpdateShippingCostShippingRateDataDeliveryEstimateParams `form:"delivery_estimate" json:"delivery_estimate,omitempty"`
	// The name of the shipping rate, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DisplayName *string `form:"display_name" json:"display_name"`
	// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
	FixedAmount *InvoiceUpdateShippingCostShippingRateDataFixedAmountParams `form:"fixed_amount" json:"fixed_amount,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID. The Shipping tax code is `txcd_92010001`.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// The type of calculation to use on the shipping rate.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceUpdateShippingCostShippingRateDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for the cost of shipping for this invoice.
type InvoiceUpdateShippingCostParams struct {
	// The ID of the shipping rate to use for this order.
	ShippingRate *string `form:"shipping_rate" json:"shipping_rate,omitempty"`
	// Parameters to create a new ad-hoc shipping rate for this order.
	ShippingRateData *InvoiceUpdateShippingCostShippingRateDataParams `form:"shipping_rate_data" json:"shipping_rate_data,omitempty"`
}

// Shipping details for the invoice. The Invoice PDF will use the `shipping_details` value if it is set, otherwise the PDF will render the shipping address from the customer.
type InvoiceUpdateShippingDetailsParams struct {
	// Shipping address
	Address *AddressParams `form:"address" json:"address"`
	// Recipient name.
	Name *string `form:"name" json:"name"`
	// Recipient phone (including extension)
	Phone       *string                                        `form:"phone" json:"phone,omitempty"`
	UnsetFields []InvoiceUpdateShippingDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceUpdateShippingDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdateShippingDetailsParams.
type InvoiceUpdateShippingDetailsParamsUnsetField string

const (
	InvoiceUpdateShippingDetailsParamsUnsetFieldPhone InvoiceUpdateShippingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdateShippingDetailsParams) AddUnsetField(field InvoiceUpdateShippingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If specified, the funds from the invoice will be transferred to the destination and the ID of the resulting transfer will be found on the invoice's charge. This will be unset if you POST an empty value.
type InvoiceUpdateTransferDataParams struct {
	// The amount that will be transferred automatically when the invoice is paid. If no amount is set, the full amount is transferred.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// Draft invoices are fully editable. Once an invoice is [finalized](https://docs.stripe.com/docs/billing/invoices/workflow#finalized),
// you can no longer change most of its details, including monetary values and collection_method. For most invoices,
// this also includes description.
//
// If you would like to stop the Stripe Billing engine from automatically finalizing, reattempting payments on,
// sending reminders for, or [automatically reconciling](https://docs.stripe.com/docs/billing/invoices/reconciliation) invoices, pass
// auto_advance=false.
type InvoiceUpdateParams struct {
	Params `form:"*"`
	// The account tax IDs associated with the invoice. Only editable when the invoice is a draft.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// List of expected payments and corresponding due dates. Valid only for invoices where `collection_method=send_invoice`.
	AmountsDue []*InvoiceUpdateAmountsDueParams `form:"amounts_due" json:"amounts_due,omitempty"`
	// A fee in cents (or local equivalent) that will be applied to the invoice and transferred to the application owner's Stripe account. The request must be made with an OAuth key or the Stripe-Account header in order to take an application fee. For more information, see the application fees [documentation](https://docs.stripe.com/billing/invoices/connect#collecting-fees).
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// Controls whether Stripe performs [automatic collection](https://docs.stripe.com/invoicing/integration/automatic-advancement-collection) of the invoice.
	AutoAdvance *bool `form:"auto_advance" json:"auto_advance,omitempty"`
	// The time when this invoice should be scheduled to finalize (up to 5 years in the future). The invoice is finalized at this time if it's still in draft state. To turn off automatic finalization, set `auto_advance` to false.
	AutomaticallyFinalizesAt *int64 `form:"automatically_finalizes_at" json:"automatically_finalizes_at,omitempty"`
	// Settings for automatic tax lookup for this invoice.
	AutomaticTax *InvoiceUpdateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Either `charge_automatically` or `send_invoice`. This field can be updated only on `draft` invoices.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// A list of up to 4 custom fields to be displayed on the invoice. If a value for `custom_fields` is specified, the list specified will replace the existing custom field list on this invoice. Pass an empty string to remove previously-defined fields.
	CustomFields []*InvoiceUpdateCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// The number of days from which the invoice is created until it is due. Only valid for invoices where `collection_method=send_invoice`. This field can only be updated on `draft` invoices.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// The ids of the margins to apply to the invoice. Can be overridden by line item `margins`.
	DefaultMargins []*string `form:"default_margins" json:"default_margins,omitempty"`
	// ID of the default payment method for the invoice. It must belong to the customer associated with the invoice. If not set, defaults to the subscription's default payment method, if any, or to the default payment method in the customer's invoice settings.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// ID of the default payment source for the invoice. It must belong to the customer associated with the invoice and be in a chargeable state. If not set, defaults to the subscription's default source, if any, or to the customer's default source.
	DefaultSource *string `form:"default_source" json:"default_source,omitempty"`
	// The tax rates that will apply to any line item that does not have `tax_rates` set. Pass an empty string to remove previously-defined tax rates.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users. Referenced as 'memo' in the Dashboard.
	Description *string `form:"description" json:"description,omitempty"`
	// The discounts that will apply to the invoice. Pass an empty string to remove previously-defined discounts.
	Discounts []*InvoiceUpdateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The date on which payment for this invoice is due. Only valid for invoices where `collection_method=send_invoice`. This field can only be updated on `draft` invoices.
	DueDate *int64 `form:"due_date" json:"due_date,omitempty"`
	// The date when this invoice is in effect. Same as `finalized_at` unless overwritten. When defined, this value replaces the system-generated 'Date of issue' printed on the invoice PDF and receipt.
	EffectiveAt *int64 `form:"effective_at" json:"effective_at,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *InvoiceUpdateIssuerParams `form:"issuer" json:"issuer,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Set the number for this invoice. If no number is present then a number will be assigned automatically when the invoice is finalized. In many markets, regulations require invoices to be unique, sequential and / or gapless. You are responsible for ensuring this is true across all your different invoicing systems in the event that you edit the invoice number using our API. If you use only Stripe for your invoices and do not change invoice numbers, Stripe handles this aspect of compliance for you automatically.
	Number *string `form:"number" json:"number,omitempty"`
	// The account (if any) for which the funds of the invoice payment are intended. If set, the invoice will be presented with the branding and support information of the specified account. See the [Invoices with Connect](https://docs.stripe.com/billing/invoices/connect) documentation for details.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// Configuration settings for the PaymentIntent that is generated when the invoice is finalized.
	PaymentSettings *InvoiceUpdatePaymentSettingsParams `form:"payment_settings" json:"payment_settings,omitempty"`
	// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
	Rendering *InvoiceUpdateRenderingParams `form:"rendering" json:"rendering,omitempty"`
	// Settings for the cost of shipping for this invoice.
	ShippingCost *InvoiceUpdateShippingCostParams `form:"shipping_cost" json:"shipping_cost,omitempty"`
	// Shipping details for the invoice. The Invoice PDF will use the `shipping_details` value if it is set, otherwise the PDF will render the shipping address from the customer.
	ShippingDetails *InvoiceUpdateShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	// Extra information about a charge for the customer's credit card statement. It must contain at least one letter. If not specified and this invoice is part of a subscription, the default `statement_descriptor` will be set to the first subscription item's product's `statement_descriptor`.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// If specified, the funds from the invoice will be transferred to the destination and the ID of the resulting transfer will be found on the invoice's charge. This will be unset if you POST an empty value.
	TransferData *InvoiceUpdateTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	UnsetFields  []InvoiceUpdateParamsUnsetField  `form:"-" json:"-"`
}

// InvoiceUpdateParamsUnsetField is the list of fields that can be cleared/unset on InvoiceUpdateParams.
type InvoiceUpdateParamsUnsetField string

const (
	InvoiceUpdateParamsUnsetFieldAccountTaxIDs   InvoiceUpdateParamsUnsetField = "account_tax_ids"
	InvoiceUpdateParamsUnsetFieldAmountsDue      InvoiceUpdateParamsUnsetField = "amounts_due"
	InvoiceUpdateParamsUnsetFieldCustomFields    InvoiceUpdateParamsUnsetField = "custom_fields"
	InvoiceUpdateParamsUnsetFieldDefaultMargins  InvoiceUpdateParamsUnsetField = "default_margins"
	InvoiceUpdateParamsUnsetFieldDefaultSource   InvoiceUpdateParamsUnsetField = "default_source"
	InvoiceUpdateParamsUnsetFieldDefaultTaxRates InvoiceUpdateParamsUnsetField = "default_tax_rates"
	InvoiceUpdateParamsUnsetFieldDiscounts       InvoiceUpdateParamsUnsetField = "discounts"
	InvoiceUpdateParamsUnsetFieldEffectiveAt     InvoiceUpdateParamsUnsetField = "effective_at"
	InvoiceUpdateParamsUnsetFieldMetadata        InvoiceUpdateParamsUnsetField = "metadata"
	InvoiceUpdateParamsUnsetFieldNumber          InvoiceUpdateParamsUnsetField = "number"
	InvoiceUpdateParamsUnsetFieldOnBehalfOf      InvoiceUpdateParamsUnsetField = "on_behalf_of"
	InvoiceUpdateParamsUnsetFieldShippingCost    InvoiceUpdateParamsUnsetField = "shipping_cost"
	InvoiceUpdateParamsUnsetFieldShippingDetails InvoiceUpdateParamsUnsetField = "shipping_details"
	InvoiceUpdateParamsUnsetFieldTransferData    InvoiceUpdateParamsUnsetField = "transfer_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceUpdateParams) AddUnsetField(field InvoiceUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// List of expected payments and corresponding due dates. Valid only for invoices where `collection_method=send_invoice`.
type InvoiceCreateAmountsDueParams struct {
	// The amount in cents (or local equivalent).
	Amount *int64 `form:"amount" json:"amount"`
	// Number of days from when invoice is finalized until the payment is due.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description"`
	// Date on which a payment plan's payment is due.
	DueDate *int64 `form:"due_date" json:"due_date,omitempty"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type InvoiceCreateAutomaticTaxLiabilityParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for automatic tax lookup for this invoice.
type InvoiceCreateAutomaticTaxParams struct {
	// Whether Stripe automatically computes tax on this invoice. Note that incompatible invoice items (invoice items with manually specified [tax rates](https://docs.stripe.com/api/tax_rates), negative amounts, or `tax_behavior=unspecified`) cannot be added to automatic tax invoices.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *InvoiceCreateAutomaticTaxLiabilityParams `form:"liability" json:"liability,omitempty"`
}

// A list of up to 4 custom fields to be displayed on the invoice.
type InvoiceCreateCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// Time span for the redeemed discount.
type InvoiceCreateDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceCreateDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceCreateDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons and promotion codes to redeem into discounts for the invoice. If not specified, inherits the discount from the invoice's customer. Pass an empty string to avoid inheriting any discounts.
type InvoiceCreateDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceCreateDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// Revise an existing invoice. The new invoice will be created in `status=draft`. See the [revision documentation](https://docs.stripe.com/invoicing/invoice-revisions) for more details.
type InvoiceCreateFromInvoiceParams struct {
	// The relation between the new invoice and the original invoice. Currently, only 'revision' is permitted
	Action *string `form:"action" json:"action"`
	// The `id` of the invoice that will be cloned.
	Invoice *string `form:"invoice" json:"invoice"`
}

// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
type InvoiceCreateIssuerParams struct {
	// The connected account being referenced when `type` is `account`.
	Account *string `form:"account" json:"account,omitempty"`
	// Type of the account referenced in the request.
	Type *string `form:"type" json:"type"`
}

// Settings for Managed Payments for this invoice.
type InvoiceCreateManagedPaymentsParams struct {
	// Set to `true` to enable [Managed Payments](https://docs.stripe.com/payments/managed-payments), Stripe's merchant of record solution.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
}

// Additional fields for Mandate creation
type InvoiceCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// Transaction type of the mandate.
	TransactionType *string `form:"transaction_type" json:"transaction_type,omitempty"`
}

// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsACSSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *InvoiceCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsBACSDebitParams struct {
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate         *string `form:"target_date" json:"target_date,omitempty"`
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsBancontactParams struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
}

// Registration details about the buyer's organization.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams struct {
	// The address the company or entity is registered with.
	RegisteredAddress *AddressParams `form:"registered_address" json:"registered_address,omitempty"`
	// Company or entity name.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
	// The official registration number for the given registration type.
	RegistrationNumber *string `form:"registration_number" json:"registration_number,omitempty"`
	// Type of registration the company or entity holds in their registered country.
	RegistrationType *string `form:"registration_type" json:"registration_type,omitempty"`
	// VAT ID number.
	VAT         *string                                                                                `form:"vat" json:"vat,omitempty"`
	UnsetFields []InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField string

const (
	InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegisteredAddress InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registered_address"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetFieldRegistrationType  InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField = "registration_type"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams) AddUnsetField(field InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParams struct {
	// Registration details about the buyer's organization.
	CompanyDetails *InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsParams `form:"company_details" json:"company_details,omitempty"`
	// An identifier or reference that this payment corresponds to.
	Reference   *string                                                                  `form:"reference" json:"reference,omitempty"`
	UnsetFields []InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParams.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField string

const (
	InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetFieldCompanyDetails InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField = "company_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParams) AddUnsetField(field InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsBizumParams struct{}

// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsBLIKParams struct{}

// The selected installment plan to use for this invoice.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsPlanParams struct {
	// For `fixed_count` installment plans, this is required. It represents the number of installment payments your customer will make to their credit card.
	Count *int64 `form:"count" json:"count,omitempty"`
	// For `fixed_count` installment plans, this is required. It represents the interval between installment payments your customer will make to their credit card.
	// One of `month`.
	Interval *string `form:"interval" json:"interval,omitempty"`
	// Type of installment plan, one of `fixed_count`, `bonus`, or `revolving`.
	Type *string `form:"type" json:"type"`
}

// Installment configuration for payments attempted on this invoice.
//
// For more information, see the [installments integration guide](https://docs.stripe.com/payments/installments).
type InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParams struct {
	// Setting to true enables installments for this invoice.
	// Setting to false will prevent any selected plan from applying to a payment.
	Enabled *bool `form:"enabled" json:"enabled,omitempty"`
	// The selected installment plan to use for this invoice.
	Plan        *InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsPlanParams        `form:"plan" json:"plan,omitempty"`
	UnsetFields []InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParams.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField string

const (
	InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetFieldPlan InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField = "plan"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParams) AddUnsetField(field InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsCardParams struct {
	// Installment configuration for payments attempted on this invoice.
	//
	// For more information, see the [installments integration guide](https://docs.stripe.com/payments/installments).
	Installments *InvoiceCreatePaymentSettingsPaymentMethodOptionsCardInstallmentsParams `form:"installments" json:"installments,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
}

// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsCheckScanParams struct{}

// Configuration for eu_bank_transfer funding type.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for eu_bank_transfer funding type.
	EUBankTransfer *InvoiceCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// The bank transfer type that can be used for funding. Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type *string `form:"type" json:"type,omitempty"`
}

// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *InvoiceCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
}

// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsIDBankTransferParams struct{}

// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsKonbiniParams struct{}

// Additional fields for Mandate creation.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams struct {
	// The maximum amount that can be collected in a single invoice. If you don't specify a maximum, then there is no limit.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
}

// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation.
	MandateOptions *InvoiceCreatePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsPixParams struct {
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds *int64 `form:"expires_after_seconds" json:"expires_after_seconds,omitempty"`
}

// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsSEPADebitParams struct {
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
}

// Configuration options for setting up an eMandate
type InvoiceCreatePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions *InvoiceCreatePaymentSettingsPaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Provide filters for the linked accounts that the customer can select for the payment method.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams struct {
	// The account subcategories to use to filter for selectable accounts. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []*string `form:"account_subcategories" json:"account_subcategories,omitempty"`
	// ID of the institution to use to filter for selectable accounts.
	Institution *string `form:"institution" json:"institution,omitempty"`
}

// Additional fields for Financial Connections Session creation
type InvoiceCreatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// Provide filters for the linked accounts that the customer can select for the payment method.
	Filters *InvoiceCreatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams `form:"filters" json:"filters,omitempty"`
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
}

// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *InvoiceCreatePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Verification method for the intent
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is `ios` or `android`.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The client type that the end customer will pay from.
	Client *string `form:"client" json:"client,omitempty"`
}

// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsParams struct {
	// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
	ACSSDebit *InvoiceCreatePaymentSettingsPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
	BACSDebit *InvoiceCreatePaymentSettingsPaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
	Bancontact *InvoiceCreatePaymentSettingsPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
	Billie *InvoiceCreatePaymentSettingsPaymentMethodOptionsBillieParams `form:"billie" json:"billie,omitempty"`
	// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
	Bizum *InvoiceCreatePaymentSettingsPaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
	BLIK *InvoiceCreatePaymentSettingsPaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
	Card *InvoiceCreatePaymentSettingsPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
	CheckScan *InvoiceCreatePaymentSettingsPaymentMethodOptionsCheckScanParams `form:"check_scan" json:"check_scan,omitempty"`
	// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
	CustomerBalance *InvoiceCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
	IDBankTransfer *InvoiceCreatePaymentSettingsPaymentMethodOptionsIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
	Konbini *InvoiceCreatePaymentSettingsPaymentMethodOptionsKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
	Payto *InvoiceCreatePaymentSettingsPaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
	Pix *InvoiceCreatePaymentSettingsPaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
	SEPADebit *InvoiceCreatePaymentSettingsPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
	Upi *InvoiceCreatePaymentSettingsPaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
	USBankAccount *InvoiceCreatePaymentSettingsPaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
	WeChatPay   *InvoiceCreatePaymentSettingsPaymentMethodOptionsWeChatPayParams   `form:"wechat_pay" json:"wechat_pay,omitempty"`
	UnsetFields []InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePaymentSettingsPaymentMethodOptionsParams.
type InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField string

const (
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldACSSDebit       InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "acss_debit"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBACSDebit       InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bacs_debit"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBancontact      InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bancontact"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBillie          InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "billie"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBizum           InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bizum"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBLIK            InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "blik"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCard            InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "card"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCheckScan       InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "check_scan"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCustomerBalance InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "customer_balance"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldIDBankTransfer  InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "id_bank_transfer"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldKonbini         InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "konbini"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPayto           InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "payto"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPix             InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "pix"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldSEPADebit       InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "sepa_debit"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUpi             InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "upi"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldUSBankAccount   InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "us_bank_account"
	InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldWeChatPay       InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "wechat_pay"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePaymentSettingsPaymentMethodOptionsParams) AddUnsetField(field InvoiceCreatePaymentSettingsPaymentMethodOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration settings for the PaymentIntent that is generated when the invoice is finalized.
type InvoiceCreatePaymentSettingsParams struct {
	// ID of the mandate to be used for this invoice. It must correspond to the payment method used to pay the invoice, including the invoice's default_payment_method or default_source, if set.
	DefaultMandate *string `form:"default_mandate" json:"default_mandate,omitempty"`
	// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
	PaymentMethodOptions *InvoiceCreatePaymentSettingsPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice).
	PaymentMethodTypes []*string                                      `form:"payment_method_types" json:"payment_method_types,omitempty"`
	UnsetFields        []InvoiceCreatePaymentSettingsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreatePaymentSettingsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreatePaymentSettingsParams.
type InvoiceCreatePaymentSettingsParamsUnsetField string

const (
	InvoiceCreatePaymentSettingsParamsUnsetFieldDefaultMandate     InvoiceCreatePaymentSettingsParamsUnsetField = "default_mandate"
	InvoiceCreatePaymentSettingsParamsUnsetFieldPaymentMethodTypes InvoiceCreatePaymentSettingsParamsUnsetField = "payment_method_types"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreatePaymentSettingsParams) AddUnsetField(field InvoiceCreatePaymentSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Invoice pdf rendering options
type InvoiceCreateRenderingPDFParams struct {
	// Page size for invoice PDF. Can be set to `a4`, `letter`, or `auto`.
	//  If set to `auto`, invoice PDF page size defaults to `a4` for customers with
	//  Japanese locale and `letter` for customers with other locales.
	PageSize *string `form:"page_size" json:"page_size,omitempty"`
}

// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
type InvoiceCreateRenderingParams struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs. One of `exclude_tax` or `include_inclusive_tax`. `include_inclusive_tax` will include inclusive tax (and exclude exclusive tax) in invoice PDF amounts. `exclude_tax` will exclude all tax (inclusive and exclusive alike) from invoice PDF amounts.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// Invoice pdf rendering options
	PDF *InvoiceCreateRenderingPDFParams `form:"pdf" json:"pdf,omitempty"`
	// ID of the invoice rendering template to use for this invoice.
	Template *string `form:"template" json:"template,omitempty"`
	// The specific version of invoice rendering template to use for this invoice.
	TemplateVersion *int64                                   `form:"template_version" json:"template_version,omitempty"`
	UnsetFields     []InvoiceCreateRenderingParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreateRenderingParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreateRenderingParams.
type InvoiceCreateRenderingParamsUnsetField string

const (
	InvoiceCreateRenderingParamsUnsetFieldAmountTaxDisplay InvoiceCreateRenderingParamsUnsetField = "amount_tax_display"
	InvoiceCreateRenderingParamsUnsetFieldTemplateVersion  InvoiceCreateRenderingParamsUnsetField = "template_version"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreateRenderingParams) AddUnsetField(field InvoiceCreateRenderingParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
type InvoiceCreateShippingCostShippingRateDataDeliveryEstimateMaximumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The lower bound of the estimated range. If empty, represents no lower bound.
type InvoiceCreateShippingCostShippingRateDataDeliveryEstimateMinimumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
type InvoiceCreateShippingCostShippingRateDataDeliveryEstimateParams struct {
	// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
	Maximum *InvoiceCreateShippingCostShippingRateDataDeliveryEstimateMaximumParams `form:"maximum" json:"maximum,omitempty"`
	// The lower bound of the estimated range. If empty, represents no lower bound.
	Minimum *InvoiceCreateShippingCostShippingRateDataDeliveryEstimateMinimumParams `form:"minimum" json:"minimum,omitempty"`
}

// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type InvoiceCreateShippingCostShippingRateDataFixedAmountCurrencyOptionsParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
type InvoiceCreateShippingCostShippingRateDataFixedAmountParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*InvoiceCreateShippingCostShippingRateDataFixedAmountCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
}

// Parameters to create a new ad-hoc shipping rate for this order.
type InvoiceCreateShippingCostShippingRateDataParams struct {
	// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DeliveryEstimate *InvoiceCreateShippingCostShippingRateDataDeliveryEstimateParams `form:"delivery_estimate" json:"delivery_estimate,omitempty"`
	// The name of the shipping rate, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DisplayName *string `form:"display_name" json:"display_name"`
	// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
	FixedAmount *InvoiceCreateShippingCostShippingRateDataFixedAmountParams `form:"fixed_amount" json:"fixed_amount,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID. The Shipping tax code is `txcd_92010001`.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// The type of calculation to use on the shipping rate.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreateShippingCostShippingRateDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for the cost of shipping for this invoice.
type InvoiceCreateShippingCostParams struct {
	// The ID of the shipping rate to use for this order.
	ShippingRate *string `form:"shipping_rate" json:"shipping_rate,omitempty"`
	// Parameters to create a new ad-hoc shipping rate for this order.
	ShippingRateData *InvoiceCreateShippingCostShippingRateDataParams `form:"shipping_rate_data" json:"shipping_rate_data,omitempty"`
}

// Shipping details for the invoice. The Invoice PDF will use the `shipping_details` value if it is set, otherwise the PDF will render the shipping address from the customer.
type InvoiceCreateShippingDetailsParams struct {
	// Shipping address
	Address *AddressParams `form:"address" json:"address"`
	// Recipient name.
	Name *string `form:"name" json:"name"`
	// Recipient phone (including extension)
	Phone       *string                                        `form:"phone" json:"phone,omitempty"`
	UnsetFields []InvoiceCreateShippingDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceCreateShippingDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreateShippingDetailsParams.
type InvoiceCreateShippingDetailsParamsUnsetField string

const (
	InvoiceCreateShippingDetailsParamsUnsetFieldPhone InvoiceCreateShippingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreateShippingDetailsParams) AddUnsetField(field InvoiceCreateShippingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If specified, the funds from the invoice will be transferred to the destination and the ID of the resulting transfer will be found on the invoice's charge.
type InvoiceCreateTransferDataParams struct {
	// The amount that will be transferred automatically when the invoice is paid. If no amount is set, the full amount is transferred.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// ID of an existing, connected Stripe account.
	Destination *string `form:"destination" json:"destination"`
}

// This endpoint creates a draft invoice for a given customer. The invoice remains a draft until you [finalize the invoice, which allows you to [pay](/api/invoices/pay) or <a href="/api/invoices/send">send](https://docs.stripe.com/api/invoices/finalize) the invoice to your customers.
type InvoiceCreateParams struct {
	Params `form:"*"`
	// The account tax IDs associated with the invoice. Only editable when the invoice is a draft.
	AccountTaxIDs []*string `form:"account_tax_ids" json:"account_tax_ids,omitempty"`
	// List of expected payments and corresponding due dates. Valid only for invoices where `collection_method=send_invoice`.
	AmountsDue []*InvoiceCreateAmountsDueParams `form:"amounts_due" json:"amounts_due,omitempty"`
	// A fee in cents (or local equivalent) that will be applied to the invoice and transferred to the application owner's Stripe account. The request must be made with an OAuth key or the Stripe-Account header in order to take an application fee. For more information, see the application fees [documentation](https://docs.stripe.com/billing/invoices/connect#collecting-fees).
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// Controls whether Stripe performs [automatic collection](https://docs.stripe.com/invoicing/integration/automatic-advancement-collection) of the invoice. If `false`, the invoice's state doesn't automatically advance without an explicit action. Defaults to false.
	AutoAdvance *bool `form:"auto_advance" json:"auto_advance,omitempty"`
	// The time when this invoice should be scheduled to finalize (up to 5 years in the future). The invoice is finalized at this time if it's still in draft state.
	AutomaticallyFinalizesAt *int64 `form:"automatically_finalizes_at" json:"automatically_finalizes_at,omitempty"`
	// Settings for automatic tax lookup for this invoice.
	AutomaticTax *InvoiceCreateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this invoice using the default source attached to the customer. When sending an invoice, Stripe will email this invoice to the customer with payment instructions. Defaults to `charge_automatically`.
	CollectionMethod *string `form:"collection_method" json:"collection_method,omitempty"`
	// The currency to create this invoice in. Defaults to that of `customer` if not specified.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The ID of the customer to bill.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The ID of the account to bill.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// A list of up to 4 custom fields to be displayed on the invoice.
	CustomFields []*InvoiceCreateCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// The number of days from when the invoice is created until it is due. Valid only for invoices where `collection_method=send_invoice`.
	DaysUntilDue *int64 `form:"days_until_due" json:"days_until_due,omitempty"`
	// The ids of the margins to apply to the invoice. Can be overridden by line item `margins`.
	DefaultMargins []*string `form:"default_margins" json:"default_margins,omitempty"`
	// ID of the default payment method for the invoice. It must belong to the customer associated with the invoice. If not set, defaults to the subscription's default payment method, if any, or to the default payment method in the customer's invoice settings.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// ID of the default payment source for the invoice. It must belong to the customer associated with the invoice and be in a chargeable state. If not set, defaults to the subscription's default source, if any, or to the customer's default source.
	DefaultSource *string `form:"default_source" json:"default_source,omitempty"`
	// The tax rates that will apply to any line item that does not have `tax_rates` set.
	DefaultTaxRates []*string `form:"default_tax_rates" json:"default_tax_rates,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users. Referenced as 'memo' in the Dashboard.
	Description *string `form:"description" json:"description,omitempty"`
	// The coupons and promotion codes to redeem into discounts for the invoice. If not specified, inherits the discount from the invoice's customer. Pass an empty string to avoid inheriting any discounts.
	Discounts []*InvoiceCreateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The date on which payment for this invoice is due. Valid only for invoices where `collection_method=send_invoice`.
	DueDate *int64 `form:"due_date" json:"due_date,omitempty"`
	// The date when this invoice is in effect. Same as `finalized_at` unless overwritten. When defined, this value replaces the system-generated 'Date of issue' printed on the invoice PDF and receipt.
	EffectiveAt *int64 `form:"effective_at" json:"effective_at,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Footer to be displayed on the invoice.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Revise an existing invoice. The new invoice will be created in `status=draft`. See the [revision documentation](https://docs.stripe.com/invoicing/invoice-revisions) for more details.
	FromInvoice *InvoiceCreateFromInvoiceParams `form:"from_invoice" json:"from_invoice,omitempty"`
	// The connected account that issues the invoice. The invoice is presented with the branding and support information of the specified account.
	Issuer *InvoiceCreateIssuerParams `form:"issuer" json:"issuer,omitempty"`
	// Settings for Managed Payments for this invoice.
	ManagedPayments *InvoiceCreateManagedPaymentsParams `form:"managed_payments" json:"managed_payments,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Set the number for this invoice. If no number is present then a number will be assigned automatically when the invoice is finalized. In many markets, regulations require invoices to be unique, sequential and / or gapless. You are responsible for ensuring this is true across all your different invoicing systems in the event that you edit the invoice number using our API. If you use only Stripe for your invoices and do not change invoice numbers, Stripe handles this aspect of compliance for you automatically.
	Number *string `form:"number" json:"number,omitempty"`
	// The account (if any) for which the funds of the invoice payment are intended. If set, the invoice will be presented with the branding and support information of the specified account. See the [Invoices with Connect](https://docs.stripe.com/billing/invoices/connect) documentation for details.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// Configuration settings for the PaymentIntent that is generated when the invoice is finalized.
	PaymentSettings *InvoiceCreatePaymentSettingsParams `form:"payment_settings" json:"payment_settings,omitempty"`
	// How to handle pending invoice items on invoice creation. Defaults to `exclude` if the parameter is omitted.
	PendingInvoiceItemsBehavior *string `form:"pending_invoice_items_behavior" json:"pending_invoice_items_behavior,omitempty"`
	// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
	Rendering *InvoiceCreateRenderingParams `form:"rendering" json:"rendering,omitempty"`
	// Settings for the cost of shipping for this invoice.
	ShippingCost *InvoiceCreateShippingCostParams `form:"shipping_cost" json:"shipping_cost,omitempty"`
	// Shipping details for the invoice. The Invoice PDF will use the `shipping_details` value if it is set, otherwise the PDF will render the shipping address from the customer.
	ShippingDetails *InvoiceCreateShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	// Extra information about a charge for the customer's credit card statement. It must contain at least one letter. If not specified and this invoice is part of a subscription, the default `statement_descriptor` will be set to the first subscription item's product's `statement_descriptor`.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// The ID of the subscription to invoice, if any. If set, the created invoice will only include pending invoice items for that subscription. The subscription's billing cycle and regular subscription events won't be affected.
	Subscription *string `form:"subscription" json:"subscription,omitempty"`
	// If specified, the funds from the invoice will be transferred to the destination and the ID of the resulting transfer will be found on the invoice's charge.
	TransferData *InvoiceCreateTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	UnsetFields  []InvoiceCreateParamsUnsetField  `form:"-" json:"-"`
}

// InvoiceCreateParamsUnsetField is the list of fields that can be cleared/unset on InvoiceCreateParams.
type InvoiceCreateParamsUnsetField string

const (
	InvoiceCreateParamsUnsetFieldAccountTaxIDs InvoiceCreateParamsUnsetField = "account_tax_ids"
	InvoiceCreateParamsUnsetFieldAmountsDue    InvoiceCreateParamsUnsetField = "amounts_due"
	InvoiceCreateParamsUnsetFieldCustomFields  InvoiceCreateParamsUnsetField = "custom_fields"
	InvoiceCreateParamsUnsetFieldDiscounts     InvoiceCreateParamsUnsetField = "discounts"
	InvoiceCreateParamsUnsetFieldMetadata      InvoiceCreateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceCreateParams) AddUnsetField(field InvoiceCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// List of expected payments and corresponding due dates. This value will be null for invoices where collection_method=charge_automatically.
type InvoiceAmountsDue struct {
	// Incremental amount due for this payment in cents (or local equivalent).
	Amount int64 `json:"amount"`
	// The amount in cents (or local equivalent) that was paid for this payment.
	AmountPaid int64 `json:"amount_paid"`
	// The difference between the payment's amount and amount_paid, in cents (or local equivalent).
	AmountRemaining int64 `json:"amount_remaining"`
	// Number of days from when invoice is finalized until the payment is due.
	DaysUntilDue int64 `json:"days_until_due"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Date on which a payment plan's payment is due.
	DueDate int64 `json:"due_date"`
	// Timestamp when the payment was paid.
	PaidAt int64 `json:"paid_at"`
	// The status of the payment, one of `open`, `paid`, or `past_due`
	Status InvoiceAmountsDueStatus `json:"status"`
}

// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
type InvoiceAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason struct {
	// The parameter that prevented `automatic_tax` from being enabled (for example `default_tax_rates`).
	ConflictingField string `json:"conflicting_field"`
}

// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
type InvoiceAutomaticTaxEnablementDetails struct {
	// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
	IntegrationConfigurationDisabledReason *InvoiceAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason `json:"integration_configuration_disabled_reason"`
	// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
	Source InvoiceAutomaticTaxEnablementDetailsSource `json:"source"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type InvoiceAutomaticTaxLiability struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type InvoiceAutomaticTaxLiabilityType `json:"type"`
}
type InvoiceAutomaticTax struct {
	// If Stripe disabled automatic tax, this enum describes why.
	DisabledReason InvoiceAutomaticTaxDisabledReason `json:"disabled_reason"`
	// Whether Stripe automatically computes tax on this invoice. Note that incompatible invoice items (invoice items with manually specified [tax rates](https://docs.stripe.com/api/tax_rates), negative amounts, or `tax_behavior=unspecified`) cannot be added to automatic tax invoices.
	Enabled bool `json:"enabled"`
	// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
	EnablementDetails *InvoiceAutomaticTaxEnablementDetails `json:"enablement_details,omitempty"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *InvoiceAutomaticTaxLiability `json:"liability"`
	// The tax provider powering automatic tax.
	Provider string `json:"provider"`
	// The status of the most recent automated tax calculation for this invoice.
	Status InvoiceAutomaticTaxStatus `json:"status"`
}

// The confirmation secret associated with this invoice. Currently, this contains the client_secret of the PaymentIntent that Stripe creates during invoice finalization.
type InvoiceConfirmationSecret struct {
	// The client_secret of the payment that Stripe creates for the invoice after finalization.
	ClientSecret string `json:"client_secret"`
	// The type of client_secret. Currently this is always payment_intent, referencing the default payment_intent that Stripe creates during invoice finalization
	Type string `json:"type"`
}

// Custom fields displayed on the invoice.
type InvoiceCustomField struct {
	// The name of the custom field.
	Name string `json:"name"`
	// The value of the custom field.
	Value string `json:"value"`
}

// The customer balance amounts applied to this invoice.
type InvoiceCustomerBalance struct {
	// The total amount of customer balance applied to this invoice (automatically + manually).
	AppliedBalance int64 `json:"applied_balance"`
	// The amount of customer balance automatically applied during invoice finalization.
	AutomaticallyAppliedBalance int64 `json:"automatically_applied_balance"`
	// The total amount of customer balance manually applied after finalization.
	ManuallyAppliedBalance int64 `json:"manually_applied_balance"`
}

// The customer's tax IDs. Until the invoice is finalized, this field will contain the same tax IDs as `customer.tax_ids`. Once the invoice is finalized, this field will no longer be updated.
type InvoiceCustomerTaxID struct {
	// The type of the tax ID, one of `ad_nrt`, `ar_cuit`, `eu_vat`, `bo_tin`, `br_cnpj`, `br_cpf`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `eu_oss_vat`, `hr_oib`, `pe_ruc`, `ro_tin`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, `vn_tin`, `gb_vat`, `nz_gst`, `au_abn`, `au_arn`, `in_gst`, `no_vat`, `no_voec`, `za_vat`, `ch_vat`, `mx_rfc`, `sg_uen`, `ru_inn`, `ru_kpp`, `ca_bn`, `hk_br`, `es_cif`, `pl_nip`, `it_cf`, `fo_vat`, `gi_tin`, `py_ruc`, `tw_vat`, `th_vat`, `jp_cn`, `jp_rn`, `jp_trn`, `li_uid`, `li_vat`, `lk_vat`, `my_itn`, `us_ein`, `kr_brn`, `ca_qst`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `my_sst`, `sg_gst`, `ae_trn`, `cl_tin`, `sa_vat`, `id_npwp`, `my_frp`, `il_vat`, `ge_vat`, `ua_vat`, `is_vat`, `bg_uic`, `hu_tin`, `si_tin`, `ke_pin`, `tr_tin`, `eg_tin`, `ph_tin`, `al_tin`, `bh_vat`, `kz_bin`, `ng_tin`, `om_vat`, `de_stn`, `ch_uid`, `tz_vat`, `uz_vat`, `uz_tin`, `md_vat`, `ma_vat`, `by_tin`, `ao_tin`, `bs_tin`, `bb_tin`, `cd_nif`, `mr_nif`, `me_pib`, `zw_tin`, `ba_tin`, `gn_nif`, `mk_vat`, `sr_fin`, `sn_ninea`, `am_tin`, `np_pan`, `tj_tin`, `ug_tin`, `zm_tin`, `kh_tin`, `aw_tin`, `az_tin`, `bd_bin`, `au_acn`, `nz_bn`, `pt_nif`, `cz_dic`, `fr_siret`, `fr_siren`, `fr_spi`, `sm_coe`, `tt_vat`, `tt_bir`, `mu_vat`, `mz_nuit`, `au_wpn`, `md_cf`, `is_kt`, `bj_ifu`, `et_tin`, `kg_tin`, `la_tin`, `cm_niu`, `cv_nif`, `bf_ifu`, `ic_nif`, `gh_tin`, `bw_vat`, `ci_vat`, or `unknown`
	Type *TaxIDType `json:"type"`
	// The value of the tax ID.
	Value string `json:"value"`
}

// Details of the invoice that was cloned. See the [revision documentation](https://docs.stripe.com/invoicing/invoice-revisions) for more details.
type InvoiceFromInvoice struct {
	// The relation between this invoice and the cloned invoice
	Action string `json:"action"`
	// The invoice that was cloned.
	Invoice *Invoice `json:"invoice"`
}
type InvoiceIssuer struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type InvoiceIssuerType `json:"type"`
}
type InvoiceManagedPayments struct {
	// Set to `true` to enable [Managed Payments](https://docs.stripe.com/payments/managed-payments), Stripe's merchant of record solution, for this session.
	Enabled bool `json:"enabled"`
}

// Details about the billing group that generated this invoice
type InvoiceParentBillingGroupDetails struct {
	// The billing group that generated this invoice
	BillingGroup string `json:"billing_group"`
}

// Details about the contract that generated this invoice
type InvoiceParentContractDetails struct {
	// The reason the contract generated this invoice.
	BillingReason InvoiceParentContractDetailsBillingReason `json:"billing_reason"`
	// The contract that generated this invoice
	Contract string `json:"contract"`
}

// Details about the quote that generated this invoice
type InvoiceParentQuoteDetails struct {
	// The quote that generated this invoice
	Quote string `json:"quote"`
}

// Details about the schedule that generated this invoice
type InvoiceParentScheduleDetails struct {
	// The schedule that generated this invoice
	Schedule string `json:"schedule"`
	// The subscription associated with this schedule
	Subscription *Subscription `json:"subscription"`
}

// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
type InvoiceParentSubscriptionDetailsPauseCollection struct {
	// The payment collection behavior for this subscription while paused.
	Behavior InvoiceParentSubscriptionDetailsPauseCollectionBehavior `json:"behavior"`
	// The time after which the subscription will resume collecting payments.
	ResumesAt int64 `json:"resumes_at"`
}

// Details about the subscription that generated this invoice
type InvoiceParentSubscriptionDetails struct {
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) defined as subscription metadata when an invoice is created. Becomes an immutable snapshot of the subscription metadata at the time of invoice finalization.
	//  *Note: This attribute is populated only for invoices created on or after June 29, 2023.*
	Metadata map[string]string `json:"metadata"`
	// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
	PauseCollection *InvoiceParentSubscriptionDetailsPauseCollection `json:"pause_collection,omitempty"`
	// The subscription that generated this invoice
	Subscription *Subscription `json:"subscription"`
	// Only set for upcoming invoices that preview prorations. The time used to calculate prorations.
	SubscriptionProrationDate int64 `json:"subscription_proration_date,omitempty"`
}

// The parent that generated this invoice
type InvoiceParent struct {
	// Details about the billing group that generated this invoice
	BillingGroupDetails *InvoiceParentBillingGroupDetails `json:"billing_group_details,omitempty"`
	// Details about the contract that generated this invoice
	ContractDetails *InvoiceParentContractDetails `json:"contract_details,omitempty"`
	// Details about the quote that generated this invoice
	QuoteDetails *InvoiceParentQuoteDetails `json:"quote_details"`
	// Details about the schedule that generated this invoice
	ScheduleDetails *InvoiceParentScheduleDetails `json:"schedule_details,omitempty"`
	// Details about the subscription that generated this invoice
	SubscriptionDetails *InvoiceParentSubscriptionDetails `json:"subscription_details"`
	// The type of parent that generated this invoice
	Type InvoiceParentType `json:"type"`
}
type InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptions struct {
	// Transaction type of the mandate.
	TransactionType InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType `json:"transaction_type"`
}

// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsACSSDebit struct {
	MandateOptions *InvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptions `json:"mandate_options,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod InvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod `json:"verification_method,omitempty"`
}

// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBACSDebit struct {
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate         string                                                                `json:"target_date,omitempty"`
	VerificationMethod InvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod `json:"verification_method,omitempty"`
}

// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBancontact struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage string `json:"preferred_language"`
}
type InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetails struct {
	RegisteredAddress *Address `json:"registered_address,omitempty"`
	// Company or entity name.
	RegisteredName string `json:"registered_name"`
	// The official registration number for the given registration type.
	RegistrationNumber string `json:"registration_number"`
	// Type of registration the company or entity holds in their registered country.
	RegistrationType InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType `json:"registration_type,omitempty"`
	// VAT ID number.
	VAT string `json:"vat"`
}

// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBillie struct {
	CompanyDetails *InvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetails `json:"company_details,omitempty"`
	// An identifier or reference that this payment corresponds to.
	Reference string `json:"reference,omitempty"`
}

// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBizum struct{}

// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsBLIK struct{}
type InvoicePaymentSettingsPaymentMethodOptionsCardInstallments struct {
	// Whether Installments are enabled for this Invoice.
	Enabled bool `json:"enabled"`
}

// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsCard struct {
	Installments *InvoicePaymentSettingsPaymentMethodOptionsCardInstallments `json:"installments,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure `json:"request_three_d_secure"`
}

// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsCheckScan struct{}
type InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country string `json:"country"`
}
type InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer struct {
	EUBankTransfer *InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer `json:"eu_bank_transfer,omitempty"`
	// The bank transfer type that can be used for funding. Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type string `json:"type"`
}

// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsCustomerBalance struct {
	BankTransfer *InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer `json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType `json:"funding_type"`
}

// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsIDBankTransfer struct{}

// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsKonbini struct{}
type InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptions struct {
	// The maximum amount that can be collected in a single invoice. If you don't specify a maximum, then there is no limit.
	Amount int64 `json:"amount"`
	// Only `maximum` is supported.
	AmountType InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType `json:"amount_type"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose `json:"purpose"`
}

// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsPayto struct {
	MandateOptions *InvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptions `json:"mandate_options,omitempty"`
}

// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsPix struct {
	// Determines if the amount includes the IOF tax.
	AmountIncludesIof InvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof `json:"amount_includes_iof"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds int64 `json:"expires_after_seconds,omitempty"`
}

// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsSEPADebit struct {
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate string `json:"target_date,omitempty"`
}
type InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptions struct {
	// Amount to be charged for future payments.
	Amount int64 `json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType `json:"amount_type"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description string `json:"description"`
	// End date of the mandate or subscription.
	EndDate int64 `json:"end_date"`
}

// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsUpi struct {
	MandateOptions *InvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptions `json:"mandate_options,omitempty"`
}
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters struct {
	// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory `json:"account_subcategories,omitempty"`
	// The institution to use to filter for possible accounts to link.
	Institution string `json:"institution,omitempty"`
}
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnections struct {
	Filters *InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters `json:"filters,omitempty"`
	// The list of permissions to request. The `payment_method` permission must be included.
	Permissions []InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission `json:"permissions,omitempty"`
	// Data features requested to be retrieved upon account creation.
	Prefetch []InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch `json:"prefetch"`
}

// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsUSBankAccount struct {
	FinancialConnections *InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnections `json:"financial_connections,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod InvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod `json:"verification_method,omitempty"`
}

// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptionsWeChatPay struct {
	// The app ID registered with WeChat Pay. Only required when client is `ios` or `android`.
	AppID string `json:"app_id,omitempty"`
	// The client type that the end customer will pay from.
	Client InvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient `json:"client,omitempty"`
}

// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
type InvoicePaymentSettingsPaymentMethodOptions struct {
	// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
	ACSSDebit *InvoicePaymentSettingsPaymentMethodOptionsACSSDebit `json:"acss_debit"`
	// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
	BACSDebit *InvoicePaymentSettingsPaymentMethodOptionsBACSDebit `json:"bacs_debit,omitempty"`
	// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
	Bancontact *InvoicePaymentSettingsPaymentMethodOptionsBancontact `json:"bancontact"`
	// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
	Billie *InvoicePaymentSettingsPaymentMethodOptionsBillie `json:"billie,omitempty"`
	// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
	Bizum *InvoicePaymentSettingsPaymentMethodOptionsBizum `json:"bizum,omitempty"`
	// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
	BLIK *InvoicePaymentSettingsPaymentMethodOptionsBLIK `json:"blik,omitempty"`
	// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
	Card *InvoicePaymentSettingsPaymentMethodOptionsCard `json:"card"`
	// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
	CheckScan *InvoicePaymentSettingsPaymentMethodOptionsCheckScan `json:"check_scan,omitempty"`
	// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
	CustomerBalance *InvoicePaymentSettingsPaymentMethodOptionsCustomerBalance `json:"customer_balance"`
	// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
	IDBankTransfer *InvoicePaymentSettingsPaymentMethodOptionsIDBankTransfer `json:"id_bank_transfer,omitempty"`
	// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
	Konbini *InvoicePaymentSettingsPaymentMethodOptionsKonbini `json:"konbini"`
	// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
	Payto *InvoicePaymentSettingsPaymentMethodOptionsPayto `json:"payto"`
	// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
	Pix *InvoicePaymentSettingsPaymentMethodOptionsPix `json:"pix"`
	// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
	SEPADebit *InvoicePaymentSettingsPaymentMethodOptionsSEPADebit `json:"sepa_debit"`
	// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
	Upi *InvoicePaymentSettingsPaymentMethodOptionsUpi `json:"upi"`
	// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
	USBankAccount *InvoicePaymentSettingsPaymentMethodOptionsUSBankAccount `json:"us_bank_account"`
	// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
	WeChatPay *InvoicePaymentSettingsPaymentMethodOptionsWeChatPay `json:"wechat_pay,omitempty"`
}
type InvoicePaymentSettings struct {
	// ID of the mandate to be used for this invoice. It must correspond to the payment method used to pay the invoice, including the invoice's default_payment_method or default_source, if set.
	DefaultMandate string `json:"default_mandate"`
	// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
	PaymentMethodOptions *InvoicePaymentSettingsPaymentMethodOptions `json:"payment_method_options"`
	// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice).
	PaymentMethodTypes []InvoicePaymentSettingsPaymentMethodType `json:"payment_method_types"`
}

// Invoice pdf rendering options
type InvoiceRenderingPDF struct {
	// Page size of invoice pdf. Options include a4, letter, and auto. If set to auto, page size will be switched to a4 or letter based on customer locale.
	PageSize InvoiceRenderingPDFPageSize `json:"page_size"`
}

// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
type InvoiceRendering struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs.
	AmountTaxDisplay string `json:"amount_tax_display"`
	// Invoice pdf rendering options
	PDF *InvoiceRenderingPDF `json:"pdf"`
	// ID of the rendering template that the invoice is formatted by.
	Template string `json:"template"`
	// Version of the rendering template that the invoice is using.
	TemplateVersion int64 `json:"template_version"`
}

// The taxes applied to the shipping rate.
type InvoiceShippingCostTax struct {
	// Amount of tax applied for this rate.
	Amount int64 `json:"amount"`
	// Tax rates can be applied to [invoices](https://docs.stripe.com/invoicing/taxes/tax-rates), [subscriptions](https://docs.stripe.com/billing/taxes/tax-rates) and [Checkout Sessions](https://docs.stripe.com/payments/checkout/use-manual-tax-rates) to collect tax.
	//
	// Related guide: [Tax rates](https://docs.stripe.com/billing/taxes/tax-rates)
	Rate *TaxRate `json:"rate"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason InvoiceShippingCostTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
}

// The details of the cost of shipping, including the ShippingRate applied on the invoice.
type InvoiceShippingCost struct {
	// Total shipping cost before any taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total tax amount applied due to shipping costs. If no tax was applied, defaults to 0.
	AmountTax int64 `json:"amount_tax"`
	// Total shipping cost after taxes are applied.
	AmountTotal int64 `json:"amount_total"`
	// The ID of the ShippingRate for this invoice.
	ShippingRate *ShippingRate `json:"shipping_rate"`
	// The taxes applied to the shipping rate.
	Taxes []*InvoiceShippingCostTax `json:"taxes,omitempty"`
}
type InvoiceStatusDetailsUncollectible struct {
	// The reason why the invoice is uncollectible.
	Reason InvoiceStatusDetailsUncollectibleReason `json:"reason"`
}
type InvoiceStatusDetails struct {
	Uncollectible *InvoiceStatusDetailsUncollectible `json:"uncollectible,omitempty"`
}
type InvoiceStatusTransitions struct {
	// The time that the invoice draft was finalized.
	FinalizedAt int64 `json:"finalized_at"`
	// The time that the invoice was marked uncollectible.
	MarkedUncollectibleAt int64 `json:"marked_uncollectible_at"`
	// The time that the invoice was paid.
	PaidAt int64 `json:"paid_at"`
	// The time that the invoice was voided.
	VoidedAt int64 `json:"voided_at"`
}

// Indicates which line items triggered a threshold invoice.
type InvoiceThresholdReasonItemReason struct {
	// The IDs of the line items that triggered the threshold invoice.
	LineItemIDs []string `json:"line_item_ids"`
	// The quantity threshold boundary that applied to the given line item.
	UsageGTE int64 `json:"usage_gte"`
}
type InvoiceThresholdReason struct {
	// The total invoice amount threshold boundary if it triggered the threshold invoice.
	AmountGTE int64 `json:"amount_gte"`
	// Indicates which line items triggered a threshold invoice.
	ItemReasons []*InvoiceThresholdReasonItemReason `json:"item_reasons"`
}

// The aggregate amounts calculated per discount across all line items.
type InvoiceTotalDiscountAmount struct {
	// The amount, in cents (or local equivalent), of the discount.
	Amount int64 `json:"amount"`
	// The discount that was applied to get this discount amount.
	Discount *Discount `json:"discount"`
}

// The aggregate amounts calculated per margin across all line items.
type InvoiceTotalMarginAmount struct {
	// The amount, in cents (or local equivalent), of the reduction in line item amount.
	Amount int64 `json:"amount"`
	// The margin that was applied to get this margin amount.
	Margin *Margin `json:"margin"`
}

// Contains pretax credit amounts (ex: discount, credit grants, etc) that apply to this invoice. This is a combined list of total_pretax_credit_amounts across all invoice line items.
type InvoiceTotalPretaxCreditAmount struct {
	// The amount, in cents (or local equivalent), of the pretax credit amount.
	Amount int64 `json:"amount"`
	// The credit balance transaction that was applied to get this pretax credit amount.
	CreditBalanceTransaction *BillingCreditBalanceTransaction `json:"credit_balance_transaction,omitempty"`
	// The discount that was applied to get this pretax credit amount.
	Discount *Discount `json:"discount,omitempty"`
	// The margin that was applied to get this pretax credit amount.
	Margin *Margin `json:"margin,omitempty"`
	// Type of the pretax credit amount referenced.
	Type InvoiceTotalPretaxCreditAmountType `json:"type"`
}

// Additional details about the tax rate. Only present when `type` is `tax_rate_details`.
type InvoiceTotalTaxTaxRateDetails struct {
	// ID of the tax rate
	TaxRate *TaxRate `json:"tax_rate"`
}

// The aggregate tax information of all line items.
type InvoiceTotalTax struct {
	// The amount of the tax, in cents (or local equivalent).
	Amount int64 `json:"amount"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason InvoiceTotalTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
	// Whether this tax is inclusive or exclusive.
	TaxBehavior InvoiceTotalTaxTaxBehavior `json:"tax_behavior"`
	// Additional details about the tax rate. Only present when `type` is `tax_rate_details`.
	TaxRateDetails *InvoiceTotalTaxTaxRateDetails `json:"tax_rate_details"`
	// The type of tax information.
	Type InvoiceTotalTaxType `json:"type"`
}

// Invoices are statements of amounts owed by a customer, and are either
// generated one-off, or generated periodically from a subscription.
//
// They contain [invoice items](https://docs.stripe.com/api#invoiceitems), and proration adjustments
// that may be caused by subscription upgrades/downgrades (if necessary).
//
// If your invoice is configured to be billed through automatic charges,
// Stripe automatically finalizes your invoice and attempts payment. Note
// that finalizing the invoice,
// [when automatic](https://docs.stripe.com/invoicing/integration/automatic-advancement-collection), does
// not happen immediately as the invoice is created. Stripe waits
// until one hour after the last webhook was successfully sent (or the last
// webhook timed out after failing). If you (and the platforms you may have
// connected to) have no webhooks configured, Stripe waits one hour after
// creation to finalize the invoice.
//
// If your invoice is configured to be billed by sending an email, then based on your
// [email settings](https://dashboard.stripe.com/account/billing/automatic),
// Stripe will email the invoice to your customer and await payment. These
// emails can contain a link to a hosted page to pay the invoice.
//
// Stripe applies any customer credit on the account before determining the
// amount due for the invoice (i.e., the amount that will be actually
// charged). If the amount due for the invoice is less than Stripe's [minimum allowed charge
// per currency](https://docs.stripe.com/docs/currencies#minimum-and-maximum-charge-amounts), the
// invoice is automatically marked paid, and we add the amount due to the
// customer's credit balance which is applied to the next invoice.
//
// More details on the customer's credit balance are
// [here](https://docs.stripe.com/billing/customer/balance).
//
// Related guide: [Send invoices to customers](https://docs.stripe.com/billing/invoices/sending)
type Invoice struct {
	APIResource
	// The country of the business associated with this invoice, most often the business creating the invoice.
	AccountCountry string `json:"account_country"`
	// The public name of the business associated with this invoice, most often the business creating the invoice.
	AccountName string `json:"account_name"`
	// The account tax IDs associated with the invoice. Only editable when the invoice is a draft.
	AccountTaxIDs []*TaxID `json:"account_tax_ids"`
	// Final amount due at this time for this invoice. If the invoice's total is smaller than the minimum charge amount, for example, or if there is account credit that can be applied to the invoice, the `amount_due` may be 0. If there is a positive `starting_balance` for the invoice (the customer owes money), the `amount_due` will also take that into account. The charge that gets generated for the invoice will be for the amount specified in `amount_due`.
	AmountDue int64 `json:"amount_due"`
	// Amount that was overpaid on the invoice. The amount overpaid is credited to the customer's credit balance.
	AmountOverpaid int64 `json:"amount_overpaid"`
	// The amount, in cents (or local equivalent), that was paid.
	AmountPaid int64 `json:"amount_paid"`
	// Amount, in cents (or local equivalent), that was paid on the invoice outside of Stripe.
	AmountPaidOffStripe int64 `json:"amount_paid_off_stripe,omitempty"`
	// The difference between amount_due and amount_paid, in cents (or local equivalent).
	AmountRemaining int64 `json:"amount_remaining"`
	// List of expected payments and corresponding due dates. This value will be null for invoices where collection_method=charge_automatically.
	AmountsDue []*InvoiceAmountsDue `json:"amounts_due,omitempty"`
	// This is the sum of all the shipping amounts.
	AmountShipping int64 `json:"amount_shipping"`
	// ID of the Connect Application that created the invoice.
	Application *Application `json:"application"`
	// Number of payment attempts made for this invoice, from the perspective of the payment retry schedule. Any payment attempt counts as the first attempt, and subsequently only automatic retries increment the attempt count. In other words, manual payment attempts after the first attempt do not affect the retry schedule. If a failure is returned with a non-retryable return code, the invoice can no longer be retried unless a new payment method is obtained. Retries will continue to be scheduled, and attempt_count will continue to increment, but retries will only be executed if a new payment method is obtained.
	AttemptCount int64 `json:"attempt_count"`
	// Whether an attempt has been made to pay the invoice. An invoice is not attempted until 1 hour after the `invoice.created` webhook, for example, so you might not want to display that invoice as unpaid to your users.
	Attempted bool `json:"attempted"`
	// Controls whether Stripe performs [automatic collection](https://docs.stripe.com/invoicing/integration/automatic-advancement-collection) of the invoice. If `false`, the invoice's state doesn't automatically advance without an explicit action.
	AutoAdvance bool `json:"auto_advance,omitempty"`
	// The time when this invoice is currently scheduled to be automatically finalized. The field will be `null` if the invoice is not scheduled to finalize in the future. If the invoice is not in the draft state, this field will always be `null` - see `finalized_at` for the time when an already-finalized invoice was finalized.
	AutomaticallyFinalizesAt int64                `json:"automatically_finalizes_at"`
	AutomaticTax             *InvoiceAutomaticTax `json:"automatic_tax"`
	// Indicates the reason why the invoice was created.
	//
	// * `manual`: Unrelated to a subscription, for example, created via the invoice editor.
	// * `subscription`: No longer in use. Applies to subscriptions from before May 2018 where no distinction was made between updates, cycles, and thresholds.
	// * `subscription_create`: A new subscription was created.
	// * `subscription_cycle`: A subscription advanced into a new period.
	// * `subscription_threshold`: A subscription reached a billing threshold.
	// * `subscription_update`: A subscription was updated.
	// * `upcoming`: Reserved for upcoming invoices created through the Create Preview Invoice API or when an `invoice.upcoming` event is generated for an upcoming invoice on a subscription.
	BillingReason InvoiceBillingReason `json:"billing_reason"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this invoice using the default source attached to the customer. When sending an invoice, Stripe will email this invoice to the customer with payment instructions.
	CollectionMethod InvoiceCollectionMethod `json:"collection_method"`
	// The confirmation secret associated with this invoice. Currently, this contains the client_secret of the PaymentIntent that Stripe creates during invoice finalization.
	ConfirmationSecret *InvoiceConfirmationSecret `json:"confirmation_secret,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// The ID of the customer to bill.
	Customer *Customer `json:"customer"`
	// The ID of the account representing the customer to bill.
	CustomerAccount string `json:"customer_account"`
	// The customer's address. Until the invoice is finalized, this field will equal `customer.address`. Once the invoice is finalized, this field will no longer be updated.
	CustomerAddress *Address `json:"customer_address"`
	// The customer balance amounts applied to this invoice.
	CustomerBalance *InvoiceCustomerBalance `json:"customer_balance,omitempty"`
	// The customer's email. Until the invoice is finalized, this field will equal `customer.email`. Once the invoice is finalized, this field will no longer be updated.
	CustomerEmail string `json:"customer_email"`
	// The customer's name. Until the invoice is finalized, this field will equal `customer.name`. Once the invoice is finalized, this field will no longer be updated.
	CustomerName string `json:"customer_name"`
	// The customer's phone number. Until the invoice is finalized, this field will equal `customer.phone`. Once the invoice is finalized, this field will no longer be updated.
	CustomerPhone string `json:"customer_phone"`
	// The customer's shipping information. Until the invoice is finalized, this field will equal `customer.shipping`. Once the invoice is finalized, this field will no longer be updated.
	CustomerShipping *ShippingDetails `json:"customer_shipping"`
	// The customer's tax exempt status. Until the invoice is finalized, this field will equal `customer.tax_exempt`. Once the invoice is finalized, this field will no longer be updated.
	CustomerTaxExempt *CustomerTaxExempt `json:"customer_tax_exempt"`
	// The customer's tax IDs. Until the invoice is finalized, this field will contain the same tax IDs as `customer.tax_ids`. Once the invoice is finalized, this field will no longer be updated.
	CustomerTaxIDs []*InvoiceCustomerTaxID `json:"customer_tax_ids,omitempty"`
	// Custom fields displayed on the invoice.
	CustomFields []*InvoiceCustomField `json:"custom_fields"`
	// The margins applied to the invoice. Can be overridden by line item `margins`. Use `expand[]=default_margins` to expand each margin.
	DefaultMargins []*Margin `json:"default_margins,omitempty"`
	// ID of the default payment method for the invoice. It must belong to the customer associated with the invoice. If not set, defaults to the subscription's default payment method, if any, or to the default payment method in the customer's invoice settings.
	DefaultPaymentMethod *PaymentMethod `json:"default_payment_method"`
	// ID of the default payment source for the invoice. It must belong to the customer associated with the invoice and be in a chargeable state. If not set, defaults to the subscription's default source, if any, or to the customer's default source.
	DefaultSource *PaymentSource `json:"default_source"`
	// The tax rates applied to this invoice, if any.
	DefaultTaxRates []*TaxRate `json:"default_tax_rates"`
	Deleted         bool       `json:"deleted,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users. Referenced as 'memo' in the Dashboard.
	Description string `json:"description"`
	// The discounts applied to the invoice. Line item discounts are applied before invoice discounts. Use `expand[]=discounts` to expand each discount.
	Discounts []*Discount `json:"discounts"`
	// The date on which payment for this invoice is due. This value will be `null` for invoices where `collection_method=charge_automatically`.
	DueDate int64 `json:"due_date"`
	// The date when this invoice is in effect. Same as `finalized_at` unless overwritten. When defined, this value replaces the system-generated 'Date of issue' printed on the invoice PDF and receipt.
	EffectiveAt int64 `json:"effective_at"`
	// Ending customer balance after the invoice is finalized. Invoices are finalized approximately an hour after successful webhook delivery or when payment collection is attempted for the invoice. If the invoice has not been finalized yet, this will be null.
	EndingBalance int64 `json:"ending_balance"`
	// Footer displayed on the invoice.
	Footer string `json:"footer"`
	// Details of the invoice that was cloned. See the [revision documentation](https://docs.stripe.com/invoicing/invoice-revisions) for more details.
	FromInvoice *InvoiceFromInvoice `json:"from_invoice"`
	// The URL for the hosted invoice page, which allows customers to view and pay an invoice. If the invoice has not been finalized yet, this will be null.
	HostedInvoiceURL string `json:"hosted_invoice_url,omitempty"`
	// Unique identifier for the object. For preview invoices created using the [create preview](https://stripe.com/docs/api/invoices/create_preview) endpoint, this id will be prefixed with `upcoming_in`.
	ID string `json:"id"`
	// The link to download the PDF for the invoice. If the invoice has not been finalized yet, this will be null.
	InvoicePDF string         `json:"invoice_pdf,omitempty"`
	Issuer     *InvoiceIssuer `json:"issuer"`
	// The error encountered during the previous attempt to finalize the invoice. This field is cleared when the invoice is successfully finalized.
	LastFinalizationError *Error `json:"last_finalization_error"`
	// The ID of the most recent non-draft revision of this invoice
	LatestRevision *Invoice `json:"latest_revision"`
	// The individual line items that make up the invoice. `lines` is sorted as follows: (1) pending invoice items (including prorations) in reverse chronological order, (2) subscription items in reverse chronological order, and (3) invoice items added after invoice creation in chronological order.
	Lines *InvoiceLineItemList `json:"lines"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode        bool                    `json:"livemode"`
	ManagedPayments *InvoiceManagedPayments `json:"managed_payments,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// The time at which payment will next be attempted. This value will be `null` for invoices where `collection_method=send_invoice`.
	NextPaymentAttempt int64 `json:"next_payment_attempt"`
	// A unique, identifying string that appears on emails sent to the customer for this invoice. This starts with the customer's unique invoice_prefix if it is specified.
	Number string `json:"number"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The account (if any) for which the funds of the invoice payment are intended. If set, the invoice will be presented with the branding and support information of the specified account. See the [Invoices with Connect](https://docs.stripe.com/billing/invoices/connect) documentation for details.
	OnBehalfOf *Account `json:"on_behalf_of"`
	// The parent that generated this invoice
	Parent *InvoiceParent `json:"parent"`
	// The ID of the payment plan associated with this invoice, if any. Use `expand[]=payment_plan` to include the full payment plan object.
	PaymentPlan *PaymentPlan `json:"payment_plan,omitempty"`
	// Payments for this invoice. Use [invoice payment](https://docs.stripe.com/api/invoice-payment) to get more details.
	Payments        *InvoicePaymentList     `json:"payments,omitempty"`
	PaymentSettings *InvoicePaymentSettings `json:"payment_settings"`
	// The latest timestamp at which invoice items can be associated with this invoice. Use the [line item period](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-period) to get the service period for each price.
	PeriodEnd int64 `json:"period_end"`
	// The earliest timestamp at which invoice items can be associated with this invoice. Use the [line item period](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-period) to get the service period for each price.
	PeriodStart int64 `json:"period_start"`
	// Total amount of all post-payment credit notes issued for this invoice.
	PostPaymentCreditNotesAmount int64 `json:"post_payment_credit_notes_amount"`
	// Total amount of all pre-payment credit notes issued for this invoice.
	PrePaymentCreditNotesAmount int64 `json:"pre_payment_credit_notes_amount"`
	// This is the transaction number that appears on email receipts sent for this invoice.
	ReceiptNumber string `json:"receipt_number"`
	// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
	Rendering *InvoiceRendering `json:"rendering"`
	// The details of the cost of shipping, including the ShippingRate applied on the invoice.
	ShippingCost *InvoiceShippingCost `json:"shipping_cost"`
	// Shipping details for the invoice. The Invoice PDF will use the `shipping_details` value if it is set, otherwise the PDF will render the shipping address from the customer.
	ShippingDetails *ShippingDetails `json:"shipping_details"`
	// Starting customer balance before the invoice is finalized. If the invoice has not been finalized yet, this will be the current customer balance. For revision invoices, this also includes any customer balance that was applied to the original invoice.
	StartingBalance int64 `json:"starting_balance"`
	// Extra information about an invoice for the customer's credit card statement.
	StatementDescriptor string `json:"statement_descriptor"`
	// The status of the invoice, one of `draft`, `open`, `paid`, `uncollectible`, or `void`. [Learn more](https://docs.stripe.com/billing/invoices/workflow#workflow-overview)
	Status            InvoiceStatus             `json:"status"`
	StatusDetails     *InvoiceStatusDetails     `json:"status_details,omitempty"`
	StatusTransitions *InvoiceStatusTransitions `json:"status_transitions"`
	// Total of all subscriptions, invoice items, and prorations on the invoice before any invoice level discount or exclusive tax is applied. Item discounts are already incorporated
	Subtotal int64 `json:"subtotal"`
	// The integer amount in cents (or local equivalent) representing the subtotal of the invoice before any invoice level discount or tax is applied. Item discounts are already incorporated
	SubtotalExcludingTax int64 `json:"subtotal_excluding_tax"`
	// ID of the test clock this invoice belongs to.
	TestClock       *TestHelpersTestClock   `json:"test_clock"`
	ThresholdReason *InvoiceThresholdReason `json:"threshold_reason,omitempty"`
	// Total after discounts and taxes.
	Total int64 `json:"total"`
	// The aggregate amounts calculated per discount across all line items.
	TotalDiscountAmounts []*InvoiceTotalDiscountAmount `json:"total_discount_amounts"`
	// The integer amount in cents (or local equivalent) representing the total amount of the invoice including all discounts but excluding all tax.
	TotalExcludingTax int64 `json:"total_excluding_tax"`
	// The aggregate amounts calculated per margin across all line items.
	TotalMarginAmounts []*InvoiceTotalMarginAmount `json:"total_margin_amounts,omitempty"`
	// Contains pretax credit amounts (ex: discount, credit grants, etc) that apply to this invoice. This is a combined list of total_pretax_credit_amounts across all invoice line items.
	TotalPretaxCreditAmounts []*InvoiceTotalPretaxCreditAmount `json:"total_pretax_credit_amounts"`
	// The aggregate tax information of all line items.
	TotalTaxes []*InvoiceTotalTax `json:"total_taxes"`
	// Invoices are automatically paid or sent 1 hour after webhooks are delivered, or until all webhook delivery attempts have [been exhausted](https://docs.stripe.com/billing/webhooks#understand). This field tracks the time when webhooks for this invoice were successfully delivered. If the invoice had no webhooks to deliver, this will be set while the invoice is being created.
	WebhooksDeliveredAt int64 `json:"webhooks_delivered_at"`
}

// InvoiceList is a list of Invoices as retrieved from a list endpoint.
type InvoiceList struct {
	APIResource
	ListMeta
	Data []*Invoice `json:"data"`
}

// InvoiceSearchResult is a list of Invoice search results as retrieved from a search endpoint.
type InvoiceSearchResult struct {
	APIResource
	SearchMeta
	Data []*Invoice `json:"data"`
}

// UnmarshalJSON handles deserialization of an Invoice.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (i *Invoice) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		i.ID = id
		return nil
	}

	type invoice Invoice
	var v invoice
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*i = Invoice(v)
	return nil
}
