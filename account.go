//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"encoding/json"
	"github.com/stripe/stripe-go/v87/form"
)

// Whether the business is a minority-owned, women-owned, and/or LGBTQI+ -owned business.
type AccountBusinessProfileMinorityOwnedBusinessDesignation string

// List of values that AccountBusinessProfileMinorityOwnedBusinessDesignation can take
const (
	AccountBusinessProfileMinorityOwnedBusinessDesignationLgbtqiOwnedBusiness   AccountBusinessProfileMinorityOwnedBusinessDesignation = "lgbtqi_owned_business"
	AccountBusinessProfileMinorityOwnedBusinessDesignationMinorityOwnedBusiness AccountBusinessProfileMinorityOwnedBusinessDesignation = "minority_owned_business"
	AccountBusinessProfileMinorityOwnedBusinessDesignationNoneOfTheseApply      AccountBusinessProfileMinorityOwnedBusinessDesignation = "none_of_these_apply"
	AccountBusinessProfileMinorityOwnedBusinessDesignationPreferNotToAnswer     AccountBusinessProfileMinorityOwnedBusinessDesignation = "prefer_not_to_answer"
	AccountBusinessProfileMinorityOwnedBusinessDesignationWomenOwnedBusiness    AccountBusinessProfileMinorityOwnedBusinessDesignation = "women_owned_business"
)

// The business type.
type AccountBusinessType string

// List of values that AccountBusinessType can take
const (
	AccountBusinessTypeCompany          AccountBusinessType = "company"
	AccountBusinessTypeGovernmentEntity AccountBusinessType = "government_entity"
	AccountBusinessTypeIndividual       AccountBusinessType = "individual"
	AccountBusinessTypeNonProfit        AccountBusinessType = "non_profit"
)

// The status of the Canadian pre-authorized debits payments capability of the account, or whether the account can directly process Canadian pre-authorized debits charges.
type AccountCapabilityStatus string

// List of values that AccountCapabilityStatus can take
const (
	AccountCapabilityStatusActive   AccountCapabilityStatus = "active"
	AccountCapabilityStatusInactive AccountCapabilityStatus = "inactive"
	AccountCapabilityStatusPending  AccountCapabilityStatus = "pending"
)

// This value is used to determine if a business is exempt from providing ultimate beneficial owners. See [this support article](https://support.stripe.com/questions/exemption-from-providing-ownership-details) and [changelog](https://docs.stripe.com/changelog/acacia/2025-01-27/ownership-exemption-reason-accounts-api) for more details.
type AccountCompanyOwnershipExemptionReason string

// List of values that AccountCompanyOwnershipExemptionReason can take
const (
	AccountCompanyOwnershipExemptionReasonQualifiedEntityExceedsOwnershipThreshold AccountCompanyOwnershipExemptionReason = "qualified_entity_exceeds_ownership_threshold"
	AccountCompanyOwnershipExemptionReasonQualifiesAsFinancialInstitution          AccountCompanyOwnershipExemptionReason = "qualifies_as_financial_institution"
)

// The category identifying the legal structure of the company or legal entity. Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`. See [Business structure](https://docs.stripe.com/connect/identity-verification#business-structure) for more details.
type AccountCompanyStructure string

// List of values that AccountCompanyStructure can take
const (
	AccountCompanyStructureFreeZoneEstablishment              AccountCompanyStructure = "free_zone_establishment"
	AccountCompanyStructureFreeZoneLLC                        AccountCompanyStructure = "free_zone_llc"
	AccountCompanyStructureGovernmentInstrumentality          AccountCompanyStructure = "government_instrumentality"
	AccountCompanyStructureGovernmentalUnit                   AccountCompanyStructure = "governmental_unit"
	AccountCompanyStructureIncorporatedNonProfit              AccountCompanyStructure = "incorporated_non_profit"
	AccountCompanyStructureIncorporatedPartnership            AccountCompanyStructure = "incorporated_partnership"
	AccountCompanyStructureLimitedLiabilityPartnership        AccountCompanyStructure = "limited_liability_partnership"
	AccountCompanyStructureLLC                                AccountCompanyStructure = "llc"
	AccountCompanyStructureMultiMemberLLC                     AccountCompanyStructure = "multi_member_llc"
	AccountCompanyStructurePrivateCompany                     AccountCompanyStructure = "private_company"
	AccountCompanyStructurePrivateCorporation                 AccountCompanyStructure = "private_corporation"
	AccountCompanyStructurePrivatePartnership                 AccountCompanyStructure = "private_partnership"
	AccountCompanyStructurePublicCompany                      AccountCompanyStructure = "public_company"
	AccountCompanyStructurePublicCorporation                  AccountCompanyStructure = "public_corporation"
	AccountCompanyStructurePublicPartnership                  AccountCompanyStructure = "public_partnership"
	AccountCompanyStructureRegisteredCharity                  AccountCompanyStructure = "registered_charity"
	AccountCompanyStructureSingleMemberLLC                    AccountCompanyStructure = "single_member_llc"
	AccountCompanyStructureSoleEstablishment                  AccountCompanyStructure = "sole_establishment"
	AccountCompanyStructureSoleProprietorship                 AccountCompanyStructure = "sole_proprietorship"
	AccountCompanyStructureTaxExemptGovernmentInstrumentality AccountCompanyStructure = "tax_exempt_government_instrumentality"
	AccountCompanyStructureUnincorporatedAssociation          AccountCompanyStructure = "unincorporated_association"
	AccountCompanyStructureUnincorporatedNonProfit            AccountCompanyStructure = "unincorporated_non_profit"
	AccountCompanyStructureUnincorporatedPartnership          AccountCompanyStructure = "unincorporated_partnership"
)

// One of `document_corrupt`, `document_expired`, `document_failed_copy`, `document_failed_greyscale`, `document_failed_other`, `document_failed_test_mode`, `document_fraudulent`, `document_incomplete`, `document_invalid`, `document_manipulated`, `document_not_readable`, `document_not_uploaded`, `document_type_not_supported`, or `document_too_large`. A machine-readable code specifying the verification state for this document.
type AccountCompanyVerificationDocumentDetailsCode string

// List of values that AccountCompanyVerificationDocumentDetailsCode can take
const (
	AccountCompanyVerificationDocumentDetailsCodeDocumentCorrupt          AccountCompanyVerificationDocumentDetailsCode = "document_corrupt"
	AccountCompanyVerificationDocumentDetailsCodeDocumentExpired          AccountCompanyVerificationDocumentDetailsCode = "document_expired"
	AccountCompanyVerificationDocumentDetailsCodeDocumentFailedCopy       AccountCompanyVerificationDocumentDetailsCode = "document_failed_copy"
	AccountCompanyVerificationDocumentDetailsCodeDocumentFailedOther      AccountCompanyVerificationDocumentDetailsCode = "document_failed_other"
	AccountCompanyVerificationDocumentDetailsCodeDocumentFailedTestMode   AccountCompanyVerificationDocumentDetailsCode = "document_failed_test_mode"
	AccountCompanyVerificationDocumentDetailsCodeDocumentFailedGreyscale  AccountCompanyVerificationDocumentDetailsCode = "document_failed_greyscale"
	AccountCompanyVerificationDocumentDetailsCodeDocumentFraudulent       AccountCompanyVerificationDocumentDetailsCode = "document_fraudulent"
	AccountCompanyVerificationDocumentDetailsCodeDocumentInvalid          AccountCompanyVerificationDocumentDetailsCode = "document_invalid"
	AccountCompanyVerificationDocumentDetailsCodeDocumentIncomplete       AccountCompanyVerificationDocumentDetailsCode = "document_incomplete"
	AccountCompanyVerificationDocumentDetailsCodeDocumentManipulated      AccountCompanyVerificationDocumentDetailsCode = "document_manipulated"
	AccountCompanyVerificationDocumentDetailsCodeDocumentNotReadable      AccountCompanyVerificationDocumentDetailsCode = "document_not_readable"
	AccountCompanyVerificationDocumentDetailsCodeDocumentNotUploaded      AccountCompanyVerificationDocumentDetailsCode = "document_not_uploaded"
	AccountCompanyVerificationDocumentDetailsCodeDocumentTooLarge         AccountCompanyVerificationDocumentDetailsCode = "document_too_large"
	AccountCompanyVerificationDocumentDetailsCodeDocumentTypeNotSupported AccountCompanyVerificationDocumentDetailsCode = "document_type_not_supported"
)

// Whether this account has access to the full Stripe dashboard (`full`), to the Express dashboard (`express`), or to no dashboard (`none`).
type AccountControllerDashboardType string

// List of values that AccountControllerDashboardType can take
const (
	AccountControllerDashboardTypeExpress AccountControllerDashboardType = "express"
	AccountControllerDashboardTypeFull    AccountControllerDashboardType = "full"
	AccountControllerDashboardTypeNone    AccountControllerDashboardType = "none"
)

// A value indicating the responsible payer of a bundle of Stripe fees for pricing-control eligible products on this account. Learn more about [fee behavior on connected accounts](https://docs.stripe.com/connect/direct-charges-fee-payer-behavior).
type AccountControllerFeesPayer string

// List of values that AccountControllerFeesPayer can take
const (
	AccountControllerFeesPayerAccount                        AccountControllerFeesPayer = "account"
	AccountControllerFeesPayerApplication                    AccountControllerFeesPayer = "application"
	AccountControllerFeesPayerApplicationCustom              AccountControllerFeesPayer = "application_custom"
	AccountControllerFeesPayerApplicationExpress             AccountControllerFeesPayer = "application_express"
	AccountControllerFeesPayerApplicationUnifiedAccountsBeta AccountControllerFeesPayer = "application_unified_accounts_beta"
)

// A value indicating who is liable when this account can't pay back negative balances from payments.
type AccountControllerLossesPayments string

// List of values that AccountControllerLossesPayments can take
const (
	AccountControllerLossesPaymentsApplication AccountControllerLossesPayments = "application"
	AccountControllerLossesPaymentsStripe      AccountControllerLossesPayments = "stripe"
)

// A value indicating responsibility for collecting requirements on this account. Only returned when the Connect application retrieving the resource controls the account.
type AccountControllerRequirementCollection string

// List of values that AccountControllerRequirementCollection can take
const (
	AccountControllerRequirementCollectionApplication AccountControllerRequirementCollection = "application"
	AccountControllerRequirementCollectionStripe      AccountControllerRequirementCollection = "stripe"
)

// A value indicating the Stripe dashboard this account has access to independent of the Connect application.
type AccountControllerStripeDashboardType string

// List of values that AccountControllerStripeDashboardType can take
const (
	AccountControllerStripeDashboardTypeExpress AccountControllerStripeDashboardType = "express"
	AccountControllerStripeDashboardTypeFull    AccountControllerStripeDashboardType = "full"
	AccountControllerStripeDashboardTypeNone    AccountControllerStripeDashboardType = "none"
)

// The controller type. Can be `application`, if a Connect application controls the account, or `account`, if the account controls itself.
type AccountControllerType string

// List of values that AccountControllerType can take
const (
	AccountControllerTypeAccount     AccountControllerType = "account"
	AccountControllerTypeApplication AccountControllerType = "application"
)

type AccountExternalAccountType string

// List of values that AccountExternalAccountType can take
const (
	AccountExternalAccountTypeBankAccount AccountExternalAccountType = "bank_account"
	AccountExternalAccountTypeCard        AccountExternalAccountType = "card"
)

// This is typed as an enum for consistency with `requirements.disabled_reason`.
type AccountFutureRequirementsDisabledReason string

// List of values that AccountFutureRequirementsDisabledReason can take
const (
	AccountFutureRequirementsDisabledReasonActionRequiredRequestedCapabilities AccountFutureRequirementsDisabledReason = "action_required.requested_capabilities"
	AccountFutureRequirementsDisabledReasonListed                              AccountFutureRequirementsDisabledReason = "listed"
	AccountFutureRequirementsDisabledReasonOther                               AccountFutureRequirementsDisabledReason = "other"
	AccountFutureRequirementsDisabledReasonPlatformPaused                      AccountFutureRequirementsDisabledReason = "platform_paused"
	AccountFutureRequirementsDisabledReasonRejectedFraud                       AccountFutureRequirementsDisabledReason = "rejected.fraud"
	AccountFutureRequirementsDisabledReasonRejectedIncompleteVerification      AccountFutureRequirementsDisabledReason = "rejected.incomplete_verification"
	AccountFutureRequirementsDisabledReasonRejectedListed                      AccountFutureRequirementsDisabledReason = "rejected.listed"
	AccountFutureRequirementsDisabledReasonRejectedOther                       AccountFutureRequirementsDisabledReason = "rejected.other"
	AccountFutureRequirementsDisabledReasonRejectedPlatformFraud               AccountFutureRequirementsDisabledReason = "rejected.platform_fraud"
	AccountFutureRequirementsDisabledReasonRejectedPlatformOther               AccountFutureRequirementsDisabledReason = "rejected.platform_other"
	AccountFutureRequirementsDisabledReasonRejectedPlatformTermsOfService      AccountFutureRequirementsDisabledReason = "rejected.platform_terms_of_service"
	AccountFutureRequirementsDisabledReasonRejectedTermsOfService              AccountFutureRequirementsDisabledReason = "rejected.terms_of_service"
	AccountFutureRequirementsDisabledReasonRequirementsPastDue                 AccountFutureRequirementsDisabledReason = "requirements.past_due"
	AccountFutureRequirementsDisabledReasonRequirementsPendingVerification     AccountFutureRequirementsDisabledReason = "requirements.pending_verification"
	AccountFutureRequirementsDisabledReasonUnderReview                         AccountFutureRequirementsDisabledReason = "under_review"
)

// If the account is disabled, this enum describes why. [Learn more about handling verification issues](https://docs.stripe.com/connect/handling-api-verification).
type AccountRequirementsDisabledReason string

// List of values that AccountRequirementsDisabledReason can take
const (
	AccountRequirementsDisabledReasonActionRequiredRequestedCapabilities AccountRequirementsDisabledReason = "action_required.requested_capabilities"
	AccountRequirementsDisabledReasonListed                              AccountRequirementsDisabledReason = "listed"
	AccountRequirementsDisabledReasonOther                               AccountRequirementsDisabledReason = "other"
	AccountRequirementsDisabledReasonPlatformPaused                      AccountRequirementsDisabledReason = "platform_paused"
	AccountRequirementsDisabledReasonRejectedFraud                       AccountRequirementsDisabledReason = "rejected.fraud"
	AccountRequirementsDisabledReasonRejectedIncompleteVerification      AccountRequirementsDisabledReason = "rejected.incomplete_verification"
	AccountRequirementsDisabledReasonRejectedListed                      AccountRequirementsDisabledReason = "rejected.listed"
	AccountRequirementsDisabledReasonRejectedOther                       AccountRequirementsDisabledReason = "rejected.other"
	AccountRequirementsDisabledReasonRejectedPlatformFraud               AccountRequirementsDisabledReason = "rejected.platform_fraud"
	AccountRequirementsDisabledReasonRejectedPlatformOther               AccountRequirementsDisabledReason = "rejected.platform_other"
	AccountRequirementsDisabledReasonRejectedPlatformTermsOfService      AccountRequirementsDisabledReason = "rejected.platform_terms_of_service"
	AccountRequirementsDisabledReasonRejectedTermsOfService              AccountRequirementsDisabledReason = "rejected.terms_of_service"
	AccountRequirementsDisabledReasonRequirementsPastDue                 AccountRequirementsDisabledReason = "requirements.past_due"
	AccountRequirementsDisabledReasonRequirementsPendingVerification     AccountRequirementsDisabledReason = "requirements.pending_verification"
	AccountRequirementsDisabledReasonUnderReview                         AccountRequirementsDisabledReason = "under_review"
)

// Represents the rejected reason of the account. Empty if account is not rejected, or rejected by Stripe. Please see [this page for more details](https://docs.stripe.com/connect/)
type AccountRiskControlsRejectedReason string

// List of values that AccountRiskControlsRejectedReason can take
const (
	AccountRiskControlsRejectedReasonCredit                   AccountRiskControlsRejectedReason = "credit"
	AccountRiskControlsRejectedReasonFraud                    AccountRiskControlsRejectedReason = "fraud"
	AccountRiskControlsRejectedReasonFraudNoIntentToFulfill   AccountRiskControlsRejectedReason = "fraud_no_intent_to_fulfill"
	AccountRiskControlsRejectedReasonFraudOther               AccountRiskControlsRejectedReason = "fraud_other"
	AccountRiskControlsRejectedReasonFraudPaymentMethodCasher AccountRiskControlsRejectedReason = "fraud_payment_method_casher"
	AccountRiskControlsRejectedReasonFraudPaymentMethodTester AccountRiskControlsRejectedReason = "fraud_payment_method_tester"
	AccountRiskControlsRejectedReasonOther                    AccountRiskControlsRejectedReason = "other"
	AccountRiskControlsRejectedReasonTermsOfService           AccountRiskControlsRejectedReason = "terms_of_service"
)

// Whether to save the payment method after a payment is completed for a one-time invoice or a subscription invoice when the customer already has a default payment method on the hosted invoice page.
type AccountSettingsInvoicesHostedPaymentMethodSave string

// List of values that AccountSettingsInvoicesHostedPaymentMethodSave can take
const (
	AccountSettingsInvoicesHostedPaymentMethodSaveAlways AccountSettingsInvoicesHostedPaymentMethodSave = "always"
	AccountSettingsInvoicesHostedPaymentMethodSaveNever  AccountSettingsInvoicesHostedPaymentMethodSave = "never"
	AccountSettingsInvoicesHostedPaymentMethodSaveOffer  AccountSettingsInvoicesHostedPaymentMethodSave = "offer"
)

// How frequently funds will be paid out. One of `manual` (payouts only created via API call), `daily`, `weekly`, or `monthly`.
type AccountSettingsPayoutsScheduleInterval string

// List of values that AccountSettingsPayoutsScheduleInterval can take
const (
	AccountSettingsPayoutsScheduleIntervalDaily   AccountSettingsPayoutsScheduleInterval = "daily"
	AccountSettingsPayoutsScheduleIntervalManual  AccountSettingsPayoutsScheduleInterval = "manual"
	AccountSettingsPayoutsScheduleIntervalMonthly AccountSettingsPayoutsScheduleInterval = "monthly"
	AccountSettingsPayoutsScheduleIntervalWeekly  AccountSettingsPayoutsScheduleInterval = "weekly"
)

// The days of the week when available funds are paid out, specified as an array, for example, [`monday`, `tuesday`]. Only shown if `interval` is weekly.
type AccountSettingsPayoutsScheduleWeeklyPayoutDay string

// List of values that AccountSettingsPayoutsScheduleWeeklyPayoutDay can take
const (
	AccountSettingsPayoutsScheduleWeeklyPayoutDayFriday    AccountSettingsPayoutsScheduleWeeklyPayoutDay = "friday"
	AccountSettingsPayoutsScheduleWeeklyPayoutDayMonday    AccountSettingsPayoutsScheduleWeeklyPayoutDay = "monday"
	AccountSettingsPayoutsScheduleWeeklyPayoutDayThursday  AccountSettingsPayoutsScheduleWeeklyPayoutDay = "thursday"
	AccountSettingsPayoutsScheduleWeeklyPayoutDayTuesday   AccountSettingsPayoutsScheduleWeeklyPayoutDay = "tuesday"
	AccountSettingsPayoutsScheduleWeeklyPayoutDayWednesday AccountSettingsPayoutsScheduleWeeklyPayoutDay = "wednesday"
)

// The type of goods your business sells. Use `digital_content` if you sell digital content. Use `other` for all other types of goods or services.
type AccountSettingsPaypayPaymentsGoodsType string

// List of values that AccountSettingsPaypayPaymentsGoodsType can take
const (
	AccountSettingsPaypayPaymentsGoodsTypeDigitalContent AccountSettingsPaypayPaymentsGoodsType = "digital_content"
	AccountSettingsPaypayPaymentsGoodsTypeOther          AccountSettingsPaypayPaymentsGoodsType = "other"
)

// The status of your business's website.
type AccountSettingsPaypayPaymentsSiteType string

// List of values that AccountSettingsPaypayPaymentsSiteType can take
const (
	AccountSettingsPaypayPaymentsSiteTypeAccessible    AccountSettingsPaypayPaymentsSiteType = "accessible"
	AccountSettingsPaypayPaymentsSiteTypeInDevelopment AccountSettingsPaypayPaymentsSiteType = "in_development"
	AccountSettingsPaypayPaymentsSiteTypeRestricted    AccountSettingsPaypayPaymentsSiteType = "restricted"
)

// The preference setting for auto-respond. Can be 'on', 'off', or 'inherit'.
type AccountSettingsSmartDisputesAutoRespondPreference string

// List of values that AccountSettingsSmartDisputesAutoRespondPreference can take
const (
	AccountSettingsSmartDisputesAutoRespondPreferenceInherit AccountSettingsSmartDisputesAutoRespondPreference = "inherit"
	AccountSettingsSmartDisputesAutoRespondPreferenceOff     AccountSettingsSmartDisputesAutoRespondPreference = "off"
	AccountSettingsSmartDisputesAutoRespondPreferenceOn      AccountSettingsSmartDisputesAutoRespondPreference = "on"
)

// The effective value for auto-respond. Can be 'on' or 'off'.
type AccountSettingsSmartDisputesAutoRespondValue string

// List of values that AccountSettingsSmartDisputesAutoRespondValue can take
const (
	AccountSettingsSmartDisputesAutoRespondValueOff AccountSettingsSmartDisputesAutoRespondValue = "off"
	AccountSettingsSmartDisputesAutoRespondValueOn  AccountSettingsSmartDisputesAutoRespondValue = "on"
)

// The user's service agreement type
type AccountTOSAcceptanceServiceAgreement string

// List of values that AccountTOSAcceptanceServiceAgreement can take
const (
	AccountTOSAcceptanceServiceAgreementFull      AccountTOSAcceptanceServiceAgreement = "full"
	AccountTOSAcceptanceServiceAgreementRecipient AccountTOSAcceptanceServiceAgreement = "recipient"
)

// The Stripe account type. Can be `standard`, `express`, `custom`, or `none`.
type AccountType string

// List of values that AccountType can take
const (
	AccountTypeCustom   AccountType = "custom"
	AccountTypeExpress  AccountType = "express"
	AccountTypeNone     AccountType = "none"
	AccountTypeStandard AccountType = "standard"
)

// With [Connect](https://docs.stripe.com/connect), you can delete accounts you manage.
//
// Sandbox accounts can be deleted at any time.
//
// Live-mode accounts that have access to the standard dashboard and Stripe is responsible for negative account balances cannot be deleted, which includes Standard accounts. All other Live-mode accounts, can be deleted when all [balances](https://docs.stripe.com/api/balance/balance_object) are zero.
//
// If you want to delete your own account, use the [account information tab in your account settings](https://dashboard.stripe.com/settings/account) instead.
type AccountParams struct {
	Params `form:"*"`
	// An [account token](https://docs.stripe.com/api#create_account_token), used to securely provide details to the account.
	AccountToken *string `form:"account_token" json:"account_token,omitempty"`
	// Business information about the account.
	BusinessProfile *AccountBusinessProfileParams `form:"business_profile" json:"business_profile,omitempty"`
	// The business type. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	BusinessType *string `form:"business_type" json:"business_type,omitempty"`
	// Each key of the dictionary represents a capability, and each capability
	// maps to its settings (for example, whether it has been requested or not). Each
	// capability is inactive until you have provided its specific
	// requirements and Stripe has verified them. An account might have some
	// of its requested capabilities be active and some be inactive.
	//
	// Required when [account.controller.stripe_dashboard.type](https://docs.stripe.com/api/accounts/create#create_account-controller-dashboard-type)
	// is `none`, which includes Custom accounts.
	Capabilities *AccountCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
	// Information about the company or business. This field is available for any `business_type`. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	Company *AccountCompanyParams `form:"company" json:"company,omitempty"`
	// Configures the account's Dashboard access, loss liability, requirements collection, and Stripe fee responsibility.
	Controller *AccountControllerParams `form:"controller" json:"controller,omitempty"`
	// The country in which the account holder resides, or in which the business is legally established. This should be an ISO 3166-1 alpha-2 country code. For example, if you are in the United States and the business for which you're creating an account is legally represented in Canada, you would use `CA` as the country for the account being created. Available countries include [Stripe's global markets](https://stripe.com/global) as well as countries where [cross-border payouts](https://stripe.com/docs/connect/cross-border-payouts) are supported.
	Country *string `form:"country" json:"country,omitempty"`
	// Three-letter ISO currency code representing the default currency for the account. This must be a currency that [Stripe supports in the account's country](https://docs.stripe.com/payouts).
	DefaultCurrency *string `form:"default_currency" json:"default_currency,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *AccountDocumentsParams `form:"documents" json:"documents,omitempty"`
	// The email address of the account holder. This is only to make the account easier to identify to you. If [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts, Stripe doesn't email the account without your consent.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A card or bank account to attach to the account for receiving [payouts](https://docs.stripe.com/connect/bank-debit-card-payouts) (you won't be able to use it for top-ups). You can provide either a token, like the ones returned by [Stripe.js](https://docs.stripe.com/js), or a dictionary, as documented in the `external_account` parameter for [bank account](https://docs.stripe.com/api#account_create_bank_account) creation.
	//
	// By default, providing an external account sets it as the new default external account for its currency, and deletes the old default if one exists. To add additional external accounts without replacing the existing default for the currency, use the [bank account](https://docs.stripe.com/api#account_create_bank_account) or [card creation](https://docs.stripe.com/api#account_create_card) APIs. After you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	ExternalAccount *AccountExternalAccountParams `form:"external_account" json:"external_account,omitempty"`
	// A hash of account group type to tokens. These are account groups this account should be added to.
	Groups *AccountGroupsParams `form:"groups" json:"groups,omitempty"`
	// Information about the person represented by the account. This field is null unless `business_type` is set to `individual`. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	Individual *PersonParams `form:"individual" json:"individual,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// A hash to configure risk controls on the account. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
	RiskControls *AccountRiskControlsParams `form:"risk_controls" json:"risk_controls,omitempty"`
	// Options for customizing how the account functions within Stripe.
	Settings *AccountSettingsParams `form:"settings" json:"settings,omitempty"`
	// Details on the account's acceptance of the [Stripe Services Agreement](https://docs.stripe.com/connect/updating-accounts#tos-acceptance). This property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts. This property defaults to a `full` service agreement when empty.
	TOSAcceptance *AccountTOSAcceptanceParams `form:"tos_acceptance" json:"tos_acceptance,omitempty"`
	// The `type` parameter is deprecated. Use [`controller`](https://docs.stripe.com/api/accounts/create#create_account-controller) instead to configure dashboard access, fee payer, loss liability, and requirement collection.
	Type        *string                   `form:"type" json:"type,omitempty"`
	UnsetFields []AccountParamsUnsetField `form:"-" json:"-"`
}

// AccountParamsUnsetField is the list of fields that can be cleared/unset on AccountParams.
type AccountParamsUnsetField string

