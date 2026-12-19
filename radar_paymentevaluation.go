//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The name verification result.
type RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcome string

// List of values that RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcome can take
const (
	RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcomeFail         RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcome = "fail"
	RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcomeNotProvided  RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcome = "not_provided"
	RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcomePartialMatch RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcome = "partial_match"
	RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcomePass         RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcome = "pass"
	RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcomeUnavailable  RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcome = "unavailable"
)

// Pasted fields from the checkout flow.
type RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedField string

// List of values that RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedField can take
const (
	RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedFieldCVC    RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedField = "cvc"
	RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedFieldExp    RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedField = "exp"
	RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedFieldNumber RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedField = "number"
	RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedFieldOther  RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedField = "other"
	RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedFieldZip    RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedField = "zip"
)

// Reason given by cardholder for dispute.
type RadarPaymentEvaluationEventDisputeOpenedReason string

// List of values that RadarPaymentEvaluationEventDisputeOpenedReason can take
const (
	RadarPaymentEvaluationEventDisputeOpenedReasonAccountNotAvailable  RadarPaymentEvaluationEventDisputeOpenedReason = "account_not_available"
	RadarPaymentEvaluationEventDisputeOpenedReasonCreditNotProcessed   RadarPaymentEvaluationEventDisputeOpenedReason = "credit_not_processed"
	RadarPaymentEvaluationEventDisputeOpenedReasonCustomerInitiated    RadarPaymentEvaluationEventDisputeOpenedReason = "customer_initiated"
	RadarPaymentEvaluationEventDisputeOpenedReasonDuplicate            RadarPaymentEvaluationEventDisputeOpenedReason = "duplicate"
	RadarPaymentEvaluationEventDisputeOpenedReasonFraudulent           RadarPaymentEvaluationEventDisputeOpenedReason = "fraudulent"
	RadarPaymentEvaluationEventDisputeOpenedReasonGeneral              RadarPaymentEvaluationEventDisputeOpenedReason = "general"
	RadarPaymentEvaluationEventDisputeOpenedReasonNoncompliant         RadarPaymentEvaluationEventDisputeOpenedReason = "noncompliant"
	RadarPaymentEvaluationEventDisputeOpenedReasonProductNotReceived   RadarPaymentEvaluationEventDisputeOpenedReason = "product_not_received"
	RadarPaymentEvaluationEventDisputeOpenedReasonProductUnacceptable  RadarPaymentEvaluationEventDisputeOpenedReason = "product_unacceptable"
	RadarPaymentEvaluationEventDisputeOpenedReasonSubscriptionCanceled RadarPaymentEvaluationEventDisputeOpenedReason = "subscription_canceled"
	RadarPaymentEvaluationEventDisputeOpenedReasonUnrecognized         RadarPaymentEvaluationEventDisputeOpenedReason = "unrecognized"
)

// The type of fraud labeled by the issuer.
type RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudType string

// List of values that RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudType can take
const (
	RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudTypeMadeWithLostCard      RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudType = "made_with_lost_card"
	RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudTypeMadeWithStolenCard    RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudType = "made_with_stolen_card"
	RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudTypeOther                 RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudType = "other"
	RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudTypeUnauthorizedUseOfCard RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudType = "unauthorized_use_of_card"
)

// Indicates the reason for the refund.
type RadarPaymentEvaluationEventRefundedReason string

// List of values that RadarPaymentEvaluationEventRefundedReason can take
const (
	RadarPaymentEvaluationEventRefundedReasonDuplicate           RadarPaymentEvaluationEventRefundedReason = "duplicate"
	RadarPaymentEvaluationEventRefundedReasonFraudulent          RadarPaymentEvaluationEventRefundedReason = "fraudulent"
	RadarPaymentEvaluationEventRefundedReasonOther               RadarPaymentEvaluationEventRefundedReason = "other"
	RadarPaymentEvaluationEventRefundedReasonRequestedByCustomer RadarPaymentEvaluationEventRefundedReason = "requested_by_customer"
)

// Indicates the type of event attached to the payment evaluation.
type RadarPaymentEvaluationEventType string

// List of values that RadarPaymentEvaluationEventType can take
const (
	RadarPaymentEvaluationEventTypeDisputeOpened             RadarPaymentEvaluationEventType = "dispute_opened"
	RadarPaymentEvaluationEventTypeEarlyFraudWarningReceived RadarPaymentEvaluationEventType = "early_fraud_warning_received"
	RadarPaymentEvaluationEventTypeRefunded                  RadarPaymentEvaluationEventType = "refunded"
	RadarPaymentEvaluationEventTypeUserInterventionRaised    RadarPaymentEvaluationEventType = "user_intervention_raised"
	RadarPaymentEvaluationEventTypeUserInterventionResolved  RadarPaymentEvaluationEventType = "user_intervention_resolved"
)

// Type of user intervention raised.
type RadarPaymentEvaluationEventUserInterventionRaisedType string

// List of values that RadarPaymentEvaluationEventUserInterventionRaisedType can take
const (
	RadarPaymentEvaluationEventUserInterventionRaisedType3ds     RadarPaymentEvaluationEventUserInterventionRaisedType = "3ds"
	RadarPaymentEvaluationEventUserInterventionRaisedTypeCaptcha RadarPaymentEvaluationEventUserInterventionRaisedType = "captcha"
	RadarPaymentEvaluationEventUserInterventionRaisedTypeCustom  RadarPaymentEvaluationEventUserInterventionRaisedType = "custom"
)

// Result of the intervention if it has been completed.
type RadarPaymentEvaluationEventUserInterventionResolvedOutcome string

// List of values that RadarPaymentEvaluationEventUserInterventionResolvedOutcome can take
const (
	RadarPaymentEvaluationEventUserInterventionResolvedOutcomeAbandoned RadarPaymentEvaluationEventUserInterventionResolvedOutcome = "abandoned"
	RadarPaymentEvaluationEventUserInterventionResolvedOutcomeFailed    RadarPaymentEvaluationEventUserInterventionResolvedOutcome = "failed"
	RadarPaymentEvaluationEventUserInterventionResolvedOutcomePassed    RadarPaymentEvaluationEventUserInterventionResolvedOutcome = "passed"
)

// The reason the payment was blocked by the merchant.
type RadarPaymentEvaluationOutcomeMerchantBlockedReason string

// List of values that RadarPaymentEvaluationOutcomeMerchantBlockedReason can take
const (
	RadarPaymentEvaluationOutcomeMerchantBlockedReasonAuthenticationRequired RadarPaymentEvaluationOutcomeMerchantBlockedReason = "authentication_required"
	RadarPaymentEvaluationOutcomeMerchantBlockedReasonBlockedForFraud        RadarPaymentEvaluationOutcomeMerchantBlockedReason = "blocked_for_fraud"
	RadarPaymentEvaluationOutcomeMerchantBlockedReasonInvalidPayment         RadarPaymentEvaluationOutcomeMerchantBlockedReason = "invalid_payment"
	RadarPaymentEvaluationOutcomeMerchantBlockedReasonOther                  RadarPaymentEvaluationOutcomeMerchantBlockedReason = "other"
)

// Result of the address line 1 check.
type RadarPaymentEvaluationOutcomeRejectedCardAddressLine1Check string

// List of values that RadarPaymentEvaluationOutcomeRejectedCardAddressLine1Check can take
const (
	RadarPaymentEvaluationOutcomeRejectedCardAddressLine1CheckFail        RadarPaymentEvaluationOutcomeRejectedCardAddressLine1Check = "fail"
	RadarPaymentEvaluationOutcomeRejectedCardAddressLine1CheckPass        RadarPaymentEvaluationOutcomeRejectedCardAddressLine1Check = "pass"
	RadarPaymentEvaluationOutcomeRejectedCardAddressLine1CheckUnavailable RadarPaymentEvaluationOutcomeRejectedCardAddressLine1Check = "unavailable"
	RadarPaymentEvaluationOutcomeRejectedCardAddressLine1CheckUnchecked   RadarPaymentEvaluationOutcomeRejectedCardAddressLine1Check = "unchecked"
)

