package stripe

import (
	"encoding/json"
	"net/http"
)

// errorEnums: The beginning of the section generated from our OpenAPI spec
type InvalidPaymentMethodInvalidParam string

// List of values that InvalidPaymentMethodInvalidParam can take
const (
	InvalidPaymentMethodInvalidParamAccountNumber        InvalidPaymentMethodInvalidParam = "account_number"
	InvalidPaymentMethodInvalidParamCurrency             InvalidPaymentMethodInvalidParam = "currency"
	InvalidPaymentMethodInvalidParamFedwireRoutingNumber InvalidPaymentMethodInvalidParam = "fedwire_routing_number"
	InvalidPaymentMethodInvalidParamRoutingNumber        InvalidPaymentMethodInvalidParam = "routing_number"
)

// Closed Enum. The field that already exists on the resource.
type InvalidVaultedCredentialInvalidParam string

// List of values that InvalidVaultedCredentialInvalidParam can take
const (
	InvalidVaultedCredentialInvalidParamAccountNumber InvalidVaultedCredentialInvalidParam = "account_number"
	InvalidVaultedCredentialInvalidParamCurrency      InvalidVaultedCredentialInvalidParam = "currency"
	InvalidVaultedCredentialInvalidParamIBAN          InvalidVaultedCredentialInvalidParam = "iban"
	InvalidVaultedCredentialInvalidParamSortCode      InvalidVaultedCredentialInvalidParam = "sort_code"
)

// Closed Enum. The verification status of the bank account associated with this error.
type VerificationAttemptFailedVerificationStatus string

// List of values that VerificationAttemptFailedVerificationStatus can take
const (
	VerificationAttemptFailedVerificationStatusAwaitingVerification VerificationAttemptFailedVerificationStatus = "awaiting_verification"
	VerificationAttemptFailedVerificationStatusUnverified           VerificationAttemptFailedVerificationStatus = "unverified"
	VerificationAttemptFailedVerificationStatusVerificationFailed   VerificationAttemptFailedVerificationStatus = "verification_failed"
	VerificationAttemptFailedVerificationStatusVerified             VerificationAttemptFailedVerificationStatus = "verified"
)

// Closed Enum. The verification status of the bank account associated with this error.
type VerificationExpiredVerificationStatus string

// List of values that VerificationExpiredVerificationStatus can take
const (
	VerificationExpiredVerificationStatusAwaitingVerification VerificationExpiredVerificationStatus = "awaiting_verification"
	VerificationExpiredVerificationStatusUnverified           VerificationExpiredVerificationStatus = "unverified"
	VerificationExpiredVerificationStatusVerificationFailed   VerificationExpiredVerificationStatus = "verification_failed"
	VerificationExpiredVerificationStatusVerified             VerificationExpiredVerificationStatus = "verified"
)

// Closed Enum. The verification status of the bank account associated with this error.
type VerificationNotInitiatedVerificationStatus string

// List of values that VerificationNotInitiatedVerificationStatus can take
const (
	VerificationNotInitiatedVerificationStatusAwaitingVerification VerificationNotInitiatedVerificationStatus = "awaiting_verification"
	VerificationNotInitiatedVerificationStatusUnverified           VerificationNotInitiatedVerificationStatus = "unverified"
	VerificationNotInitiatedVerificationStatusVerificationFailed   VerificationNotInitiatedVerificationStatus = "verification_failed"
	VerificationNotInitiatedVerificationStatusVerified             VerificationNotInitiatedVerificationStatus = "verified"
)

// errorEnums: The end of the section generated from our OpenAPI spec

// ErrorType is the list of allowed values for the error's type.
type ErrorType string

// List of values that ErrorType can take.
// errorTypes: The beginning of the section generated from our OpenAPI spec
const (
	ErrorTypeAPI            ErrorType = "api_error"
	ErrorTypeCard           ErrorType = "card_error"
	ErrorTypeIdempotency    ErrorType = "idempotency_error"
	ErrorTypeInvalidRequest ErrorType = "invalid_request_error"

	// V2 error types
	ErrorTypeAlreadyCanceled               ErrorType = "already_canceled"
	ErrorTypeAlreadyExists                 ErrorType = "already_exists"
	ErrorTypeBlockedByStripe               ErrorType = "blocked_by_stripe"
	ErrorTypeCannotProceed                 ErrorType = "cannot_proceed"
	ErrorTypeCapabilityNotEnabled          ErrorType = "capability_not_enabled"
	ErrorTypeControlledByAlternateResource ErrorType = "controlled_by_alternate_resource"
	ErrorTypeFeatureNotEnabled             ErrorType = "feature_not_enabled"
	ErrorTypeFinancialAccountNotOpen       ErrorType = "financial_account_not_open"
	ErrorTypeFxQuoteExpired                ErrorType = "fx_quote_expired"
	ErrorTypeFxQuoteNeedsRefresh           ErrorType = "fx_quote_needs_refresh"
	ErrorTypeInsufficientFunds             ErrorType = "insufficient_funds"
	ErrorTypeInvalidPaymentMethod          ErrorType = "invalid_payment_method"
	ErrorTypeInvalidPayoutMethod           ErrorType = "invalid_payout_method"
	ErrorTypeInvalidVaultedCredential      ErrorType = "invalid_vaulted_credential"
	ErrorTypeMerchantNotGated              ErrorType = "merchant_not_gated"
	ErrorTypeNonZeroBalance                ErrorType = "non_zero_balance"
	ErrorTypeNotCancelable                 ErrorType = "not_cancelable"
	ErrorTypeQuotaExceeded                 ErrorType = "quota_exceeded"
	ErrorTypeRateLimit                     ErrorType = "rate_limit"
	ErrorTypeRecipientNotNotifiable        ErrorType = "recipient_not_notifiable"
	ErrorTypeServiceUnavailable            ErrorType = "service_unavailable"
	ErrorTypeTemporarySessionExpired       ErrorType = "temporary_session_expired"
	ErrorTypeVerificationAttemptFailed     ErrorType = "verification_attempt_failed"
	ErrorTypeVerificationExpired           ErrorType = "verification_expired"
	ErrorTypeVerificationNotInitiated      ErrorType = "verification_not_initiated"
)

// errorTypes: The end of the section generated from our OpenAPI spec

// DeclineCode is the list of reasons provided by card issuers for decline of payment.
type DeclineCode string

// ErrorCode is the list of allowed values for the error's code.
type ErrorCode string

