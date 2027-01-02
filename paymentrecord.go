//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// Indicates whether the customer was present in your checkout flow during this payment.
type PaymentRecordCustomerPresence string

// List of values that PaymentRecordCustomerPresence can take
const (
	PaymentRecordCustomerPresenceOffSession PaymentRecordCustomerPresence = "off_session"
	PaymentRecordCustomerPresenceOnSession  PaymentRecordCustomerPresence = "on_session"
)

// The type of failure that occurred
type PaymentRecordFailureDetailsType string

// List of values that PaymentRecordFailureDetailsType can take
const (
	PaymentRecordFailureDetailsTypeAuthenticationFailed         PaymentRecordFailureDetailsType = "authentication_failed"
	PaymentRecordFailureDetailsTypeAuthorizationFailed          PaymentRecordFailureDetailsType = "authorization_failed"
	PaymentRecordFailureDetailsTypeAuthorizationPartiallyFailed PaymentRecordFailureDetailsType = "authorization_partially_failed"
	PaymentRecordFailureDetailsTypeCaptureFailed                PaymentRecordFailureDetailsType = "capture_failed"
)

// Type of entity that holds the account. This can be either `individual` or `company`.
type PaymentRecordPaymentMethodDetailsACHDebitAccountHolderType string

// List of values that PaymentRecordPaymentMethodDetailsACHDebitAccountHolderType can take
const (
	PaymentRecordPaymentMethodDetailsACHDebitAccountHolderTypeCompany    PaymentRecordPaymentMethodDetailsACHDebitAccountHolderType = "company"
	PaymentRecordPaymentMethodDetailsACHDebitAccountHolderTypeIndividual PaymentRecordPaymentMethodDetailsACHDebitAccountHolderType = "individual"
)

// funding type of the underlying payment method.
type PaymentRecordPaymentMethodDetailsAmazonPayFundingType string

// List of values that PaymentRecordPaymentMethodDetailsAmazonPayFundingType can take
const (
	PaymentRecordPaymentMethodDetailsAmazonPayFundingTypeCard PaymentRecordPaymentMethodDetailsAmazonPayFundingType = "card"
)

// Preferred language of the Bancontact authorization page that the customer is redirected to. Can be one of `en`, `de`, `fr`, or `nl`
type PaymentRecordPaymentMethodDetailsBancontactPreferredLanguage string

// List of values that PaymentRecordPaymentMethodDetailsBancontactPreferredLanguage can take
const (
	PaymentRecordPaymentMethodDetailsBancontactPreferredLanguageDE PaymentRecordPaymentMethodDetailsBancontactPreferredLanguage = "de"
	PaymentRecordPaymentMethodDetailsBancontactPreferredLanguageEN PaymentRecordPaymentMethodDetailsBancontactPreferredLanguage = "en"
	PaymentRecordPaymentMethodDetailsBancontactPreferredLanguageFR PaymentRecordPaymentMethodDetailsBancontactPreferredLanguage = "fr"
	PaymentRecordPaymentMethodDetailsBancontactPreferredLanguageNL PaymentRecordPaymentMethodDetailsBancontactPreferredLanguage = "nl"
)

// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
type PaymentRecordPaymentMethodDetailsCardBrand string

// List of values that PaymentRecordPaymentMethodDetailsCardBrand can take
const (
	PaymentRecordPaymentMethodDetailsCardBrandAmex            PaymentRecordPaymentMethodDetailsCardBrand = "amex"
	PaymentRecordPaymentMethodDetailsCardBrandCartesBancaires PaymentRecordPaymentMethodDetailsCardBrand = "cartes_bancaires"
	PaymentRecordPaymentMethodDetailsCardBrandDiners          PaymentRecordPaymentMethodDetailsCardBrand = "diners"
	PaymentRecordPaymentMethodDetailsCardBrandDiscover        PaymentRecordPaymentMethodDetailsCardBrand = "discover"
	PaymentRecordPaymentMethodDetailsCardBrandEFTPOSAU        PaymentRecordPaymentMethodDetailsCardBrand = "eftpos_au"
	PaymentRecordPaymentMethodDetailsCardBrandInterac         PaymentRecordPaymentMethodDetailsCardBrand = "interac"
	PaymentRecordPaymentMethodDetailsCardBrandJCB             PaymentRecordPaymentMethodDetailsCardBrand = "jcb"
	PaymentRecordPaymentMethodDetailsCardBrandLink            PaymentRecordPaymentMethodDetailsCardBrand = "link"
	PaymentRecordPaymentMethodDetailsCardBrandMastercard      PaymentRecordPaymentMethodDetailsCardBrand = "mastercard"
	PaymentRecordPaymentMethodDetailsCardBrandUnionpay        PaymentRecordPaymentMethodDetailsCardBrand = "unionpay"
	PaymentRecordPaymentMethodDetailsCardBrandUnknown         PaymentRecordPaymentMethodDetailsCardBrand = "unknown"
	PaymentRecordPaymentMethodDetailsCardBrandVisa            PaymentRecordPaymentMethodDetailsCardBrand = "visa"
)

// If you provide a value for `address.line1`, the check result is one of `pass`, `fail`, `unavailable`, or `unchecked`.
type PaymentRecordPaymentMethodDetailsCardChecksAddressLine1Check string

// List of values that PaymentRecordPaymentMethodDetailsCardChecksAddressLine1Check can take
const (
	PaymentRecordPaymentMethodDetailsCardChecksAddressLine1CheckFail        PaymentRecordPaymentMethodDetailsCardChecksAddressLine1Check = "fail"
	PaymentRecordPaymentMethodDetailsCardChecksAddressLine1CheckPass        PaymentRecordPaymentMethodDetailsCardChecksAddressLine1Check = "pass"
	PaymentRecordPaymentMethodDetailsCardChecksAddressLine1CheckUnavailable PaymentRecordPaymentMethodDetailsCardChecksAddressLine1Check = "unavailable"
	PaymentRecordPaymentMethodDetailsCardChecksAddressLine1CheckUnchecked   PaymentRecordPaymentMethodDetailsCardChecksAddressLine1Check = "unchecked"
)

// If you provide an address postal code, the check result is one of `pass`, `fail`, `unavailable`, or `unchecked`.
type PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheck string

// List of values that PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheck can take
const (
	PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheckFail        PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheck = "fail"
	PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheckPass        PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheck = "pass"
	PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheckUnavailable PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheck = "unavailable"
	PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheckUnchecked   PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheck = "unchecked"
)

// If you provide a CVC, the check results is one of `pass`, `fail`, `unavailable`, or `unchecked`.
type PaymentRecordPaymentMethodDetailsCardChecksCVCCheck string

// List of values that PaymentRecordPaymentMethodDetailsCardChecksCVCCheck can take
const (
	PaymentRecordPaymentMethodDetailsCardChecksCVCCheckFail        PaymentRecordPaymentMethodDetailsCardChecksCVCCheck = "fail"
	PaymentRecordPaymentMethodDetailsCardChecksCVCCheckPass        PaymentRecordPaymentMethodDetailsCardChecksCVCCheck = "pass"
	PaymentRecordPaymentMethodDetailsCardChecksCVCCheckUnavailable PaymentRecordPaymentMethodDetailsCardChecksCVCCheck = "unavailable"
	PaymentRecordPaymentMethodDetailsCardChecksCVCCheckUnchecked   PaymentRecordPaymentMethodDetailsCardChecksCVCCheck = "unchecked"
)

// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
type PaymentRecordPaymentMethodDetailsCardFunding string

// List of values that PaymentRecordPaymentMethodDetailsCardFunding can take
const (
	PaymentRecordPaymentMethodDetailsCardFundingCredit  PaymentRecordPaymentMethodDetailsCardFunding = "credit"
	PaymentRecordPaymentMethodDetailsCardFundingDebit   PaymentRecordPaymentMethodDetailsCardFunding = "debit"
	PaymentRecordPaymentMethodDetailsCardFundingPrepaid PaymentRecordPaymentMethodDetailsCardFunding = "prepaid"
	PaymentRecordPaymentMethodDetailsCardFundingUnknown PaymentRecordPaymentMethodDetailsCardFunding = "unknown"
)

// For `fixed_count` installment plans, this is the interval between installment payments your customer will make to their credit card. One of `month`.
type PaymentRecordPaymentMethodDetailsCardInstallmentsPlanInterval string

// List of values that PaymentRecordPaymentMethodDetailsCardInstallmentsPlanInterval can take
const (
	PaymentRecordPaymentMethodDetailsCardInstallmentsPlanIntervalMonth PaymentRecordPaymentMethodDetailsCardInstallmentsPlanInterval = "month"
)

// Type of installment plan, one of `fixed_count`, `revolving`, or `bonus`.
type PaymentRecordPaymentMethodDetailsCardInstallmentsPlanType string

// List of values that PaymentRecordPaymentMethodDetailsCardInstallmentsPlanType can take
const (
	PaymentRecordPaymentMethodDetailsCardInstallmentsPlanTypeBonus      PaymentRecordPaymentMethodDetailsCardInstallmentsPlanType = "bonus"
	PaymentRecordPaymentMethodDetailsCardInstallmentsPlanTypeFixedCount PaymentRecordPaymentMethodDetailsCardInstallmentsPlanType = "fixed_count"
	PaymentRecordPaymentMethodDetailsCardInstallmentsPlanTypeRevolving  PaymentRecordPaymentMethodDetailsCardInstallmentsPlanType = "revolving"
)

// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
type PaymentRecordPaymentMethodDetailsCardNetwork string

// List of values that PaymentRecordPaymentMethodDetailsCardNetwork can take
const (
	PaymentRecordPaymentMethodDetailsCardNetworkAmex            PaymentRecordPaymentMethodDetailsCardNetwork = "amex"
	PaymentRecordPaymentMethodDetailsCardNetworkCartesBancaires PaymentRecordPaymentMethodDetailsCardNetwork = "cartes_bancaires"
	PaymentRecordPaymentMethodDetailsCardNetworkDiners          PaymentRecordPaymentMethodDetailsCardNetwork = "diners"
	PaymentRecordPaymentMethodDetailsCardNetworkDiscover        PaymentRecordPaymentMethodDetailsCardNetwork = "discover"
	PaymentRecordPaymentMethodDetailsCardNetworkEFTPOSAU        PaymentRecordPaymentMethodDetailsCardNetwork = "eftpos_au"
	PaymentRecordPaymentMethodDetailsCardNetworkInterac         PaymentRecordPaymentMethodDetailsCardNetwork = "interac"
	PaymentRecordPaymentMethodDetailsCardNetworkJCB             PaymentRecordPaymentMethodDetailsCardNetwork = "jcb"
	PaymentRecordPaymentMethodDetailsCardNetworkLink            PaymentRecordPaymentMethodDetailsCardNetwork = "link"
	PaymentRecordPaymentMethodDetailsCardNetworkMastercard      PaymentRecordPaymentMethodDetailsCardNetwork = "mastercard"
	PaymentRecordPaymentMethodDetailsCardNetworkUnionpay        PaymentRecordPaymentMethodDetailsCardNetwork = "unionpay"
	PaymentRecordPaymentMethodDetailsCardNetworkUnknown         PaymentRecordPaymentMethodDetailsCardNetwork = "unknown"
	PaymentRecordPaymentMethodDetailsCardNetworkVisa            PaymentRecordPaymentMethodDetailsCardNetwork = "visa"
)

// The transaction type that was passed for an off-session, Merchant-Initiated transaction, one of `recurring`, `unscheduled`, or `installment`.
type PaymentRecordPaymentMethodDetailsCardStoredCredentialUsage string

// List of values that PaymentRecordPaymentMethodDetailsCardStoredCredentialUsage can take
const (
	PaymentRecordPaymentMethodDetailsCardStoredCredentialUsageInstallment PaymentRecordPaymentMethodDetailsCardStoredCredentialUsage = "installment"
	PaymentRecordPaymentMethodDetailsCardStoredCredentialUsageRecurring   PaymentRecordPaymentMethodDetailsCardStoredCredentialUsage = "recurring"
	PaymentRecordPaymentMethodDetailsCardStoredCredentialUsageUnscheduled PaymentRecordPaymentMethodDetailsCardStoredCredentialUsage = "unscheduled"
)

// For authenticated transactions: Indicates how the issuing bank authenticated the customer.
type PaymentRecordPaymentMethodDetailsCardThreeDSecureAuthenticationFlow string

// List of values that PaymentRecordPaymentMethodDetailsCardThreeDSecureAuthenticationFlow can take
const (
	PaymentRecordPaymentMethodDetailsCardThreeDSecureAuthenticationFlowChallenge    PaymentRecordPaymentMethodDetailsCardThreeDSecureAuthenticationFlow = "challenge"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureAuthenticationFlowFrictionless PaymentRecordPaymentMethodDetailsCardThreeDSecureAuthenticationFlow = "frictionless"
)

// The Electronic Commerce Indicator (ECI). A protocol-level field indicating what degree of authentication was performed.
type PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator string

// List of values that PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator can take
const (
	PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator01 PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator = "01"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator02 PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator = "02"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator03 PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator = "03"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator04 PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator = "04"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator05 PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator = "05"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator06 PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator = "06"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator07 PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator = "07"
)

// The exemption requested via 3DS and accepted by the issuer at authentication time.
type PaymentRecordPaymentMethodDetailsCardThreeDSecureExemptionIndicator string

// List of values that PaymentRecordPaymentMethodDetailsCardThreeDSecureExemptionIndicator can take
const (
	PaymentRecordPaymentMethodDetailsCardThreeDSecureExemptionIndicatorLowRisk PaymentRecordPaymentMethodDetailsCardThreeDSecureExemptionIndicator = "low_risk"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureExemptionIndicatorNone    PaymentRecordPaymentMethodDetailsCardThreeDSecureExemptionIndicator = "none"
)

// Indicates the outcome of 3D Secure authentication.
type PaymentRecordPaymentMethodDetailsCardThreeDSecureResult string

// List of values that PaymentRecordPaymentMethodDetailsCardThreeDSecureResult can take
const (
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultAttemptAcknowledged PaymentRecordPaymentMethodDetailsCardThreeDSecureResult = "attempt_acknowledged"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultAuthenticated       PaymentRecordPaymentMethodDetailsCardThreeDSecureResult = "authenticated"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultDataShareOnly       PaymentRecordPaymentMethodDetailsCardThreeDSecureResult = "data_share_only"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultExempted            PaymentRecordPaymentMethodDetailsCardThreeDSecureResult = "exempted"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultFailed              PaymentRecordPaymentMethodDetailsCardThreeDSecureResult = "failed"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultNotSupported        PaymentRecordPaymentMethodDetailsCardThreeDSecureResult = "not_supported"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultProcessingError     PaymentRecordPaymentMethodDetailsCardThreeDSecureResult = "processing_error"
)

// Additional information about why 3D Secure succeeded or failed, based on the `result`.
type PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason string

// List of values that PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason can take
const (
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReasonAbandoned           PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason = "abandoned"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReasonBypassed            PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason = "bypassed"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReasonCanceled            PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason = "canceled"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReasonCardNotEnrolled     PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason = "card_not_enrolled"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReasonNetworkNotSupported PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason = "network_not_supported"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReasonProtocolError       PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason = "protocol_error"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReasonRejected            PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason = "rejected"
)

// The version of 3D Secure that was used.
type PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion string

// List of values that PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion can take
const (
	PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion102 PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion = "1.0.2"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion210 PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion = "2.1.0"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion220 PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion = "2.2.0"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion230 PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion = "2.3.0"
	PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion231 PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion = "2.3.1"
)

// The prompt that the Terminal SDK displays to collect this Fleet value.
type PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt string

// List of values that PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt can take
const (
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptAdditionalFleetData1    PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "additional_fleet_data_1"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptAdditionalFleetData2    PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "additional_fleet_data_2"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptDriverID                PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "driver_id"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptEmployeeNumber          PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "employee_number"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptEnteredDataAlphanumeric PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "entered_data_alphanumeric"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptEnteredDataNumeric      PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "entered_data_numeric"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptGenericID               PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "generic_id"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptInvoiceNumber           PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "invoice_number"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptOdometer                PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "odometer"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptPostalCode              PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "postal_code"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptReeferHours             PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "reefer_hours"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptReplacementCar          PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "replacement_car"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptTrailerNumber           PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "trailer_number"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptTripNumber              PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "trip_number"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptUnitNumber              PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "unit_number"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptVehicleID               PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "vehicle_id"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptVehicleTag              PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "vehicle_tag"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPromptWorkOrder               PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "work_order"
)

// Whether the collected value is printed on the receipt.
type PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior string

// List of values that PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior can take
const (
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehaviorOmit  PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior = "omit"
	PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehaviorPrint PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior = "print"
)

// Indicates whether or not multiple captures are supported.
type PaymentRecordPaymentMethodDetailsCardPresentMulticaptureStatus string

// List of values that PaymentRecordPaymentMethodDetailsCardPresentMulticaptureStatus can take
const (
	PaymentRecordPaymentMethodDetailsCardPresentMulticaptureStatusAvailable   PaymentRecordPaymentMethodDetailsCardPresentMulticaptureStatus = "available"
	PaymentRecordPaymentMethodDetailsCardPresentMulticaptureStatusUnavailable PaymentRecordPaymentMethodDetailsCardPresentMulticaptureStatus = "unavailable"
)

// The method used to process this payment method offline. Only deferred is allowed.
type PaymentRecordPaymentMethodDetailsCardPresentOfflineType string

// List of values that PaymentRecordPaymentMethodDetailsCardPresentOfflineType can take
const (
	PaymentRecordPaymentMethodDetailsCardPresentOfflineTypeDeferred PaymentRecordPaymentMethodDetailsCardPresentOfflineType = "deferred"
)

// How card details were read in this transaction.
type PaymentRecordPaymentMethodDetailsCardPresentReadMethod string

// List of values that PaymentRecordPaymentMethodDetailsCardPresentReadMethod can take
const (
	PaymentRecordPaymentMethodDetailsCardPresentReadMethodContactEmv               PaymentRecordPaymentMethodDetailsCardPresentReadMethod = "contact_emv"
	PaymentRecordPaymentMethodDetailsCardPresentReadMethodContactlessEmv           PaymentRecordPaymentMethodDetailsCardPresentReadMethod = "contactless_emv"
	PaymentRecordPaymentMethodDetailsCardPresentReadMethodContactlessMagstripeMode PaymentRecordPaymentMethodDetailsCardPresentReadMethod = "contactless_magstripe_mode"
	PaymentRecordPaymentMethodDetailsCardPresentReadMethodMagneticStripeFallback   PaymentRecordPaymentMethodDetailsCardPresentReadMethod = "magnetic_stripe_fallback"
	PaymentRecordPaymentMethodDetailsCardPresentReadMethodMagneticStripeTrack2     PaymentRecordPaymentMethodDetailsCardPresentReadMethod = "magnetic_stripe_track2"
)

// Indicates whether or not the reauthorization feature is supported.
type PaymentRecordPaymentMethodDetailsCardPresentReauthorizationStatus string

// List of values that PaymentRecordPaymentMethodDetailsCardPresentReauthorizationStatus can take
const (
	PaymentRecordPaymentMethodDetailsCardPresentReauthorizationStatusAvailable   PaymentRecordPaymentMethodDetailsCardPresentReauthorizationStatus = "available"
	PaymentRecordPaymentMethodDetailsCardPresentReauthorizationStatusUnavailable PaymentRecordPaymentMethodDetailsCardPresentReauthorizationStatus = "unavailable"
)

// The type of account being debited or credited
type PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountType string

// List of values that PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountType can take
const (
	PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountTypeChecking PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountType = "checking"
	PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountTypeCredit   PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountType = "credit"
	PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountTypePrepaid  PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountType = "prepaid"
	PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountTypeUnknown  PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountType = "unknown"
)

// Where the message must be printed or displayed. An empty list means the message must not be shown.
type PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination string

// List of values that PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination can take
const (
	PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessageDestinationCardholderReceipt PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination = "cardholder_receipt"
	PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessageDestinationMerchantReceipt   PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination = "merchant_receipt"
	PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessageDestinationPointOfSale       PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination = "point_of_sale"
)

// The type of mobile wallet, one of `apple_pay`, `google_pay`, `samsung_pay`, or `unknown`.
type PaymentRecordPaymentMethodDetailsCardPresentWalletType string

// List of values that PaymentRecordPaymentMethodDetailsCardPresentWalletType can take
const (
	PaymentRecordPaymentMethodDetailsCardPresentWalletTypeApplePay   PaymentRecordPaymentMethodDetailsCardPresentWalletType = "apple_pay"
	PaymentRecordPaymentMethodDetailsCardPresentWalletTypeGooglePay  PaymentRecordPaymentMethodDetailsCardPresentWalletType = "google_pay"
	PaymentRecordPaymentMethodDetailsCardPresentWalletTypeSamsungPay PaymentRecordPaymentMethodDetailsCardPresentWalletType = "samsung_pay"
	PaymentRecordPaymentMethodDetailsCardPresentWalletTypeUnknown    PaymentRecordPaymentMethodDetailsCardPresentWalletType = "unknown"
)

// The blockchain network that the transaction was sent on.
type PaymentRecordPaymentMethodDetailsCryptoNetwork string

// List of values that PaymentRecordPaymentMethodDetailsCryptoNetwork can take
const (
	PaymentRecordPaymentMethodDetailsCryptoNetworkBase     PaymentRecordPaymentMethodDetailsCryptoNetwork = "base"
	PaymentRecordPaymentMethodDetailsCryptoNetworkEthereum PaymentRecordPaymentMethodDetailsCryptoNetwork = "ethereum"
	PaymentRecordPaymentMethodDetailsCryptoNetworkPolygon  PaymentRecordPaymentMethodDetailsCryptoNetwork = "polygon"
	PaymentRecordPaymentMethodDetailsCryptoNetworkSolana   PaymentRecordPaymentMethodDetailsCryptoNetwork = "solana"
	PaymentRecordPaymentMethodDetailsCryptoNetworkSui      PaymentRecordPaymentMethodDetailsCryptoNetwork = "sui"
	PaymentRecordPaymentMethodDetailsCryptoNetworkTempo    PaymentRecordPaymentMethodDetailsCryptoNetwork = "tempo"
	PaymentRecordPaymentMethodDetailsCryptoNetworkTron     PaymentRecordPaymentMethodDetailsCryptoNetwork = "tron"
)

// The token currency that the transaction was sent with.
type PaymentRecordPaymentMethodDetailsCryptoTokenCurrency string