// Indicates whether the cardholder provided a postal code and if it matched the cardholder's billing address.
type RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheck string

// List of values that RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheck can take
const (
	RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheckFail        RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheck = "fail"
	RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheckPass        RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheck = "pass"
	RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheckUnavailable RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheck = "unavailable"
	RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheckUnchecked   RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheck = "unchecked"
)

// Result of the CVC check.
type RadarPaymentEvaluationOutcomeRejectedCardCVCCheck string

// List of values that RadarPaymentEvaluationOutcomeRejectedCardCVCCheck can take
const (
	RadarPaymentEvaluationOutcomeRejectedCardCVCCheckFail        RadarPaymentEvaluationOutcomeRejectedCardCVCCheck = "fail"
	RadarPaymentEvaluationOutcomeRejectedCardCVCCheckPass        RadarPaymentEvaluationOutcomeRejectedCardCVCCheck = "pass"
	RadarPaymentEvaluationOutcomeRejectedCardCVCCheckUnavailable RadarPaymentEvaluationOutcomeRejectedCardCVCCheck = "unavailable"
	RadarPaymentEvaluationOutcomeRejectedCardCVCCheckUnchecked   RadarPaymentEvaluationOutcomeRejectedCardCVCCheck = "unchecked"
)

// Card issuer's reason for the network decline.
type RadarPaymentEvaluationOutcomeRejectedCardReason string

// List of values that RadarPaymentEvaluationOutcomeRejectedCardReason can take
const (
	RadarPaymentEvaluationOutcomeRejectedCardReasonAuthenticationFailed RadarPaymentEvaluationOutcomeRejectedCardReason = "authentication_failed"
	RadarPaymentEvaluationOutcomeRejectedCardReasonDoNotHonor           RadarPaymentEvaluationOutcomeRejectedCardReason = "do_not_honor"
	RadarPaymentEvaluationOutcomeRejectedCardReasonExpired              RadarPaymentEvaluationOutcomeRejectedCardReason = "expired"
	RadarPaymentEvaluationOutcomeRejectedCardReasonIncorrectCVC         RadarPaymentEvaluationOutcomeRejectedCardReason = "incorrect_cvc"
	RadarPaymentEvaluationOutcomeRejectedCardReasonIncorrectNumber      RadarPaymentEvaluationOutcomeRejectedCardReason = "incorrect_number"
	RadarPaymentEvaluationOutcomeRejectedCardReasonIncorrectPostalCode  RadarPaymentEvaluationOutcomeRejectedCardReason = "incorrect_postal_code"
	RadarPaymentEvaluationOutcomeRejectedCardReasonInsufficientFunds    RadarPaymentEvaluationOutcomeRejectedCardReason = "insufficient_funds"
	RadarPaymentEvaluationOutcomeRejectedCardReasonInvalidAccount       RadarPaymentEvaluationOutcomeRejectedCardReason = "invalid_account"
	RadarPaymentEvaluationOutcomeRejectedCardReasonLostCard             RadarPaymentEvaluationOutcomeRejectedCardReason = "lost_card"
	RadarPaymentEvaluationOutcomeRejectedCardReasonOther                RadarPaymentEvaluationOutcomeRejectedCardReason = "other"
	RadarPaymentEvaluationOutcomeRejectedCardReasonProcessingError      RadarPaymentEvaluationOutcomeRejectedCardReason = "processing_error"
	RadarPaymentEvaluationOutcomeRejectedCardReasonReportedStolen       RadarPaymentEvaluationOutcomeRejectedCardReason = "reported_stolen"
	RadarPaymentEvaluationOutcomeRejectedCardReasonTryAgainLater        RadarPaymentEvaluationOutcomeRejectedCardReason = "try_again_later"
)

// Result of the address line 1 check.
type RadarPaymentEvaluationOutcomeSucceededCardAddressLine1Check string

// List of values that RadarPaymentEvaluationOutcomeSucceededCardAddressLine1Check can take
const (
	RadarPaymentEvaluationOutcomeSucceededCardAddressLine1CheckFail        RadarPaymentEvaluationOutcomeSucceededCardAddressLine1Check = "fail"
	RadarPaymentEvaluationOutcomeSucceededCardAddressLine1CheckPass        RadarPaymentEvaluationOutcomeSucceededCardAddressLine1Check = "pass"
	RadarPaymentEvaluationOutcomeSucceededCardAddressLine1CheckUnavailable RadarPaymentEvaluationOutcomeSucceededCardAddressLine1Check = "unavailable"
	RadarPaymentEvaluationOutcomeSucceededCardAddressLine1CheckUnchecked   RadarPaymentEvaluationOutcomeSucceededCardAddressLine1Check = "unchecked"
)

// Indicates whether the cardholder provided a postal code and if it matched the cardholder's billing address.
type RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheck string

// List of values that RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheck can take
const (
	RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheckFail        RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheck = "fail"
	RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheckPass        RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheck = "pass"
	RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheckUnavailable RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheck = "unavailable"
	RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheckUnchecked   RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheck = "unchecked"
)

// Result of the CVC check.
type RadarPaymentEvaluationOutcomeSucceededCardCVCCheck string

// List of values that RadarPaymentEvaluationOutcomeSucceededCardCVCCheck can take
const (
	RadarPaymentEvaluationOutcomeSucceededCardCVCCheckFail        RadarPaymentEvaluationOutcomeSucceededCardCVCCheck = "fail"
	RadarPaymentEvaluationOutcomeSucceededCardCVCCheckPass        RadarPaymentEvaluationOutcomeSucceededCardCVCCheck = "pass"
	RadarPaymentEvaluationOutcomeSucceededCardCVCCheckUnavailable RadarPaymentEvaluationOutcomeSucceededCardCVCCheck = "unavailable"
	RadarPaymentEvaluationOutcomeSucceededCardCVCCheckUnchecked   RadarPaymentEvaluationOutcomeSucceededCardCVCCheck = "unchecked"
)

// Indicates the outcome of the payment evaluation.
type RadarPaymentEvaluationOutcomeType string

// List of values that RadarPaymentEvaluationOutcomeType can take
const (
	RadarPaymentEvaluationOutcomeTypeFailed          RadarPaymentEvaluationOutcomeType = "failed"
	RadarPaymentEvaluationOutcomeTypeMerchantBlocked RadarPaymentEvaluationOutcomeType = "merchant_blocked"
	RadarPaymentEvaluationOutcomeTypeRejected        RadarPaymentEvaluationOutcomeType = "rejected"
	RadarPaymentEvaluationOutcomeTypeRerouted        RadarPaymentEvaluationOutcomeType = "rerouted"
	RadarPaymentEvaluationOutcomeTypeSucceeded       RadarPaymentEvaluationOutcomeType = "succeeded"
)

// Describes the presence of the customer during the payment.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardCustomerPresence string

// List of values that RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardCustomerPresence can take
const (
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardCustomerPresenceOffSession RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardCustomerPresence = "off_session"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardCustomerPresenceOnSession  RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardCustomerPresence = "on_session"
)

// Describes the type of payment.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentType string

// List of values that RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentType can take
const (
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentTypeOneOff         RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentType = "one_off"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentTypeRecurring      RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentType = "recurring"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentTypeSetupOneOff    RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentType = "setup_one_off"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentTypeSetupRecurring RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentType = "setup_recurring"
)

// Describes the type of money movement.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsMoneyMovementType string