// List of values that ErrorCode can take.
// For descriptions see https://stripe.com/docs/error-codes
// v1ErrorCodes: The beginning of the section generated from our OpenAPI spec
const (
	ErrorCodeACSSDebitSessionIncomplete                                  ErrorCode = "acss_debit_session_incomplete"
	ErrorCodeAPIKeyExpired                                               ErrorCode = "api_key_expired"
	ErrorCodeAccountClosed                                               ErrorCode = "account_closed"
	ErrorCodeAccountCountryInvalidAddress                                ErrorCode = "account_country_invalid_address"
	ErrorCodeAccountErrorCountryChangeRequiresAdditionalSteps            ErrorCode = "account_error_country_change_requires_additional_steps"
	ErrorCodeAccountInformationMismatch                                  ErrorCode = "account_information_mismatch"
	ErrorCodeAccountInvalid                                              ErrorCode = "account_invalid"
	ErrorCodeAccountNumberInvalid                                        ErrorCode = "account_number_invalid"
	ErrorCodeAccountTokenRequiredForV2Account                            ErrorCode = "account_token_required_for_v2_account"
	ErrorCodeActionBlocked                                               ErrorCode = "action_blocked"
	ErrorCodeAlipayUpgradeRequired                                       ErrorCode = "alipay_upgrade_required"
	ErrorCodeAmountTooLarge                                              ErrorCode = "amount_too_large"
	ErrorCodeAmountTooSmall                                              ErrorCode = "amount_too_small"
	ErrorCodeAnomalousMoneyMovementRequest                               ErrorCode = "anomalous_money_movement_request"
	ErrorCodeApplicationFeesNotAllowed                                   ErrorCode = "application_fees_not_allowed"
	ErrorCodeApprovalRequired                                            ErrorCode = "approval_required"
	ErrorCodeAuthenticationFailure                                       ErrorCode = "authentication_failure"
	ErrorCodeAuthenticationRequired                                      ErrorCode = "authentication_required"
	ErrorCodeBalanceInsufficient                                         ErrorCode = "balance_insufficient"
	ErrorCodeBalanceInvalidParameter                                     ErrorCode = "balance_invalid_parameter"
	ErrorCodeBankAccountBadRoutingNumbers                                ErrorCode = "bank_account_bad_routing_numbers"
	ErrorCodeBankAccountDeclined                                         ErrorCode = "bank_account_declined"
	ErrorCodeBankAccountExists                                           ErrorCode = "bank_account_exists"
	ErrorCodeBankAccountRestricted                                       ErrorCode = "bank_account_restricted"
	ErrorCodeBankAccountUnusable                                         ErrorCode = "bank_account_unusable"
	ErrorCodeBankAccountUnverified                                       ErrorCode = "bank_account_unverified"
	ErrorCodeBankAccountVerificationFailed                               ErrorCode = "bank_account_verification_failed"
	ErrorCodeBillingCycleAnchorInvalidTimestamp                          ErrorCode = "billing_cycle_anchor_invalid_timestamp"
	ErrorCodeBillingInvalidMandate                                       ErrorCode = "billing_invalid_mandate"
	ErrorCodeBitcoinUpgradeRequired                                      ErrorCode = "bitcoin_upgrade_required"
	ErrorCodeCapabilityNotActive                                         ErrorCode = "capability_not_active"
	ErrorCodeCaptureChargeAuthorizationExpired                           ErrorCode = "capture_charge_authorization_expired"
	ErrorCodeCaptureUnauthorizedPayment                                  ErrorCode = "capture_unauthorized_payment"
	ErrorCodeCardDeclineRateLimitExceeded                                ErrorCode = "card_decline_rate_limit_exceeded"
	ErrorCodeCardDeclined                                                ErrorCode = "card_declined"
	ErrorCodeCardholderPhoneNumberRequired                               ErrorCode = "cardholder_phone_number_required"
	ErrorCodeChargeAlreadyCaptured                                       ErrorCode = "charge_already_captured"
	ErrorCodeChargeAlreadyRefunded                                       ErrorCode = "charge_already_refunded"
	ErrorCodeChargeDisputed                                              ErrorCode = "charge_disputed"
	ErrorCodeChargeExceedsSourceLimit                                    ErrorCode = "charge_exceeds_source_limit"
	ErrorCodeChargeExceedsTransactionLimit                               ErrorCode = "charge_exceeds_transaction_limit"
	ErrorCodeChargeExpiredForCapture                                     ErrorCode = "charge_expired_for_capture"
	ErrorCodeChargeInvalidParameter                                      ErrorCode = "charge_invalid_parameter"
	ErrorCodeChargeNotRefundable                                         ErrorCode = "charge_not_refundable"
	ErrorCodeClearingCodeUnsupported                                     ErrorCode = "clearing_code_unsupported"
	ErrorCodeCountryCodeInvalid                                          ErrorCode = "country_code_invalid"
	ErrorCodeCountryUnsupported                                          ErrorCode = "country_unsupported"
	ErrorCodeCouponExpired                                               ErrorCode = "coupon_expired"
	ErrorCodeCustomerMaxPaymentMethods                                   ErrorCode = "customer_max_payment_methods"
	ErrorCodeCustomerMaxSubscriptions                                    ErrorCode = "customer_max_subscriptions"
	ErrorCodeCustomerSessionExpired                                      ErrorCode = "customer_session_expired"
	ErrorCodeCustomerTaxLocationInvalid                                  ErrorCode = "customer_tax_location_invalid"
	ErrorCodeDebitNotAuthorized                                          ErrorCode = "debit_not_authorized"
	ErrorCodeDisputeEvidencePageLimitExceeded                            ErrorCode = "dispute_evidence_page_limit_exceeded"
	ErrorCodeEmailInvalid                                                ErrorCode = "email_invalid"
	ErrorCodeExpiredCard                                                 ErrorCode = "expired_card"
	ErrorCodeExpiredPaymentMethod                                        ErrorCode = "expired_payment_method"
	ErrorCodeFailedTaxCalculation                                        ErrorCode = "failed_tax_calculation"
	ErrorCodeFinancialAccountBalanceDoesNotSupportCurrency               ErrorCode = "financial_account_balance_does_not_support_currency"
	ErrorCodeFinancialAccountCapabilityNotEnabled                        ErrorCode = "financial_account_capability_not_enabled"
	ErrorCodeFinancialAccountCapabilityRestricted                        ErrorCode = "financial_account_capability_restricted"
	ErrorCodeFinancialConnectionsAccountInactive                         ErrorCode = "financial_connections_account_inactive"
	ErrorCodeFinancialConnectionsAccountPendingAccountNumbers            ErrorCode = "financial_connections_account_pending_account_numbers"
	ErrorCodeFinancialConnectionsAccountUnavailableAccountNumbers        ErrorCode = "financial_connections_account_unavailable_account_numbers"
	ErrorCodeFinancialConnectionsConsentLocaleInvalid                    ErrorCode = "financial_connections_consent_locale_invalid"
	ErrorCodeFinancialConnectionsConsentLocaleUnsupported                ErrorCode = "financial_connections_consent_locale_unsupported"
	ErrorCodeFinancialConnectionsInstitutionUnavailable                  ErrorCode = "financial_connections_institution_unavailable"
	ErrorCodeFinancialConnectionsNoSuccessfulTransactionRefresh          ErrorCode = "financial_connections_no_successful_transaction_refresh"
	ErrorCodeForwardingAPIInactive                                       ErrorCode = "forwarding_api_inactive"
	ErrorCodeForwardingAPIInvalidParameter                               ErrorCode = "forwarding_api_invalid_parameter"
	ErrorCodeForwardingAPIRetryableUpstreamError                         ErrorCode = "forwarding_api_retryable_upstream_error"
	ErrorCodeForwardingAPIUpstreamConnectionError                        ErrorCode = "forwarding_api_upstream_connection_error"
	ErrorCodeForwardingAPIUpstreamConnectionTimeout                      ErrorCode = "forwarding_api_upstream_connection_timeout"
	ErrorCodeForwardingAPIUpstreamError                                  ErrorCode = "forwarding_api_upstream_error"
	ErrorCodeIdempotencyKeyInUse                                         ErrorCode = "idempotency_key_in_use"
	ErrorCodeInactiveAPIOperationConfirmationRequired                    ErrorCode = "inactive_api_operation_confirmation_required"
	ErrorCodeIncorrectAddress                                            ErrorCode = "incorrect_address"
	ErrorCodeIncorrectCVC                                                ErrorCode = "incorrect_cvc"
	ErrorCodeIncorrectNumber                                             ErrorCode = "incorrect_number"
	ErrorCodeIncorrectPostalCode                                         ErrorCode = "incorrect_postal_code"
	ErrorCodeIncorrectZip                                                ErrorCode = "incorrect_zip"
	ErrorCodeIndiaRecurringPaymentMandateCanceled                        ErrorCode = "india_recurring_payment_mandate_canceled"
	ErrorCodeInstantPayoutsConfigDisabled                                ErrorCode = "instant_payouts_config_disabled"
	ErrorCodeInstantPayoutsCurrencyDisabled                              ErrorCode = "instant_payouts_currency_disabled"
	ErrorCodeInstantPayoutsLimitExceeded                                 ErrorCode = "instant_payouts_limit_exceeded"
	ErrorCodeInstantPayoutsUnsupported                                   ErrorCode = "instant_payouts_unsupported"
	ErrorCodeInsufficientFunds                                           ErrorCode = "insufficient_funds"
	ErrorCodeIntentInvalidState                                          ErrorCode = "intent_invalid_state"
	ErrorCodeIntentVerificationMethodMissing                             ErrorCode = "intent_verification_method_missing"
	ErrorCodeInvalidCVC                                                  ErrorCode = "invalid_cvc"
	ErrorCodeInvalidCanceledSubscriptionFields                           ErrorCode = "invalid_canceled_subscription_fields"
	ErrorCodeInvalidCardType                                             ErrorCode = "invalid_card_type"
	ErrorCodeInvalidCharacters                                           ErrorCode = "invalid_characters"
	ErrorCodeInvalidChargeAmount                                         ErrorCode = "invalid_charge_amount"
	ErrorCodeInvalidExpiryMonth                                          ErrorCode = "invalid_expiry_month"
	ErrorCodeInvalidExpiryYear                                           ErrorCode = "invalid_expiry_year"
	ErrorCodeInvalidMandateReferencePrefixFormat                         ErrorCode = "invalid_mandate_reference_prefix_format"
	ErrorCodeInvalidNumber                                               ErrorCode = "invalid_number"
	ErrorCodeInvalidSourceUsage                                          ErrorCode = "invalid_source_usage"
	ErrorCodeInvalidTaxLocation                                          ErrorCode = "invalid_tax_location"
	ErrorCodeInvoiceNoCustomerLineItems                                  ErrorCode = "invoice_no_customer_line_items"
	ErrorCodeInvoiceNoPaymentMethodTypes                                 ErrorCode = "invoice_no_payment_method_types"
	ErrorCodeInvoiceNoSubscriptionLineItems                              ErrorCode = "invoice_no_subscription_line_items"
	ErrorCodeInvoiceNotEditable                                          ErrorCode = "invoice_not_editable"
	ErrorCodeInvoiceOnBehalfOfNotEditable                                ErrorCode = "invoice_on_behalf_of_not_editable"
	ErrorCodeInvoicePaymentIntentRequiresAction                          ErrorCode = "invoice_payment_intent_requires_action"
	ErrorCodeInvoiceUpcomingNone                                         ErrorCode = "invoice_upcoming_none"
	ErrorCodeLivemodeMismatch                                            ErrorCode = "livemode_mismatch"
	ErrorCodeLockTimeout                                                 ErrorCode = "lock_timeout"
	ErrorCodeMissing                                                     ErrorCode = "missing"
	ErrorCodeNoAccount                                                   ErrorCode = "no_account"
	ErrorCodeNotAllowedOnStandardAccount                                 ErrorCode = "not_allowed_on_standard_account"
	ErrorCodeOutOfInventory                                              ErrorCode = "out_of_inventory"
	ErrorCodeOwnershipDeclarationNotAllowed                              ErrorCode = "ownership_declaration_not_allowed"
	ErrorCodeParameterInvalidEmpty                                       ErrorCode = "parameter_invalid_empty"
	ErrorCodeParameterInvalidInteger                                     ErrorCode = "parameter_invalid_integer"
	ErrorCodeParameterInvalidStringBlank                                 ErrorCode = "parameter_invalid_string_blank"
	ErrorCodeParameterInvalidStringEmpty                                 ErrorCode = "parameter_invalid_string_empty"
	ErrorCodeParameterMissing                                            ErrorCode = "parameter_missing"
	ErrorCodeParameterUnknown                                            ErrorCode = "parameter_unknown"
	ErrorCodeParametersExclusive                                         ErrorCode = "parameters_exclusive"
	ErrorCodePaymentEvaluationOnAPIVersionNotSupported                   ErrorCode = "payment_evaluation_on_api_version_not_supported"
	ErrorCodePaymentIntentActionRequired                                 ErrorCode = "payment_intent_action_required"
	ErrorCodePaymentIntentAuthenticationFailure                          ErrorCode = "payment_intent_authentication_failure"
	ErrorCodePaymentIntentIncompatiblePaymentMethod                      ErrorCode = "payment_intent_incompatible_payment_method"
	ErrorCodePaymentIntentInvalidParameter                               ErrorCode = "payment_intent_invalid_parameter"
	ErrorCodePaymentIntentKonbiniRejectedConfirmationNumber              ErrorCode = "payment_intent_konbini_rejected_confirmation_number"
	ErrorCodePaymentIntentMandateInvalid                                 ErrorCode = "payment_intent_mandate_invalid"
	ErrorCodePaymentIntentPaymentAttemptExpired                          ErrorCode = "payment_intent_payment_attempt_expired"
	ErrorCodePaymentIntentPaymentAttemptFailed                           ErrorCode = "payment_intent_payment_attempt_failed"
	ErrorCodePaymentIntentRateLimitExceeded                              ErrorCode = "payment_intent_rate_limit_exceeded"
	ErrorCodePaymentIntentUnexpectedState                                ErrorCode = "payment_intent_unexpected_state"
	ErrorCodePaymentMethodBankAccountAlreadyVerified                     ErrorCode = "payment_method_bank_account_already_verified"
	ErrorCodePaymentMethodBankAccountBlocked                             ErrorCode = "payment_method_bank_account_blocked"
	ErrorCodePaymentMethodBillingDetailsAddressMissing                   ErrorCode = "payment_method_billing_details_address_missing"
	ErrorCodePaymentMethodConfigurationFailures                          ErrorCode = "payment_method_configuration_failures"
	ErrorCodePaymentMethodCurrencyMismatch                               ErrorCode = "payment_method_currency_mismatch"
	ErrorCodePaymentMethodCustomerDecline                                ErrorCode = "payment_method_customer_decline"
	ErrorCodePaymentMethodInvalidParameter                               ErrorCode = "payment_method_invalid_parameter"
	ErrorCodePaymentMethodInvalidParameterTestmode                       ErrorCode = "payment_method_invalid_parameter_testmode"
	ErrorCodePaymentMethodMicrodepositFailed                             ErrorCode = "payment_method_microdeposit_failed"
	ErrorCodePaymentMethodMicrodepositProcessingError                    ErrorCode = "payment_method_microdeposit_processing_error"
	ErrorCodePaymentMethodMicrodepositVerificationAmountsInvalid         ErrorCode = "payment_method_microdeposit_verification_amounts_invalid"
	ErrorCodePaymentMethodMicrodepositVerificationAmountsMismatch        ErrorCode = "payment_method_microdeposit_verification_amounts_mismatch"
	ErrorCodePaymentMethodMicrodepositVerificationAttemptsExceeded       ErrorCode = "payment_method_microdeposit_verification_attempts_exceeded"
	ErrorCodePaymentMethodMicrodepositVerificationDescriptorCodeMismatch ErrorCode = "payment_method_microdeposit_verification_descriptor_code_mismatch"
	ErrorCodePaymentMethodMicrodepositVerificationTimeout                ErrorCode = "payment_method_microdeposit_verification_timeout"
	ErrorCodePaymentMethodNotAvailable                                   ErrorCode = "payment_method_not_available"
	ErrorCodePaymentMethodProviderDecline                                ErrorCode = "payment_method_provider_decline"
	ErrorCodePaymentMethodProviderTimeout                                ErrorCode = "payment_method_provider_timeout"
	ErrorCodePaymentMethodRestricted                                     ErrorCode = "payment_method_restricted"
	ErrorCodePaymentMethodUnactivated                                    ErrorCode = "payment_method_unactivated"
	ErrorCodePaymentMethodUnexpectedState                                ErrorCode = "payment_method_unexpected_state"
	ErrorCodePaymentMethodUnsupportedType                                ErrorCode = "payment_method_unsupported_type"
	ErrorCodePayoutReconciliationNotReady                                ErrorCode = "payout_reconciliation_not_ready"
	ErrorCodePayoutsLimitExceeded                                        ErrorCode = "payouts_limit_exceeded"
	ErrorCodePayoutsNotAllowed                                           ErrorCode = "payouts_not_allowed"
	ErrorCodePlatformAPIKeyExpired                                       ErrorCode = "platform_api_key_expired"
	ErrorCodePlatformAccountRequired                                     ErrorCode = "platform_account_required"
	ErrorCodePostalCodeInvalid                                           ErrorCode = "postal_code_invalid"
	ErrorCodeProcessingError                                             ErrorCode = "processing_error"
	ErrorCodeProductInactive                                             ErrorCode = "product_inactive"
	ErrorCodeProgressiveOnboardingLimitExceeded                          ErrorCode = "progressive_onboarding_limit_exceeded"
	ErrorCodeRateLimit                                                   ErrorCode = "rate_limit"
	ErrorCodeReferToCustomer                                             ErrorCode = "refer_to_customer"
	ErrorCodeRefundDisputedPayment                                       ErrorCode = "refund_disputed_payment"
	ErrorCodeRequestBlocked                                              ErrorCode = "request_blocked"
	ErrorCodeResourceAlreadyExists                                       ErrorCode = "resource_already_exists"
	ErrorCodeResourceMissing                                             ErrorCode = "resource_missing"
	ErrorCodeReturnIntentAlreadyProcessed                                ErrorCode = "return_intent_already_processed"
	ErrorCodeRoutingNumberInvalid                                        ErrorCode = "routing_number_invalid"
	ErrorCodeSEPAUnsupportedAccount                                      ErrorCode = "sepa_unsupported_account"
	ErrorCodeSKUInactive                                                 ErrorCode = "sku_inactive"
	ErrorCodeSecretKeyRequired                                           ErrorCode = "secret_key_required"
	ErrorCodeSensitiveDataAccessExpired                                  ErrorCode = "sensitive_data_access_expired"
	ErrorCodeServicePeriodCouponWithMeteredTieredItemUnsupported         ErrorCode = "service_period_coupon_with_metered_tiered_item_unsupported"
	ErrorCodeSetupAttemptFailed                                          ErrorCode = "setup_attempt_failed"
	ErrorCodeSetupIntentAuthenticationFailure                            ErrorCode = "setup_intent_authentication_failure"
	ErrorCodeSetupIntentInvalidParameter                                 ErrorCode = "setup_intent_invalid_parameter"
	ErrorCodeSetupIntentMandateInvalid                                   ErrorCode = "setup_intent_mandate_invalid"
	ErrorCodeSetupIntentMobileWalletUnsupported                          ErrorCode = "setup_intent_mobile_wallet_unsupported"
	ErrorCodeSetupIntentSetupAttemptExpired                              ErrorCode = "setup_intent_setup_attempt_expired"
	ErrorCodeSetupIntentUnexpectedState                                  ErrorCode = "setup_intent_unexpected_state"
	ErrorCodeShippingAddressInvalid                                      ErrorCode = "shipping_address_invalid"
	ErrorCodeShippingCalculationFailed                                   ErrorCode = "shipping_calculation_failed"
	ErrorCodeSiretInvalid                                                ErrorCode = "siret_invalid"
	ErrorCodeSmartDisputesNotAvailable                                   ErrorCode = "smart_disputes_not_available"
	ErrorCodeStateUnsupported                                            ErrorCode = "state_unsupported"
	ErrorCodeStatusTransitionInvalid                                     ErrorCode = "status_transition_invalid"
	ErrorCodeStorerCapabilityMissing                                     ErrorCode = "storer_capability_missing"
	ErrorCodeStorerCapabilityNotActive                                   ErrorCode = "storer_capability_not_active"
	ErrorCodeStripeTaxInactive                                           ErrorCode = "stripe_tax_inactive"
	ErrorCodeSubscriptionUpdateTrialAfterBillingCycleAnchor              ErrorCode = "subscription_update_trial_after_billing_cycle_anchor"
	ErrorCodeTLSVersionUnsupported                                       ErrorCode = "tls_version_unsupported"
	ErrorCodeTaxIDInvalid                                                ErrorCode = "tax_id_invalid"
	ErrorCodeTaxIDProhibited                                             ErrorCode = "tax_id_prohibited"
	ErrorCodeTaxesCalculationFailed                                      ErrorCode = "taxes_calculation_failed"
	ErrorCodeTerminalLocationCountryUnsupported                          ErrorCode = "terminal_location_country_unsupported"
	ErrorCodeTerminalReaderBusy                                          ErrorCode = "terminal_reader_busy"
	ErrorCodeTerminalReaderCollectedDataInvalid                          ErrorCode = "terminal_reader_collected_data_invalid"
	ErrorCodeTerminalReaderHardwareFault                                 ErrorCode = "terminal_reader_hardware_fault"
	ErrorCodeTerminalReaderInvalidLocationForActivation                  ErrorCode = "terminal_reader_invalid_location_for_activation"
	ErrorCodeTerminalReaderInvalidLocationForPayment                     ErrorCode = "terminal_reader_invalid_location_for_payment"
	ErrorCodeTerminalReaderOffline                                       ErrorCode = "terminal_reader_offline"
	ErrorCodeTerminalReaderTimeout                                       ErrorCode = "terminal_reader_timeout"
	ErrorCodeTestmodeChargesOnly                                         ErrorCode = "testmode_charges_only"
	ErrorCodeThreeDSecureAuthenticationNotSupported                      ErrorCode = "three_d_secure_authentication_not_supported"
	ErrorCodeThreeDSecureAuthenticationUpstreamError                     ErrorCode = "three_d_secure_authentication_upstream_error"
	ErrorCodeTokenAlreadyUsed                                            ErrorCode = "token_already_used"
	ErrorCodeTokenCardNetworkInvalid                                     ErrorCode = "token_card_network_invalid"
	ErrorCodeTokenInUse                                                  ErrorCode = "token_in_use"
	ErrorCodeTransferSourceBalanceParametersMismatch                     ErrorCode = "transfer_source_balance_parameters_mismatch"
	ErrorCodeTransfersNotAllowed                                         ErrorCode = "transfers_not_allowed"
	ErrorCodeURLInvalid                                                  ErrorCode = "url_invalid"
	ErrorCodeV2AccountDisconnectionUnsupported                           ErrorCode = "v2_account_disconnection_unsupported"
	ErrorCodeV2AccountMissingConfiguration                               ErrorCode = "v2_account_missing_configuration"
)