// List of values that PaymentRecordPaymentMethodDetailsCryptoTokenCurrency can take
const (
	PaymentRecordPaymentMethodDetailsCryptoTokenCurrencyOusd        PaymentRecordPaymentMethodDetailsCryptoTokenCurrency = "ousd"
	PaymentRecordPaymentMethodDetailsCryptoTokenCurrencyPhantomCash PaymentRecordPaymentMethodDetailsCryptoTokenCurrency = "phantom_cash"
	PaymentRecordPaymentMethodDetailsCryptoTokenCurrencyUsdc        PaymentRecordPaymentMethodDetailsCryptoTokenCurrency = "usdc"
	PaymentRecordPaymentMethodDetailsCryptoTokenCurrencyUsdg        PaymentRecordPaymentMethodDetailsCryptoTokenCurrency = "usdg"
	PaymentRecordPaymentMethodDetailsCryptoTokenCurrencyUsdp        PaymentRecordPaymentMethodDetailsCryptoTokenCurrency = "usdp"
	PaymentRecordPaymentMethodDetailsCryptoTokenCurrencyUsdsui      PaymentRecordPaymentMethodDetailsCryptoTokenCurrency = "usdsui"
	PaymentRecordPaymentMethodDetailsCryptoTokenCurrencyUsdt        PaymentRecordPaymentMethodDetailsCryptoTokenCurrency = "usdt"
)

// The customer's bank. Should be one of `arzte_und_apotheker_bank`, `austrian_anadi_bank_ag`, `bank_austria`, `bankhaus_carl_spangler`, `bankhaus_schelhammer_und_schattera_ag`, `bawag_psk_ag`, `bks_bank_ag`, `brull_kallmus_bank_ag`, `btv_vier_lander_bank`, `capital_bank_grawe_gruppe_ag`, `deutsche_bank_ag`, `dolomitenbank`, `easybank_ag`, `erste_bank_und_sparkassen`, `hypo_alpeadriabank_international_ag`, `hypo_noe_lb_fur_niederosterreich_u_wien`, `hypo_oberosterreich_salzburg_steiermark`, `hypo_tirol_bank_ag`, `hypo_vorarlberg_bank_ag`, `hypo_bank_burgenland_aktiengesellschaft`, `marchfelder_bank`, `oberbank_ag`, `raiffeisen_bankengruppe_osterreich`, `schoellerbank_ag`, `sparda_bank_wien`, `volksbank_gruppe`, `volkskreditbank_ag`, or `vr_bank_braunau`
type PaymentRecordPaymentMethodDetailsEPSBank string

// List of values that PaymentRecordPaymentMethodDetailsEPSBank can take
const (
	PaymentRecordPaymentMethodDetailsEPSBankArzteUndApothekerBank                PaymentRecordPaymentMethodDetailsEPSBank = "arzte_und_apotheker_bank"
	PaymentRecordPaymentMethodDetailsEPSBankAustrianAnadiBankAg                  PaymentRecordPaymentMethodDetailsEPSBank = "austrian_anadi_bank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankBankAustria                          PaymentRecordPaymentMethodDetailsEPSBank = "bank_austria"
	PaymentRecordPaymentMethodDetailsEPSBankBankhausCarlSpangler                 PaymentRecordPaymentMethodDetailsEPSBank = "bankhaus_carl_spangler"
	PaymentRecordPaymentMethodDetailsEPSBankBankhausSchelhammerUndSchatteraAg    PaymentRecordPaymentMethodDetailsEPSBank = "bankhaus_schelhammer_und_schattera_ag"
	PaymentRecordPaymentMethodDetailsEPSBankBawagPskAg                           PaymentRecordPaymentMethodDetailsEPSBank = "bawag_psk_ag"
	PaymentRecordPaymentMethodDetailsEPSBankBksBankAg                            PaymentRecordPaymentMethodDetailsEPSBank = "bks_bank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankBrullKallmusBankAg                   PaymentRecordPaymentMethodDetailsEPSBank = "brull_kallmus_bank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankBtvVierLanderBank                    PaymentRecordPaymentMethodDetailsEPSBank = "btv_vier_lander_bank"
	PaymentRecordPaymentMethodDetailsEPSBankCapitalBankGraweGruppeAg             PaymentRecordPaymentMethodDetailsEPSBank = "capital_bank_grawe_gruppe_ag"
	PaymentRecordPaymentMethodDetailsEPSBankDeutscheBankAg                       PaymentRecordPaymentMethodDetailsEPSBank = "deutsche_bank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankDolomitenbank                        PaymentRecordPaymentMethodDetailsEPSBank = "dolomitenbank"
	PaymentRecordPaymentMethodDetailsEPSBankEasybankAg                           PaymentRecordPaymentMethodDetailsEPSBank = "easybank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankErsteBankUndSparkassen               PaymentRecordPaymentMethodDetailsEPSBank = "erste_bank_und_sparkassen"
	PaymentRecordPaymentMethodDetailsEPSBankHypoAlpeadriabankInternationalAg     PaymentRecordPaymentMethodDetailsEPSBank = "hypo_alpeadriabank_international_ag"
	PaymentRecordPaymentMethodDetailsEPSBankHypoBankBurgenlandAktiengesellschaft PaymentRecordPaymentMethodDetailsEPSBank = "hypo_bank_burgenland_aktiengesellschaft"
	PaymentRecordPaymentMethodDetailsEPSBankHypoNoeLbFurNiederosterreichUWien    PaymentRecordPaymentMethodDetailsEPSBank = "hypo_noe_lb_fur_niederosterreich_u_wien"
	PaymentRecordPaymentMethodDetailsEPSBankHypoOberosterreichSalzburgSteiermark PaymentRecordPaymentMethodDetailsEPSBank = "hypo_oberosterreich_salzburg_steiermark"
	PaymentRecordPaymentMethodDetailsEPSBankHypoTirolBankAg                      PaymentRecordPaymentMethodDetailsEPSBank = "hypo_tirol_bank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankHypoVorarlbergBankAg                 PaymentRecordPaymentMethodDetailsEPSBank = "hypo_vorarlberg_bank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankMarchfelderBank                      PaymentRecordPaymentMethodDetailsEPSBank = "marchfelder_bank"
	PaymentRecordPaymentMethodDetailsEPSBankOberbankAg                           PaymentRecordPaymentMethodDetailsEPSBank = "oberbank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankRaiffeisenBankengruppeOsterreich     PaymentRecordPaymentMethodDetailsEPSBank = "raiffeisen_bankengruppe_osterreich"
	PaymentRecordPaymentMethodDetailsEPSBankSchoellerbankAg                      PaymentRecordPaymentMethodDetailsEPSBank = "schoellerbank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankSpardaBankWien                       PaymentRecordPaymentMethodDetailsEPSBank = "sparda_bank_wien"
	PaymentRecordPaymentMethodDetailsEPSBankVolksbankGruppe                      PaymentRecordPaymentMethodDetailsEPSBank = "volksbank_gruppe"
	PaymentRecordPaymentMethodDetailsEPSBankVolkskreditbankAg                    PaymentRecordPaymentMethodDetailsEPSBank = "volkskreditbank_ag"
	PaymentRecordPaymentMethodDetailsEPSBankVrBankBraunau                        PaymentRecordPaymentMethodDetailsEPSBank = "vr_bank_braunau"
)

// Account holder type, if provided. Can be one of `individual` or `company`.
type PaymentRecordPaymentMethodDetailsFPXAccountHolderType string

// List of values that PaymentRecordPaymentMethodDetailsFPXAccountHolderType can take
const (
	PaymentRecordPaymentMethodDetailsFPXAccountHolderTypeCompany    PaymentRecordPaymentMethodDetailsFPXAccountHolderType = "company"
	PaymentRecordPaymentMethodDetailsFPXAccountHolderTypeIndividual PaymentRecordPaymentMethodDetailsFPXAccountHolderType = "individual"
)

// The customer's bank. Can be one of `affin_bank`, `agrobank`, `alliance_bank`, `ambank`, `bank_islam`, `bank_muamalat`, `bnp_paribas`, `bank_rakyat`, `bsn`, `cimb`, `citibank`, `hong_leong_bank`, `hsbc`, `kfh`, `maybank2u`, `ocbc`, `public_bank`, `rhb`, `standard_chartered`, `uob`, `deutsche_bank`, `maybank2e`, `mbsb_bank`, `pb_enterprise`, or `bank_of_china`.
type PaymentRecordPaymentMethodDetailsFPXBank string

// List of values that PaymentRecordPaymentMethodDetailsFPXBank can take
const (
	PaymentRecordPaymentMethodDetailsFPXBankAffinBank         PaymentRecordPaymentMethodDetailsFPXBank = "affin_bank"
	PaymentRecordPaymentMethodDetailsFPXBankAgrobank          PaymentRecordPaymentMethodDetailsFPXBank = "agrobank"
	PaymentRecordPaymentMethodDetailsFPXBankAllianceBank      PaymentRecordPaymentMethodDetailsFPXBank = "alliance_bank"
	PaymentRecordPaymentMethodDetailsFPXBankAmbank            PaymentRecordPaymentMethodDetailsFPXBank = "ambank"
	PaymentRecordPaymentMethodDetailsFPXBankBankIslam         PaymentRecordPaymentMethodDetailsFPXBank = "bank_islam"
	PaymentRecordPaymentMethodDetailsFPXBankBankMuamalat      PaymentRecordPaymentMethodDetailsFPXBank = "bank_muamalat"
	PaymentRecordPaymentMethodDetailsFPXBankBankOfChina       PaymentRecordPaymentMethodDetailsFPXBank = "bank_of_china"
	PaymentRecordPaymentMethodDetailsFPXBankBankRakyat        PaymentRecordPaymentMethodDetailsFPXBank = "bank_rakyat"
	PaymentRecordPaymentMethodDetailsFPXBankBnpParibas        PaymentRecordPaymentMethodDetailsFPXBank = "bnp_paribas"
	PaymentRecordPaymentMethodDetailsFPXBankBsn               PaymentRecordPaymentMethodDetailsFPXBank = "bsn"
	PaymentRecordPaymentMethodDetailsFPXBankCimb              PaymentRecordPaymentMethodDetailsFPXBank = "cimb"
	PaymentRecordPaymentMethodDetailsFPXBankCitibank          PaymentRecordPaymentMethodDetailsFPXBank = "citibank"
	PaymentRecordPaymentMethodDetailsFPXBankDeutscheBank      PaymentRecordPaymentMethodDetailsFPXBank = "deutsche_bank"
	PaymentRecordPaymentMethodDetailsFPXBankHongLeongBank     PaymentRecordPaymentMethodDetailsFPXBank = "hong_leong_bank"
	PaymentRecordPaymentMethodDetailsFPXBankHsbc              PaymentRecordPaymentMethodDetailsFPXBank = "hsbc"
	PaymentRecordPaymentMethodDetailsFPXBankKfh               PaymentRecordPaymentMethodDetailsFPXBank = "kfh"
	PaymentRecordPaymentMethodDetailsFPXBankMaybank2e         PaymentRecordPaymentMethodDetailsFPXBank = "maybank2e"
	PaymentRecordPaymentMethodDetailsFPXBankMaybank2u         PaymentRecordPaymentMethodDetailsFPXBank = "maybank2u"
	PaymentRecordPaymentMethodDetailsFPXBankMbsbBank          PaymentRecordPaymentMethodDetailsFPXBank = "mbsb_bank"
	PaymentRecordPaymentMethodDetailsFPXBankOcbc              PaymentRecordPaymentMethodDetailsFPXBank = "ocbc"
	PaymentRecordPaymentMethodDetailsFPXBankPbEnterprise      PaymentRecordPaymentMethodDetailsFPXBank = "pb_enterprise"
	PaymentRecordPaymentMethodDetailsFPXBankPublicBank        PaymentRecordPaymentMethodDetailsFPXBank = "public_bank"
	PaymentRecordPaymentMethodDetailsFPXBankRhb               PaymentRecordPaymentMethodDetailsFPXBank = "rhb"
	PaymentRecordPaymentMethodDetailsFPXBankStandardChartered PaymentRecordPaymentMethodDetailsFPXBank = "standard_chartered"
	PaymentRecordPaymentMethodDetailsFPXBankUob               PaymentRecordPaymentMethodDetailsFPXBank = "uob"
)

// The brand of the gift card.
type PaymentRecordPaymentMethodDetailsGiftCardBrand string

// List of values that PaymentRecordPaymentMethodDetailsGiftCardBrand can take
const (
	PaymentRecordPaymentMethodDetailsGiftCardBrandFiservValuelink PaymentRecordPaymentMethodDetailsGiftCardBrand = "fiserv_valuelink"
	PaymentRecordPaymentMethodDetailsGiftCardBrandGivex           PaymentRecordPaymentMethodDetailsGiftCardBrand = "givex"
	PaymentRecordPaymentMethodDetailsGiftCardBrandSvs             PaymentRecordPaymentMethodDetailsGiftCardBrand = "svs"
)

// Bank where the account is located.
type PaymentRecordPaymentMethodDetailsIDBankTransferBank string

// List of values that PaymentRecordPaymentMethodDetailsIDBankTransferBank can take
const (
	PaymentRecordPaymentMethodDetailsIDBankTransferBankBca     PaymentRecordPaymentMethodDetailsIDBankTransferBank = "bca"
	PaymentRecordPaymentMethodDetailsIDBankTransferBankBni     PaymentRecordPaymentMethodDetailsIDBankTransferBank = "bni"
	PaymentRecordPaymentMethodDetailsIDBankTransferBankBri     PaymentRecordPaymentMethodDetailsIDBankTransferBank = "bri"
	PaymentRecordPaymentMethodDetailsIDBankTransferBankCimb    PaymentRecordPaymentMethodDetailsIDBankTransferBank = "cimb"
	PaymentRecordPaymentMethodDetailsIDBankTransferBankMandiri PaymentRecordPaymentMethodDetailsIDBankTransferBank = "mandiri"
	PaymentRecordPaymentMethodDetailsIDBankTransferBankPermata PaymentRecordPaymentMethodDetailsIDBankTransferBank = "permata"
)

// The customer's bank. Can be one of `abn_amro`, `adyen`, `asn_bank`, `bunq`, `buut`, `finom`, `handelsbanken`, `ing`, `knab`, `mollie`, `moneyou`, `n26`, `nn`, `rabobank`, `regiobank`, `revolut`, `sns_bank`, `triodos_bank`, `van_lanschot`, or `yoursafe`.
type PaymentRecordPaymentMethodDetailsIDEALBank string

// List of values that PaymentRecordPaymentMethodDetailsIDEALBank can take
const (
	PaymentRecordPaymentMethodDetailsIDEALBankAbnAmro       PaymentRecordPaymentMethodDetailsIDEALBank = "abn_amro"
	PaymentRecordPaymentMethodDetailsIDEALBankAdyen         PaymentRecordPaymentMethodDetailsIDEALBank = "adyen"
	PaymentRecordPaymentMethodDetailsIDEALBankAsnBank       PaymentRecordPaymentMethodDetailsIDEALBank = "asn_bank"
	PaymentRecordPaymentMethodDetailsIDEALBankBunq          PaymentRecordPaymentMethodDetailsIDEALBank = "bunq"
	PaymentRecordPaymentMethodDetailsIDEALBankBuut          PaymentRecordPaymentMethodDetailsIDEALBank = "buut"
	PaymentRecordPaymentMethodDetailsIDEALBankFinom         PaymentRecordPaymentMethodDetailsIDEALBank = "finom"
	PaymentRecordPaymentMethodDetailsIDEALBankHandelsbanken PaymentRecordPaymentMethodDetailsIDEALBank = "handelsbanken"
	PaymentRecordPaymentMethodDetailsIDEALBankIng           PaymentRecordPaymentMethodDetailsIDEALBank = "ing"
	PaymentRecordPaymentMethodDetailsIDEALBankKnab          PaymentRecordPaymentMethodDetailsIDEALBank = "knab"
	PaymentRecordPaymentMethodDetailsIDEALBankMollie        PaymentRecordPaymentMethodDetailsIDEALBank = "mollie"
	PaymentRecordPaymentMethodDetailsIDEALBankMoneyou       PaymentRecordPaymentMethodDetailsIDEALBank = "moneyou"
	PaymentRecordPaymentMethodDetailsIDEALBankN26           PaymentRecordPaymentMethodDetailsIDEALBank = "n26"
	PaymentRecordPaymentMethodDetailsIDEALBankNn            PaymentRecordPaymentMethodDetailsIDEALBank = "nn"
	PaymentRecordPaymentMethodDetailsIDEALBankRabobank      PaymentRecordPaymentMethodDetailsIDEALBank = "rabobank"
	PaymentRecordPaymentMethodDetailsIDEALBankRegiobank     PaymentRecordPaymentMethodDetailsIDEALBank = "regiobank"
	PaymentRecordPaymentMethodDetailsIDEALBankRevolut       PaymentRecordPaymentMethodDetailsIDEALBank = "revolut"
	PaymentRecordPaymentMethodDetailsIDEALBankSnsBank       PaymentRecordPaymentMethodDetailsIDEALBank = "sns_bank"
	PaymentRecordPaymentMethodDetailsIDEALBankTriodosBank   PaymentRecordPaymentMethodDetailsIDEALBank = "triodos_bank"
	PaymentRecordPaymentMethodDetailsIDEALBankVanLanschot   PaymentRecordPaymentMethodDetailsIDEALBank = "van_lanschot"
	PaymentRecordPaymentMethodDetailsIDEALBankYoursafe      PaymentRecordPaymentMethodDetailsIDEALBank = "yoursafe"
)

// The Bank Identifier Code of the customer's bank.
type PaymentRecordPaymentMethodDetailsIDEALBIC string

// List of values that PaymentRecordPaymentMethodDetailsIDEALBIC can take
const (
	PaymentRecordPaymentMethodDetailsIDEALBICABNANL2A PaymentRecordPaymentMethodDetailsIDEALBIC = "ABNANL2A"
	PaymentRecordPaymentMethodDetailsIDEALBICADYBNL2A PaymentRecordPaymentMethodDetailsIDEALBIC = "ADYBNL2A"
	PaymentRecordPaymentMethodDetailsIDEALBICASNBNL21 PaymentRecordPaymentMethodDetailsIDEALBIC = "ASNBNL21"
	PaymentRecordPaymentMethodDetailsIDEALBICBITSNL2A PaymentRecordPaymentMethodDetailsIDEALBIC = "BITSNL2A"
	PaymentRecordPaymentMethodDetailsIDEALBICBUNQNL2A PaymentRecordPaymentMethodDetailsIDEALBIC = "BUNQNL2A"
	PaymentRecordPaymentMethodDetailsIDEALBICBUUTNL2A PaymentRecordPaymentMethodDetailsIDEALBIC = "BUUTNL2A"
	PaymentRecordPaymentMethodDetailsIDEALBICFNOMNL22 PaymentRecordPaymentMethodDetailsIDEALBIC = "FNOMNL22"
	PaymentRecordPaymentMethodDetailsIDEALBICFVLBNL22 PaymentRecordPaymentMethodDetailsIDEALBIC = "FVLBNL22"
	PaymentRecordPaymentMethodDetailsIDEALBICHANDNL2A PaymentRecordPaymentMethodDetailsIDEALBIC = "HANDNL2A"
	PaymentRecordPaymentMethodDetailsIDEALBICINGBNL2A PaymentRecordPaymentMethodDetailsIDEALBIC = "INGBNL2A"
	PaymentRecordPaymentMethodDetailsIDEALBICKNABNL2H PaymentRecordPaymentMethodDetailsIDEALBIC = "KNABNL2H"
	PaymentRecordPaymentMethodDetailsIDEALBICMLLENL2A PaymentRecordPaymentMethodDetailsIDEALBIC = "MLLENL2A"
	PaymentRecordPaymentMethodDetailsIDEALBICMOYONL21 PaymentRecordPaymentMethodDetailsIDEALBIC = "MOYONL21"
	PaymentRecordPaymentMethodDetailsIDEALBICNNBANL2G PaymentRecordPaymentMethodDetailsIDEALBIC = "NNBANL2G"
	PaymentRecordPaymentMethodDetailsIDEALBICNTSBDEB1 PaymentRecordPaymentMethodDetailsIDEALBIC = "NTSBDEB1"
	PaymentRecordPaymentMethodDetailsIDEALBICRABONL2U PaymentRecordPaymentMethodDetailsIDEALBIC = "RABONL2U"
	PaymentRecordPaymentMethodDetailsIDEALBICRBRBNL21 PaymentRecordPaymentMethodDetailsIDEALBIC = "RBRBNL21"
	PaymentRecordPaymentMethodDetailsIDEALBICREVOIE23 PaymentRecordPaymentMethodDetailsIDEALBIC = "REVOIE23"
	PaymentRecordPaymentMethodDetailsIDEALBICREVOLT21 PaymentRecordPaymentMethodDetailsIDEALBIC = "REVOLT21"
	PaymentRecordPaymentMethodDetailsIDEALBICSNSBNL2A PaymentRecordPaymentMethodDetailsIDEALBIC = "SNSBNL2A"
	PaymentRecordPaymentMethodDetailsIDEALBICTRIONL2U PaymentRecordPaymentMethodDetailsIDEALBIC = "TRIONL2U"
)

// How card details were read in this transaction.
type PaymentRecordPaymentMethodDetailsInteracPresentReadMethod string

// List of values that PaymentRecordPaymentMethodDetailsInteracPresentReadMethod can take
const (
	PaymentRecordPaymentMethodDetailsInteracPresentReadMethodContactEmv               PaymentRecordPaymentMethodDetailsInteracPresentReadMethod = "contact_emv"
	PaymentRecordPaymentMethodDetailsInteracPresentReadMethodContactlessEmv           PaymentRecordPaymentMethodDetailsInteracPresentReadMethod = "contactless_emv"
	PaymentRecordPaymentMethodDetailsInteracPresentReadMethodContactlessMagstripeMode PaymentRecordPaymentMethodDetailsInteracPresentReadMethod = "contactless_magstripe_mode"
	PaymentRecordPaymentMethodDetailsInteracPresentReadMethodMagneticStripeFallback   PaymentRecordPaymentMethodDetailsInteracPresentReadMethod = "magnetic_stripe_fallback"
	PaymentRecordPaymentMethodDetailsInteracPresentReadMethodMagneticStripeTrack2     PaymentRecordPaymentMethodDetailsInteracPresentReadMethod = "magnetic_stripe_track2"
)

// The type of account being debited or credited
type PaymentRecordPaymentMethodDetailsInteracPresentReceiptAccountType string

// List of values that PaymentRecordPaymentMethodDetailsInteracPresentReceiptAccountType can take
const (
	PaymentRecordPaymentMethodDetailsInteracPresentReceiptAccountTypeChecking PaymentRecordPaymentMethodDetailsInteracPresentReceiptAccountType = "checking"
	PaymentRecordPaymentMethodDetailsInteracPresentReceiptAccountTypeSavings  PaymentRecordPaymentMethodDetailsInteracPresentReceiptAccountType = "savings"
	PaymentRecordPaymentMethodDetailsInteracPresentReceiptAccountTypeUnknown  PaymentRecordPaymentMethodDetailsInteracPresentReceiptAccountType = "unknown"
)

// The name of the convenience store chain where the payment was completed.
type PaymentRecordPaymentMethodDetailsKonbiniStoreChain string

// List of values that PaymentRecordPaymentMethodDetailsKonbiniStoreChain can take
const (
	PaymentRecordPaymentMethodDetailsKonbiniStoreChainFamilyMart PaymentRecordPaymentMethodDetailsKonbiniStoreChain = "familymart"
	PaymentRecordPaymentMethodDetailsKonbiniStoreChainLawson     PaymentRecordPaymentMethodDetailsKonbiniStoreChain = "lawson"
	PaymentRecordPaymentMethodDetailsKonbiniStoreChainMinistop   PaymentRecordPaymentMethodDetailsKonbiniStoreChain = "ministop"
	PaymentRecordPaymentMethodDetailsKonbiniStoreChainSeicomart  PaymentRecordPaymentMethodDetailsKonbiniStoreChain = "seicomart"
)