// List of values that RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsMoneyMovementType can take
const (
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsMoneyMovementTypeCard          RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsMoneyMovementType = "card"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsMoneyMovementTypeSEPADebit     RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsMoneyMovementType = "sepa_debit"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsMoneyMovementTypeUSBankAccount RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsMoneyMovementType = "us_bank_account"
)

// Describes the presence of the customer during the payment.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitCustomerPresence string

// List of values that RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitCustomerPresence can take
const (
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitCustomerPresenceOffSession RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitCustomerPresence = "off_session"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitCustomerPresenceOnSession  RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitCustomerPresence = "on_session"
)

// Describes whether this payment is one-off or recurring.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitPaymentType string

// List of values that RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitPaymentType can take
const (
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitPaymentTypeOneOff    RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitPaymentType = "one_off"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitPaymentTypeRecurring RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitPaymentType = "recurring"
)

// Describes the presence of the customer during the payment.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountCustomerPresence string

// List of values that RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountCustomerPresence can take
const (
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountCustomerPresenceOffSession RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountCustomerPresence = "off_session"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountCustomerPresenceOnSession  RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountCustomerPresence = "on_session"
)

// Describes the type of US bank account payment.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountPaymentType string

// List of values that RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountPaymentType can take
const (
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountPaymentTypeOneOff    RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountPaymentType = "one_off"
	RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountPaymentTypeRecurring RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountPaymentType = "recurring"
)

// Type of the inline payment method details.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsType string

// List of values that RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsType can take
const (
	RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsTypeCard    RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsType = "card"
	RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsTypeCashApp RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsType = "cashapp"
	RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsTypePaypal  RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsType = "paypal"
)

// Recommended action for this payment based on its evaluated signals and rules.
type RadarPaymentEvaluationRecommendedAction string

// List of values that RadarPaymentEvaluationRecommendedAction can take
const (
	RadarPaymentEvaluationRecommendedActionBlock                    RadarPaymentEvaluationRecommendedAction = "block"
	RadarPaymentEvaluationRecommendedActionContinue                 RadarPaymentEvaluationRecommendedAction = "continue"
	RadarPaymentEvaluationRecommendedActionContinueWithManualReview RadarPaymentEvaluationRecommendedAction = "continue_with_manual_review"
	RadarPaymentEvaluationRecommendedActionRequestThreeDSecure      RadarPaymentEvaluationRecommendedAction = "request_three_d_secure"
	RadarPaymentEvaluationRecommendedActionReroute                  RadarPaymentEvaluationRecommendedAction = "reroute"
)

// The signals requested for this payment evaluation. Only returned when creating a payment evaluation. Includes the default signal list when `requested_signals` is omitted from the request.
type RadarPaymentEvaluationRequestedSignal string

// List of values that RadarPaymentEvaluationRequestedSignal can take
const (
	RadarPaymentEvaluationRequestedSignalBankInitiatedReturn RadarPaymentEvaluationRequestedSignal = "bank_initiated_return"
	RadarPaymentEvaluationRequestedSignalBot                 RadarPaymentEvaluationRequestedSignal = "bot"
	RadarPaymentEvaluationRequestedSignalCardTesting         RadarPaymentEvaluationRequestedSignal = "card_testing"
	RadarPaymentEvaluationRequestedSignalEarlyFraudWarning   RadarPaymentEvaluationRequestedSignal = "early_fraud_warning"
	RadarPaymentEvaluationRequestedSignalFraudulentDispute   RadarPaymentEvaluationRequestedSignal = "fraudulent_dispute"
	RadarPaymentEvaluationRequestedSignalFraudulentPayment   RadarPaymentEvaluationRequestedSignal = "fraudulent_payment"
)

// Card data to report on the Payment Record.
type RadarPaymentEvaluationRulesDependenciesCard string

// List of values that RadarPaymentEvaluationRulesDependenciesCard can take
const (
	RadarPaymentEvaluationRulesDependenciesCardChecks       RadarPaymentEvaluationRulesDependenciesCard = "checks"
	RadarPaymentEvaluationRulesDependenciesCardThreeDSecure RadarPaymentEvaluationRulesDependenciesCard = "three_d_secure"
)

// Whether rule evaluation is final. If `requires_dependencies`, report the data listed in `dependencies` on the Payment Record, then evaluate the Payment Record again.
type RadarPaymentEvaluationRulesStatus string

// List of values that RadarPaymentEvaluationRulesStatus can take
const (
	RadarPaymentEvaluationRulesStatusComplete             RadarPaymentEvaluationRulesStatus = "complete"
	RadarPaymentEvaluationRulesStatusRequiresDependencies RadarPaymentEvaluationRulesStatus = "requires_dependencies"
)

// Risk level of this signal, based on the score.
type RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevel string

// List of values that RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevel can take
const (
	RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevelElevated    RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevel = "elevated"
	RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevelHighest     RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevel = "highest"
	RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevelLow         RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevel = "low"
	RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevelNormal      RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevel = "normal"
	RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevelNotAssessed RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevel = "not_assessed"
	RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevelUnknown     RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevel = "unknown"
)

// Risk level of this signal, based on the score.
type RadarPaymentEvaluationSignalsBotRiskLevel string

// List of values that RadarPaymentEvaluationSignalsBotRiskLevel can take
const (
	RadarPaymentEvaluationSignalsBotRiskLevelElevated    RadarPaymentEvaluationSignalsBotRiskLevel = "elevated"
	RadarPaymentEvaluationSignalsBotRiskLevelHighest     RadarPaymentEvaluationSignalsBotRiskLevel = "highest"
	RadarPaymentEvaluationSignalsBotRiskLevelLow         RadarPaymentEvaluationSignalsBotRiskLevel = "low"
	RadarPaymentEvaluationSignalsBotRiskLevelNormal      RadarPaymentEvaluationSignalsBotRiskLevel = "normal"
	RadarPaymentEvaluationSignalsBotRiskLevelNotAssessed RadarPaymentEvaluationSignalsBotRiskLevel = "not_assessed"
	RadarPaymentEvaluationSignalsBotRiskLevelUnknown     RadarPaymentEvaluationSignalsBotRiskLevel = "unknown"
)

// Risk level of this signal, based on the score.
type RadarPaymentEvaluationSignalsCardTestingRiskLevel string

// List of values that RadarPaymentEvaluationSignalsCardTestingRiskLevel can take
const (
	RadarPaymentEvaluationSignalsCardTestingRiskLevelElevated    RadarPaymentEvaluationSignalsCardTestingRiskLevel = "elevated"
	RadarPaymentEvaluationSignalsCardTestingRiskLevelHighest     RadarPaymentEvaluationSignalsCardTestingRiskLevel = "highest"
	RadarPaymentEvaluationSignalsCardTestingRiskLevelLow         RadarPaymentEvaluationSignalsCardTestingRiskLevel = "low"
	RadarPaymentEvaluationSignalsCardTestingRiskLevelNormal      RadarPaymentEvaluationSignalsCardTestingRiskLevel = "normal"
	RadarPaymentEvaluationSignalsCardTestingRiskLevelNotAssessed RadarPaymentEvaluationSignalsCardTestingRiskLevel = "not_assessed"
	RadarPaymentEvaluationSignalsCardTestingRiskLevelUnknown     RadarPaymentEvaluationSignalsCardTestingRiskLevel = "unknown"
)

// Risk level of this signal, based on the score.
type RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevel string

// List of values that RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevel can take
const (
	RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevelElevated    RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevel = "elevated"
	RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevelHighest     RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevel = "highest"
	RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevelLow         RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevel = "low"
	RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevelNormal      RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevel = "normal"
	RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevelNotAssessed RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevel = "not_assessed"
	RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevelUnknown     RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevel = "unknown"
)

// Risk level of this signal, based on the score.
type RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevel string