const (
	AccountParamsUnsetFieldExternalAccount AccountParamsUnsetField = "external_account"
	AccountParamsUnsetFieldMetadata        AccountParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountParams) AddUnsetField(field AccountParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *AccountParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *AccountParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The applicant's gross annual revenue for its preceding fiscal year.
type AccountBusinessProfileAnnualRevenueParams struct {
	// A non-negative integer representing the amount in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The close-out date of the preceding fiscal year in ISO 8601 format. E.g. 2023-12-31 for the 31st of December, 2023.
	FiscalYearEnd *string `form:"fiscal_year_end" json:"fiscal_year_end"`
}

// An estimate of the monthly revenue of the business. Only accepted for accounts in Brazil and India.
type AccountBusinessProfileMonthlyEstimatedRevenueParams struct {
	// A non-negative integer representing how much to charge in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// Business information about the account.
type AccountBusinessProfileParams struct {
	// The applicant's gross annual revenue for its preceding fiscal year.
	AnnualRevenue *AccountBusinessProfileAnnualRevenueParams `form:"annual_revenue" json:"annual_revenue,omitempty"`
	// An estimated upper bound of employees, contractors, vendors, etc. currently working for the business.
	EstimatedWorkerCount *int64 `form:"estimated_worker_count" json:"estimated_worker_count,omitempty"`
	// [The merchant category code for the account](https://docs.stripe.com/connect/setting-mcc). MCCs are used to classify businesses based on the goods or services they provide.
	MCC *string `form:"mcc" json:"mcc,omitempty"`
	// Whether the business is a minority-owned, women-owned, and/or LGBTQI+ -owned business.
	MinorityOwnedBusinessDesignation []*string `form:"minority_owned_business_designation" json:"minority_owned_business_designation,omitempty"`
	// An estimate of the monthly revenue of the business. Only accepted for accounts in Brazil and India.
	MonthlyEstimatedRevenue *AccountBusinessProfileMonthlyEstimatedRevenueParams `form:"monthly_estimated_revenue" json:"monthly_estimated_revenue,omitempty"`
	// The customer-facing business name.
	Name *string `form:"name" json:"name,omitempty"`
	// Internal-only description of the product sold by, or service provided by, the business. Used by Stripe for risk and underwriting purposes.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
	// A link to the business's publicly available terms related to the Specified Commercial Transaction Act. Used by the Checkout product and for Japanese payment methods.
	SpecifiedCommercialTransactionsActURL *string `form:"specified_commercial_transactions_act_url" json:"specified_commercial_transactions_act_url,omitempty"`
	// A publicly available mailing address for sending support issues to.
	SupportAddress *AddressParams `form:"support_address" json:"support_address,omitempty"`
	// A publicly available email address for sending support issues to.
	SupportEmail *string `form:"support_email" json:"support_email,omitempty"`
	// A publicly available phone number to call with support issues.
	SupportPhone *string `form:"support_phone" json:"support_phone,omitempty"`
	// A publicly available website for handling support issues.
	SupportURL *string `form:"support_url" json:"support_url,omitempty"`
	// The business's publicly available website.
	URL         *string                                  `form:"url" json:"url,omitempty"`
	UnsetFields []AccountBusinessProfileParamsUnsetField `form:"-" json:"-"`
}

// AccountBusinessProfileParamsUnsetField is the list of fields that can be cleared/unset on AccountBusinessProfileParams.
type AccountBusinessProfileParamsUnsetField string

const (
	AccountBusinessProfileParamsUnsetFieldSpecifiedCommercialTransactionsActURL AccountBusinessProfileParamsUnsetField = "specified_commercial_transactions_act_url"
	AccountBusinessProfileParamsUnsetFieldSupportURL                            AccountBusinessProfileParamsUnsetField = "support_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountBusinessProfileParams) AddUnsetField(field AccountBusinessProfileParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The acss_debit_payments capability.
type AccountCapabilitiesACSSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The affirm_payments capability.
type AccountCapabilitiesAffirmPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The afterpay_clearpay_payments capability.
type AccountCapabilitiesAfterpayClearpayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The alma_payments capability.
type AccountCapabilitiesAlmaPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The amazon_pay_payments capability.
type AccountCapabilitiesAmazonPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The app_distribution capability.
type AccountCapabilitiesAppDistributionParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The au_becs_debit_payments capability.
type AccountCapabilitiesAUBECSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The automatic_indirect_tax capability.
type AccountCapabilitiesAutomaticIndirectTaxParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bacs_debit_payments capability.
type AccountCapabilitiesBACSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bancontact_payments capability.
type AccountCapabilitiesBancontactPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bank_transfer_payments capability.
type AccountCapabilitiesBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The billie_payments capability.
type AccountCapabilitiesBilliePaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bizum_payments capability.
type AccountCapabilitiesBizumPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The blik_payments capability.
type AccountCapabilitiesBLIKPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The blik_recurring_payments capability.
type AccountCapabilitiesBLIKRecurringPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The boleto_payments capability.
type AccountCapabilitiesBoletoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The card_issuing capability.
type AccountCapabilitiesCardIssuingParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Protection for connected accounts migrating from another PSP.
type AccountCapabilitiesCardPaymentsProtectionsPspMigrationParams struct {
	// Passing true requests the protection.
	Requested *bool `form:"requested" json:"requested"`
}

// Protections to apply to this capability.
type AccountCapabilitiesCardPaymentsProtectionsParams struct {
	// Protection for connected accounts migrating from another PSP.
	PspMigration *AccountCapabilitiesCardPaymentsProtectionsPspMigrationParams `form:"psp_migration" json:"psp_migration"`
}

// The card_payments capability.
type AccountCapabilitiesCardPaymentsParams struct {
	// Protections to apply to this capability.
	Protections *AccountCapabilitiesCardPaymentsProtectionsParams `form:"protections" json:"protections,omitempty"`
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The cartes_bancaires_payments capability.
type AccountCapabilitiesCartesBancairesPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The cashapp_payments capability.
type AccountCapabilitiesCashAppPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The crypto_payments capability.
type AccountCapabilitiesCryptoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The eps_payments capability.
type AccountCapabilitiesEPSPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The fpx_payments capability.
type AccountCapabilitiesFPXPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The gb_bank_transfer_payments capability.
type AccountCapabilitiesGBBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The giropay_payments capability.
type AccountCapabilitiesGiropayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The gopay_payments capability.
type AccountCapabilitiesGopayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The grabpay_payments capability.
type AccountCapabilitiesGrabpayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The id_bank_transfer_payments capability.
type AccountCapabilitiesIDBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The id_bank_transfer_payments_bca capability.
type AccountCapabilitiesIDBankTransferPaymentsBcaParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The ideal_payments capability.
type AccountCapabilitiesIDEALPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The india_international_payments capability.
type AccountCapabilitiesIndiaInternationalPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The jcb_payments capability.
type AccountCapabilitiesJCBPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The jp_bank_transfer_payments capability.
type AccountCapabilitiesJPBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The kakao_pay_payments capability.
type AccountCapabilitiesKakaoPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The klarna_payments capability.
type AccountCapabilitiesKlarnaPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The konbini_payments capability.
type AccountCapabilitiesKonbiniPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The kr_card_payments capability.
type AccountCapabilitiesKrCardPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The legacy_payments capability.
type AccountCapabilitiesLegacyPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The link_payments capability.
type AccountCapabilitiesLinkPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The mb_way_payments capability.
type AccountCapabilitiesMbWayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The mobilepay_payments capability.
type AccountCapabilitiesMobilepayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The multibanco_payments capability.
type AccountCapabilitiesMultibancoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The mx_bank_transfer_payments capability.
type AccountCapabilitiesMXBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The naver_pay_payments capability.
type AccountCapabilitiesNaverPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The nz_bank_account_becs_debit_payments capability.
type AccountCapabilitiesNzBankAccountBECSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The oxxo_payments capability.
type AccountCapabilitiesOXXOPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The p24_payments capability.
type AccountCapabilitiesP24PaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The pay_by_bank_payments capability.
type AccountCapabilitiesPayByBankPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The payco_payments capability.
type AccountCapabilitiesPaycoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The paynow_payments capability.
type AccountCapabilitiesPayNowPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The paypal_payments capability.
type AccountCapabilitiesPaypalPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The paypay_payments capability.
type AccountCapabilitiesPaypayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The payto_payments capability.
type AccountCapabilitiesPaytoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The pix_payments capability.
type AccountCapabilitiesPixPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The promptpay_payments capability.
type AccountCapabilitiesPromptPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The qris_payments capability.
type AccountCapabilitiesQrisPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The rechnung_payments capability.
type AccountCapabilitiesRechnungPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The revolut_pay_payments capability.
type AccountCapabilitiesRevolutPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The samsung_pay_payments capability.
type AccountCapabilitiesSamsungPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The satispay_payments capability.
type AccountCapabilitiesSatispayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The scalapay_payments capability.
type AccountCapabilitiesScalapayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sepa_bank_transfer_payments capability.
type AccountCapabilitiesSEPABankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sepa_debit_payments capability.
type AccountCapabilitiesSEPADebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sequra_payments capability.
type AccountCapabilitiesSequraPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The shopeepay_payments capability.
type AccountCapabilitiesShopeepayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sofort_payments capability.
type AccountCapabilitiesSofortPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The stripe_balance_payments capability.
type AccountCapabilitiesStripeBalancePaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sunbit_payments capability.
type AccountCapabilitiesSunbitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The swish_payments capability.
type AccountCapabilitiesSwishPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The tax_reporting_us_1099_k capability.
type AccountCapabilitiesTaxReportingUS1099KParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The tax_reporting_us_1099_misc capability.
type AccountCapabilitiesTaxReportingUS1099MISCParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The transfers capability.
type AccountCapabilitiesTransfersParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury capability.
type AccountCapabilitiesTreasuryParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury_evolve capability.
type AccountCapabilitiesTreasuryEvolveParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury_fifth_third capability.
type AccountCapabilitiesTreasuryFifthThirdParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury_goldman_sachs capability.
type AccountCapabilitiesTreasuryGoldmanSachsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The twint_payments capability.
type AccountCapabilitiesTWINTPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The upi_payments capability.
type AccountCapabilitiesUpiPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The us_bank_account_ach_payments capability.
type AccountCapabilitiesUSBankAccountACHPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The us_bank_transfer_payments capability.
type AccountCapabilitiesUSBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The vipps_payments capability.
type AccountCapabilitiesVippsPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The wero_payments capability.
type AccountCapabilitiesWeroPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The zip_payments capability.
type AccountCapabilitiesZipPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Each key of the dictionary represents a capability, and each capability
// maps to its settings (for example, whether it has been requested or not). Each
// capability is inactive until you have provided its specific
// requirements and Stripe has verified them. An account might have some
// of its requested capabilities be active and some be inactive.
//
// Required when [account.controller.stripe_dashboard.type](https://docs.stripe.com/api/accounts/create#create_account-controller-dashboard-type)
// is `none`, which includes Custom accounts.
type AccountCapabilitiesParams struct {
	// The acss_debit_payments capability.
	ACSSDebitPayments *AccountCapabilitiesACSSDebitPaymentsParams `form:"acss_debit_payments" json:"acss_debit_payments,omitempty"`
	// The affirm_payments capability.
	AffirmPayments *AccountCapabilitiesAffirmPaymentsParams `form:"affirm_payments" json:"affirm_payments,omitempty"`
	// The afterpay_clearpay_payments capability.
	AfterpayClearpayPayments *AccountCapabilitiesAfterpayClearpayPaymentsParams `form:"afterpay_clearpay_payments" json:"afterpay_clearpay_payments,omitempty"`
	// The alma_payments capability.
	AlmaPayments *AccountCapabilitiesAlmaPaymentsParams `form:"alma_payments" json:"alma_payments,omitempty"`
	// The amazon_pay_payments capability.
	AmazonPayPayments *AccountCapabilitiesAmazonPayPaymentsParams `form:"amazon_pay_payments" json:"amazon_pay_payments,omitempty"`
	// The app_distribution capability.
	AppDistribution *AccountCapabilitiesAppDistributionParams `form:"app_distribution" json:"app_distribution,omitempty"`
	// The au_becs_debit_payments capability.
	AUBECSDebitPayments *AccountCapabilitiesAUBECSDebitPaymentsParams `form:"au_becs_debit_payments" json:"au_becs_debit_payments,omitempty"`
	// The automatic_indirect_tax capability.
	AutomaticIndirectTax *AccountCapabilitiesAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
	// The bacs_debit_payments capability.
	BACSDebitPayments *AccountCapabilitiesBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// The bancontact_payments capability.
	BancontactPayments *AccountCapabilitiesBancontactPaymentsParams `form:"bancontact_payments" json:"bancontact_payments,omitempty"`
	// The bank_transfer_payments capability.
	BankTransferPayments *AccountCapabilitiesBankTransferPaymentsParams `form:"bank_transfer_payments" json:"bank_transfer_payments,omitempty"`
	// The billie_payments capability.
	BilliePayments *AccountCapabilitiesBilliePaymentsParams `form:"billie_payments" json:"billie_payments,omitempty"`
	// The bizum_payments capability.
	BizumPayments *AccountCapabilitiesBizumPaymentsParams `form:"bizum_payments" json:"bizum_payments,omitempty"`
	// The blik_payments capability.
	BLIKPayments *AccountCapabilitiesBLIKPaymentsParams `form:"blik_payments" json:"blik_payments,omitempty"`
	// The blik_recurring_payments capability.
	BLIKRecurringPayments *AccountCapabilitiesBLIKRecurringPaymentsParams `form:"blik_recurring_payments" json:"blik_recurring_payments,omitempty"`
	// The boleto_payments capability.
	BoletoPayments *AccountCapabilitiesBoletoPaymentsParams `form:"boleto_payments" json:"boleto_payments,omitempty"`
	// The card_issuing capability.
	CardIssuing *AccountCapabilitiesCardIssuingParams `form:"card_issuing" json:"card_issuing,omitempty"`
	// The card_payments capability.
	CardPayments *AccountCapabilitiesCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// The cartes_bancaires_payments capability.
	CartesBancairesPayments *AccountCapabilitiesCartesBancairesPaymentsParams `form:"cartes_bancaires_payments" json:"cartes_bancaires_payments,omitempty"`
	// The cashapp_payments capability.
	CashAppPayments *AccountCapabilitiesCashAppPaymentsParams `form:"cashapp_payments" json:"cashapp_payments,omitempty"`
	// The crypto_payments capability.
	CryptoPayments *AccountCapabilitiesCryptoPaymentsParams `form:"crypto_payments" json:"crypto_payments,omitempty"`
	// The eps_payments capability.
	EPSPayments *AccountCapabilitiesEPSPaymentsParams `form:"eps_payments" json:"eps_payments,omitempty"`
	// The fpx_payments capability.
	FPXPayments *AccountCapabilitiesFPXPaymentsParams `form:"fpx_payments" json:"fpx_payments,omitempty"`
	// The gb_bank_transfer_payments capability.
	GBBankTransferPayments *AccountCapabilitiesGBBankTransferPaymentsParams `form:"gb_bank_transfer_payments" json:"gb_bank_transfer_payments,omitempty"`
	// The giropay_payments capability.
	GiropayPayments *AccountCapabilitiesGiropayPaymentsParams `form:"giropay_payments" json:"giropay_payments,omitempty"`
	// The gopay_payments capability.
	GopayPayments *AccountCapabilitiesGopayPaymentsParams `form:"gopay_payments" json:"gopay_payments,omitempty"`
	// The grabpay_payments capability.
	GrabpayPayments *AccountCapabilitiesGrabpayPaymentsParams `form:"grabpay_payments" json:"grabpay_payments,omitempty"`
	// The id_bank_transfer_payments capability.
	IDBankTransferPayments *AccountCapabilitiesIDBankTransferPaymentsParams `form:"id_bank_transfer_payments" json:"id_bank_transfer_payments,omitempty"`
	// The id_bank_transfer_payments_bca capability.
	IDBankTransferPaymentsBca *AccountCapabilitiesIDBankTransferPaymentsBcaParams `form:"id_bank_transfer_payments_bca" json:"id_bank_transfer_payments_bca,omitempty"`
	// The ideal_payments capability.
	IDEALPayments *AccountCapabilitiesIDEALPaymentsParams `form:"ideal_payments" json:"ideal_payments,omitempty"`
	// The india_international_payments capability.
	IndiaInternationalPayments *AccountCapabilitiesIndiaInternationalPaymentsParams `form:"india_international_payments" json:"india_international_payments,omitempty"`
	// The jcb_payments capability.
	JCBPayments *AccountCapabilitiesJCBPaymentsParams `form:"jcb_payments" json:"jcb_payments,omitempty"`
	// The jp_bank_transfer_payments capability.
	JPBankTransferPayments *AccountCapabilitiesJPBankTransferPaymentsParams `form:"jp_bank_transfer_payments" json:"jp_bank_transfer_payments,omitempty"`
	// The kakao_pay_payments capability.
	KakaoPayPayments *AccountCapabilitiesKakaoPayPaymentsParams `form:"kakao_pay_payments" json:"kakao_pay_payments,omitempty"`
	// The klarna_payments capability.
	KlarnaPayments *AccountCapabilitiesKlarnaPaymentsParams `form:"klarna_payments" json:"klarna_payments,omitempty"`
	// The konbini_payments capability.
	KonbiniPayments *AccountCapabilitiesKonbiniPaymentsParams `form:"konbini_payments" json:"konbini_payments,omitempty"`
	// The kr_card_payments capability.
	KrCardPayments *AccountCapabilitiesKrCardPaymentsParams `form:"kr_card_payments" json:"kr_card_payments,omitempty"`
	// The legacy_payments capability.
	LegacyPayments *AccountCapabilitiesLegacyPaymentsParams `form:"legacy_payments" json:"legacy_payments,omitempty"`
	// The link_payments capability.
	LinkPayments *AccountCapabilitiesLinkPaymentsParams `form:"link_payments" json:"link_payments,omitempty"`
	// The mb_way_payments capability.
	MbWayPayments *AccountCapabilitiesMbWayPaymentsParams `form:"mb_way_payments" json:"mb_way_payments,omitempty"`
	// The mobilepay_payments capability.
	MobilepayPayments *AccountCapabilitiesMobilepayPaymentsParams `form:"mobilepay_payments" json:"mobilepay_payments,omitempty"`
	// The multibanco_payments capability.
	MultibancoPayments *AccountCapabilitiesMultibancoPaymentsParams `form:"multibanco_payments" json:"multibanco_payments,omitempty"`
	// The mx_bank_transfer_payments capability.
	MXBankTransferPayments *AccountCapabilitiesMXBankTransferPaymentsParams `form:"mx_bank_transfer_payments" json:"mx_bank_transfer_payments,omitempty"`
	// The naver_pay_payments capability.
	NaverPayPayments *AccountCapabilitiesNaverPayPaymentsParams `form:"naver_pay_payments" json:"naver_pay_payments,omitempty"`
	// The nz_bank_account_becs_debit_payments capability.
	NzBankAccountBECSDebitPayments *AccountCapabilitiesNzBankAccountBECSDebitPaymentsParams `form:"nz_bank_account_becs_debit_payments" json:"nz_bank_account_becs_debit_payments,omitempty"`
	// The oxxo_payments capability.
	OXXOPayments *AccountCapabilitiesOXXOPaymentsParams `form:"oxxo_payments" json:"oxxo_payments,omitempty"`
	// The p24_payments capability.
	P24Payments *AccountCapabilitiesP24PaymentsParams `form:"p24_payments" json:"p24_payments,omitempty"`
	// The pay_by_bank_payments capability.
	PayByBankPayments *AccountCapabilitiesPayByBankPaymentsParams `form:"pay_by_bank_payments" json:"pay_by_bank_payments,omitempty"`
	// The payco_payments capability.
	PaycoPayments *AccountCapabilitiesPaycoPaymentsParams `form:"payco_payments" json:"payco_payments,omitempty"`
	// The paynow_payments capability.
	PayNowPayments *AccountCapabilitiesPayNowPaymentsParams `form:"paynow_payments" json:"paynow_payments,omitempty"`
	// The paypal_payments capability.
	PaypalPayments *AccountCapabilitiesPaypalPaymentsParams `form:"paypal_payments" json:"paypal_payments,omitempty"`
	// The paypay_payments capability.
	PaypayPayments *AccountCapabilitiesPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// The payto_payments capability.
	PaytoPayments *AccountCapabilitiesPaytoPaymentsParams `form:"payto_payments" json:"payto_payments,omitempty"`
	// The pix_payments capability.
	PixPayments *AccountCapabilitiesPixPaymentsParams `form:"pix_payments" json:"pix_payments,omitempty"`
	// The promptpay_payments capability.
	PromptPayPayments *AccountCapabilitiesPromptPayPaymentsParams `form:"promptpay_payments" json:"promptpay_payments,omitempty"`
	// The qris_payments capability.
	QrisPayments *AccountCapabilitiesQrisPaymentsParams `form:"qris_payments" json:"qris_payments,omitempty"`
	// The rechnung_payments capability.
	RechnungPayments *AccountCapabilitiesRechnungPaymentsParams `form:"rechnung_payments" json:"rechnung_payments,omitempty"`
	// The revolut_pay_payments capability.
	RevolutPayPayments *AccountCapabilitiesRevolutPayPaymentsParams `form:"revolut_pay_payments" json:"revolut_pay_payments,omitempty"`
	// The samsung_pay_payments capability.
	SamsungPayPayments *AccountCapabilitiesSamsungPayPaymentsParams `form:"samsung_pay_payments" json:"samsung_pay_payments,omitempty"`
	// The satispay_payments capability.
	SatispayPayments *AccountCapabilitiesSatispayPaymentsParams `form:"satispay_payments" json:"satispay_payments,omitempty"`
	// The scalapay_payments capability.
	ScalapayPayments *AccountCapabilitiesScalapayPaymentsParams `form:"scalapay_payments" json:"scalapay_payments,omitempty"`
	// The sepa_bank_transfer_payments capability.
	SEPABankTransferPayments *AccountCapabilitiesSEPABankTransferPaymentsParams `form:"sepa_bank_transfer_payments" json:"sepa_bank_transfer_payments,omitempty"`
	// The sepa_debit_payments capability.
	SEPADebitPayments *AccountCapabilitiesSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// The sequra_payments capability.
	SequraPayments *AccountCapabilitiesSequraPaymentsParams `form:"sequra_payments" json:"sequra_payments,omitempty"`
	// The shopeepay_payments capability.
	ShopeepayPayments *AccountCapabilitiesShopeepayPaymentsParams `form:"shopeepay_payments" json:"shopeepay_payments,omitempty"`
	// The sofort_payments capability.
	SofortPayments *AccountCapabilitiesSofortPaymentsParams `form:"sofort_payments" json:"sofort_payments,omitempty"`
	// The stripe_balance_payments capability.
	StripeBalancePayments *AccountCapabilitiesStripeBalancePaymentsParams `form:"stripe_balance_payments" json:"stripe_balance_payments,omitempty"`
	// The sunbit_payments capability.
	SunbitPayments *AccountCapabilitiesSunbitPaymentsParams `form:"sunbit_payments" json:"sunbit_payments,omitempty"`
	// The swish_payments capability.
	SwishPayments *AccountCapabilitiesSwishPaymentsParams `form:"swish_payments" json:"swish_payments,omitempty"`
	// The tax_reporting_us_1099_k capability.
	TaxReportingUS1099K *AccountCapabilitiesTaxReportingUS1099KParams `form:"tax_reporting_us_1099_k" json:"tax_reporting_us_1099_k,omitempty"`
	// The tax_reporting_us_1099_misc capability.
	TaxReportingUS1099MISC *AccountCapabilitiesTaxReportingUS1099MISCParams `form:"tax_reporting_us_1099_misc" json:"tax_reporting_us_1099_misc,omitempty"`
	// The transfers capability.
	Transfers *AccountCapabilitiesTransfersParams `form:"transfers" json:"transfers,omitempty"`
	// The treasury capability.
	Treasury *AccountCapabilitiesTreasuryParams `form:"treasury" json:"treasury,omitempty"`
	// The treasury_evolve capability.
	TreasuryEvolve *AccountCapabilitiesTreasuryEvolveParams `form:"treasury_evolve" json:"treasury_evolve,omitempty"`
	// The treasury_fifth_third capability.
	TreasuryFifthThird *AccountCapabilitiesTreasuryFifthThirdParams `form:"treasury_fifth_third" json:"treasury_fifth_third,omitempty"`
	// The treasury_goldman_sachs capability.
	TreasuryGoldmanSachs *AccountCapabilitiesTreasuryGoldmanSachsParams `form:"treasury_goldman_sachs" json:"treasury_goldman_sachs,omitempty"`
	// The twint_payments capability.
	TWINTPayments *AccountCapabilitiesTWINTPaymentsParams `form:"twint_payments" json:"twint_payments,omitempty"`
	// The upi_payments capability.
	UpiPayments *AccountCapabilitiesUpiPaymentsParams `form:"upi_payments" json:"upi_payments,omitempty"`
	// The us_bank_account_ach_payments capability.
	USBankAccountACHPayments *AccountCapabilitiesUSBankAccountACHPaymentsParams `form:"us_bank_account_ach_payments" json:"us_bank_account_ach_payments,omitempty"`
	// The us_bank_transfer_payments capability.
	USBankTransferPayments *AccountCapabilitiesUSBankTransferPaymentsParams `form:"us_bank_transfer_payments" json:"us_bank_transfer_payments,omitempty"`
	// The vipps_payments capability.
	VippsPayments *AccountCapabilitiesVippsPaymentsParams `form:"vipps_payments" json:"vipps_payments,omitempty"`
	// The wero_payments capability.
	WeroPayments *AccountCapabilitiesWeroPaymentsParams `form:"wero_payments" json:"wero_payments,omitempty"`
	// The zip_payments capability.
	ZipPayments *AccountCapabilitiesZipPaymentsParams `form:"zip_payments" json:"zip_payments,omitempty"`
}

// The Kana variation of the company's primary address (Japan only).
type AccountCompanyAddressKanaParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// The Kanji variation of the company's primary address (Japan only).
type AccountCompanyAddressKanjiParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// This hash is used to attest that the directors information provided to Stripe is both current and correct.
type AccountCompanyDirectorshipDeclarationParams struct {
	// The Unix timestamp marking when the directorship declaration attestation was made.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the directorship declaration attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the directorship declaration attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
type AccountCompanyOwnershipDeclarationParams struct {
	// The Unix timestamp marking when the beneficial owner attestation was made.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the beneficial owner attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the beneficial owner attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// When the business was incorporated or registered.
type AccountCompanyRegistrationDateParams struct {
	// The day of registration, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of registration, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of registration.
	Year *int64 `form:"year" json:"year"`
}

// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
type AccountCompanyRepresentativeDeclarationParams struct {
	// The Unix timestamp marking when the representative declaration attestation was made.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the representative declaration attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the representative declaration attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// A document verifying the business.
type AccountCompanyVerificationDocumentParams struct {
	// The back of a document returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `additional_verification`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// The front of a document returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `additional_verification`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// Information on the verification state of the company.
type AccountCompanyVerificationParams struct {
	// A document verifying the business.
	Document *AccountCompanyVerificationDocumentParams `form:"document" json:"document,omitempty"`
}

// Information about the company or business. This field is available for any `business_type`. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
type AccountCompanyParams struct {
	// The company's primary address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The Kana variation of the company's primary address (Japan only).
	AddressKana *AccountCompanyAddressKanaParams `form:"address_kana" json:"address_kana,omitempty"`
	// The Kanji variation of the company's primary address (Japan only).
	AddressKanji *AccountCompanyAddressKanjiParams `form:"address_kanji" json:"address_kanji,omitempty"`
	// The location where the business is administered.
	AdministrativeAddress *AddressParams `form:"administrative_address" json:"administrative_address,omitempty"`
	// This hash is used to attest that the directors information provided to Stripe is both current and correct.
	DirectorshipDeclaration *AccountCompanyDirectorshipDeclarationParams `form:"directorship_declaration" json:"directorship_declaration,omitempty"`
	// Whether the company's directors have been provided. Set this Boolean to `true` after creating all the company's directors with [the Persons API](https://docs.stripe.com/api/persons) for accounts with a `relationship.director` requirement. This value is not automatically set to `true` after creating directors, so it needs to be updated to indicate all directors have been provided.
	DirectorsProvided *bool `form:"directors_provided" json:"directors_provided,omitempty"`
	// Whether the company's executives have been provided. Set this Boolean to `true` after creating all the company's executives with [the Persons API](https://docs.stripe.com/api/persons) for accounts with a `relationship.executive` requirement.
	ExecutivesProvided *bool `form:"executives_provided" json:"executives_provided,omitempty"`
	// The export license ID number of the company, also referred as Import Export Code (India only).
	ExportLicenseID *string `form:"export_license_id" json:"export_license_id,omitempty"`
	// The purpose code to use for export transactions (India only).
	ExportPurposeCode *string `form:"export_purpose_code" json:"export_purpose_code,omitempty"`
	// The company's legal name.
	Name *string `form:"name" json:"name,omitempty"`
	// The Kana variation of the company's legal name (Japan only).
	NameKana *string `form:"name_kana" json:"name_kana,omitempty"`
	// The Kanji variation of the company's legal name (Japan only).
	NameKanji *string `form:"name_kanji" json:"name_kanji,omitempty"`
	// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
	OwnershipDeclaration *AccountCompanyOwnershipDeclarationParams `form:"ownership_declaration" json:"ownership_declaration,omitempty"`
	// This parameter can only be used on Token creation.
	OwnershipDeclarationShownAndSigned *bool `form:"ownership_declaration_shown_and_signed" json:"ownership_declaration_shown_and_signed,omitempty"`
	// This value is used to determine if a business is exempt from providing ultimate beneficial owners. See [this support article](https://support.stripe.com/questions/exemption-from-providing-ownership-details) and [changelog](https://docs.stripe.com/changelog/acacia/2025-01-27/ownership-exemption-reason-accounts-api) for more details.
	OwnershipExemptionReason *string `form:"ownership_exemption_reason" json:"ownership_exemption_reason,omitempty"`
	// Whether the company's owners have been provided. Set this Boolean to `true` after creating all the company's owners with [the Persons API](https://docs.stripe.com/api/persons) for accounts with a `relationship.owner` requirement.
	OwnersProvided *bool `form:"owners_provided" json:"owners_provided,omitempty"`
	// The company's phone number (used for verification).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// A location where the business has a meaningful physical operating presence.
	PhysicalAddress *AddressParams `form:"physical_address" json:"physical_address,omitempty"`
	// The primary location where the business conducts operations.
	PrincipalPlaceOfBusiness *AddressParams `form:"principal_place_of_business" json:"principal_place_of_business,omitempty"`
	// When the business was incorporated or registered.
	RegistrationDate *AccountCompanyRegistrationDateParams `form:"registration_date" json:"registration_date,omitempty"`
	// The identification number given to a company when it is registered or incorporated, if distinct from the identification number used for filing taxes. (Examples are the CIN for companies and LLP IN for partnerships in India, and the Company Registration Number in Hong Kong).
	RegistrationNumber *string `form:"registration_number" json:"registration_number,omitempty"`
	// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
	RepresentativeDeclaration *AccountCompanyRepresentativeDeclarationParams `form:"representative_declaration" json:"representative_declaration,omitempty"`
	// The category identifying the legal structure of the company or legal entity. See [Business structure](https://docs.stripe.com/connect/identity-verification#business-structure) for more details. Pass an empty string to unset this value.
	Structure *string `form:"structure" json:"structure,omitempty"`
	// The business ID number of the company, as appropriate for the company's country. (Examples are an Employer ID Number in the U.S., a Business Number in Canada, or a Company Number in the UK.)
	//
	// Changing this value requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	TaxID *string `form:"tax_id" json:"tax_id,omitempty"`
	// The jurisdiction in which the `tax_id` is registered (Germany-based companies only).
	TaxIDRegistrar *string `form:"tax_id_registrar" json:"tax_id_registrar,omitempty"`
	// The VAT number of the company.
	VATID *string `form:"vat_id" json:"vat_id,omitempty"`
	// Information on the verification state of the company.
	Verification *AccountCompanyVerificationParams `form:"verification" json:"verification,omitempty"`
	UnsetFields  []AccountCompanyParamsUnsetField  `form:"-" json:"-"`
}

// AccountCompanyParamsUnsetField is the list of fields that can be cleared/unset on AccountCompanyParams.
type AccountCompanyParamsUnsetField string

const (
	AccountCompanyParamsUnsetFieldOwnershipExemptionReason AccountCompanyParamsUnsetField = "ownership_exemption_reason"
	AccountCompanyParamsUnsetFieldRegistrationDate         AccountCompanyParamsUnsetField = "registration_date"
	AccountCompanyParamsUnsetFieldStructure                AccountCompanyParamsUnsetField = "structure"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountCompanyParams) AddUnsetField(field AccountCompanyParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// One or more documents that support the [Bank account ownership verification](https://support.stripe.com/questions/bank-account-ownership-verification) requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
type AccountDocumentsBankAccountOwnershipVerificationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of a company's license to operate.
type AccountDocumentsCompanyLicenseParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents showing the company's governing document (for example, a memorandum of association, constitution, or articles of association).
type AccountDocumentsCompanyMemorandumOfAssociationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// (Certain countries only) One or more documents showing the ministerial decree legalizing the company's establishment.
type AccountDocumentsCompanyMinisterialDecreeParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
type AccountDocumentsCompanyRegistrationVerificationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of a company's tax ID.
type AccountDocumentsCompanyTaxIDVerificationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of address.
type AccountDocumentsProofOfAddressParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of business presence.
type AccountDocumentsProofOfBusinessPresenceParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// Information regarding the person signing the document if applicable.
type AccountDocumentsProofOfRegistrationSignerParams struct {
	// The token of the person signing the document, if applicable.
	Person *string `form:"person" json:"person,omitempty"`
}

// One or more documents showing the company's proof of registration with the national business registry.
type AccountDocumentsProofOfRegistrationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
	// Information regarding the person signing the document if applicable.
	Signer *AccountDocumentsProofOfRegistrationSignerParams `form:"signer" json:"signer,omitempty"`
}

// Information regarding the person signing the document if applicable.
type AccountDocumentsProofOfUltimateBeneficialOwnershipSignerParams struct {
	// The token of the person signing the document, if applicable.
	Person *string `form:"person" json:"person,omitempty"`
}

// One or more documents that demonstrate proof of ultimate beneficial ownership.
type AccountDocumentsProofOfUltimateBeneficialOwnershipParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
	// Information regarding the person signing the document if applicable.
	Signer *AccountDocumentsProofOfUltimateBeneficialOwnershipSignerParams `form:"signer" json:"signer,omitempty"`
}

// Documents that may be submitted to satisfy various informational requests.
type AccountDocumentsParams struct {
	// One or more documents that support the [Bank account ownership verification](https://support.stripe.com/questions/bank-account-ownership-verification) requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
	BankAccountOwnershipVerification *AccountDocumentsBankAccountOwnershipVerificationParams `form:"bank_account_ownership_verification" json:"bank_account_ownership_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's license to operate.
	CompanyLicense *AccountDocumentsCompanyLicenseParams `form:"company_license" json:"company_license,omitempty"`
	// One or more documents showing the company's governing document (for example, a memorandum of association, constitution, or articles of association).
	CompanyMemorandumOfAssociation *AccountDocumentsCompanyMemorandumOfAssociationParams `form:"company_memorandum_of_association" json:"company_memorandum_of_association,omitempty"`
	// (Certain countries only) One or more documents showing the ministerial decree legalizing the company's establishment.
	CompanyMinisterialDecree *AccountDocumentsCompanyMinisterialDecreeParams `form:"company_ministerial_decree" json:"company_ministerial_decree,omitempty"`
	// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
	CompanyRegistrationVerification *AccountDocumentsCompanyRegistrationVerificationParams `form:"company_registration_verification" json:"company_registration_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's tax ID.
	CompanyTaxIDVerification *AccountDocumentsCompanyTaxIDVerificationParams `form:"company_tax_id_verification" json:"company_tax_id_verification,omitempty"`
	// One or more documents that demonstrate proof of address.
	ProofOfAddress *AccountDocumentsProofOfAddressParams `form:"proof_of_address" json:"proof_of_address,omitempty"`
	// One or more documents that demonstrate proof of business presence.
	ProofOfBusinessPresence *AccountDocumentsProofOfBusinessPresenceParams `form:"proof_of_business_presence" json:"proof_of_business_presence,omitempty"`
	// One or more documents showing the company's proof of registration with the national business registry.
	ProofOfRegistration *AccountDocumentsProofOfRegistrationParams `form:"proof_of_registration" json:"proof_of_registration,omitempty"`
	// One or more documents that demonstrate proof of ultimate beneficial ownership.
	ProofOfUltimateBeneficialOwnership *AccountDocumentsProofOfUltimateBeneficialOwnershipParams `form:"proof_of_ultimate_beneficial_ownership" json:"proof_of_ultimate_beneficial_ownership,omitempty"`
}

// AccountExternalAccountParams are the parameters allowed to reference an
// external account when creating an account. It should either have Token set
// or everything else.
type AccountExternalAccountParams struct {
	Params            `form:"*"`
	AccountNumber     *string `form:"account_number"`
	AccountHolderName *string `form:"account_holder_name"`
	AccountHolderType *string `form:"account_holder_type"`
	Country           *string `form:"country"`
	Currency          *string `form:"currency"`
	RoutingNumber     *string `form:"routing_number"`
	Token             *string `form:"token"`
}

// AppendTo implements custom encoding logic for AccountExternalAccountParams
// so that we can send the special required `object` field up along with the
// other specified parameters or the token value.
func (p *AccountExternalAccountParams) AppendTo(body *form.Values, keyParts []string) {
	if p.Token != nil {
		body.Add(form.FormatKey(keyParts), StringValue(p.Token))
	} else {
		body.Add(form.FormatKey(append(keyParts, "object")), "bank_account")
	}
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *AccountExternalAccountParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A hash of account group type to tokens. These are account groups this account should be added to.
type AccountGroupsParams struct {
	// The group the account is in to determine their payments pricing, and null if the account is on customized pricing. [See the Platform pricing tool documentation](https://docs.stripe.com/connect/platform-pricing-tools) for details.
	PaymentsPricing *string                         `form:"payments_pricing" json:"payments_pricing,omitempty"`
	UnsetFields     []AccountGroupsParamsUnsetField `form:"-" json:"-"`
}

// AccountGroupsParamsUnsetField is the list of fields that can be cleared/unset on AccountGroupsParams.
type AccountGroupsParamsUnsetField string

const (
	AccountGroupsParamsUnsetFieldPaymentsPricing AccountGroupsParamsUnsetField = "payments_pricing"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountGroupsParams) AddUnsetField(field AccountGroupsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Represents the risk control status of charges. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
type AccountRiskControlsChargesParams struct {
	// To request to pause a risk control, pass `true`. To request to unpause a risk control, pass `false`.
	// There can be a delay before the risk control is paused or unpaused.
	PauseRequested *bool `form:"pause_requested" json:"pause_requested,omitempty"`
}

// Represents the risk control status of payouts. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
type AccountRiskControlsPayoutsParams struct {
	// To request to pause a risk control, pass `true`. To request to unpause a risk control, pass `false`.
	// There can be a delay before the risk control is paused or unpaused.
	PauseRequested *bool `form:"pause_requested" json:"pause_requested,omitempty"`
}

// A hash to configure risk controls on the account. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
type AccountRiskControlsParams struct {
	// Represents the risk control status of charges. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
	Charges *AccountRiskControlsChargesParams `form:"charges" json:"charges,omitempty"`
	// Represents the risk control status of payouts. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
	Payouts *AccountRiskControlsPayoutsParams `form:"payouts" json:"payouts,omitempty"`
}

// Settings specific to Bacs Direct Debit payments.
type AccountSettingsBACSDebitPaymentsParams struct {
	// The Bacs Direct Debit Display Name for this account. For payments made with Bacs Direct Debit, this name appears on the mandate as the statement descriptor. Mobile banking apps display it as the name of the business. To use custom branding, set the Bacs Direct Debit Display Name during or right after creation. Custom branding incurs an additional monthly fee for the platform. If you don't set the display name before requesting Bacs capability, it's automatically set as "Stripe" and the account is onboarded to Stripe branding, which is free.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
}

// Settings specific to bank BCA onboarding for Indonesia bank transfers payments method.
type AccountSettingsBankBcaOnboardingParams struct {
	// Bank BCA business account holder name
	AccountHolderName *string `form:"account_holder_name" json:"account_holder_name,omitempty"`
	// Bank BCA business account number
	BusinessAccountNumber *string `form:"business_account_number" json:"business_account_number,omitempty"`
}

// Settings used to apply the account's branding to email receipts, invoices, Checkout, and other products.
type AccountSettingsBrandingParams struct {
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) An icon for the account. Must be square and at least 128px x 128px.
	Icon *string `form:"icon" json:"icon,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) A logo for the account that will be used in Checkout instead of the icon and without the account's name next to it if provided. Must be at least 128px x 128px.
	Logo *string `form:"logo" json:"logo,omitempty"`
	// A CSS hex color value representing the primary branding color for this account.
	PrimaryColor *string `form:"primary_color" json:"primary_color,omitempty"`
	// A CSS hex color value representing the secondary branding color for this account.
	SecondaryColor *string `form:"secondary_color" json:"secondary_color,omitempty"`
}

// Settings specific to the account's use of the Capital product.
type AccountSettingsCapitalParams struct {
	// The payout destinations excluded from Capital financing payouts.
	ExcludedPayoutDestinations []*string `form:"excluded_payout_destinations" json:"excluded_payout_destinations,omitempty"`
	// Per-currency mapping of user-selected destination accounts used to pay out loans.
	PayoutDestination map[string]string `form:"payout_destination" json:"payout_destination,omitempty"`
	// Per-currency mapping of all destination accounts eligible to receive Capital financing payouts.
	PayoutDestinationSelector map[string][]*string                     `form:"payout_destination_selector" json:"payout_destination_selector,omitempty"`
	UnsetFields               []AccountSettingsCapitalParamsUnsetField `form:"-" json:"-"`
}

// AccountSettingsCapitalParamsUnsetField is the list of fields that can be cleared/unset on AccountSettingsCapitalParams.
type AccountSettingsCapitalParamsUnsetField string

const (
	AccountSettingsCapitalParamsUnsetFieldExcludedPayoutDestinations AccountSettingsCapitalParamsUnsetField = "excluded_payout_destinations"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSettingsCapitalParams) AddUnsetField(field AccountSettingsCapitalParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details on the account's acceptance of the [Stripe Issuing Terms and Disclosures](https://docs.stripe.com/issuing/connect/tos_acceptance).
type AccountSettingsCardIssuingTOSAcceptanceParams struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted the service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent   *string                                                   `form:"user_agent" json:"user_agent,omitempty"`
	UnsetFields []AccountSettingsCardIssuingTOSAcceptanceParamsUnsetField `form:"-" json:"-"`
}

// AccountSettingsCardIssuingTOSAcceptanceParamsUnsetField is the list of fields that can be cleared/unset on AccountSettingsCardIssuingTOSAcceptanceParams.
type AccountSettingsCardIssuingTOSAcceptanceParamsUnsetField string

const (
	AccountSettingsCardIssuingTOSAcceptanceParamsUnsetFieldUserAgent AccountSettingsCardIssuingTOSAcceptanceParamsUnsetField = "user_agent"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSettingsCardIssuingTOSAcceptanceParams) AddUnsetField(field AccountSettingsCardIssuingTOSAcceptanceParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings specific to the account's use of the Card Issuing product.
type AccountSettingsCardIssuingParams struct {
	// Details on the account's acceptance of the [Stripe Issuing Terms and Disclosures](https://docs.stripe.com/issuing/connect/tos_acceptance).
	TOSAcceptance *AccountSettingsCardIssuingTOSAcceptanceParams `form:"tos_acceptance" json:"tos_acceptance,omitempty"`
}

// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
type AccountSettingsCardPaymentsDeclineOnParams struct {
	// Whether Stripe automatically declines charges with an incorrect ZIP or postal code. This setting only applies when a ZIP or postal code is provided and they fail bank verification.
	AVSFailure *bool `form:"avs_failure" json:"avs_failure,omitempty"`
	// Whether Stripe automatically declines charges with an incorrect CVC. This setting only applies when a CVC is provided and it fails bank verification.
	CVCFailure *bool `form:"cvc_failure" json:"cvc_failure,omitempty"`
}

// Settings specific to card charging on the account.
type AccountSettingsCardPaymentsParams struct {
	// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
	DeclineOn *AccountSettingsCardPaymentsDeclineOnParams `form:"decline_on" json:"decline_on,omitempty"`
	// The default text that appears on credit card statements when a charge is made. This field prefixes any dynamic `statement_descriptor` specified on the charge. `statement_descriptor_prefix` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefix *string `form:"statement_descriptor_prefix" json:"statement_descriptor_prefix,omitempty"`
	// The Kana variation of the default text that appears on credit card statements when a charge is made (Japan only). This field prefixes any dynamic `statement_descriptor_suffix_kana` specified on the charge. `statement_descriptor_prefix_kana` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefixKana *string `form:"statement_descriptor_prefix_kana" json:"statement_descriptor_prefix_kana,omitempty"`
	// The Kanji variation of the default text that appears on credit card statements when a charge is made (Japan only). This field prefixes any dynamic `statement_descriptor_suffix_kanji` specified on the charge. `statement_descriptor_prefix_kanji` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefixKanji *string                                       `form:"statement_descriptor_prefix_kanji" json:"statement_descriptor_prefix_kanji,omitempty"`
	UnsetFields                    []AccountSettingsCardPaymentsParamsUnsetField `form:"-" json:"-"`
}

// AccountSettingsCardPaymentsParamsUnsetField is the list of fields that can be cleared/unset on AccountSettingsCardPaymentsParams.
type AccountSettingsCardPaymentsParamsUnsetField string

const (
	AccountSettingsCardPaymentsParamsUnsetFieldStatementDescriptorPrefixKana  AccountSettingsCardPaymentsParamsUnsetField = "statement_descriptor_prefix_kana"
	AccountSettingsCardPaymentsParamsUnsetFieldStatementDescriptorPrefixKanji AccountSettingsCardPaymentsParamsUnsetField = "statement_descriptor_prefix_kanji"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSettingsCardPaymentsParams) AddUnsetField(field AccountSettingsCardPaymentsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings specific to the account's use of Invoices.
type AccountSettingsInvoicesParams struct {
	// The list of default Account Tax IDs to automatically include on invoices. Account Tax IDs get added when an invoice is finalized.
	DefaultAccountTaxIDs []*string `form:"default_account_tax_ids" json:"default_account_tax_ids,omitempty"`
	// Whether to save the payment method after a payment is completed for a one-time invoice or a subscription invoice when the customer already has a default payment method on the hosted invoice page.
	HostedPaymentMethodSave *string                                   `form:"hosted_payment_method_save" json:"hosted_payment_method_save,omitempty"`
	UnsetFields             []AccountSettingsInvoicesParamsUnsetField `form:"-" json:"-"`
}

// AccountSettingsInvoicesParamsUnsetField is the list of fields that can be cleared/unset on AccountSettingsInvoicesParams.
type AccountSettingsInvoicesParamsUnsetField string

const (
	AccountSettingsInvoicesParamsUnsetFieldDefaultAccountTaxIDs AccountSettingsInvoicesParamsUnsetField = "default_account_tax_ids"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSettingsInvoicesParams) AddUnsetField(field AccountSettingsInvoicesParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings that apply across payment methods for charging on the account.
type AccountSettingsPaymentsParams struct {
	// When you enable this parameter, the customer of this Account receives an email receipt when their payment succeeds. If this parameter isn't set, the default value is `false`.
	EmailCustomersOnSuccessfulPayment *bool `form:"email_customers_on_successful_payment" json:"email_customers_on_successful_payment,omitempty"`
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a `statement_descriptor_prefix`, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the `statement_descriptor` text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the [account settings documentation](https://docs.stripe.com/get-started/account/statement-descriptors).
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// The Kana variation of `statement_descriptor` used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorKana *string `form:"statement_descriptor_kana" json:"statement_descriptor_kana,omitempty"`
	// The Kanji variation of `statement_descriptor` used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorKanji *string `form:"statement_descriptor_kanji" json:"statement_descriptor_kanji,omitempty"`
}

// Details on when funds from charges are available, and when they are paid out to an external account. For details, see [Manage payout schedule](https://docs.stripe.com/connect/manage-payout-schedule).
type AccountSettingsPayoutsScheduleParams struct {
	// The number of days charge funds are held before being paid out. May also be set to `minimum`, representing the lowest available value for the account country. Default is `minimum`. The `delay_days` parameter remains at the last configured value if `interval` is `manual`. [Learn more about controlling payout delay days](https://docs.stripe.com/connect/manage-payout-schedule).
	DelayDays        *int64 `form:"delay_days" json:"delay_days,omitempty"`
	DelayDaysMinimum *bool  `form:"-"` // See custom AppendTo
	// How frequently available funds are paid out. One of: `daily`, `manual`, `weekly`, or `monthly`. Default is `daily`.
	Interval *string `form:"interval" json:"interval,omitempty"`
	// The day of the month when available funds are paid out, specified as a number between 1--31. Payouts nominally scheduled between the 29th and 31st of the month are instead sent on the last day of a shorter month. Required and applicable only if `interval` is `monthly` and `monthly_payout_days` is not set.
	MonthlyAnchor *int64 `form:"monthly_anchor" json:"monthly_anchor,omitempty"`
	// The days of the month when available funds are paid out, specified as an array of numbers between 1--31. Payouts nominally scheduled between the 29th and 31st of the month are instead sent on the last day of a shorter month. Required and applicable only if `interval` is `monthly` and `monthly_anchor` is not set.
	MonthlyPayoutDays []*int64 `form:"monthly_payout_days" json:"monthly_payout_days,omitempty"`
	// The day of the week when available funds are paid out, specified as `monday`, `tuesday`, etc. Required and applicable only if `interval` is `weekly` and `weekly_payout_days` is not set.
	WeeklyAnchor *string `form:"weekly_anchor" json:"weekly_anchor,omitempty"`
	// The days of the week when available funds are paid out, specified as an array, e.g., [`monday`, `tuesday`]. Required and applicable only if `interval` is `weekly` and `weekly_anchor` is not set.
	WeeklyPayoutDays []*string `form:"weekly_payout_days" json:"weekly_payout_days,omitempty"`
}

// AppendTo implements custom encoding logic for AccountSettingsPayoutsScheduleParams.
func (p *AccountSettingsPayoutsScheduleParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.DelayDaysMinimum) {
		body.Add(form.FormatKey(append(keyParts, "delay_days")), "minimum")
	}
}

// Settings specific to the account's payouts.
type AccountSettingsPayoutsParams struct {
	// A Boolean indicating whether Stripe should try to reclaim negative balances from an attached bank account. For details, see [Understanding Connect Account Balances](https://docs.stripe.com/connect/account-balances).
	DebitNegativeBalances *bool `form:"debit_negative_balances" json:"debit_negative_balances,omitempty"`
	// Details on when funds from charges are available, and when they are paid out to an external account. For details, see [Manage payout schedule](https://docs.stripe.com/connect/manage-payout-schedule).
	Schedule *AccountSettingsPayoutsScheduleParams `form:"schedule" json:"schedule,omitempty"`
	// The text that appears on the bank account statement for payouts. If not set, this defaults to the platform's bank descriptor as set in the Dashboard.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
}

// Additional information about your business's website.
type AccountSettingsPaypayPaymentsSiteAccessibleParams struct{}

// Additional information about your business's website.
type AccountSettingsPaypayPaymentsSiteInDevelopmentParams struct {
	// The password needed to access your business's website.
	Password *string `form:"password" json:"password"`
	// The username needed to access your business's website.
	Username *string `form:"username" json:"username,omitempty"`
}

// Additional information about your business's website.
type AccountSettingsPaypayPaymentsSiteRestrictedParams struct {
	// The file explaining the payment flow for your business.
	PaymentFlowFile *string `form:"payment_flow_file" json:"payment_flow_file,omitempty"`
}

// Details regarding your business's website.
type AccountSettingsPaypayPaymentsSiteParams struct {
	// Additional information about your business's website.
	Accessible *AccountSettingsPaypayPaymentsSiteAccessibleParams `form:"accessible" json:"accessible,omitempty"`
	// Additional information about your business's website.
	InDevelopment *AccountSettingsPaypayPaymentsSiteInDevelopmentParams `form:"in_development" json:"in_development,omitempty"`
	// Additional information about your business's website.
	Restricted *AccountSettingsPaypayPaymentsSiteRestrictedParams `form:"restricted" json:"restricted,omitempty"`
	// The status of your business's website.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings specific to the PayPay payments method.
type AccountSettingsPaypayPaymentsParams struct {
	// Additional files that are required to support the onboarding process of your business.
	AdditionalFiles []*string `form:"additional_files" json:"additional_files,omitempty"`
	// The type of goods your business sells. Use `digital_content` if you sell digital content. Use `other` for all other types of goods or services.
	GoodsType *string `form:"goods_type" json:"goods_type,omitempty"`
	// Details regarding your business's website.
	Site *AccountSettingsPaypayPaymentsSiteParams `form:"site" json:"site,omitempty"`
}

// Settings specific to SEPA Direct Debit payments.
type AccountSettingsSEPADebitPaymentsParams struct {
	// The business creditor id for european payments.
	CreditorID *string `form:"creditor_id" json:"creditor_id,omitempty"`
}

// Smart Disputes auto-respond settings for the account.
type AccountSettingsSmartDisputesAutoRespondParams struct {
	// The preference setting for auto-respond. Can be 'on', 'off', or 'inherit'.
	Preference *string `form:"preference" json:"preference,omitempty"`
}

// Settings specific to the account's use of Smart Disputes.
type AccountSettingsSmartDisputesParams struct {
	// Smart Disputes auto-respond settings for the account.
	AutoRespond *AccountSettingsSmartDisputesAutoRespondParams `form:"auto_respond" json:"auto_respond,omitempty"`
}

// Settings specific to the account's tax forms.
type AccountSettingsTaxFormsParams struct {
	// Whether the account opted out of receiving their tax forms by postal delivery.
	ConsentedToPaperlessDelivery *bool `form:"consented_to_paperless_delivery" json:"consented_to_paperless_delivery,omitempty"`
}

// Details on the account's acceptance of the Stripe Treasury Services Agreement.
type AccountSettingsTreasuryTOSAcceptanceParams struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted the service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent   *string                                                `form:"user_agent" json:"user_agent,omitempty"`
	UnsetFields []AccountSettingsTreasuryTOSAcceptanceParamsUnsetField `form:"-" json:"-"`
}

// AccountSettingsTreasuryTOSAcceptanceParamsUnsetField is the list of fields that can be cleared/unset on AccountSettingsTreasuryTOSAcceptanceParams.
type AccountSettingsTreasuryTOSAcceptanceParamsUnsetField string

const (
	AccountSettingsTreasuryTOSAcceptanceParamsUnsetFieldUserAgent AccountSettingsTreasuryTOSAcceptanceParamsUnsetField = "user_agent"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSettingsTreasuryTOSAcceptanceParams) AddUnsetField(field AccountSettingsTreasuryTOSAcceptanceParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings specific to the account's Treasury FinancialAccounts.
type AccountSettingsTreasuryParams struct {
	// Details on the account's acceptance of the Stripe Treasury Services Agreement.
	TOSAcceptance *AccountSettingsTreasuryTOSAcceptanceParams `form:"tos_acceptance" json:"tos_acceptance,omitempty"`
}

// Settings specific to WeChat Pay payments made through a mobile web browser.
type AccountSettingsWeChatPayMobileWebPaymentsParams struct {
	// The domains of the user's mobile web checkout pages for WeChat Pay payments.
	Domains     []*string                                                   `form:"domains" json:"domains,omitempty"`
	UnsetFields []AccountSettingsWeChatPayMobileWebPaymentsParamsUnsetField `form:"-" json:"-"`
}

// AccountSettingsWeChatPayMobileWebPaymentsParamsUnsetField is the list of fields that can be cleared/unset on AccountSettingsWeChatPayMobileWebPaymentsParams.
type AccountSettingsWeChatPayMobileWebPaymentsParamsUnsetField string

const (
	AccountSettingsWeChatPayMobileWebPaymentsParamsUnsetFieldDomains AccountSettingsWeChatPayMobileWebPaymentsParamsUnsetField = "domains"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSettingsWeChatPayMobileWebPaymentsParams) AddUnsetField(field AccountSettingsWeChatPayMobileWebPaymentsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Options for customizing how the account functions within Stripe.
type AccountSettingsParams struct {
	// Settings specific to Bacs Direct Debit payments.
	BACSDebitPayments *AccountSettingsBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// Settings specific to bank BCA onboarding for Indonesia bank transfers payments method.
	BankBcaOnboarding *AccountSettingsBankBcaOnboardingParams `form:"bank_bca_onboarding" json:"bank_bca_onboarding,omitempty"`
	// Settings used to apply the account's branding to email receipts, invoices, Checkout, and other products.
	Branding *AccountSettingsBrandingParams `form:"branding" json:"branding,omitempty"`
	// Settings specific to the account's use of the Capital product.
	Capital *AccountSettingsCapitalParams `form:"capital" json:"capital,omitempty"`
	// Settings specific to the account's use of the Card Issuing product.
	CardIssuing *AccountSettingsCardIssuingParams `form:"card_issuing" json:"card_issuing,omitempty"`
	// Settings specific to card charging on the account.
	CardPayments *AccountSettingsCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// Settings specific to the account's use of Invoices.
	Invoices *AccountSettingsInvoicesParams `form:"invoices" json:"invoices,omitempty"`
	// Settings that apply across payment methods for charging on the account.
	Payments *AccountSettingsPaymentsParams `form:"payments" json:"payments,omitempty"`
	// Settings specific to the account's payouts.
	Payouts *AccountSettingsPayoutsParams `form:"payouts" json:"payouts,omitempty"`
	// Settings specific to the PayPay payments method.
	PaypayPayments *AccountSettingsPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// Settings specific to SEPA Direct Debit payments.
	SEPADebitPayments *AccountSettingsSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// Settings specific to the account's use of Smart Disputes.
	SmartDisputes *AccountSettingsSmartDisputesParams `form:"smart_disputes" json:"smart_disputes,omitempty"`
	// Settings specific to the account's tax forms.
	TaxForms *AccountSettingsTaxFormsParams `form:"tax_forms" json:"tax_forms,omitempty"`
	// Settings specific to the account's Treasury FinancialAccounts.
	Treasury *AccountSettingsTreasuryParams `form:"treasury" json:"treasury,omitempty"`
	// Settings specific to WeChat Pay payments made through a mobile web browser.
	WeChatPayMobileWebPayments *AccountSettingsWeChatPayMobileWebPaymentsParams `form:"wechat_pay_mobile_web_payments" json:"wechat_pay_mobile_web_payments,omitempty"`
}

// Details on the account's acceptance of the [Stripe Services Agreement](https://docs.stripe.com/connect/updating-accounts#tos-acceptance). This property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts. This property defaults to a `full` service agreement when empty.
type AccountTOSAcceptanceParams struct {
	// The Unix timestamp marking when the account representative accepted their service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted their service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user's service agreement type.
	ServiceAgreement *string `form:"service_agreement" json:"service_agreement,omitempty"`
	// The user agent of the browser from which the account representative accepted their service agreement.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Returns a list of accounts connected to your platform via [Connect](https://docs.stripe.com/docs/connect). If you're not a platform, the list is empty.
type AccountListParams struct {
	ListParams `form:"*"`
	// Only return connected accounts that were created during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return connected accounts that were created during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *AccountListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// A hash of configuration describing the Connect application that controls the account.
type AccountControllerApplicationParams struct {
	// Whether the controller is liable for losses on this account. For details, see [Understanding Connect Account Balances](https://docs.stripe.com/connect/account-balances).
	LossLiable *bool `form:"loss_liable" json:"loss_liable"`
	// Whether the controller owns onboarding for this account.
	OnboardingOwner *bool `form:"onboarding_owner" json:"onboarding_owner,omitempty"`
	// Whether the controller has pricing controls for this account.
	PricingControls *bool `form:"pricing_controls" json:"pricing_controls,omitempty"`
}

// Properties of the account's dashboard.
type AccountControllerDashboardParams struct {
	// Whether this account should have access to the full Stripe Dashboard (`full`), to the Express Dashboard (`express`), or to no Stripe-hosted dashboard (`none`). Defaults to `full`.
	Type *string `form:"type" json:"type,omitempty"`
}

// A hash of configuration for who pays Stripe fees for product usage on this account.
type AccountControllerFeesParams struct {
	// Controls who pays Stripe fees for direct charges and other pricing-control-eligible Stripe products. Setting `controller.losses.payments=application` requires `controller.fees.payer=application`. For destination charges and separate charges and transfers, Stripe bills the platform regardless of this setting. Defaults to `account`. Learn more about [fee behavior on connected accounts](https://docs.stripe.com/connect/direct-charges-fee-payer-behavior), including application fees and pricing considerations.
	Payer *string `form:"payer" json:"payer,omitempty"`
}

// A hash of configuration for products that have negative balance liability, and whether Stripe or a Connect application is responsible for them.
type AccountControllerLossesParams struct {
	// Controls who is responsible for payment-related negative balances on this account. The platform remains liable for negative balances on its own account. To use Stripe negative balance liability, your integration must meet [Managed Risk requirements](https://docs.stripe.com/connect/risk-management/managed-risk). Defaults to `stripe`.
	Payments *string `form:"payments" json:"payments,omitempty"`
}

// A hash of configuration for Stripe-hosted dashboards.
type AccountControllerStripeDashboardParams struct {
	// Whether this account should have access to the full Stripe Dashboard (`full`), to the Express Dashboard (`express`), or to no Stripe-hosted dashboard (`none`). Defaults to `full`.
	Type *string `form:"type" json:"type,omitempty"`
}

// Configures the account's Dashboard access, loss liability, requirements collection, and Stripe fee responsibility.
type AccountControllerParams struct {
	// A hash of configuration describing the Connect application that controls the account.
	Application *AccountControllerApplicationParams `form:"application" json:"application,omitempty"`
	// Properties of the account's dashboard.
	Dashboard *AccountControllerDashboardParams `form:"dashboard" json:"dashboard,omitempty"`
	// A hash of configuration for who pays Stripe fees for product usage on this account.
	Fees *AccountControllerFeesParams `form:"fees" json:"fees,omitempty"`
	// A hash of configuration for products that have negative balance liability, and whether Stripe or a Connect application is responsible for them.
	Losses *AccountControllerLossesParams `form:"losses" json:"losses,omitempty"`
	// Who collects updated information when the account's requirements are due or change. Defaults to `stripe`. Setting this to `application` can require you to acknowledge responsibility for collecting requirements in your [Platform profile](https://dashboard.stripe.com/settings/connect/platform-profile) before you create the account.
	RequirementCollection *string `form:"requirement_collection" json:"requirement_collection,omitempty"`
	// A hash of configuration for Stripe-hosted dashboards.
	StripeDashboard *AccountControllerStripeDashboardParams `form:"stripe_dashboard" json:"stripe_dashboard,omitempty"`
}

// With [Connect](https://docs.stripe.com/connect), you can reject accounts that you have flagged as suspicious.
//
// Only accounts where your platform is liable for negative account balances, which includes Custom and Express accounts, can be rejected.
type AccountRejectParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Whether to pause payouts on the account as part of the rejection. Defaults to `pause`. Use `none` to leave payouts enabled.
	PayoutsAction *string `form:"payouts_action" json:"payouts_action,omitempty"`
	// The reason for rejecting the account. Can be `fraud_payment_method_casher`, `fraud_payment_method_tester`, `fraud_no_intent_to_fulfill`, `fraud_other`, `credit`, `terms_of_service`, or `other`.
	Reason *string `form:"reason" json:"reason"`
}

// AddExpand appends a new field to expand.
func (p *AccountRejectParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// With Connect, you can unreject accounts that you have previously rejected.
//
// Only accounts that were rejected by your platform can be unrejected. This API cannot be used to unreject accounts that were rejected by Stripe.
//
// Unreject will only enable charges and/or payouts if there are no other restrictions other than those placed by a previous rejection. If you have separately paused charges and/or payouts outside of rejection, those pauses will remain in place after unrejection.
type AccountUnrejectParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *AccountUnrejectParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// With [Connect](https://docs.stripe.com/connect), you can delete accounts you manage.
//
// Sandbox accounts can be deleted at any time.
//
// Live-mode accounts that have access to the standard dashboard and Stripe is responsible for negative account balances cannot be deleted, which includes Standard accounts. All other Live-mode accounts, can be deleted when all [balances](https://docs.stripe.com/api/balance/balance_object) are zero.
//
// If you want to delete your own account, use the [account information tab in your account settings](https://dashboard.stripe.com/settings/account) instead.
type AccountDeleteParams struct {
	Params `form:"*"`
}

// Retrieves the details of an account.
type AccountRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *AccountRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The applicant's gross annual revenue for its preceding fiscal year.
type AccountUpdateBusinessProfileAnnualRevenueParams struct {
	// A non-negative integer representing the amount in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The close-out date of the preceding fiscal year in ISO 8601 format. E.g. 2023-12-31 for the 31st of December, 2023.
	FiscalYearEnd *string `form:"fiscal_year_end" json:"fiscal_year_end"`
}

// An estimate of the monthly revenue of the business. Only accepted for accounts in Brazil and India.
type AccountUpdateBusinessProfileMonthlyEstimatedRevenueParams struct {
	// A non-negative integer representing how much to charge in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// Business information about the account.
type AccountUpdateBusinessProfileParams struct {
	// The applicant's gross annual revenue for its preceding fiscal year.
	AnnualRevenue *AccountUpdateBusinessProfileAnnualRevenueParams `form:"annual_revenue" json:"annual_revenue,omitempty"`
	// An estimated upper bound of employees, contractors, vendors, etc. currently working for the business.
	EstimatedWorkerCount *int64 `form:"estimated_worker_count" json:"estimated_worker_count,omitempty"`
	// [The merchant category code for the account](https://docs.stripe.com/connect/setting-mcc). MCCs are used to classify businesses based on the goods or services they provide.
	MCC *string `form:"mcc" json:"mcc,omitempty"`
	// Whether the business is a minority-owned, women-owned, and/or LGBTQI+ -owned business.
	MinorityOwnedBusinessDesignation []*string `form:"minority_owned_business_designation" json:"minority_owned_business_designation,omitempty"`
	// An estimate of the monthly revenue of the business. Only accepted for accounts in Brazil and India.
	MonthlyEstimatedRevenue *AccountUpdateBusinessProfileMonthlyEstimatedRevenueParams `form:"monthly_estimated_revenue" json:"monthly_estimated_revenue,omitempty"`
	// The customer-facing business name.
	Name *string `form:"name" json:"name,omitempty"`
	// Internal-only description of the product sold by, or service provided by, the business. Used by Stripe for risk and underwriting purposes.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
	// A link to the business's publicly available terms related to the Specified Commercial Transaction Act. Only used for accounts in Japan.
	SpecifiedCommercialTransactionsActURL *string `form:"specified_commercial_transactions_act_url" json:"specified_commercial_transactions_act_url,omitempty"`
	// A publicly available mailing address for sending support issues to.
	SupportAddress *AddressParams `form:"support_address" json:"support_address,omitempty"`
	// A publicly available email address for sending support issues to.
	SupportEmail *string `form:"support_email" json:"support_email,omitempty"`
	// A publicly available phone number to call with support issues.
	SupportPhone *string `form:"support_phone" json:"support_phone,omitempty"`
	// A publicly available website for handling support issues.
	SupportURL *string `form:"support_url" json:"support_url,omitempty"`
	// The business's publicly available website.
	URL         *string                                        `form:"url" json:"url,omitempty"`
	UnsetFields []AccountUpdateBusinessProfileParamsUnsetField `form:"-" json:"-"`
}

// AccountUpdateBusinessProfileParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateBusinessProfileParams.
type AccountUpdateBusinessProfileParamsUnsetField string

const (
	AccountUpdateBusinessProfileParamsUnsetFieldSpecifiedCommercialTransactionsActURL AccountUpdateBusinessProfileParamsUnsetField = "specified_commercial_transactions_act_url"
	AccountUpdateBusinessProfileParamsUnsetFieldSupportURL                            AccountUpdateBusinessProfileParamsUnsetField = "support_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateBusinessProfileParams) AddUnsetField(field AccountUpdateBusinessProfileParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The acss_debit_payments capability.
type AccountUpdateCapabilitiesACSSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The affirm_payments capability.
type AccountUpdateCapabilitiesAffirmPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The afterpay_clearpay_payments capability.
type AccountUpdateCapabilitiesAfterpayClearpayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The alma_payments capability.
type AccountUpdateCapabilitiesAlmaPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The amazon_pay_payments capability.
type AccountUpdateCapabilitiesAmazonPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The app_distribution capability.
type AccountUpdateCapabilitiesAppDistributionParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The au_becs_debit_payments capability.
type AccountUpdateCapabilitiesAUBECSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The automatic_indirect_tax capability.
type AccountUpdateCapabilitiesAutomaticIndirectTaxParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bacs_debit_payments capability.
type AccountUpdateCapabilitiesBACSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bancontact_payments capability.
type AccountUpdateCapabilitiesBancontactPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bank_transfer_payments capability.
type AccountUpdateCapabilitiesBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The billie_payments capability.
type AccountUpdateCapabilitiesBilliePaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bizum_payments capability.
type AccountUpdateCapabilitiesBizumPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The blik_payments capability.
type AccountUpdateCapabilitiesBLIKPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The blik_recurring_payments capability.
type AccountUpdateCapabilitiesBLIKRecurringPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The boleto_payments capability.
type AccountUpdateCapabilitiesBoletoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The card_issuing capability.
type AccountUpdateCapabilitiesCardIssuingParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Protection for connected accounts migrating from another PSP.
type AccountUpdateCapabilitiesCardPaymentsProtectionsPspMigrationParams struct {
	// Passing true requests the protection.
	Requested *bool `form:"requested" json:"requested"`
}

// Protections to apply to this capability.
type AccountUpdateCapabilitiesCardPaymentsProtectionsParams struct {
	// Protection for connected accounts migrating from another PSP.
	PspMigration *AccountUpdateCapabilitiesCardPaymentsProtectionsPspMigrationParams `form:"psp_migration" json:"psp_migration"`
}

// The card_payments capability.
type AccountUpdateCapabilitiesCardPaymentsParams struct {
	// Protections to apply to this capability.
	Protections *AccountUpdateCapabilitiesCardPaymentsProtectionsParams `form:"protections" json:"protections,omitempty"`
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The cartes_bancaires_payments capability.
type AccountUpdateCapabilitiesCartesBancairesPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The cashapp_payments capability.
type AccountUpdateCapabilitiesCashAppPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The crypto_payments capability.
type AccountUpdateCapabilitiesCryptoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The eps_payments capability.
type AccountUpdateCapabilitiesEPSPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The fpx_payments capability.
type AccountUpdateCapabilitiesFPXPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The gb_bank_transfer_payments capability.
type AccountUpdateCapabilitiesGBBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The giropay_payments capability.
type AccountUpdateCapabilitiesGiropayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The gopay_payments capability.
type AccountUpdateCapabilitiesGopayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The grabpay_payments capability.
type AccountUpdateCapabilitiesGrabpayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The id_bank_transfer_payments capability.
type AccountUpdateCapabilitiesIDBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The id_bank_transfer_payments_bca capability.
type AccountUpdateCapabilitiesIDBankTransferPaymentsBcaParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The ideal_payments capability.
type AccountUpdateCapabilitiesIDEALPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The india_international_payments capability.
type AccountUpdateCapabilitiesIndiaInternationalPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The jcb_payments capability.
type AccountUpdateCapabilitiesJCBPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The jp_bank_transfer_payments capability.
type AccountUpdateCapabilitiesJPBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The kakao_pay_payments capability.
type AccountUpdateCapabilitiesKakaoPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The klarna_payments capability.
type AccountUpdateCapabilitiesKlarnaPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The konbini_payments capability.
type AccountUpdateCapabilitiesKonbiniPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The kr_card_payments capability.
type AccountUpdateCapabilitiesKrCardPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The legacy_payments capability.
type AccountUpdateCapabilitiesLegacyPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The link_payments capability.
type AccountUpdateCapabilitiesLinkPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The mb_way_payments capability.
type AccountUpdateCapabilitiesMbWayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The mobilepay_payments capability.
type AccountUpdateCapabilitiesMobilepayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The multibanco_payments capability.
type AccountUpdateCapabilitiesMultibancoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The mx_bank_transfer_payments capability.
type AccountUpdateCapabilitiesMXBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The naver_pay_payments capability.
type AccountUpdateCapabilitiesNaverPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The nz_bank_account_becs_debit_payments capability.
type AccountUpdateCapabilitiesNzBankAccountBECSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The oxxo_payments capability.
type AccountUpdateCapabilitiesOXXOPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The p24_payments capability.
type AccountUpdateCapabilitiesP24PaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The pay_by_bank_payments capability.
type AccountUpdateCapabilitiesPayByBankPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The payco_payments capability.
type AccountUpdateCapabilitiesPaycoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The paynow_payments capability.
type AccountUpdateCapabilitiesPayNowPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The paypal_payments capability.
type AccountUpdateCapabilitiesPaypalPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The paypay_payments capability.
type AccountUpdateCapabilitiesPaypayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The payto_payments capability.
type AccountUpdateCapabilitiesPaytoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The pix_payments capability.
type AccountUpdateCapabilitiesPixPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The promptpay_payments capability.
type AccountUpdateCapabilitiesPromptPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The qris_payments capability.
type AccountUpdateCapabilitiesQrisPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The rechnung_payments capability.
type AccountUpdateCapabilitiesRechnungPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The revolut_pay_payments capability.
type AccountUpdateCapabilitiesRevolutPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The samsung_pay_payments capability.
type AccountUpdateCapabilitiesSamsungPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The satispay_payments capability.
type AccountUpdateCapabilitiesSatispayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The scalapay_payments capability.
type AccountUpdateCapabilitiesScalapayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sepa_bank_transfer_payments capability.
type AccountUpdateCapabilitiesSEPABankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sepa_debit_payments capability.
type AccountUpdateCapabilitiesSEPADebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sequra_payments capability.
type AccountUpdateCapabilitiesSequraPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The shopeepay_payments capability.
type AccountUpdateCapabilitiesShopeepayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sofort_payments capability.
type AccountUpdateCapabilitiesSofortPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The stripe_balance_payments capability.
type AccountUpdateCapabilitiesStripeBalancePaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sunbit_payments capability.
type AccountUpdateCapabilitiesSunbitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The swish_payments capability.
type AccountUpdateCapabilitiesSwishPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The tax_reporting_us_1099_k capability.
type AccountUpdateCapabilitiesTaxReportingUS1099KParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The tax_reporting_us_1099_misc capability.
type AccountUpdateCapabilitiesTaxReportingUS1099MISCParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The transfers capability.
type AccountUpdateCapabilitiesTransfersParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury capability.
type AccountUpdateCapabilitiesTreasuryParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury_evolve capability.
type AccountUpdateCapabilitiesTreasuryEvolveParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury_fifth_third capability.
type AccountUpdateCapabilitiesTreasuryFifthThirdParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury_goldman_sachs capability.
type AccountUpdateCapabilitiesTreasuryGoldmanSachsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The twint_payments capability.
type AccountUpdateCapabilitiesTWINTPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The upi_payments capability.
type AccountUpdateCapabilitiesUpiPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The us_bank_account_ach_payments capability.
type AccountUpdateCapabilitiesUSBankAccountACHPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The us_bank_transfer_payments capability.
type AccountUpdateCapabilitiesUSBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The vipps_payments capability.
type AccountUpdateCapabilitiesVippsPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The wero_payments capability.
type AccountUpdateCapabilitiesWeroPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The zip_payments capability.
type AccountUpdateCapabilitiesZipPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Each key of the dictionary represents a capability, and each capability
// maps to its settings (for example, whether it has been requested or not). Each
// capability is inactive until you have provided its specific
// requirements and Stripe has verified them. An account might have some
// of its requested capabilities be active and some be inactive.
//
// Required when [account.controller.stripe_dashboard.type](https://docs.stripe.com/api/accounts/create#create_account-controller-dashboard-type)
// is `none`, which includes Custom accounts.
type AccountUpdateCapabilitiesParams struct {
	// The acss_debit_payments capability.
	ACSSDebitPayments *AccountUpdateCapabilitiesACSSDebitPaymentsParams `form:"acss_debit_payments" json:"acss_debit_payments,omitempty"`
	// The affirm_payments capability.
	AffirmPayments *AccountUpdateCapabilitiesAffirmPaymentsParams `form:"affirm_payments" json:"affirm_payments,omitempty"`
	// The afterpay_clearpay_payments capability.
	AfterpayClearpayPayments *AccountUpdateCapabilitiesAfterpayClearpayPaymentsParams `form:"afterpay_clearpay_payments" json:"afterpay_clearpay_payments,omitempty"`
	// The alma_payments capability.
	AlmaPayments *AccountUpdateCapabilitiesAlmaPaymentsParams `form:"alma_payments" json:"alma_payments,omitempty"`
	// The amazon_pay_payments capability.
	AmazonPayPayments *AccountUpdateCapabilitiesAmazonPayPaymentsParams `form:"amazon_pay_payments" json:"amazon_pay_payments,omitempty"`
	// The app_distribution capability.
	AppDistribution *AccountUpdateCapabilitiesAppDistributionParams `form:"app_distribution" json:"app_distribution,omitempty"`
	// The au_becs_debit_payments capability.
	AUBECSDebitPayments *AccountUpdateCapabilitiesAUBECSDebitPaymentsParams `form:"au_becs_debit_payments" json:"au_becs_debit_payments,omitempty"`
	// The automatic_indirect_tax capability.
	AutomaticIndirectTax *AccountUpdateCapabilitiesAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
	// The bacs_debit_payments capability.
	BACSDebitPayments *AccountUpdateCapabilitiesBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// The bancontact_payments capability.
	BancontactPayments *AccountUpdateCapabilitiesBancontactPaymentsParams `form:"bancontact_payments" json:"bancontact_payments,omitempty"`
	// The bank_transfer_payments capability.
	BankTransferPayments *AccountUpdateCapabilitiesBankTransferPaymentsParams `form:"bank_transfer_payments" json:"bank_transfer_payments,omitempty"`
	// The billie_payments capability.
	BilliePayments *AccountUpdateCapabilitiesBilliePaymentsParams `form:"billie_payments" json:"billie_payments,omitempty"`
	// The bizum_payments capability.
	BizumPayments *AccountUpdateCapabilitiesBizumPaymentsParams `form:"bizum_payments" json:"bizum_payments,omitempty"`
	// The blik_payments capability.
	BLIKPayments *AccountUpdateCapabilitiesBLIKPaymentsParams `form:"blik_payments" json:"blik_payments,omitempty"`
	// The blik_recurring_payments capability.
	BLIKRecurringPayments *AccountUpdateCapabilitiesBLIKRecurringPaymentsParams `form:"blik_recurring_payments" json:"blik_recurring_payments,omitempty"`
	// The boleto_payments capability.
	BoletoPayments *AccountUpdateCapabilitiesBoletoPaymentsParams `form:"boleto_payments" json:"boleto_payments,omitempty"`
	// The card_issuing capability.
	CardIssuing *AccountUpdateCapabilitiesCardIssuingParams `form:"card_issuing" json:"card_issuing,omitempty"`
	// The card_payments capability.
	CardPayments *AccountUpdateCapabilitiesCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// The cartes_bancaires_payments capability.
	CartesBancairesPayments *AccountUpdateCapabilitiesCartesBancairesPaymentsParams `form:"cartes_bancaires_payments" json:"cartes_bancaires_payments,omitempty"`
	// The cashapp_payments capability.
	CashAppPayments *AccountUpdateCapabilitiesCashAppPaymentsParams `form:"cashapp_payments" json:"cashapp_payments,omitempty"`
	// The crypto_payments capability.
	CryptoPayments *AccountUpdateCapabilitiesCryptoPaymentsParams `form:"crypto_payments" json:"crypto_payments,omitempty"`
	// The eps_payments capability.
	EPSPayments *AccountUpdateCapabilitiesEPSPaymentsParams `form:"eps_payments" json:"eps_payments,omitempty"`
	// The fpx_payments capability.
	FPXPayments *AccountUpdateCapabilitiesFPXPaymentsParams `form:"fpx_payments" json:"fpx_payments,omitempty"`
	// The gb_bank_transfer_payments capability.
	GBBankTransferPayments *AccountUpdateCapabilitiesGBBankTransferPaymentsParams `form:"gb_bank_transfer_payments" json:"gb_bank_transfer_payments,omitempty"`
	// The giropay_payments capability.
	GiropayPayments *AccountUpdateCapabilitiesGiropayPaymentsParams `form:"giropay_payments" json:"giropay_payments,omitempty"`
	// The gopay_payments capability.
	GopayPayments *AccountUpdateCapabilitiesGopayPaymentsParams `form:"gopay_payments" json:"gopay_payments,omitempty"`
	// The grabpay_payments capability.
	GrabpayPayments *AccountUpdateCapabilitiesGrabpayPaymentsParams `form:"grabpay_payments" json:"grabpay_payments,omitempty"`
	// The id_bank_transfer_payments capability.
	IDBankTransferPayments *AccountUpdateCapabilitiesIDBankTransferPaymentsParams `form:"id_bank_transfer_payments" json:"id_bank_transfer_payments,omitempty"`
	// The id_bank_transfer_payments_bca capability.
	IDBankTransferPaymentsBca *AccountUpdateCapabilitiesIDBankTransferPaymentsBcaParams `form:"id_bank_transfer_payments_bca" json:"id_bank_transfer_payments_bca,omitempty"`
	// The ideal_payments capability.
	IDEALPayments *AccountUpdateCapabilitiesIDEALPaymentsParams `form:"ideal_payments" json:"ideal_payments,omitempty"`
	// The india_international_payments capability.
	IndiaInternationalPayments *AccountUpdateCapabilitiesIndiaInternationalPaymentsParams `form:"india_international_payments" json:"india_international_payments,omitempty"`
	// The jcb_payments capability.
	JCBPayments *AccountUpdateCapabilitiesJCBPaymentsParams `form:"jcb_payments" json:"jcb_payments,omitempty"`
	// The jp_bank_transfer_payments capability.
	JPBankTransferPayments *AccountUpdateCapabilitiesJPBankTransferPaymentsParams `form:"jp_bank_transfer_payments" json:"jp_bank_transfer_payments,omitempty"`
	// The kakao_pay_payments capability.
	KakaoPayPayments *AccountUpdateCapabilitiesKakaoPayPaymentsParams `form:"kakao_pay_payments" json:"kakao_pay_payments,omitempty"`
	// The klarna_payments capability.
	KlarnaPayments *AccountUpdateCapabilitiesKlarnaPaymentsParams `form:"klarna_payments" json:"klarna_payments,omitempty"`
	// The konbini_payments capability.
	KonbiniPayments *AccountUpdateCapabilitiesKonbiniPaymentsParams `form:"konbini_payments" json:"konbini_payments,omitempty"`
	// The kr_card_payments capability.
	KrCardPayments *AccountUpdateCapabilitiesKrCardPaymentsParams `form:"kr_card_payments" json:"kr_card_payments,omitempty"`
	// The legacy_payments capability.
	LegacyPayments *AccountUpdateCapabilitiesLegacyPaymentsParams `form:"legacy_payments" json:"legacy_payments,omitempty"`
	// The link_payments capability.
	LinkPayments *AccountUpdateCapabilitiesLinkPaymentsParams `form:"link_payments" json:"link_payments,omitempty"`
	// The mb_way_payments capability.
	MbWayPayments *AccountUpdateCapabilitiesMbWayPaymentsParams `form:"mb_way_payments" json:"mb_way_payments,omitempty"`
	// The mobilepay_payments capability.
	MobilepayPayments *AccountUpdateCapabilitiesMobilepayPaymentsParams `form:"mobilepay_payments" json:"mobilepay_payments,omitempty"`
	// The multibanco_payments capability.
	MultibancoPayments *AccountUpdateCapabilitiesMultibancoPaymentsParams `form:"multibanco_payments" json:"multibanco_payments,omitempty"`
	// The mx_bank_transfer_payments capability.
	MXBankTransferPayments *AccountUpdateCapabilitiesMXBankTransferPaymentsParams `form:"mx_bank_transfer_payments" json:"mx_bank_transfer_payments,omitempty"`
	// The naver_pay_payments capability.
	NaverPayPayments *AccountUpdateCapabilitiesNaverPayPaymentsParams `form:"naver_pay_payments" json:"naver_pay_payments,omitempty"`
	// The nz_bank_account_becs_debit_payments capability.
	NzBankAccountBECSDebitPayments *AccountUpdateCapabilitiesNzBankAccountBECSDebitPaymentsParams `form:"nz_bank_account_becs_debit_payments" json:"nz_bank_account_becs_debit_payments,omitempty"`
	// The oxxo_payments capability.
	OXXOPayments *AccountUpdateCapabilitiesOXXOPaymentsParams `form:"oxxo_payments" json:"oxxo_payments,omitempty"`
	// The p24_payments capability.
	P24Payments *AccountUpdateCapabilitiesP24PaymentsParams `form:"p24_payments" json:"p24_payments,omitempty"`
	// The pay_by_bank_payments capability.
	PayByBankPayments *AccountUpdateCapabilitiesPayByBankPaymentsParams `form:"pay_by_bank_payments" json:"pay_by_bank_payments,omitempty"`
	// The payco_payments capability.
	PaycoPayments *AccountUpdateCapabilitiesPaycoPaymentsParams `form:"payco_payments" json:"payco_payments,omitempty"`
	// The paynow_payments capability.
	PayNowPayments *AccountUpdateCapabilitiesPayNowPaymentsParams `form:"paynow_payments" json:"paynow_payments,omitempty"`
	// The paypal_payments capability.
	PaypalPayments *AccountUpdateCapabilitiesPaypalPaymentsParams `form:"paypal_payments" json:"paypal_payments,omitempty"`
	// The paypay_payments capability.
	PaypayPayments *AccountUpdateCapabilitiesPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// The payto_payments capability.
	PaytoPayments *AccountUpdateCapabilitiesPaytoPaymentsParams `form:"payto_payments" json:"payto_payments,omitempty"`
	// The pix_payments capability.
	PixPayments *AccountUpdateCapabilitiesPixPaymentsParams `form:"pix_payments" json:"pix_payments,omitempty"`
	// The promptpay_payments capability.
	PromptPayPayments *AccountUpdateCapabilitiesPromptPayPaymentsParams `form:"promptpay_payments" json:"promptpay_payments,omitempty"`
	// The qris_payments capability.
	QrisPayments *AccountUpdateCapabilitiesQrisPaymentsParams `form:"qris_payments" json:"qris_payments,omitempty"`
	// The rechnung_payments capability.
	RechnungPayments *AccountUpdateCapabilitiesRechnungPaymentsParams `form:"rechnung_payments" json:"rechnung_payments,omitempty"`
	// The revolut_pay_payments capability.
	RevolutPayPayments *AccountUpdateCapabilitiesRevolutPayPaymentsParams `form:"revolut_pay_payments" json:"revolut_pay_payments,omitempty"`
	// The samsung_pay_payments capability.
	SamsungPayPayments *AccountUpdateCapabilitiesSamsungPayPaymentsParams `form:"samsung_pay_payments" json:"samsung_pay_payments,omitempty"`
	// The satispay_payments capability.
	SatispayPayments *AccountUpdateCapabilitiesSatispayPaymentsParams `form:"satispay_payments" json:"satispay_payments,omitempty"`
	// The scalapay_payments capability.
	ScalapayPayments *AccountUpdateCapabilitiesScalapayPaymentsParams `form:"scalapay_payments" json:"scalapay_payments,omitempty"`
	// The sepa_bank_transfer_payments capability.
	SEPABankTransferPayments *AccountUpdateCapabilitiesSEPABankTransferPaymentsParams `form:"sepa_bank_transfer_payments" json:"sepa_bank_transfer_payments,omitempty"`
	// The sepa_debit_payments capability.
	SEPADebitPayments *AccountUpdateCapabilitiesSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// The sequra_payments capability.
	SequraPayments *AccountUpdateCapabilitiesSequraPaymentsParams `form:"sequra_payments" json:"sequra_payments,omitempty"`
	// The shopeepay_payments capability.
	ShopeepayPayments *AccountUpdateCapabilitiesShopeepayPaymentsParams `form:"shopeepay_payments" json:"shopeepay_payments,omitempty"`
	// The sofort_payments capability.
	SofortPayments *AccountUpdateCapabilitiesSofortPaymentsParams `form:"sofort_payments" json:"sofort_payments,omitempty"`
	// The stripe_balance_payments capability.
	StripeBalancePayments *AccountUpdateCapabilitiesStripeBalancePaymentsParams `form:"stripe_balance_payments" json:"stripe_balance_payments,omitempty"`
	// The sunbit_payments capability.
	SunbitPayments *AccountUpdateCapabilitiesSunbitPaymentsParams `form:"sunbit_payments" json:"sunbit_payments,omitempty"`
	// The swish_payments capability.
	SwishPayments *AccountUpdateCapabilitiesSwishPaymentsParams `form:"swish_payments" json:"swish_payments,omitempty"`
	// The tax_reporting_us_1099_k capability.
	TaxReportingUS1099K *AccountUpdateCapabilitiesTaxReportingUS1099KParams `form:"tax_reporting_us_1099_k" json:"tax_reporting_us_1099_k,omitempty"`
	// The tax_reporting_us_1099_misc capability.
	TaxReportingUS1099MISC *AccountUpdateCapabilitiesTaxReportingUS1099MISCParams `form:"tax_reporting_us_1099_misc" json:"tax_reporting_us_1099_misc,omitempty"`
	// The transfers capability.
	Transfers *AccountUpdateCapabilitiesTransfersParams `form:"transfers" json:"transfers,omitempty"`
	// The treasury capability.
	Treasury *AccountUpdateCapabilitiesTreasuryParams `form:"treasury" json:"treasury,omitempty"`
	// The treasury_evolve capability.
	TreasuryEvolve *AccountUpdateCapabilitiesTreasuryEvolveParams `form:"treasury_evolve" json:"treasury_evolve,omitempty"`
	// The treasury_fifth_third capability.
	TreasuryFifthThird *AccountUpdateCapabilitiesTreasuryFifthThirdParams `form:"treasury_fifth_third" json:"treasury_fifth_third,omitempty"`
	// The treasury_goldman_sachs capability.
	TreasuryGoldmanSachs *AccountUpdateCapabilitiesTreasuryGoldmanSachsParams `form:"treasury_goldman_sachs" json:"treasury_goldman_sachs,omitempty"`
	// The twint_payments capability.
	TWINTPayments *AccountUpdateCapabilitiesTWINTPaymentsParams `form:"twint_payments" json:"twint_payments,omitempty"`
	// The upi_payments capability.
	UpiPayments *AccountUpdateCapabilitiesUpiPaymentsParams `form:"upi_payments" json:"upi_payments,omitempty"`
	// The us_bank_account_ach_payments capability.
	USBankAccountACHPayments *AccountUpdateCapabilitiesUSBankAccountACHPaymentsParams `form:"us_bank_account_ach_payments" json:"us_bank_account_ach_payments,omitempty"`
	// The us_bank_transfer_payments capability.
	USBankTransferPayments *AccountUpdateCapabilitiesUSBankTransferPaymentsParams `form:"us_bank_transfer_payments" json:"us_bank_transfer_payments,omitempty"`
	// The vipps_payments capability.
	VippsPayments *AccountUpdateCapabilitiesVippsPaymentsParams `form:"vipps_payments" json:"vipps_payments,omitempty"`
	// The wero_payments capability.
	WeroPayments *AccountUpdateCapabilitiesWeroPaymentsParams `form:"wero_payments" json:"wero_payments,omitempty"`
	// The zip_payments capability.
	ZipPayments *AccountUpdateCapabilitiesZipPaymentsParams `form:"zip_payments" json:"zip_payments,omitempty"`
}

// The Kana variation of the company's primary address (Japan only).
type AccountUpdateCompanyAddressKanaParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// The Kanji variation of the company's primary address (Japan only).
type AccountUpdateCompanyAddressKanjiParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// This hash is used to attest that the directors information provided to Stripe is both current and correct.
type AccountUpdateCompanyDirectorshipDeclarationParams struct {
	// The Unix timestamp marking when the directorship declaration attestation was made.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the directorship declaration attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the directorship declaration attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
type AccountUpdateCompanyOwnershipDeclarationParams struct {
	// The Unix timestamp marking when the beneficial owner attestation was made.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the beneficial owner attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the beneficial owner attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}
type AccountUpdateCompanyRegistrationDateParams struct {
	// The day of registration, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of registration, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of registration.
	Year *int64 `form:"year" json:"year"`
}

// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
type AccountUpdateCompanyRepresentativeDeclarationParams struct {
	// The Unix timestamp marking when the representative declaration attestation was made.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the representative declaration attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the representative declaration attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// A document verifying the business.
type AccountUpdateCompanyVerificationDocumentParams struct {
	// The back of a document returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `additional_verification`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// The front of a document returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `additional_verification`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// Information on the verification state of the company.
type AccountUpdateCompanyVerificationParams struct {
	// A document verifying the business.
	Document *AccountUpdateCompanyVerificationDocumentParams `form:"document" json:"document,omitempty"`
}

// Information about the company or business. This field is available for any `business_type`. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
type AccountUpdateCompanyParams struct {
	// The company's primary address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The Kana variation of the company's primary address (Japan only).
	AddressKana *AccountUpdateCompanyAddressKanaParams `form:"address_kana" json:"address_kana,omitempty"`
	// The Kanji variation of the company's primary address (Japan only).
	AddressKanji *AccountUpdateCompanyAddressKanjiParams `form:"address_kanji" json:"address_kanji,omitempty"`
	// The location where the business is administered.
	AdministrativeAddress *AddressParams `form:"administrative_address" json:"administrative_address,omitempty"`
	// This hash is used to attest that the directors information provided to Stripe is both current and correct.
	DirectorshipDeclaration *AccountUpdateCompanyDirectorshipDeclarationParams `form:"directorship_declaration" json:"directorship_declaration,omitempty"`
	// Whether the company's directors have been provided. Set this Boolean to `true` after creating all the company's directors with [the Persons API](https://docs.stripe.com/api/persons) for accounts with a `relationship.director` requirement. This value is not automatically set to `true` after creating directors, so it needs to be updated to indicate all directors have been provided.
	DirectorsProvided *bool `form:"directors_provided" json:"directors_provided,omitempty"`
	// Whether the company's executives have been provided. Set this Boolean to `true` after creating all the company's executives with [the Persons API](https://docs.stripe.com/api/persons) for accounts with a `relationship.executive` requirement.
	ExecutivesProvided *bool `form:"executives_provided" json:"executives_provided,omitempty"`
	// The export license ID number of the company, also referred as Import Export Code (India only).
	ExportLicenseID *string `form:"export_license_id" json:"export_license_id,omitempty"`
	// The purpose code to use for export transactions (India only).
	ExportPurposeCode *string `form:"export_purpose_code" json:"export_purpose_code,omitempty"`
	// The company's legal name.
	Name *string `form:"name" json:"name,omitempty"`
	// The Kana variation of the company's legal name (Japan only).
	NameKana *string `form:"name_kana" json:"name_kana,omitempty"`
	// The Kanji variation of the company's legal name (Japan only).
	NameKanji *string `form:"name_kanji" json:"name_kanji,omitempty"`
	// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
	OwnershipDeclaration *AccountUpdateCompanyOwnershipDeclarationParams `form:"ownership_declaration" json:"ownership_declaration,omitempty"`
	// This value is used to determine if a business is exempt from providing ultimate beneficial owners. See [this support article](https://support.stripe.com/questions/exemption-from-providing-ownership-details) and [changelog](https://docs.stripe.com/changelog/acacia/2025-01-27/ownership-exemption-reason-accounts-api) for more details.
	OwnershipExemptionReason *string `form:"ownership_exemption_reason" json:"ownership_exemption_reason,omitempty"`
	// Whether the company's owners have been provided. Set this Boolean to `true` after creating all the company's owners with [the Persons API](https://docs.stripe.com/api/persons) for accounts with a `relationship.owner` requirement.
	OwnersProvided *bool `form:"owners_provided" json:"owners_provided,omitempty"`
	// The company's phone number (used for verification).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// A location where the business has a meaningful physical operating presence.
	PhysicalAddress *AddressParams `form:"physical_address" json:"physical_address,omitempty"`
	// The primary location where the business conducts operations.
	PrincipalPlaceOfBusiness *AddressParams                              `form:"principal_place_of_business" json:"principal_place_of_business,omitempty"`
	RegistrationDate         *AccountUpdateCompanyRegistrationDateParams `form:"registration_date" json:"registration_date,omitempty"`
	// The identification number given to a company when it is registered or incorporated, if distinct from the identification number used for filing taxes. (Examples are the CIN for companies and LLP IN for partnerships in India, and the Company Registration Number in Hong Kong).
	RegistrationNumber *string `form:"registration_number" json:"registration_number,omitempty"`
	// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
	RepresentativeDeclaration *AccountUpdateCompanyRepresentativeDeclarationParams `form:"representative_declaration" json:"representative_declaration,omitempty"`
	// The category identifying the legal structure of the company or legal entity. See [Business structure](https://docs.stripe.com/connect/identity-verification#business-structure) for more details. Pass an empty string to unset this value.
	Structure *string `form:"structure" json:"structure,omitempty"`
	// The business ID number of the company, as appropriate for the company's country. (Examples are an Employer ID Number in the U.S., a Business Number in Canada, or a Company Number in the UK.)
	//
	// Changing this value requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	TaxID *string `form:"tax_id" json:"tax_id,omitempty"`
	// The jurisdiction in which the `tax_id` is registered (Germany-based companies only).
	TaxIDRegistrar *string `form:"tax_id_registrar" json:"tax_id_registrar,omitempty"`
	// The VAT number of the company.
	VATID *string `form:"vat_id" json:"vat_id,omitempty"`
	// Information on the verification state of the company.
	Verification *AccountUpdateCompanyVerificationParams `form:"verification" json:"verification,omitempty"`
	UnsetFields  []AccountUpdateCompanyParamsUnsetField  `form:"-" json:"-"`
}

// AccountUpdateCompanyParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateCompanyParams.
type AccountUpdateCompanyParamsUnsetField string

const (
	AccountUpdateCompanyParamsUnsetFieldOwnershipExemptionReason AccountUpdateCompanyParamsUnsetField = "ownership_exemption_reason"
	AccountUpdateCompanyParamsUnsetFieldRegistrationDate         AccountUpdateCompanyParamsUnsetField = "registration_date"
	AccountUpdateCompanyParamsUnsetFieldStructure                AccountUpdateCompanyParamsUnsetField = "structure"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateCompanyParams) AddUnsetField(field AccountUpdateCompanyParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// One or more documents that support the [Bank account ownership verification](https://support.stripe.com/questions/bank-account-ownership-verification) requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
type AccountUpdateDocumentsBankAccountOwnershipVerificationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of a company's license to operate.
type AccountUpdateDocumentsCompanyLicenseParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents showing the company's governing document (for example, a memorandum of association, constitution, or articles of association).
type AccountUpdateDocumentsCompanyMemorandumOfAssociationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// (Certain countries only) One or more documents showing the ministerial decree legalizing the company's establishment.
type AccountUpdateDocumentsCompanyMinisterialDecreeParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
type AccountUpdateDocumentsCompanyRegistrationVerificationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of a company's tax ID.
type AccountUpdateDocumentsCompanyTaxIDVerificationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of address.
type AccountUpdateDocumentsProofOfAddressParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of business presence.
type AccountUpdateDocumentsProofOfBusinessPresenceParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// Information regarding the person signing the document if applicable.
type AccountUpdateDocumentsProofOfRegistrationSignerParams struct {
	// The token of the person signing the document, if applicable.
	Person *string `form:"person" json:"person,omitempty"`
}

// One or more documents showing the company's proof of registration with the national business registry.
type AccountUpdateDocumentsProofOfRegistrationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
	// Information regarding the person signing the document if applicable.
	Signer *AccountUpdateDocumentsProofOfRegistrationSignerParams `form:"signer" json:"signer,omitempty"`
}

// Information regarding the person signing the document if applicable.
type AccountUpdateDocumentsProofOfUltimateBeneficialOwnershipSignerParams struct {
	// The token of the person signing the document, if applicable.
	Person *string `form:"person" json:"person,omitempty"`
}

// One or more documents that demonstrate proof of ultimate beneficial ownership.
type AccountUpdateDocumentsProofOfUltimateBeneficialOwnershipParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
	// Information regarding the person signing the document if applicable.
	Signer *AccountUpdateDocumentsProofOfUltimateBeneficialOwnershipSignerParams `form:"signer" json:"signer,omitempty"`
}

// Documents that may be submitted to satisfy various informational requests.
type AccountUpdateDocumentsParams struct {
	// One or more documents that support the [Bank account ownership verification](https://support.stripe.com/questions/bank-account-ownership-verification) requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
	BankAccountOwnershipVerification *AccountUpdateDocumentsBankAccountOwnershipVerificationParams `form:"bank_account_ownership_verification" json:"bank_account_ownership_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's license to operate.
	CompanyLicense *AccountUpdateDocumentsCompanyLicenseParams `form:"company_license" json:"company_license,omitempty"`
	// One or more documents showing the company's governing document (for example, a memorandum of association, constitution, or articles of association).
	CompanyMemorandumOfAssociation *AccountUpdateDocumentsCompanyMemorandumOfAssociationParams `form:"company_memorandum_of_association" json:"company_memorandum_of_association,omitempty"`
	// (Certain countries only) One or more documents showing the ministerial decree legalizing the company's establishment.
	CompanyMinisterialDecree *AccountUpdateDocumentsCompanyMinisterialDecreeParams `form:"company_ministerial_decree" json:"company_ministerial_decree,omitempty"`
	// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
	CompanyRegistrationVerification *AccountUpdateDocumentsCompanyRegistrationVerificationParams `form:"company_registration_verification" json:"company_registration_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's tax ID.
	CompanyTaxIDVerification *AccountUpdateDocumentsCompanyTaxIDVerificationParams `form:"company_tax_id_verification" json:"company_tax_id_verification,omitempty"`
	// One or more documents that demonstrate proof of address.
	ProofOfAddress *AccountUpdateDocumentsProofOfAddressParams `form:"proof_of_address" json:"proof_of_address,omitempty"`
	// One or more documents that demonstrate proof of business presence.
	ProofOfBusinessPresence *AccountUpdateDocumentsProofOfBusinessPresenceParams `form:"proof_of_business_presence" json:"proof_of_business_presence,omitempty"`
	// One or more documents showing the company's proof of registration with the national business registry.
	ProofOfRegistration *AccountUpdateDocumentsProofOfRegistrationParams `form:"proof_of_registration" json:"proof_of_registration,omitempty"`
	// One or more documents that demonstrate proof of ultimate beneficial ownership.
	ProofOfUltimateBeneficialOwnership *AccountUpdateDocumentsProofOfUltimateBeneficialOwnershipParams `form:"proof_of_ultimate_beneficial_ownership" json:"proof_of_ultimate_beneficial_ownership,omitempty"`
}

// A card or bank account to attach to the account for receiving [payouts](https://docs.stripe.com/connect/bank-debit-card-payouts) (you won't be able to use it for top-ups). You can provide either a token, like the ones returned by [Stripe.js](https://docs.stripe.com/js), or a dictionary, as documented in the `external_account` parameter for [bank account](https://docs.stripe.com/api#account_create_bank_account) creation.
//
// By default, providing an external account sets it as the new default external account for its currency, and deletes the old default if one exists. To add additional external accounts without replacing the existing default for the currency, use the [bank account](https://docs.stripe.com/api#account_create_bank_account) or [card creation](https://docs.stripe.com/api#account_create_card) APIs. After you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
type AccountUpdateExternalAccountParams struct {
	// The name of the person or business that owns the bank account.This field is required when attaching the bank account to a `Customer` object.
	AccountHolderName *string `form:"account_holder_name" json:"account_holder_name,omitempty"`
	// The type of entity that holds the account. It can be `company` or `individual`. This field is required when attaching the bank account to a `Customer` object.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// The account number for the bank account, in string form. Must be a checking account.
	AccountNumber  *string `form:"account_number" json:"account_number,omitempty"`
	AddressCity    *string `form:"address_city" json:"address_city,omitempty"`
	AddressCountry *string `form:"address_country" json:"address_country,omitempty"`
	AddressLine1   *string `form:"address_line1" json:"address_line1,omitempty"`
	AddressLine2   *string `form:"address_line2" json:"address_line2,omitempty"`
	AddressState   *string `form:"address_state" json:"address_state,omitempty"`
	AddressZip     *string `form:"address_zip" json:"address_zip,omitempty"`
	// The country in which the bank account is located.
	Country *string `form:"country" json:"country,omitempty"`
	// The currency the bank account is in. This must be a country/currency pairing that [Stripe supports.](docs/payouts)
	Currency           *string `form:"currency" json:"currency,omitempty"`
	CVC                *string `form:"cvc" json:"cvc,omitempty"`
	DefaultForCurrency *bool   `form:"default_for_currency" json:"default_for_currency,omitempty"`
	ExpMonth           *int64  `form:"exp_month" json:"exp_month,omitempty"`
	ExpYear            *int64  `form:"exp_year" json:"exp_year,omitempty"`
	// Set of [key-value pairs](https://stripe.com/docs/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	Name     *string           `form:"name" json:"name,omitempty"`
	Number   *string           `form:"number" json:"number,omitempty"`
	Object   *string           `form:"object" json:"object"`
	// The routing number, sort code, or other country-appropriate institution number for the bank account. For US bank accounts, this is required and should be the ACH routing number, not the wire routing number. If you are providing an IBAN for `account_number`, this field is not required.
	RoutingNumber *string `form:"routing_number" json:"routing_number,omitempty"`
	Token         *string `form:"token" json:"token,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *AccountUpdateExternalAccountParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A hash of account group type to tokens. These are account groups this account should be added to.
type AccountUpdateGroupsParams struct {
	// The group the account is in to determine their payments pricing, and null if the account is on customized pricing. [See the Platform pricing tool documentation](https://docs.stripe.com/connect/platform-pricing-tools) for details.
	PaymentsPricing *string                               `form:"payments_pricing" json:"payments_pricing,omitempty"`
	UnsetFields     []AccountUpdateGroupsParamsUnsetField `form:"-" json:"-"`
}

// AccountUpdateGroupsParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateGroupsParams.
type AccountUpdateGroupsParamsUnsetField string

const (
	AccountUpdateGroupsParamsUnsetFieldPaymentsPricing AccountUpdateGroupsParamsUnsetField = "payments_pricing"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateGroupsParams) AddUnsetField(field AccountUpdateGroupsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Represents the risk control status of charges. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
type AccountUpdateRiskControlsChargesParams struct {
	// To request to pause a risk control, pass `true`. To request to unpause a risk control, pass `false`.
	// There can be a delay before the risk control is paused or unpaused.
	PauseRequested *bool `form:"pause_requested" json:"pause_requested,omitempty"`
}

// Represents the risk control status of payouts. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
type AccountUpdateRiskControlsPayoutsParams struct {
	// To request to pause a risk control, pass `true`. To request to unpause a risk control, pass `false`.
	// There can be a delay before the risk control is paused or unpaused.
	PauseRequested *bool `form:"pause_requested" json:"pause_requested,omitempty"`
}

// A hash to configure risk controls on the account. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
type AccountUpdateRiskControlsParams struct {
	// Represents the risk control status of charges. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
	Charges *AccountUpdateRiskControlsChargesParams `form:"charges" json:"charges,omitempty"`
	// Represents the risk control status of payouts. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
	Payouts *AccountUpdateRiskControlsPayoutsParams `form:"payouts" json:"payouts,omitempty"`
}

// Settings specific to Bacs Direct Debit payments.
type AccountUpdateSettingsBACSDebitPaymentsParams struct {
	// The Bacs Direct Debit Display Name for this account. For payments made with Bacs Direct Debit, this name appears on the mandate as the statement descriptor. Mobile banking apps display it as the name of the business. To use custom branding, set the Bacs Direct Debit Display Name during or right after creation. Custom branding incurs an additional monthly fee for the platform. If you don't set the display name before requesting Bacs capability, it's automatically set as "Stripe" and the account is onboarded to Stripe branding, which is free.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
}

// Settings specific to bank BCA onboarding for Indonesia bank transfers payments method.
type AccountUpdateSettingsBankBcaOnboardingParams struct {
	// Bank BCA business account holder name
	AccountHolderName *string `form:"account_holder_name" json:"account_holder_name,omitempty"`
	// Bank BCA business account number
	BusinessAccountNumber *string `form:"business_account_number" json:"business_account_number,omitempty"`
}

// Settings used to apply the account's branding to email receipts, invoices, Checkout, and other products.
type AccountUpdateSettingsBrandingParams struct {
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) An icon for the account. Must be square and at least 128px x 128px.
	Icon *string `form:"icon" json:"icon,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) A logo for the account that will be used in Checkout instead of the icon and without the account's name next to it if provided. Must be at least 128px x 128px.
	Logo *string `form:"logo" json:"logo,omitempty"`
	// A CSS hex color value representing the primary branding color for this account.
	PrimaryColor *string `form:"primary_color" json:"primary_color,omitempty"`
	// A CSS hex color value representing the secondary branding color for this account.
	SecondaryColor *string `form:"secondary_color" json:"secondary_color,omitempty"`
}

// Settings specific to the account's use of the Capital product.
type AccountUpdateSettingsCapitalParams struct {
	// The payout destinations excluded from Capital financing payouts.
	ExcludedPayoutDestinations []*string `form:"excluded_payout_destinations" json:"excluded_payout_destinations,omitempty"`
	// Per-currency mapping of user-selected destination accounts used to pay out loans.
	PayoutDestination map[string]string `form:"payout_destination" json:"payout_destination,omitempty"`
	// Per-currency mapping of all destination accounts eligible to receive Capital financing payouts.
	PayoutDestinationSelector map[string][]*string                           `form:"payout_destination_selector" json:"payout_destination_selector,omitempty"`
	UnsetFields               []AccountUpdateSettingsCapitalParamsUnsetField `form:"-" json:"-"`
}

// AccountUpdateSettingsCapitalParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateSettingsCapitalParams.
type AccountUpdateSettingsCapitalParamsUnsetField string

const (
	AccountUpdateSettingsCapitalParamsUnsetFieldExcludedPayoutDestinations AccountUpdateSettingsCapitalParamsUnsetField = "excluded_payout_destinations"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateSettingsCapitalParams) AddUnsetField(field AccountUpdateSettingsCapitalParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details on the account's acceptance of the [Stripe Issuing Terms and Disclosures](https://docs.stripe.com/issuing/connect/tos_acceptance).
type AccountUpdateSettingsCardIssuingTOSAcceptanceParams struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted the service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent   *string                                                         `form:"user_agent" json:"user_agent,omitempty"`
	UnsetFields []AccountUpdateSettingsCardIssuingTOSAcceptanceParamsUnsetField `form:"-" json:"-"`
}

// AccountUpdateSettingsCardIssuingTOSAcceptanceParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateSettingsCardIssuingTOSAcceptanceParams.
type AccountUpdateSettingsCardIssuingTOSAcceptanceParamsUnsetField string

const (
	AccountUpdateSettingsCardIssuingTOSAcceptanceParamsUnsetFieldUserAgent AccountUpdateSettingsCardIssuingTOSAcceptanceParamsUnsetField = "user_agent"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateSettingsCardIssuingTOSAcceptanceParams) AddUnsetField(field AccountUpdateSettingsCardIssuingTOSAcceptanceParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings specific to the account's use of the Card Issuing product.
type AccountUpdateSettingsCardIssuingParams struct {
	// Details on the account's acceptance of the [Stripe Issuing Terms and Disclosures](https://docs.stripe.com/issuing/connect/tos_acceptance).
	TOSAcceptance *AccountUpdateSettingsCardIssuingTOSAcceptanceParams `form:"tos_acceptance" json:"tos_acceptance,omitempty"`
}

// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
type AccountUpdateSettingsCardPaymentsDeclineOnParams struct {
	// Whether Stripe automatically declines charges with an incorrect ZIP or postal code. This setting only applies when a ZIP or postal code is provided and they fail bank verification.
	AVSFailure *bool `form:"avs_failure" json:"avs_failure,omitempty"`
	// Whether Stripe automatically declines charges with an incorrect CVC. This setting only applies when a CVC is provided and it fails bank verification.
	CVCFailure *bool `form:"cvc_failure" json:"cvc_failure,omitempty"`
}

// Settings specific to card charging on the account.
type AccountUpdateSettingsCardPaymentsParams struct {
	// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
	DeclineOn *AccountUpdateSettingsCardPaymentsDeclineOnParams `form:"decline_on" json:"decline_on,omitempty"`
	// The default text that appears on credit card statements when a charge is made. This field prefixes any dynamic `statement_descriptor` specified on the charge. `statement_descriptor_prefix` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefix *string `form:"statement_descriptor_prefix" json:"statement_descriptor_prefix,omitempty"`
	// The Kana variation of the default text that appears on credit card statements when a charge is made (Japan only). This field prefixes any dynamic `statement_descriptor_suffix_kana` specified on the charge. `statement_descriptor_prefix_kana` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefixKana *string `form:"statement_descriptor_prefix_kana" json:"statement_descriptor_prefix_kana,omitempty"`
	// The Kanji variation of the default text that appears on credit card statements when a charge is made (Japan only). This field prefixes any dynamic `statement_descriptor_suffix_kanji` specified on the charge. `statement_descriptor_prefix_kanji` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefixKanji *string                                             `form:"statement_descriptor_prefix_kanji" json:"statement_descriptor_prefix_kanji,omitempty"`
	UnsetFields                    []AccountUpdateSettingsCardPaymentsParamsUnsetField `form:"-" json:"-"`
}

// AccountUpdateSettingsCardPaymentsParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateSettingsCardPaymentsParams.
type AccountUpdateSettingsCardPaymentsParamsUnsetField string

const (
	AccountUpdateSettingsCardPaymentsParamsUnsetFieldStatementDescriptorPrefixKana  AccountUpdateSettingsCardPaymentsParamsUnsetField = "statement_descriptor_prefix_kana"
	AccountUpdateSettingsCardPaymentsParamsUnsetFieldStatementDescriptorPrefixKanji AccountUpdateSettingsCardPaymentsParamsUnsetField = "statement_descriptor_prefix_kanji"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateSettingsCardPaymentsParams) AddUnsetField(field AccountUpdateSettingsCardPaymentsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings specific to the account's use of Invoices.
type AccountUpdateSettingsInvoicesParams struct {
	// The list of default Account Tax IDs to automatically include on invoices. Account Tax IDs get added when an invoice is finalized.
	DefaultAccountTaxIDs []*string `form:"default_account_tax_ids" json:"default_account_tax_ids,omitempty"`
	// Whether to save the payment method after a payment is completed for a one-time invoice or a subscription invoice when the customer already has a default payment method on the hosted invoice page.
	HostedPaymentMethodSave *string                                         `form:"hosted_payment_method_save" json:"hosted_payment_method_save,omitempty"`
	UnsetFields             []AccountUpdateSettingsInvoicesParamsUnsetField `form:"-" json:"-"`
}

// AccountUpdateSettingsInvoicesParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateSettingsInvoicesParams.
type AccountUpdateSettingsInvoicesParamsUnsetField string

const (
	AccountUpdateSettingsInvoicesParamsUnsetFieldDefaultAccountTaxIDs AccountUpdateSettingsInvoicesParamsUnsetField = "default_account_tax_ids"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateSettingsInvoicesParams) AddUnsetField(field AccountUpdateSettingsInvoicesParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings that apply across payment methods for charging on the account.
type AccountUpdateSettingsPaymentsParams struct {
	// When you enable this parameter, the customer of this Account receives an email receipt when their payment succeeds. If this parameter isn't set, the default value is `false`.
	EmailCustomersOnSuccessfulPayment *bool `form:"email_customers_on_successful_payment" json:"email_customers_on_successful_payment,omitempty"`
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a `statement_descriptor_prefix`, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the `statement_descriptor` text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the [account settings documentation](https://docs.stripe.com/get-started/account/statement-descriptors).
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// The Kana variation of `statement_descriptor` used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorKana *string `form:"statement_descriptor_kana" json:"statement_descriptor_kana,omitempty"`
	// The Kanji variation of `statement_descriptor` used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorKanji *string `form:"statement_descriptor_kanji" json:"statement_descriptor_kanji,omitempty"`
}

// Details on when funds from charges are available, and when they are paid out to an external account. For details, see [Manage payout schedule](https://docs.stripe.com/connect/manage-payout-schedule).
type AccountUpdateSettingsPayoutsScheduleParams struct {
	// The number of days charge funds are held before being paid out. May also be set to `minimum`, representing the lowest available value for the account country. Default is `minimum`. The `delay_days` parameter remains at the last configured value if `interval` is `manual`. [Learn more about controlling payout delay days](https://docs.stripe.com/connect/manage-payout-schedule).
	DelayDays        *int64 `form:"delay_days" json:"delay_days,omitempty"`
	DelayDaysMinimum *bool  `form:"-"` // See custom AppendTo
	// How frequently available funds are paid out. One of: `daily`, `manual`, `weekly`, or `monthly`. Default is `daily`.
	Interval *string `form:"interval" json:"interval,omitempty"`
	// The day of the month when available funds are paid out, specified as a number between 1--31. Payouts nominally scheduled between the 29th and 31st of the month are instead sent on the last day of a shorter month. Required and applicable only if `interval` is `monthly` and `monthly_payout_days` is not set.
	MonthlyAnchor *int64 `form:"monthly_anchor" json:"monthly_anchor,omitempty"`
	// The days of the month when available funds are paid out, specified as an array of numbers between 1--31. Payouts nominally scheduled between the 29th and 31st of the month are instead sent on the last day of a shorter month. Required and applicable only if `interval` is `monthly` and `monthly_anchor` is not set.
	MonthlyPayoutDays []*int64 `form:"monthly_payout_days" json:"monthly_payout_days,omitempty"`
	// The day of the week when available funds are paid out, specified as `monday`, `tuesday`, etc. Required and applicable only if `interval` is `weekly` and `weekly_payout_days` is not set.
	WeeklyAnchor *string `form:"weekly_anchor" json:"weekly_anchor,omitempty"`
	// The days of the week when available funds are paid out, specified as an array, e.g., [`monday`, `tuesday`]. Required and applicable only if `interval` is `weekly` and `weekly_anchor` is not set.
	WeeklyPayoutDays []*string `form:"weekly_payout_days" json:"weekly_payout_days,omitempty"`
}

// AppendTo implements custom encoding logic for AccountUpdateSettingsPayoutsScheduleParams.
func (p *AccountUpdateSettingsPayoutsScheduleParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.DelayDaysMinimum) {
		body.Add(form.FormatKey(append(keyParts, "delay_days")), "minimum")
	}
}

// Settings specific to the account's payouts.
type AccountUpdateSettingsPayoutsParams struct {
	// A Boolean indicating whether Stripe should try to reclaim negative balances from an attached bank account. For details, see [Understanding Connect Account Balances](https://docs.stripe.com/connect/account-balances).
	DebitNegativeBalances *bool `form:"debit_negative_balances" json:"debit_negative_balances,omitempty"`
	// Details on when funds from charges are available, and when they are paid out to an external account. For details, see [Manage payout schedule](https://docs.stripe.com/connect/manage-payout-schedule).
	Schedule *AccountUpdateSettingsPayoutsScheduleParams `form:"schedule" json:"schedule,omitempty"`
	// The text that appears on the bank account statement for payouts. If not set, this defaults to the platform's bank descriptor as set in the Dashboard.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
}

// Additional information about your business's website.
type AccountUpdateSettingsPaypayPaymentsSiteAccessibleParams struct{}

// Additional information about your business's website.
type AccountUpdateSettingsPaypayPaymentsSiteInDevelopmentParams struct {
	// The password needed to access your business's website.
	Password *string `form:"password" json:"password"`
	// The username needed to access your business's website.
	Username *string `form:"username" json:"username,omitempty"`
}

// Additional information about your business's website.
type AccountUpdateSettingsPaypayPaymentsSiteRestrictedParams struct {
	// The file explaining the payment flow for your business.
	PaymentFlowFile *string `form:"payment_flow_file" json:"payment_flow_file,omitempty"`
}

// Details regarding your business's website.
type AccountUpdateSettingsPaypayPaymentsSiteParams struct {
	// Additional information about your business's website.
	Accessible *AccountUpdateSettingsPaypayPaymentsSiteAccessibleParams `form:"accessible" json:"accessible,omitempty"`
	// Additional information about your business's website.
	InDevelopment *AccountUpdateSettingsPaypayPaymentsSiteInDevelopmentParams `form:"in_development" json:"in_development,omitempty"`
	// Additional information about your business's website.
	Restricted *AccountUpdateSettingsPaypayPaymentsSiteRestrictedParams `form:"restricted" json:"restricted,omitempty"`
	// The status of your business's website.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings specific to the PayPay payments method.
type AccountUpdateSettingsPaypayPaymentsParams struct {
	// Additional files that are required to support the onboarding process of your business.
	AdditionalFiles []*string `form:"additional_files" json:"additional_files,omitempty"`
	// The type of goods your business sells. Use `digital_content` if you sell digital content. Use `other` for all other types of goods or services.
	GoodsType *string `form:"goods_type" json:"goods_type,omitempty"`
	// Details regarding your business's website.
	Site *AccountUpdateSettingsPaypayPaymentsSiteParams `form:"site" json:"site,omitempty"`
}

// Settings specific to SEPA Direct Debit payments.
type AccountUpdateSettingsSEPADebitPaymentsParams struct {
	// The business creditor id for european payments.
	CreditorID *string `form:"creditor_id" json:"creditor_id,omitempty"`
}

// Smart Disputes auto-respond settings for the account.
type AccountUpdateSettingsSmartDisputesAutoRespondParams struct {
	// The preference setting for auto-respond. Can be 'on', 'off', or 'inherit'.
	Preference *string `form:"preference" json:"preference,omitempty"`
}

// Settings specific to the account's use of Smart Disputes.
type AccountUpdateSettingsSmartDisputesParams struct {
	// Smart Disputes auto-respond settings for the account.
	AutoRespond *AccountUpdateSettingsSmartDisputesAutoRespondParams `form:"auto_respond" json:"auto_respond,omitempty"`
}

// Settings specific to the account's tax forms.
type AccountUpdateSettingsTaxFormsParams struct {
	// Whether the account opted out of receiving their tax forms by postal delivery.
	ConsentedToPaperlessDelivery *bool `form:"consented_to_paperless_delivery" json:"consented_to_paperless_delivery,omitempty"`
}

// Details on the account's acceptance of the Stripe Treasury Services Agreement.
type AccountUpdateSettingsTreasuryTOSAcceptanceParams struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted the service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent   *string                                                      `form:"user_agent" json:"user_agent,omitempty"`
	UnsetFields []AccountUpdateSettingsTreasuryTOSAcceptanceParamsUnsetField `form:"-" json:"-"`
}

// AccountUpdateSettingsTreasuryTOSAcceptanceParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateSettingsTreasuryTOSAcceptanceParams.
type AccountUpdateSettingsTreasuryTOSAcceptanceParamsUnsetField string

const (
	AccountUpdateSettingsTreasuryTOSAcceptanceParamsUnsetFieldUserAgent AccountUpdateSettingsTreasuryTOSAcceptanceParamsUnsetField = "user_agent"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateSettingsTreasuryTOSAcceptanceParams) AddUnsetField(field AccountUpdateSettingsTreasuryTOSAcceptanceParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings specific to the account's Treasury FinancialAccounts.
type AccountUpdateSettingsTreasuryParams struct {
	// Details on the account's acceptance of the Stripe Treasury Services Agreement.
	TOSAcceptance *AccountUpdateSettingsTreasuryTOSAcceptanceParams `form:"tos_acceptance" json:"tos_acceptance,omitempty"`
}

// Settings specific to WeChat Pay payments made through a mobile web browser.
type AccountUpdateSettingsWeChatPayMobileWebPaymentsParams struct {
	// The domains of the user's mobile web checkout pages for WeChat Pay payments.
	Domains     []*string                                                         `form:"domains" json:"domains,omitempty"`
	UnsetFields []AccountUpdateSettingsWeChatPayMobileWebPaymentsParamsUnsetField `form:"-" json:"-"`
}

// AccountUpdateSettingsWeChatPayMobileWebPaymentsParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateSettingsWeChatPayMobileWebPaymentsParams.
type AccountUpdateSettingsWeChatPayMobileWebPaymentsParamsUnsetField string

const (
	AccountUpdateSettingsWeChatPayMobileWebPaymentsParamsUnsetFieldDomains AccountUpdateSettingsWeChatPayMobileWebPaymentsParamsUnsetField = "domains"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateSettingsWeChatPayMobileWebPaymentsParams) AddUnsetField(field AccountUpdateSettingsWeChatPayMobileWebPaymentsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Options for customizing how the account functions within Stripe.
type AccountUpdateSettingsParams struct {
	// Settings specific to Bacs Direct Debit payments.
	BACSDebitPayments *AccountUpdateSettingsBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// Settings specific to bank BCA onboarding for Indonesia bank transfers payments method.
	BankBcaOnboarding *AccountUpdateSettingsBankBcaOnboardingParams `form:"bank_bca_onboarding" json:"bank_bca_onboarding,omitempty"`
	// Settings used to apply the account's branding to email receipts, invoices, Checkout, and other products.
	Branding *AccountUpdateSettingsBrandingParams `form:"branding" json:"branding,omitempty"`
	// Settings specific to the account's use of the Capital product.
	Capital *AccountUpdateSettingsCapitalParams `form:"capital" json:"capital,omitempty"`
	// Settings specific to the account's use of the Card Issuing product.
	CardIssuing *AccountUpdateSettingsCardIssuingParams `form:"card_issuing" json:"card_issuing,omitempty"`
	// Settings specific to card charging on the account.
	CardPayments *AccountUpdateSettingsCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// Settings specific to the account's use of Invoices.
	Invoices *AccountUpdateSettingsInvoicesParams `form:"invoices" json:"invoices,omitempty"`
	// Settings that apply across payment methods for charging on the account.
	Payments *AccountUpdateSettingsPaymentsParams `form:"payments" json:"payments,omitempty"`
	// Settings specific to the account's payouts.
	Payouts *AccountUpdateSettingsPayoutsParams `form:"payouts" json:"payouts,omitempty"`
	// Settings specific to the PayPay payments method.
	PaypayPayments *AccountUpdateSettingsPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// Settings specific to SEPA Direct Debit payments.
	SEPADebitPayments *AccountUpdateSettingsSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// Settings specific to the account's use of Smart Disputes.
	SmartDisputes *AccountUpdateSettingsSmartDisputesParams `form:"smart_disputes" json:"smart_disputes,omitempty"`
	// Settings specific to the account's tax forms.
	TaxForms *AccountUpdateSettingsTaxFormsParams `form:"tax_forms" json:"tax_forms,omitempty"`
	// Settings specific to the account's Treasury FinancialAccounts.
	Treasury *AccountUpdateSettingsTreasuryParams `form:"treasury" json:"treasury,omitempty"`
	// Settings specific to WeChat Pay payments made through a mobile web browser.
	WeChatPayMobileWebPayments *AccountUpdateSettingsWeChatPayMobileWebPaymentsParams `form:"wechat_pay_mobile_web_payments" json:"wechat_pay_mobile_web_payments,omitempty"`
}

// Details on the account's acceptance of the [Stripe Services Agreement](https://docs.stripe.com/connect/updating-accounts#tos-acceptance). This property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts. This property defaults to a `full` service agreement when empty.
type AccountUpdateTOSAcceptanceParams struct {
	// The Unix timestamp marking when the account representative accepted their service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted their service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user's service agreement type.
	ServiceAgreement *string `form:"service_agreement" json:"service_agreement,omitempty"`
	// The user agent of the browser from which the account representative accepted their service agreement.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Updates a [connected account](https://docs.stripe.com/connect/accounts) by setting the values of the parameters passed. Any parameters not provided are
// left unchanged.
//
// For accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection)
// is application, which includes Custom accounts, you can update any information on the account.
//
// For accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection)
// is stripe, which includes Standard and Express accounts, you can update all information until you create
// an [Account Link or <a href="/api/account_sessions">Account Session](https://docs.stripe.com/api/account_links) to start Connect onboarding,
// after which some properties can no longer be updated.
//
// To update your own account, use the [Dashboard](https://dashboard.stripe.com/settings/account). Refer to our
// [Connect](https://docs.stripe.com/docs/connect/updating-accounts) documentation to learn more about updating accounts.
type AccountUpdateParams struct {
	Params `form:"*"`
	// An [account token](https://docs.stripe.com/api#create_account_token), used to securely provide details to the account.
	AccountToken *string `form:"account_token" json:"account_token,omitempty"`
	// Business information about the account.
	BusinessProfile *AccountUpdateBusinessProfileParams `form:"business_profile" json:"business_profile,omitempty"`
	// The business type. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	BusinessType *string `form:"business_type" json:"business_type,omitempty"`
	// Each key of the dictionary represents a capability, and each capability
	// maps to its settings (for example, whether it has been requested or not). Each
	// capability is inactive until you have provided its specific
	// requirements and Stripe has verified them. An account might have some
	// of its requested capabilities be active and some be inactive.
	//
	// Required when [account.controller.stripe_dashboard.type](https://docs.stripe.com/api/accounts/create#create_account-controller-dashboard-type)
	// is `none`, which includes Custom accounts.
	Capabilities *AccountUpdateCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
	// Information about the company or business. This field is available for any `business_type`. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	Company *AccountUpdateCompanyParams `form:"company" json:"company,omitempty"`
	// Three-letter ISO currency code representing the default currency for the account. This must be a currency that [Stripe supports in the account's country](https://docs.stripe.com/payouts).
	DefaultCurrency *string `form:"default_currency" json:"default_currency,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *AccountUpdateDocumentsParams `form:"documents" json:"documents,omitempty"`
	// The email address of the account holder. This is only to make the account easier to identify to you. If [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts, Stripe doesn't email the account without your consent.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A card or bank account to attach to the account for receiving [payouts](https://docs.stripe.com/connect/bank-debit-card-payouts) (you won't be able to use it for top-ups). You can provide either a token, like the ones returned by [Stripe.js](https://docs.stripe.com/js), or a dictionary, as documented in the `external_account` parameter for [bank account](https://docs.stripe.com/api#account_create_bank_account) creation.
	//
	// By default, providing an external account sets it as the new default external account for its currency, and deletes the old default if one exists. To add additional external accounts without replacing the existing default for the currency, use the [bank account](https://docs.stripe.com/api#account_create_bank_account) or [card creation](https://docs.stripe.com/api#account_create_card) APIs. After you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	ExternalAccount *AccountExternalAccountParams `form:"external_account" json:"external_account,omitempty"`
	// A hash of account group type to tokens. These are account groups this account should be added to.
	Groups *AccountUpdateGroupsParams `form:"groups" json:"groups,omitempty"`
	// Information about the person represented by the account. This field is null unless `business_type` is set to `individual`. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	Individual *PersonParams `form:"individual" json:"individual,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// A hash to configure risk controls on the account. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
	RiskControls *AccountUpdateRiskControlsParams `form:"risk_controls" json:"risk_controls,omitempty"`
	// Options for customizing how the account functions within Stripe.
	Settings *AccountUpdateSettingsParams `form:"settings" json:"settings,omitempty"`
	// Details on the account's acceptance of the [Stripe Services Agreement](https://docs.stripe.com/connect/updating-accounts#tos-acceptance). This property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts. This property defaults to a `full` service agreement when empty.
	TOSAcceptance *AccountUpdateTOSAcceptanceParams `form:"tos_acceptance" json:"tos_acceptance,omitempty"`
	UnsetFields   []AccountUpdateParamsUnsetField   `form:"-" json:"-"`
}

// AccountUpdateParamsUnsetField is the list of fields that can be cleared/unset on AccountUpdateParams.
type AccountUpdateParamsUnsetField string

const (
	AccountUpdateParamsUnsetFieldExternalAccount AccountUpdateParamsUnsetField = "external_account"
	AccountUpdateParamsUnsetFieldMetadata        AccountUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountUpdateParams) AddUnsetField(field AccountUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *AccountUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *AccountUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The applicant's gross annual revenue for its preceding fiscal year.
type AccountCreateBusinessProfileAnnualRevenueParams struct {
	// A non-negative integer representing the amount in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The close-out date of the preceding fiscal year in ISO 8601 format. E.g. 2023-12-31 for the 31st of December, 2023.
	FiscalYearEnd *string `form:"fiscal_year_end" json:"fiscal_year_end"`
}

// An estimate of the monthly revenue of the business. Only accepted for accounts in Brazil and India.
type AccountCreateBusinessProfileMonthlyEstimatedRevenueParams struct {
	// A non-negative integer representing how much to charge in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// Business information about the account.
type AccountCreateBusinessProfileParams struct {
	// The applicant's gross annual revenue for its preceding fiscal year.
	AnnualRevenue *AccountCreateBusinessProfileAnnualRevenueParams `form:"annual_revenue" json:"annual_revenue,omitempty"`
	// An estimated upper bound of employees, contractors, vendors, etc. currently working for the business.
	EstimatedWorkerCount *int64 `form:"estimated_worker_count" json:"estimated_worker_count,omitempty"`
	// [The merchant category code for the account](https://docs.stripe.com/connect/setting-mcc). MCCs are used to classify businesses based on the goods or services they provide.
	MCC *string `form:"mcc" json:"mcc,omitempty"`
	// Whether the business is a minority-owned, women-owned, and/or LGBTQI+ -owned business.
	MinorityOwnedBusinessDesignation []*string `form:"minority_owned_business_designation" json:"minority_owned_business_designation,omitempty"`
	// An estimate of the monthly revenue of the business. Only accepted for accounts in Brazil and India.
	MonthlyEstimatedRevenue *AccountCreateBusinessProfileMonthlyEstimatedRevenueParams `form:"monthly_estimated_revenue" json:"monthly_estimated_revenue,omitempty"`
	// The customer-facing business name.
	Name *string `form:"name" json:"name,omitempty"`
	// Internal-only description of the product sold by, or service provided by, the business. Used by Stripe for risk and underwriting purposes.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
	// A link to the business's publicly available terms related to the Specified Commercial Transaction Act. Used by the Checkout product and for Japanese payment methods.
	SpecifiedCommercialTransactionsActURL *string `form:"specified_commercial_transactions_act_url" json:"specified_commercial_transactions_act_url,omitempty"`
	// A publicly available mailing address for sending support issues to.
	SupportAddress *AddressParams `form:"support_address" json:"support_address,omitempty"`
	// A publicly available email address for sending support issues to.
	SupportEmail *string `form:"support_email" json:"support_email,omitempty"`
	// A publicly available phone number to call with support issues.
	SupportPhone *string `form:"support_phone" json:"support_phone,omitempty"`
	// A publicly available website for handling support issues.
	SupportURL *string `form:"support_url" json:"support_url,omitempty"`
	// The business's publicly available website.
	URL         *string                                        `form:"url" json:"url,omitempty"`
	UnsetFields []AccountCreateBusinessProfileParamsUnsetField `form:"-" json:"-"`
}

// AccountCreateBusinessProfileParamsUnsetField is the list of fields that can be cleared/unset on AccountCreateBusinessProfileParams.
type AccountCreateBusinessProfileParamsUnsetField string

const (
	AccountCreateBusinessProfileParamsUnsetFieldSpecifiedCommercialTransactionsActURL AccountCreateBusinessProfileParamsUnsetField = "specified_commercial_transactions_act_url"
	AccountCreateBusinessProfileParamsUnsetFieldSupportURL                            AccountCreateBusinessProfileParamsUnsetField = "support_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountCreateBusinessProfileParams) AddUnsetField(field AccountCreateBusinessProfileParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The acss_debit_payments capability.
type AccountCreateCapabilitiesACSSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The affirm_payments capability.
type AccountCreateCapabilitiesAffirmPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The afterpay_clearpay_payments capability.
type AccountCreateCapabilitiesAfterpayClearpayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The alma_payments capability.
type AccountCreateCapabilitiesAlmaPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The amazon_pay_payments capability.
type AccountCreateCapabilitiesAmazonPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The app_distribution capability.
type AccountCreateCapabilitiesAppDistributionParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The au_becs_debit_payments capability.
type AccountCreateCapabilitiesAUBECSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The automatic_indirect_tax capability.
type AccountCreateCapabilitiesAutomaticIndirectTaxParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bacs_debit_payments capability.
type AccountCreateCapabilitiesBACSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bancontact_payments capability.
type AccountCreateCapabilitiesBancontactPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bank_transfer_payments capability.
type AccountCreateCapabilitiesBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The billie_payments capability.
type AccountCreateCapabilitiesBilliePaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The bizum_payments capability.
type AccountCreateCapabilitiesBizumPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The blik_payments capability.
type AccountCreateCapabilitiesBLIKPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The blik_recurring_payments capability.
type AccountCreateCapabilitiesBLIKRecurringPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The boleto_payments capability.
type AccountCreateCapabilitiesBoletoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The card_issuing capability.
type AccountCreateCapabilitiesCardIssuingParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Protection for connected accounts migrating from another PSP.
type AccountCreateCapabilitiesCardPaymentsProtectionsPspMigrationParams struct {
	// Passing true requests the protection.
	Requested *bool `form:"requested" json:"requested"`
}

// Protections to apply to this capability.
type AccountCreateCapabilitiesCardPaymentsProtectionsParams struct {
	// Protection for connected accounts migrating from another PSP.
	PspMigration *AccountCreateCapabilitiesCardPaymentsProtectionsPspMigrationParams `form:"psp_migration" json:"psp_migration"`
}

// The card_payments capability.
type AccountCreateCapabilitiesCardPaymentsParams struct {
	// Protections to apply to this capability.
	Protections *AccountCreateCapabilitiesCardPaymentsProtectionsParams `form:"protections" json:"protections,omitempty"`
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The cartes_bancaires_payments capability.
type AccountCreateCapabilitiesCartesBancairesPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The cashapp_payments capability.
type AccountCreateCapabilitiesCashAppPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The crypto_payments capability.
type AccountCreateCapabilitiesCryptoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The eps_payments capability.
type AccountCreateCapabilitiesEPSPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The fpx_payments capability.
type AccountCreateCapabilitiesFPXPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The gb_bank_transfer_payments capability.
type AccountCreateCapabilitiesGBBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The giropay_payments capability.
type AccountCreateCapabilitiesGiropayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The gopay_payments capability.
type AccountCreateCapabilitiesGopayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The grabpay_payments capability.
type AccountCreateCapabilitiesGrabpayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The id_bank_transfer_payments capability.
type AccountCreateCapabilitiesIDBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The id_bank_transfer_payments_bca capability.
type AccountCreateCapabilitiesIDBankTransferPaymentsBcaParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The ideal_payments capability.
type AccountCreateCapabilitiesIDEALPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The india_international_payments capability.
type AccountCreateCapabilitiesIndiaInternationalPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The jcb_payments capability.
type AccountCreateCapabilitiesJCBPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The jp_bank_transfer_payments capability.
type AccountCreateCapabilitiesJPBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The kakao_pay_payments capability.
type AccountCreateCapabilitiesKakaoPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The klarna_payments capability.
type AccountCreateCapabilitiesKlarnaPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The konbini_payments capability.
type AccountCreateCapabilitiesKonbiniPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The kr_card_payments capability.
type AccountCreateCapabilitiesKrCardPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The legacy_payments capability.
type AccountCreateCapabilitiesLegacyPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The link_payments capability.
type AccountCreateCapabilitiesLinkPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The mb_way_payments capability.
type AccountCreateCapabilitiesMbWayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The mobilepay_payments capability.
type AccountCreateCapabilitiesMobilepayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The multibanco_payments capability.
type AccountCreateCapabilitiesMultibancoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The mx_bank_transfer_payments capability.
type AccountCreateCapabilitiesMXBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The naver_pay_payments capability.
type AccountCreateCapabilitiesNaverPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The nz_bank_account_becs_debit_payments capability.
type AccountCreateCapabilitiesNzBankAccountBECSDebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The oxxo_payments capability.
type AccountCreateCapabilitiesOXXOPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The p24_payments capability.
type AccountCreateCapabilitiesP24PaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The pay_by_bank_payments capability.
type AccountCreateCapabilitiesPayByBankPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The payco_payments capability.
type AccountCreateCapabilitiesPaycoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The paynow_payments capability.
type AccountCreateCapabilitiesPayNowPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The paypal_payments capability.
type AccountCreateCapabilitiesPaypalPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The paypay_payments capability.
type AccountCreateCapabilitiesPaypayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The payto_payments capability.
type AccountCreateCapabilitiesPaytoPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The pix_payments capability.
type AccountCreateCapabilitiesPixPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The promptpay_payments capability.
type AccountCreateCapabilitiesPromptPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The qris_payments capability.
type AccountCreateCapabilitiesQrisPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The rechnung_payments capability.
type AccountCreateCapabilitiesRechnungPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The revolut_pay_payments capability.
type AccountCreateCapabilitiesRevolutPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The samsung_pay_payments capability.
type AccountCreateCapabilitiesSamsungPayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The satispay_payments capability.
type AccountCreateCapabilitiesSatispayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The scalapay_payments capability.
type AccountCreateCapabilitiesScalapayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sepa_bank_transfer_payments capability.
type AccountCreateCapabilitiesSEPABankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sepa_debit_payments capability.
type AccountCreateCapabilitiesSEPADebitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sequra_payments capability.
type AccountCreateCapabilitiesSequraPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The shopeepay_payments capability.
type AccountCreateCapabilitiesShopeepayPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sofort_payments capability.
type AccountCreateCapabilitiesSofortPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The stripe_balance_payments capability.
type AccountCreateCapabilitiesStripeBalancePaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The sunbit_payments capability.
type AccountCreateCapabilitiesSunbitPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The swish_payments capability.
type AccountCreateCapabilitiesSwishPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The tax_reporting_us_1099_k capability.
type AccountCreateCapabilitiesTaxReportingUS1099KParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The tax_reporting_us_1099_misc capability.
type AccountCreateCapabilitiesTaxReportingUS1099MISCParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The transfers capability.
type AccountCreateCapabilitiesTransfersParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury capability.
type AccountCreateCapabilitiesTreasuryParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury_evolve capability.
type AccountCreateCapabilitiesTreasuryEvolveParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury_fifth_third capability.
type AccountCreateCapabilitiesTreasuryFifthThirdParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The treasury_goldman_sachs capability.
type AccountCreateCapabilitiesTreasuryGoldmanSachsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The twint_payments capability.
type AccountCreateCapabilitiesTWINTPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The upi_payments capability.
type AccountCreateCapabilitiesUpiPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The us_bank_account_ach_payments capability.
type AccountCreateCapabilitiesUSBankAccountACHPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The us_bank_transfer_payments capability.
type AccountCreateCapabilitiesUSBankTransferPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The vipps_payments capability.
type AccountCreateCapabilitiesVippsPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The wero_payments capability.
type AccountCreateCapabilitiesWeroPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// The zip_payments capability.
type AccountCreateCapabilitiesZipPaymentsParams struct {
	// Passing true requests the capability for the account, if it is not already requested. A requested capability may not immediately become active. Any requirements to activate the capability are returned in the `requirements` arrays.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Each key of the dictionary represents a capability, and each capability
// maps to its settings (for example, whether it has been requested or not). Each
// capability is inactive until you have provided its specific
// requirements and Stripe has verified them. An account might have some
// of its requested capabilities be active and some be inactive.
//
// Required when [account.controller.stripe_dashboard.type](https://docs.stripe.com/api/accounts/create#create_account-controller-dashboard-type)
// is `none`, which includes Custom accounts.
type AccountCreateCapabilitiesParams struct {
	// The acss_debit_payments capability.
	ACSSDebitPayments *AccountCreateCapabilitiesACSSDebitPaymentsParams `form:"acss_debit_payments" json:"acss_debit_payments,omitempty"`
	// The affirm_payments capability.
	AffirmPayments *AccountCreateCapabilitiesAffirmPaymentsParams `form:"affirm_payments" json:"affirm_payments,omitempty"`
	// The afterpay_clearpay_payments capability.
	AfterpayClearpayPayments *AccountCreateCapabilitiesAfterpayClearpayPaymentsParams `form:"afterpay_clearpay_payments" json:"afterpay_clearpay_payments,omitempty"`
	// The alma_payments capability.
	AlmaPayments *AccountCreateCapabilitiesAlmaPaymentsParams `form:"alma_payments" json:"alma_payments,omitempty"`
	// The amazon_pay_payments capability.
	AmazonPayPayments *AccountCreateCapabilitiesAmazonPayPaymentsParams `form:"amazon_pay_payments" json:"amazon_pay_payments,omitempty"`
	// The app_distribution capability.
	AppDistribution *AccountCreateCapabilitiesAppDistributionParams `form:"app_distribution" json:"app_distribution,omitempty"`
	// The au_becs_debit_payments capability.
	AUBECSDebitPayments *AccountCreateCapabilitiesAUBECSDebitPaymentsParams `form:"au_becs_debit_payments" json:"au_becs_debit_payments,omitempty"`
	// The automatic_indirect_tax capability.
	AutomaticIndirectTax *AccountCreateCapabilitiesAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
	// The bacs_debit_payments capability.
	BACSDebitPayments *AccountCreateCapabilitiesBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// The bancontact_payments capability.
	BancontactPayments *AccountCreateCapabilitiesBancontactPaymentsParams `form:"bancontact_payments" json:"bancontact_payments,omitempty"`
	// The bank_transfer_payments capability.
	BankTransferPayments *AccountCreateCapabilitiesBankTransferPaymentsParams `form:"bank_transfer_payments" json:"bank_transfer_payments,omitempty"`
	// The billie_payments capability.
	BilliePayments *AccountCreateCapabilitiesBilliePaymentsParams `form:"billie_payments" json:"billie_payments,omitempty"`
	// The bizum_payments capability.
	BizumPayments *AccountCreateCapabilitiesBizumPaymentsParams `form:"bizum_payments" json:"bizum_payments,omitempty"`
	// The blik_payments capability.
	BLIKPayments *AccountCreateCapabilitiesBLIKPaymentsParams `form:"blik_payments" json:"blik_payments,omitempty"`
	// The blik_recurring_payments capability.
	BLIKRecurringPayments *AccountCreateCapabilitiesBLIKRecurringPaymentsParams `form:"blik_recurring_payments" json:"blik_recurring_payments,omitempty"`
	// The boleto_payments capability.
	BoletoPayments *AccountCreateCapabilitiesBoletoPaymentsParams `form:"boleto_payments" json:"boleto_payments,omitempty"`
	// The card_issuing capability.
	CardIssuing *AccountCreateCapabilitiesCardIssuingParams `form:"card_issuing" json:"card_issuing,omitempty"`
	// The card_payments capability.
	CardPayments *AccountCreateCapabilitiesCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// The cartes_bancaires_payments capability.
	CartesBancairesPayments *AccountCreateCapabilitiesCartesBancairesPaymentsParams `form:"cartes_bancaires_payments" json:"cartes_bancaires_payments,omitempty"`
	// The cashapp_payments capability.
	CashAppPayments *AccountCreateCapabilitiesCashAppPaymentsParams `form:"cashapp_payments" json:"cashapp_payments,omitempty"`
	// The crypto_payments capability.
	CryptoPayments *AccountCreateCapabilitiesCryptoPaymentsParams `form:"crypto_payments" json:"crypto_payments,omitempty"`
	// The eps_payments capability.
	EPSPayments *AccountCreateCapabilitiesEPSPaymentsParams `form:"eps_payments" json:"eps_payments,omitempty"`
	// The fpx_payments capability.
	FPXPayments *AccountCreateCapabilitiesFPXPaymentsParams `form:"fpx_payments" json:"fpx_payments,omitempty"`
	// The gb_bank_transfer_payments capability.
	GBBankTransferPayments *AccountCreateCapabilitiesGBBankTransferPaymentsParams `form:"gb_bank_transfer_payments" json:"gb_bank_transfer_payments,omitempty"`
	// The giropay_payments capability.
	GiropayPayments *AccountCreateCapabilitiesGiropayPaymentsParams `form:"giropay_payments" json:"giropay_payments,omitempty"`
	// The gopay_payments capability.
	GopayPayments *AccountCreateCapabilitiesGopayPaymentsParams `form:"gopay_payments" json:"gopay_payments,omitempty"`
	// The grabpay_payments capability.
	GrabpayPayments *AccountCreateCapabilitiesGrabpayPaymentsParams `form:"grabpay_payments" json:"grabpay_payments,omitempty"`
	// The id_bank_transfer_payments capability.
	IDBankTransferPayments *AccountCreateCapabilitiesIDBankTransferPaymentsParams `form:"id_bank_transfer_payments" json:"id_bank_transfer_payments,omitempty"`
	// The id_bank_transfer_payments_bca capability.
	IDBankTransferPaymentsBca *AccountCreateCapabilitiesIDBankTransferPaymentsBcaParams `form:"id_bank_transfer_payments_bca" json:"id_bank_transfer_payments_bca,omitempty"`
	// The ideal_payments capability.
	IDEALPayments *AccountCreateCapabilitiesIDEALPaymentsParams `form:"ideal_payments" json:"ideal_payments,omitempty"`
	// The india_international_payments capability.
	IndiaInternationalPayments *AccountCreateCapabilitiesIndiaInternationalPaymentsParams `form:"india_international_payments" json:"india_international_payments,omitempty"`
	// The jcb_payments capability.
	JCBPayments *AccountCreateCapabilitiesJCBPaymentsParams `form:"jcb_payments" json:"jcb_payments,omitempty"`
	// The jp_bank_transfer_payments capability.
	JPBankTransferPayments *AccountCreateCapabilitiesJPBankTransferPaymentsParams `form:"jp_bank_transfer_payments" json:"jp_bank_transfer_payments,omitempty"`
	// The kakao_pay_payments capability.
	KakaoPayPayments *AccountCreateCapabilitiesKakaoPayPaymentsParams `form:"kakao_pay_payments" json:"kakao_pay_payments,omitempty"`
	// The klarna_payments capability.
	KlarnaPayments *AccountCreateCapabilitiesKlarnaPaymentsParams `form:"klarna_payments" json:"klarna_payments,omitempty"`
	// The konbini_payments capability.
	KonbiniPayments *AccountCreateCapabilitiesKonbiniPaymentsParams `form:"konbini_payments" json:"konbini_payments,omitempty"`
	// The kr_card_payments capability.
	KrCardPayments *AccountCreateCapabilitiesKrCardPaymentsParams `form:"kr_card_payments" json:"kr_card_payments,omitempty"`
	// The legacy_payments capability.
	LegacyPayments *AccountCreateCapabilitiesLegacyPaymentsParams `form:"legacy_payments" json:"legacy_payments,omitempty"`
	// The link_payments capability.
	LinkPayments *AccountCreateCapabilitiesLinkPaymentsParams `form:"link_payments" json:"link_payments,omitempty"`
	// The mb_way_payments capability.
	MbWayPayments *AccountCreateCapabilitiesMbWayPaymentsParams `form:"mb_way_payments" json:"mb_way_payments,omitempty"`
	// The mobilepay_payments capability.
	MobilepayPayments *AccountCreateCapabilitiesMobilepayPaymentsParams `form:"mobilepay_payments" json:"mobilepay_payments,omitempty"`
	// The multibanco_payments capability.
	MultibancoPayments *AccountCreateCapabilitiesMultibancoPaymentsParams `form:"multibanco_payments" json:"multibanco_payments,omitempty"`
	// The mx_bank_transfer_payments capability.
	MXBankTransferPayments *AccountCreateCapabilitiesMXBankTransferPaymentsParams `form:"mx_bank_transfer_payments" json:"mx_bank_transfer_payments,omitempty"`
	// The naver_pay_payments capability.
	NaverPayPayments *AccountCreateCapabilitiesNaverPayPaymentsParams `form:"naver_pay_payments" json:"naver_pay_payments,omitempty"`
	// The nz_bank_account_becs_debit_payments capability.
	NzBankAccountBECSDebitPayments *AccountCreateCapabilitiesNzBankAccountBECSDebitPaymentsParams `form:"nz_bank_account_becs_debit_payments" json:"nz_bank_account_becs_debit_payments,omitempty"`
	// The oxxo_payments capability.
	OXXOPayments *AccountCreateCapabilitiesOXXOPaymentsParams `form:"oxxo_payments" json:"oxxo_payments,omitempty"`
	// The p24_payments capability.
	P24Payments *AccountCreateCapabilitiesP24PaymentsParams `form:"p24_payments" json:"p24_payments,omitempty"`
	// The pay_by_bank_payments capability.
	PayByBankPayments *AccountCreateCapabilitiesPayByBankPaymentsParams `form:"pay_by_bank_payments" json:"pay_by_bank_payments,omitempty"`
	// The payco_payments capability.
	PaycoPayments *AccountCreateCapabilitiesPaycoPaymentsParams `form:"payco_payments" json:"payco_payments,omitempty"`
	// The paynow_payments capability.
	PayNowPayments *AccountCreateCapabilitiesPayNowPaymentsParams `form:"paynow_payments" json:"paynow_payments,omitempty"`
	// The paypal_payments capability.
	PaypalPayments *AccountCreateCapabilitiesPaypalPaymentsParams `form:"paypal_payments" json:"paypal_payments,omitempty"`
	// The paypay_payments capability.
	PaypayPayments *AccountCreateCapabilitiesPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// The payto_payments capability.
	PaytoPayments *AccountCreateCapabilitiesPaytoPaymentsParams `form:"payto_payments" json:"payto_payments,omitempty"`
	// The pix_payments capability.
	PixPayments *AccountCreateCapabilitiesPixPaymentsParams `form:"pix_payments" json:"pix_payments,omitempty"`
	// The promptpay_payments capability.
	PromptPayPayments *AccountCreateCapabilitiesPromptPayPaymentsParams `form:"promptpay_payments" json:"promptpay_payments,omitempty"`
	// The qris_payments capability.
	QrisPayments *AccountCreateCapabilitiesQrisPaymentsParams `form:"qris_payments" json:"qris_payments,omitempty"`
	// The rechnung_payments capability.
	RechnungPayments *AccountCreateCapabilitiesRechnungPaymentsParams `form:"rechnung_payments" json:"rechnung_payments,omitempty"`
	// The revolut_pay_payments capability.
	RevolutPayPayments *AccountCreateCapabilitiesRevolutPayPaymentsParams `form:"revolut_pay_payments" json:"revolut_pay_payments,omitempty"`
	// The samsung_pay_payments capability.
	SamsungPayPayments *AccountCreateCapabilitiesSamsungPayPaymentsParams `form:"samsung_pay_payments" json:"samsung_pay_payments,omitempty"`
	// The satispay_payments capability.
	SatispayPayments *AccountCreateCapabilitiesSatispayPaymentsParams `form:"satispay_payments" json:"satispay_payments,omitempty"`
	// The scalapay_payments capability.
	ScalapayPayments *AccountCreateCapabilitiesScalapayPaymentsParams `form:"scalapay_payments" json:"scalapay_payments,omitempty"`
	// The sepa_bank_transfer_payments capability.
	SEPABankTransferPayments *AccountCreateCapabilitiesSEPABankTransferPaymentsParams `form:"sepa_bank_transfer_payments" json:"sepa_bank_transfer_payments,omitempty"`
	// The sepa_debit_payments capability.
	SEPADebitPayments *AccountCreateCapabilitiesSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// The sequra_payments capability.
	SequraPayments *AccountCreateCapabilitiesSequraPaymentsParams `form:"sequra_payments" json:"sequra_payments,omitempty"`
	// The shopeepay_payments capability.
	ShopeepayPayments *AccountCreateCapabilitiesShopeepayPaymentsParams `form:"shopeepay_payments" json:"shopeepay_payments,omitempty"`
	// The sofort_payments capability.
	SofortPayments *AccountCreateCapabilitiesSofortPaymentsParams `form:"sofort_payments" json:"sofort_payments,omitempty"`
	// The stripe_balance_payments capability.
	StripeBalancePayments *AccountCreateCapabilitiesStripeBalancePaymentsParams `form:"stripe_balance_payments" json:"stripe_balance_payments,omitempty"`
	// The sunbit_payments capability.
	SunbitPayments *AccountCreateCapabilitiesSunbitPaymentsParams `form:"sunbit_payments" json:"sunbit_payments,omitempty"`
	// The swish_payments capability.
	SwishPayments *AccountCreateCapabilitiesSwishPaymentsParams `form:"swish_payments" json:"swish_payments,omitempty"`
	// The tax_reporting_us_1099_k capability.
	TaxReportingUS1099K *AccountCreateCapabilitiesTaxReportingUS1099KParams `form:"tax_reporting_us_1099_k" json:"tax_reporting_us_1099_k,omitempty"`
	// The tax_reporting_us_1099_misc capability.
	TaxReportingUS1099MISC *AccountCreateCapabilitiesTaxReportingUS1099MISCParams `form:"tax_reporting_us_1099_misc" json:"tax_reporting_us_1099_misc,omitempty"`
	// The transfers capability.
	Transfers *AccountCreateCapabilitiesTransfersParams `form:"transfers" json:"transfers,omitempty"`
	// The treasury capability.
	Treasury *AccountCreateCapabilitiesTreasuryParams `form:"treasury" json:"treasury,omitempty"`
	// The treasury_evolve capability.
	TreasuryEvolve *AccountCreateCapabilitiesTreasuryEvolveParams `form:"treasury_evolve" json:"treasury_evolve,omitempty"`
	// The treasury_fifth_third capability.
	TreasuryFifthThird *AccountCreateCapabilitiesTreasuryFifthThirdParams `form:"treasury_fifth_third" json:"treasury_fifth_third,omitempty"`
	// The treasury_goldman_sachs capability.
	TreasuryGoldmanSachs *AccountCreateCapabilitiesTreasuryGoldmanSachsParams `form:"treasury_goldman_sachs" json:"treasury_goldman_sachs,omitempty"`
	// The twint_payments capability.
	TWINTPayments *AccountCreateCapabilitiesTWINTPaymentsParams `form:"twint_payments" json:"twint_payments,omitempty"`
	// The upi_payments capability.
	UpiPayments *AccountCreateCapabilitiesUpiPaymentsParams `form:"upi_payments" json:"upi_payments,omitempty"`
	// The us_bank_account_ach_payments capability.
	USBankAccountACHPayments *AccountCreateCapabilitiesUSBankAccountACHPaymentsParams `form:"us_bank_account_ach_payments" json:"us_bank_account_ach_payments,omitempty"`
	// The us_bank_transfer_payments capability.
	USBankTransferPayments *AccountCreateCapabilitiesUSBankTransferPaymentsParams `form:"us_bank_transfer_payments" json:"us_bank_transfer_payments,omitempty"`
	// The vipps_payments capability.
	VippsPayments *AccountCreateCapabilitiesVippsPaymentsParams `form:"vipps_payments" json:"vipps_payments,omitempty"`
	// The wero_payments capability.
	WeroPayments *AccountCreateCapabilitiesWeroPaymentsParams `form:"wero_payments" json:"wero_payments,omitempty"`
	// The zip_payments capability.
	ZipPayments *AccountCreateCapabilitiesZipPaymentsParams `form:"zip_payments" json:"zip_payments,omitempty"`
}

// The Kana variation of the company's primary address (Japan only).
type AccountCreateCompanyAddressKanaParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// The Kanji variation of the company's primary address (Japan only).
type AccountCreateCompanyAddressKanjiParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// This hash is used to attest that the directors information provided to Stripe is both current and correct.
type AccountCreateCompanyDirectorshipDeclarationParams struct {
	// The Unix timestamp marking when the directorship declaration attestation was made.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the directorship declaration attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the directorship declaration attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
type AccountCreateCompanyOwnershipDeclarationParams struct {
	// The Unix timestamp marking when the beneficial owner attestation was made.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the beneficial owner attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the beneficial owner attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// When the business was incorporated or registered.
type AccountCreateCompanyRegistrationDateParams struct {
	// The day of registration, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of registration, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of registration.
	Year *int64 `form:"year" json:"year"`
}

// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
type AccountCreateCompanyRepresentativeDeclarationParams struct {
	// The Unix timestamp marking when the representative declaration attestation was made.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the representative declaration attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the representative declaration attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// A document verifying the business.
type AccountCreateCompanyVerificationDocumentParams struct {
	// The back of a document returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `additional_verification`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// The front of a document returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `additional_verification`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// Information on the verification state of the company.
type AccountCreateCompanyVerificationParams struct {
	// A document verifying the business.
	Document *AccountCreateCompanyVerificationDocumentParams `form:"document" json:"document,omitempty"`
}

// Information about the company or business. This field is available for any `business_type`. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
type AccountCreateCompanyParams struct {
	// The company's primary address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The Kana variation of the company's primary address (Japan only).
	AddressKana *AccountCreateCompanyAddressKanaParams `form:"address_kana" json:"address_kana,omitempty"`
	// The Kanji variation of the company's primary address (Japan only).
	AddressKanji *AccountCreateCompanyAddressKanjiParams `form:"address_kanji" json:"address_kanji,omitempty"`
	// The location where the business is administered.
	AdministrativeAddress *AddressParams `form:"administrative_address" json:"administrative_address,omitempty"`
	// This hash is used to attest that the directors information provided to Stripe is both current and correct.
	DirectorshipDeclaration *AccountCreateCompanyDirectorshipDeclarationParams `form:"directorship_declaration" json:"directorship_declaration,omitempty"`
	// Whether the company's directors have been provided. Set this Boolean to `true` after creating all the company's directors with [the Persons API](https://docs.stripe.com/api/persons) for accounts with a `relationship.director` requirement. This value is not automatically set to `true` after creating directors, so it needs to be updated to indicate all directors have been provided.
	DirectorsProvided *bool `form:"directors_provided" json:"directors_provided,omitempty"`
	// Whether the company's executives have been provided. Set this Boolean to `true` after creating all the company's executives with [the Persons API](https://docs.stripe.com/api/persons) for accounts with a `relationship.executive` requirement.
	ExecutivesProvided *bool `form:"executives_provided" json:"executives_provided,omitempty"`
	// The export license ID number of the company, also referred as Import Export Code (India only).
	ExportLicenseID *string `form:"export_license_id" json:"export_license_id,omitempty"`
	// The purpose code to use for export transactions (India only).
	ExportPurposeCode *string `form:"export_purpose_code" json:"export_purpose_code,omitempty"`
	// The company's legal name.
	Name *string `form:"name" json:"name,omitempty"`
	// The Kana variation of the company's legal name (Japan only).
	NameKana *string `form:"name_kana" json:"name_kana,omitempty"`
	// The Kanji variation of the company's legal name (Japan only).
	NameKanji *string `form:"name_kanji" json:"name_kanji,omitempty"`
	// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
	OwnershipDeclaration               *AccountCreateCompanyOwnershipDeclarationParams `form:"ownership_declaration" json:"ownership_declaration,omitempty"`
	OwnershipDeclarationShownAndSigned *bool                                           `form:"ownership_declaration_shown_and_signed" json:"ownership_declaration_shown_and_signed,omitempty"`
	// This value is used to determine if a business is exempt from providing ultimate beneficial owners. See [this support article](https://support.stripe.com/questions/exemption-from-providing-ownership-details) and [changelog](https://docs.stripe.com/changelog/acacia/2025-01-27/ownership-exemption-reason-accounts-api) for more details.
	OwnershipExemptionReason *string `form:"ownership_exemption_reason" json:"ownership_exemption_reason,omitempty"`
	// Whether the company's owners have been provided. Set this Boolean to `true` after creating all the company's owners with [the Persons API](https://docs.stripe.com/api/persons) for accounts with a `relationship.owner` requirement.
	OwnersProvided *bool `form:"owners_provided" json:"owners_provided,omitempty"`
	// The company's phone number (used for verification).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// A location where the business has a meaningful physical operating presence.
	PhysicalAddress *AddressParams `form:"physical_address" json:"physical_address,omitempty"`
	// The primary location where the business conducts operations.
	PrincipalPlaceOfBusiness *AddressParams `form:"principal_place_of_business" json:"principal_place_of_business,omitempty"`
	// When the business was incorporated or registered.
	RegistrationDate *AccountCreateCompanyRegistrationDateParams `form:"registration_date" json:"registration_date,omitempty"`
	// The identification number given to a company when it is registered or incorporated, if distinct from the identification number used for filing taxes. (Examples are the CIN for companies and LLP IN for partnerships in India, and the Company Registration Number in Hong Kong).
	RegistrationNumber *string `form:"registration_number" json:"registration_number,omitempty"`
	// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
	RepresentativeDeclaration *AccountCreateCompanyRepresentativeDeclarationParams `form:"representative_declaration" json:"representative_declaration,omitempty"`
	// The category identifying the legal structure of the company or legal entity. See [Business structure](https://docs.stripe.com/connect/identity-verification#business-structure) for more details. Pass an empty string to unset this value.
	Structure *string `form:"structure" json:"structure,omitempty"`
	// The business ID number of the company, as appropriate for the company's country. (Examples are an Employer ID Number in the U.S., a Business Number in Canada, or a Company Number in the UK.)
	//
	// Changing this value requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	TaxID *string `form:"tax_id" json:"tax_id,omitempty"`
	// The jurisdiction in which the `tax_id` is registered (Germany-based companies only).
	TaxIDRegistrar *string `form:"tax_id_registrar" json:"tax_id_registrar,omitempty"`
	// The VAT number of the company.
	VATID *string `form:"vat_id" json:"vat_id,omitempty"`
	// Information on the verification state of the company.
	Verification *AccountCreateCompanyVerificationParams `form:"verification" json:"verification,omitempty"`
	UnsetFields  []AccountCreateCompanyParamsUnsetField  `form:"-" json:"-"`
}

// AccountCreateCompanyParamsUnsetField is the list of fields that can be cleared/unset on AccountCreateCompanyParams.
type AccountCreateCompanyParamsUnsetField string

const (
	AccountCreateCompanyParamsUnsetFieldOwnershipExemptionReason AccountCreateCompanyParamsUnsetField = "ownership_exemption_reason"
	AccountCreateCompanyParamsUnsetFieldRegistrationDate         AccountCreateCompanyParamsUnsetField = "registration_date"
	AccountCreateCompanyParamsUnsetFieldStructure                AccountCreateCompanyParamsUnsetField = "structure"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountCreateCompanyParams) AddUnsetField(field AccountCreateCompanyParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// A hash of configuration describing the Connect application that controls the account.
type AccountCreateControllerApplicationParams struct {
	// Whether the controller is liable for losses on this account. For details, see [Understanding Connect Account Balances](https://docs.stripe.com/connect/account-balances).
	LossLiable *bool `form:"loss_liable" json:"loss_liable"`
	// Whether the controller owns onboarding for this account.
	OnboardingOwner *bool `form:"onboarding_owner" json:"onboarding_owner,omitempty"`
	// Whether the controller has pricing controls for this account.
	PricingControls *bool `form:"pricing_controls" json:"pricing_controls,omitempty"`
}

// Properties of the account's dashboard.
type AccountCreateControllerDashboardParams struct {
	// Whether this account should have access to the full Stripe Dashboard (`full`), to the Express Dashboard (`express`), or to no Stripe-hosted dashboard (`none`). Defaults to `full`.
	Type *string `form:"type" json:"type,omitempty"`
}

// A hash of configuration for who pays Stripe fees for product usage on this account.
type AccountCreateControllerFeesParams struct {
	// Controls who pays Stripe fees for direct charges and other pricing-control-eligible Stripe products. Setting `controller.losses.payments=application` requires `controller.fees.payer=application`. For destination charges and separate charges and transfers, Stripe bills the platform regardless of this setting. Defaults to `account`. Learn more about [fee behavior on connected accounts](https://docs.stripe.com/connect/direct-charges-fee-payer-behavior), including application fees and pricing considerations.
	Payer *string `form:"payer" json:"payer,omitempty"`
}

// A hash of configuration for products that have negative balance liability, and whether Stripe or a Connect application is responsible for them.
type AccountCreateControllerLossesParams struct {
	// Controls who is responsible for payment-related negative balances on this account. The platform remains liable for negative balances on its own account. To use Stripe negative balance liability, your integration must meet [Managed Risk requirements](https://docs.stripe.com/connect/risk-management/managed-risk). Defaults to `stripe`.
	Payments *string `form:"payments" json:"payments,omitempty"`
}

// A hash of configuration for Stripe-hosted dashboards.
type AccountCreateControllerStripeDashboardParams struct {
	// Whether this account should have access to the full Stripe Dashboard (`full`), to the Express Dashboard (`express`), or to no Stripe-hosted dashboard (`none`). Defaults to `full`.
	Type *string `form:"type" json:"type,omitempty"`
}

// Configures the account's Dashboard access, loss liability, requirements collection, and Stripe fee responsibility.
type AccountCreateControllerParams struct {
	// A hash of configuration describing the Connect application that controls the account.
	Application *AccountCreateControllerApplicationParams `form:"application" json:"application,omitempty"`
	// Properties of the account's dashboard.
	Dashboard *AccountCreateControllerDashboardParams `form:"dashboard" json:"dashboard,omitempty"`
	// A hash of configuration for who pays Stripe fees for product usage on this account.
	Fees *AccountCreateControllerFeesParams `form:"fees" json:"fees,omitempty"`
	// A hash of configuration for products that have negative balance liability, and whether Stripe or a Connect application is responsible for them.
	Losses *AccountCreateControllerLossesParams `form:"losses" json:"losses,omitempty"`
	// Who collects updated information when the account's requirements are due or change. Defaults to `stripe`. Setting this to `application` can require you to acknowledge responsibility for collecting requirements in your [Platform profile](https://dashboard.stripe.com/settings/connect/platform-profile) before you create the account.
	RequirementCollection *string `form:"requirement_collection" json:"requirement_collection,omitempty"`
	// A hash of configuration for Stripe-hosted dashboards.
	StripeDashboard *AccountCreateControllerStripeDashboardParams `form:"stripe_dashboard" json:"stripe_dashboard,omitempty"`
}

// One or more documents that support the [Bank account ownership verification](https://support.stripe.com/questions/bank-account-ownership-verification) requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
type AccountCreateDocumentsBankAccountOwnershipVerificationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of a company's license to operate.
type AccountCreateDocumentsCompanyLicenseParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents showing the company's governing document (for example, a memorandum of association, constitution, or articles of association).
type AccountCreateDocumentsCompanyMemorandumOfAssociationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// (Certain countries only) One or more documents showing the ministerial decree legalizing the company's establishment.
type AccountCreateDocumentsCompanyMinisterialDecreeParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
type AccountCreateDocumentsCompanyRegistrationVerificationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of a company's tax ID.
type AccountCreateDocumentsCompanyTaxIDVerificationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of address.
type AccountCreateDocumentsProofOfAddressParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents that demonstrate proof of business presence.
type AccountCreateDocumentsProofOfBusinessPresenceParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// Information regarding the person signing the document if applicable.
type AccountCreateDocumentsProofOfRegistrationSignerParams struct {
	// The token of the person signing the document, if applicable.
	Person *string `form:"person" json:"person,omitempty"`
}

// One or more documents showing the company's proof of registration with the national business registry.
type AccountCreateDocumentsProofOfRegistrationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
	// Information regarding the person signing the document if applicable.
	Signer *AccountCreateDocumentsProofOfRegistrationSignerParams `form:"signer" json:"signer,omitempty"`
}

// Information regarding the person signing the document if applicable.
type AccountCreateDocumentsProofOfUltimateBeneficialOwnershipSignerParams struct {
	// The token of the person signing the document, if applicable.
	Person *string `form:"person" json:"person,omitempty"`
}

// One or more documents that demonstrate proof of ultimate beneficial ownership.
type AccountCreateDocumentsProofOfUltimateBeneficialOwnershipParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
	// Information regarding the person signing the document if applicable.
	Signer *AccountCreateDocumentsProofOfUltimateBeneficialOwnershipSignerParams `form:"signer" json:"signer,omitempty"`
}

// Documents that may be submitted to satisfy various informational requests.
type AccountCreateDocumentsParams struct {
	// One or more documents that support the [Bank account ownership verification](https://support.stripe.com/questions/bank-account-ownership-verification) requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
	BankAccountOwnershipVerification *AccountCreateDocumentsBankAccountOwnershipVerificationParams `form:"bank_account_ownership_verification" json:"bank_account_ownership_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's license to operate.
	CompanyLicense *AccountCreateDocumentsCompanyLicenseParams `form:"company_license" json:"company_license,omitempty"`
	// One or more documents showing the company's governing document (for example, a memorandum of association, constitution, or articles of association).
	CompanyMemorandumOfAssociation *AccountCreateDocumentsCompanyMemorandumOfAssociationParams `form:"company_memorandum_of_association" json:"company_memorandum_of_association,omitempty"`
	// (Certain countries only) One or more documents showing the ministerial decree legalizing the company's establishment.
	CompanyMinisterialDecree *AccountCreateDocumentsCompanyMinisterialDecreeParams `form:"company_ministerial_decree" json:"company_ministerial_decree,omitempty"`
	// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
	CompanyRegistrationVerification *AccountCreateDocumentsCompanyRegistrationVerificationParams `form:"company_registration_verification" json:"company_registration_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's tax ID.
	CompanyTaxIDVerification *AccountCreateDocumentsCompanyTaxIDVerificationParams `form:"company_tax_id_verification" json:"company_tax_id_verification,omitempty"`
	// One or more documents that demonstrate proof of address.
	ProofOfAddress *AccountCreateDocumentsProofOfAddressParams `form:"proof_of_address" json:"proof_of_address,omitempty"`
	// One or more documents that demonstrate proof of business presence.
	ProofOfBusinessPresence *AccountCreateDocumentsProofOfBusinessPresenceParams `form:"proof_of_business_presence" json:"proof_of_business_presence,omitempty"`
	// One or more documents showing the company's proof of registration with the national business registry.
	ProofOfRegistration *AccountCreateDocumentsProofOfRegistrationParams `form:"proof_of_registration" json:"proof_of_registration,omitempty"`
	// One or more documents that demonstrate proof of ultimate beneficial ownership.
	ProofOfUltimateBeneficialOwnership *AccountCreateDocumentsProofOfUltimateBeneficialOwnershipParams `form:"proof_of_ultimate_beneficial_ownership" json:"proof_of_ultimate_beneficial_ownership,omitempty"`
}

// A card or bank account to attach to the account for receiving [payouts](https://docs.stripe.com/connect/bank-debit-card-payouts) (you won't be able to use it for top-ups). You can provide either a token, like the ones returned by [Stripe.js](https://docs.stripe.com/js), or a dictionary, as documented in the `external_account` parameter for [bank account](https://docs.stripe.com/api#account_create_bank_account) creation.
//
// By default, providing an external account sets it as the new default external account for its currency, and deletes the old default if one exists. To add additional external accounts without replacing the existing default for the currency, use the [bank account](https://docs.stripe.com/api#account_create_bank_account) or [card creation](https://docs.stripe.com/api#account_create_card) APIs. After you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
type AccountCreateExternalAccountParams struct {
	// The name of the person or business that owns the bank account.This field is required when attaching the bank account to a `Customer` object.
	AccountHolderName *string `form:"account_holder_name" json:"account_holder_name,omitempty"`
	// The type of entity that holds the account. It can be `company` or `individual`. This field is required when attaching the bank account to a `Customer` object.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// The account number for the bank account, in string form. Must be a checking account.
	AccountNumber  *string `form:"account_number" json:"account_number,omitempty"`
	AddressCity    *string `form:"address_city" json:"address_city,omitempty"`
	AddressCountry *string `form:"address_country" json:"address_country,omitempty"`
	AddressLine1   *string `form:"address_line1" json:"address_line1,omitempty"`
	AddressLine2   *string `form:"address_line2" json:"address_line2,omitempty"`
	AddressState   *string `form:"address_state" json:"address_state,omitempty"`
	AddressZip     *string `form:"address_zip" json:"address_zip,omitempty"`
	// The country in which the bank account is located.
	Country *string `form:"country" json:"country,omitempty"`
	// The currency the bank account is in. This must be a country/currency pairing that [Stripe supports.](docs/payouts)
	Currency           *string `form:"currency" json:"currency,omitempty"`
	CVC                *string `form:"cvc" json:"cvc,omitempty"`
	DefaultForCurrency *bool   `form:"default_for_currency" json:"default_for_currency,omitempty"`
	ExpMonth           *int64  `form:"exp_month" json:"exp_month,omitempty"`
	ExpYear            *int64  `form:"exp_year" json:"exp_year,omitempty"`
	// Set of [key-value pairs](https://stripe.com/docs/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	Name     *string           `form:"name" json:"name,omitempty"`
	Number   *string           `form:"number" json:"number,omitempty"`
	Object   *string           `form:"object" json:"object"`
	// The routing number, sort code, or other country-appropriate institution number for the bank account. For US bank accounts, this is required and should be the ACH routing number, not the wire routing number. If you are providing an IBAN for `account_number`, this field is not required.
	RoutingNumber *string `form:"routing_number" json:"routing_number,omitempty"`
	Token         *string `form:"token" json:"token,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *AccountCreateExternalAccountParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A hash of account group type to tokens. These are account groups this account should be added to.
type AccountCreateGroupsParams struct {
	// The group the account is in to determine their payments pricing, and null if the account is on customized pricing. [See the Platform pricing tool documentation](https://docs.stripe.com/connect/platform-pricing-tools) for details.
	PaymentsPricing *string                               `form:"payments_pricing" json:"payments_pricing,omitempty"`
	UnsetFields     []AccountCreateGroupsParamsUnsetField `form:"-" json:"-"`
}

// AccountCreateGroupsParamsUnsetField is the list of fields that can be cleared/unset on AccountCreateGroupsParams.
type AccountCreateGroupsParamsUnsetField string

const (
	AccountCreateGroupsParamsUnsetFieldPaymentsPricing AccountCreateGroupsParamsUnsetField = "payments_pricing"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountCreateGroupsParams) AddUnsetField(field AccountCreateGroupsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Represents the risk control status of charges. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
type AccountCreateRiskControlsChargesParams struct {
	// To request to pause a risk control, pass `true`. To request to unpause a risk control, pass `false`.
	// There can be a delay before the risk control is paused or unpaused.
	PauseRequested *bool `form:"pause_requested" json:"pause_requested,omitempty"`
}

// Represents the risk control status of payouts. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
type AccountCreateRiskControlsPayoutsParams struct {
	// To request to pause a risk control, pass `true`. To request to unpause a risk control, pass `false`.
	// There can be a delay before the risk control is paused or unpaused.
	PauseRequested *bool `form:"pause_requested" json:"pause_requested,omitempty"`
}

// A hash to configure risk controls on the account. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
type AccountCreateRiskControlsParams struct {
	// Represents the risk control status of charges. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
	Charges *AccountCreateRiskControlsChargesParams `form:"charges" json:"charges,omitempty"`
	// Represents the risk control status of payouts. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
	Payouts *AccountCreateRiskControlsPayoutsParams `form:"payouts" json:"payouts,omitempty"`
}

// Settings specific to Bacs Direct Debit.
type AccountCreateSettingsBACSDebitPaymentsParams struct {
	// The Bacs Direct Debit Display Name for this account. For payments made with Bacs Direct Debit, this name appears on the mandate as the statement descriptor. Mobile banking apps display it as the name of the business. To use custom branding, set the Bacs Direct Debit Display Name during or right after creation. Custom branding incurs an additional monthly fee for the platform. If you don't set the display name before requesting Bacs capability, it's automatically set as "Stripe" and the account is onboarded to Stripe branding, which is free.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
}

// Settings specific to bank BCA onboarding for Indonesia bank transfers payments method.
type AccountCreateSettingsBankBcaOnboardingParams struct {
	// Bank BCA business account holder name
	AccountHolderName *string `form:"account_holder_name" json:"account_holder_name,omitempty"`
	// Bank BCA business account number
	BusinessAccountNumber *string `form:"business_account_number" json:"business_account_number,omitempty"`
}

// Settings used to apply the account's branding to email receipts, invoices, Checkout, and other products.
type AccountCreateSettingsBrandingParams struct {
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) An icon for the account. Must be square and at least 128px x 128px.
	Icon *string `form:"icon" json:"icon,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) A logo for the account that will be used in Checkout instead of the icon and without the account's name next to it if provided. Must be at least 128px x 128px.
	Logo *string `form:"logo" json:"logo,omitempty"`
	// A CSS hex color value representing the primary branding color for this account.
	PrimaryColor *string `form:"primary_color" json:"primary_color,omitempty"`
	// A CSS hex color value representing the secondary branding color for this account.
	SecondaryColor *string `form:"secondary_color" json:"secondary_color,omitempty"`
}

// Settings specific to the account's use of the Capital product.
type AccountCreateSettingsCapitalParams struct {
	// Per-currency mapping of user-selected destination accounts used to pay out loans.
	PayoutDestination map[string]string `form:"payout_destination" json:"payout_destination,omitempty"`
	// Per-currency mapping of all destination accounts eligible to receive Capital financing payouts.
	PayoutDestinationSelector map[string][]*string `form:"payout_destination_selector" json:"payout_destination_selector,omitempty"`
}

// Details on the account's acceptance of the [Stripe Issuing Terms and Disclosures](https://docs.stripe.com/issuing/connect/tos_acceptance).
type AccountCreateSettingsCardIssuingTOSAcceptanceParams struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted the service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent   *string                                                         `form:"user_agent" json:"user_agent,omitempty"`
	UnsetFields []AccountCreateSettingsCardIssuingTOSAcceptanceParamsUnsetField `form:"-" json:"-"`
}

// AccountCreateSettingsCardIssuingTOSAcceptanceParamsUnsetField is the list of fields that can be cleared/unset on AccountCreateSettingsCardIssuingTOSAcceptanceParams.
type AccountCreateSettingsCardIssuingTOSAcceptanceParamsUnsetField string

const (
	AccountCreateSettingsCardIssuingTOSAcceptanceParamsUnsetFieldUserAgent AccountCreateSettingsCardIssuingTOSAcceptanceParamsUnsetField = "user_agent"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountCreateSettingsCardIssuingTOSAcceptanceParams) AddUnsetField(field AccountCreateSettingsCardIssuingTOSAcceptanceParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings specific to the account's use of the Card Issuing product.
type AccountCreateSettingsCardIssuingParams struct {
	// Details on the account's acceptance of the [Stripe Issuing Terms and Disclosures](https://docs.stripe.com/issuing/connect/tos_acceptance).
	TOSAcceptance *AccountCreateSettingsCardIssuingTOSAcceptanceParams `form:"tos_acceptance" json:"tos_acceptance,omitempty"`
}

// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
type AccountCreateSettingsCardPaymentsDeclineOnParams struct {
	// Whether Stripe automatically declines charges with an incorrect ZIP or postal code. This setting only applies when a ZIP or postal code is provided and they fail bank verification.
	AVSFailure *bool `form:"avs_failure" json:"avs_failure,omitempty"`
	// Whether Stripe automatically declines charges with an incorrect CVC. This setting only applies when a CVC is provided and it fails bank verification.
	CVCFailure *bool `form:"cvc_failure" json:"cvc_failure,omitempty"`
}

// Settings specific to card charging on the account.
type AccountCreateSettingsCardPaymentsParams struct {
	// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
	DeclineOn *AccountCreateSettingsCardPaymentsDeclineOnParams `form:"decline_on" json:"decline_on,omitempty"`
	// The default text that appears on credit card statements when a charge is made. This field prefixes any dynamic `statement_descriptor` specified on the charge. `statement_descriptor_prefix` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefix *string `form:"statement_descriptor_prefix" json:"statement_descriptor_prefix,omitempty"`
	// The Kana variation of the default text that appears on credit card statements when a charge is made (Japan only). This field prefixes any dynamic `statement_descriptor_suffix_kana` specified on the charge. `statement_descriptor_prefix_kana` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefixKana *string `form:"statement_descriptor_prefix_kana" json:"statement_descriptor_prefix_kana,omitempty"`
	// The Kanji variation of the default text that appears on credit card statements when a charge is made (Japan only). This field prefixes any dynamic `statement_descriptor_suffix_kanji` specified on the charge. `statement_descriptor_prefix_kanji` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefixKanji *string                                             `form:"statement_descriptor_prefix_kanji" json:"statement_descriptor_prefix_kanji,omitempty"`
	UnsetFields                    []AccountCreateSettingsCardPaymentsParamsUnsetField `form:"-" json:"-"`
}

// AccountCreateSettingsCardPaymentsParamsUnsetField is the list of fields that can be cleared/unset on AccountCreateSettingsCardPaymentsParams.
type AccountCreateSettingsCardPaymentsParamsUnsetField string

const (
	AccountCreateSettingsCardPaymentsParamsUnsetFieldStatementDescriptorPrefixKana  AccountCreateSettingsCardPaymentsParamsUnsetField = "statement_descriptor_prefix_kana"
	AccountCreateSettingsCardPaymentsParamsUnsetFieldStatementDescriptorPrefixKanji AccountCreateSettingsCardPaymentsParamsUnsetField = "statement_descriptor_prefix_kanji"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountCreateSettingsCardPaymentsParams) AddUnsetField(field AccountCreateSettingsCardPaymentsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings specific to the account's use of Invoices.
type AccountCreateSettingsInvoicesParams struct {
	// Whether to save the payment method after a payment is completed for a one-time invoice or a subscription invoice when the customer already has a default payment method on the hosted invoice page.
	HostedPaymentMethodSave *string `form:"hosted_payment_method_save" json:"hosted_payment_method_save,omitempty"`
}

// Settings that apply across payment methods for charging on the account.
type AccountCreateSettingsPaymentsParams struct {
	// When you enable this parameter, the customer of this Account receives an email receipt when their payment succeeds. If this parameter isn't set, the default value is `false`.
	EmailCustomersOnSuccessfulPayment *bool `form:"email_customers_on_successful_payment" json:"email_customers_on_successful_payment,omitempty"`
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a `statement_descriptor_prefix`, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the `statement_descriptor` text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the [account settings documentation](https://docs.stripe.com/get-started/account/statement-descriptors).
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// The Kana variation of `statement_descriptor` used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorKana *string `form:"statement_descriptor_kana" json:"statement_descriptor_kana,omitempty"`
	// The Kanji variation of `statement_descriptor` used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorKanji *string `form:"statement_descriptor_kanji" json:"statement_descriptor_kanji,omitempty"`
}

// Details on when funds from charges are available, and when they are paid out to an external account. For details, see [Manage payout schedule](https://docs.stripe.com/connect/manage-payout-schedule).
type AccountCreateSettingsPayoutsScheduleParams struct {
	// The number of days charge funds are held before being paid out. May also be set to `minimum`, representing the lowest available value for the account country. Default is `minimum`. The `delay_days` parameter remains at the last configured value if `interval` is `manual`. [Learn more about controlling payout delay days](https://docs.stripe.com/connect/manage-payout-schedule).
	DelayDays        *int64 `form:"delay_days" json:"delay_days,omitempty"`
	DelayDaysMinimum *bool  `form:"-"` // See custom AppendTo
	// How frequently available funds are paid out. One of: `daily`, `manual`, `weekly`, or `monthly`. Default is `daily`.
	Interval *string `form:"interval" json:"interval,omitempty"`
	// The day of the month when available funds are paid out, specified as a number between 1--31. Payouts nominally scheduled between the 29th and 31st of the month are instead sent on the last day of a shorter month. Required and applicable only if `interval` is `monthly` and `monthly_payout_days` is not set.
	MonthlyAnchor *int64 `form:"monthly_anchor" json:"monthly_anchor,omitempty"`
	// The days of the month when available funds are paid out, specified as an array of numbers between 1--31. Payouts nominally scheduled between the 29th and 31st of the month are instead sent on the last day of a shorter month. Required and applicable only if `interval` is `monthly` and `monthly_anchor` is not set.
	MonthlyPayoutDays []*int64 `form:"monthly_payout_days" json:"monthly_payout_days,omitempty"`
	// The day of the week when available funds are paid out, specified as `monday`, `tuesday`, etc. Required and applicable only if `interval` is `weekly` and `weekly_payout_days` is not set.
	WeeklyAnchor *string `form:"weekly_anchor" json:"weekly_anchor,omitempty"`
	// The days of the week when available funds are paid out, specified as an array, e.g., [`monday`, `tuesday`]. Required and applicable only if `interval` is `weekly` and `weekly_anchor` is not set.
	WeeklyPayoutDays []*string `form:"weekly_payout_days" json:"weekly_payout_days,omitempty"`
}

// AppendTo implements custom encoding logic for AccountCreateSettingsPayoutsScheduleParams.
func (p *AccountCreateSettingsPayoutsScheduleParams) AppendTo(body *form.Values, keyParts []string) {
	if BoolValue(p.DelayDaysMinimum) {
		body.Add(form.FormatKey(append(keyParts, "delay_days")), "minimum")
	}
}

// Settings specific to the account's payouts.
type AccountCreateSettingsPayoutsParams struct {
	// A Boolean indicating whether Stripe should try to reclaim negative balances from an attached bank account. For details, see [Understanding Connect Account Balances](https://docs.stripe.com/connect/account-balances).
	DebitNegativeBalances *bool `form:"debit_negative_balances" json:"debit_negative_balances,omitempty"`
	// Details on when funds from charges are available, and when they are paid out to an external account. For details, see [Manage payout schedule](https://docs.stripe.com/connect/manage-payout-schedule).
	Schedule *AccountCreateSettingsPayoutsScheduleParams `form:"schedule" json:"schedule,omitempty"`
	// The text that appears on the bank account statement for payouts. If not set, this defaults to the platform's bank descriptor as set in the Dashboard.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
}

// Additional information about your business's website.
type AccountCreateSettingsPaypayPaymentsSiteAccessibleParams struct{}

// Additional information about your business's website.
type AccountCreateSettingsPaypayPaymentsSiteInDevelopmentParams struct {
	// The password needed to access your business's website.
	Password *string `form:"password" json:"password"`
	// The username needed to access your business's website.
	Username *string `form:"username" json:"username,omitempty"`
}

// Additional information about your business's website.
type AccountCreateSettingsPaypayPaymentsSiteRestrictedParams struct {
	// The file explaining the payment flow for your business.
	PaymentFlowFile *string `form:"payment_flow_file" json:"payment_flow_file,omitempty"`
}

// Details regarding your business's website.
type AccountCreateSettingsPaypayPaymentsSiteParams struct {
	// Additional information about your business's website.
	Accessible *AccountCreateSettingsPaypayPaymentsSiteAccessibleParams `form:"accessible" json:"accessible,omitempty"`
	// Additional information about your business's website.
	InDevelopment *AccountCreateSettingsPaypayPaymentsSiteInDevelopmentParams `form:"in_development" json:"in_development,omitempty"`
	// Additional information about your business's website.
	Restricted *AccountCreateSettingsPaypayPaymentsSiteRestrictedParams `form:"restricted" json:"restricted,omitempty"`
	// The status of your business's website.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings specific to the PayPay payments method.
type AccountCreateSettingsPaypayPaymentsParams struct {
	// Additional files that are required to support the onboarding process of your business.
	AdditionalFiles []*string `form:"additional_files" json:"additional_files,omitempty"`
	// The type of goods your business sells. Use `digital_content` if you sell digital content. Use `other` for all other types of goods or services.
	GoodsType *string `form:"goods_type" json:"goods_type,omitempty"`
	// Details regarding your business's website.
	Site *AccountCreateSettingsPaypayPaymentsSiteParams `form:"site" json:"site,omitempty"`
}

// Settings specific to SEPA Direct Debit payments.
type AccountCreateSettingsSEPADebitPaymentsParams struct {
	// The business creditor id for european payments.
	CreditorID *string `form:"creditor_id" json:"creditor_id,omitempty"`
}

// Smart Disputes auto-respond settings for the account.
type AccountCreateSettingsSmartDisputesAutoRespondParams struct {
	// The preference setting for auto-respond. Can be 'on', 'off', or 'inherit'.
	Preference *string `form:"preference" json:"preference,omitempty"`
}

// Settings specific to the account's use of Smart Disputes.
type AccountCreateSettingsSmartDisputesParams struct {
	// Smart Disputes auto-respond settings for the account.
	AutoRespond *AccountCreateSettingsSmartDisputesAutoRespondParams `form:"auto_respond" json:"auto_respond,omitempty"`
}

// Settings specific to the account's tax forms.
type AccountCreateSettingsTaxFormsParams struct {
	// Whether the account opted out of receiving their tax forms by postal delivery.
	ConsentedToPaperlessDelivery *bool `form:"consented_to_paperless_delivery" json:"consented_to_paperless_delivery,omitempty"`
}

// Details on the account's acceptance of the Stripe Treasury Services Agreement.
type AccountCreateSettingsTreasuryTOSAcceptanceParams struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted the service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent   *string                                                      `form:"user_agent" json:"user_agent,omitempty"`
	UnsetFields []AccountCreateSettingsTreasuryTOSAcceptanceParamsUnsetField `form:"-" json:"-"`
}

// AccountCreateSettingsTreasuryTOSAcceptanceParamsUnsetField is the list of fields that can be cleared/unset on AccountCreateSettingsTreasuryTOSAcceptanceParams.
type AccountCreateSettingsTreasuryTOSAcceptanceParamsUnsetField string

const (
	AccountCreateSettingsTreasuryTOSAcceptanceParamsUnsetFieldUserAgent AccountCreateSettingsTreasuryTOSAcceptanceParamsUnsetField = "user_agent"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountCreateSettingsTreasuryTOSAcceptanceParams) AddUnsetField(field AccountCreateSettingsTreasuryTOSAcceptanceParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Settings specific to the account's Treasury FinancialAccounts.
type AccountCreateSettingsTreasuryParams struct {
	// Details on the account's acceptance of the Stripe Treasury Services Agreement.
	TOSAcceptance *AccountCreateSettingsTreasuryTOSAcceptanceParams `form:"tos_acceptance" json:"tos_acceptance,omitempty"`
}

// Settings specific to WeChat Pay payments made through a mobile web browser.
type AccountCreateSettingsWeChatPayMobileWebPaymentsParams struct {
	// The domains of the user's mobile web checkout pages for WeChat Pay payments.
	Domains     []*string                                                         `form:"domains" json:"domains,omitempty"`
	UnsetFields []AccountCreateSettingsWeChatPayMobileWebPaymentsParamsUnsetField `form:"-" json:"-"`
}

// AccountCreateSettingsWeChatPayMobileWebPaymentsParamsUnsetField is the list of fields that can be cleared/unset on AccountCreateSettingsWeChatPayMobileWebPaymentsParams.
type AccountCreateSettingsWeChatPayMobileWebPaymentsParamsUnsetField string

const (
	AccountCreateSettingsWeChatPayMobileWebPaymentsParamsUnsetFieldDomains AccountCreateSettingsWeChatPayMobileWebPaymentsParamsUnsetField = "domains"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountCreateSettingsWeChatPayMobileWebPaymentsParams) AddUnsetField(field AccountCreateSettingsWeChatPayMobileWebPaymentsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Options for customizing how the account functions within Stripe.
type AccountCreateSettingsParams struct {
	// Settings specific to Bacs Direct Debit.
	BACSDebitPayments *AccountCreateSettingsBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// Settings specific to bank BCA onboarding for Indonesia bank transfers payments method.
	BankBcaOnboarding *AccountCreateSettingsBankBcaOnboardingParams `form:"bank_bca_onboarding" json:"bank_bca_onboarding,omitempty"`
	// Settings used to apply the account's branding to email receipts, invoices, Checkout, and other products.
	Branding *AccountCreateSettingsBrandingParams `form:"branding" json:"branding,omitempty"`
	// Settings specific to the account's use of the Capital product.
	Capital *AccountCreateSettingsCapitalParams `form:"capital" json:"capital,omitempty"`
	// Settings specific to the account's use of the Card Issuing product.
	CardIssuing *AccountCreateSettingsCardIssuingParams `form:"card_issuing" json:"card_issuing,omitempty"`
	// Settings specific to card charging on the account.
	CardPayments *AccountCreateSettingsCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// Settings specific to the account's use of Invoices.
	Invoices *AccountCreateSettingsInvoicesParams `form:"invoices" json:"invoices,omitempty"`
	// Settings that apply across payment methods for charging on the account.
	Payments *AccountCreateSettingsPaymentsParams `form:"payments" json:"payments,omitempty"`
	// Settings specific to the account's payouts.
	Payouts *AccountCreateSettingsPayoutsParams `form:"payouts" json:"payouts,omitempty"`
	// Settings specific to the PayPay payments method.
	PaypayPayments *AccountCreateSettingsPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// Settings specific to SEPA Direct Debit payments.
	SEPADebitPayments *AccountCreateSettingsSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// Settings specific to the account's use of Smart Disputes.
	SmartDisputes *AccountCreateSettingsSmartDisputesParams `form:"smart_disputes" json:"smart_disputes,omitempty"`
	// Settings specific to the account's tax forms.
	TaxForms *AccountCreateSettingsTaxFormsParams `form:"tax_forms" json:"tax_forms,omitempty"`
	// Settings specific to the account's Treasury FinancialAccounts.
	Treasury *AccountCreateSettingsTreasuryParams `form:"treasury" json:"treasury,omitempty"`
	// Settings specific to WeChat Pay payments made through a mobile web browser.
	WeChatPayMobileWebPayments *AccountCreateSettingsWeChatPayMobileWebPaymentsParams `form:"wechat_pay_mobile_web_payments" json:"wechat_pay_mobile_web_payments,omitempty"`
}

// Details on the account's acceptance of the [Stripe Services Agreement](https://docs.stripe.com/connect/updating-accounts#tos-acceptance). This property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts. This property defaults to a `full` service agreement when empty.
type AccountCreateTOSAcceptanceParams struct {
	// The Unix timestamp marking when the account representative accepted their service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted their service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user's service agreement type.
	ServiceAgreement *string `form:"service_agreement" json:"service_agreement,omitempty"`
	// The user agent of the browser from which the account representative accepted their service agreement.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// With [Connect](https://docs.stripe.com/docs/connect), you can create Stripe accounts for your users.
// To do this, you'll first need to [register your platform](https://dashboard.stripe.com/account/applications/settings).
//
// If you've already collected information for your connected accounts, you [can prefill that information](https://docs.stripe.com/connect/marketplace/tasks/create#prefill-account-information) when
// creating the account. Connect Onboarding won't ask for the prefilled information during account onboarding.
// You can prefill any information on the account.
type AccountCreateParams struct {
	Params `form:"*"`
	// An [account token](https://docs.stripe.com/api#create_account_token), used to securely provide details to the account.
	AccountToken *string `form:"account_token" json:"account_token,omitempty"`
	// Business information about the account.
	BusinessProfile *AccountCreateBusinessProfileParams `form:"business_profile" json:"business_profile,omitempty"`
	// The business type. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	BusinessType *string `form:"business_type" json:"business_type,omitempty"`
	// Each key of the dictionary represents a capability, and each capability
	// maps to its settings (for example, whether it has been requested or not). Each
	// capability is inactive until you have provided its specific
	// requirements and Stripe has verified them. An account might have some
	// of its requested capabilities be active and some be inactive.
	//
	// Required when [account.controller.stripe_dashboard.type](https://docs.stripe.com/api/accounts/create#create_account-controller-dashboard-type)
	// is `none`, which includes Custom accounts.
	Capabilities *AccountCreateCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
	// Information about the company or business. This field is available for any `business_type`. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	Company *AccountCreateCompanyParams `form:"company" json:"company,omitempty"`
	// Configures the account's Dashboard access, loss liability, requirements collection, and Stripe fee responsibility.
	Controller *AccountCreateControllerParams `form:"controller" json:"controller,omitempty"`
	// The country in which the account holder resides, or in which the business is legally established. This should be an ISO 3166-1 alpha-2 country code. For example, if you are in the United States and the business for which you're creating an account is legally represented in Canada, you would use `CA` as the country for the account being created. Available countries include [Stripe's global markets](https://stripe.com/global) as well as countries where [cross-border payouts](https://stripe.com/docs/connect/cross-border-payouts) are supported.
	Country *string `form:"country" json:"country,omitempty"`
	// Three-letter ISO currency code representing the default currency for the account. This must be a currency that [Stripe supports in the account's country](https://docs.stripe.com/payouts).
	DefaultCurrency *string `form:"default_currency" json:"default_currency,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *AccountCreateDocumentsParams `form:"documents" json:"documents,omitempty"`
	// The email address of the account holder. This is only to make the account easier to identify to you. If [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts, Stripe doesn't email the account without your consent.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A card or bank account to attach to the account for receiving [payouts](https://docs.stripe.com/connect/bank-debit-card-payouts) (you won't be able to use it for top-ups). You can provide either a token, like the ones returned by [Stripe.js](https://docs.stripe.com/js), or a dictionary, as documented in the `external_account` parameter for [bank account](https://docs.stripe.com/api#account_create_bank_account) creation.
	//
	// By default, providing an external account sets it as the new default external account for its currency, and deletes the old default if one exists. To add additional external accounts without replacing the existing default for the currency, use the [bank account](https://docs.stripe.com/api#account_create_bank_account) or [card creation](https://docs.stripe.com/api#account_create_card) APIs. After you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	ExternalAccount *AccountExternalAccountParams `form:"external_account" json:"external_account,omitempty"`
	// A hash of account group type to tokens. These are account groups this account should be added to.
	Groups *AccountCreateGroupsParams `form:"groups" json:"groups,omitempty"`
	// Information about the person represented by the account. This field is null unless `business_type` is set to `individual`. Once you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions), this property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	Individual *PersonParams `form:"individual" json:"individual,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// A hash to configure risk controls on the account. Please see [this page for more details](https://docs.stripe.com/connect/pausing-payments-or-payouts-on-connected-accounts).
	RiskControls *AccountCreateRiskControlsParams `form:"risk_controls" json:"risk_controls,omitempty"`
	// Options for customizing how the account functions within Stripe.
	Settings *AccountCreateSettingsParams `form:"settings" json:"settings,omitempty"`
	// Details on the account's acceptance of the [Stripe Services Agreement](https://docs.stripe.com/connect/updating-accounts#tos-acceptance). This property can only be updated for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts. This property defaults to a `full` service agreement when empty.
	TOSAcceptance *AccountCreateTOSAcceptanceParams `form:"tos_acceptance" json:"tos_acceptance,omitempty"`
	// The `type` parameter is deprecated. Use [`controller`](https://docs.stripe.com/api/accounts/create#create_account-controller) instead to configure dashboard access, fee payer, loss liability, and requirement collection.
	Type        *string                         `form:"type" json:"type,omitempty"`
	UnsetFields []AccountCreateParamsUnsetField `form:"-" json:"-"`
}

// AccountCreateParamsUnsetField is the list of fields that can be cleared/unset on AccountCreateParams.
type AccountCreateParamsUnsetField string

const (
	AccountCreateParamsUnsetFieldMetadata AccountCreateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountCreateParams) AddUnsetField(field AccountCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *AccountCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *AccountCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The applicant's gross annual revenue for its preceding fiscal year.
type AccountBusinessProfileAnnualRevenue struct {
	// A non-negative integer representing the amount in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// The close-out date of the preceding fiscal year in ISO 8601 format. E.g. 2023-12-31 for the 31st of December, 2023.
	FiscalYearEnd string `json:"fiscal_year_end"`
}
type AccountBusinessProfileMonthlyEstimatedRevenue struct {
	// A non-negative integer representing how much to charge in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
}

// Business information about the account.
type AccountBusinessProfile struct {
	// The applicant's gross annual revenue for its preceding fiscal year.
	AnnualRevenue *AccountBusinessProfileAnnualRevenue `json:"annual_revenue,omitempty"`
	// An estimated upper bound of employees, contractors, vendors, etc. currently working for the business.
	EstimatedWorkerCount int64 `json:"estimated_worker_count,omitempty"`
	// [The merchant category code for the account](https://docs.stripe.com/connect/setting-mcc). MCCs are used to classify businesses based on the goods or services they provide.
	MCC string `json:"mcc"`
	// Whether the business is a minority-owned, women-owned, and/or LGBTQI+ -owned business.
	MinorityOwnedBusinessDesignation []AccountBusinessProfileMinorityOwnedBusinessDesignation `json:"minority_owned_business_designation"`
	MonthlyEstimatedRevenue          *AccountBusinessProfileMonthlyEstimatedRevenue           `json:"monthly_estimated_revenue,omitempty"`
	// The customer-facing business name.
	Name string `json:"name"`
	// Internal-only description of the product sold or service provided by the business. It's used by Stripe for risk and underwriting purposes.
	ProductDescription string `json:"product_description,omitempty"`
	// A link to the business's publicly available terms related to the Specified Commercial Transaction Act. Only used for accounts in Japan.
	SpecifiedCommercialTransactionsActURL string `json:"specified_commercial_transactions_act_url"`
	// A publicly available mailing address for sending support issues to.
	SupportAddress *Address `json:"support_address"`
	// A publicly available email address for sending support issues to.
	SupportEmail string `json:"support_email"`
	// A publicly available phone number to call with support issues.
	SupportPhone string `json:"support_phone"`
	// A publicly available website for handling support issues.
	SupportURL string `json:"support_url"`
	// The business's publicly available website.
	URL string `json:"url"`
}
type AccountCapabilities struct {
	// The status of the Canadian pre-authorized debits payments capability of the account, or whether the account can directly process Canadian pre-authorized debits charges.
	ACSSDebitPayments AccountCapabilityStatus `json:"acss_debit_payments,omitempty"`
	// The status of the Affirm capability of the account, or whether the account can directly process Affirm charges.
	AffirmPayments AccountCapabilityStatus `json:"affirm_payments,omitempty"`
	// The status of the Afterpay Clearpay capability of the account, or whether the account can directly process Afterpay Clearpay charges.
	AfterpayClearpayPayments AccountCapabilityStatus `json:"afterpay_clearpay_payments,omitempty"`
	// The status of the Alma capability of the account, or whether the account can directly process Alma payments.
	AlmaPayments AccountCapabilityStatus `json:"alma_payments,omitempty"`
	// The status of the AmazonPay capability of the account, or whether the account can directly process AmazonPay payments.
	AmazonPayPayments AccountCapabilityStatus `json:"amazon_pay_payments,omitempty"`
	// The status of the `app_distribution` capability of the account, or whether the platform can distribute apps to other accounts.
	AppDistribution AccountCapabilityStatus `json:"app_distribution,omitempty"`
	// The status of the BECS Direct Debit (AU) payments capability of the account, or whether the account can directly process BECS Direct Debit (AU) charges.
	AUBECSDebitPayments AccountCapabilityStatus `json:"au_becs_debit_payments,omitempty"`
	// The status of the automatic_indirect_tax capability of the account.
	AutomaticIndirectTax AccountCapabilityStatus `json:"automatic_indirect_tax,omitempty"`
	// The status of the Bacs Direct Debits payments capability of the account, or whether the account can directly process Bacs Direct Debits charges.
	BACSDebitPayments AccountCapabilityStatus `json:"bacs_debit_payments,omitempty"`
	// The status of the Bancontact payments capability of the account, or whether the account can directly process Bancontact charges.
	BancontactPayments AccountCapabilityStatus `json:"bancontact_payments,omitempty"`
	// The status of the customer_balance payments capability of the account, or whether the account can directly process customer_balance charges.
	BankTransferPayments AccountCapabilityStatus `json:"bank_transfer_payments,omitempty"`
	// The status of the Billie capability of the account, or whether the account can directly process Billie payments.
	BilliePayments AccountCapabilityStatus `json:"billie_payments,omitempty"`
	// The status of the Bizum capability of the account, or whether the account can directly process Bizum payments.
	BizumPayments AccountCapabilityStatus `json:"bizum_payments,omitempty"`
	// The status of the blik payments capability of the account, or whether the account can directly process blik charges.
	BLIKPayments AccountCapabilityStatus `json:"blik_payments,omitempty"`
	// The status of the BLIK recurring payments capability of the account, or whether the account can accept recurring and subscription BLIK payments.
	BLIKRecurringPayments AccountCapabilityStatus `json:"blik_recurring_payments,omitempty"`
	// The status of the boleto payments capability of the account, or whether the account can directly process boleto charges.
	BoletoPayments AccountCapabilityStatus `json:"boleto_payments,omitempty"`
	// The status of the card issuing capability of the account, or whether you can use Issuing to distribute funds on cards
	CardIssuing AccountCapabilityStatus `json:"card_issuing,omitempty"`
	// The status of the card payments capability of the account, or whether the account can directly process credit and debit card charges.
	CardPayments AccountCapabilityStatus `json:"card_payments,omitempty"`
	// The status of the Cartes Bancaires payments capability of the account, or whether the account can directly process Cartes Bancaires card charges in EUR currency.
	CartesBancairesPayments AccountCapabilityStatus `json:"cartes_bancaires_payments,omitempty"`
	// The status of the Cash App Pay capability of the account, or whether the account can directly process Cash App Pay payments.
	CashAppPayments AccountCapabilityStatus `json:"cashapp_payments,omitempty"`
	// The status of the Crypto capability of the account, or whether the account can directly process Crypto payments.
	CryptoPayments AccountCapabilityStatus `json:"crypto_payments,omitempty"`
	// The status of the EPS payments capability of the account, or whether the account can directly process EPS charges.
	EPSPayments AccountCapabilityStatus `json:"eps_payments,omitempty"`
	// The status of the FPX payments capability of the account, or whether the account can directly process FPX charges.
	FPXPayments AccountCapabilityStatus `json:"fpx_payments,omitempty"`
	// The status of the GB customer_balance payments (GBP currency) capability of the account, or whether the account can directly process GB customer_balance charges.
	GBBankTransferPayments AccountCapabilityStatus `json:"gb_bank_transfer_payments,omitempty"`
	// The status of the giropay payments capability of the account, or whether the account can directly process giropay charges.
	GiropayPayments AccountCapabilityStatus `json:"giropay_payments,omitempty"`
	// The status of the Gopay capability of the account, or whether the account can directly process Gopay payments.
	GopayPayments AccountCapabilityStatus `json:"gopay_payments,omitempty"`
	// The status of the GrabPay payments capability of the account, or whether the account can directly process GrabPay charges.
	GrabpayPayments AccountCapabilityStatus `json:"grabpay_payments,omitempty"`
	// The status of the Indonesia Bank Transfer payments capability of the account, or whether the account can directly process Indonesia Bank Transfer charges.
	IDBankTransferPayments AccountCapabilityStatus `json:"id_bank_transfer_payments,omitempty"`
	// The status of Bank BCA onboarding of the account.
	IDBankTransferPaymentsBca AccountCapabilityStatus `json:"id_bank_transfer_payments_bca,omitempty"`
	// The status of the iDEAL payments capability of the account, or whether the account can directly process iDEAL charges.
	IDEALPayments AccountCapabilityStatus `json:"ideal_payments,omitempty"`
	// The status of the india_international_payments capability of the account, or whether the account can process international charges (non INR) in India.
	IndiaInternationalPayments AccountCapabilityStatus `json:"india_international_payments,omitempty"`
	// The status of the JCB payments capability of the account, or whether the account (Japan only) can directly process JCB credit card charges in JPY currency.
	JCBPayments AccountCapabilityStatus `json:"jcb_payments,omitempty"`
	// The status of the Japanese customer_balance payments (JPY currency) capability of the account, or whether the account can directly process Japanese customer_balance charges.
	JPBankTransferPayments AccountCapabilityStatus `json:"jp_bank_transfer_payments,omitempty"`
	// The status of the KakaoPay capability of the account, or whether the account can directly process KakaoPay payments.
	KakaoPayPayments AccountCapabilityStatus `json:"kakao_pay_payments,omitempty"`
	// The status of the Klarna payments capability of the account, or whether the account can directly process Klarna charges.
	KlarnaPayments AccountCapabilityStatus `json:"klarna_payments,omitempty"`
	// The status of the konbini payments capability of the account, or whether the account can directly process konbini charges.
	KonbiniPayments AccountCapabilityStatus `json:"konbini_payments,omitempty"`
	// The status of the KrCard capability of the account, or whether the account can directly process KrCard payments.
	KrCardPayments AccountCapabilityStatus `json:"kr_card_payments,omitempty"`
	// The status of the legacy payments capability of the account.
	LegacyPayments AccountCapabilityStatus `json:"legacy_payments,omitempty"`
	// The status of the link_payments capability of the account, or whether the account can directly process Link charges.
	LinkPayments AccountCapabilityStatus `json:"link_payments,omitempty"`
	// The status of the MB WAY payments capability of the account, or whether the account can directly process MB WAY charges.
	MbWayPayments AccountCapabilityStatus `json:"mb_way_payments,omitempty"`
	// The status of the MobilePay capability of the account, or whether the account can directly process MobilePay charges.
	MobilepayPayments AccountCapabilityStatus `json:"mobilepay_payments,omitempty"`
	// The status of the Multibanco payments capability of the account, or whether the account can directly process Multibanco charges.
	MultibancoPayments AccountCapabilityStatus `json:"multibanco_payments,omitempty"`
	// The status of the Mexican customer_balance payments (MXN currency) capability of the account, or whether the account can directly process Mexican customer_balance charges.
	MXBankTransferPayments AccountCapabilityStatus `json:"mx_bank_transfer_payments,omitempty"`
	// The status of the NaverPay capability of the account, or whether the account can directly process NaverPay payments.
	NaverPayPayments AccountCapabilityStatus `json:"naver_pay_payments,omitempty"`
	// The status of the New Zealand BECS Direct Debit payments capability of the account, or whether the account can directly process New Zealand BECS Direct Debit charges.
	NzBankAccountBECSDebitPayments AccountCapabilityStatus `json:"nz_bank_account_becs_debit_payments,omitempty"`
	// The status of the OXXO payments capability of the account, or whether the account can directly process OXXO charges.
	OXXOPayments AccountCapabilityStatus `json:"oxxo_payments,omitempty"`
	// The status of the P24 payments capability of the account, or whether the account can directly process P24 charges.
	P24Payments AccountCapabilityStatus `json:"p24_payments,omitempty"`
	// The status of the pay_by_bank payments capability of the account, or whether the account can directly process pay_by_bank charges.
	PayByBankPayments AccountCapabilityStatus `json:"pay_by_bank_payments,omitempty"`
	// The status of the Payco capability of the account, or whether the account can directly process Payco payments.
	PaycoPayments AccountCapabilityStatus `json:"payco_payments,omitempty"`
	// The status of the paynow payments capability of the account, or whether the account can directly process paynow charges.
	PayNowPayments AccountCapabilityStatus `json:"paynow_payments,omitempty"`
	// The status of the PayPal payments capability of the account, or whether the account can directly process PayPal charges.
	PaypalPayments AccountCapabilityStatus `json:"paypal_payments,omitempty"`
	// The status of the Paypay capability of the account, or whether the account can directly process Paypay payments.
	PaypayPayments AccountCapabilityStatus `json:"paypay_payments,omitempty"`
	// The status of the PayTo capability of the account, or whether the account can directly process PayTo charges.
	PaytoPayments AccountCapabilityStatus `json:"payto_payments,omitempty"`
	// The status of the pix payments capability of the account, or whether the account can directly process pix charges.
	PixPayments AccountCapabilityStatus `json:"pix_payments,omitempty"`
	// The status of the promptpay payments capability of the account, or whether the account can directly process promptpay charges.
	PromptPayPayments AccountCapabilityStatus `json:"promptpay_payments,omitempty"`
	// The status of the Qris capability of the account, or whether the account can directly process Qris payments.
	QrisPayments AccountCapabilityStatus `json:"qris_payments,omitempty"`
	// The status of the Rechnung capability of the account, or whether the account can directly process Rechnung payments.
	RechnungPayments AccountCapabilityStatus `json:"rechnung_payments,omitempty"`
	// The status of the RevolutPay capability of the account, or whether the account can directly process RevolutPay payments.
	RevolutPayPayments AccountCapabilityStatus `json:"revolut_pay_payments,omitempty"`
	// The status of the SamsungPay capability of the account, or whether the account can directly process SamsungPay payments.
	SamsungPayPayments AccountCapabilityStatus `json:"samsung_pay_payments,omitempty"`
	// The status of the Satispay capability of the account, or whether the account can directly process Satispay payments.
	SatispayPayments AccountCapabilityStatus `json:"satispay_payments,omitempty"`
	// The status of the Scalapay capability of the account, or whether the account can directly process Scalapay payments.
	ScalapayPayments AccountCapabilityStatus `json:"scalapay_payments,omitempty"`
	// The status of the SEPA customer_balance payments (EUR currency) capability of the account, or whether the account can directly process SEPA customer_balance charges.
	SEPABankTransferPayments AccountCapabilityStatus `json:"sepa_bank_transfer_payments,omitempty"`
	// The status of the SEPA Direct Debits payments capability of the account, or whether the account can directly process SEPA Direct Debits charges.
	SEPADebitPayments AccountCapabilityStatus `json:"sepa_debit_payments,omitempty"`
	// The status of the SeQura capability of the account, or whether the account can directly process SeQura payments.
	SequraPayments AccountCapabilityStatus `json:"sequra_payments,omitempty"`
	// The status of the ShopeePay / SPayLater capability of the account, or whether the account can directly process payments with this payment method.
	ShopeepayPayments AccountCapabilityStatus `json:"shopeepay_payments,omitempty"`
	// The status of the Sofort payments capability of the account, or whether the account can directly process Sofort charges.
	SofortPayments AccountCapabilityStatus `json:"sofort_payments,omitempty"`
	// The status of the stripe_balance payments capability of the account, or whether the account can directly process stripe_balance charges.
	StripeBalancePayments AccountCapabilityStatus `json:"stripe_balance_payments,omitempty"`
	// The status of the Sunbit capability of the account, or whether the account can directly process Sunbit payments.
	SunbitPayments AccountCapabilityStatus `json:"sunbit_payments,omitempty"`
	// The status of the Swish capability of the account, or whether the account can directly process Swish payments.
	SwishPayments AccountCapabilityStatus `json:"swish_payments,omitempty"`
	// The status of the tax reporting 1099-K (US) capability of the account.
	TaxReportingUS1099K AccountCapabilityStatus `json:"tax_reporting_us_1099_k,omitempty"`
	// The status of the tax reporting 1099-MISC (US) capability of the account.
	TaxReportingUS1099MISC AccountCapabilityStatus `json:"tax_reporting_us_1099_misc,omitempty"`
	// The status of the transfers capability of the account, or whether your platform can transfer funds to the account.
	Transfers AccountCapabilityStatus `json:"transfers,omitempty"`
	// The status of the banking capability, or whether the account can have bank accounts.
	Treasury AccountCapabilityStatus `json:"treasury,omitempty"`
	// The status of the treasury_evolve capability of the account.
	TreasuryEvolve AccountCapabilityStatus `json:"treasury_evolve,omitempty"`
	// The status of the treasury_fifth_third capability of the account.
	TreasuryFifthThird AccountCapabilityStatus `json:"treasury_fifth_third,omitempty"`
	// The status of the treasury_goldman_sachs capability of the account.
	TreasuryGoldmanSachs AccountCapabilityStatus `json:"treasury_goldman_sachs,omitempty"`
	// The status of the TWINT capability of the account, or whether the account can directly process TWINT charges.
	TWINTPayments AccountCapabilityStatus `json:"twint_payments,omitempty"`
	// The status of the upi payments capability of the account, or whether the account can directly process upi charges.
	UpiPayments AccountCapabilityStatus `json:"upi_payments,omitempty"`
	// The status of the US bank account ACH payments capability of the account, or whether the account can directly process US bank account charges.
	USBankAccountACHPayments AccountCapabilityStatus `json:"us_bank_account_ach_payments,omitempty"`
	// The status of the US customer_balance payments (USD currency) capability of the account, or whether the account can directly process US customer_balance charges.
	USBankTransferPayments AccountCapabilityStatus `json:"us_bank_transfer_payments,omitempty"`
	// The status of the Vipps capability of the account, or whether the account can directly process Vipps payments.
	VippsPayments AccountCapabilityStatus `json:"vipps_payments,omitempty"`
	// The status of the Wero capability of the account, or whether the account can directly process Wero payments.
	WeroPayments AccountCapabilityStatus `json:"wero_payments,omitempty"`
	// The status of the Zip capability of the account, or whether the account can directly process Zip charges.
	ZipPayments AccountCapabilityStatus `json:"zip_payments,omitempty"`
}

// The Kana variation of the company's primary address (Japan only).
type AccountCompanyAddressKana struct {
	// City/Ward.
	City string `json:"city"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country string `json:"country"`
	// Block/Building number.
	Line1 string `json:"line1"`
	// Building details.
	Line2 string `json:"line2"`
	// ZIP or postal code.
	PostalCode string `json:"postal_code"`
	// Prefecture.
	State string `json:"state"`
	// Town/cho-me.
	Town string `json:"town"`
}

// The Kanji variation of the company's primary address (Japan only).
type AccountCompanyAddressKanji struct {
	// City/Ward.
	City string `json:"city"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country string `json:"country"`
	// Block/Building number.
	Line1 string `json:"line1"`
	// Building details.
	Line2 string `json:"line2"`
	// ZIP or postal code.
	PostalCode string `json:"postal_code"`
	// Prefecture.
	State string `json:"state"`
	// Town/cho-me.
	Town string `json:"town"`
}

// This hash is used to attest that the director information provided to Stripe is both current and correct.
type AccountCompanyDirectorshipDeclaration struct {
	// The Unix timestamp marking when the directorship declaration attestation was made.
	Date int64 `json:"date"`
	// The IP address from which the directorship declaration attestation was made.
	IP string `json:"ip"`
	// The user-agent string from the browser where the directorship declaration attestation was made.
	UserAgent string `json:"user_agent"`
}

// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
type AccountCompanyOwnershipDeclaration struct {
	// The Unix timestamp marking when the beneficial owner attestation was made.
	Date int64 `json:"date"`
	// The IP address from which the beneficial owner attestation was made.
	IP string `json:"ip"`
	// The user-agent string from the browser where the beneficial owner attestation was made.
	UserAgent string `json:"user_agent"`
}
type AccountCompanyRegistrationDate struct {
	// The day of registration, between 1 and 31.
	Day int64 `json:"day"`
	// The month of registration, between 1 and 12.
	Month int64 `json:"month"`
	// The four-digit year of registration.
	Year int64 `json:"year"`
}

// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
type AccountCompanyRepresentativeDeclaration struct {
	// The Unix timestamp marking when the representative declaration attestation was made.
	Date int64 `json:"date"`
	// The IP address from which the representative declaration attestation was made.
	IP string `json:"ip"`
	// The user-agent string from the browser where the representative declaration attestation was made.
	UserAgent string `json:"user_agent"`
}
type AccountCompanyVerificationDocument struct {
	// The back of a document returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `additional_verification`. Note that `additional_verification` files are [not downloadable](https://docs.stripe.com/file-upload#uploading-a-file).
	Back *File `json:"back"`
	// A user-displayable string describing the verification state of this document.
	Details string `json:"details"`
	// One of `document_corrupt`, `document_expired`, `document_failed_copy`, `document_failed_greyscale`, `document_failed_other`, `document_failed_test_mode`, `document_fraudulent`, `document_incomplete`, `document_invalid`, `document_manipulated`, `document_not_readable`, `document_not_uploaded`, `document_type_not_supported`, or `document_too_large`. A machine-readable code specifying the verification state for this document.
	DetailsCode AccountCompanyVerificationDocumentDetailsCode `json:"details_code"`
	// The front of a document returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `additional_verification`. Note that `additional_verification` files are [not downloadable](https://docs.stripe.com/file-upload#uploading-a-file).
	Front *File `json:"front"`
}

// Information on the verification state of the company.
type AccountCompanyVerification struct {
	Document *AccountCompanyVerificationDocument `json:"document"`
}
type AccountCompany struct {
	Address *Address `json:"address,omitempty"`
	// The Kana variation of the company's primary address (Japan only).
	AddressKana *AccountCompanyAddressKana `json:"address_kana,omitempty"`
	// The Kanji variation of the company's primary address (Japan only).
	AddressKanji          *AccountCompanyAddressKanji `json:"address_kanji,omitempty"`
	AdministrativeAddress *Address                    `json:"administrative_address,omitempty"`
	// This hash is used to attest that the director information provided to Stripe is both current and correct.
	DirectorshipDeclaration *AccountCompanyDirectorshipDeclaration `json:"directorship_declaration,omitempty"`
	// Whether the company's directors have been provided. This Boolean will be `true` if you've manually indicated that all directors are provided via [the `directors_provided` parameter](https://docs.stripe.com/api/accounts/update#update_account-company-directors_provided).
	DirectorsProvided bool `json:"directors_provided,omitempty"`
	// Whether the company's executives have been provided. This Boolean will be `true` if you've manually indicated that all executives are provided via [the `executives_provided` parameter](https://docs.stripe.com/api/accounts/update#update_account-company-executives_provided), or if Stripe determined that sufficient executives were provided.
	ExecutivesProvided bool `json:"executives_provided,omitempty"`
	// The export license ID number of the company, also referred as Import Export Code (India only).
	ExportLicenseID string `json:"export_license_id,omitempty"`
	// The purpose code to use for export transactions (India only).
	ExportPurposeCode string `json:"export_purpose_code,omitempty"`
	// The company's legal name. Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	Name string `json:"name,omitempty"`
	// The Kana variation of the company's legal name (Japan only). Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	NameKana string `json:"name_kana,omitempty"`
	// The Kanji variation of the company's legal name (Japan only). Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	NameKanji string `json:"name_kanji,omitempty"`
	// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
	OwnershipDeclaration *AccountCompanyOwnershipDeclaration `json:"ownership_declaration,omitempty"`
	// This value is used to determine if a business is exempt from providing ultimate beneficial owners. See [this support article](https://support.stripe.com/questions/exemption-from-providing-ownership-details) and [changelog](https://docs.stripe.com/changelog/acacia/2025-01-27/ownership-exemption-reason-accounts-api) for more details.
	OwnershipExemptionReason AccountCompanyOwnershipExemptionReason `json:"ownership_exemption_reason,omitempty"`
	// Whether the company's owners have been provided. This Boolean will be `true` if you've manually indicated that all owners are provided via [the `owners_provided` parameter](https://docs.stripe.com/api/accounts/update#update_account-company-owners_provided), or if Stripe determined that sufficient owners were provided. Stripe determines ownership requirements using both the number of owners provided and their total percent ownership (calculated by adding the `percent_ownership` of each owner together).
	OwnersProvided bool `json:"owners_provided,omitempty"`
	// The company's phone number (used for verification).
	Phone                    string                          `json:"phone,omitempty"`
	PhysicalAddress          *Address                        `json:"physical_address,omitempty"`
	PrincipalPlaceOfBusiness *Address                        `json:"principal_place_of_business,omitempty"`
	RegistrationDate         *AccountCompanyRegistrationDate `json:"registration_date,omitempty"`
	// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
	RepresentativeDeclaration *AccountCompanyRepresentativeDeclaration `json:"representative_declaration,omitempty"`
	// The category identifying the legal structure of the company or legal entity. Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`. See [Business structure](https://docs.stripe.com/connect/identity-verification#business-structure) for more details.
	Structure AccountCompanyStructure `json:"structure,omitempty"`
	// Whether the company's business ID number was provided.
	TaxIDProvided bool `json:"tax_id_provided,omitempty"`
	// The jurisdiction in which the `tax_id` is registered (Germany-based companies only).
	TaxIDRegistrar string `json:"tax_id_registrar,omitempty"`
	// Whether the company's business VAT number was provided.
	VATIDProvided bool `json:"vat_id_provided,omitempty"`
	// Information on the verification state of the company.
	Verification *AccountCompanyVerification `json:"verification,omitempty"`
}
type AccountControllerApplication struct {
	// `true` if the Connect application is responsible for negative balances and should manage credit and fraud risk on the account.
	LossLiable bool `json:"loss_liable"`
	// `true` if the Connect application is responsible for onboarding the account.
	OnboardingOwner bool `json:"onboarding_owner"`
	// `true` if the Connect application is responsible for paying Stripe fees on pricing-control eligible products.
	PricingControls bool `json:"pricing_controls"`
}
type AccountControllerDashboard struct {
	// Whether this account has access to the full Stripe dashboard (`full`), to the Express dashboard (`express`), or to no dashboard (`none`).
	Type AccountControllerDashboardType `json:"type"`
}
type AccountControllerFees struct {
	// A value indicating the responsible payer of a bundle of Stripe fees for pricing-control eligible products on this account. Learn more about [fee behavior on connected accounts](https://docs.stripe.com/connect/direct-charges-fee-payer-behavior).
	Payer AccountControllerFeesPayer `json:"payer"`
}
type AccountControllerLosses struct {
	// A value indicating who is liable when this account can't pay back negative balances from payments.
	Payments AccountControllerLossesPayments `json:"payments"`
}
type AccountControllerStripeDashboard struct {
	// A value indicating the Stripe dashboard this account has access to independent of the Connect application.
	Type AccountControllerStripeDashboardType `json:"type"`
}
type AccountController struct {
	Application *AccountControllerApplication `json:"application,omitempty"`
	Dashboard   *AccountControllerDashboard   `json:"dashboard,omitempty"`
	Fees        *AccountControllerFees        `json:"fees,omitempty"`
	// `true` if the Connect application retrieving the resource controls the account and can therefore exercise [platform controls](https://docs.stripe.com/connect/platform-controls-for-standard-accounts). Otherwise, this field is null.
	IsController bool                     `json:"is_controller,omitempty"`
	Losses       *AccountControllerLosses `json:"losses,omitempty"`
	// A value indicating responsibility for collecting requirements on this account. Only returned when the Connect application retrieving the resource controls the account.
	RequirementCollection AccountControllerRequirementCollection `json:"requirement_collection,omitempty"`
	StripeDashboard       *AccountControllerStripeDashboard      `json:"stripe_dashboard,omitempty"`
	// The controller type. Can be `application`, if a Connect application controls the account, or `account`, if the account controls itself.
	Type AccountControllerType `json:"type"`
}

// Fields that are due and can be resolved by providing the corresponding alternative fields instead. Many alternatives can list the same `original_fields_due`, and any of these alternatives can serve as a pathway for attempting to resolve the fields again. Re-providing `original_fields_due` also serves as a pathway for attempting to resolve the fields again.
type AccountFutureRequirementsAlternative struct {
	// Fields that can be provided to resolve all fields in `original_fields_due`.
	AlternativeFieldsDue []string `json:"alternative_fields_due"`
	// Fields that are due and can be resolved by providing all fields in `alternative_fields_due`.
	OriginalFieldsDue []string `json:"original_fields_due"`
}
type AccountFutureRequirementsErrorDetails struct {
	// The rejection code as received from our payment method partner.
	PartnerRejectionCode string `json:"partner_rejection_code,omitempty"`
}

// Fields that are `currently_due` and need to be collected again because validation or verification failed.
type AccountFutureRequirementsError struct {
	// The code for the type of error.
	Code    string                                 `json:"code"`
	Details *AccountFutureRequirementsErrorDetails `json:"details,omitempty"`
	// An informative message that indicates the error type and provides additional details about the error.
	Reason string `json:"reason"`
	// The specific user onboarding requirement field (in the requirements hash) that needs to be resolved.
	Requirement string `json:"requirement"`
}
type AccountFutureRequirements struct {
	// Fields that are due and can be resolved by providing the corresponding alternative fields instead. Many alternatives can list the same `original_fields_due`, and any of these alternatives can serve as a pathway for attempting to resolve the fields again. Re-providing `original_fields_due` also serves as a pathway for attempting to resolve the fields again.
	Alternatives []*AccountFutureRequirementsAlternative `json:"alternatives"`
	// Date on which `future_requirements` becomes the main `requirements` hash and `future_requirements` becomes empty. After the transition, `currently_due` requirements may immediately become `past_due`, but the account may also be given a grace period depending on its enablement state prior to transitioning.
	CurrentDeadline int64 `json:"current_deadline"`
	// Fields that need to be resolved to keep the account enabled. If not resolved by `future_requirements[current_deadline]`, these fields will transition to the main `requirements` hash.
	CurrentlyDue []string `json:"currently_due"`
	// This is typed as an enum for consistency with `requirements.disabled_reason`.
	DisabledReason AccountFutureRequirementsDisabledReason `json:"disabled_reason"`
	// Fields that are `currently_due` and need to be collected again because validation or verification failed.
	Errors []*AccountFutureRequirementsError `json:"errors"`
	// Fields you must collect when all thresholds are reached. As they become required, they appear in `currently_due` as well.
	EventuallyDue []string `json:"eventually_due"`
	// Fields that haven't been resolved by `requirements.current_deadline`. These fields need to be resolved to enable the capability on the account. `future_requirements.past_due` is a subset of `requirements.past_due`.
	PastDue []string `json:"past_due"`
	// Fields that are being reviewed, or might become required depending on the results of a review. If the review fails, these fields can move to `eventually_due`, `currently_due`, `past_due` or `alternatives`. Fields might appear in `eventually_due`, `currently_due`, `past_due` or `alternatives` and in `pending_verification` if one verification fails but another is still pending.
	PendingVerification []string `json:"pending_verification"`
}

// The groups associated with the account.
type AccountGroups struct {
	// The group the account is in to determine their payments pricing, and null if the account is on customized pricing. [See the Platform pricing tool documentation](https://docs.stripe.com/connect/platform-pricing-tools) for details.
	PaymentsPricing string `json:"payments_pricing"`
}

// Fields that are due and can be resolved by providing the corresponding alternative fields instead. Many alternatives can list the same `original_fields_due`, and any of these alternatives can serve as a pathway for attempting to resolve the fields again. Re-providing `original_fields_due` also serves as a pathway for attempting to resolve the fields again.
type AccountRequirementsAlternative struct {
	// Fields that can be provided to resolve all fields in `original_fields_due`.
	AlternativeFieldsDue []string `json:"alternative_fields_due"`
	// Fields that are due and can be resolved by providing all fields in `alternative_fields_due`.
	OriginalFieldsDue []string `json:"original_fields_due"`
}
type AccountRequirementsErrorDetails struct {
	// The rejection code as received from our payment method partner.
	PartnerRejectionCode string `json:"partner_rejection_code,omitempty"`
}

// Fields that are `currently_due` and need to be collected again because validation or verification failed.
type AccountRequirementsError struct {
	// The code for the type of error.
	Code    string                           `json:"code"`
	Details *AccountRequirementsErrorDetails `json:"details,omitempty"`
	// An informative message that indicates the error type and provides additional details about the error.
	Reason string `json:"reason"`
	// The specific user onboarding requirement field (in the requirements hash) that needs to be resolved.
	Requirement string `json:"requirement"`
}
type AccountRequirements struct {
	// Fields that are due and can be resolved by providing the corresponding alternative fields instead. Many alternatives can list the same `original_fields_due`, and any of these alternatives can serve as a pathway for attempting to resolve the fields again. Re-providing `original_fields_due` also serves as a pathway for attempting to resolve the fields again.
	Alternatives []*AccountRequirementsAlternative `json:"alternatives"`
	// Date by which the fields in `currently_due` must be collected to keep the account enabled. These fields may disable the account sooner if the next threshold is reached before they are collected.
	CurrentDeadline int64 `json:"current_deadline"`
	// Fields that need to be resolved to keep the account enabled. If not resolved by `current_deadline`, these fields will appear in `past_due` as well, and the account will be disabled.
	CurrentlyDue []string `json:"currently_due"`
	// If the account is disabled, this enum describes why. [Learn more about handling verification issues](https://docs.stripe.com/connect/handling-api-verification).
	DisabledReason AccountRequirementsDisabledReason `json:"disabled_reason"`
	// Fields that are `currently_due` and need to be collected again because validation or verification failed.
	Errors []*AccountRequirementsError `json:"errors"`
	// Fields you must collect when all thresholds are reached. As they become required, they appear in `currently_due` as well, and `current_deadline` becomes set.
	EventuallyDue []string `json:"eventually_due"`
	// Fields that haven't been resolved by `current_deadline`. These fields need to be resolved to enable the account.
	PastDue []string `json:"past_due"`
	// Fields that are being reviewed, or might become required depending on the results of a review. If the review fails, these fields can move to `eventually_due`, `currently_due`, `past_due` or `alternatives`. Fields might appear in `eventually_due`, `currently_due`, `past_due` or `alternatives` and in `pending_verification` if one verification fails but another is still pending.
	PendingVerification []string `json:"pending_verification"`
}
type AccountRiskControlsCharges struct {
	// Whether a pause of the risk control has been requested.
	PauseRequested bool `json:"pause_requested"`
}
type AccountRiskControlsPayouts struct {
	// Whether a pause of the risk control has been requested.
	PauseRequested bool `json:"pause_requested"`
}
type AccountRiskControls struct {
	Charges *AccountRiskControlsCharges `json:"charges"`
	Payouts *AccountRiskControlsPayouts `json:"payouts"`
	// Represents the rejected reason of the account. Empty if account is not rejected, or rejected by Stripe. Please see [this page for more details](https://docs.stripe.com/connect/)
	RejectedReason AccountRiskControlsRejectedReason `json:"rejected_reason,omitempty"`
}
type AccountSettingsBACSDebitPayments struct {
	// The Bacs Direct Debit display name for this account. For payments made with Bacs Direct Debit, this name appears on the mandate as the statement descriptor. Mobile banking apps display it as the name of the business. To use custom branding, set the Bacs Direct Debit Display Name during or right after creation. Custom branding incurs an additional monthly fee for the platform. The fee appears 5 business days after requesting Bacs. If you don't set the display name before requesting Bacs capability, it's automatically set as "Stripe" and the account is onboarded to Stripe branding, which is free.
	DisplayName string `json:"display_name"`
	// The Bacs Direct Debit Service user number for this account. For payments made with Bacs Direct Debit, this number is a unique identifier of the account with our banking partners.
	ServiceUserNumber string `json:"service_user_number"`
}
type AccountSettingsBankBcaOnboarding struct {
	// Bank BCA business account holder name.
	AccountHolderName string `json:"account_holder_name,omitempty"`
	// Bank BCA business account number.
	BusinessAccountNumber string `json:"business_account_number,omitempty"`
}
type AccountSettingsBranding struct {
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) An icon for the account. Must be square and at least 128px x 128px.
	Icon *File `json:"icon"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) A logo for the account that will be used in Checkout instead of the icon and without the account's name next to it if provided. Must be at least 128px x 128px.
	Logo *File `json:"logo"`
	// A CSS hex color value representing the primary branding color for this account
	PrimaryColor string `json:"primary_color"`
	// A CSS hex color value representing the secondary branding color for this account
	SecondaryColor string `json:"secondary_color"`
}
type AccountSettingsCapital struct {
	// The payout destinations allowed for Capital financing payouts.
	AllowedPayoutDestinations []string `json:"allowed_payout_destinations,omitempty"`
	// The payout destinations excluded from Capital financing payouts.
	ExcludedPayoutDestinations []string `json:"excluded_payout_destinations,omitempty"`
}
type AccountSettingsCardIssuingTOSAcceptance struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date int64 `json:"date"`
	// The IP address from which the account representative accepted the service agreement.
	IP string `json:"ip"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent string `json:"user_agent,omitempty"`
}
type AccountSettingsCardIssuing struct {
	TOSAcceptance *AccountSettingsCardIssuingTOSAcceptance `json:"tos_acceptance,omitempty"`
}
type AccountSettingsCardPaymentsDeclineOn struct {
	// Whether Stripe automatically declines charges with an incorrect ZIP or postal code. This setting only applies when a ZIP or postal code is provided and they fail bank verification.
	AVSFailure bool `json:"avs_failure"`
	// Whether Stripe automatically declines charges with an incorrect CVC. This setting only applies when a CVC is provided and it fails bank verification.
	CVCFailure bool `json:"cvc_failure"`
}
type AccountSettingsCardPayments struct {
	DeclineOn *AccountSettingsCardPaymentsDeclineOn `json:"decline_on,omitempty"`
	// The default text that appears on credit card statements when a charge is made. This field prefixes any dynamic `statement_descriptor` specified on the charge. `statement_descriptor_prefix` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefix string `json:"statement_descriptor_prefix"`
	// The Kana variation of the default text that appears on credit card statements when a charge is made (Japan only). This field prefixes any dynamic `statement_descriptor_suffix_kana` specified on the charge. `statement_descriptor_prefix_kana` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefixKana string `json:"statement_descriptor_prefix_kana"`
	// The Kanji variation of the default text that appears on credit card statements when a charge is made (Japan only). This field prefixes any dynamic `statement_descriptor_suffix_kanji` specified on the charge. `statement_descriptor_prefix_kanji` is useful for maximizing descriptor space for the dynamic portion.
	StatementDescriptorPrefixKanji string `json:"statement_descriptor_prefix_kanji"`
}
type AccountSettingsDashboard struct {
	// The display name for this account. This is used on the Stripe Dashboard to differentiate between accounts.
	DisplayName string `json:"display_name"`
	// The timezone used in the Stripe Dashboard for this account. A list of possible time zone values is maintained at the [IANA Time Zone Database](http://www.iana.org/time-zones).
	Timezone string `json:"timezone"`
}
type AccountSettingsInvoices struct {
	// The list of default Account Tax IDs to automatically include on invoices. Account Tax IDs get added when an invoice is finalized.
	DefaultAccountTaxIDs []*TaxID `json:"default_account_tax_ids"`
	// Whether to save the payment method after a payment is completed for a one-time invoice or a subscription invoice when the customer already has a default payment method on the hosted invoice page.
	HostedPaymentMethodSave AccountSettingsInvoicesHostedPaymentMethodSave `json:"hosted_payment_method_save"`
}
type AccountSettingsPayments struct {
	// When enabled, the customer of this Account will receive an email receipt when their payment is successful. If this parameter is not set, the default value is `false`.
	EmailCustomersOnSuccessfulPayment bool `json:"email_customers_on_successful_payment,omitempty"`
	// The default text that appears on credit card statements when a charge is made. This field prefixes any dynamic `statement_descriptor` specified on the charge.
	StatementDescriptor string `json:"statement_descriptor"`
	// The Kana variation of `statement_descriptor` used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorKana string `json:"statement_descriptor_kana"`
	// The Kanji variation of `statement_descriptor` used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorKanji string `json:"statement_descriptor_kanji"`
	// The Kana variation of `statement_descriptor_prefix` used for card charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorPrefixKana string `json:"statement_descriptor_prefix_kana"`
	// The Kanji variation of `statement_descriptor_prefix` used for card charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	StatementDescriptorPrefixKanji string `json:"statement_descriptor_prefix_kanji"`
}
type AccountSettingsPayoutsSchedule struct {
	// The number of days charges for the account will be held before being paid out.
	DelayDays int64 `json:"delay_days"`
	// How frequently funds will be paid out. One of `manual` (payouts only created via API call), `daily`, `weekly`, or `monthly`.
	Interval AccountSettingsPayoutsScheduleInterval `json:"interval"`
	// The day of the month funds will be paid out. Only shown if `interval` is monthly. Payouts scheduled between the 29th and 31st of the month are sent on the last day of shorter months.
	MonthlyAnchor int64 `json:"monthly_anchor,omitempty"`
	// The days of the month funds will be paid out. Only shown if `interval` is monthly. Payouts scheduled between the 29th and 31st of the month are sent on the last day of shorter months.
	MonthlyPayoutDays []int64 `json:"monthly_payout_days,omitempty"`
	// The day of the week funds will be paid out, of the style 'monday', 'tuesday', etc. Only shown if `interval` is weekly.
	WeeklyAnchor string `json:"weekly_anchor,omitempty"`
	// The days of the week when available funds are paid out, specified as an array, for example, [`monday`, `tuesday`]. Only shown if `interval` is weekly.
	WeeklyPayoutDays []AccountSettingsPayoutsScheduleWeeklyPayoutDay `json:"weekly_payout_days,omitempty"`
}
type AccountSettingsPayouts struct {
	// A Boolean indicating if Stripe should try to reclaim negative balances from an attached bank account. See [Understanding Connect account balances](https://docs.stripe.com/connect/account-balances) for details. The default value is `false` when [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts, otherwise `true`.
	DebitNegativeBalances bool                            `json:"debit_negative_balances"`
	Schedule              *AccountSettingsPayoutsSchedule `json:"schedule"`
	// The text that appears on the bank account statement for payouts. If not set, this defaults to the platform's bank descriptor as set in the Dashboard.
	StatementDescriptor string `json:"statement_descriptor"`
}
type AccountSettingsPaypayPaymentsSiteAccessible struct{}
type AccountSettingsPaypayPaymentsSiteInDevelopment struct {
	// Field to indicate that the website password has been provided.
	PasswordProvided bool `json:"password_provided,omitempty"`
	// The username needed to access your business's website.
	Username string `json:"username"`
}
type AccountSettingsPaypayPaymentsSiteRestricted struct {
	// File explaining the payment flow for your business.
	PaymentFlowFile string `json:"payment_flow_file"`
}
type AccountSettingsPaypayPaymentsSite struct {
	Accessible    *AccountSettingsPaypayPaymentsSiteAccessible    `json:"accessible,omitempty"`
	InDevelopment *AccountSettingsPaypayPaymentsSiteInDevelopment `json:"in_development,omitempty"`
	Restricted    *AccountSettingsPaypayPaymentsSiteRestricted    `json:"restricted,omitempty"`
	// The status of your business's website.
	Type AccountSettingsPaypayPaymentsSiteType `json:"type,omitempty"`
}
type AccountSettingsPaypayPayments struct {
	// Additional files that are required to support the onboarding process of your business.
	AdditionalFiles []string `json:"additional_files,omitempty"`
	// The type of goods your business sells. Use `digital_content` if you sell digital content. Use `other` for all other types of goods or services.
	GoodsType AccountSettingsPaypayPaymentsGoodsType `json:"goods_type,omitempty"`
	Site      *AccountSettingsPaypayPaymentsSite     `json:"site,omitempty"`
}
type AccountSettingsSEPADebitPayments struct {
	// SEPA creditor identifier that identifies the company making the payment.
	CreditorID string `json:"creditor_id,omitempty"`
}
type AccountSettingsSmartDisputesAutoRespond struct {
	// The preference setting for auto-respond. Can be 'on', 'off', or 'inherit'.
	Preference AccountSettingsSmartDisputesAutoRespondPreference `json:"preference"`
	// The effective value for auto-respond. Can be 'on' or 'off'.
	Value AccountSettingsSmartDisputesAutoRespondValue `json:"value"`
}
type AccountSettingsSmartDisputes struct {
	AutoRespond *AccountSettingsSmartDisputesAutoRespond `json:"auto_respond"`
}
type AccountSettingsTaxForms struct {
	// Whether the account opted out of receiving their tax forms by postal delivery.
	ConsentedToPaperlessDelivery bool `json:"consented_to_paperless_delivery"`
}
type AccountSettingsTreasuryTOSAcceptance struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date int64 `json:"date"`
	// The IP address from which the account representative accepted the service agreement.
	IP string `json:"ip"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent string `json:"user_agent,omitempty"`
}
type AccountSettingsTreasury struct {
	TOSAcceptance *AccountSettingsTreasuryTOSAcceptance `json:"tos_acceptance,omitempty"`
}
type AccountSettingsWeChatPayMobileWebPayments struct {
	// The domains of the user's mobile web checkout pages for WeChat Pay payments.
	Domains []string `json:"domains,omitempty"`
}

// Options for customizing how the account functions within Stripe.
type AccountSettings struct {
	BACSDebitPayments          *AccountSettingsBACSDebitPayments          `json:"bacs_debit_payments,omitempty"`
	BankBcaOnboarding          *AccountSettingsBankBcaOnboarding          `json:"bank_bca_onboarding,omitempty"`
	Branding                   *AccountSettingsBranding                   `json:"branding"`
	Capital                    *AccountSettingsCapital                    `json:"capital,omitempty"`
	CardIssuing                *AccountSettingsCardIssuing                `json:"card_issuing,omitempty"`
	CardPayments               *AccountSettingsCardPayments               `json:"card_payments"`
	Dashboard                  *AccountSettingsDashboard                  `json:"dashboard"`
	Invoices                   *AccountSettingsInvoices                   `json:"invoices,omitempty"`
	Payments                   *AccountSettingsPayments                   `json:"payments"`
	Payouts                    *AccountSettingsPayouts                    `json:"payouts,omitempty"`
	PaypayPayments             *AccountSettingsPaypayPayments             `json:"paypay_payments,omitempty"`
	SEPADebitPayments          *AccountSettingsSEPADebitPayments          `json:"sepa_debit_payments,omitempty"`
	SmartDisputes              *AccountSettingsSmartDisputes              `json:"smart_disputes,omitempty"`
	TaxForms                   *AccountSettingsTaxForms                   `json:"tax_forms,omitempty"`
	Treasury                   *AccountSettingsTreasury                   `json:"treasury,omitempty"`
	WeChatPayMobileWebPayments *AccountSettingsWeChatPayMobileWebPayments `json:"wechat_pay_mobile_web_payments,omitempty"`
}
type AccountTOSAcceptance struct {
	// The Unix timestamp marking when the account representative accepted their service agreement
	Date int64 `json:"date,omitempty"`
	// The IP address from which the account representative accepted their service agreement
	IP string `json:"ip,omitempty"`
	// The user's service agreement type
	ServiceAgreement AccountTOSAcceptanceServiceAgreement `json:"service_agreement,omitempty"`
	// The user agent of the browser from which the account representative accepted their service agreement
	UserAgent string `json:"user_agent,omitempty"`
}

// For new integrations, we recommend using the [Accounts v2 API](https://docs.stripe.com/api/v2/core/accounts), in place of /v1/accounts and /v1/customers to represent a user.
//
// This is an object representing a Stripe account. You can retrieve it to see
// properties on the account like whether the account is enabled to make live charges
// or receive payouts. Connect platforms can also retrieve a connected account to see
// its current requirements.
//
// For accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection)
// is `application`, which includes Custom accounts, the properties below are always
// returned.
//
// For accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection)
// is `stripe`, which includes Standard and Express accounts, some properties are only returned
// until you create an [Account Link](https://docs.stripe.com/api/account_links) or [Account Session](https://docs.stripe.com/api/account_sessions)
// to start Connect Onboarding. Learn about the [differences between accounts](https://docs.stripe.com/connect/accounts).
type Account struct {
	APIResource
	// Business information about the account.
	BusinessProfile *AccountBusinessProfile `json:"business_profile,omitempty"`
	// The business type.
	BusinessType AccountBusinessType  `json:"business_type,omitempty"`
	Capabilities *AccountCapabilities `json:"capabilities,omitempty"`
	// Whether the account can process charges.
	ChargesEnabled bool               `json:"charges_enabled,omitempty"`
	Company        *AccountCompany    `json:"company,omitempty"`
	Controller     *AccountController `json:"controller,omitempty"`
	// The account's country.
	Country string `json:"country,omitempty"`
	// Time at which the account was connected. Measured in seconds since the Unix epoch.
	Created int64 `json:"created,omitempty"`
	// Three-letter ISO currency code representing the default currency for the account. This must be a currency that [Stripe supports in the account's country](https://stripe.com/docs/payouts).
	DefaultCurrency Currency `json:"default_currency,omitempty"`
	Deleted         bool     `json:"deleted,omitempty"`
	// Whether account details have been submitted. Accounts with Stripe Dashboard access, which includes Standard accounts, cannot receive payouts before this is true. Accounts where this is false should be directed to [an onboarding flow](https://docs.stripe.com/connect/onboarding) to finish submitting account details.
	DetailsSubmitted bool `json:"details_submitted,omitempty"`
	// An email address associated with the account. It's not used for authentication and Stripe doesn't market to this field without explicit approval from the platform.
	Email string `json:"email,omitempty"`
	// External accounts (bank accounts and debit cards) currently attached to this account. External accounts are only returned for requests where `controller[is_controller]` is true.
	ExternalAccounts   *AccountExternalAccountList `json:"external_accounts,omitempty"`
	FutureRequirements *AccountFutureRequirements  `json:"future_requirements,omitempty"`
	// The groups associated with the account.
	Groups *AccountGroups `json:"groups,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// This is an object representing a person associated with a Stripe account.
	//
	// A platform can only access a subset of data in a person for an account where [account.controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`, which includes Standard and Express accounts, after creating an Account Link or Account Session to start Connect onboarding.
	//
	// See the [Standard onboarding](https://docs.stripe.com/connect/standard-accounts) or [Express onboarding](https://docs.stripe.com/connect/express-accounts) documentation for information about prefilling information and account onboarding steps. Learn more about [handling identity verification with the API](https://docs.stripe.com/connect/handling-api-verification#person-information).
	Individual *Person `json:"individual,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Whether the funds in this account can be paid out.
	PayoutsEnabled bool                 `json:"payouts_enabled,omitempty"`
	Requirements   *AccountRequirements `json:"requirements,omitempty"`
	RiskControls   *AccountRiskControls `json:"risk_controls,omitempty"`
	// A hash containing information about risk signal collection
	RiskSignals *RiskSignals `json:"risk_signals,omitempty"`
	// Options for customizing how the account functions within Stripe.
	Settings      *AccountSettings      `json:"settings,omitempty"`
	TOSAcceptance *AccountTOSAcceptance `json:"tos_acceptance,omitempty"`
	// The Stripe account type. Can be `standard`, `express`, `custom`, or `none`.
	Type AccountType `json:"type,omitempty"`
}
type AccountExternalAccount struct {
	ID   string                     `json:"id"`
	Type AccountExternalAccountType `json:"object"`

	BankAccount *BankAccount `json:"-"`
	Card        *Card        `json:"-"`
}

// AccountList is a list of Accounts as retrieved from a list endpoint.
type AccountList struct {
	APIResource
	ListMeta
	Data []*Account `json:"data"`
}

// AccountExternalAccountList is a list of external accounts that may be either bank
// accounts or cards.
type AccountExternalAccountList struct {
	APIResource
	ListMeta

	// Values contains any external accounts (bank accounts and/or cards)
	// currently attached to this account.
	Data []*AccountExternalAccount `json:"data"`
}

// UnmarshalJSON handles deserialization of an Account.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (a *Account) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		a.ID = id
		return nil
	}

	type account Account
	var v account
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*a = Account(v)
	return nil
}

// UnmarshalJSON handles deserialization of an AccountExternalAccount.
// This custom unmarshaling is needed because the specific type of
// AccountExternalAccount it refers to is specified in the JSON
func (a *AccountExternalAccount) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		a.ID = id
		return nil
	}

	type accountExternalAccount AccountExternalAccount
	var v accountExternalAccount
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*a = AccountExternalAccount(v)
	var err error

	switch a.Type {
	case AccountExternalAccountTypeBankAccount:
		err = json.Unmarshal(data, &a.BankAccount)
	case AccountExternalAccountTypeCard:
		err = json.Unmarshal(data, &a.Card)
	}
	return err
}