// v1ErrorCodes: The end of the section generated from our OpenAPI spec

// List of DeclineCode values.
// For descriptions see https://stripe.com/docs/declines/codes
const (
	DeclineCodeAuthenticationRequired         DeclineCode = "authentication_required"
	DeclineCodeApproveWithID                  DeclineCode = "approve_with_id"
	DeclineCodeCallIssuer                     DeclineCode = "call_issuer"
	DeclineCodeCardNotSupported               DeclineCode = "card_not_supported"
	DeclineCodeCardVelocityExceeded           DeclineCode = "card_velocity_exceeded"
	DeclineCodeCurrencyNotSupported           DeclineCode = "currency_not_supported"
	DeclineCodeDoNotHonor                     DeclineCode = "do_not_honor"
	DeclineCodeDoNotTryAgain                  DeclineCode = "do_not_try_again"
	DeclineCodeDuplicateTransaction           DeclineCode = "duplicate_transaction"
	DeclineCodeExpiredCard                    DeclineCode = "expired_card"
	DeclineCodeFraudulent                     DeclineCode = "fraudulent"
	DeclineCodeGenericDecline                 DeclineCode = "generic_decline"
	DeclineCodeIncorrectNumber                DeclineCode = "incorrect_number"
	DeclineCodeIncorrectCVC                   DeclineCode = "incorrect_cvc"
	DeclineCodeIncorrectPIN                   DeclineCode = "incorrect_pin"
	DeclineCodeIncorrectZip                   DeclineCode = "incorrect_zip"
	DeclineCodeInsufficientFunds              DeclineCode = "insufficient_funds"
	DeclineCodeInvalidAccount                 DeclineCode = "invalid_account"
	DeclineCodeInvalidAmount                  DeclineCode = "invalid_amount"
	DeclineCodeInvalidCVC                     DeclineCode = "invalid_cvc"
	DeclineCodeInvalidExpiryMonth             DeclineCode = "invalid_expiry_month"
	DeclineCodeInvalidExpiryYear              DeclineCode = "invalid_expiry_year"
	DeclineCodeInvalidNumber                  DeclineCode = "invalid_number"
	DeclineCodeInvalidPIN                     DeclineCode = "invalid_pin"
	DeclineCodeIssuerNotAvailable             DeclineCode = "issuer_not_available"
	DeclineCodeLostCard                       DeclineCode = "lost_card"
	DeclineCodeMerchantBlacklist              DeclineCode = "merchant_blacklist"
	DeclineCodeNewAccountInformationAvailable DeclineCode = "new_account_information_available"
	DeclineCodeNoActionTaken                  DeclineCode = "no_action_taken"
	DeclineCodeNotPermitted                   DeclineCode = "not_permitted"
	DeclineCodeOfflinePINRequired             DeclineCode = "offline_pin_required"
	DeclineCodeOnlineOrOfflinePINRequired     DeclineCode = "online_or_offline_pin_required"
	DeclineCodePickupCard                     DeclineCode = "pickup_card"
	DeclineCodePINTryExceeded                 DeclineCode = "pin_try_exceeded"
	DeclineCodeProcessingError                DeclineCode = "processing_error"
	DeclineCodeReenterTransaction             DeclineCode = "reenter_transaction"
	DeclineCodeRestrictedCard                 DeclineCode = "restricted_card"
	DeclineCodeRevocationOfAllAuthorizations  DeclineCode = "revocation_of_all_authorizations"
	DeclineCodeRevocationOfAuthorization      DeclineCode = "revocation_of_authorization"
	DeclineCodeSecurityViolation              DeclineCode = "security_violation"
	DeclineCodeServiceNotAllowed              DeclineCode = "service_not_allowed"
	DeclineCodeStolenCard                     DeclineCode = "stolen_card"
	DeclineCodeStopPaymentOrder               DeclineCode = "stop_payment_order"
	DeclineCodeTestModeDecline                DeclineCode = "testmode_decline"
	DeclineCodeTransactionNotAllowed          DeclineCode = "transaction_not_allowed"
	DeclineCodeTryAgainLater                  DeclineCode = "try_again_later"
	DeclineCodeWithdrawalCountLimitExceeded   DeclineCode = "withdrawal_count_limit_exceeded"
)