// List of values that RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevel can take
const (
	RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevelElevated    RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevel = "elevated"
	RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevelHighest     RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevel = "highest"
	RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevelLow         RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevel = "low"
	RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevelNormal      RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevel = "normal"
	RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevelNotAssessed RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevel = "not_assessed"
	RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevelUnknown     RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevel = "unknown"
)

// Risk level of this signal, based on the score.
type RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevel string

// List of values that RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevel can take
const (
	RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevelElevated    RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevel = "elevated"
	RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevelHighest     RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevel = "highest"
	RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevelLow         RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevel = "low"
	RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevelNormal      RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevel = "normal"
	RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevelNotAssessed RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevel = "not_assessed"
	RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevelUnknown     RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevel = "unknown"
)

// Direct client device attributes such as IP address and user agent. Use this as an alternative to radar_session when a Radar Session isn't available.
type RadarPaymentEvaluationClientDeviceMetadataDetailsDataParams struct {
	// The IP address of the client device.
	IP *string `form:"ip" json:"ip"`
	// Pasted fields from the checkout flow.
	PastedFields []*string `form:"pasted_fields" json:"pasted_fields,omitempty"`
	// The referrer of the client device.
	Referrer *string `form:"referrer" json:"referrer,omitempty"`
	// The time on page in milliseconds.
	TimeOnPageMS *int64 `form:"time_on_page_ms" json:"time_on_page_ms,omitempty"`
	// The user agent of the client device.
	UserAgent *string `form:"user_agent" json:"user_agent"`
}

// Details about the Client Device Metadata to associate with the payment evaluation.
type RadarPaymentEvaluationClientDeviceMetadataDetailsParams struct {
	// Direct client device attributes such as IP address and user agent. Use this as an alternative to radar_session when a Radar Session isn't available.
	Data *RadarPaymentEvaluationClientDeviceMetadataDetailsDataParams `form:"data" json:"data,omitempty"`
	// ID for the Radar Session to associate with the payment evaluation. A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	RadarSession *string `form:"radar_session" json:"radar_session,omitempty"`
}

// Details about the customer associated with the payment evaluation.
type RadarPaymentEvaluationCustomerDetailsParams struct {
	// The ID of the customer associated with the payment evaluation.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The ID of the Account representing the customer associated with the payment evaluation.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// The customer's email address.
	Email *string `form:"email" json:"email,omitempty"`
	// The customer's full name or business name.
	Name *string `form:"name" json:"name,omitempty"`
	// The customer's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Describes card money movement details.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardParams struct {
	// Describes the presence of the customer during the payment.
	CustomerPresence *string `form:"customer_presence" json:"customer_presence,omitempty"`
	// Describes the type of payment.
	PaymentType *string `form:"payment_type" json:"payment_type,omitempty"`
}

// Describes SEPA debit money movement details.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitParams struct {
	// Supply the SEPA Creditor Identifier configured for the intended debit with your selected processor. Obtain it from your processor's SEPA configuration API or onboarding/support information. Do not supply a statement descriptor, IBAN, processor merchant-account ID, or mandate reference. If the creditor identifier is unknown, omit it.
	CreditorID *string `form:"creditor_id" json:"creditor_id,omitempty"`
	// Describes the presence of the customer during the payment.
	CustomerPresence *string `form:"customer_presence" json:"customer_presence,omitempty"`
	// Describes whether this payment is one-off or recurring.
	PaymentType *string `form:"payment_type" json:"payment_type,omitempty"`
}

// Describes US bank account money movement details.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountParams struct {
	// Describes the presence of the customer during the payment.
	CustomerPresence *string `form:"customer_presence" json:"customer_presence,omitempty"`
	// Describes the type of US bank account payment.
	PaymentType *string `form:"payment_type" json:"payment_type,omitempty"`
}

// Details about the payment's customer presence and type.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsParams struct {
	// Describes card money movement details.
	Card *RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardParams `form:"card" json:"card,omitempty"`
	// Describes the type of money movement.
	MoneyMovementType *string `form:"money_movement_type" json:"money_movement_type"`
	// Describes SEPA debit money movement details.
	SEPADebit *RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// Describes US bank account money movement details.
	USBankAccount *RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
}