// The local credit or debit card brand.
type PaymentRecordPaymentMethodDetailsKrCardBrand string

// List of values that PaymentRecordPaymentMethodDetailsKrCardBrand can take
const (
	PaymentRecordPaymentMethodDetailsKrCardBrandBc          PaymentRecordPaymentMethodDetailsKrCardBrand = "bc"
	PaymentRecordPaymentMethodDetailsKrCardBrandCiti        PaymentRecordPaymentMethodDetailsKrCardBrand = "citi"
	PaymentRecordPaymentMethodDetailsKrCardBrandHana        PaymentRecordPaymentMethodDetailsKrCardBrand = "hana"
	PaymentRecordPaymentMethodDetailsKrCardBrandHyundai     PaymentRecordPaymentMethodDetailsKrCardBrand = "hyundai"
	PaymentRecordPaymentMethodDetailsKrCardBrandJeju        PaymentRecordPaymentMethodDetailsKrCardBrand = "jeju"
	PaymentRecordPaymentMethodDetailsKrCardBrandJeonbuk     PaymentRecordPaymentMethodDetailsKrCardBrand = "jeonbuk"
	PaymentRecordPaymentMethodDetailsKrCardBrandKakaobank   PaymentRecordPaymentMethodDetailsKrCardBrand = "kakaobank"
	PaymentRecordPaymentMethodDetailsKrCardBrandKbank       PaymentRecordPaymentMethodDetailsKrCardBrand = "kbank"
	PaymentRecordPaymentMethodDetailsKrCardBrandKdbbank     PaymentRecordPaymentMethodDetailsKrCardBrand = "kdbbank"
	PaymentRecordPaymentMethodDetailsKrCardBrandKookmin     PaymentRecordPaymentMethodDetailsKrCardBrand = "kookmin"
	PaymentRecordPaymentMethodDetailsKrCardBrandKwangju     PaymentRecordPaymentMethodDetailsKrCardBrand = "kwangju"
	PaymentRecordPaymentMethodDetailsKrCardBrandLotte       PaymentRecordPaymentMethodDetailsKrCardBrand = "lotte"
	PaymentRecordPaymentMethodDetailsKrCardBrandMg          PaymentRecordPaymentMethodDetailsKrCardBrand = "mg"
	PaymentRecordPaymentMethodDetailsKrCardBrandNh          PaymentRecordPaymentMethodDetailsKrCardBrand = "nh"
	PaymentRecordPaymentMethodDetailsKrCardBrandPost        PaymentRecordPaymentMethodDetailsKrCardBrand = "post"
	PaymentRecordPaymentMethodDetailsKrCardBrandSamsung     PaymentRecordPaymentMethodDetailsKrCardBrand = "samsung"
	PaymentRecordPaymentMethodDetailsKrCardBrandSavingsbank PaymentRecordPaymentMethodDetailsKrCardBrand = "savingsbank"
	PaymentRecordPaymentMethodDetailsKrCardBrandShinhan     PaymentRecordPaymentMethodDetailsKrCardBrand = "shinhan"
	PaymentRecordPaymentMethodDetailsKrCardBrandShinhyup    PaymentRecordPaymentMethodDetailsKrCardBrand = "shinhyup"
	PaymentRecordPaymentMethodDetailsKrCardBrandSuhyup      PaymentRecordPaymentMethodDetailsKrCardBrand = "suhyup"
	PaymentRecordPaymentMethodDetailsKrCardBrandTossbank    PaymentRecordPaymentMethodDetailsKrCardBrand = "tossbank"
	PaymentRecordPaymentMethodDetailsKrCardBrandWoori       PaymentRecordPaymentMethodDetailsKrCardBrand = "woori"
)

// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandAmex            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "amex"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandCartesBancaires PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "cartes_bancaires"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandDiners          PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "diners"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandDiscover        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "discover"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandEFTPOSAU        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "eftpos_au"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandInterac         PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "interac"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandJCB             PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "jcb"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandLink            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "link"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandMastercard      PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "mastercard"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandUnionpay        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "unionpay"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandUnknown         PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "unknown"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrandVisa            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand = "visa"
)

// If you provide a value for `address.line1`, the check result is one of `pass`, `fail`, `unavailable`, or `unchecked`.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1Check string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1Check can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1CheckFail        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1Check = "fail"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1CheckPass        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1Check = "pass"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1CheckUnavailable PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1Check = "unavailable"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1CheckUnchecked   PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1Check = "unchecked"
)

// If you provide an address postal code, the check result is one of `pass`, `fail`, `unavailable`, or `unchecked`.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheck string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheck can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheckFail        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheck = "fail"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheckPass        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheck = "pass"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheckUnavailable PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheck = "unavailable"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheckUnchecked   PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheck = "unchecked"
)

// If you provide a CVC, the check results is one of `pass`, `fail`, `unavailable`, or `unchecked`.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheck string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheck can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheckFail        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheck = "fail"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheckPass        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheck = "pass"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheckUnavailable PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheck = "unavailable"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheckUnchecked   PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheck = "unchecked"
)

// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFunding string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFunding can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFundingCredit  PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFunding = "credit"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFundingDebit   PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFunding = "debit"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFundingPrepaid PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFunding = "prepaid"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFundingUnknown PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFunding = "unknown"
)

// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkAmex            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "amex"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkCartesBancaires PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "cartes_bancaires"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkDiners          PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "diners"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkDiscover        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "discover"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkEFTPOSAU        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "eftpos_au"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkInterac         PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "interac"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkJCB             PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "jcb"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkLink            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "link"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkMastercard      PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "mastercard"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkUnionpay        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "unionpay"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkUnknown         PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "unknown"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkVisa            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork = "visa"
)

// For authenticated transactions: Indicates how the issuing bank authenticated the customer.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureAuthenticationFlow string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureAuthenticationFlow can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureAuthenticationFlowChallenge    PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureAuthenticationFlow = "challenge"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureAuthenticationFlowFrictionless PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureAuthenticationFlow = "frictionless"
)

// The Electronic Commerce Indicator (ECI). A protocol-level field indicating what degree of authentication was performed.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator01 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator = "01"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator02 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator = "02"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator03 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator = "03"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator04 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator = "04"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator05 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator = "05"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator06 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator = "06"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator07 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator = "07"
)

// The exemption requested via 3DS and accepted by the issuer at authentication time.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureExemptionIndicator string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureExemptionIndicator can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureExemptionIndicatorLowRisk PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureExemptionIndicator = "low_risk"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureExemptionIndicatorNone    PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureExemptionIndicator = "none"
)

// Indicates the outcome of 3D Secure authentication.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultAttemptAcknowledged PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult = "attempt_acknowledged"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultAuthenticated       PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult = "authenticated"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultDataShareOnly       PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult = "data_share_only"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultExempted            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult = "exempted"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultFailed              PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult = "failed"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultNotSupported        PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult = "not_supported"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultProcessingError     PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult = "processing_error"
)

// Additional information about why 3D Secure succeeded or failed, based on the `result`.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReasonAbandoned           PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason = "abandoned"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReasonBypassed            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason = "bypassed"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReasonCanceled            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason = "canceled"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReasonCardNotEnrolled     PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason = "card_not_enrolled"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReasonNetworkNotSupported PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason = "network_not_supported"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReasonProtocolError       PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason = "protocol_error"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReasonRejected            PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason = "rejected"
)

// The version of 3D Secure that was used.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion102 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion = "1.0.2"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion210 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion = "2.1.0"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion220 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion = "2.2.0"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion230 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion = "2.3.0"
	PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion231 PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion = "2.3.1"
)

// The type of the underlying funding source.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceType string

// List of values that PaymentRecordPaymentMethodDetailsLinkFundingSourceType can take
const (
	PaymentRecordPaymentMethodDetailsLinkFundingSourceTypeCard PaymentRecordPaymentMethodDetailsLinkFundingSourceType = "card"
)

// The customer's bank. Can be one of `ing`, `citi_handlowy`, `tmobile_usbugi_bankowe`, `plus_bank`, `etransfer_pocztowy24`, `banki_spbdzielcze`, `bank_nowy_bfg_sa`, `getin_bank`, `velobank`, `blik`, `noble_pay`, `ideabank`, `envelobank`, `santander_przelew24`, `nest_przelew`, `mbank_mtransfer`, `inteligo`, `pbac_z_ipko`, `bnp_paribas`, `credit_agricole`, `toyota_bank`, `bank_pekao_sa`, `volkswagen_bank`, `bank_millennium`, `alior_bank`, or `boz`.
type PaymentRecordPaymentMethodDetailsP24Bank string

// List of values that PaymentRecordPaymentMethodDetailsP24Bank can take
const (
	PaymentRecordPaymentMethodDetailsP24BankAliorBank            PaymentRecordPaymentMethodDetailsP24Bank = "alior_bank"
	PaymentRecordPaymentMethodDetailsP24BankBankMillennium       PaymentRecordPaymentMethodDetailsP24Bank = "bank_millennium"
	PaymentRecordPaymentMethodDetailsP24BankBankNowyBfgSa        PaymentRecordPaymentMethodDetailsP24Bank = "bank_nowy_bfg_sa"
	PaymentRecordPaymentMethodDetailsP24BankBankPekaoSa          PaymentRecordPaymentMethodDetailsP24Bank = "bank_pekao_sa"
	PaymentRecordPaymentMethodDetailsP24BankBankiSpbdzielcze     PaymentRecordPaymentMethodDetailsP24Bank = "banki_spbdzielcze"
	PaymentRecordPaymentMethodDetailsP24BankBLIK                 PaymentRecordPaymentMethodDetailsP24Bank = "blik"
	PaymentRecordPaymentMethodDetailsP24BankBnpParibas           PaymentRecordPaymentMethodDetailsP24Bank = "bnp_paribas"
	PaymentRecordPaymentMethodDetailsP24BankBoz                  PaymentRecordPaymentMethodDetailsP24Bank = "boz"
	PaymentRecordPaymentMethodDetailsP24BankCitiHandlowy         PaymentRecordPaymentMethodDetailsP24Bank = "citi_handlowy"
	PaymentRecordPaymentMethodDetailsP24BankCreditAgricole       PaymentRecordPaymentMethodDetailsP24Bank = "credit_agricole"
	PaymentRecordPaymentMethodDetailsP24BankEnvelobank           PaymentRecordPaymentMethodDetailsP24Bank = "envelobank"
	PaymentRecordPaymentMethodDetailsP24BankEtransferPocztowy24  PaymentRecordPaymentMethodDetailsP24Bank = "etransfer_pocztowy24"
	PaymentRecordPaymentMethodDetailsP24BankGetinBank            PaymentRecordPaymentMethodDetailsP24Bank = "getin_bank"
	PaymentRecordPaymentMethodDetailsP24BankIdeabank             PaymentRecordPaymentMethodDetailsP24Bank = "ideabank"
	PaymentRecordPaymentMethodDetailsP24BankIng                  PaymentRecordPaymentMethodDetailsP24Bank = "ing"
	PaymentRecordPaymentMethodDetailsP24BankInteligo             PaymentRecordPaymentMethodDetailsP24Bank = "inteligo"
	PaymentRecordPaymentMethodDetailsP24BankMbankMtransfer       PaymentRecordPaymentMethodDetailsP24Bank = "mbank_mtransfer"
	PaymentRecordPaymentMethodDetailsP24BankNestPrzelew          PaymentRecordPaymentMethodDetailsP24Bank = "nest_przelew"
	PaymentRecordPaymentMethodDetailsP24BankNoblePay             PaymentRecordPaymentMethodDetailsP24Bank = "noble_pay"
	PaymentRecordPaymentMethodDetailsP24BankPbacZIpko            PaymentRecordPaymentMethodDetailsP24Bank = "pbac_z_ipko"
	PaymentRecordPaymentMethodDetailsP24BankPlusBank             PaymentRecordPaymentMethodDetailsP24Bank = "plus_bank"
	PaymentRecordPaymentMethodDetailsP24BankSantanderPrzelew24   PaymentRecordPaymentMethodDetailsP24Bank = "santander_przelew24"
	PaymentRecordPaymentMethodDetailsP24BankTmobileUsbugiBankowe PaymentRecordPaymentMethodDetailsP24Bank = "tmobile_usbugi_bankowe"
	PaymentRecordPaymentMethodDetailsP24BankToyotaBank           PaymentRecordPaymentMethodDetailsP24Bank = "toyota_bank"
	PaymentRecordPaymentMethodDetailsP24BankVelobank             PaymentRecordPaymentMethodDetailsP24Bank = "velobank"
	PaymentRecordPaymentMethodDetailsP24BankVolkswagenBank       PaymentRecordPaymentMethodDetailsP24Bank = "volkswagen_bank"
)

// An array of conditions that are covered for the transaction, if applicable.
type PaymentRecordPaymentMethodDetailsPaypalSellerProtectionDisputeCategory string

// List of values that PaymentRecordPaymentMethodDetailsPaypalSellerProtectionDisputeCategory can take
const (
	PaymentRecordPaymentMethodDetailsPaypalSellerProtectionDisputeCategoryFraudulent         PaymentRecordPaymentMethodDetailsPaypalSellerProtectionDisputeCategory = "fraudulent"
	PaymentRecordPaymentMethodDetailsPaypalSellerProtectionDisputeCategoryProductNotReceived PaymentRecordPaymentMethodDetailsPaypalSellerProtectionDisputeCategory = "product_not_received"
)

// Indicates whether the transaction is eligible for PayPal's seller protection.
type PaymentRecordPaymentMethodDetailsPaypalSellerProtectionStatus string

// List of values that PaymentRecordPaymentMethodDetailsPaypalSellerProtectionStatus can take
const (
	PaymentRecordPaymentMethodDetailsPaypalSellerProtectionStatusEligible          PaymentRecordPaymentMethodDetailsPaypalSellerProtectionStatus = "eligible"
	PaymentRecordPaymentMethodDetailsPaypalSellerProtectionStatusNotEligible       PaymentRecordPaymentMethodDetailsPaypalSellerProtectionStatus = "not_eligible"
	PaymentRecordPaymentMethodDetailsPaypalSellerProtectionStatusPartiallyEligible PaymentRecordPaymentMethodDetailsPaypalSellerProtectionStatus = "partially_eligible"
)

// Funding type of the underlying payment method.
type PaymentRecordPaymentMethodDetailsRevolutPayFundingType string

// List of values that PaymentRecordPaymentMethodDetailsRevolutPayFundingType can take
const (
	PaymentRecordPaymentMethodDetailsRevolutPayFundingTypeCard PaymentRecordPaymentMethodDetailsRevolutPayFundingType = "card"
)

// Preferred language of the SOFORT authorization page that the customer is redirected to. Can be one of `de`, `en`, `es`, `fr`, `it`, `nl`, or `pl`
type PaymentRecordPaymentMethodDetailsSofortPreferredLanguage string

// List of values that PaymentRecordPaymentMethodDetailsSofortPreferredLanguage can take
const (
	PaymentRecordPaymentMethodDetailsSofortPreferredLanguageDE PaymentRecordPaymentMethodDetailsSofortPreferredLanguage = "de"
	PaymentRecordPaymentMethodDetailsSofortPreferredLanguageEN PaymentRecordPaymentMethodDetailsSofortPreferredLanguage = "en"
	PaymentRecordPaymentMethodDetailsSofortPreferredLanguageES PaymentRecordPaymentMethodDetailsSofortPreferredLanguage = "es"
	PaymentRecordPaymentMethodDetailsSofortPreferredLanguageFR PaymentRecordPaymentMethodDetailsSofortPreferredLanguage = "fr"
	PaymentRecordPaymentMethodDetailsSofortPreferredLanguageIT PaymentRecordPaymentMethodDetailsSofortPreferredLanguage = "it"
	PaymentRecordPaymentMethodDetailsSofortPreferredLanguageNL PaymentRecordPaymentMethodDetailsSofortPreferredLanguage = "nl"
	PaymentRecordPaymentMethodDetailsSofortPreferredLanguagePL PaymentRecordPaymentMethodDetailsSofortPreferredLanguage = "pl"
)

// The type of entity that holds the account. This can be either 'individual' or 'company'.
type PaymentRecordPaymentMethodDetailsUSBankAccountAccountHolderType string

// List of values that PaymentRecordPaymentMethodDetailsUSBankAccountAccountHolderType can take
const (
	PaymentRecordPaymentMethodDetailsUSBankAccountAccountHolderTypeCompany    PaymentRecordPaymentMethodDetailsUSBankAccountAccountHolderType = "company"
	PaymentRecordPaymentMethodDetailsUSBankAccountAccountHolderTypeIndividual PaymentRecordPaymentMethodDetailsUSBankAccountAccountHolderType = "individual"
)

// The type of the bank account. This can be either 'checking' or 'savings'.
type PaymentRecordPaymentMethodDetailsUSBankAccountAccountType string

// List of values that PaymentRecordPaymentMethodDetailsUSBankAccountAccountType can take
const (
	PaymentRecordPaymentMethodDetailsUSBankAccountAccountTypeChecking PaymentRecordPaymentMethodDetailsUSBankAccountAccountType = "checking"
	PaymentRecordPaymentMethodDetailsUSBankAccountAccountTypeSavings  PaymentRecordPaymentMethodDetailsUSBankAccountAccountType = "savings"
)

// The processor used for this payment attempt.
type PaymentRecordProcessorDetailsType string

// List of values that PaymentRecordProcessorDetailsType can take
const (
	PaymentRecordProcessorDetailsTypeCustom          PaymentRecordProcessorDetailsType = "custom"
	PaymentRecordProcessorDetailsTypeFiservValuelink PaymentRecordProcessorDetailsType = "fiserv_valuelink"
	PaymentRecordProcessorDetailsTypeGivex           PaymentRecordProcessorDetailsType = "givex"
	PaymentRecordProcessorDetailsTypeStripe          PaymentRecordProcessorDetailsType = "stripe"
	PaymentRecordProcessorDetailsTypeSvs             PaymentRecordProcessorDetailsType = "svs"
)

// Indicates who reported the payment.
type PaymentRecordReportedBy string

// List of values that PaymentRecordReportedBy can take
const (
	PaymentRecordReportedBySelf   PaymentRecordReportedBy = "self"
	PaymentRecordReportedByStripe PaymentRecordReportedBy = "stripe"
)

// List all the Payment Records for a given merchant.
type PaymentRecordListParams struct {
	ListParams `form:"*"`
	// Only return Payment Records that were created after this unix timestamp.
	CreatedAfter *int64 `form:"created_after" json:"created_after,omitempty"`
	// Only return Payment Records that were created before this unix timestamp.
	CreatedBefore *int64 `form:"created_before" json:"created_before,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves a Payment Record with the given ID
type PaymentRecordParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Search for PaymentRecords you've previously created using Stripe's [Search Query Language](https://docs.stripe.com/docs/search#search-query-language).
// Don't use search in read-after-write flows where strict consistency is necessary. Under normal operating
// conditions, data is searchable in less than a minute. Occasionally, propagation of new or updated data can be up
// to an hour behind during outages. Search functionality is not available to merchants in India.
type PaymentRecordSearchParams struct {
	SearchParams `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A cursor for pagination across multiple pages of results. Don't include this parameter on the first call. Use the next_page value returned in a previous response to request subsequent results.
	Page *string `form:"page" json:"page,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordSearchParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The amount that has been lost to the customer due to disputes on this payment.
type PaymentRecordReportDisputeAmountParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value *int64 `form:"value" json:"value"`
}

// Information about the dispute closing.
type PaymentRecordReportDisputeClosedParams struct {
	// When the dispute was closed. Measured in seconds since the Unix epoch.
	ClosedAt *int64 `form:"closed_at" json:"closed_at"`
}

// The amount that has been lost to the customer due to disputes on this payment.
type PaymentRecordReportDisputeFundedAmountParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value *int64 `form:"value" json:"value"`
}

// Information about the dispute funding event.
type PaymentRecordReportDisputeFundedParams struct {
	// The amount that has been lost to the customer due to disputes on this payment.
	Amount *PaymentRecordReportDisputeFundedAmountParams `form:"amount" json:"amount"`
	// When the dispute funding event occurred. Measured in seconds since the Unix epoch.
	FundedAt *int64 `form:"funded_at" json:"funded_at"`
	// The type of dispute funding event.
	Type *string `form:"type" json:"type"`
}

// Information about the custom processor used to make this payment.
type PaymentRecordReportDisputeProcessorDetailsCustomParams struct {
	// A reference to the external dispute. This field must be unique across all disputes.
	DisputeReference *string `form:"dispute_reference" json:"dispute_reference"`
}

// Processor information for this payment.
type PaymentRecordReportDisputeProcessorDetailsParams struct {
	// Information about the custom processor used to make this payment.
	Custom *PaymentRecordReportDisputeProcessorDetailsCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of the processor details. An additional hash is included on processor_details with a name matching this value. It contains additional information specific to the processor.
	Type *string `form:"type" json:"type"`
}

// Report that the most recent payment attempt on the specified Payment Record
//
//	was disputed.
type PaymentRecordReportDisputeParams struct {
	Params `form:"*"`
	// The amount that has been lost to the customer due to disputes on this payment.
	Amount *PaymentRecordReportDisputeAmountParams `form:"amount" json:"amount"`
	// Information about the dispute closing.
	Closed *PaymentRecordReportDisputeClosedParams `form:"closed" json:"closed,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Information about the dispute funding event.
	Funded *PaymentRecordReportDisputeFundedParams `form:"funded" json:"funded,omitempty"`
	// When the reported payment was initiated. Measured in seconds since the Unix epoch.
	InitiatedAt *int64 `form:"initiated_at" json:"initiated_at,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Processor information for this payment.
	ProcessorDetails *PaymentRecordReportDisputeProcessorDetailsParams `form:"processor_details" json:"processor_details"`
	// The reason the payment was disputed.
	Reason      *string                                      `form:"reason" json:"reason,omitempty"`
	UnsetFields []PaymentRecordReportDisputeParamsUnsetField `form:"-" json:"-"`
}

// PaymentRecordReportDisputeParamsUnsetField is the list of fields that can be cleared/unset on PaymentRecordReportDisputeParams.
type PaymentRecordReportDisputeParamsUnsetField string

const (
	PaymentRecordReportDisputeParamsUnsetFieldMetadata PaymentRecordReportDisputeParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentRecordReportDisputeParams) AddUnsetField(field PaymentRecordReportDisputeParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordReportDisputeParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentRecordReportDisputeParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Information about the payment attempt cancelation.
type PaymentRecordReportPaymentAttemptCanceledParams struct {
	Params `form:"*"`
	// When the reported payment was canceled. Measured in seconds since the Unix epoch.
	CanceledAt *int64 `form:"canceled_at" json:"canceled_at,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Payment evaluations associated with this reported payment.
	PaymentEvaluations []*string `form:"payment_evaluations" json:"payment_evaluations,omitempty"`
	// The reason the payment attempt was canceled.
	Reason      *string                                                     `form:"reason" json:"reason,omitempty"`
	UnsetFields []PaymentRecordReportPaymentAttemptCanceledParamsUnsetField `form:"-" json:"-"`
}