type retrier interface {
	canRetry() bool
}

type redacter interface {
	redact() error
}

// Error is the response returned when a call is unsuccessful.
// For more details see https://stripe.com/docs/api#errors.
type Error struct {
	APIResource

	// errorFields: The beginning of the section generated from our OpenAPI spec
	// For card errors resulting from a card issuer decline, a short string indicating [how to proceed with an error](https://docs.stripe.com/declines/card#retrying-issuer-declines) if they provide one.
	AdviceCode string `json:"advice_code,omitempty"`
	// For card errors, the ID of the failed charge.
	ChargeID string `json:"charge,omitempty"`
	// For some errors that could be handled programmatically, a short string indicating the [error code](https://docs.stripe.com/error-codes) reported.
	Code ErrorCode `json:"code,omitempty"`
	// For card errors resulting from a card issuer decline, a short string indicating the [card issuer's reason for the decline](https://docs.stripe.com/declines#issuer-declines) if they provide one.
	DeclineCode DeclineCode `json:"decline_code,omitempty"`
	// A URL to more information about the [error code](https://docs.stripe.com/error-codes) reported.
	DocURL string `json:"doc_url,omitempty"`
	// The GiftCardOperation object for errors returned on a request involving a GiftCardOperation.
	GiftCardOperation *GiftCardOperation `json:"gift_card_operation,omitempty"`
	// A human-readable message providing more details about the error. For card errors, these messages can be shown to your users.
	Msg string `json:"message,omitempty"`
	// For card errors resulting from a card issuer decline, a 2 digit code which indicates the advice given to merchant by the card network on how to proceed with an error.
	NetworkAdviceCode string `json:"network_advice_code,omitempty"`
	// For payments declined by the network, an alphanumeric code which indicates the reason the payment failed.
	NetworkDeclineCode string `json:"network_decline_code,omitempty"`
	// If the error is parameter-specific, the parameter related to the error. For example, you can use this to display a message near the correct form field.
	Param string `json:"param,omitempty"`
	// The PaymentIntent object for errors returned on a request involving a PaymentIntent.
	PaymentIntent *PaymentIntent `json:"payment_intent,omitempty"`
	// The PaymentMethod object for errors returned on a request involving a PaymentMethod.
	PaymentMethod *PaymentMethod `json:"payment_method,omitempty"`
	// If the error is specific to the type of payment method, the payment method type that had a problem. This field is only populated for invoice-related errors.
	PaymentMethodType PaymentMethodType `json:"payment_method_type,omitempty"`
	// A URL to the request log entry in your dashboard.
	RequestLogURL string `json:"request_log_url,omitempty"`
	// The SetupIntent object for errors returned on a request involving a SetupIntent.
	SetupIntent *SetupIntent `json:"setup_intent,omitempty"`
	// The PaymentSource object for errors returned on a request involving a PaymentSource.
	Source *PaymentSource `json:"source,omitempty"`
	// The type of error returned. One of `api_error`, `card_error`, `idempotency_error`, or `invalid_request_error`
	Type ErrorType `json:"type"`
	// The user message associated with the error.
	UserMessage string `json:"user_message,omitempty"`
	// errorFields: The end of the section generated from our OpenAPI spec

	// Err contains an internal error with an additional level of granularity
	// that can be used in some cases to get more detailed information about
	// what went wrong. For example, Err may hold a CardError that indicates
	// exactly what went wrong during charging a card.
	Err error `json:"-"`

	HTTPStatusCode int    `json:"status,omitempty"`
	DeveloperMsg   string `json:"developer_message,omitempty"`
	RequestID      string `json:"request_id,omitempty"`

	// OAuth specific Error properties. Named OAuthError because of name conflict.
	OAuthError            string `json:"error,omitempty"`
	OAuthErrorDescription string `json:"error_description,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *Error) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// Unwrap returns the wrapped typed error.
func (e *Error) Unwrap() error {
	return e.Err
}

// canRetry implements the retrier interface.
func (e *Error) canRetry() bool {
	if e == nil {
		return false
	}

	// 429 Too Many Requests
	//
	// There are a few different problems that can lead to a 429. The most
	// common is rate limiting, on which we *don't* want to retry because
	// that'd likely contribute to more contention problems. However, some 429s
	// are lock timeouts, which is when a request conflicted with another
	// request or an internal process on some particular object. These 429s are
	// safe to retry.
	if e.HTTPStatusCode == http.StatusTooManyRequests && e.Code == ErrorCodeLockTimeout {
		return true
	}

	return false
}

// redact returns a copy of the error object with sensitive fields replaced with
// a placeholder value. This implements the redacter interface.
func (e *Error) redact() error {
	// Fast path, since this applies to most cases
	if e.PaymentIntent == nil && e.SetupIntent == nil {
		return e
	}
	errCopy := *e
	if e.PaymentIntent != nil {
		pi := *e.PaymentIntent
		errCopy.PaymentIntent = &pi
		errCopy.PaymentIntent.ClientSecret = "REDACTED"
	}
	if e.SetupIntent != nil {
		si := *e.SetupIntent
		errCopy.SetupIntent = &si
		errCopy.SetupIntent.ClientSecret = "REDACTED"
	}
	return &errCopy
}

// APIError is a catch all for any errors not covered by other types (and
// should be extremely uncommon).
type APIError struct {
	stripeErr *Error
}

// Error serializes the error object to JSON and returns it as a string.
func (e *APIError) Error() string {
	return e.stripeErr.Error()
}

// CardError are the most common type of error you should expect to handle.
// They result when the user enters a card that can't be charged for some
// reason.
type CardError struct {
	stripeErr *Error
	// DeclineCode is a code indicating a card issuer's reason for declining a
	// card (if they provided one).
	DeclineCode DeclineCode `json:"decline_code,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *CardError) Error() string {
	return e.stripeErr.Error()
}