// Billing information associated with the payment evaluation.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsBillingDetailsParams struct {
	// Billing address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Billing phone number (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Masked/raw PAN card details to use as an alternative to a payment_method token.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsCardParams struct {
	// The CVC of the card.
	CVC *string `form:"cvc" json:"cvc,omitempty"`
	// Two-digit number representing the card's expiration month.
	ExpMonth *int64 `form:"exp_month" json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear *int64 `form:"exp_year" json:"exp_year"`
	// First six digits of the card number.
	First6 *string `form:"first6" json:"first6,omitempty"`
	// Last four digits of the card number.
	Last4 *string `form:"last4" json:"last4,omitempty"`
	// The card number, as a string without any separators.
	Number *string `form:"number" json:"number,omitempty"`
}

// Inline Cash App Pay details.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsCashAppParams struct {
	// A unique and immutable identifier assigned by Cash App to every buyer.
	BuyerID *string `form:"buyer_id" json:"buyer_id"`
	// A public identifier for buyers using Cash App.
	Cashtag *string `form:"cashtag" json:"cashtag,omitempty"`
}

// Inline PayPal details.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsPaypalParams struct {
	// Two-letter ISO code representing the buyer's country.
	Country *string `form:"country" json:"country,omitempty"`
	// PayPal account owner's email.
	PayerEmail *string `form:"payer_email" json:"payer_email"`
	// PayPal account PayerID. This identifier uniquely identifies the PayPal customer.
	PayerID *string `form:"payer_id" json:"payer_id"`
	// PayPal account owner's full name.
	PayerName *string `form:"payer_name" json:"payer_name,omitempty"`
}

// Details about the payment method to use for the payment.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsParams struct {
	// Billing information associated with the payment evaluation.
	BillingDetails *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// Masked/raw PAN card details to use as an alternative to a payment_method token.
	Card *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsCardParams `form:"card" json:"card,omitempty"`
	// Inline Cash App Pay details.
	CashApp *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// ID of the payment method used in this payment evaluation.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// Inline PayPal details.
	Paypal *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// Type of the inline payment method details. Required when `payment_method` is omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Shipping details for the payment evaluation.
type RadarPaymentEvaluationPaymentDetailsShippingDetailsParams struct {
	// Shipping address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Shipping name.
	Name *string `form:"name" json:"name,omitempty"`
	// Shipping phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Details about the payment.
type RadarPaymentEvaluationPaymentDetailsParams struct {
	// The intended amount to collect with this payment. A positive integer representing how much to charge in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal) (for example, 100 cents to charge 1.00 USD or 100 to charge 100 Yen, a zero-decimal currency).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Details about the payment's customer presence and type.
	MoneyMovementDetails *RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsParams `form:"money_movement_details" json:"money_movement_details,omitempty"`
	// Details about the payment method to use for the payment.
	PaymentMethodDetails *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsParams `form:"payment_method_details" json:"payment_method_details"`
	// Shipping details for the payment evaluation.
	ShippingDetails *RadarPaymentEvaluationPaymentDetailsShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	// Payment statement descriptor.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
}

// Request a Radar API fraud risk score from Stripe for a payment before sending it for external processor authorization.
type RadarPaymentEvaluationParams struct {
	Params `form:"*"`
	// Details about the Client Device Metadata to associate with the payment evaluation.
	ClientDeviceMetadataDetails *RadarPaymentEvaluationClientDeviceMetadataDetailsParams `form:"client_device_metadata_details" json:"client_device_metadata_details,omitempty"`
	// Details about the customer associated with the payment evaluation.
	CustomerDetails *RadarPaymentEvaluationCustomerDetailsParams `form:"customer_details" json:"customer_details"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Details about the payment.
	PaymentDetails *RadarPaymentEvaluationPaymentDetailsParams `form:"payment_details" json:"payment_details"`
	// The signals to return in the Payment Evaluation response. Must include `fraudulent_payment`. If omitted, defaults to requesting only `fraudulent_payment`.
	RequestedSignals []*string `form:"requested_signals" json:"requested_signals,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *RadarPaymentEvaluationParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *RadarPaymentEvaluationParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Direct client device attributes such as IP address and user agent. Use this as an alternative to radar_session when a Radar Session isn't available.
type RadarPaymentEvaluationCreateClientDeviceMetadataDetailsDataParams struct {
	// The IP address of the client device.
	IP *string `form:"ip" json:"ip"`
	// Pasted fields from the checkout flow.
	PastedFields []*string `form:"pasted_fields" json:"pasted_fields,omitempty"`
	// The referrer of the client device.
	Referrer *string `form:"referrer" json:"referrer,omitempty"`
	// The time on page in milliseconds.
	TimeOnPageMS *int64 `form:"time_on_page_ms" json:"time_on_page_ms,omitempty"`
	// The user agent of the client device.
	UserAgent *string `form:"user_agent" json:"user_agent"`
}

// Details about the Client Device Metadata to associate with the payment evaluation.
type RadarPaymentEvaluationCreateClientDeviceMetadataDetailsParams struct {
	// Direct client device attributes such as IP address and user agent. Use this as an alternative to radar_session when a Radar Session isn't available.
	Data *RadarPaymentEvaluationCreateClientDeviceMetadataDetailsDataParams `form:"data" json:"data,omitempty"`
	// ID for the Radar Session to associate with the payment evaluation. A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	RadarSession *string `form:"radar_session" json:"radar_session,omitempty"`
}

// Details about the customer associated with the payment evaluation.
type RadarPaymentEvaluationCreateCustomerDetailsParams struct {
	// The ID of the customer associated with the payment evaluation.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The ID of the Account representing the customer associated with the payment evaluation.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// The customer's email address.
	Email *string `form:"email" json:"email,omitempty"`
	// The customer's full name or business name.
	Name *string `form:"name" json:"name,omitempty"`
	// The customer's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Describes card money movement details.
type RadarPaymentEvaluationCreatePaymentDetailsMoneyMovementDetailsCardParams struct {
	// Describes the presence of the customer during the payment.
	CustomerPresence *string `form:"customer_presence" json:"customer_presence,omitempty"`
	// Describes the type of payment.
	PaymentType *string `form:"payment_type" json:"payment_type,omitempty"`
}

// Describes SEPA debit money movement details.
type RadarPaymentEvaluationCreatePaymentDetailsMoneyMovementDetailsSEPADebitParams struct {
	// Supply the SEPA Creditor Identifier configured for the intended debit with your selected processor. Obtain it from your processor's SEPA configuration API or onboarding/support information. Do not supply a statement descriptor, IBAN, processor merchant-account ID, or mandate reference. If the creditor identifier is unknown, omit it.
	CreditorID *string `form:"creditor_id" json:"creditor_id,omitempty"`
	// Describes the presence of the customer during the payment.
	CustomerPresence *string `form:"customer_presence" json:"customer_presence,omitempty"`
	// Describes whether this payment is one-off or recurring.
	PaymentType *string `form:"payment_type" json:"payment_type,omitempty"`
}

// Describes US bank account money movement details.
type RadarPaymentEvaluationCreatePaymentDetailsMoneyMovementDetailsUSBankAccountParams struct {
	// Describes the presence of the customer during the payment.
	CustomerPresence *string `form:"customer_presence" json:"customer_presence,omitempty"`
	// Describes the type of US bank account payment.
	PaymentType *string `form:"payment_type" json:"payment_type,omitempty"`
}

// Details about the payment's customer presence and type.
type RadarPaymentEvaluationCreatePaymentDetailsMoneyMovementDetailsParams struct {
	// Describes card money movement details.
	Card *RadarPaymentEvaluationCreatePaymentDetailsMoneyMovementDetailsCardParams `form:"card" json:"card,omitempty"`
	// Describes the type of money movement.
	MoneyMovementType *string `form:"money_movement_type" json:"money_movement_type"`
	// Describes SEPA debit money movement details.
	SEPADebit *RadarPaymentEvaluationCreatePaymentDetailsMoneyMovementDetailsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// Describes US bank account money movement details.
	USBankAccount *RadarPaymentEvaluationCreatePaymentDetailsMoneyMovementDetailsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
}

// Billing information associated with the payment evaluation.
type RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsBillingDetailsParams struct {
	// Billing address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Billing phone number (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Masked/raw PAN card details to use as an alternative to a payment_method token.
type RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsCardParams struct {
	// The CVC of the card.
	CVC *string `form:"cvc" json:"cvc,omitempty"`
	// Two-digit number representing the card's expiration month.
	ExpMonth *int64 `form:"exp_month" json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear *int64 `form:"exp_year" json:"exp_year"`
	// First six digits of the card number.
	First6 *string `form:"first6" json:"first6,omitempty"`
	// Last four digits of the card number.
	Last4 *string `form:"last4" json:"last4,omitempty"`
	// The card number, as a string without any separators.
	Number *string `form:"number" json:"number,omitempty"`
}

// Inline Cash App Pay details.
type RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsCashAppParams struct {
	// A unique and immutable identifier assigned by Cash App to every buyer.
	BuyerID *string `form:"buyer_id" json:"buyer_id"`
	// A public identifier for buyers using Cash App.
	Cashtag *string `form:"cashtag" json:"cashtag,omitempty"`
}

// Inline PayPal details.
type RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsPaypalParams struct {
	// Two-letter ISO code representing the buyer's country.
	Country *string `form:"country" json:"country,omitempty"`
	// PayPal account owner's email.
	PayerEmail *string `form:"payer_email" json:"payer_email"`
	// PayPal account PayerID. This identifier uniquely identifies the PayPal customer.
	PayerID *string `form:"payer_id" json:"payer_id"`
	// PayPal account owner's full name.
	PayerName *string `form:"payer_name" json:"payer_name,omitempty"`
}

// Details about the payment method to use for the payment.
type RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsParams struct {
	// Billing information associated with the payment evaluation.
	BillingDetails *RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// Masked/raw PAN card details to use as an alternative to a payment_method token.
	Card *RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsCardParams `form:"card" json:"card,omitempty"`
	// Inline Cash App Pay details.
	CashApp *RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// ID of the payment method used in this payment evaluation.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// Inline PayPal details.
	Paypal *RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// Type of the inline payment method details. Required when `payment_method` is omitted.
	Type *string `form:"type" json:"type,omitempty"`
}