// PaymentRecordReportPaymentAttemptCanceledParamsUnsetField is the list of fields that can be cleared/unset on PaymentRecordReportPaymentAttemptCanceledParams.
type PaymentRecordReportPaymentAttemptCanceledParamsUnsetField string

const (
	PaymentRecordReportPaymentAttemptCanceledParamsUnsetFieldMetadata PaymentRecordReportPaymentAttemptCanceledParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentRecordReportPaymentAttemptCanceledParams) AddUnsetField(field PaymentRecordReportPaymentAttemptCanceledParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordReportPaymentAttemptCanceledParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentRecordReportPaymentAttemptCanceledParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Information about the custom processor used to make this payment.
type PaymentRecordReportPaymentAttemptFailedProcessorDetailsCustomParams struct {
	// An opaque string for manual reconciliation of this payment, for example a check number or a payment processor ID.
	PaymentReference *string `form:"payment_reference" json:"payment_reference"`
}

// Processor information for this payment.
type PaymentRecordReportPaymentAttemptFailedProcessorDetailsParams struct {
	// Information about the custom processor used to make this payment.
	Custom *PaymentRecordReportPaymentAttemptFailedProcessorDetailsCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of the processor details. An additional hash is included on processor_details with a name matching this value. It contains additional information specific to the processor.
	Type *string `form:"type" json:"type"`
}

// Information about the payment attempt failure.
type PaymentRecordReportPaymentAttemptFailedParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// When the reported payment failed. Measured in seconds since the Unix epoch.
	FailedAt *int64 `form:"failed_at" json:"failed_at,omitempty"`
	// The failure code for this payment attempt. Must be one of `payment_method_customer_decline`, `payment_method_provider_unknown_outcome`, `authentication_failure`, `expired_payment_method`, `incorrect_cvc`, `incorrect_number`, `incorrect_postal_code`, `insufficient_funds`, `processing_error`, or `payment_method_restricted`.
	FailureCode *string `form:"failure_code" json:"failure_code,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Payment evaluations associated with this reported payment.
	PaymentEvaluations []*string `form:"payment_evaluations" json:"payment_evaluations,omitempty"`
	// Information about the Payment Method debited for this payment.
	PaymentMethodDetails *PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsParams `form:"payment_method_details" json:"payment_method_details,omitempty"`
	// Processor information for this payment.
	ProcessorDetails *PaymentRecordReportPaymentAttemptFailedProcessorDetailsParams `form:"processor_details" json:"processor_details,omitempty"`
	UnsetFields      []PaymentRecordReportPaymentAttemptFailedParamsUnsetField      `form:"-" json:"-"`
}

// PaymentRecordReportPaymentAttemptFailedParamsUnsetField is the list of fields that can be cleared/unset on PaymentRecordReportPaymentAttemptFailedParams.
type PaymentRecordReportPaymentAttemptFailedParamsUnsetField string

const (
	PaymentRecordReportPaymentAttemptFailedParamsUnsetFieldMetadata PaymentRecordReportPaymentAttemptFailedParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentRecordReportPaymentAttemptFailedParams) AddUnsetField(field PaymentRecordReportPaymentAttemptFailedParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordReportPaymentAttemptFailedParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentRecordReportPaymentAttemptFailedParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Information about the custom processor used to make this payment.
type PaymentRecordReportPaymentAttemptGuaranteedProcessorDetailsCustomParams struct {
	// An opaque string for manual reconciliation of this payment, for example a check number or a payment processor ID.
	PaymentReference *string `form:"payment_reference" json:"payment_reference"`
}

// Processor information for this payment.
type PaymentRecordReportPaymentAttemptGuaranteedProcessorDetailsParams struct {
	// Information about the custom processor used to make this payment.
	Custom *PaymentRecordReportPaymentAttemptGuaranteedProcessorDetailsCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of the processor details. An additional hash is included on processor_details with a name matching this value. It contains additional information specific to the processor.
	Type *string `form:"type" json:"type"`
}

// Information about the payment attempt guarantee.
type PaymentRecordReportPaymentAttemptGuaranteedParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// When the reported payment was guaranteed. Measured in seconds since the Unix epoch.
	GuaranteedAt *int64 `form:"guaranteed_at" json:"guaranteed_at,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Payment evaluations associated with this reported payment.
	PaymentEvaluations []*string `form:"payment_evaluations" json:"payment_evaluations,omitempty"`
	// Information about the Payment Method debited for this payment.
	PaymentMethodDetails *PaymentRecordReportPaymentAttemptGuaranteedPaymentMethodDetailsParams `form:"payment_method_details" json:"payment_method_details,omitempty"`
	// Processor information for this payment.
	ProcessorDetails *PaymentRecordReportPaymentAttemptGuaranteedProcessorDetailsParams `form:"processor_details" json:"processor_details,omitempty"`
	UnsetFields      []PaymentRecordReportPaymentAttemptGuaranteedParamsUnsetField      `form:"-" json:"-"`
}

// PaymentRecordReportPaymentAttemptGuaranteedParamsUnsetField is the list of fields that can be cleared/unset on PaymentRecordReportPaymentAttemptGuaranteedParams.
type PaymentRecordReportPaymentAttemptGuaranteedParamsUnsetField string