// InvalidRequestError is an error that occurs when a request contains invalid
// parameters.
type InvalidRequestError struct {
	stripeErr *Error
}

// Error serializes the error object to JSON and returns it as a string.
func (e *InvalidRequestError) Error() string {
	return e.stripeErr.Error()
}

// IdempotencyError occurs when an Idempotency-Key is re-used on a request
// that does not match the first request's API endpoint and parameters.
type IdempotencyError struct {
	stripeErr *Error
}

// Error serializes the error object to JSON and returns it as a string.
func (e *IdempotencyError) Error() string {
	return e.stripeErr.Error()
}

// errorStructs: The beginning of the section generated from our OpenAPI spec

// AlreadyCanceledError is the Go struct corresponding to the error type "already_canceled".
// Error returned when user tries to cancel an OutboundPayment that was already canceled.
type AlreadyCanceledError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *AlreadyCanceledError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *AlreadyCanceledError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *AlreadyCanceledError) canRetry() bool {
	return false
}

// AlreadyExistsError is the Go struct corresponding to the error type "already_exists".
// The resource already exists.
type AlreadyExistsError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *AlreadyExistsError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *AlreadyExistsError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *AlreadyExistsError) canRetry() bool {
	return false
}

// BlockedByStripeError is the Go struct corresponding to the error type "blocked_by_stripe".
// Returned in cases where the bank account cannot be used due to suspicious activity.
type BlockedByStripeError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *BlockedByStripeError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *BlockedByStripeError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *BlockedByStripeError) canRetry() bool {
	return false
}