// Shipping details for the payment evaluation.
type RadarPaymentEvaluationCreatePaymentDetailsShippingDetailsParams struct {
	// Shipping address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Shipping name.
	Name *string `form:"name" json:"name,omitempty"`
	// Shipping phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Details about the payment.
type RadarPaymentEvaluationCreatePaymentDetailsParams struct {
	// The intended amount to collect with this payment. A positive integer representing how much to charge in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal) (for example, 100 cents to charge 1.00 USD or 100 to charge 100 Yen, a zero-decimal currency).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Details about the payment's customer presence and type.
	MoneyMovementDetails *RadarPaymentEvaluationCreatePaymentDetailsMoneyMovementDetailsParams `form:"money_movement_details" json:"money_movement_details,omitempty"`
	// Details about the payment method to use for the payment.
	PaymentMethodDetails *RadarPaymentEvaluationCreatePaymentDetailsPaymentMethodDetailsParams `form:"payment_method_details" json:"payment_method_details"`
	// Shipping details for the payment evaluation.
	ShippingDetails *RadarPaymentEvaluationCreatePaymentDetailsShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	// Payment statement descriptor.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
}

// Request a Radar API fraud risk score from Stripe for a payment before sending it for external processor authorization.
type RadarPaymentEvaluationCreateParams struct {
	Params `form:"*"`
	// Details about the Client Device Metadata to associate with the payment evaluation.
	ClientDeviceMetadataDetails *RadarPaymentEvaluationCreateClientDeviceMetadataDetailsParams `form:"client_device_metadata_details" json:"client_device_metadata_details,omitempty"`
	// Details about the customer associated with the payment evaluation.
	CustomerDetails *RadarPaymentEvaluationCreateCustomerDetailsParams `form:"customer_details" json:"customer_details"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Details about the payment.
	PaymentDetails *RadarPaymentEvaluationCreatePaymentDetailsParams `form:"payment_details" json:"payment_details"`
	// The signals to return in the Payment Evaluation response. Must include `fraudulent_payment`. If omitted, defaults to requesting only `fraudulent_payment`.
	RequestedSignals []*string `form:"requested_signals" json:"requested_signals,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *RadarPaymentEvaluationCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *RadarPaymentEvaluationCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type RadarPaymentEvaluationAdditionalDetailsNameVerification struct {
	// The name verification result.
	Outcome RadarPaymentEvaluationAdditionalDetailsNameVerificationOutcome `json:"outcome"`
}
type RadarPaymentEvaluationAdditionalDetails struct {
	NameVerification *RadarPaymentEvaluationAdditionalDetailsNameVerification `json:"name_verification,omitempty"`
}

// Direct client device attributes such as IP address and user agent. Use this as an alternative to radar_session when a Radar Session isn't available.
type RadarPaymentEvaluationClientDeviceMetadataDetailsData struct {
	// The IP address of the client device.
	IP string `json:"ip"`
	// Pasted fields from the checkout flow.
	PastedFields []RadarPaymentEvaluationClientDeviceMetadataDetailsDataPastedField `json:"pasted_fields"`
	// The referrer of the client device.
	Referrer string `json:"referrer"`
	// The time on page in milliseconds.
	TimeOnPageMS int64 `json:"time_on_page_ms"`
	// The user agent of the client device.
	UserAgent string `json:"user_agent"`
}

// Client device metadata attached to this payment evaluation.
type RadarPaymentEvaluationClientDeviceMetadataDetails struct {
	// Direct client device attributes such as IP address and user agent. Use this as an alternative to radar_session when a Radar Session isn't available.
	Data *RadarPaymentEvaluationClientDeviceMetadataDetailsData `json:"data,omitempty"`
	// ID for the Radar Session associated with the payment evaluation. A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	RadarSession string `json:"radar_session"`
}

// Customer details attached to this payment evaluation.
type RadarPaymentEvaluationCustomerDetails struct {
	// The ID of the customer associated with the payment evaluation.
	Customer string `json:"customer"`
	// The ID of the Account representing the customer associated with the payment evaluation.
	CustomerAccount string `json:"customer_account"`
	// The customer's email address.
	Email string `json:"email"`
	// The customer's full name or business name.
	Name string `json:"name"`
	// The customer's phone number.
	Phone string `json:"phone"`
}

// Dispute opened event details attached to this payment evaluation.
type RadarPaymentEvaluationEventDisputeOpened struct {
	// Amount to dispute for this payment. A positive integer representing how much to charge in [the smallest currency unit](https://docs.stripe.com/currencies#zero-decimal) (for example, 100 cents to charge 1.00 USD or 100 to charge 100 Yen, a zero-decimal currency).
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// Reason given by cardholder for dispute.
	Reason RadarPaymentEvaluationEventDisputeOpenedReason `json:"reason"`
}

// Early Fraud Warning Received event details attached to this payment evaluation.
type RadarPaymentEvaluationEventEarlyFraudWarningReceived struct {
	// The type of fraud labeled by the issuer.
	FraudType RadarPaymentEvaluationEventEarlyFraudWarningReceivedFraudType `json:"fraud_type"`
}

// Refunded Event details attached to this payment evaluation.
type RadarPaymentEvaluationEventRefunded struct {
	// Amount refunded for this payment. A positive integer representing how much to charge in [the smallest currency unit](https://docs.stripe.com/currencies#zero-decimal) (for example, 100 cents to charge 1.00 USD or 100 to charge 100 Yen, a zero-decimal currency).
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// Indicates the reason for the refund.
	Reason RadarPaymentEvaluationEventRefundedReason `json:"reason"`
}

// User intervention raised custom event details attached to this payment evaluation
type RadarPaymentEvaluationEventUserInterventionRaisedCustom struct {
	// Custom type of user intervention raised. The string must use a snake case description for the type of intervention performed.
	Type string `json:"type"`
}

// User intervention raised event details attached to this payment evaluation
type RadarPaymentEvaluationEventUserInterventionRaised struct {
	// User intervention raised custom event details attached to this payment evaluation
	Custom *RadarPaymentEvaluationEventUserInterventionRaisedCustom `json:"custom,omitempty"`
	// Unique identifier for the user intervention event.
	Key string `json:"key"`
	// Type of user intervention raised.
	Type RadarPaymentEvaluationEventUserInterventionRaisedType `json:"type"`
}

// User Intervention Resolved Event details attached to this payment evaluation
type RadarPaymentEvaluationEventUserInterventionResolved struct {
	// Unique ID of this intervention. Use this to provide the result.
	Key string `json:"key"`
	// Result of the intervention if it has been completed.
	Outcome RadarPaymentEvaluationEventUserInterventionResolvedOutcome `json:"outcome"`
}

// Event information associated with the payment evaluation, such as refunds, dispute, early fraud warnings, or user interventions.
type RadarPaymentEvaluationEvent struct {
	// Dispute opened event details attached to this payment evaluation.
	DisputeOpened *RadarPaymentEvaluationEventDisputeOpened `json:"dispute_opened,omitempty"`
	// Early Fraud Warning Received event details attached to this payment evaluation.
	EarlyFraudWarningReceived *RadarPaymentEvaluationEventEarlyFraudWarningReceived `json:"early_fraud_warning_received,omitempty"`
	// Timestamp when the event occurred.
	OccurredAt int64 `json:"occurred_at"`
	// Refunded Event details attached to this payment evaluation.
	Refunded *RadarPaymentEvaluationEventRefunded `json:"refunded,omitempty"`
	// Indicates the type of event attached to the payment evaluation.
	Type RadarPaymentEvaluationEventType `json:"type"`
	// User intervention raised event details attached to this payment evaluation
	UserInterventionRaised *RadarPaymentEvaluationEventUserInterventionRaised `json:"user_intervention_raised,omitempty"`
	// User Intervention Resolved Event details attached to this payment evaluation
	UserInterventionResolved *RadarPaymentEvaluationEventUserInterventionResolved `json:"user_intervention_resolved,omitempty"`
}

// Details of a merchant_blocked outcome attached to this payment evaluation.
type RadarPaymentEvaluationOutcomeMerchantBlocked struct {
	// The reason the payment was blocked by the merchant.
	Reason RadarPaymentEvaluationOutcomeMerchantBlockedReason `json:"reason"`
}

// Details of an rejected card outcome attached to this payment evaluation.
type RadarPaymentEvaluationOutcomeRejectedCard struct {
	// Result of the address line 1 check.
	AddressLine1Check RadarPaymentEvaluationOutcomeRejectedCardAddressLine1Check `json:"address_line1_check"`
	// Indicates whether the cardholder provided a postal code and if it matched the cardholder's billing address.
	AddressPostalCodeCheck RadarPaymentEvaluationOutcomeRejectedCardAddressPostalCodeCheck `json:"address_postal_code_check"`
	// Result of the CVC check.
	CVCCheck RadarPaymentEvaluationOutcomeRejectedCardCVCCheck `json:"cvc_check"`
	// Card issuer's reason for the network decline.
	Reason RadarPaymentEvaluationOutcomeRejectedCardReason `json:"reason"`
}

// Details of an rejected outcome attached to this payment evaluation.
type RadarPaymentEvaluationOutcomeRejected struct {
	// Details of an rejected card outcome attached to this payment evaluation.
	Card *RadarPaymentEvaluationOutcomeRejectedCard `json:"card,omitempty"`
}

// Details of an succeeded card outcome attached to this payment evaluation.
type RadarPaymentEvaluationOutcomeSucceededCard struct {
	// Result of the address line 1 check.
	AddressLine1Check RadarPaymentEvaluationOutcomeSucceededCardAddressLine1Check `json:"address_line1_check"`
	// Indicates whether the cardholder provided a postal code and if it matched the cardholder's billing address.
	AddressPostalCodeCheck RadarPaymentEvaluationOutcomeSucceededCardAddressPostalCodeCheck `json:"address_postal_code_check"`
	// Result of the CVC check.
	CVCCheck RadarPaymentEvaluationOutcomeSucceededCardCVCCheck `json:"cvc_check"`
}

// Details of a succeeded outcome attached to this payment evaluation.
type RadarPaymentEvaluationOutcomeSucceeded struct {
	// Details of an succeeded card outcome attached to this payment evaluation.
	Card *RadarPaymentEvaluationOutcomeSucceededCard `json:"card,omitempty"`
}

// Indicates the final outcome for the payment evaluation.
type RadarPaymentEvaluationOutcome struct {
	// Details of a merchant_blocked outcome attached to this payment evaluation.
	MerchantBlocked *RadarPaymentEvaluationOutcomeMerchantBlocked `json:"merchant_blocked,omitempty"`
	// The PaymentIntent ID associated with the payment evaluation.
	PaymentIntentID string `json:"payment_intent_id,omitempty"`
	// Details of an rejected outcome attached to this payment evaluation.
	Rejected *RadarPaymentEvaluationOutcomeRejected `json:"rejected,omitempty"`
	// Details of a succeeded outcome attached to this payment evaluation.
	Succeeded *RadarPaymentEvaluationOutcomeSucceeded `json:"succeeded,omitempty"`
	// Indicates the outcome of the payment evaluation.
	Type RadarPaymentEvaluationOutcomeType `json:"type"`
}

// Describes card money movement details.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCard struct {
	// Describes the presence of the customer during the payment.
	CustomerPresence RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardCustomerPresence `json:"customer_presence"`
	// Describes the type of payment.
	PaymentType RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCardPaymentType `json:"payment_type"`
}