const (
	PaymentRecordReportPaymentAttemptGuaranteedParamsUnsetFieldMetadata PaymentRecordReportPaymentAttemptGuaranteedParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentRecordReportPaymentAttemptGuaranteedParams) AddUnsetField(field PaymentRecordReportPaymentAttemptGuaranteedParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordReportPaymentAttemptGuaranteedParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentRecordReportPaymentAttemptGuaranteedParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The billing details associated with the method of payment.
type PaymentRecordReportPaymentAttemptPaymentMethodDetailsBillingDetailsParams struct {
	// The billing address associated with the method of payment.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The billing email associated with the method of payment.
	Email *string `form:"email" json:"email,omitempty"`
	// The billing name associated with the method of payment.
	Name *string `form:"name" json:"name,omitempty"`
	// The billing phone number associated with the method of payment.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Verification checks performed on the card.
type PaymentRecordReportPaymentAttemptPaymentMethodDetailsCardChecksParams struct {
	// The result of the check on the cardholder's address line 1.
	AddressLine1Check *string `form:"address_line1_check" json:"address_line1_check,omitempty"`
	// The result of the check on the cardholder's postal code.
	AddressPostalCodeCheck *string `form:"address_postal_code_check" json:"address_postal_code_check,omitempty"`
	// The result of the check on the card's CVC.
	CVCCheck *string `form:"cvc_check" json:"cvc_check,omitempty"`
}

// Populated if this transaction used 3D Secure authentication.
type PaymentRecordReportPaymentAttemptPaymentMethodDetailsCardThreeDSecureParams struct {
	// For authenticated transactions: Indicates how the issuing bank authenticated the customer.
	AuthenticationFlow *string `form:"authentication_flow" json:"authentication_flow,omitempty"`
	// The Electronic Commerce Indicator (ECI). A protocol-level field indicating what degree of authentication was performed.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The exemption requested via 3DS and accepted by the issuer at authentication time.
	ExemptionIndicator *string `form:"exemption_indicator" json:"exemption_indicator,omitempty"`
	// Indicates the outcome of 3D Secure authentication.
	Result *string `form:"result" json:"result"`
	// Additional information about why 3D Secure succeeded or failed, based on the `result`.
	ResultReason *string `form:"result_reason" json:"result_reason,omitempty"`
	// The version of 3D Secure that was used.
	Version *string `form:"version" json:"version"`
}

// Information about the card payment method used to make this payment.
type PaymentRecordReportPaymentAttemptPaymentMethodDetailsCardParams struct {
	// Verification checks performed on the card.
	Checks *PaymentRecordReportPaymentAttemptPaymentMethodDetailsCardChecksParams `form:"checks" json:"checks,omitempty"`
	// The merchant category code (MCC) for this payment attempt, as a four-digit string. For example, `5812`.
	MCC *string `form:"mcc" json:"mcc,omitempty"`
	// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
	Network *string `form:"network" json:"network,omitempty"`
	// Advice code from the card network for the failed payment.
	NetworkAdviceCode *string `form:"network_advice_code" json:"network_advice_code,omitempty"`
	// Decline code from the card network for the failed payment.
	NetworkDeclineCode *string `form:"network_decline_code" json:"network_decline_code,omitempty"`
	// Populated if this transaction used 3D Secure authentication.
	ThreeDSecure *PaymentRecordReportPaymentAttemptPaymentMethodDetailsCardThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
}

// Information about the custom (user-defined) payment method used to make this payment.
type PaymentRecordReportPaymentAttemptPaymentMethodDetailsCustomParams struct {
	// Display name for the custom (user-defined) payment method type used to make this payment.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
	// The custom payment method type associated with this payment.
	Type *string `form:"type" json:"type,omitempty"`
}

// Details about the US bank account payment method.
type PaymentRecordReportPaymentAttemptPaymentMethodDetailsUSBankAccountParams struct {
	// NACHA ACH return code for a failed US bank account payment.
	ReturnCode *string `form:"return_code" json:"return_code,omitempty"`
}

// Information about the Payment Method debited for this payment.
type PaymentRecordReportPaymentAttemptPaymentMethodDetailsParams struct {
	// The billing details associated with the method of payment.
	BillingDetails *PaymentRecordReportPaymentAttemptPaymentMethodDetailsBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// Information about the card payment method used to make this payment.
	Card *PaymentRecordReportPaymentAttemptPaymentMethodDetailsCardParams `form:"card" json:"card,omitempty"`
	// Information about the custom (user-defined) payment method used to make this payment.
	Custom *PaymentRecordReportPaymentAttemptPaymentMethodDetailsCustomParams `form:"custom" json:"custom,omitempty"`
	// ID of the Stripe Payment Method used to make this payment.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// The type of the payment method details. An additional hash is included on the payment_method_details with a name matching this value. It contains additional information specific to the type.
	Type *string `form:"type" json:"type,omitempty"`
	// Details about the US bank account payment method.
	USBankAccount *PaymentRecordReportPaymentAttemptPaymentMethodDetailsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
}

// Shipping information for this payment.
type PaymentRecordReportPaymentAttemptShippingDetailsParams struct {
	// The physical shipping address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The shipping recipient's name.
	Name *string `form:"name" json:"name,omitempty"`
	// The shipping recipient's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Report a new payment attempt on the specified Payment Record. A new payment
//
//	attempt can only be specified if all other payment attempts are canceled or failed.
type PaymentRecordReportPaymentAttemptParams struct {
	Params `form:"*"`
	// Information about the payment attempt cancelation.
	Canceled *PaymentRecordReportPaymentAttemptCanceledParams `form:"canceled" json:"canceled,omitempty"`
	// Indicates whether the customer was present in your checkout flow during this payment.
	CustomerPresence *string `form:"customer_presence" json:"customer_presence,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Information about the payment attempt failure.
	Failed *PaymentRecordReportPaymentAttemptFailedParams `form:"failed" json:"failed,omitempty"`
	// Information about the payment attempt guarantee.
	Guaranteed *PaymentRecordReportPaymentAttemptGuaranteedParams `form:"guaranteed" json:"guaranteed,omitempty"`
	// When the reported payment was initiated. Measured in seconds since the Unix epoch.
	InitiatedAt *int64 `form:"initiated_at" json:"initiated_at"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The outcome of the reported payment.
	Outcome *string `form:"outcome" json:"outcome,omitempty"`
	// Information about the Payment Method debited for this payment.
	PaymentMethodDetails *PaymentRecordReportPaymentAttemptPaymentMethodDetailsParams `form:"payment_method_details" json:"payment_method_details,omitempty"`
	// Shipping information for this payment.
	ShippingDetails *PaymentRecordReportPaymentAttemptShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	UnsetFields     []PaymentRecordReportPaymentAttemptParamsUnsetField     `form:"-" json:"-"`
}

// PaymentRecordReportPaymentAttemptParamsUnsetField is the list of fields that can be cleared/unset on PaymentRecordReportPaymentAttemptParams.
type PaymentRecordReportPaymentAttemptParamsUnsetField string

const (
	PaymentRecordReportPaymentAttemptParamsUnsetFieldMetadata PaymentRecordReportPaymentAttemptParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentRecordReportPaymentAttemptParams) AddUnsetField(field PaymentRecordReportPaymentAttemptParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordReportPaymentAttemptParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentRecordReportPaymentAttemptParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Verification checks performed on the card.
type PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsCardChecksParams struct {
	// The result of the check on the cardholder's address line 1.
	AddressLine1Check *string `form:"address_line1_check" json:"address_line1_check,omitempty"`
	// The result of the check on the cardholder's postal code.
	AddressPostalCodeCheck *string `form:"address_postal_code_check" json:"address_postal_code_check,omitempty"`
	// The result of the check on the card's CVC.
	CVCCheck *string `form:"cvc_check" json:"cvc_check,omitempty"`
}

// Populated if this transaction used 3D Secure authentication.
type PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsCardThreeDSecureParams struct {
	// For authenticated transactions: Indicates how the issuing bank authenticated the customer.
	AuthenticationFlow *string `form:"authentication_flow" json:"authentication_flow,omitempty"`
	// The Electronic Commerce Indicator (ECI). A protocol-level field indicating what degree of authentication was performed.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The exemption requested via 3DS and accepted by the issuer at authentication time.
	ExemptionIndicator *string `form:"exemption_indicator" json:"exemption_indicator,omitempty"`
	// Indicates the outcome of 3D Secure authentication.
	Result *string `form:"result" json:"result"`
	// Additional information about why 3D Secure succeeded or failed, based on the `result`.
	ResultReason *string `form:"result_reason" json:"result_reason,omitempty"`
	// The version of 3D Secure that was used.
	Version *string `form:"version" json:"version"`
}

// Information about the card payment method used to make this payment.
type PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsCardParams struct {
	// Verification checks performed on the card.
	Checks *PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsCardChecksParams `form:"checks" json:"checks,omitempty"`
	// Decline code from the card network for the failed payment.
	NetworkDeclineCode *string `form:"network_decline_code" json:"network_decline_code,omitempty"`
	// Populated if this transaction used 3D Secure authentication.
	ThreeDSecure *PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsCardThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
}

// Details about the US bank account payment method.
type PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsUSBankAccountParams struct {
	// NACHA ACH return code for a failed US bank account payment.
	ReturnCode *string `form:"return_code" json:"return_code,omitempty"`
}

// Information about the Payment Method debited for this payment.
type PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsParams struct {
	// Information about the card payment method used to make this payment.
	Card *PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsCardParams `form:"card" json:"card,omitempty"`
	// The type of the payment method details. An additional hash is included on the payment_method_details with a name matching this value. It contains additional information specific to the type.
	Type *string `form:"type" json:"type"`
	// Details about the US bank account payment method.
	USBankAccount *PaymentRecordReportPaymentAttemptFailedPaymentMethodDetailsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
}

// Verification checks performed on the card.
type PaymentRecordReportPaymentAttemptGuaranteedPaymentMethodDetailsCardChecksParams struct {
	// The result of the check on the cardholder's address line 1.
	AddressLine1Check *string `form:"address_line1_check" json:"address_line1_check,omitempty"`
	// The result of the check on the cardholder's postal code.
	AddressPostalCodeCheck *string `form:"address_postal_code_check" json:"address_postal_code_check,omitempty"`
	// The result of the check on the card's CVC.
	CVCCheck *string `form:"cvc_check" json:"cvc_check,omitempty"`
}

// Populated if this transaction used 3D Secure authentication.
type PaymentRecordReportPaymentAttemptGuaranteedPaymentMethodDetailsCardThreeDSecureParams struct {
	// For authenticated transactions: Indicates how the issuing bank authenticated the customer.
	AuthenticationFlow *string `form:"authentication_flow" json:"authentication_flow,omitempty"`
	// The Electronic Commerce Indicator (ECI). A protocol-level field indicating what degree of authentication was performed.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The exemption requested via 3DS and accepted by the issuer at authentication time.
	ExemptionIndicator *string `form:"exemption_indicator" json:"exemption_indicator,omitempty"`
	// Indicates the outcome of 3D Secure authentication.
	Result *string `form:"result" json:"result"`
	// Additional information about why 3D Secure succeeded or failed, based on the `result`.
	ResultReason *string `form:"result_reason" json:"result_reason,omitempty"`
	// The version of 3D Secure that was used.
	Version *string `form:"version" json:"version"`
}

// Information about the card payment method used to make this payment.
type PaymentRecordReportPaymentAttemptGuaranteedPaymentMethodDetailsCardParams struct {
	// Verification checks performed on the card.
	Checks *PaymentRecordReportPaymentAttemptGuaranteedPaymentMethodDetailsCardChecksParams `form:"checks" json:"checks,omitempty"`
	// Populated if this transaction used 3D Secure authentication.
	ThreeDSecure *PaymentRecordReportPaymentAttemptGuaranteedPaymentMethodDetailsCardThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
}

// Information about the Payment Method debited for this payment.
type PaymentRecordReportPaymentAttemptGuaranteedPaymentMethodDetailsParams struct {
	// Information about the card payment method used to make this payment.
	Card *PaymentRecordReportPaymentAttemptGuaranteedPaymentMethodDetailsCardParams `form:"card" json:"card,omitempty"`
	// The type of the payment method details. An additional hash is included on the payment_method_details with a name matching this value. It contains additional information specific to the type.
	Type *string `form:"type" json:"type"`
}

// Customer information for this payment.
type PaymentRecordReportPaymentAttemptInformationalCustomerDetailsParams struct {
	// The customer who made the payment.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The customer's email address.
	Email *string `form:"email" json:"email,omitempty"`
	// The customer's name.
	Name *string `form:"name" json:"name,omitempty"`
	// The customer's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Shipping information for this payment.
type PaymentRecordReportPaymentAttemptInformationalShippingDetailsParams struct {
	// The physical shipping address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The shipping recipient's name.
	Name *string `form:"name" json:"name,omitempty"`
	// The shipping recipient's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Report informational updates on the specified Payment Record.
type PaymentRecordReportPaymentAttemptInformationalParams struct {
	Params `form:"*"`
	// Customer information for this payment.
	CustomerDetails *PaymentRecordReportPaymentAttemptInformationalCustomerDetailsParams `form:"customer_details" json:"customer_details,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Shipping information for this payment.
	ShippingDetails *PaymentRecordReportPaymentAttemptInformationalShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	UnsetFields     []PaymentRecordReportPaymentAttemptInformationalParamsUnsetField     `form:"-" json:"-"`
}

// PaymentRecordReportPaymentAttemptInformationalParamsUnsetField is the list of fields that can be cleared/unset on PaymentRecordReportPaymentAttemptInformationalParams.
type PaymentRecordReportPaymentAttemptInformationalParamsUnsetField string

const (
	PaymentRecordReportPaymentAttemptInformationalParamsUnsetFieldDescription     PaymentRecordReportPaymentAttemptInformationalParamsUnsetField = "description"
	PaymentRecordReportPaymentAttemptInformationalParamsUnsetFieldMetadata        PaymentRecordReportPaymentAttemptInformationalParamsUnsetField = "metadata"
	PaymentRecordReportPaymentAttemptInformationalParamsUnsetFieldShippingDetails PaymentRecordReportPaymentAttemptInformationalParamsUnsetField = "shipping_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentRecordReportPaymentAttemptInformationalParams) AddUnsetField(field PaymentRecordReportPaymentAttemptInformationalParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordReportPaymentAttemptInformationalParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentRecordReportPaymentAttemptInformationalParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The amount to refund, as an object with `currency` and a positive integer `value` in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal). Can refund only up to the remaining, unrefunded amount of the payment.
type PaymentRecordReportRefundAmountParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value *int64 `form:"value" json:"value"`
}

// Information about the refund failure.
type PaymentRecordReportRefundFailedParams struct {
	// When the reported refund failed. Measured in seconds since the Unix epoch.
	FailedAt *int64 `form:"failed_at" json:"failed_at,omitempty"`
	// Provides the reason for the refund failure. Possible values are: `lost_or_stolen_card`, `expired_or_canceled_card`, `charge_for_pending_refund_disputed`, `insufficient_funds`, `declined`, `merchant_request`, or `unknown`.
	FailureReason *string `form:"failure_reason" json:"failure_reason,omitempty"`
}

// Information about the custom processor used to make this refund.
type PaymentRecordReportRefundProcessorDetailsCustomParams struct {
	// A reference to the external refund. This field must be unique across all refunds.
	RefundReference *string `form:"refund_reference" json:"refund_reference"`
}

// Processor information for this refund.
type PaymentRecordReportRefundProcessorDetailsParams struct {
	// Information about the custom processor used to make this refund.
	Custom *PaymentRecordReportRefundProcessorDetailsCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of the processor details. An additional hash is included on processor_details with a name matching this value. It contains additional information specific to the processor.
	Type *string `form:"type" json:"type"`
}

// Information about the payment attempt refund.
type PaymentRecordReportRefundRefundedParams struct {
	// When the reported refund completed. Measured in seconds since the Unix epoch.
	RefundedAt *int64 `form:"refunded_at" json:"refunded_at,omitempty"`
}

// Report that the most recent payment attempt on the specified Payment Record
//
//	was refunded.
type PaymentRecordReportRefundParams struct {
	Params `form:"*"`
	// The amount to refund, as an object with `currency` and a positive integer `value` in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal). Can refund only up to the remaining, unrefunded amount of the payment.
	Amount *PaymentRecordReportRefundAmountParams `form:"amount" json:"amount,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Information about the refund failure.
	Failed *PaymentRecordReportRefundFailedParams `form:"failed" json:"failed,omitempty"`
	// When the reported refund was initiated. Measured in seconds since the Unix epoch.
	InitiatedAt *int64 `form:"initiated_at" json:"initiated_at,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The outcome of the reported refund.
	Outcome *string `form:"outcome" json:"outcome,omitempty"`
	// Processor information for this refund.
	ProcessorDetails *PaymentRecordReportRefundProcessorDetailsParams `form:"processor_details" json:"processor_details"`
	// The reason for the refund. One of `duplicate`, `fraudulent`, or `requested_by_customer`.
	Reason *string `form:"reason" json:"reason,omitempty"`
	// Information about the payment attempt refund.
	Refunded *PaymentRecordReportRefundRefundedParams `form:"refunded" json:"refunded,omitempty"`
	// A key to group refunds together.
	RefundGroup *string                                     `form:"refund_group" json:"refund_group,omitempty"`
	UnsetFields []PaymentRecordReportRefundParamsUnsetField `form:"-" json:"-"`
}

// PaymentRecordReportRefundParamsUnsetField is the list of fields that can be cleared/unset on PaymentRecordReportRefundParams.
type PaymentRecordReportRefundParamsUnsetField string

const (
	PaymentRecordReportRefundParamsUnsetFieldMetadata PaymentRecordReportRefundParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentRecordReportRefundParams) AddUnsetField(field PaymentRecordReportRefundParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordReportRefundParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentRecordReportRefundParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The amount you initially requested for this payment.
type PaymentRecordReportPaymentAmountRequestedParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value *int64 `form:"value" json:"value"`
}

// Information about the payment attempt cancelation.
type PaymentRecordReportPaymentCanceledParams struct {
	// When the reported payment was canceled. Measured in seconds since the Unix epoch.
	CanceledAt *int64 `form:"canceled_at" json:"canceled_at,omitempty"`
	// Payment evaluations associated with this reported payment.
	PaymentEvaluations []*string `form:"payment_evaluations" json:"payment_evaluations,omitempty"`
	// The reason the payment attempt was canceled.
	Reason *string `form:"reason" json:"reason,omitempty"`
}

// Customer information for this payment.
type PaymentRecordReportPaymentCustomerDetailsParams struct {
	// The customer who made the payment.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The customer's email address.
	Email *string `form:"email" json:"email,omitempty"`
	// The customer's name.
	Name *string `form:"name" json:"name,omitempty"`
	// The customer's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Information about the custom processor used to make this payment.
type PaymentRecordReportPaymentFailedProcessorDetailsCustomParams struct {
	// An opaque string for manual reconciliation of this payment, for example a check number or a payment processor ID.
	PaymentReference *string `form:"payment_reference" json:"payment_reference"`
}

// Processor information for this payment.
type PaymentRecordReportPaymentFailedProcessorDetailsParams struct {
	// Information about the custom processor used to make this payment.
	Custom *PaymentRecordReportPaymentFailedProcessorDetailsCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of the processor details. An additional hash is included on processor_details with a name matching this value. It contains additional information specific to the processor.
	Type *string `form:"type" json:"type"`
}

// Information about the payment attempt failure.
type PaymentRecordReportPaymentFailedParams struct {
	// When the reported payment failed. Measured in seconds since the Unix epoch.
	FailedAt *int64 `form:"failed_at" json:"failed_at,omitempty"`
	// The failure code for this payment attempt. Must be one of `payment_method_customer_decline`, `payment_method_provider_unknown_outcome`, `authentication_failure`, `expired_payment_method`, `incorrect_cvc`, `incorrect_number`, `incorrect_postal_code`, `insufficient_funds`, `processing_error`, or `payment_method_restricted`.
	FailureCode *string `form:"failure_code" json:"failure_code,omitempty"`
	// Payment evaluations associated with this reported payment.
	PaymentEvaluations []*string `form:"payment_evaluations" json:"payment_evaluations,omitempty"`
	// Processor information for this payment.
	ProcessorDetails *PaymentRecordReportPaymentFailedProcessorDetailsParams `form:"processor_details" json:"processor_details,omitempty"`
}

// Information about the custom processor used to make this payment.
type PaymentRecordReportPaymentGuaranteedProcessorDetailsCustomParams struct {
	// An opaque string for manual reconciliation of this payment, for example a check number or a payment processor ID.
	PaymentReference *string `form:"payment_reference" json:"payment_reference"`
}

// Processor information for this payment.
type PaymentRecordReportPaymentGuaranteedProcessorDetailsParams struct {
	// Information about the custom processor used to make this payment.
	Custom *PaymentRecordReportPaymentGuaranteedProcessorDetailsCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of the processor details. An additional hash is included on processor_details with a name matching this value. It contains additional information specific to the processor.
	Type *string `form:"type" json:"type"`
}

// Information about the payment attempt guarantee.
type PaymentRecordReportPaymentGuaranteedParams struct {
	// When the reported payment was guaranteed. Measured in seconds since the Unix epoch.
	GuaranteedAt *int64 `form:"guaranteed_at" json:"guaranteed_at,omitempty"`
	// Payment evaluations associated with this reported payment.
	PaymentEvaluations []*string `form:"payment_evaluations" json:"payment_evaluations,omitempty"`
	// Processor information for this payment.
	ProcessorDetails *PaymentRecordReportPaymentGuaranteedProcessorDetailsParams `form:"processor_details" json:"processor_details,omitempty"`
}

// The billing details associated with the method of payment.
type PaymentRecordReportPaymentPaymentMethodDetailsBillingDetailsParams struct {
	// The billing address associated with the method of payment.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The billing email associated with the method of payment.
	Email *string `form:"email" json:"email,omitempty"`
	// The billing name associated with the method of payment.
	Name *string `form:"name" json:"name,omitempty"`
	// The billing phone number associated with the method of payment.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Verification checks performed on the card.
type PaymentRecordReportPaymentPaymentMethodDetailsCardChecksParams struct {
	// The result of the check on the cardholder's address line 1.
	AddressLine1Check *string `form:"address_line1_check" json:"address_line1_check,omitempty"`
	// The result of the check on the cardholder's postal code.
	AddressPostalCodeCheck *string `form:"address_postal_code_check" json:"address_postal_code_check,omitempty"`
	// The result of the check on the card's CVC.
	CVCCheck *string `form:"cvc_check" json:"cvc_check,omitempty"`
}

// Populated if this transaction used 3D Secure authentication.
type PaymentRecordReportPaymentPaymentMethodDetailsCardThreeDSecureParams struct {
	// For authenticated transactions: Indicates how the issuing bank authenticated the customer.
	AuthenticationFlow *string `form:"authentication_flow" json:"authentication_flow,omitempty"`
	// The Electronic Commerce Indicator (ECI). A protocol-level field indicating what degree of authentication was performed.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// The exemption requested via 3DS and accepted by the issuer at authentication time.
	ExemptionIndicator *string `form:"exemption_indicator" json:"exemption_indicator,omitempty"`
	// Indicates the outcome of 3D Secure authentication.
	Result *string `form:"result" json:"result"`
	// Additional information about why 3D Secure succeeded or failed, based on the `result`.
	ResultReason *string `form:"result_reason" json:"result_reason,omitempty"`
	// The version of 3D Secure that was used.
	Version *string `form:"version" json:"version"`
}

// Information about the card payment method used to make this payment.
type PaymentRecordReportPaymentPaymentMethodDetailsCardParams struct {
	// Verification checks performed on the card.
	Checks *PaymentRecordReportPaymentPaymentMethodDetailsCardChecksParams `form:"checks" json:"checks,omitempty"`
	// The merchant category code (MCC) for this payment attempt, as a four-digit string. For example, `5812`.
	MCC *string `form:"mcc" json:"mcc,omitempty"`
	// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
	Network *string `form:"network" json:"network,omitempty"`
	// Advice code from the card network for the failed payment.
	NetworkAdviceCode *string `form:"network_advice_code" json:"network_advice_code,omitempty"`
	// Decline code from the card network for the failed payment.
	NetworkDeclineCode *string `form:"network_decline_code" json:"network_decline_code,omitempty"`
	// Populated if this transaction used 3D Secure authentication.
	ThreeDSecure *PaymentRecordReportPaymentPaymentMethodDetailsCardThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
}

// Information about the custom (user-defined) payment method used to make this payment.
type PaymentRecordReportPaymentPaymentMethodDetailsCustomParams struct {
	// Display name for the custom (user-defined) payment method type used to make this payment.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
	// The custom payment method type associated with this payment.
	Type *string `form:"type" json:"type,omitempty"`
}

// Details about the US bank account payment method.
type PaymentRecordReportPaymentPaymentMethodDetailsUSBankAccountParams struct {
	// NACHA ACH return code for a failed US bank account payment.
	ReturnCode *string `form:"return_code" json:"return_code,omitempty"`
}

// Information about the Payment Method debited for this payment.
type PaymentRecordReportPaymentPaymentMethodDetailsParams struct {
	// The billing details associated with the method of payment.
	BillingDetails *PaymentRecordReportPaymentPaymentMethodDetailsBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// Information about the card payment method used to make this payment.
	Card *PaymentRecordReportPaymentPaymentMethodDetailsCardParams `form:"card" json:"card,omitempty"`
	// Information about the custom (user-defined) payment method used to make this payment.
	Custom *PaymentRecordReportPaymentPaymentMethodDetailsCustomParams `form:"custom" json:"custom,omitempty"`
	// ID of the Stripe Payment Method used to make this payment.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// The type of the payment method details. An additional hash is included on the payment_method_details with a name matching this value. It contains additional information specific to the type.
	Type *string `form:"type" json:"type,omitempty"`
	// Details about the US bank account payment method.
	USBankAccount *PaymentRecordReportPaymentPaymentMethodDetailsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
}

// Information about the custom processor used to make this payment.
type PaymentRecordReportPaymentProcessorDetailsCustomParams struct {
	// An opaque string for manual reconciliation of this payment, for example a check number or a payment processor ID.
	PaymentReference *string `form:"payment_reference" json:"payment_reference"`
}

// Processor information for this payment.
type PaymentRecordReportPaymentProcessorDetailsParams struct {
	// Information about the custom processor used to make this payment.
	Custom *PaymentRecordReportPaymentProcessorDetailsCustomParams `form:"custom" json:"custom,omitempty"`
	// The type of the processor details. An additional hash is included on processor_details with a name matching this value. It contains additional information specific to the processor.
	Type *string `form:"type" json:"type"`
}

// Shipping information for this payment.
type PaymentRecordReportPaymentShippingDetailsParams struct {
	// The physical shipping address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The shipping recipient's name.
	Name *string `form:"name" json:"name,omitempty"`
	// The shipping recipient's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Report a new Payment Record. You may report a Payment Record as it is
//
//	initialized and later report updates through the other report_* methods, or report Payment
//	Records in a terminal state directly, through this method.
type PaymentRecordReportPaymentParams struct {
	Params `form:"*"`
	// The amount you initially requested for this payment.
	AmountRequested *PaymentRecordReportPaymentAmountRequestedParams `form:"amount_requested" json:"amount_requested"`
	// Information about the payment attempt cancelation.
	Canceled *PaymentRecordReportPaymentCanceledParams `form:"canceled" json:"canceled,omitempty"`
	// Customer information for this payment.
	CustomerDetails *PaymentRecordReportPaymentCustomerDetailsParams `form:"customer_details" json:"customer_details,omitempty"`
	// Indicates whether the customer was present in your checkout flow during this payment.
	CustomerPresence *string `form:"customer_presence" json:"customer_presence,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Information about the payment attempt failure.
	Failed *PaymentRecordReportPaymentFailedParams `form:"failed" json:"failed,omitempty"`
	// Information about the payment attempt guarantee.
	Guaranteed *PaymentRecordReportPaymentGuaranteedParams `form:"guaranteed" json:"guaranteed,omitempty"`
	// When the reported payment was initiated. Measured in seconds since the Unix epoch.
	InitiatedAt *int64 `form:"initiated_at" json:"initiated_at"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The outcome of the reported payment.
	Outcome *string `form:"outcome" json:"outcome,omitempty"`
	// Information about the Payment Method debited for this payment.
	PaymentMethodDetails *PaymentRecordReportPaymentPaymentMethodDetailsParams `form:"payment_method_details" json:"payment_method_details"`
	// Processor information for this payment.
	ProcessorDetails *PaymentRecordReportPaymentProcessorDetailsParams `form:"processor_details" json:"processor_details,omitempty"`
	// Shipping information for this payment.
	ShippingDetails *PaymentRecordReportPaymentShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	UnsetFields     []PaymentRecordReportPaymentParamsUnsetField     `form:"-" json:"-"`
}

// PaymentRecordReportPaymentParamsUnsetField is the list of fields that can be cleared/unset on PaymentRecordReportPaymentParams.
type PaymentRecordReportPaymentParamsUnsetField string

const (
	PaymentRecordReportPaymentParamsUnsetFieldMetadata PaymentRecordReportPaymentParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentRecordReportPaymentParams) AddUnsetField(field PaymentRecordReportPaymentParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordReportPaymentParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentRecordReportPaymentParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves a Payment Record with the given ID
type PaymentRecordRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentRecordRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// A representation of an amount of money, consisting of an amount and a currency.
type PaymentRecordAmount struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value int64 `json:"value"`
}

// A representation of an amount of money, consisting of an amount and a currency.
type PaymentRecordAmountAuthorized struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value int64 `json:"value"`
}

// A representation of an amount of money, consisting of an amount and a currency.
type PaymentRecordAmountCanceled struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value int64 `json:"value"`
}

// A representation of an amount of money, consisting of an amount and a currency.
type PaymentRecordAmountFailed struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value int64 `json:"value"`
}

// A representation of an amount of money, consisting of an amount and a currency.
type PaymentRecordAmountGuaranteed struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value int64 `json:"value"`
}

// A representation of an amount of money, consisting of an amount and a currency.
type PaymentRecordAmountRefunded struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value int64 `json:"value"`
}

// A representation of an amount of money, consisting of an amount and a currency.
type PaymentRecordAmountRequested struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value int64 `json:"value"`
}

// Customer information for this payment.
type PaymentRecordCustomerDetails struct {
	// ID of the Stripe Customer associated with this payment.
	Customer string `json:"customer"`
	// The customer's email address.
	Email string `json:"email"`
	// The customer's name.
	Name string `json:"name"`
	// The customer's phone number.
	Phone string `json:"phone"`
}

// Total amounts reinstated across all disputes, keyed by currency, with each value containing the total for that currency. Withdrawals are not subtracted from these totals.
type PaymentRecordDisputeDetailsReinstated struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value int64 `json:"value"`
}

// Total amounts withdrawn across all disputes, keyed by currency, with each value containing the total for that currency. Reinstatements are not subtracted from these totals.
type PaymentRecordDisputeDetailsWithdrawn struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A positive integer representing the amount in the currency's [minor unit](https://docs.stripe.com/currencies#zero-decimal). For example, `100` can represent 1 USD or 100 JPY.
	Value int64 `json:"value"`
}

// Summary information about disputes associated with this Payment Record.
type PaymentRecordDisputeDetails struct {
	// Total amounts reinstated across all disputes, keyed by currency, with each value containing the total for that currency. Withdrawals are not subtracted from these totals.
	Reinstated map[string]*PaymentRecordDisputeDetailsReinstated `json:"reinstated"`
	// Total amounts withdrawn across all disputes, keyed by currency, with each value containing the total for that currency. Reinstatements are not subtracted from these totals.
	Withdrawn map[string]*PaymentRecordDisputeDetailsWithdrawn `json:"withdrawn"`
}

// Information about why the latest payment attempt failed.
type PaymentRecordFailureDetails struct {
	// For some errors that could be handled programmatically, a short string indicating the [error code](https://docs.stripe.com/error-codes) reported.
	Code string `json:"code"`
	// The normalized Stripe [decline code](https://docs.stripe.com/declines/codes) for the failure, if available. Adds detail to `code`, which is the main reason for the failure. Mostly present for card declines.
	DeclineCode string `json:"decline_code,omitempty"`
	// A human-readable message providing more details about the error. For card errors, these messages can be shown to your users.
	Message string `json:"message"`
	// The raw decline code reported by the processor.
	ProcessorDeclineCode string `json:"processor_decline_code,omitempty"`
	// The raw message reported by the processor.
	ProcessorMessage string `json:"processor_message,omitempty"`
	// The type of failure that occurred
	Type PaymentRecordFailureDetailsType `json:"type,omitempty"`
}
type PaymentRecordPaymentMethodDetailsACHCreditTransfer struct {
	// Account number to transfer funds to.
	AccountNumber string `json:"account_number"`
	// Name of the bank associated with the routing number.
	BankName string `json:"bank_name"`
	// Routing transit number for the bank account to transfer funds to.
	RoutingNumber string `json:"routing_number"`
	// SWIFT code of the bank associated with the routing number.
	SwiftCode string `json:"swift_code"`
}
type PaymentRecordPaymentMethodDetailsACHDebit struct {
	// Type of entity that holds the account. This can be either `individual` or `company`.
	AccountHolderType PaymentRecordPaymentMethodDetailsACHDebitAccountHolderType `json:"account_holder_type"`
	// Name of the bank associated with the bank account.
	BankName string `json:"bank_name"`
	// Two-letter ISO code representing the country the bank account is located in.
	Country string `json:"country"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// Routing transit number of the bank account.
	RoutingNumber string `json:"routing_number"`
}
type PaymentRecordPaymentMethodDetailsACSSDebit struct {
	// Name of the bank associated with the bank account.
	BankName string `json:"bank_name"`
	// Estimated date to debit the customer's bank account. A date string in YYYY-MM-DD format.
	ExpectedDebitDate string `json:"expected_debit_date,omitempty"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Institution number of the bank account
	InstitutionNumber string `json:"institution_number"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// ID of the mandate used to make this payment.
	Mandate string `json:"mandate,omitempty"`
	// The payment reference for this transaction. Your customer's bank can use it to locate the payment.
	PaymentReference string `json:"payment_reference"`
	// Transit number of the bank account.
	TransitNumber string `json:"transit_number"`
}
type PaymentRecordPaymentMethodDetailsAeonPay struct{}
type PaymentRecordPaymentMethodDetailsAffirm struct {
	// ID of the location that this reader is assigned to.
	Location string `json:"location,omitempty"`
	// ID of the reader this transaction was made on.
	Reader string `json:"reader,omitempty"`
	// The Affirm transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsAfterpayClearpay struct {
	// The Afterpay order ID associated with this payment intent.
	OrderID string `json:"order_id"`
	// Order identifier shown to the merchant in Afterpay's online portal.
	Reference string `json:"reference"`
}
type PaymentRecordPaymentMethodDetailsAlipay struct {
	// Uniquely identifies this particular Alipay account. You can use this attribute to check whether two Alipay accounts are the same.
	BuyerID string `json:"buyer_id,omitempty"`
	// Uniquely identifies this particular Alipay account. You can use this attribute to check whether two Alipay accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Transaction ID of this particular Alipay transaction.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsAlmaInstallments struct {
	// The number of installments.
	Count int64 `json:"count"`
}
type PaymentRecordPaymentMethodDetailsAlma struct {
	Installments *PaymentRecordPaymentMethodDetailsAlmaInstallments `json:"installments,omitempty"`
	// The Alma transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsAmazonPayFundingCard struct {
	// Card brand. Can be `American Express`, `Cartes Bancaires`, `Diners Club`, `Discover`, `Eftpos Australia`, `Girocard`, `JCB`, `MasterCard`, `UnionPay`, `Visa`, or `Unknown`.
	Brand string `json:"brand"`
	// The [product code](https://stripe.com/docs/card-product-codes) that identifies the specific program or product associated with a card. (For internal use only and not typically available in standard API requests.)
	BrandProduct string `json:"brand_product,omitempty"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
	Funding string `json:"funding"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
}
type PaymentRecordPaymentMethodDetailsAmazonPayFunding struct {
	Card *PaymentRecordPaymentMethodDetailsAmazonPayFundingCard `json:"card,omitempty"`
	// funding type of the underlying payment method.
	Type PaymentRecordPaymentMethodDetailsAmazonPayFundingType `json:"type"`
}
type PaymentRecordPaymentMethodDetailsAmazonPay struct {
	Funding *PaymentRecordPaymentMethodDetailsAmazonPayFunding `json:"funding,omitempty"`
	// The Amazon Pay transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsAUBECSDebit struct {
	// Bank-State-Branch number of the bank account.
	BSBNumber string `json:"bsb_number"`
	// Estimated date to debit the customer's bank account. A date string in YYYY-MM-DD format.
	ExpectedDebitDate string `json:"expected_debit_date,omitempty"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// ID of the mandate used to make this payment.
	Mandate string `json:"mandate,omitempty"`
	// The payment reference for this transaction. Your customer's bank can use it to locate the payment.
	PaymentReference string `json:"payment_reference"`
}
type PaymentRecordPaymentMethodDetailsAuPay struct{}
type PaymentRecordPaymentMethodDetailsBACSDebit struct {
	// Estimated date to debit the customer's bank account. A date string in YYYY-MM-DD format.
	ExpectedDebitDate string `json:"expected_debit_date,omitempty"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// ID of the mandate used to make this payment.
	Mandate string `json:"mandate"`
	// The payment reference for this transaction. Your customer's bank can use it to locate the payment.
	PaymentReference string `json:"payment_reference"`
	// Sort code of the bank account. (e.g., `10-20-30`)
	SortCode string `json:"sort_code"`
}
type PaymentRecordPaymentMethodDetailsBancontact struct {
	// Bank code of bank associated with the bank account.
	BankCode string `json:"bank_code"`
	// Name of the bank associated with the bank account.
	BankName string `json:"bank_name"`
	// Bank Identifier Code of the bank associated with the bank account.
	BIC string `json:"bic"`
	// The ID of the SEPA Direct Debit PaymentMethod which was generated by this Charge.
	GeneratedSEPADebit *PaymentMethod `json:"generated_sepa_debit"`
	// The mandate for the SEPA Direct Debit PaymentMethod which was generated by this Charge.
	GeneratedSEPADebitMandate *Mandate `json:"generated_sepa_debit_mandate"`
	// Last four characters of the IBAN.
	IBANLast4 string `json:"iban_last4"`
	// Preferred language of the Bancontact authorization page that the customer is redirected to. Can be one of `en`, `de`, `fr`, or `nl`
	PreferredLanguage PaymentRecordPaymentMethodDetailsBancontactPreferredLanguage `json:"preferred_language"`
	// Owner's verified full name. Values are verified or provided by Bancontact directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	VerifiedName string `json:"verified_name"`
}
type PaymentRecordPaymentMethodDetailsBillie struct {
	// The Billie transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}

// The billing details associated with the method of payment.
type PaymentRecordPaymentMethodDetailsBillingDetails struct {
	// A representation of a physical address.
	Address *Address `json:"address"`
	// The billing email associated with the method of payment.
	Email string `json:"email"`
	// The billing name associated with the method of payment.
	Name string `json:"name"`
	// The billing phone number associated with the method of payment.
	Phone string `json:"phone"`
}
type PaymentRecordPaymentMethodDetailsBizum struct {
	// A unique identifier for the buyer as determined by the local payment processor.
	BuyerID string `json:"buyer_id"`
	// The Bizum transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsBLIK struct {
	// A unique and immutable identifier assigned by BLIK to every buyer.
	BuyerID string `json:"buyer_id"`
}
type PaymentRecordPaymentMethodDetailsBoleto struct {
	// The tax ID of the customer (CPF for individuals consumers or CNPJ for businesses consumers)
	TaxID string `json:"tax_id"`
}

// Check results by Card networks on Card address and CVC at time of payment.
type PaymentRecordPaymentMethodDetailsCardChecks struct {
	// If you provide a value for `address.line1`, the check result is one of `pass`, `fail`, `unavailable`, or `unchecked`.
	AddressLine1Check PaymentRecordPaymentMethodDetailsCardChecksAddressLine1Check `json:"address_line1_check"`
	// If you provide an address postal code, the check result is one of `pass`, `fail`, `unavailable`, or `unchecked`.
	AddressPostalCodeCheck PaymentRecordPaymentMethodDetailsCardChecksAddressPostalCodeCheck `json:"address_postal_code_check"`
	// If you provide a CVC, the check results is one of `pass`, `fail`, `unavailable`, or `unchecked`.
	CVCCheck PaymentRecordPaymentMethodDetailsCardChecksCVCCheck `json:"cvc_check"`
}

// Installment plan selected for the payment.
type PaymentRecordPaymentMethodDetailsCardInstallmentsPlan struct {
	// For `fixed_count` installment plans, this is the number of installment payments your customer will make to their credit card.
	Count int64 `json:"count"`
	// For `fixed_count` installment plans, this is the interval between installment payments your customer will make to their credit card. One of `month`.
	Interval PaymentRecordPaymentMethodDetailsCardInstallmentsPlanInterval `json:"interval"`
	// Type of installment plan, one of `fixed_count`, `revolving`, or `bonus`.
	Type PaymentRecordPaymentMethodDetailsCardInstallmentsPlanType `json:"type"`
}

// Installment details for this payment.
type PaymentRecordPaymentMethodDetailsCardInstallments struct {
	// Installment plan selected for the payment.
	Plan *PaymentRecordPaymentMethodDetailsCardInstallmentsPlan `json:"plan"`
}

// If this card has network token credentials, this contains the details of the network token credentials.
type PaymentRecordPaymentMethodDetailsCardNetworkToken struct {
	// Indicates if Stripe used a network token, either user provided or Stripe managed when processing the transaction.
	Used bool `json:"used"`
}

// Populated if this transaction used 3D Secure authentication.
type PaymentRecordPaymentMethodDetailsCardThreeDSecure struct {
	// For authenticated transactions: Indicates how the issuing bank authenticated the customer.
	AuthenticationFlow PaymentRecordPaymentMethodDetailsCardThreeDSecureAuthenticationFlow `json:"authentication_flow"`
	// The Electronic Commerce Indicator (ECI). A protocol-level field indicating what degree of authentication was performed.
	ElectronicCommerceIndicator PaymentRecordPaymentMethodDetailsCardThreeDSecureElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The exemption requested via 3DS and accepted by the issuer at authentication time.
	ExemptionIndicator PaymentRecordPaymentMethodDetailsCardThreeDSecureExemptionIndicator `json:"exemption_indicator"`
	// Whether Stripe requested the value of `exemption_indicator` in the transaction. This will depend on the outcome of Stripe's internal risk assessment.
	ExemptionIndicatorApplied bool `json:"exemption_indicator_applied"`
	// Indicates the outcome of 3D Secure authentication.
	Result PaymentRecordPaymentMethodDetailsCardThreeDSecureResult `json:"result"`
	// Additional information about why 3D Secure succeeded or failed, based on the `result`.
	ResultReason PaymentRecordPaymentMethodDetailsCardThreeDSecureResultReason `json:"result_reason"`
	// The version of 3D Secure that was used.
	Version PaymentRecordPaymentMethodDetailsCardThreeDSecureVersion `json:"version"`
}
type PaymentRecordPaymentMethodDetailsCardWalletApplePay struct {
	// Type of the apple_pay transaction, one of `apple_pay` or `apple_pay_later`.
	Type string `json:"type"`
}
type PaymentRecordPaymentMethodDetailsCardWalletGooglePay struct{}
type PaymentRecordPaymentMethodDetailsCardWalletLink struct {
	// The [funding source group code](https://docs.stripe.com/payments/link/link-payment-methods) applied to this Link payment at confirmation time.
	FundingSourceGroup string `json:"funding_source_group"`
}

// If this Card is part of a card wallet, this contains the details of the card wallet.
type PaymentRecordPaymentMethodDetailsCardWallet struct {
	ApplePay *PaymentRecordPaymentMethodDetailsCardWalletApplePay `json:"apple_pay,omitempty"`
	// (For tokenized numbers only.) The last four digits of the device account number.
	DynamicLast4 string                                                `json:"dynamic_last4,omitempty"`
	GooglePay    *PaymentRecordPaymentMethodDetailsCardWalletGooglePay `json:"google_pay,omitempty"`
	Link         *PaymentRecordPaymentMethodDetailsCardWalletLink      `json:"link,omitempty"`
	// The type of the card wallet, one of `apple_pay`, `google_pay`, or `link`. An additional hash is included on the Wallet subhash with a name matching this value. It contains additional information specific to the card wallet type.
	Type string `json:"type"`
}

// Details of the card used for this payment attempt.
type PaymentRecordPaymentMethodDetailsCard struct {
	// The authorization code of the payment.
	AuthorizationCode string `json:"authorization_code"`
	// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
	Brand PaymentRecordPaymentMethodDetailsCardBrand `json:"brand"`
	// When using manual capture, a future timestamp at which the charge will be automatically refunded if uncaptured.
	CaptureBefore int64 `json:"capture_before,omitempty"`
	// Check results by Card networks on Card address and CVC at time of payment.
	Checks *PaymentRecordPaymentMethodDetailsCardChecks `json:"checks"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// A high-level description of the type of cards issued in this range.
	Description string `json:"description,omitempty"`
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies this particular card number. You can use this attribute to check whether two customers who've signed up with you are using the same card number, for example. For payment methods that tokenize card information (Apple Pay, Google Pay), the tokenized number might be provided instead of the underlying card number.
	//
	// *As of May 1, 2021, card fingerprint in India for Connect changed to allow two fingerprints for the same card---one for India and one for the rest of the world.*
	Fingerprint string `json:"fingerprint,omitempty"`
	// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
	Funding PaymentRecordPaymentMethodDetailsCardFunding `json:"funding"`
	// Issuer identification number of the card.
	IIN string `json:"iin,omitempty"`
	// Installment details for this payment.
	Installments *PaymentRecordPaymentMethodDetailsCardInstallments `json:"installments"`
	// The name of the card's issuing bank.
	Issuer string `json:"issuer,omitempty"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
	// The merchant category code (MCC) for this payment attempt, as a four-digit string. For example, `5812`.
	MCC string `json:"mcc,omitempty"`
	// True if this payment was marked as MOTO and out of scope for SCA.
	MOTO bool `json:"moto,omitempty"`
	// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
	Network PaymentRecordPaymentMethodDetailsCardNetwork `json:"network"`
	// Advice code from the card network for the failed payment.
	NetworkAdviceCode string `json:"network_advice_code"`
	// Decline code from the card network for the failed payment.
	NetworkDeclineCode string `json:"network_decline_code"`
	// If this card has network token credentials, this contains the details of the network token credentials.
	NetworkToken *PaymentRecordPaymentMethodDetailsCardNetworkToken `json:"network_token,omitempty"`
	// This is used by the financial networks to identify a transaction. Visa calls this the Transaction ID, Mastercard calls this the Trace ID, and American Express calls this the Acquirer Reference Data. This value will be present if it is returned by the financial network in the authorization response, and null otherwise.
	NetworkTransactionID string `json:"network_transaction_id"`
	// The transaction type that was passed for an off-session, Merchant-Initiated transaction, one of `recurring`, `unscheduled`, or `installment`.
	StoredCredentialUsage PaymentRecordPaymentMethodDetailsCardStoredCredentialUsage `json:"stored_credential_usage"`
	// Populated if this transaction used 3D Secure authentication.
	ThreeDSecure *PaymentRecordPaymentMethodDetailsCardThreeDSecure `json:"three_d_secure"`
	// If this Card is part of a card wallet, this contains the details of the card wallet.
	Wallet *PaymentRecordPaymentMethodDetailsCardWallet `json:"wallet"`
}
type PaymentRecordPaymentMethodDetailsCardPresentBenefitsFRMealVoucher struct {
	// The 14-digit SIRET of the meal voucher acceptor used for this charge.
	Siret string `json:"siret"`
}
type PaymentRecordPaymentMethodDetailsCardPresentBenefits struct {
	FRMealVoucher *PaymentRecordPaymentMethodDetailsCardPresentBenefitsFRMealVoucher `json:"fr_meal_voucher,omitempty"`
	// Issuer of the benefit card utilized on this payment
	Issuer string `json:"issuer"`
}

// Fleet prompts and values collected for this transaction.
type PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatum struct {
	// The prompt that the Terminal SDK displays to collect this Fleet value.
	Prompt PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt `json:"prompt"`
	// Whether the collected value is printed on the receipt.
	ReceiptBehavior PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior `json:"receipt_behavior"`
	// The value collected for this Fleet prompt.
	Value string `json:"value"`
}
type PaymentRecordPaymentMethodDetailsCardPresentFleet struct {
	// Fleet prompts and values collected for this transaction.
	TransactionData []*PaymentRecordPaymentMethodDetailsCardPresentFleetTransactionDatum `json:"transaction_data"`
}
type PaymentRecordPaymentMethodDetailsCardPresentMulticapture struct {
	// Indicates whether or not multiple captures are supported.
	Status PaymentRecordPaymentMethodDetailsCardPresentMulticaptureStatus `json:"status"`
}

// Details about payments collected offline.
type PaymentRecordPaymentMethodDetailsCardPresentOffline struct {
	// Time at which the payment was collected while offline
	StoredAt int64 `json:"stored_at"`
	// The method used to process this payment method offline. Only deferred is allowed.
	Type PaymentRecordPaymentMethodDetailsCardPresentOfflineType `json:"type"`
}

// Whether the PaymentIntent can be reauthorized or not.
type PaymentRecordPaymentMethodDetailsCardPresentReauthorization struct {
	// Indicates whether or not the reauthorization feature is supported.
	Status PaymentRecordPaymentMethodDetailsCardPresentReauthorizationStatus `json:"status"`
}

// A message from the card issuer to show to the cardholder, and where it must be shown.
type PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessage struct {
	// Where the message must be printed or displayed. An empty list means the message must not be shown.
	Destinations []PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination `json:"destinations"`
	// The message from the card issuer, such as the remaining balance.
	Value string `json:"value"`
}

// A collection of fields required to be displayed on receipts. Only required for EMV transactions.
type PaymentRecordPaymentMethodDetailsCardPresentReceipt struct {
	// The type of account being debited or credited
	AccountType PaymentRecordPaymentMethodDetailsCardPresentReceiptAccountType `json:"account_type,omitempty"`
	// The Application Cryptogram, a unique value generated by the card to authenticate the transaction with issuers.
	ApplicationCryptogram string `json:"application_cryptogram"`
	// The Application Identifier (AID) on the card used to determine which networks are eligible to process the transaction. Referenced from EMV tag 9F12, data encoded on the card's chip.
	ApplicationPreferredName string `json:"application_preferred_name"`
	// Identifier for this transaction.
	AuthorizationCode string `json:"authorization_code"`
	// EMV tag 8A. A code returned by the card issuer.
	AuthorizationResponseCode string `json:"authorization_response_code"`
	// A message from the card issuer to show to the cardholder, and where it must be shown.
	CardholderMessage *PaymentRecordPaymentMethodDetailsCardPresentReceiptCardholderMessage `json:"cardholder_message,omitempty"`
	// Describes the method used by the cardholder to verify ownership of the card. One of the following: `approval`, `failure`, `none`, `offline_pin`, `offline_pin_and_signature`, `online_pin`, or `signature`.
	CardholderVerificationMethod string `json:"cardholder_verification_method"`
	// Similar to the application_preferred_name, identifying the applications (AIDs) available on the card. Referenced from EMV tag 84.
	DedicatedFileName string `json:"dedicated_file_name"`
	// A 5-byte string that records the checks and validations that occur between the card and the terminal. These checks determine how the terminal processes the transaction and what risk tolerance is acceptable. Referenced from EMV Tag 95.
	TerminalVerificationResults string `json:"terminal_verification_results"`
	// An indication of which steps were completed during the card read process. Referenced from EMV Tag 9B.
	TransactionStatusInformation string `json:"transaction_status_information"`
}
type PaymentRecordPaymentMethodDetailsCardPresentWallet struct {
	// The type of mobile wallet, one of `apple_pay`, `google_pay`, `samsung_pay`, or `unknown`.
	Type PaymentRecordPaymentMethodDetailsCardPresentWalletType `json:"type"`
}
type PaymentRecordPaymentMethodDetailsCardPresent struct {
	// The authorized amount
	AmountAuthorized int64                                                 `json:"amount_authorized"`
	Benefits         *PaymentRecordPaymentMethodDetailsCardPresentBenefits `json:"benefits,omitempty"`
	// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
	Brand string `json:"brand"`
	// The [product code](https://stripe.com/docs/card-product-codes) that identifies the specific program or product associated with a card.
	BrandProduct string `json:"brand_product"`
	// When using manual capture, a future timestamp after which the charge will be automatically refunded if uncaptured.
	CaptureBefore int64 `json:"capture_before,omitempty"`
	// The cardholder name as read from the card, in [ISO 7813](https://en.wikipedia.org/wiki/ISO/IEC_7813) format. May include alphanumeric characters, special characters and first/last name separator (`/`). In some cases, the cardholder name may not be available depending on how the issuer has configured the card. Cardholder name is typically not available on swipe or contactless payments, such as those made with Apple Pay and Google Pay.
	CardholderName string `json:"cardholder_name"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// A high-level description of the type of cards issued in this range. (For internal use only and not typically available in standard API requests.)
	Description string `json:"description,omitempty"`
	// Authorization response cryptogram.
	EmvAuthData string `json:"emv_auth_data"`
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies this particular card number. You can use this attribute to check whether two customers who've signed up with you are using the same card number, for example. For payment methods that tokenize card information (Apple Pay, Google Pay), the tokenized number might be provided instead of the underlying card number.
	//
	// *As of May 1, 2021, card fingerprint in India for Connect changed to allow two fingerprints for the same card---one for India and one for the rest of the world.*
	Fingerprint string                                             `json:"fingerprint"`
	Fleet       *PaymentRecordPaymentMethodDetailsCardPresentFleet `json:"fleet,omitempty"`
	// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
	Funding string `json:"funding"`
	// ID of a card PaymentMethod generated from the card_present PaymentMethod that may be attached to a Customer for future transactions. Only present if it was possible to generate a card PaymentMethod.
	GeneratedCard string `json:"generated_card"`
	// Issuer identification number of the card. (For internal use only and not typically available in standard API requests.)
	IIN string `json:"iin,omitempty"`
	// Whether this [PaymentIntent](https://docs.stripe.com/api/payment_intents) is eligible for incremental authorizations. Request support using [request_incremental_authorization_support](https://docs.stripe.com/api/payment_intents/create#create_payment_intent-payment_method_options-card_present-request_incremental_authorization_support).
	IncrementalAuthorizationSupported bool `json:"incremental_authorization_supported"`
	// The name of the card's issuing bank. (For internal use only and not typically available in standard API requests.)
	Issuer string `json:"issuer,omitempty"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
	// ID of the [location](https://docs.stripe.com/api/terminal/locations) that this transaction's reader is assigned to.
	Location     string                                                    `json:"location,omitempty"`
	Multicapture *PaymentRecordPaymentMethodDetailsCardPresentMulticapture `json:"multicapture,omitempty"`
	// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
	Network string `json:"network"`
	// This is used by the financial networks to identify a transaction. Visa calls this the Transaction ID, Mastercard calls this the Trace ID, and American Express calls this the Acquirer Reference Data. This value will be present if it is returned by the financial network in the authorization response, and null otherwise.
	NetworkTransactionID string `json:"network_transaction_id"`
	// Details about payments collected offline.
	Offline *PaymentRecordPaymentMethodDetailsCardPresentOffline `json:"offline"`
	// Defines whether the authorized amount can be over-captured or not
	OvercaptureSupported bool `json:"overcapture_supported"`
	// The languages that the issuing bank recommends using for localizing any customer-facing text, as read from the card. Referenced from EMV tag 5F2D, data encoded on the card's chip.
	PreferredLocales []string `json:"preferred_locales"`
	// ID of the [reader](https://docs.stripe.com/api/terminal/readers) this transaction was made on.
	Reader string `json:"reader,omitempty"`
	// How card details were read in this transaction.
	ReadMethod PaymentRecordPaymentMethodDetailsCardPresentReadMethod `json:"read_method"`
	// Whether the PaymentIntent can be reauthorized or not.
	Reauthorization *PaymentRecordPaymentMethodDetailsCardPresentReauthorization `json:"reauthorization,omitempty"`
	// The time at which the associated PaymentIntent will transition to a terminal state if it is not reauthorized.
	ReauthorizeBefore int64 `json:"reauthorize_before,omitempty"`
	// A collection of fields required to be displayed on receipts. Only required for EMV transactions.
	Receipt *PaymentRecordPaymentMethodDetailsCardPresentReceipt `json:"receipt"`
	// The retrieval reference number assigned to this transaction.
	RetrievalReferenceNumber string                                              `json:"retrieval_reference_number,omitempty"`
	Wallet                   *PaymentRecordPaymentMethodDetailsCardPresentWallet `json:"wallet,omitempty"`
}
type PaymentRecordPaymentMethodDetailsCarecredit struct{}
type PaymentRecordPaymentMethodDetailsCashApp struct {
	// A unique and immutable identifier assigned by Cash App to every buyer.
	BuyerID string `json:"buyer_id"`
	// A public identifier for buyers using Cash App.
	Cashtag string `json:"cashtag"`
	// A unique and immutable identifier of payments assigned by Cash App.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsCrypto struct {
	// The amount received for the crypto payment.
	AmountReceived int64 `json:"amount_received,omitempty"`
	// The amount requested for the crypto payment.
	AmountRequested int64 `json:"amount_requested,omitempty"`
	// The wallet address of the customer.
	BuyerAddress string `json:"buyer_address,omitempty"`
	// The blockchain network that the transaction was sent on.
	Network PaymentRecordPaymentMethodDetailsCryptoNetwork `json:"network,omitempty"`
	// The token currency that the transaction was sent with.
	TokenCurrency PaymentRecordPaymentMethodDetailsCryptoTokenCurrency `json:"token_currency,omitempty"`
	// The blockchain transaction hash of the crypto payment.
	TransactionHash string `json:"transaction_hash,omitempty"`
}

// Custom Payment Methods represent Payment Method types not modeled directly in
// the Stripe API. This resource consists of details about the custom payment method
// used for this payment attempt.
type PaymentRecordPaymentMethodDetailsCustom struct {
	// Display name for the custom (user-defined) payment method type used to make this payment.
	DisplayName string `json:"display_name"`
	// The custom payment method type associated with this payment.
	Type string `json:"type"`
}
type PaymentRecordPaymentMethodDetailsCustomerBalance struct{}
type PaymentRecordPaymentMethodDetailsDbarai struct{}
type PaymentRecordPaymentMethodDetailsEPS struct {
	// The customer's bank. Should be one of `arzte_und_apotheker_bank`, `austrian_anadi_bank_ag`, `bank_austria`, `bankhaus_carl_spangler`, `bankhaus_schelhammer_und_schattera_ag`, `bawag_psk_ag`, `bks_bank_ag`, `brull_kallmus_bank_ag`, `btv_vier_lander_bank`, `capital_bank_grawe_gruppe_ag`, `deutsche_bank_ag`, `dolomitenbank`, `easybank_ag`, `erste_bank_und_sparkassen`, `hypo_alpeadriabank_international_ag`, `hypo_noe_lb_fur_niederosterreich_u_wien`, `hypo_oberosterreich_salzburg_steiermark`, `hypo_tirol_bank_ag`, `hypo_vorarlberg_bank_ag`, `hypo_bank_burgenland_aktiengesellschaft`, `marchfelder_bank`, `oberbank_ag`, `raiffeisen_bankengruppe_osterreich`, `schoellerbank_ag`, `sparda_bank_wien`, `volksbank_gruppe`, `volkskreditbank_ag`, or `vr_bank_braunau`
	Bank PaymentRecordPaymentMethodDetailsEPSBank `json:"bank"`
	// Owner's verified full name. Values are verified or provided by EPS directly (if supported) at the time of authorization or settlement. They cannot be set or mutated. EPS rarely provides this information so the attribute is usually empty.
	VerifiedName string `json:"verified_name"`
}
type PaymentRecordPaymentMethodDetailsFPX struct {
	// Account holder type, if provided. Can be one of `individual` or `company`.
	AccountHolderType PaymentRecordPaymentMethodDetailsFPXAccountHolderType `json:"account_holder_type"`
	// The customer's bank. Can be one of `affin_bank`, `agrobank`, `alliance_bank`, `ambank`, `bank_islam`, `bank_muamalat`, `bnp_paribas`, `bank_rakyat`, `bsn`, `cimb`, `citibank`, `hong_leong_bank`, `hsbc`, `kfh`, `maybank2u`, `ocbc`, `public_bank`, `rhb`, `standard_chartered`, `uob`, `deutsche_bank`, `maybank2e`, `mbsb_bank`, `pb_enterprise`, or `bank_of_china`.
	Bank PaymentRecordPaymentMethodDetailsFPXBank `json:"bank"`
	// Unique transaction id generated by FPX for every request from the merchant
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsGetflex struct{}

// The balance of the gift card after the transaction.
type PaymentRecordPaymentMethodDetailsGiftCardBalance struct {
	// The balance amount in the smallest currency unit.
	Amount int64 `json:"amount"`
	// The currency of the balance.
	Currency Currency `json:"currency"`
}
type PaymentRecordPaymentMethodDetailsGiftCard struct {
	// The balance of the gift card after the transaction.
	Balance *PaymentRecordPaymentMethodDetailsGiftCardBalance `json:"balance"`
	// The brand of the gift card.
	Brand PaymentRecordPaymentMethodDetailsGiftCardBrand `json:"brand"`
	// The expiration month of the gift card.
	ExpMonth int64 `json:"exp_month"`
	// The expiration year of the gift card.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies this particular gift card number. You can use this attribute to check whether two transactions were made using the same gift card.
	Fingerprint string `json:"fingerprint"`
	// The first six digits of the gift card number.
	First6 string `json:"first6"`
	// The last four digits of the gift card number.
	Last4 string `json:"last4"`
	// ID of the [location](https://docs.stripe.com/api/terminal/locations) that this transaction's reader is assigned to.
	Location string `json:"location,omitempty"`
	// ID of the [reader](https://docs.stripe.com/api/terminal/readers) this transaction was made on.
	Reader string `json:"reader,omitempty"`
	// The transaction ID from the gift card processor.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsGiropay struct {
	// Bank code of bank associated with the bank account.
	BankCode string `json:"bank_code"`
	// Name of the bank associated with the bank account.
	BankName string `json:"bank_name"`
	// Bank Identifier Code of the bank associated with the bank account.
	BIC string `json:"bic"`
	// Owner's verified full name. Values are verified or provided by Giropay directly (if supported) at the time of authorization or settlement. They cannot be set or mutated. Giropay rarely provides this information so the attribute is usually empty.
	VerifiedName string `json:"verified_name"`
}
type PaymentRecordPaymentMethodDetailsGopay struct{}
type PaymentRecordPaymentMethodDetailsGrabpay struct {
	// Unique transaction id generated by GrabPay
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsIDBankTransfer struct {
	// Account number of the bank account to transfer funds to.
	AccountNumber string `json:"account_number"`
	// Bank where the account is located.
	Bank PaymentRecordPaymentMethodDetailsIDBankTransferBank `json:"bank"`
	// Local bank code of the bank.
	BankCode string `json:"bank_code,omitempty"`
	// Name of the bank associated with the bank account.
	BankName string `json:"bank_name,omitempty"`
	// Merchant name and billing details name, for the customer to check for the correct merchant when performing the bank transfer.
	DisplayName string `json:"display_name,omitempty"`
}
type PaymentRecordPaymentMethodDetailsIDEAL struct {
	// The customer's bank. Can be one of `abn_amro`, `adyen`, `asn_bank`, `bunq`, `buut`, `finom`, `handelsbanken`, `ing`, `knab`, `mollie`, `moneyou`, `n26`, `nn`, `rabobank`, `regiobank`, `revolut`, `sns_bank`, `triodos_bank`, `van_lanschot`, or `yoursafe`.
	Bank PaymentRecordPaymentMethodDetailsIDEALBank `json:"bank"`
	// The Bank Identifier Code of the customer's bank.
	BIC PaymentRecordPaymentMethodDetailsIDEALBIC `json:"bic"`
	// The ID of the SEPA Direct Debit PaymentMethod which was generated by this Charge.
	GeneratedSEPADebit *PaymentMethod `json:"generated_sepa_debit"`
	// The mandate for the SEPA Direct Debit PaymentMethod which was generated by this Charge.
	GeneratedSEPADebitMandate *Mandate `json:"generated_sepa_debit_mandate"`
	// Last four characters of the IBAN.
	IBANLast4 string `json:"iban_last4"`
	// Unique transaction ID generated by iDEAL.
	TransactionID string `json:"transaction_id"`
	// Owner's verified full name. Values are verified or provided by iDEAL directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	VerifiedName string `json:"verified_name"`
}

// A collection of fields required to be displayed on receipts. Only required for EMV transactions.
type PaymentRecordPaymentMethodDetailsInteracPresentReceipt struct {
	// The type of account being debited or credited
	AccountType PaymentRecordPaymentMethodDetailsInteracPresentReceiptAccountType `json:"account_type,omitempty"`
	// The Application Cryptogram, a unique value generated by the card to authenticate the transaction with issuers.
	ApplicationCryptogram string `json:"application_cryptogram"`
	// The Application Identifier (AID) on the card used to determine which networks are eligible to process the transaction. Referenced from EMV tag 9F12, data encoded on the card's chip.
	ApplicationPreferredName string `json:"application_preferred_name"`
	// Identifier for this transaction.
	AuthorizationCode string `json:"authorization_code"`
	// EMV tag 8A. A code returned by the card issuer.
	AuthorizationResponseCode string `json:"authorization_response_code"`
	// Describes the method used by the cardholder to verify ownership of the card. One of the following: `approval`, `failure`, `none`, `offline_pin`, `offline_pin_and_signature`, `online_pin`, or `signature`.
	CardholderVerificationMethod string `json:"cardholder_verification_method"`
	// Similar to the application_preferred_name, identifying the applications (AIDs) available on the card. Referenced from EMV tag 84.
	DedicatedFileName string `json:"dedicated_file_name"`
	// A 5-byte string that records the checks and validations that occur between the card and the terminal. These checks determine how the terminal processes the transaction and what risk tolerance is acceptable. Referenced from EMV Tag 95.
	TerminalVerificationResults string `json:"terminal_verification_results"`
	// An indication of which steps were completed during the card read process. Referenced from EMV Tag 9B.
	TransactionStatusInformation string `json:"transaction_status_information"`
}
type PaymentRecordPaymentMethodDetailsInteracPresent struct {
	// Card brand. Can be `interac`, `mastercard` or `visa`.
	Brand string `json:"brand"`
	// The cardholder name as read from the card, in [ISO 7813](https://en.wikipedia.org/wiki/ISO/IEC_7813) format. May include alphanumeric characters, special characters and first/last name separator (`/`). In some cases, the cardholder name may not be available depending on how the issuer has configured the card. Cardholder name is typically not available on swipe or contactless payments, such as those made with Apple Pay and Google Pay.
	CardholderName string `json:"cardholder_name"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// A high-level description of the type of cards issued in this range. (For internal use only and not typically available in standard API requests.)
	Description string `json:"description,omitempty"`
	// Authorization response cryptogram.
	EmvAuthData string `json:"emv_auth_data"`
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies this particular card number. You can use this attribute to check whether two customers who've signed up with you are using the same card number, for example. For payment methods that tokenize card information (Apple Pay, Google Pay), the tokenized number might be provided instead of the underlying card number.
	//
	// *As of May 1, 2021, card fingerprint in India for Connect changed to allow two fingerprints for the same card---one for India and one for the rest of the world.*
	Fingerprint string `json:"fingerprint"`
	// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
	Funding string `json:"funding"`
	// ID of a card PaymentMethod generated from the card_present PaymentMethod that may be attached to a Customer for future transactions. Only present if it was possible to generate a card PaymentMethod.
	GeneratedCard string `json:"generated_card"`
	// Issuer identification number of the card. (For internal use only and not typically available in standard API requests.)
	IIN string `json:"iin,omitempty"`
	// The name of the card's issuing bank. (For internal use only and not typically available in standard API requests.)
	Issuer string `json:"issuer,omitempty"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
	// ID of the [location](https://docs.stripe.com/api/terminal/locations) that this transaction's reader is assigned to.
	Location string `json:"location,omitempty"`
	// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
	Network string `json:"network"`
	// This is used by the financial networks to identify a transaction. Visa calls this the Transaction ID, Mastercard calls this the Trace ID, and American Express calls this the Acquirer Reference Data. This value will be present if it is returned by the financial network in the authorization response, and null otherwise.
	NetworkTransactionID string `json:"network_transaction_id"`
	// The languages that the issuing bank recommends using for localizing any customer-facing text, as read from the card. Referenced from EMV tag 5F2D, data encoded on the card's chip.
	PreferredLocales []string `json:"preferred_locales"`
	// ID of the [reader](https://docs.stripe.com/api/terminal/readers) this transaction was made on.
	Reader string `json:"reader,omitempty"`
	// How card details were read in this transaction.
	ReadMethod PaymentRecordPaymentMethodDetailsInteracPresentReadMethod `json:"read_method"`
	// A collection of fields required to be displayed on receipts. Only required for EMV transactions.
	Receipt *PaymentRecordPaymentMethodDetailsInteracPresentReceipt `json:"receipt"`
}
type PaymentRecordPaymentMethodDetailsKakaoPay struct {
	// A unique identifier for the buyer as determined by the local payment processor.
	BuyerID string `json:"buyer_id"`
	// The Kakao Pay transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}

// The payer's address
type PaymentRecordPaymentMethodDetailsKlarnaPayerDetailsAddress struct {
	// The payer address country
	Country string `json:"country"`
}

// The payer details for this transaction.
type PaymentRecordPaymentMethodDetailsKlarnaPayerDetails struct {
	// The payer's address
	Address *PaymentRecordPaymentMethodDetailsKlarnaPayerDetailsAddress `json:"address"`
}
type PaymentRecordPaymentMethodDetailsKlarna struct {
	// ID of the [location](https://docs.stripe.com/api/terminal/locations) that this transaction's reader is assigned to.
	Location string `json:"location,omitempty"`
	// The payer details for this transaction.
	PayerDetails *PaymentRecordPaymentMethodDetailsKlarnaPayerDetails `json:"payer_details"`
	// The Klarna payment method used for this transaction. Can be one of `pay_later`, `pay_now`, `pay_with_financing`, or `pay_in_installments`
	PaymentMethodCategory string `json:"payment_method_category"`
	// Preferred language of the Klarna authorization page that the customer is redirected to. Can be one of `de-AT`, `en-AT`, `nl-BE`, `fr-BE`, `en-BE`, `de-DE`, `en-DE`, `da-DK`, `en-DK`, `es-ES`, `en-ES`, `fi-FI`, `sv-FI`, `en-FI`, `en-GB`, `en-IE`, `it-IT`, `en-IT`, `nl-NL`, `en-NL`, `nb-NO`, `en-NO`, `sv-SE`, `en-SE`, `en-US`, `es-US`, `fr-FR`, `en-FR`, `cs-CZ`, `en-CZ`, `ro-RO`, `en-RO`, `el-GR`, `en-GR`, `en-AU`, `en-NZ`, `en-CA`, `fr-CA`, `pl-PL`, `en-PL`, `pt-PT`, `en-PT`, `de-CH`, `fr-CH`, `it-CH`, or `en-CH`
	PreferredLocale string `json:"preferred_locale"`
	// ID of the [reader](https://docs.stripe.com/api/terminal/readers) this transaction was made on.
	Reader string `json:"reader,omitempty"`
}

// If the payment succeeded, this contains the details of the convenience store where the payment was completed.
type PaymentRecordPaymentMethodDetailsKonbiniStore struct {
	// The name of the convenience store chain where the payment was completed.
	Chain PaymentRecordPaymentMethodDetailsKonbiniStoreChain `json:"chain"`
}
type PaymentRecordPaymentMethodDetailsKonbini struct {
	// If the payment succeeded, this contains the details of the convenience store where the payment was completed.
	Store *PaymentRecordPaymentMethodDetailsKonbiniStore `json:"store"`
}
type PaymentRecordPaymentMethodDetailsKrCard struct {
	// The local credit or debit card brand.
	Brand PaymentRecordPaymentMethodDetailsKrCardBrand `json:"brand"`
	// A unique identifier for the buyer as determined by the local payment processor.
	BuyerID string `json:"buyer_id"`
	// The last four digits of the card. This may not be present for American Express cards.
	Last4 string `json:"last4"`
	// The Korean Card transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}

// Check results by Card networks on Card address and CVC at time of payment.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecks struct {
	// If you provide a value for `address.line1`, the check result is one of `pass`, `fail`, `unavailable`, or `unchecked`.
	AddressLine1Check PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressLine1Check `json:"address_line1_check"`
	// If you provide an address postal code, the check result is one of `pass`, `fail`, `unavailable`, or `unchecked`.
	AddressPostalCodeCheck PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksAddressPostalCodeCheck `json:"address_postal_code_check"`
	// If you provide a CVC, the check results is one of `pass`, `fail`, `unavailable`, or `unchecked`.
	CVCCheck PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecksCVCCheck `json:"cvc_check"`
}

// If this card has network token credentials, this contains the details of the network token credentials.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkToken struct {
	// Indicates if Stripe used a network token, either user provided or Stripe managed when processing the transaction.
	Used bool `json:"used"`
}

// Populated if this transaction used 3D Secure authentication.
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecure struct {
	// For authenticated transactions: Indicates how the issuing bank authenticated the customer.
	AuthenticationFlow PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureAuthenticationFlow `json:"authentication_flow"`
	// The Electronic Commerce Indicator (ECI). A protocol-level field indicating what degree of authentication was performed.
	ElectronicCommerceIndicator PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureElectronicCommerceIndicator `json:"electronic_commerce_indicator"`
	// The exemption requested via 3DS and accepted by the issuer at authentication time.
	ExemptionIndicator PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureExemptionIndicator `json:"exemption_indicator"`
	// Whether Stripe requested the value of `exemption_indicator` in the transaction. This will depend on the outcome of Stripe's internal risk assessment.
	ExemptionIndicatorApplied bool `json:"exemption_indicator_applied"`
	// Indicates the outcome of 3D Secure authentication.
	Result PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResult `json:"result"`
	// Additional information about why 3D Secure succeeded or failed, based on the `result`.
	ResultReason PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureResultReason `json:"result_reason"`
	// The version of 3D Secure that was used.
	Version PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecureVersion `json:"version"`
}
type PaymentRecordPaymentMethodDetailsLinkFundingSourceCard struct {
	// The authorization code of the payment.
	AuthorizationCode string `json:"authorization_code"`
	// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
	Brand PaymentRecordPaymentMethodDetailsLinkFundingSourceCardBrand `json:"brand"`
	// Check results by Card networks on Card address and CVC at time of payment.
	Checks *PaymentRecordPaymentMethodDetailsLinkFundingSourceCardChecks `json:"checks"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// A high-level description of the type of cards issued in this range.
	Description string `json:"description,omitempty"`
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies this particular card number. You can use this attribute to check whether two customers who've signed up with you are using the same card number, for example. For payment methods that tokenize card information (Apple Pay, Google Pay), the tokenized number might be provided instead of the underlying card number.
	//
	// *As of May 1, 2021, card fingerprint in India for Connect changed to allow two fingerprints for the same card---one for India and one for the rest of the world.*
	Fingerprint string `json:"fingerprint,omitempty"`
	// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
	Funding PaymentRecordPaymentMethodDetailsLinkFundingSourceCardFunding `json:"funding"`
	// Issuer identification number of the card.
	IIN string `json:"iin,omitempty"`
	// The name of the card's issuing bank.
	Issuer string `json:"issuer,omitempty"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
	// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
	Network PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetwork `json:"network"`
	// Advice code from the card network for the failed payment.
	NetworkAdviceCode string `json:"network_advice_code"`
	// Decline code from the card network for the failed payment.
	NetworkDeclineCode string `json:"network_decline_code"`
	// If this card has network token credentials, this contains the details of the network token credentials.
	NetworkToken *PaymentRecordPaymentMethodDetailsLinkFundingSourceCardNetworkToken `json:"network_token,omitempty"`
	// This is used by the financial networks to identify a transaction. Visa calls this the Transaction ID, Mastercard calls this the Trace ID, and American Express calls this the Acquirer Reference Data. This value will be present if it is returned by the financial network in the authorization response, and null otherwise.
	NetworkTransactionID string `json:"network_transaction_id"`
	// Populated if this transaction used 3D Secure authentication.
	ThreeDSecure *PaymentRecordPaymentMethodDetailsLinkFundingSourceCardThreeDSecure `json:"three_d_secure"`
}

// The underlying funding sources used to fund the Link payment.
type PaymentRecordPaymentMethodDetailsLinkFundingSource struct {
	Card *PaymentRecordPaymentMethodDetailsLinkFundingSourceCard `json:"card,omitempty"`
	// The type of the underlying funding source.
	Type PaymentRecordPaymentMethodDetailsLinkFundingSourceType `json:"type"`
}
type PaymentRecordPaymentMethodDetailsLink struct {
	// Two-letter ISO code representing the funding source country beneath the Link payment. You could use this attribute to get a sense of international fees.
	Country string `json:"country"`
	// The [funding source group code](https://docs.stripe.com/payments/link/link-payment-methods) applied to this Link payment at confirmation time.
	FundingSourceGroup string `json:"funding_source_group,omitempty"`
	// The underlying funding sources used to fund the Link payment.
	FundingSources []*PaymentRecordPaymentMethodDetailsLinkFundingSource `json:"funding_sources,omitempty"`
}
type PaymentRecordPaymentMethodDetailsMbWay struct{}
type PaymentRecordPaymentMethodDetailsMerpay struct{}

// Internal card details
type PaymentRecordPaymentMethodDetailsMobilepayCard struct {
	// Brand of the card used in the transaction
	Brand string `json:"brand"`
	// Two-letter ISO code representing the country of the card
	Country string `json:"country"`
	// Two digit number representing the card's expiration month
	ExpMonth int64 `json:"exp_month"`
	// Two digit number representing the card's expiration year
	ExpYear int64 `json:"exp_year"`
	// The last 4 digits of the card
	Last4 string `json:"last4"`
}
type PaymentRecordPaymentMethodDetailsMobilepay struct {
	// Internal card details
	Card *PaymentRecordPaymentMethodDetailsMobilepayCard `json:"card"`
}
type PaymentRecordPaymentMethodDetailsMomo struct {
	// Uniquely identifies this particular MoMo account. You can use this attribute to check whether two MoMo accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// ID of the multi-use Mandate created by, or used to make, this MoMo payment.
	Mandate string `json:"mandate,omitempty"`
}
type PaymentRecordPaymentMethodDetailsMultibanco struct {
	// Entity number associated with this Multibanco payment.
	Entity string `json:"entity"`
	// Reference number associated with this Multibanco payment.
	Reference string `json:"reference"`
}
type PaymentRecordPaymentMethodDetailsNaverPay struct {
	// A unique identifier for the buyer as determined by the local payment processor.
	BuyerID string `json:"buyer_id"`
	// The Naver Pay transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsNzBankAccount struct {
	// The name on the bank account. Only present if the account holder name is different from the name of the authorized signatory collected in the PaymentMethod's billing details.
	AccountHolderName string `json:"account_holder_name"`
	// The numeric code for the bank account's bank.
	BankCode string `json:"bank_code"`
	// The name of the bank.
	BankName string `json:"bank_name"`
	// The numeric code for the bank account's bank branch.
	BranchCode string `json:"branch_code"`
	// Estimated date to debit the customer's bank account. A date string in YYYY-MM-DD format.
	ExpectedDebitDate string `json:"expected_debit_date,omitempty"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// The payment reference for this transaction. Your customer's bank can use it to locate the payment.
	PaymentReference string `json:"payment_reference"`
	// The suffix of the bank account number.
	Suffix string `json:"suffix"`
}
type PaymentRecordPaymentMethodDetailsOXXO struct {
	// OXXO reference number
	Number string `json:"number"`
}
type PaymentRecordPaymentMethodDetailsP24 struct {
	// The customer's bank. Can be one of `ing`, `citi_handlowy`, `tmobile_usbugi_bankowe`, `plus_bank`, `etransfer_pocztowy24`, `banki_spbdzielcze`, `bank_nowy_bfg_sa`, `getin_bank`, `velobank`, `blik`, `noble_pay`, `ideabank`, `envelobank`, `santander_przelew24`, `nest_przelew`, `mbank_mtransfer`, `inteligo`, `pbac_z_ipko`, `bnp_paribas`, `credit_agricole`, `toyota_bank`, `bank_pekao_sa`, `volkswagen_bank`, `bank_millennium`, `alior_bank`, or `boz`.
	Bank PaymentRecordPaymentMethodDetailsP24Bank `json:"bank"`
	// Unique reference for this Przelewy24 payment.
	Reference string `json:"reference"`
	// Owner's verified full name. Values are verified or provided by Przelewy24 directly (if supported) at the time of authorization or settlement. They cannot be set or mutated. Przelewy24 rarely provides this information so the attribute is usually empty.
	VerifiedName string `json:"verified_name"`
}
type PaymentRecordPaymentMethodDetailsPayByBank struct{}
type PaymentRecordPaymentMethodDetailsPayco struct {
	// A unique identifier for the buyer as determined by the local payment processor.
	BuyerID string `json:"buyer_id"`
	// The Payco transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsPayNow struct {
	// ID of the [location](https://docs.stripe.com/api/terminal/locations) that this transaction's reader is assigned to.
	Location string `json:"location,omitempty"`
	// ID of the [reader](https://docs.stripe.com/api/terminal/readers) this transaction was made on.
	Reader string `json:"reader,omitempty"`
	// Reference number associated with this PayNow payment
	Reference string `json:"reference"`
}

// The level of protection offered as defined by PayPal Seller Protection for Merchants, for this transaction.
type PaymentRecordPaymentMethodDetailsPaypalSellerProtection struct {
	// An array of conditions that are covered for the transaction, if applicable.
	DisputeCategories []PaymentRecordPaymentMethodDetailsPaypalSellerProtectionDisputeCategory `json:"dispute_categories"`
	// Indicates whether the transaction is eligible for PayPal's seller protection.
	Status PaymentRecordPaymentMethodDetailsPaypalSellerProtectionStatus `json:"status"`
}
type PaymentRecordPaymentMethodDetailsPaypal struct {
	// Two-letter ISO code representing the buyer's country. Values are provided by PayPal directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	Country string `json:"country"`
	// Owner's email. Values are provided by PayPal directly
	// (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	PayerEmail string `json:"payer_email"`
	// PayPal account PayerID. This identifier uniquely identifies the PayPal customer.
	PayerID string `json:"payer_id"`
	// Owner's full name. Values provided by PayPal directly
	// (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	PayerName string `json:"payer_name"`
	// The level of protection offered as defined by PayPal Seller Protection for Merchants, for this transaction.
	SellerProtection *PaymentRecordPaymentMethodDetailsPaypalSellerProtection `json:"seller_protection"`
	// The shipping address for the customer, as supplied by the merchant at the point of payment
	// execution. This shipping address will not be updated if the merchant updates the shipping
	// address on the PaymentIntent after the PaymentIntent was successfully confirmed.
	Shipping *Address `json:"shipping,omitempty"`
	// A unique ID generated by PayPal for this transaction.
	TransactionID string `json:"transaction_id"`
	// The shipping address for the customer, as supplied by the merchant at the point of payment
	// execution. This shipping address will not be updated if the merchant updates the shipping
	// address on the PaymentIntent after the PaymentIntent was successfully confirmed.
	VerifiedAddress *Address `json:"verified_address,omitempty"`
	// Owner's verified email. Values are verified or provided by PayPal directly
	// (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	VerifiedEmail string `json:"verified_email,omitempty"`
	// Owner's verified full name. Values are verified or provided by PayPal directly
	// (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	VerifiedName string `json:"verified_name,omitempty"`
}
type PaymentRecordPaymentMethodDetailsPaypay struct {
	// Uniquely identifies this particular PayPay account. You can use this attribute to check whether two PayPay accounts are the same.
	Fingerprint string `json:"fingerprint,omitempty"`
	// ID of the multi-use Mandate created by, or used to make, this PayPay payment.
	Mandate string `json:"mandate,omitempty"`
}
type PaymentRecordPaymentMethodDetailsPayto struct {
	// Bank-State-Branch number of the bank account.
	BSBNumber string `json:"bsb_number"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// ID of the mandate used to make this payment.
	Mandate string `json:"mandate,omitempty"`
	// The PayID alias for the bank account.
	PayID string `json:"pay_id"`
}
type PaymentRecordPaymentMethodDetailsPix struct {
	// Unique transaction id generated by BCB
	BankTransactionID string `json:"bank_transaction_id"`
	// ID of the multi use Mandate generated by the PaymentIntent or SetupIntent.
	Mandate string `json:"mandate,omitempty"`
}
type PaymentRecordPaymentMethodDetailsPromptPay struct {
	// Bill reference generated by PromptPay
	Reference string `json:"reference"`
}
type PaymentRecordPaymentMethodDetailsQris struct{}
type PaymentRecordPaymentMethodDetailsRakutenPay struct{}
type PaymentRecordPaymentMethodDetailsRechnung struct {
	// Payment portal URL.
	PaymentPortalURL string `json:"payment_portal_url"`
}
type PaymentRecordPaymentMethodDetailsRevolutPayFundingCard struct {
	// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
	Brand string `json:"brand"`
	// The [product code](https://stripe.com/docs/card-product-codes) that identifies the specific program or product associated with a card. (For internal use only and not typically available in standard API requests.)
	BrandProduct string `json:"brand_product,omitempty"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
	Funding string `json:"funding"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
}
type PaymentRecordPaymentMethodDetailsRevolutPayFunding struct {
	Card *PaymentRecordPaymentMethodDetailsRevolutPayFundingCard `json:"card,omitempty"`
	// Funding type of the underlying payment method.
	Type PaymentRecordPaymentMethodDetailsRevolutPayFundingType `json:"type"`
}
type PaymentRecordPaymentMethodDetailsRevolutPay struct {
	Funding *PaymentRecordPaymentMethodDetailsRevolutPayFunding `json:"funding,omitempty"`
	// The Revolut Pay transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsSamsungPay struct {
	// A unique identifier for the buyer as determined by the local payment processor.
	BuyerID string `json:"buyer_id"`
	// The Samsung Pay transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsSatispay struct {
	// The Satispay transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsScalapay struct {
	// The Scalapay transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsSEPACreditTransfer struct {
	// Name of the bank associated with the bank account.
	BankName string `json:"bank_name"`
	// Bank Identifier Code of the bank associated with the bank account.
	BIC string `json:"bic"`
	// IBAN of the bank account to transfer funds to.
	IBAN string `json:"iban"`
}
type PaymentRecordPaymentMethodDetailsSEPADebit struct {
	// Bank code of bank associated with the bank account.
	BankCode string `json:"bank_code"`
	// Branch code of bank associated with the bank account.
	BranchCode string `json:"branch_code"`
	// Two-letter ISO code representing the country the bank account is located in.
	Country string `json:"country"`
	// Estimated date to debit the customer's bank account. A date string in YYYY-MM-DD format.
	ExpectedDebitDate string `json:"expected_debit_date,omitempty"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Last four characters of the IBAN.
	Last4 string `json:"last4"`
	// Find the ID of the mandate used for this payment under the [payment_method_details.sepa_debit.mandate](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-sepa_debit-mandate) property on the Charge. Use this mandate ID to [retrieve the Mandate](https://docs.stripe.com/api/mandates/retrieve).
	Mandate string `json:"mandate"`
	// The payment reference for this transaction. Your customer's bank can use it to locate the payment.
	PaymentReference string `json:"payment_reference"`
}
type PaymentRecordPaymentMethodDetailsSequra struct {
	// The SeQura transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsSezzle struct{}
type PaymentRecordPaymentMethodDetailsShopeepay struct{}
type PaymentRecordPaymentMethodDetailsSofort struct {
	// Bank code of bank associated with the bank account.
	BankCode string `json:"bank_code"`
	// Name of the bank associated with the bank account.
	BankName string `json:"bank_name"`
	// Bank Identifier Code of the bank associated with the bank account.
	BIC string `json:"bic"`
	// Two-letter ISO code representing the country the bank account is located in.
	Country string `json:"country"`
	// The ID of the SEPA Direct Debit PaymentMethod which was generated by this Charge.
	GeneratedSEPADebit *PaymentMethod `json:"generated_sepa_debit"`
	// The mandate for the SEPA Direct Debit PaymentMethod which was generated by this Charge.
	GeneratedSEPADebitMandate *Mandate `json:"generated_sepa_debit_mandate"`
	// Last four characters of the IBAN.
	IBANLast4 string `json:"iban_last4"`
	// Preferred language of the SOFORT authorization page that the customer is redirected to. Can be one of `de`, `en`, `es`, `fr`, `it`, `nl`, or `pl`
	PreferredLanguage PaymentRecordPaymentMethodDetailsSofortPreferredLanguage `json:"preferred_language"`
	// Owner's verified full name. Values are verified or provided by SOFORT directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	VerifiedName string `json:"verified_name"`
}
type PaymentRecordPaymentMethodDetailsStripeAccount struct{}
type PaymentRecordPaymentMethodDetailsStripeBalance struct {
	// The connected account ID whose Stripe balance to use as the source of payment
	Account string `json:"account,omitempty"`
}
type PaymentRecordPaymentMethodDetailsSunbit struct {
	// The Sunbit transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsSwish struct {
	// Uniquely identifies the payer's Swish account. You can use this attribute to check whether two Swish transactions were paid for by the same payer
	Fingerprint string `json:"fingerprint"`
	// ID of the [location](https://docs.stripe.com/api/terminal/locations) that this transaction's reader is assigned to.
	Location string `json:"location,omitempty"`
	// Payer bank reference number for the payment
	PaymentReference string `json:"payment_reference"`
	// ID of the [reader](https://docs.stripe.com/api/terminal/readers) this transaction was made on.
	Reader string `json:"reader,omitempty"`
	// The last four digits of the Swish account phone number
	VerifiedPhoneLast4 string `json:"verified_phone_last4"`
}
type PaymentRecordPaymentMethodDetailsTamara struct {
	// The Tamara transaction ID associated with this payment.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsTossPay struct {
	// The buyer identifier provided by NICE for this Toss Pay account, when available.
	BuyerID string `json:"buyer_id"`
}
type PaymentRecordPaymentMethodDetailsTWINT struct {
	// ID of the multi use Mandate generated by the PaymentIntent or SetupIntent.
	Mandate string `json:"mandate,omitempty"`
}
type PaymentRecordPaymentMethodDetailsUpi struct {
	// Customer's unique Virtual Payment Address.
	Vpa string `json:"vpa"`
}
type PaymentRecordPaymentMethodDetailsUSBankAccount struct {
	// The type of entity that holds the account. This can be either 'individual' or 'company'.
	AccountHolderType PaymentRecordPaymentMethodDetailsUSBankAccountAccountHolderType `json:"account_holder_type"`
	// The type of the bank account. This can be either 'checking' or 'savings'.
	AccountType PaymentRecordPaymentMethodDetailsUSBankAccountAccountType `json:"account_type"`
	// Name of the bank associated with the bank account.
	BankName string `json:"bank_name"`
	// Estimated date to debit the customer's bank account. A date string in YYYY-MM-DD format.
	ExpectedDebitDate string `json:"expected_debit_date,omitempty"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// ID of the mandate used to make this payment.
	Mandate *Mandate `json:"mandate,omitempty"`
	// The ACH payment reference for this transaction.
	PaymentReference string `json:"payment_reference"`
	// NACHA ACH return code for a failed US bank account payment.
	ReturnCode string `json:"return_code,omitempty"`
	// The routing number for the bank account.
	RoutingNumber string `json:"routing_number"`
}

// Internal card details
type PaymentRecordPaymentMethodDetailsVippsCard struct {
	// Brand of the card used in the transaction
	Brand string `json:"brand"`
	// Two-letter ISO code representing the country of the card
	Country string `json:"country"`
	// Two digit number representing the card's expiration month
	ExpMonth int64 `json:"exp_month"`
	// Two digit number representing the card's expiration year
	ExpYear int64 `json:"exp_year"`
	// The last 4 digits of the card
	Last4 string `json:"last4"`
}
type PaymentRecordPaymentMethodDetailsVipps struct {
	// Internal card details
	Card *PaymentRecordPaymentMethodDetailsVippsCard `json:"card"`
	// The order reference that will be displayed to customers in the Vipps application
	Reference string `json:"reference"`
}
type PaymentRecordPaymentMethodDetailsWeChat struct{}
type PaymentRecordPaymentMethodDetailsWeChatPay struct {
	// Uniquely identifies this particular WeChat Pay account. You can use this attribute to check whether two WeChat accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// ID of the [location](https://docs.stripe.com/api/terminal/locations) that this transaction's reader is assigned to.
	Location string `json:"location,omitempty"`
	// ID of the [reader](https://docs.stripe.com/api/terminal/readers) this transaction was made on.
	Reader string `json:"reader,omitempty"`
	// Transaction ID of this particular WeChat Pay transaction.
	TransactionID string `json:"transaction_id"`
}
type PaymentRecordPaymentMethodDetailsZip struct{}

// Information about the Payment Method debited for this payment.
type PaymentRecordPaymentMethodDetails struct {
	ACHCreditTransfer *PaymentRecordPaymentMethodDetailsACHCreditTransfer `json:"ach_credit_transfer,omitempty"`
	ACHDebit          *PaymentRecordPaymentMethodDetailsACHDebit          `json:"ach_debit,omitempty"`
	ACSSDebit         *PaymentRecordPaymentMethodDetailsACSSDebit         `json:"acss_debit,omitempty"`
	AeonPay           *PaymentRecordPaymentMethodDetailsAeonPay           `json:"aeon_pay,omitempty"`
	Affirm            *PaymentRecordPaymentMethodDetailsAffirm            `json:"affirm,omitempty"`
	AfterpayClearpay  *PaymentRecordPaymentMethodDetailsAfterpayClearpay  `json:"afterpay_clearpay,omitempty"`
	Alipay            *PaymentRecordPaymentMethodDetailsAlipay            `json:"alipay,omitempty"`
	Alma              *PaymentRecordPaymentMethodDetailsAlma              `json:"alma,omitempty"`
	AmazonPay         *PaymentRecordPaymentMethodDetailsAmazonPay         `json:"amazon_pay,omitempty"`
	AUBECSDebit       *PaymentRecordPaymentMethodDetailsAUBECSDebit       `json:"au_becs_debit,omitempty"`
	AuPay             *PaymentRecordPaymentMethodDetailsAuPay             `json:"au_pay,omitempty"`
	BACSDebit         *PaymentRecordPaymentMethodDetailsBACSDebit         `json:"bacs_debit,omitempty"`
	Bancontact        *PaymentRecordPaymentMethodDetailsBancontact        `json:"bancontact,omitempty"`
	Billie            *PaymentRecordPaymentMethodDetailsBillie            `json:"billie,omitempty"`
	// The billing details associated with the method of payment.
	BillingDetails *PaymentRecordPaymentMethodDetailsBillingDetails `json:"billing_details"`
	Bizum          *PaymentRecordPaymentMethodDetailsBizum          `json:"bizum,omitempty"`
	BLIK           *PaymentRecordPaymentMethodDetailsBLIK           `json:"blik,omitempty"`
	Boleto         *PaymentRecordPaymentMethodDetailsBoleto         `json:"boleto,omitempty"`
	// Details of the card used for this payment attempt.
	Card        *PaymentRecordPaymentMethodDetailsCard        `json:"card,omitempty"`
	CardPresent *PaymentRecordPaymentMethodDetailsCardPresent `json:"card_present,omitempty"`
	Carecredit  *PaymentRecordPaymentMethodDetailsCarecredit  `json:"carecredit,omitempty"`
	CashApp     *PaymentRecordPaymentMethodDetailsCashApp     `json:"cashapp,omitempty"`
	Crypto      *PaymentRecordPaymentMethodDetailsCrypto      `json:"crypto,omitempty"`
	// Custom Payment Methods represent Payment Method types not modeled directly in
	// the Stripe API. This resource consists of details about the custom payment method
	// used for this payment attempt.
	Custom          *PaymentRecordPaymentMethodDetailsCustom          `json:"custom,omitempty"`
	CustomerBalance *PaymentRecordPaymentMethodDetailsCustomerBalance `json:"customer_balance,omitempty"`
	Dbarai          *PaymentRecordPaymentMethodDetailsDbarai          `json:"dbarai,omitempty"`
	EPS             *PaymentRecordPaymentMethodDetailsEPS             `json:"eps,omitempty"`
	FPX             *PaymentRecordPaymentMethodDetailsFPX             `json:"fpx,omitempty"`
	Getflex         *PaymentRecordPaymentMethodDetailsGetflex         `json:"getflex,omitempty"`
	GiftCard        *PaymentRecordPaymentMethodDetailsGiftCard        `json:"gift_card,omitempty"`
	Giropay         *PaymentRecordPaymentMethodDetailsGiropay         `json:"giropay,omitempty"`
	Gopay           *PaymentRecordPaymentMethodDetailsGopay           `json:"gopay,omitempty"`
	Grabpay         *PaymentRecordPaymentMethodDetailsGrabpay         `json:"grabpay,omitempty"`
	IDBankTransfer  *PaymentRecordPaymentMethodDetailsIDBankTransfer  `json:"id_bank_transfer,omitempty"`
	IDEAL           *PaymentRecordPaymentMethodDetailsIDEAL           `json:"ideal,omitempty"`
	InteracPresent  *PaymentRecordPaymentMethodDetailsInteracPresent  `json:"interac_present,omitempty"`
	KakaoPay        *PaymentRecordPaymentMethodDetailsKakaoPay        `json:"kakao_pay,omitempty"`
	Klarna          *PaymentRecordPaymentMethodDetailsKlarna          `json:"klarna,omitempty"`
	Konbini         *PaymentRecordPaymentMethodDetailsKonbini         `json:"konbini,omitempty"`
	KrCard          *PaymentRecordPaymentMethodDetailsKrCard          `json:"kr_card,omitempty"`
	Link            *PaymentRecordPaymentMethodDetailsLink            `json:"link,omitempty"`
	MbWay           *PaymentRecordPaymentMethodDetailsMbWay           `json:"mb_way,omitempty"`
	Merpay          *PaymentRecordPaymentMethodDetailsMerpay          `json:"merpay,omitempty"`
	Mobilepay       *PaymentRecordPaymentMethodDetailsMobilepay       `json:"mobilepay,omitempty"`
	Momo            *PaymentRecordPaymentMethodDetailsMomo            `json:"momo,omitempty"`
	Multibanco      *PaymentRecordPaymentMethodDetailsMultibanco      `json:"multibanco,omitempty"`
	NaverPay        *PaymentRecordPaymentMethodDetailsNaverPay        `json:"naver_pay,omitempty"`
	NzBankAccount   *PaymentRecordPaymentMethodDetailsNzBankAccount   `json:"nz_bank_account,omitempty"`
	OXXO            *PaymentRecordPaymentMethodDetailsOXXO            `json:"oxxo,omitempty"`
	P24             *PaymentRecordPaymentMethodDetailsP24             `json:"p24,omitempty"`
	PayByBank       *PaymentRecordPaymentMethodDetailsPayByBank       `json:"pay_by_bank,omitempty"`
	Payco           *PaymentRecordPaymentMethodDetailsPayco           `json:"payco,omitempty"`
	// ID of the Stripe PaymentMethod used to make this payment.
	PaymentMethod      string                                               `json:"payment_method"`
	PayNow             *PaymentRecordPaymentMethodDetailsPayNow             `json:"paynow,omitempty"`
	Paypal             *PaymentRecordPaymentMethodDetailsPaypal             `json:"paypal,omitempty"`
	Paypay             *PaymentRecordPaymentMethodDetailsPaypay             `json:"paypay,omitempty"`
	Payto              *PaymentRecordPaymentMethodDetailsPayto              `json:"payto,omitempty"`
	Pix                *PaymentRecordPaymentMethodDetailsPix                `json:"pix,omitempty"`
	PromptPay          *PaymentRecordPaymentMethodDetailsPromptPay          `json:"promptpay,omitempty"`
	Qris               *PaymentRecordPaymentMethodDetailsQris               `json:"qris,omitempty"`
	RakutenPay         *PaymentRecordPaymentMethodDetailsRakutenPay         `json:"rakuten_pay,omitempty"`
	Rechnung           *PaymentRecordPaymentMethodDetailsRechnung           `json:"rechnung,omitempty"`
	RevolutPay         *PaymentRecordPaymentMethodDetailsRevolutPay         `json:"revolut_pay,omitempty"`
	SamsungPay         *PaymentRecordPaymentMethodDetailsSamsungPay         `json:"samsung_pay,omitempty"`
	Satispay           *PaymentRecordPaymentMethodDetailsSatispay           `json:"satispay,omitempty"`
	Scalapay           *PaymentRecordPaymentMethodDetailsScalapay           `json:"scalapay,omitempty"`
	SEPACreditTransfer *PaymentRecordPaymentMethodDetailsSEPACreditTransfer `json:"sepa_credit_transfer,omitempty"`
	SEPADebit          *PaymentRecordPaymentMethodDetailsSEPADebit          `json:"sepa_debit,omitempty"`
	Sequra             *PaymentRecordPaymentMethodDetailsSequra             `json:"sequra,omitempty"`
	Sezzle             *PaymentRecordPaymentMethodDetailsSezzle             `json:"sezzle,omitempty"`
	Shopeepay          *PaymentRecordPaymentMethodDetailsShopeepay          `json:"shopeepay,omitempty"`
	Sofort             *PaymentRecordPaymentMethodDetailsSofort             `json:"sofort,omitempty"`
	StripeAccount      *PaymentRecordPaymentMethodDetailsStripeAccount      `json:"stripe_account,omitempty"`
	StripeBalance      *PaymentRecordPaymentMethodDetailsStripeBalance      `json:"stripe_balance,omitempty"`
	Sunbit             *PaymentRecordPaymentMethodDetailsSunbit             `json:"sunbit,omitempty"`
	Swish              *PaymentRecordPaymentMethodDetailsSwish              `json:"swish,omitempty"`
	Tamara             *PaymentRecordPaymentMethodDetailsTamara             `json:"tamara,omitempty"`
	TossPay            *PaymentRecordPaymentMethodDetailsTossPay            `json:"toss_pay,omitempty"`
	TWINT              *PaymentRecordPaymentMethodDetailsTWINT              `json:"twint,omitempty"`
	// The type of transaction-specific details of the payment method used in the payment. See [PaymentMethod.type](https://docs.stripe.com/api/payment_methods/object#payment_method_object-type) for the full list of possible types.
	// An additional hash is included on `payment_method_details` with a name matching this value.
	// It contains information specific to the payment method.
	Type          string                                          `json:"type"`
	Upi           *PaymentRecordPaymentMethodDetailsUpi           `json:"upi,omitempty"`
	USBankAccount *PaymentRecordPaymentMethodDetailsUSBankAccount `json:"us_bank_account,omitempty"`
	Vipps         *PaymentRecordPaymentMethodDetailsVipps         `json:"vipps,omitempty"`
	WeChat        *PaymentRecordPaymentMethodDetailsWeChat        `json:"wechat,omitempty"`
	WeChatPay     *PaymentRecordPaymentMethodDetailsWeChatPay     `json:"wechat_pay,omitempty"`
	Zip           *PaymentRecordPaymentMethodDetailsZip           `json:"zip,omitempty"`
}

// Custom processors represent payment processors not modeled directly in
// the Stripe API. This resource consists of details about the custom processor
// used for this payment attempt.
type PaymentRecordProcessorDetailsCustom struct {
	// An opaque string for manual reconciliation of this payment, for example a check number or a payment processor ID.
	PaymentReference string `json:"payment_reference"`
}

// Represents the Fiserv ValueLink gift card processor.
type PaymentRecordProcessorDetailsFiservValuelink struct {
	// An opaque string for manual reconciliation of this payment, for example a check number or a payment processor ID.
	PaymentReference string `json:"payment_reference"`
}

// Represents the Givex gift card processor.
type PaymentRecordProcessorDetailsGivex struct {
	// An opaque string for manual reconciliation of this payment, for example a check number or a payment processor ID.
	PaymentReference string `json:"payment_reference"`
}

// Represents the Stripe processor. This resource consists of details specific to Stripe.
type PaymentRecordProcessorDetailsStripe struct {
	// Stripe balance transactions associated with this attempt, in no guaranteed order. References can appear at submission or after success. On a PaymentRecord, these references follow the latest attempt.
	DerivedBalanceTransactions []string `json:"derived_balance_transactions,omitempty"`
	// Stripe transfers associated with this attempt, in no guaranteed order. On a PaymentRecord, these references follow the latest attempt.
	DerivedTransfers []string `json:"derived_transfers,omitempty"`
}

// Represents the SVS gift card processor.
type PaymentRecordProcessorDetailsSvs struct {
	// An opaque string for manual reconciliation of this payment, for example a check number or a payment processor ID.
	PaymentReference string `json:"payment_reference"`
}

// Processor information associated with this payment.
type PaymentRecordProcessorDetails struct {
	// Custom processors represent payment processors not modeled directly in
	// the Stripe API. This resource consists of details about the custom processor
	// used for this payment attempt.
	Custom *PaymentRecordProcessorDetailsCustom `json:"custom,omitempty"`
	// Represents the Fiserv ValueLink gift card processor.
	FiservValuelink *PaymentRecordProcessorDetailsFiservValuelink `json:"fiserv_valuelink,omitempty"`
	// Represents the Givex gift card processor.
	Givex *PaymentRecordProcessorDetailsGivex `json:"givex,omitempty"`
	// Represents the Stripe processor. This resource consists of details specific to Stripe.
	Stripe *PaymentRecordProcessorDetailsStripe `json:"stripe,omitempty"`
	// Represents the SVS gift card processor.
	Svs *PaymentRecordProcessorDetailsSvs `json:"svs,omitempty"`
	// The processor used for this payment attempt.
	Type PaymentRecordProcessorDetailsType `json:"type"`
}

// Shipping information for this payment.
type PaymentRecordShippingDetails struct {
	// A representation of a physical address.
	Address *Address `json:"address"`
	// The shipping recipient's name.
	Name string `json:"name"`
	// The shipping recipient's phone number.
	Phone string `json:"phone"`
}

// A Payment Record is a resource that allows you to represent payments that occur on- or off-Stripe.
// For example, you can create a Payment Record to model a payment made on a different payment processor,
// in order to mark an Invoice as paid and a Subscription as active. Payment Records consist of one or
// more Payment Attempt Records, which represent individual attempts made on a payment network.
type PaymentRecord struct {
	APIResource
	// A representation of an amount of money, consisting of an amount and a currency.
	Amount *PaymentRecordAmount `json:"amount"`
	// A representation of an amount of money, consisting of an amount and a currency.
	AmountAuthorized *PaymentRecordAmountAuthorized `json:"amount_authorized"`
	// A representation of an amount of money, consisting of an amount and a currency.
	AmountCanceled *PaymentRecordAmountCanceled `json:"amount_canceled"`
	// A representation of an amount of money, consisting of an amount and a currency.
	AmountFailed *PaymentRecordAmountFailed `json:"amount_failed"`
	// A representation of an amount of money, consisting of an amount and a currency.
	AmountGuaranteed *PaymentRecordAmountGuaranteed `json:"amount_guaranteed"`
	// A representation of an amount of money, consisting of an amount and a currency.
	AmountRefunded *PaymentRecordAmountRefunded `json:"amount_refunded"`
	// A representation of an amount of money, consisting of an amount and a currency.
	AmountRequested *PaymentRecordAmountRequested `json:"amount_requested"`
	// ID of the Connect application that created the PaymentRecord.
	Application string `json:"application"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Customer information for this payment.
	CustomerDetails *PaymentRecordCustomerDetails `json:"customer_details"`
	// Indicates whether the customer was present in your checkout flow during this payment.
	CustomerPresence PaymentRecordCustomerPresence `json:"customer_presence"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Summary information about disputes associated with this Payment Record.
	DisputeDetails *PaymentRecordDisputeDetails `json:"dispute_details,omitempty"`
	// Information about why the latest payment attempt failed.
	FailureDetails *PaymentRecordFailureDetails `json:"failure_details,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// ID of the latest Payment Attempt Record attached to this Payment Record.
	LatestPaymentAttemptRecord string `json:"latest_payment_attempt_record"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Information about the Payment Method debited for this payment.
	PaymentMethodDetails *PaymentRecordPaymentMethodDetails `json:"payment_method_details"`
	// Processor information associated with this payment.
	ProcessorDetails *PaymentRecordProcessorDetails `json:"processor_details"`
	// Indicates who reported the payment.
	ReportedBy PaymentRecordReportedBy `json:"reported_by"`
	// Shipping information for this payment.
	ShippingDetails *PaymentRecordShippingDetails `json:"shipping_details"`
}

// PaymentRecordList is a list of PaymentRecords as retrieved from a list endpoint.
type PaymentRecordList struct {
	APIResource
	ListMeta
	Data []*PaymentRecord `json:"data"`
}

// PaymentRecordSearchResult is a list of PaymentRecord search results as retrieved from a search endpoint.
type PaymentRecordSearchResult struct {
	APIResource
	SearchMeta
	Data []*PaymentRecord `json:"data"`
}

// UnmarshalJSON handles deserialization of a PaymentRecord.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (p *PaymentRecord) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		p.ID = id
		return nil
	}

	type paymentRecord PaymentRecord
	var v paymentRecord
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*p = PaymentRecord(v)
	return nil
}