// CannotProceedError is the Go struct corresponding to the error type "cannot_proceed".
// Returned when the supplied card brand is not supported for network tokenization.
type CannotProceedError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Reason      string    `json:"reason"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *CannotProceedError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *CannotProceedError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *CannotProceedError) canRetry() bool {
	return false
}

// CapabilityNotEnabledError is the Go struct corresponding to the error type "capability_not_enabled".
// The user attempts to create an outbound flow from a closed Financial Account.
type CapabilityNotEnabledError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *CapabilityNotEnabledError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *CapabilityNotEnabledError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *CapabilityNotEnabledError) canRetry() bool {
	return false
}

// ControlledByAlternateResourceError is the Go struct corresponding to the error type "controlled_by_alternate_resource".
// Returned when the GB Bank Account is controlled by an alternate resource and cannot be archived.
type ControlledByAlternateResourceError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *ControlledByAlternateResourceError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *ControlledByAlternateResourceError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *ControlledByAlternateResourceError) canRetry() bool {
	return false
}

// FeatureNotEnabledError is the Go struct corresponding to the error type "feature_not_enabled".
// The account type can't set custom settlement timing.
type FeatureNotEnabledError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *FeatureNotEnabledError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *FeatureNotEnabledError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *FeatureNotEnabledError) canRetry() bool {
	return false
}

// FinancialAccountNotOpenError is the Go struct corresponding to the error type "financial_account_not_open".
type FinancialAccountNotOpenError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *FinancialAccountNotOpenError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *FinancialAccountNotOpenError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *FinancialAccountNotOpenError) canRetry() bool {
	return false
}

// FxQuoteExpiredError is the Go struct corresponding to the error type "fx_quote_expired".
// The provided FX quote has already expired.
type FxQuoteExpiredError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *FxQuoteExpiredError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *FxQuoteExpiredError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *FxQuoteExpiredError) canRetry() bool {
	return false
}

// FxQuoteNeedsRefreshError is the Go struct corresponding to the error type "fx_quote_needs_refresh".
// Error returned when the FX quote rate lock for a PayoutIntent has expired.
type FxQuoteNeedsRefreshError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *FxQuoteNeedsRefreshError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *FxQuoteNeedsRefreshError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *FxQuoteNeedsRefreshError) canRetry() bool {
	return false
}

// InsufficientFundsError is the Go struct corresponding to the error type "insufficient_funds".
// Error returned when the balance of provided financial account and balance type in the OutboundPayment/OutboundTransfer request does not have enough funds.
type InsufficientFundsError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *InsufficientFundsError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *InsufficientFundsError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *InsufficientFundsError) canRetry() bool {
	return false
}

// InvalidPaymentMethodError is the Go struct corresponding to the error type "invalid_payment_method".
// Returned in cases where the bank account provided is not valid (wrong format of account number
// or a routing number that does not correspond to a banking institution).
type InvalidPaymentMethodError struct {
	APIResource
	Code         string                           `json:"code"`
	DocURL       *string                          `json:"doc_url,omitempty"`
	InvalidParam InvalidPaymentMethodInvalidParam `json:"invalid_param"`
	Message      string                           `json:"message"`
	Type         ErrorType                        `json:"type"`
	UserMessage  *string                          `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *InvalidPaymentMethodError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *InvalidPaymentMethodError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *InvalidPaymentMethodError) canRetry() bool {
	return false
}