// Describes SEPA debit money movement details.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebit struct {
	// Creditor identifier used for the intended debit.
	CreditorID string `json:"creditor_id"`
	// Describes the presence of the customer during the payment.
	CustomerPresence RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitCustomerPresence `json:"customer_presence"`
	// Describes whether this payment is one-off or recurring.
	PaymentType RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebitPaymentType `json:"payment_type"`
}

// Describes US bank account money movement details.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccount struct {
	// Describes the presence of the customer during the payment.
	CustomerPresence RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountCustomerPresence `json:"customer_presence"`
	// Describes the type of US bank account payment.
	PaymentType RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccountPaymentType `json:"payment_type"`
}

// Details about the payment's customer presence and type.
type RadarPaymentEvaluationPaymentDetailsMoneyMovementDetails struct {
	// Describes card money movement details.
	Card *RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsCard `json:"card"`
	// Describes the type of money movement.
	MoneyMovementType RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsMoneyMovementType `json:"money_movement_type"`
	// Describes SEPA debit money movement details.
	SEPADebit *RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsSEPADebit `json:"sepa_debit,omitempty"`
	// Describes US bank account money movement details.
	USBankAccount *RadarPaymentEvaluationPaymentDetailsMoneyMovementDetailsUSBankAccount `json:"us_bank_account,omitempty"`
}

// Billing information associated with the payment evaluation.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsBillingDetails struct {
	// Address data.
	Address *Address `json:"address"`
	// Email address.
	Email string `json:"email"`
	// Full name.
	Name string `json:"name"`
	// Billing phone number (including extension).
	Phone string `json:"phone"`
}

// Card details associated with the payment evaluation.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsCard struct {
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// First six digits of the card number.
	First6 string `json:"first6"`
	// Last four digits of the card number.
	Last4 string `json:"last4"`
}

// Cash App Pay details associated with the payment evaluation.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsCashApp struct {
	// A unique and immutable identifier assigned by Cash App to every buyer.
	BuyerID string `json:"buyer_id"`
	// A public identifier for buyers using Cash App.
	Cashtag string `json:"cashtag"`
}

// PayPal details associated with the payment evaluation.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsPaypal struct {
	// Two-letter ISO code representing the buyer's country.
	Country string `json:"country"`
	// PayPal account owner's email.
	PayerEmail string `json:"payer_email"`
	// PayPal account PayerID. This identifier uniquely identifies the PayPal customer.
	PayerID string `json:"payer_id"`
	// PayPal account owner's full name.
	PayerName string `json:"payer_name"`
}

// Details about the payment method used for the payment.
type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetails struct {
	// Billing information associated with the payment evaluation.
	BillingDetails *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsBillingDetails `json:"billing_details"`
	// Card details associated with the payment evaluation.
	Card *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsCard `json:"card,omitempty"`
	// Cash App Pay details associated with the payment evaluation.
	CashApp *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsCashApp `json:"cashapp,omitempty"`
	// The payment method used in this payment evaluation.
	PaymentMethod *PaymentMethod `json:"payment_method"`
	// PayPal details associated with the payment evaluation.
	Paypal *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsPaypal `json:"paypal,omitempty"`
	// Type of the inline payment method details.
	Type RadarPaymentEvaluationPaymentDetailsPaymentMethodDetailsType `json:"type,omitempty"`
}

// Shipping details for the payment evaluation.
type RadarPaymentEvaluationPaymentDetailsShippingDetails struct {
	// Address data.
	Address *Address `json:"address"`
	// Shipping name.
	Name string `json:"name"`
	// Shipping phone number.
	Phone string `json:"phone"`
}

// Payment details attached to this payment evaluation.
type RadarPaymentEvaluationPaymentDetails struct {
	// Amount intended to be collected by this payment. A positive integer representing how much to charge in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal) (e.g., 100 cents to charge $1.00 or 100 to charge ¥100, a zero-decimal currency). The minimum amount is $0.50 US or [equivalent in charge currency](https://docs.stripe.com/currencies#minimum-and-maximum-charge-amounts). The amount value supports up to eight digits (e.g., a value of 99999999 for a USD charge of $999,999.99).
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Details about the payment's customer presence and type.
	MoneyMovementDetails *RadarPaymentEvaluationPaymentDetailsMoneyMovementDetails `json:"money_movement_details"`
	// Details about the payment method used for the payment.
	PaymentMethodDetails *RadarPaymentEvaluationPaymentDetailsPaymentMethodDetails `json:"payment_method_details"`
	// Shipping details for the payment evaluation.
	ShippingDetails *RadarPaymentEvaluationPaymentDetailsShippingDetails `json:"shipping_details"`
	// Payment statement descriptor.
	StatementDescriptor string `json:"statement_descriptor"`
}

// Data to report on the Payment Record before the rules in `pending` can be evaluated. Not present when there is nothing to report.
type RadarPaymentEvaluationRulesDependencies struct {
	// Card data to report on the Payment Record.
	Card []RadarPaymentEvaluationRulesDependenciesCard `json:"card"`
}

// Details about Radar Rules associated with the payment evaluation.
type RadarPaymentEvaluationRules struct {
	// Data to report on the Payment Record before the rules in `pending` can be evaluated. Not present when there is nothing to report.
	Dependencies *RadarPaymentEvaluationRulesDependencies `json:"dependencies,omitempty"`
	// List of Radar rule tokens that matched during evaluation. Expandable to full rule objects.
	Matched []*RadarRule `json:"matched"`
	// List of Radar rule tokens that can't be evaluated until the data in `dependencies` is reported. Expandable to full rule objects.
	Pending []*RadarRule `json:"pending,omitempty"`
	// The Radar rule token selected as the decisive rule for this evaluation. Expandable to the full rule object.
	Selected *RadarRule `json:"selected"`
	// Whether rule evaluation is final. If `requires_dependencies`, report the data listed in `dependencies` on the Payment Record, then evaluate the Payment Record again.
	Status RadarPaymentEvaluationRulesStatus `json:"status,omitempty"`
}

// A payment evaluation signal with evaluated_at, risk_level, and score fields.
type RadarPaymentEvaluationSignalsBankInitiatedReturn struct {
	// The time when this signal was evaluated.
	EvaluatedAt int64 `json:"evaluated_at"`
	// Risk level of this signal, based on the score.
	RiskLevel RadarPaymentEvaluationSignalsBankInitiatedReturnRiskLevel `json:"risk_level"`
	// Numeric score for this signal, returned with two decimal places. Possible values for evaluated payments are between 0 and 100, where higher scores indicate a higher likelihood of the signal being true.
	Score float64 `json:"score"`
}

// The likelihood that a bot, agent, or automated process is responsible for this `PaymentEvaluation`.
type RadarPaymentEvaluationSignalsBot struct {
	// The time when this signal was evaluated.
	EvaluatedAt int64 `json:"evaluated_at"`
	// Risk level of this signal, based on the score.
	RiskLevel RadarPaymentEvaluationSignalsBotRiskLevel `json:"risk_level"`
	// Numeric score for this signal, returned with two decimal places. Possible values for evaluated payments are between 0 and 100, where higher scores indicate a higher likelihood of the signal being true.
	Score float64 `json:"score"`
}

// The likelihood that this `PaymentEvaluation` is part of a card testing attack.
type RadarPaymentEvaluationSignalsCardTesting struct {
	// The time when this signal was evaluated.
	EvaluatedAt int64 `json:"evaluated_at"`
	// Risk level of this signal, based on the score.
	RiskLevel RadarPaymentEvaluationSignalsCardTestingRiskLevel `json:"risk_level"`
	// Numeric score for this signal, returned with two decimal places. Possible values for evaluated payments are between 0 and 100, where higher scores indicate a higher likelihood of the signal being true.
	Score float64 `json:"score"`
}

// The likelihood that this `PaymentEvaluation` results in an early fraud warning.
type RadarPaymentEvaluationSignalsEarlyFraudWarning struct {
	// The time when this signal was evaluated.
	EvaluatedAt int64 `json:"evaluated_at"`
	// Risk level of this signal, based on the score.
	RiskLevel RadarPaymentEvaluationSignalsEarlyFraudWarningRiskLevel `json:"risk_level"`
	// Numeric score for this signal, returned with two decimal places. Possible values for evaluated payments are between 0 and 100, where higher scores indicate a higher likelihood of the signal being true.
	Score float64 `json:"score"`
}

// The likelihood that this `PaymentEvaluation` results in a dispute with reason code `fraudulent`.
type RadarPaymentEvaluationSignalsFraudulentDispute struct {
	// The time when this signal was evaluated.
	EvaluatedAt int64 `json:"evaluated_at"`
	// Risk level of this signal, based on the score.
	RiskLevel RadarPaymentEvaluationSignalsFraudulentDisputeRiskLevel `json:"risk_level"`
	// Numeric score for this signal, returned with two decimal places. Possible values for evaluated payments are between 0 and 100, where higher scores indicate a higher likelihood of the signal being true.
	Score float64 `json:"score"`
}

// A payment evaluation signal with evaluated_at, risk_level, and score fields.
type RadarPaymentEvaluationSignalsFraudulentPayment struct {
	// The time when this signal was evaluated.
	EvaluatedAt int64 `json:"evaluated_at"`
	// Risk level of this signal, based on the score.
	RiskLevel RadarPaymentEvaluationSignalsFraudulentPaymentRiskLevel `json:"risk_level"`
	// Numeric score for this signal, returned with two decimal places. Possible values for evaluated payments are between 0 and 100, where higher scores indicate a higher likelihood of the signal being true.
	Score float64 `json:"score"`
}

// Collection of signals for this payment evaluation.
type RadarPaymentEvaluationSignals struct {
	// A payment evaluation signal with evaluated_at, risk_level, and score fields.
	BankInitiatedReturn *RadarPaymentEvaluationSignalsBankInitiatedReturn `json:"bank_initiated_return,omitempty"`
	// The likelihood that a bot, agent, or automated process is responsible for this `PaymentEvaluation`.
	Bot *RadarPaymentEvaluationSignalsBot `json:"bot,omitempty"`
	// The likelihood that this `PaymentEvaluation` is part of a card testing attack.
	CardTesting *RadarPaymentEvaluationSignalsCardTesting `json:"card_testing,omitempty"`
	// The likelihood that this `PaymentEvaluation` results in an early fraud warning.
	EarlyFraudWarning *RadarPaymentEvaluationSignalsEarlyFraudWarning `json:"early_fraud_warning"`
	// The likelihood that this `PaymentEvaluation` results in a dispute with reason code `fraudulent`.
	FraudulentDispute *RadarPaymentEvaluationSignalsFraudulentDispute `json:"fraudulent_dispute"`
	// A payment evaluation signal with evaluated_at, risk_level, and score fields.
	FraudulentPayment *RadarPaymentEvaluationSignalsFraudulentPayment `json:"fraudulent_payment"`
}

// Payment Evaluations represent the risk lifecycle of an externally processed payment. It includes the Radar risk score from Stripe, payment outcome taken by the merchant or processor, and any post transaction events, such as refunds or disputes. See the [Radar API guide](https://docs.stripe.com/radar/multiprocessor) for integration steps.
type RadarPaymentEvaluation struct {
	APIResource
	AdditionalDetails *RadarPaymentEvaluationAdditionalDetails `json:"additional_details,omitempty"`
	// Client device metadata attached to this payment evaluation.
	ClientDeviceMetadataDetails *RadarPaymentEvaluationClientDeviceMetadataDetails `json:"client_device_metadata_details,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	CreatedAt int64 `json:"created_at"`
	// Customer details attached to this payment evaluation.
	CustomerDetails *RadarPaymentEvaluationCustomerDetails `json:"customer_details,omitempty"`
	// Event information associated with the payment evaluation, such as refunds, dispute, early fraud warnings, or user interventions.
	Events []*RadarPaymentEvaluationEvent `json:"events,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Indicates the final outcome for the payment evaluation.
	Outcome *RadarPaymentEvaluationOutcome `json:"outcome,omitempty"`
	// Payment details attached to this payment evaluation.
	PaymentDetails *RadarPaymentEvaluationPaymentDetails `json:"payment_details,omitempty"`
	// Recommended action for this payment based on its evaluated signals and rules.
	RecommendedAction RadarPaymentEvaluationRecommendedAction `json:"recommended_action"`
	// The signals requested for this payment evaluation. Only returned when creating a payment evaluation. Includes the default signal list when `requested_signals` is omitted from the request.
	RequestedSignals []RadarPaymentEvaluationRequestedSignal `json:"requested_signals,omitempty"`
	// Details about Radar Rules associated with the payment evaluation.
	Rules *RadarPaymentEvaluationRules `json:"rules,omitempty"`
	// Collection of signals for this payment evaluation.
	Signals *RadarPaymentEvaluationSignals `json:"signals"`
}