// InvalidPayoutMethodError is the Go struct corresponding to the error type "invalid_payout_method".
// Returned in cases where the ID provided doesn't correspond to a valid payout method.
type InvalidPayoutMethodError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *InvalidPayoutMethodError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *InvalidPayoutMethodError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *InvalidPayoutMethodError) canRetry() bool {
	return false
}

// InvalidVaultedCredentialError is the Go struct corresponding to the error type "invalid_vaulted_credential".
// Returned in cases where the bank account provided is not valid (wrong format of account number
// or a routing number that does not correspond to a banking institution).
type InvalidVaultedCredentialError struct {
	APIResource
	Code   string  `json:"code"`
	DocURL *string `json:"doc_url,omitempty"`
	// Closed Enum. The field that already exists on the resource.
	InvalidParam InvalidVaultedCredentialInvalidParam `json:"invalid_param"`
	Message      string                               `json:"message"`
	Type         ErrorType                            `json:"type"`
	UserMessage  *string                              `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *InvalidVaultedCredentialError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *InvalidVaultedCredentialError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *InvalidVaultedCredentialError) canRetry() bool {
	return false
}

// MerchantNotGatedError is the Go struct corresponding to the error type "merchant_not_gated".
// Returned when the account doesn't have permission to create network tokens from raw card details or to generate `dynamic_cvc` cryptograms.
type MerchantNotGatedError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *MerchantNotGatedError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *MerchantNotGatedError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *MerchantNotGatedError) canRetry() bool {
	return false
}

// NonZeroBalanceError is the Go struct corresponding to the error type "non_zero_balance".
// Error thrown if a user tries to close an account that has non-zero balances.
type NonZeroBalanceError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *NonZeroBalanceError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *NonZeroBalanceError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *NonZeroBalanceError) canRetry() bool {
	return false
}

// NotCancelableError is the Go struct corresponding to the error type "not_cancelable".
// Error returned when user tries to cancel an OutboundPayment that is not cancelable.
type NotCancelableError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *NotCancelableError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *NotCancelableError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *NotCancelableError) canRetry() bool {
	return false
}

// QuotaExceededError is the Go struct corresponding to the error type "quota_exceeded".
// Returned when the number of GBBankAccount objects on a given V2 Account has exceeded the limit of 10.
// GBBankAccount objects may be archived with /archive, at which point they will not count against the limit.
// If you are not passing a V2 Account ID in the Stripe-Context header you may receive this error since
// you are creating all your GBBankAccount objects in your own workspace.
type QuotaExceededError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *QuotaExceededError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *QuotaExceededError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *QuotaExceededError) canRetry() bool {
	return false
}

// RateLimitError is the Go struct corresponding to the error type "rate_limit".
// Account cannot exceed a configured concurrency rate limit on updates.
type RateLimitError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *RateLimitError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *RateLimitError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *RateLimitError) canRetry() bool {
	return false
}

// RecipientNotNotifiableError is the Go struct corresponding to the error type "recipient_not_notifiable".
// Error returned when the user enables notifications in the OutboundPayment request, but an email is not set up on the recipient account.
type RecipientNotNotifiableError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *RecipientNotNotifiableError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *RecipientNotNotifiableError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *RecipientNotNotifiableError) canRetry() bool {
	return false
}

// ServiceUnavailableError is the Go struct corresponding to the error type "service_unavailable".
// The FinancialAccount wallet export is temporarily unavailable.
type ServiceUnavailableError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *ServiceUnavailableError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *ServiceUnavailableError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *ServiceUnavailableError) canRetry() bool {
	return false
}

// TemporarySessionExpiredError is the Go struct corresponding to the error type "temporary_session_expired".
// The temporary session token has expired.
type TemporarySessionExpiredError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *TemporarySessionExpiredError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *TemporarySessionExpiredError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *TemporarySessionExpiredError) canRetry() bool {
	return false
}

// VerificationAttemptFailedError is the Go struct corresponding to the error type "verification_attempt_failed".
// Returned when the wrong values were provided to confirm microdeposits.
type VerificationAttemptFailedError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
	// Closed Enum. The verification status of the bank account associated with this error.
	VerificationStatus VerificationAttemptFailedVerificationStatus `json:"verification_status"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *VerificationAttemptFailedError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *VerificationAttemptFailedError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *VerificationAttemptFailedError) canRetry() bool {
	return false
}

// VerificationExpiredError is the Go struct corresponding to the error type "verification_expired".
// Returned when an attempt to confirm microdeposits has failed because too much time has elapsed since the
// microdeposits were sent.
type VerificationExpiredError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
	// Closed Enum. The verification status of the bank account associated with this error.
	VerificationStatus VerificationExpiredVerificationStatus `json:"verification_status"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *VerificationExpiredError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *VerificationExpiredError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *VerificationExpiredError) canRetry() bool {
	return false
}

// VerificationNotInitiatedError is the Go struct corresponding to the error type "verification_not_initiated".
// Returned when an attempt is made to confirm microdeposits before the microdeposits have been sent.
type VerificationNotInitiatedError struct {
	APIResource
	Code        string    `json:"code"`
	DocURL      *string   `json:"doc_url,omitempty"`
	Message     string    `json:"message"`
	Type        ErrorType `json:"type"`
	UserMessage *string   `json:"user_message,omitempty"`
	// Closed Enum. The verification status of the bank account associated with this error.
	VerificationStatus VerificationNotInitiatedVerificationStatus `json:"verification_status"`
}

// Error serializes the error object to JSON and returns it as a string.
func (e *VerificationNotInitiatedError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

// redact implements the redacter interface.
func (e *VerificationNotInitiatedError) redact() error {
	return e
}

// canRetry implements the retrier interface.
func (e *VerificationNotInitiatedError) canRetry() bool {
	return false
}

// errorStructs: The end of the section generated from our OpenAPI spec

// V2RawError is a catch-all for any errors not covered by other types
type V2RawError struct {
	Code        string     `json:"code"`
	Type        *ErrorType `json:"type,omitempty"`
	Message     string     `json:"message"`
	UserMessage *string    `json:"user_message,omitempty"`
	// HTTPStatusCode is the HTTP status code of the response returned by Stripe.
	HTTPStatusCode int `json:"status,omitempty"`
	// RequestID is the ID of the request, as returned by Stripe.
	RequestID string `json:"request_id,omitempty"`
}

func (e *V2RawError) Error() string {
	ret, _ := json.Marshal(e)
	return string(ret)
}

func (e *V2RawError) redact() error {
	return e
}

func (e *V2RawError) canRetry() bool {
	return false
}

// rawError deserializes the outer JSON object returned in an error response
// from the API.
type rawError struct {
	Error *Error `json:"error,omitempty"`
}
