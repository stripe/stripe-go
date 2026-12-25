//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to “unspecified”.
type PaymentMethodAllowRedisplay string

// List of values that PaymentMethodAllowRedisplay can take
const (
	PaymentMethodAllowRedisplayAlways      PaymentMethodAllowRedisplay = "always"
	PaymentMethodAllowRedisplayLimited     PaymentMethodAllowRedisplay = "limited"
	PaymentMethodAllowRedisplayUnspecified PaymentMethodAllowRedisplay = "unspecified"
)

// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
type PaymentMethodCardBrand string

// List of values that PaymentMethodCardBrand can take
const (
	PaymentMethodCardBrandAmex       PaymentMethodCardBrand = "amex"
	PaymentMethodCardBrandDiners     PaymentMethodCardBrand = "diners"
	PaymentMethodCardBrandDiscover   PaymentMethodCardBrand = "discover"
	PaymentMethodCardBrandJCB        PaymentMethodCardBrand = "jcb"
	PaymentMethodCardBrandMastercard PaymentMethodCardBrand = "mastercard"
	PaymentMethodCardBrandUnionpay   PaymentMethodCardBrand = "unionpay"
	PaymentMethodCardBrandUnknown    PaymentMethodCardBrand = "unknown"
	PaymentMethodCardBrandVisa       PaymentMethodCardBrand = "visa"
)

// If an address line1 was provided, results of the check, one of `pass`, `fail`, `unavailable`, or `unchecked`.
type PaymentMethodCardChecksAddressLine1Check string

// List of values that PaymentMethodCardChecksAddressLine1Check can take
const (
	PaymentMethodCardChecksAddressLine1CheckFail        PaymentMethodCardChecksAddressLine1Check = "fail"
	PaymentMethodCardChecksAddressLine1CheckPass        PaymentMethodCardChecksAddressLine1Check = "pass"
	PaymentMethodCardChecksAddressLine1CheckUnavailable PaymentMethodCardChecksAddressLine1Check = "unavailable"
	PaymentMethodCardChecksAddressLine1CheckUnchecked   PaymentMethodCardChecksAddressLine1Check = "unchecked"
)

// If an address postal code was provided, results of the check, one of `pass`, `fail`, `unavailable`, or `unchecked`.
type PaymentMethodCardChecksAddressPostalCodeCheck string

// List of values that PaymentMethodCardChecksAddressPostalCodeCheck can take
const (
	PaymentMethodCardChecksAddressPostalCodeCheckFail        PaymentMethodCardChecksAddressPostalCodeCheck = "fail"
	PaymentMethodCardChecksAddressPostalCodeCheckPass        PaymentMethodCardChecksAddressPostalCodeCheck = "pass"
	PaymentMethodCardChecksAddressPostalCodeCheckUnavailable PaymentMethodCardChecksAddressPostalCodeCheck = "unavailable"
	PaymentMethodCardChecksAddressPostalCodeCheckUnchecked   PaymentMethodCardChecksAddressPostalCodeCheck = "unchecked"
)

// If a CVC was provided, results of the check, one of `pass`, `fail`, `unavailable`, or `unchecked`.
type PaymentMethodCardChecksCVCCheck string

// List of values that PaymentMethodCardChecksCVCCheck can take
const (
	PaymentMethodCardChecksCVCCheckFail        PaymentMethodCardChecksCVCCheck = "fail"
	PaymentMethodCardChecksCVCCheckPass        PaymentMethodCardChecksCVCCheck = "pass"
	PaymentMethodCardChecksCVCCheckUnavailable PaymentMethodCardChecksCVCCheck = "unavailable"
	PaymentMethodCardChecksCVCCheckUnchecked   PaymentMethodCardChecksCVCCheck = "unchecked"
)

// The prompt that the Terminal SDK displays to collect this Fleet value.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt string

// List of values that PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt can take
const (
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptAdditionalFleetData1    PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "additional_fleet_data_1"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptAdditionalFleetData2    PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "additional_fleet_data_2"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptDriverID                PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "driver_id"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptEmployeeNumber          PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "employee_number"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptEnteredDataAlphanumeric PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "entered_data_alphanumeric"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptEnteredDataNumeric      PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "entered_data_numeric"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptGenericID               PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "generic_id"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptInvoiceNumber           PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "invoice_number"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptOdometer                PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "odometer"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptPostalCode              PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "postal_code"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptReeferHours             PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "reefer_hours"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptReplacementCar          PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "replacement_car"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptTrailerNumber           PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "trailer_number"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptTripNumber              PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "trip_number"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptUnitNumber              PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "unit_number"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptVehicleID               PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "vehicle_id"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptVehicleTag              PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "vehicle_tag"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPromptWorkOrder               PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt = "work_order"
)

// Whether the collected value is printed on the receipt.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior string

// List of values that PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior can take
const (
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehaviorOmit  PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior = "omit"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehaviorPrint PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior = "print"
)

// Indicates whether or not multiple captures are supported.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentMulticaptureStatus string

// List of values that PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentMulticaptureStatus can take
const (
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentMulticaptureStatusAvailable   PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentMulticaptureStatus = "available"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentMulticaptureStatusUnavailable PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentMulticaptureStatus = "unavailable"
)

// The method used to process this payment method offline. Only deferred is allowed.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentOfflineType string

// List of values that PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentOfflineType can take
const (
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentOfflineTypeDeferred PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentOfflineType = "deferred"
)

// How card details were read in this transaction.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethod string

// List of values that PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethod can take
const (
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethodContactEmv               PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethod = "contact_emv"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethodContactlessEmv           PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethod = "contactless_emv"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethodContactlessMagstripeMode PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethod = "contactless_magstripe_mode"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethodMagneticStripeFallback   PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethod = "magnetic_stripe_fallback"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethodMagneticStripeTrack2     PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethod = "magnetic_stripe_track2"
)

// Indicates whether or not the reauthorization feature is supported.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReauthorizationStatus string

// List of values that PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReauthorizationStatus can take
const (
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReauthorizationStatusAvailable   PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReauthorizationStatus = "available"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReauthorizationStatusUnavailable PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReauthorizationStatus = "unavailable"
)

// The type of account being debited or credited
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountType string

// List of values that PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountType can take
const (
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountTypeChecking PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountType = "checking"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountTypeCredit   PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountType = "credit"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountTypePrepaid  PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountType = "prepaid"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountTypeUnknown  PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountType = "unknown"
)

// Where the message must be printed or displayed. An empty list means the message must not be shown.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination string

// List of values that PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination can take
const (
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessageDestinationCardholderReceipt PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination = "cardholder_receipt"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessageDestinationMerchantReceipt   PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination = "merchant_receipt"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessageDestinationPointOfSale       PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination = "point_of_sale"
)

// The type of mobile wallet, one of `apple_pay`, `google_pay`, `samsung_pay`, or `unknown`.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletType string

// List of values that PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletType can take
const (
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletTypeApplePay   PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletType = "apple_pay"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletTypeGooglePay  PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletType = "google_pay"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletTypeSamsungPay PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletType = "samsung_pay"
	PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletTypeUnknown    PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletType = "unknown"
)

// The source integration type of the network token.
type PaymentMethodCardNetworkTokenSource string

// List of values that PaymentMethodCardNetworkTokenSource can take
const (
	PaymentMethodCardNetworkTokenSourceStripeManaged PaymentMethodCardNetworkTokenSource = "stripe_managed"
	PaymentMethodCardNetworkTokenSourceUserProvided  PaymentMethodCardNetworkTokenSource = "user_provided"
)

// The status of the network token.
type PaymentMethodCardNetworkTokenStatus string

// List of values that PaymentMethodCardNetworkTokenStatus can take
const (
	PaymentMethodCardNetworkTokenStatusActive       PaymentMethodCardNetworkTokenStatus = "active"
	PaymentMethodCardNetworkTokenStatusFailed       PaymentMethodCardNetworkTokenStatus = "failed"
	PaymentMethodCardNetworkTokenStatusInactive     PaymentMethodCardNetworkTokenStatus = "inactive"
	PaymentMethodCardNetworkTokenStatusProvisioning PaymentMethodCardNetworkTokenStatus = "provisioning"
	PaymentMethodCardNetworkTokenStatusRevoked      PaymentMethodCardNetworkTokenStatus = "revoked"
)

// All networks available for selection via [payment_method_options.card.network](https://docs.stripe.com/api/payment_intents/confirm#confirm_payment_intent-payment_method_options-card-network).
type PaymentMethodCardNetworksAvailable string

// List of values that PaymentMethodCardNetworksAvailable can take
const (
	PaymentMethodCardNetworksAvailableAmex            PaymentMethodCardNetworksAvailable = "amex"
	PaymentMethodCardNetworksAvailableCartesBancaires PaymentMethodCardNetworksAvailable = "cartes_bancaires"
	PaymentMethodCardNetworksAvailableDiners          PaymentMethodCardNetworksAvailable = "diners"
	PaymentMethodCardNetworksAvailableDiscover        PaymentMethodCardNetworksAvailable = "discover"
	PaymentMethodCardNetworksAvailableInterac         PaymentMethodCardNetworksAvailable = "interac"
	PaymentMethodCardNetworksAvailableJCB             PaymentMethodCardNetworksAvailable = "jcb"
	PaymentMethodCardNetworksAvailableMastercard      PaymentMethodCardNetworksAvailable = "mastercard"
	PaymentMethodCardNetworksAvailableUnionpay        PaymentMethodCardNetworksAvailable = "unionpay"
	PaymentMethodCardNetworksAvailableVisa            PaymentMethodCardNetworksAvailable = "visa"
	PaymentMethodCardNetworksAvailableUnknown         PaymentMethodCardNetworksAvailable = "unknown"
)

// The preferred network for co-branded cards. Can be `cartes_bancaires`, `mastercard`, `visa` or `invalid_preference` if requested network is not valid for the card.
type PaymentMethodCardNetworksPreferred string

// List of values that PaymentMethodCardNetworksPreferred can take
const (
	PaymentMethodCardNetworksPreferredAmex            PaymentMethodCardNetworksPreferred = "amex"
	PaymentMethodCardNetworksPreferredCartesBancaires PaymentMethodCardNetworksPreferred = "cartes_bancaires"
	PaymentMethodCardNetworksPreferredDiners          PaymentMethodCardNetworksPreferred = "diners"
	PaymentMethodCardNetworksPreferredDiscover        PaymentMethodCardNetworksPreferred = "discover"
	PaymentMethodCardNetworksPreferredInterac         PaymentMethodCardNetworksPreferred = "interac"
	PaymentMethodCardNetworksPreferredJCB             PaymentMethodCardNetworksPreferred = "jcb"
	PaymentMethodCardNetworksPreferredMastercard      PaymentMethodCardNetworksPreferred = "mastercard"
	PaymentMethodCardNetworksPreferredUnionpay        PaymentMethodCardNetworksPreferred = "unionpay"
	PaymentMethodCardNetworksPreferredVisa            PaymentMethodCardNetworksPreferred = "visa"
	PaymentMethodCardNetworksPreferredUnknown         PaymentMethodCardNetworksPreferred = "unknown"
)

// Status of a card based on the card issuer.
type PaymentMethodCardRegulatedStatus string

// List of values that PaymentMethodCardRegulatedStatus can take
const (
	PaymentMethodCardRegulatedStatusRegulated   PaymentMethodCardRegulatedStatus = "regulated"
	PaymentMethodCardRegulatedStatusUnregulated PaymentMethodCardRegulatedStatus = "unregulated"
)

// The type of the card wallet, one of `amex_express_checkout`, `apple_pay`, `google_pay`, `masterpass`, `samsung_pay`, `visa_checkout`, or `link`. An additional hash is included on the Wallet subhash with a name matching this value. It contains additional information specific to the card wallet type.
type PaymentMethodCardWalletType string

// List of values that PaymentMethodCardWalletType can take
const (
	PaymentMethodCardWalletTypeAmexExpressCheckout PaymentMethodCardWalletType = "amex_express_checkout"
	PaymentMethodCardWalletTypeApplePay            PaymentMethodCardWalletType = "apple_pay"
	PaymentMethodCardWalletTypeGooglePay           PaymentMethodCardWalletType = "google_pay"
	PaymentMethodCardWalletTypeLink                PaymentMethodCardWalletType = "link"
	PaymentMethodCardWalletTypeMasterpass          PaymentMethodCardWalletType = "masterpass"
	PaymentMethodCardWalletTypeSamsungPay          PaymentMethodCardWalletType = "samsung_pay"
	PaymentMethodCardWalletTypeVisaCheckout        PaymentMethodCardWalletType = "visa_checkout"
)

// The method used to process this payment method offline. Only deferred is allowed.
type PaymentMethodCardPresentOfflineType string

// List of values that PaymentMethodCardPresentOfflineType can take
const (
	PaymentMethodCardPresentOfflineTypeDeferred PaymentMethodCardPresentOfflineType = "deferred"
)

// How card details were read in this transaction.
type PaymentMethodCardPresentReadMethod string

// List of values that PaymentMethodCardPresentReadMethod can take
const (
	PaymentMethodCardPresentReadMethodContactEmv               PaymentMethodCardPresentReadMethod = "contact_emv"
	PaymentMethodCardPresentReadMethodContactlessEmv           PaymentMethodCardPresentReadMethod = "contactless_emv"
	PaymentMethodCardPresentReadMethodContactlessMagstripeMode PaymentMethodCardPresentReadMethod = "contactless_magstripe_mode"
	PaymentMethodCardPresentReadMethodMagneticStripeFallback   PaymentMethodCardPresentReadMethod = "magnetic_stripe_fallback"
	PaymentMethodCardPresentReadMethodMagneticStripeTrack2     PaymentMethodCardPresentReadMethod = "magnetic_stripe_track2"
)

// The type of mobile wallet, one of `apple_pay`, `google_pay`, `samsung_pay`, or `unknown`.
type PaymentMethodCardPresentWalletType string

// List of values that PaymentMethodCardPresentWalletType can take
const (
	PaymentMethodCardPresentWalletTypeApplePay   PaymentMethodCardPresentWalletType = "apple_pay"
	PaymentMethodCardPresentWalletTypeGooglePay  PaymentMethodCardPresentWalletType = "google_pay"
	PaymentMethodCardPresentWalletTypeSamsungPay PaymentMethodCardPresentWalletType = "samsung_pay"
	PaymentMethodCardPresentWalletTypeUnknown    PaymentMethodCardPresentWalletType = "unknown"
)

// Indicates whether the payment method supports off-session payments.
type PaymentMethodCustomUsage string

// List of values that PaymentMethodCustomUsage can take
const (
	PaymentMethodCustomUsageOffSession PaymentMethodCustomUsage = "off_session"
)

// Account holder type, if provided. Can be one of `individual` or `company`.
type PaymentMethodFPXAccountHolderType string

// List of values that PaymentMethodFPXAccountHolderType can take
const (
	PaymentMethodFPXAccountHolderTypeCompany    PaymentMethodFPXAccountHolderType = "company"
	PaymentMethodFPXAccountHolderTypeIndividual PaymentMethodFPXAccountHolderType = "individual"
)

// The brand of the gift card.
type PaymentMethodGiftCardBrand string

// List of values that PaymentMethodGiftCardBrand can take
const (
	PaymentMethodGiftCardBrandFiservValuelink PaymentMethodGiftCardBrand = "fiserv_valuelink"
	PaymentMethodGiftCardBrandSvs             PaymentMethodGiftCardBrand = "svs"
)

type PaymentMethodIDBankTransferBank string

// List of values that PaymentMethodIDBankTransferBank can take
const (
	PaymentMethodIDBankTransferBankBca     PaymentMethodIDBankTransferBank = "bca"
	PaymentMethodIDBankTransferBankBni     PaymentMethodIDBankTransferBank = "bni"
	PaymentMethodIDBankTransferBankBri     PaymentMethodIDBankTransferBank = "bri"
	PaymentMethodIDBankTransferBankCimb    PaymentMethodIDBankTransferBank = "cimb"
	PaymentMethodIDBankTransferBankMandiri PaymentMethodIDBankTransferBank = "mandiri"
	PaymentMethodIDBankTransferBankPermata PaymentMethodIDBankTransferBank = "permata"
)

// How card details were read in this transaction.
type PaymentMethodInteracPresentReadMethod string

// List of values that PaymentMethodInteracPresentReadMethod can take
const (
	PaymentMethodInteracPresentReadMethodContactEmv               PaymentMethodInteracPresentReadMethod = "contact_emv"
	PaymentMethodInteracPresentReadMethodContactlessEmv           PaymentMethodInteracPresentReadMethod = "contactless_emv"
	PaymentMethodInteracPresentReadMethodContactlessMagstripeMode PaymentMethodInteracPresentReadMethod = "contactless_magstripe_mode"
	PaymentMethodInteracPresentReadMethodMagneticStripeFallback   PaymentMethodInteracPresentReadMethod = "magnetic_stripe_fallback"
	PaymentMethodInteracPresentReadMethodMagneticStripeTrack2     PaymentMethodInteracPresentReadMethod = "magnetic_stripe_track2"
)

// The local credit or debit card brand.
type PaymentMethodKrCardBrand string

// List of values that PaymentMethodKrCardBrand can take
const (
	PaymentMethodKrCardBrandBc          PaymentMethodKrCardBrand = "bc"
	PaymentMethodKrCardBrandCiti        PaymentMethodKrCardBrand = "citi"
	PaymentMethodKrCardBrandHana        PaymentMethodKrCardBrand = "hana"
	PaymentMethodKrCardBrandHyundai     PaymentMethodKrCardBrand = "hyundai"
	PaymentMethodKrCardBrandJeju        PaymentMethodKrCardBrand = "jeju"
	PaymentMethodKrCardBrandJeonbuk     PaymentMethodKrCardBrand = "jeonbuk"
	PaymentMethodKrCardBrandKakaobank   PaymentMethodKrCardBrand = "kakaobank"
	PaymentMethodKrCardBrandKbank       PaymentMethodKrCardBrand = "kbank"
	PaymentMethodKrCardBrandKdbbank     PaymentMethodKrCardBrand = "kdbbank"
	PaymentMethodKrCardBrandKookmin     PaymentMethodKrCardBrand = "kookmin"
	PaymentMethodKrCardBrandKwangju     PaymentMethodKrCardBrand = "kwangju"
	PaymentMethodKrCardBrandLotte       PaymentMethodKrCardBrand = "lotte"
	PaymentMethodKrCardBrandMg          PaymentMethodKrCardBrand = "mg"
	PaymentMethodKrCardBrandNh          PaymentMethodKrCardBrand = "nh"
	PaymentMethodKrCardBrandPost        PaymentMethodKrCardBrand = "post"
	PaymentMethodKrCardBrandSamsung     PaymentMethodKrCardBrand = "samsung"
	PaymentMethodKrCardBrandSavingsbank PaymentMethodKrCardBrand = "savingsbank"
	PaymentMethodKrCardBrandShinhan     PaymentMethodKrCardBrand = "shinhan"
	PaymentMethodKrCardBrandShinhyup    PaymentMethodKrCardBrand = "shinhyup"
	PaymentMethodKrCardBrandSuhyup      PaymentMethodKrCardBrand = "suhyup"
	PaymentMethodKrCardBrandTossbank    PaymentMethodKrCardBrand = "tossbank"
	PaymentMethodKrCardBrandWoori       PaymentMethodKrCardBrand = "woori"
)

// Whether to fund this transaction with Naver Pay points or a card.
type PaymentMethodNaverPayFunding string

// List of values that PaymentMethodNaverPayFunding can take
const (
	PaymentMethodNaverPayFundingCard   PaymentMethodNaverPayFunding = "card"
	PaymentMethodNaverPayFundingPoints PaymentMethodNaverPayFunding = "points"
)

// Indicates whether this object and its related objects have been redacted or not.
type PaymentMethodRedactionStatus string

// List of values that PaymentMethodRedactionStatus can take
const (
	PaymentMethodRedactionStatusProcessing PaymentMethodRedactionStatus = "processing"
	PaymentMethodRedactionStatusRedacted   PaymentMethodRedactionStatus = "redacted"
	PaymentMethodRedactionStatusValidated  PaymentMethodRedactionStatus = "validated"
)

// The type of the PaymentMethod. An additional hash is included on the PaymentMethod with a name matching this value. It contains additional information specific to the PaymentMethod type.
type PaymentMethodType string

// List of values that PaymentMethodType can take
const (
	PaymentMethodTypeACSSDebit        PaymentMethodType = "acss_debit"
	PaymentMethodTypeAeonPay          PaymentMethodType = "aeon_pay"
	PaymentMethodTypeAffirm           PaymentMethodType = "affirm"
	PaymentMethodTypeAfterpayClearpay PaymentMethodType = "afterpay_clearpay"
	PaymentMethodTypeAlipay           PaymentMethodType = "alipay"
	PaymentMethodTypeAlma             PaymentMethodType = "alma"
	PaymentMethodTypeAmazonPay        PaymentMethodType = "amazon_pay"
	PaymentMethodTypeAUBECSDebit      PaymentMethodType = "au_becs_debit"
	PaymentMethodTypeAuPay            PaymentMethodType = "au_pay"
	PaymentMethodTypeBACSDebit        PaymentMethodType = "bacs_debit"
	PaymentMethodTypeBancontact       PaymentMethodType = "bancontact"
	PaymentMethodTypeBillie           PaymentMethodType = "billie"
	PaymentMethodTypeBizum            PaymentMethodType = "bizum"
	PaymentMethodTypeBLIK             PaymentMethodType = "blik"
	PaymentMethodTypeBoleto           PaymentMethodType = "boleto"
	PaymentMethodTypeCard             PaymentMethodType = "card"
	PaymentMethodTypeCardPresent      PaymentMethodType = "card_present"
	PaymentMethodTypeCarecredit       PaymentMethodType = "carecredit"
	PaymentMethodTypeCashApp          PaymentMethodType = "cashapp"
	PaymentMethodTypeCrypto           PaymentMethodType = "crypto"
	PaymentMethodTypeCustom           PaymentMethodType = "custom"
	PaymentMethodTypeCustomerBalance  PaymentMethodType = "customer_balance"
	PaymentMethodTypeDbarai           PaymentMethodType = "dbarai"
	PaymentMethodTypeEPS              PaymentMethodType = "eps"
	PaymentMethodTypeFPX              PaymentMethodType = "fpx"
	PaymentMethodTypeGetflex          PaymentMethodType = "getflex"
	PaymentMethodTypeGiftCard         PaymentMethodType = "gift_card"
	PaymentMethodTypeGiropay          PaymentMethodType = "giropay"
	PaymentMethodTypeGopay            PaymentMethodType = "gopay"
	PaymentMethodTypeGrabpay          PaymentMethodType = "grabpay"
	PaymentMethodTypeIDBankTransfer   PaymentMethodType = "id_bank_transfer"
	PaymentMethodTypeIDEAL            PaymentMethodType = "ideal"
	PaymentMethodTypeInteracPresent   PaymentMethodType = "interac_present"
	PaymentMethodTypeKakaoPay         PaymentMethodType = "kakao_pay"
	PaymentMethodTypeKlarna           PaymentMethodType = "klarna"
	PaymentMethodTypeKonbini          PaymentMethodType = "konbini"
	PaymentMethodTypeKrCard           PaymentMethodType = "kr_card"
	PaymentMethodTypeLink             PaymentMethodType = "link"
	PaymentMethodTypeMbWay            PaymentMethodType = "mb_way"
	PaymentMethodTypeMerpay           PaymentMethodType = "merpay"
	PaymentMethodTypeMobilepay        PaymentMethodType = "mobilepay"
	PaymentMethodTypeMultibanco       PaymentMethodType = "multibanco"
	PaymentMethodTypeNaverPay         PaymentMethodType = "naver_pay"
	PaymentMethodTypeNzBankAccount    PaymentMethodType = "nz_bank_account"
	PaymentMethodTypeOXXO             PaymentMethodType = "oxxo"
	PaymentMethodTypeP24              PaymentMethodType = "p24"
	PaymentMethodTypePayByBank        PaymentMethodType = "pay_by_bank"
	PaymentMethodTypePayco            PaymentMethodType = "payco"
	PaymentMethodTypePayNow           PaymentMethodType = "paynow"
	PaymentMethodTypePaypal           PaymentMethodType = "paypal"
	PaymentMethodTypePaypay           PaymentMethodType = "paypay"
	PaymentMethodTypePayto            PaymentMethodType = "payto"
	PaymentMethodTypePix              PaymentMethodType = "pix"
	PaymentMethodTypePromptPay        PaymentMethodType = "promptpay"
	PaymentMethodTypeQris             PaymentMethodType = "qris"
	PaymentMethodTypeRakutenPay       PaymentMethodType = "rakuten_pay"
	PaymentMethodTypeRechnung         PaymentMethodType = "rechnung"
	PaymentMethodTypeRevolutPay       PaymentMethodType = "revolut_pay"
	PaymentMethodTypeSamsungPay       PaymentMethodType = "samsung_pay"
	PaymentMethodTypeSatispay         PaymentMethodType = "satispay"
	PaymentMethodTypeScalapay         PaymentMethodType = "scalapay"
	PaymentMethodTypeSEPADebit        PaymentMethodType = "sepa_debit"
	PaymentMethodTypeSequra           PaymentMethodType = "sequra"
	PaymentMethodTypeSezzle           PaymentMethodType = "sezzle"
	PaymentMethodTypeShopeepay        PaymentMethodType = "shopeepay"
	PaymentMethodTypeSofort           PaymentMethodType = "sofort"
	PaymentMethodTypeStripeBalance    PaymentMethodType = "stripe_balance"
	PaymentMethodTypeSunbit           PaymentMethodType = "sunbit"
	PaymentMethodTypeSwish            PaymentMethodType = "swish"
	PaymentMethodTypeTamara           PaymentMethodType = "tamara"
	PaymentMethodTypeTossPay          PaymentMethodType = "toss_pay"
	PaymentMethodTypeTWINT            PaymentMethodType = "twint"
	PaymentMethodTypeUpi              PaymentMethodType = "upi"
	PaymentMethodTypeUSBankAccount    PaymentMethodType = "us_bank_account"
	PaymentMethodTypeVipps            PaymentMethodType = "vipps"
	PaymentMethodTypeWeChatPay        PaymentMethodType = "wechat_pay"
	PaymentMethodTypeZip              PaymentMethodType = "zip"
)

// Account holder type: individual or company.
type PaymentMethodUSBankAccountAccountHolderType string

// List of values that PaymentMethodUSBankAccountAccountHolderType can take
const (
	PaymentMethodUSBankAccountAccountHolderTypeCompany    PaymentMethodUSBankAccountAccountHolderType = "company"
	PaymentMethodUSBankAccountAccountHolderTypeIndividual PaymentMethodUSBankAccountAccountHolderType = "individual"
)

// Account type: checkings or savings. Defaults to checking if omitted.
type PaymentMethodUSBankAccountAccountType string

// List of values that PaymentMethodUSBankAccountAccountType can take
const (
	PaymentMethodUSBankAccountAccountTypeChecking PaymentMethodUSBankAccountAccountType = "checking"
	PaymentMethodUSBankAccountAccountTypeSavings  PaymentMethodUSBankAccountAccountType = "savings"
)

// All supported networks.
type PaymentMethodUSBankAccountNetworksSupported string

// List of values that PaymentMethodUSBankAccountNetworksSupported can take
const (
	PaymentMethodUSBankAccountNetworksSupportedACH            PaymentMethodUSBankAccountNetworksSupported = "ach"
	PaymentMethodUSBankAccountNetworksSupportedUSDomesticWire PaymentMethodUSBankAccountNetworksSupported = "us_domestic_wire"
)

// The ACH network code that resulted in this block.
type PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode string

// List of values that PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode can take
const (
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR02 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R02"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR03 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R03"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR04 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R04"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR05 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R05"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR07 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R07"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR08 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R08"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR10 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R10"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR11 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R11"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR16 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R16"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR20 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R20"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR29 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R29"
	PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCodeR31 PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode = "R31"
)

// The reason why this PaymentMethod's fingerprint has been blocked
type PaymentMethodUSBankAccountStatusDetailsBlockedReason string

// List of values that PaymentMethodUSBankAccountStatusDetailsBlockedReason can take
const (
	PaymentMethodUSBankAccountStatusDetailsBlockedReasonBankAccountClosed                 PaymentMethodUSBankAccountStatusDetailsBlockedReason = "bank_account_closed"
	PaymentMethodUSBankAccountStatusDetailsBlockedReasonBankAccountFrozen                 PaymentMethodUSBankAccountStatusDetailsBlockedReason = "bank_account_frozen"
	PaymentMethodUSBankAccountStatusDetailsBlockedReasonBankAccountInvalidDetails         PaymentMethodUSBankAccountStatusDetailsBlockedReason = "bank_account_invalid_details"
	PaymentMethodUSBankAccountStatusDetailsBlockedReasonBankAccountRestricted             PaymentMethodUSBankAccountStatusDetailsBlockedReason = "bank_account_restricted"
	PaymentMethodUSBankAccountStatusDetailsBlockedReasonBankAccountUnusable               PaymentMethodUSBankAccountStatusDetailsBlockedReason = "bank_account_unusable"
	PaymentMethodUSBankAccountStatusDetailsBlockedReasonDebitNotAuthorized                PaymentMethodUSBankAccountStatusDetailsBlockedReason = "debit_not_authorized"
	PaymentMethodUSBankAccountStatusDetailsBlockedReasonTokenizedAccountNumberDeactivated PaymentMethodUSBankAccountStatusDetailsBlockedReason = "tokenized_account_number_deactivated"
)

// Returns a list of all PaymentMethods.
type PaymentMethodListParams struct {
	ListParams `form:"*"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// The ID of the customer whose PaymentMethods will be retrieved.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The ID of the Account whose PaymentMethods will be retrieved.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Filters the list by the object `type` field. Unfiltered, the list returns all payment method types except `custom`. If your integration expects only one type of payment method in the response, specify that type value in the request to reduce your payload.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentMethodListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
type PaymentMethodACSSDebitParams struct {
	// Customer's bank account number.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Institution number of the customer's bank.
	InstitutionNumber *string `form:"institution_number" json:"institution_number"`
	// Transit number of the customer's bank.
	TransitNumber *string `form:"transit_number" json:"transit_number"`
}

// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
type PaymentMethodAeonPayParams struct{}

// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
type PaymentMethodAffirmParams struct{}

// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
type PaymentMethodAfterpayClearpayParams struct{}

// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
type PaymentMethodAlipayParams struct{}

// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
type PaymentMethodAlmaParams struct{}

// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
type PaymentMethodAmazonPayParams struct{}

// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
type PaymentMethodAUBECSDebitParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number"`
}

// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
type PaymentMethodAuPayParams struct{}

// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
type PaymentMethodBACSDebitParams struct {
	// Account number of the bank account that the funds will be debited from.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Sort code of the bank account. (e.g., `10-20-30`)
	SortCode *string `form:"sort_code" json:"sort_code,omitempty"`
}

// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
type PaymentMethodBancontactParams struct{}

// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
type PaymentMethodBillieParams struct{}

// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
type PaymentMethodBillingDetailsParams struct {
	// Billing address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Billing phone number (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Taxpayer identification number. Used only for transactions between LATAM buyers and non-LATAM sellers.
	TaxID       *string                                       `form:"tax_id" json:"tax_id,omitempty"`
	UnsetFields []PaymentMethodBillingDetailsParamsUnsetField `form:"-" json:"-"`
}

// PaymentMethodBillingDetailsParamsUnsetField is the list of fields that can be cleared/unset on PaymentMethodBillingDetailsParams.
type PaymentMethodBillingDetailsParamsUnsetField string

const (
	PaymentMethodBillingDetailsParamsUnsetFieldAddress PaymentMethodBillingDetailsParamsUnsetField = "address"
	PaymentMethodBillingDetailsParamsUnsetFieldEmail   PaymentMethodBillingDetailsParamsUnsetField = "email"
	PaymentMethodBillingDetailsParamsUnsetFieldName    PaymentMethodBillingDetailsParamsUnsetField = "name"
	PaymentMethodBillingDetailsParamsUnsetFieldPhone   PaymentMethodBillingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentMethodBillingDetailsParams) AddUnsetField(field PaymentMethodBillingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
type PaymentMethodBizumParams struct{}

// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
type PaymentMethodBLIKParams struct{}

// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
type PaymentMethodBoletoParams struct {
	// The tax ID of the customer (CPF for individual consumers or CNPJ for businesses consumers)
	TaxID *string `form:"tax_id" json:"tax_id"`
}

// Credentials for an externally managed network token. If provided without `number`, this card is network token-only. If provided alongside `number`, Stripe can use the underlying card number, including as a fallback.
type PaymentMethodCardNetworkTokenParams struct {
	// Two-digit number representing the card's expiration month.
	ExpMonth *int64 `form:"exp_month" json:"exp_month,omitempty"`
	// Four-digit number representing the card's expiration year.
	ExpYear *int64 `form:"exp_year" json:"exp_year,omitempty"`
	// The card number, as a string without any separators.
	Number *string `form:"number" json:"number,omitempty"`
	// Payment Account Reference
	PaymentAccountReference *string `form:"payment_account_reference" json:"payment_account_reference,omitempty"`
}

// Contains information about card networks used to process the payment.
type PaymentMethodCardNetworksParams struct {
	// The customer's preferred card network for co-branded cards. Supports `cartes_bancaires`, `mastercard`, or `visa`. Selection of a network that does not apply to the card will be stored as `invalid_preference` on the card.
	Preferred   *string                                     `form:"preferred" json:"preferred,omitempty"`
	UnsetFields []PaymentMethodCardNetworksParamsUnsetField `form:"-" json:"-"`
}

// PaymentMethodCardNetworksParamsUnsetField is the list of fields that can be cleared/unset on PaymentMethodCardNetworksParams.
type PaymentMethodCardNetworksParamsUnsetField string

const (
	PaymentMethodCardNetworksParamsUnsetFieldPreferred PaymentMethodCardNetworksParamsUnsetField = "preferred"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentMethodCardNetworksParams) AddUnsetField(field PaymentMethodCardNetworksParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `card` PaymentMethod, this hash contains the user's card details. For backwards compatibility, you can alternatively provide a Stripe token (e.g., for Apple Pay, Amex Express Checkout, or legacy Checkout) into the card hash with format `card: {token: "tok_visa"}`. When providing a card number, you must meet the requirements for [PCI compliance](https://stripe.com/docs/security#validating-pci-compliance). We strongly recommend using Stripe.js instead of interacting with this API directly.
type PaymentMethodCardParams struct {
	// The card's CVC. It is highly recommended to always include this value.
	CVC *string `form:"cvc" json:"cvc,omitempty"`
	// Two-digit number representing the card's expiration month.
	ExpMonth *int64 `form:"exp_month" json:"exp_month,omitempty"`
	// Four-digit number representing the card's expiration year.
	ExpYear *int64 `form:"exp_year" json:"exp_year,omitempty"`
	// The last 4 digits of the underlying card. Required if `number` is not provided, since Stripe can't derive the last 4 digits from a network token alone.
	Last4 *string `form:"last4" json:"last4,omitempty"`
	// Contains information about card networks used to process the payment.
	Networks *PaymentMethodCardNetworksParams `form:"networks" json:"networks,omitempty"`
	// Credentials for an externally managed network token. If provided without `number`, this card is network token-only. If provided alongside `number`, Stripe can use the underlying card number, including as a fallback.
	NetworkToken *PaymentMethodCardNetworkTokenParams `form:"network_token" json:"network_token,omitempty"`
	// The card number, as a string without any separators.
	Number *string `form:"number" json:"number,omitempty"`
	// For backwards compatibility, you can alternatively provide a Stripe token (e.g., for Apple Pay, Amex Express Checkout, or legacy Checkout) into the card hash with format card: {token: "tok_visa"}.
	Token *string `form:"token" json:"token,omitempty"`
}

// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
type PaymentMethodCarecreditParams struct{}

// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
type PaymentMethodCashAppParams struct{}

// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
type PaymentMethodCryptoParams struct{}

// If this is a `custom` PaymentMethod, this hash contains details about the Custom payment method.
type PaymentMethodCustomParams struct {
	// A reference to an external payment method, such as a PayPal Billing Agreement ID.
	PaymentMethodReference *string `form:"payment_method_reference" json:"payment_method_reference,omitempty"`
	// ID of the Dashboard-only CustomPaymentMethodType. This field is used by Stripe products' internal code to support CPMs.
	Type *string `form:"type" json:"type,omitempty"`
	// Indicates whether the payment method supports off-session payments.
	Usage *string `form:"usage" json:"usage,omitempty"`
}

// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
type PaymentMethodCustomerBalanceParams struct{}

// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
type PaymentMethodDbaraiParams struct{}

// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
type PaymentMethodEPSParams struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
type PaymentMethodFPXParams struct {
	// Account holder type for FPX transaction
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// The customer's bank.
	Bank *string `form:"bank" json:"bank"`
}

// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
type PaymentMethodGetflexParams struct{}

// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
type PaymentMethodGiftCardParams struct {
	// The gift card ID to redeem
	GiftCard *string `form:"gift_card" json:"gift_card"`
}

// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
type PaymentMethodGiropayParams struct{}

// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
type PaymentMethodGopayParams struct{}

// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
type PaymentMethodGrabpayParams struct{}

// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
type PaymentMethodIDBankTransferParams struct {
	// Bank where the account is held.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
type PaymentMethodIDEALParams struct {
	// The customer's bank. Only use this parameter for existing customers. Don't use it for new customers.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
type PaymentMethodInteracPresentParams struct{}

// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
type PaymentMethodKakaoPayParams struct{}

// Customer's date of birth
type PaymentMethodKlarnaDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
type PaymentMethodKlarnaParams struct {
	// Customer's date of birth
	DOB *PaymentMethodKlarnaDOBParams `form:"dob" json:"dob,omitempty"`
}

// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
type PaymentMethodKonbiniParams struct{}

// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
type PaymentMethodKrCardParams struct{}

// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
type PaymentMethodLinkParams struct{}

// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
type PaymentMethodMbWayParams struct{}

// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
type PaymentMethodMerpayParams struct{}

// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
type PaymentMethodMobilepayParams struct{}

// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
type PaymentMethodMultibancoParams struct{}

// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
type PaymentMethodNaverPayParams struct {
	// Whether to use Naver Pay points or a card to fund this transaction. If not provided, this defaults to `card`.
	Funding *string `form:"funding" json:"funding,omitempty"`
}

// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
type PaymentMethodNzBankAccountParams struct {
	// The name on the bank account. Only required if the account holder name is different from the name of the authorized signatory collected in the PaymentMethod's billing details.
	AccountHolderName *string `form:"account_holder_name" json:"account_holder_name,omitempty"`
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// The numeric code for the bank account's bank.
	BankCode *string `form:"bank_code" json:"bank_code"`
	// The numeric code for the bank account's bank branch.
	BranchCode *string `form:"branch_code" json:"branch_code"`
	Reference  *string `form:"reference" json:"reference,omitempty"`
	// The suffix of the bank account number.
	Suffix *string `form:"suffix" json:"suffix"`
}

// If this is an `oxxo` PaymentMethod, this hash contains details about the OXXO payment method.
type PaymentMethodOXXOParams struct{}

// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
type PaymentMethodP24Params struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
type PaymentMethodPayByBankParams struct{}

// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
type PaymentMethodPaycoParams struct{}

// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
type PaymentMethodPayNowParams struct{}

// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
type PaymentMethodPaypalParams struct{}

// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
type PaymentMethodPaypayParams struct{}

// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
type PaymentMethodPaytoParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number,omitempty"`
	// The PayID alias for the bank account.
	PayID *string `form:"pay_id" json:"pay_id,omitempty"`
}

// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
type PaymentMethodPixParams struct{}

// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
type PaymentMethodPromptPayParams struct{}

// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
type PaymentMethodQrisParams struct{}

// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
type PaymentMethodRadarOptionsParams struct {
	// A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	Session *string `form:"session" json:"session,omitempty"`
}

// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
type PaymentMethodRakutenPayParams struct{}

// Customer's date of birth
type PaymentMethodRechnungDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
type PaymentMethodRechnungParams struct {
	// Customer's date of birth
	DOB *PaymentMethodRechnungDOBParams `form:"dob" json:"dob"`
}

// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
type PaymentMethodRevolutPayParams struct{}

// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
type PaymentMethodSamsungPayParams struct{}

// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
type PaymentMethodSatispayParams struct{}

// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
type PaymentMethodScalapayParams struct{}

// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
type PaymentMethodSEPADebitParams struct {
	// IBAN of the bank account.
	IBAN *string `form:"iban" json:"iban"`
}

// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
type PaymentMethodSequraParams struct{}

// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
type PaymentMethodSezzleParams struct{}

// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
type PaymentMethodShopeepayParams struct{}

// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
type PaymentMethodSofortParams struct {
	// Two-letter ISO code representing the country the bank account is located in.
	Country *string `form:"country" json:"country"`
}

// This hash contains details about the Stripe balance payment method.
type PaymentMethodStripeBalanceParams struct {
	// The connected account ID whose Stripe balance to use as the source of payment
	Account *string `form:"account" json:"account,omitempty"`
}

// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
type PaymentMethodSunbitParams struct{}

// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
type PaymentMethodSwishParams struct{}

// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
type PaymentMethodTamaraParams struct{}

// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
type PaymentMethodTossPayParams struct{}

// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
type PaymentMethodTWINTParams struct{}

// Configuration options for setting up an eMandate
type PaymentMethodUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// If this is a `upi` PaymentMethod, this hash contains details about the UPI payment method.
type PaymentMethodUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions *PaymentMethodUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// An external token used to create a payment method.
type PaymentMethodUSBankAccountExternalTokenParams struct {
	// The Plaid processor token to use for this bank account.
	PlaidProcessorToken *string `form:"plaid_processor_token" json:"plaid_processor_token,omitempty"`
	// The type of external token.
	Type *string `form:"type" json:"type"`
}

// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
type PaymentMethodUSBankAccountParams struct {
	// Account holder type: individual or company.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// Account number of the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Account type: checkings or savings. Defaults to checking if omitted.
	AccountType *string `form:"account_type" json:"account_type,omitempty"`
	// An external token used to create a payment method.
	ExternalToken *PaymentMethodUSBankAccountExternalTokenParams `form:"external_token" json:"external_token,omitempty"`
	// The ID of a Financial Connections Account to use as a payment method.
	FinancialConnectionsAccount *string `form:"financial_connections_account" json:"financial_connections_account,omitempty"`
	// Routing number of the bank account.
	RoutingNumber *string `form:"routing_number" json:"routing_number,omitempty"`
	// The ID of a bank account [Token](https://docs.stripe.com/api/tokens/object) to use as a payment method.
	Token *string `form:"token" json:"token,omitempty"`
}

// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
type PaymentMethodVippsParams struct{}

// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
type PaymentMethodWeChatPayParams struct{}

// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
type PaymentMethodZipParams struct{}

// Creates a PaymentMethod object. Read the [Stripe.js reference](https://docs.stripe.com/docs/stripe-js/reference#stripe-create-payment-method) to learn how to create PaymentMethods via Stripe.js.
//
// Instead of creating a PaymentMethod directly, we recommend using the [PaymentIntents API to accept a payment immediately or the <a href="/docs/payments/save-and-reuse">SetupIntent](https://docs.stripe.com/docs/payments/accept-a-payment) API to collect payment method details ahead of a future payment.
type PaymentMethodParams struct {
	Params `form:"*"`
	// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
	ACSSDebit *PaymentMethodACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
	AeonPay *PaymentMethodAeonPayParams `form:"aeon_pay" json:"aeon_pay,omitempty"`
	// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
	Affirm *PaymentMethodAffirmParams `form:"affirm" json:"affirm,omitempty"`
	// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
	AfterpayClearpay *PaymentMethodAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
	Alipay *PaymentMethodAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to `unspecified`.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
	Alma *PaymentMethodAlmaParams `form:"alma" json:"alma,omitempty"`
	// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
	AmazonPay *PaymentMethodAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
	AUBECSDebit *PaymentMethodAUBECSDebitParams `form:"au_becs_debit" json:"au_becs_debit,omitempty"`
	// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
	AuPay *PaymentMethodAuPayParams `form:"au_pay" json:"au_pay,omitempty"`
	// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
	BACSDebit *PaymentMethodBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
	Bancontact *PaymentMethodBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
	Billie *PaymentMethodBillieParams `form:"billie" json:"billie,omitempty"`
	// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
	BillingDetails *PaymentMethodBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
	Bizum *PaymentMethodBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
	BLIK *PaymentMethodBLIKParams `form:"blik" json:"blik,omitempty"`
	// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
	Boleto *PaymentMethodBoletoParams `form:"boleto" json:"boleto,omitempty"`
	// If this is a `card` PaymentMethod, this hash contains the user's card details. For backwards compatibility, you can alternatively provide a Stripe token (e.g., for Apple Pay, Amex Express Checkout, or legacy Checkout) into the card hash with format `card: {token: "tok_visa"}`. When providing a card number, you must meet the requirements for [PCI compliance](https://stripe.com/docs/security#validating-pci-compliance). We strongly recommend using Stripe.js instead of interacting with this API directly.
	Card *PaymentMethodCardParams `form:"card" json:"card,omitempty"`
	// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
	Carecredit *PaymentMethodCarecreditParams `form:"carecredit" json:"carecredit,omitempty"`
	// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
	CashApp *PaymentMethodCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
	Crypto *PaymentMethodCryptoParams `form:"crypto" json:"crypto,omitempty"`
	// If this is a `custom` PaymentMethod, this hash contains details about the Custom payment method.
	Custom *PaymentMethodCustomParams `form:"custom" json:"custom,omitempty"`
	// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
	CustomerBalance *PaymentMethodCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
	Dbarai *PaymentMethodDbaraiParams `form:"dbarai" json:"dbarai,omitempty"`
	// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
	EPS *PaymentMethodEPSParams `form:"eps" json:"eps,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
	FPX *PaymentMethodFPXParams `form:"fpx" json:"fpx,omitempty"`
	// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
	Getflex *PaymentMethodGetflexParams `form:"getflex" json:"getflex,omitempty"`
	// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
	GiftCard *PaymentMethodGiftCardParams `form:"gift_card" json:"gift_card,omitempty"`
	// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
	Giropay *PaymentMethodGiropayParams `form:"giropay" json:"giropay,omitempty"`
	// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
	Gopay *PaymentMethodGopayParams `form:"gopay" json:"gopay,omitempty"`
	// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
	Grabpay *PaymentMethodGrabpayParams `form:"grabpay" json:"grabpay,omitempty"`
	// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
	IDBankTransfer *PaymentMethodIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
	IDEAL *PaymentMethodIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
	InteracPresent *PaymentMethodInteracPresentParams `form:"interac_present" json:"interac_present,omitempty"`
	// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
	KakaoPay *PaymentMethodKakaoPayParams `form:"kakao_pay" json:"kakao_pay,omitempty"`
	// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
	Klarna *PaymentMethodKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
	Konbini *PaymentMethodKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
	KrCard *PaymentMethodKrCardParams `form:"kr_card" json:"kr_card,omitempty"`
	// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
	Link *PaymentMethodLinkParams `form:"link" json:"link,omitempty"`
	// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
	MbWay *PaymentMethodMbWayParams `form:"mb_way" json:"mb_way,omitempty"`
	// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
	Merpay *PaymentMethodMerpayParams `form:"merpay" json:"merpay,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
	Mobilepay *PaymentMethodMobilepayParams `form:"mobilepay" json:"mobilepay,omitempty"`
	// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
	Multibanco *PaymentMethodMultibancoParams `form:"multibanco" json:"multibanco,omitempty"`
	// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
	NaverPay *PaymentMethodNaverPayParams `form:"naver_pay" json:"naver_pay,omitempty"`
	// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
	NzBankAccount *PaymentMethodNzBankAccountParams `form:"nz_bank_account" json:"nz_bank_account,omitempty"`
	// If this is an `oxxo` PaymentMethod, this hash contains details about the OXXO payment method.
	OXXO *PaymentMethodOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
	P24 *PaymentMethodP24Params `form:"p24" json:"p24,omitempty"`
	// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
	PayByBank *PaymentMethodPayByBankParams `form:"pay_by_bank" json:"pay_by_bank,omitempty"`
	// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
	Payco *PaymentMethodPaycoParams `form:"payco" json:"payco,omitempty"`
	// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
	PayNow *PaymentMethodPayNowParams `form:"paynow" json:"paynow,omitempty"`
	// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
	Paypal *PaymentMethodPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
	Paypay *PaymentMethodPaypayParams `form:"paypay" json:"paypay,omitempty"`
	// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
	Payto *PaymentMethodPaytoParams `form:"payto" json:"payto,omitempty"`
	// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
	Pix *PaymentMethodPixParams `form:"pix" json:"pix,omitempty"`
	// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
	PromptPay *PaymentMethodPromptPayParams `form:"promptpay" json:"promptpay,omitempty"`
	// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
	Qris *PaymentMethodQrisParams `form:"qris" json:"qris,omitempty"`
	// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
	RadarOptions *PaymentMethodRadarOptionsParams `form:"radar_options" json:"radar_options,omitempty"`
	// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
	RakutenPay *PaymentMethodRakutenPayParams `form:"rakuten_pay" json:"rakuten_pay,omitempty"`
	// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
	Rechnung *PaymentMethodRechnungParams `form:"rechnung" json:"rechnung,omitempty"`
	// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
	RevolutPay *PaymentMethodRevolutPayParams `form:"revolut_pay" json:"revolut_pay,omitempty"`
	// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
	SamsungPay *PaymentMethodSamsungPayParams `form:"samsung_pay" json:"samsung_pay,omitempty"`
	// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
	Satispay *PaymentMethodSatispayParams `form:"satispay" json:"satispay,omitempty"`
	// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
	Scalapay *PaymentMethodScalapayParams `form:"scalapay" json:"scalapay,omitempty"`
	// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
	SEPADebit *PaymentMethodSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
	Sequra *PaymentMethodSequraParams `form:"sequra" json:"sequra,omitempty"`
	// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
	Sezzle *PaymentMethodSezzleParams `form:"sezzle" json:"sezzle,omitempty"`
	// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
	Shopeepay *PaymentMethodShopeepayParams `form:"shopeepay" json:"shopeepay,omitempty"`
	// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
	Sofort *PaymentMethodSofortParams `form:"sofort" json:"sofort,omitempty"`
	// This hash contains details about the Stripe balance payment method.
	StripeBalance *PaymentMethodStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
	Sunbit *PaymentMethodSunbitParams `form:"sunbit" json:"sunbit,omitempty"`
	// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
	Swish *PaymentMethodSwishParams `form:"swish" json:"swish,omitempty"`
	// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
	Tamara *PaymentMethodTamaraParams `form:"tamara" json:"tamara,omitempty"`
	// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
	TossPay *PaymentMethodTossPayParams `form:"toss_pay" json:"toss_pay,omitempty"`
	// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
	TWINT *PaymentMethodTWINTParams `form:"twint" json:"twint,omitempty"`
	// The type of the PaymentMethod. An additional hash is included on the PaymentMethod with a name matching this value. It contains additional information specific to the PaymentMethod type.
	Type *string `form:"type" json:"type,omitempty"`
	// If this is a `upi` PaymentMethod, this hash contains details about the UPI payment method.
	Upi *PaymentMethodUpiParams `form:"upi" json:"upi,omitempty"`
	// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
	USBankAccount *PaymentMethodUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
	Vipps *PaymentMethodVippsParams `form:"vipps" json:"vipps,omitempty"`
	// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
	WeChatPay *PaymentMethodWeChatPayParams `form:"wechat_pay" json:"wechat_pay,omitempty"`
	// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
	Zip         *PaymentMethodZipParams         `form:"zip" json:"zip,omitempty"`
	UnsetFields []PaymentMethodParamsUnsetField `form:"-" json:"-"`
	// The following parameters are used when cloning a PaymentMethod to the connected account
	// The `Customer` to whom the original PaymentMethod is attached.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The PaymentMethod to share.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
}

// PaymentMethodParamsUnsetField is the list of fields that can be cleared/unset on PaymentMethodParams.
type PaymentMethodParamsUnsetField string

const (
	PaymentMethodParamsUnsetFieldMetadata PaymentMethodParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentMethodParams) AddUnsetField(field PaymentMethodParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentMethodParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentMethodParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Attaches a PaymentMethod object to a Customer.
//
// To attach a new PaymentMethod to a customer for future payments, we recommend you use a [SetupIntent](https://docs.stripe.com/docs/api/setup_intents)
// or a PaymentIntent with [setup_future_usage](https://docs.stripe.com/docs/api/payment_intents/create#create_payment_intent-setup_future_usage).
// These approaches will perform any necessary steps to set up the PaymentMethod for future payments. Using the /v1/payment_methods/:id/attach
// endpoint without first using a SetupIntent or PaymentIntent with setup_future_usage does not optimize the PaymentMethod for
// future use, which makes later declines and payment friction more likely.
// See [Optimizing cards for future payments](https://docs.stripe.com/docs/payments/payment-intents#future-usage) for more information about setting up
// future payments.
//
// To use this PaymentMethod as the default for invoice or subscription payments,
// set [invoice_settings.default_payment_method](https://docs.stripe.com/docs/api/customers/update#update_customer-invoice_settings-default_payment_method),
// on the Customer to the PaymentMethod's ID.
type PaymentMethodAttachParams struct {
	Params `form:"*"`
	// The ID of the customer to which to attach the PaymentMethod.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The ID of the Account representing the customer to which to attach the PaymentMethod.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentMethodAttachParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves a PaymentMethod's Balance.
type PaymentMethodCheckBalanceParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentMethodCheckBalanceParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Detaches a PaymentMethod object from a Customer. Detachment is permanent and irreversible — once detached, a PaymentMethod can no longer be used for payments or re-attached to a Customer.
type PaymentMethodDetachParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentMethodDetachParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
type PaymentMethodCreateACSSDebitParams struct {
	// Customer's bank account number.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Institution number of the customer's bank.
	InstitutionNumber *string `form:"institution_number" json:"institution_number"`
	// Transit number of the customer's bank.
	TransitNumber *string `form:"transit_number" json:"transit_number"`
}

// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
type PaymentMethodCreateAeonPayParams struct{}

// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
type PaymentMethodCreateAffirmParams struct{}

// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
type PaymentMethodCreateAfterpayClearpayParams struct{}

// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
type PaymentMethodCreateAlipayParams struct{}

// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
type PaymentMethodCreateAlmaParams struct{}

// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
type PaymentMethodCreateAmazonPayParams struct{}

// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
type PaymentMethodCreateAUBECSDebitParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number"`
}

// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
type PaymentMethodCreateAuPayParams struct{}

// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
type PaymentMethodCreateBACSDebitParams struct {
	// Account number of the bank account that the funds will be debited from.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Sort code of the bank account. (e.g., `10-20-30`)
	SortCode *string `form:"sort_code" json:"sort_code,omitempty"`
}

// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
type PaymentMethodCreateBancontactParams struct{}

// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
type PaymentMethodCreateBillieParams struct{}

// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
type PaymentMethodCreateBillingDetailsParams struct {
	// Billing address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Billing phone number (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Taxpayer identification number. Used only for transactions between LATAM buyers and non-LATAM sellers.
	TaxID       *string                                             `form:"tax_id" json:"tax_id,omitempty"`
	UnsetFields []PaymentMethodCreateBillingDetailsParamsUnsetField `form:"-" json:"-"`
}

// PaymentMethodCreateBillingDetailsParamsUnsetField is the list of fields that can be cleared/unset on PaymentMethodCreateBillingDetailsParams.
type PaymentMethodCreateBillingDetailsParamsUnsetField string

const (
	PaymentMethodCreateBillingDetailsParamsUnsetFieldAddress PaymentMethodCreateBillingDetailsParamsUnsetField = "address"
	PaymentMethodCreateBillingDetailsParamsUnsetFieldEmail   PaymentMethodCreateBillingDetailsParamsUnsetField = "email"
	PaymentMethodCreateBillingDetailsParamsUnsetFieldName    PaymentMethodCreateBillingDetailsParamsUnsetField = "name"
	PaymentMethodCreateBillingDetailsParamsUnsetFieldPhone   PaymentMethodCreateBillingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentMethodCreateBillingDetailsParams) AddUnsetField(field PaymentMethodCreateBillingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
type PaymentMethodCreateBizumParams struct{}

// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
type PaymentMethodCreateBLIKParams struct{}

// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
type PaymentMethodCreateBoletoParams struct {
	// The tax ID of the customer (CPF for individual consumers or CNPJ for businesses consumers)
	TaxID *string `form:"tax_id" json:"tax_id"`
}

// Credentials for an externally managed network token. If provided without `number`, this card is network token-only. If provided alongside `number`, Stripe can use the underlying card number, including as a fallback.
type PaymentMethodCreateCardNetworkTokenParams struct {
	// Two-digit number representing the card's expiration month.
	ExpMonth *int64 `form:"exp_month" json:"exp_month,omitempty"`
	// Four-digit number representing the card's expiration year.
	ExpYear *int64 `form:"exp_year" json:"exp_year,omitempty"`
	// The card number, as a string without any separators.
	Number *string `form:"number" json:"number,omitempty"`
	// Payment Account Reference
	PaymentAccountReference *string `form:"payment_account_reference" json:"payment_account_reference,omitempty"`
}

// Contains information about card networks used to process the payment.
type PaymentMethodCreateCardNetworksParams struct {
	// The customer's preferred card network for co-branded cards. Supports `cartes_bancaires`, `mastercard`, or `visa`. Selection of a network that does not apply to the card will be stored as `invalid_preference` on the card.
	Preferred *string `form:"preferred" json:"preferred,omitempty"`
}

// If this is a `card` PaymentMethod, this hash contains the user's card details. For backwards compatibility, you can alternatively provide a Stripe token (e.g., for Apple Pay, Amex Express Checkout, or legacy Checkout) into the card hash with format `card: {token: "tok_visa"}`. When providing a card number, you must meet the requirements for [PCI compliance](https://stripe.com/docs/security#validating-pci-compliance). We strongly recommend using Stripe.js instead of interacting with this API directly.
type PaymentMethodCreateCardParams struct {
	// The card's CVC. It is highly recommended to always include this value.
	CVC *string `form:"cvc" json:"cvc,omitempty"`
	// Two-digit number representing the card's expiration month.
	ExpMonth *int64 `form:"exp_month" json:"exp_month,omitempty"`
	// Four-digit number representing the card's expiration year.
	ExpYear *int64 `form:"exp_year" json:"exp_year,omitempty"`
	// The last 4 digits of the underlying card. Required if `number` is not provided, since Stripe can't derive the last 4 digits from a network token alone.
	Last4 *string `form:"last4" json:"last4,omitempty"`
	// Contains information about card networks used to process the payment.
	Networks *PaymentMethodCreateCardNetworksParams `form:"networks" json:"networks,omitempty"`
	// Credentials for an externally managed network token. If provided without `number`, this card is network token-only. If provided alongside `number`, Stripe can use the underlying card number, including as a fallback.
	NetworkToken *PaymentMethodCreateCardNetworkTokenParams `form:"network_token" json:"network_token,omitempty"`
	// The card number, as a string without any separators.
	Number *string `form:"number" json:"number,omitempty"`
	// For backwards compatibility, you can alternatively provide a Stripe token (e.g., for Apple Pay, Amex Express Checkout, or legacy Checkout) into the card hash with format card: {token: "tok_visa"}.
	Token *string `form:"token" json:"token,omitempty"`
}

// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
type PaymentMethodCreateCarecreditParams struct{}

// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
type PaymentMethodCreateCashAppParams struct{}

// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
type PaymentMethodCreateCryptoParams struct{}

// If this is a `custom` PaymentMethod, this hash contains details about the Custom payment method.
type PaymentMethodCreateCustomParams struct {
	// ID of the Dashboard-only CustomPaymentMethodType. This field is used by Stripe products' internal code to support CPMs.
	Type *string `form:"type" json:"type"`
}

// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
type PaymentMethodCreateCustomerBalanceParams struct{}

// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
type PaymentMethodCreateDbaraiParams struct{}

// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
type PaymentMethodCreateEPSParams struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
type PaymentMethodCreateFPXParams struct {
	// Account holder type for FPX transaction
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// The customer's bank.
	Bank *string `form:"bank" json:"bank"`
}

// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
type PaymentMethodCreateGetflexParams struct{}

// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
type PaymentMethodCreateGiftCardParams struct {
	// The gift card ID to redeem
	GiftCard *string `form:"gift_card" json:"gift_card"`
}

// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
type PaymentMethodCreateGiropayParams struct{}

// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
type PaymentMethodCreateGopayParams struct{}

// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
type PaymentMethodCreateGrabpayParams struct{}

// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
type PaymentMethodCreateIDBankTransferParams struct {
	// Bank where the account is held.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
type PaymentMethodCreateIDEALParams struct {
	// The customer's bank. Only use this parameter for existing customers. Don't use it for new customers.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
type PaymentMethodCreateInteracPresentParams struct{}

// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
type PaymentMethodCreateKakaoPayParams struct{}

// Customer's date of birth
type PaymentMethodCreateKlarnaDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
type PaymentMethodCreateKlarnaParams struct {
	// Customer's date of birth
	DOB *PaymentMethodCreateKlarnaDOBParams `form:"dob" json:"dob,omitempty"`
}

// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
type PaymentMethodCreateKonbiniParams struct{}

// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
type PaymentMethodCreateKrCardParams struct{}

// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
type PaymentMethodCreateLinkParams struct{}

// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
type PaymentMethodCreateMbWayParams struct{}

// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
type PaymentMethodCreateMerpayParams struct{}

// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
type PaymentMethodCreateMobilepayParams struct{}

// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
type PaymentMethodCreateMultibancoParams struct{}

// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
type PaymentMethodCreateNaverPayParams struct {
	// Whether to use Naver Pay points or a card to fund this transaction. If not provided, this defaults to `card`.
	Funding *string `form:"funding" json:"funding,omitempty"`
}

// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
type PaymentMethodCreateNzBankAccountParams struct {
	// The name on the bank account. Only required if the account holder name is different from the name of the authorized signatory collected in the PaymentMethod's billing details.
	AccountHolderName *string `form:"account_holder_name" json:"account_holder_name,omitempty"`
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// The numeric code for the bank account's bank.
	BankCode *string `form:"bank_code" json:"bank_code"`
	// The numeric code for the bank account's bank branch.
	BranchCode *string `form:"branch_code" json:"branch_code"`
	Reference  *string `form:"reference" json:"reference,omitempty"`
	// The suffix of the bank account number.
	Suffix *string `form:"suffix" json:"suffix"`
}

// If this is an `oxxo` PaymentMethod, this hash contains details about the OXXO payment method.
type PaymentMethodCreateOXXOParams struct{}

// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
type PaymentMethodCreateP24Params struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
type PaymentMethodCreatePayByBankParams struct{}

// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
type PaymentMethodCreatePaycoParams struct{}

// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
type PaymentMethodCreatePayNowParams struct{}

// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
type PaymentMethodCreatePaypalParams struct{}

// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
type PaymentMethodCreatePaypayParams struct{}

// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
type PaymentMethodCreatePaytoParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number,omitempty"`
	// The PayID alias for the bank account.
	PayID *string `form:"pay_id" json:"pay_id,omitempty"`
}

// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
type PaymentMethodCreatePixParams struct{}

// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
type PaymentMethodCreatePromptPayParams struct{}

// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
type PaymentMethodCreateQrisParams struct{}

// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
type PaymentMethodCreateRadarOptionsParams struct {
	// A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	Session *string `form:"session" json:"session,omitempty"`
}

// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
type PaymentMethodCreateRakutenPayParams struct{}

// Customer's date of birth
type PaymentMethodCreateRechnungDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
type PaymentMethodCreateRechnungParams struct {
	// Customer's date of birth
	DOB *PaymentMethodCreateRechnungDOBParams `form:"dob" json:"dob"`
}

// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
type PaymentMethodCreateRevolutPayParams struct{}

// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
type PaymentMethodCreateSamsungPayParams struct{}

// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
type PaymentMethodCreateSatispayParams struct{}

// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
type PaymentMethodCreateScalapayParams struct{}

// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
type PaymentMethodCreateSEPADebitParams struct {
	// IBAN of the bank account.
	IBAN *string `form:"iban" json:"iban"`
}

// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
type PaymentMethodCreateSequraParams struct{}

// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
type PaymentMethodCreateSezzleParams struct{}

// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
type PaymentMethodCreateShopeepayParams struct{}

// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
type PaymentMethodCreateSofortParams struct {
	// Two-letter ISO code representing the country the bank account is located in.
	Country *string `form:"country" json:"country"`
}

// This hash contains details about the Stripe balance payment method.
type PaymentMethodCreateStripeBalanceParams struct {
	// The connected account ID whose Stripe balance to use as the source of payment
	Account *string `form:"account" json:"account,omitempty"`
}

// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
type PaymentMethodCreateSunbitParams struct{}

// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
type PaymentMethodCreateSwishParams struct{}

// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
type PaymentMethodCreateTamaraParams struct{}

// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
type PaymentMethodCreateTossPayParams struct{}

// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
type PaymentMethodCreateTWINTParams struct{}

// Configuration options for setting up an eMandate
type PaymentMethodCreateUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// If this is a `upi` PaymentMethod, this hash contains details about the UPI payment method.
type PaymentMethodCreateUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions *PaymentMethodCreateUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// An external token used to create a payment method.
type PaymentMethodCreateUSBankAccountExternalTokenParams struct {
	// The Plaid processor token to use for this bank account.
	PlaidProcessorToken *string `form:"plaid_processor_token" json:"plaid_processor_token,omitempty"`
	// The type of external token.
	Type *string `form:"type" json:"type"`
}

// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
type PaymentMethodCreateUSBankAccountParams struct {
	// Account holder type: individual or company.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// Account number of the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Account type: checkings or savings. Defaults to checking if omitted.
	AccountType *string `form:"account_type" json:"account_type,omitempty"`
	// An external token used to create a payment method.
	ExternalToken *PaymentMethodCreateUSBankAccountExternalTokenParams `form:"external_token" json:"external_token,omitempty"`
	// The ID of a Financial Connections Account to use as a payment method.
	FinancialConnectionsAccount *string `form:"financial_connections_account" json:"financial_connections_account,omitempty"`
	// Routing number of the bank account.
	RoutingNumber *string `form:"routing_number" json:"routing_number,omitempty"`
	// The ID of a bank account [Token](https://docs.stripe.com/api/tokens/object) to use as a payment method.
	Token *string `form:"token" json:"token,omitempty"`
}

// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
type PaymentMethodCreateVippsParams struct{}

// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
type PaymentMethodCreateWeChatPayParams struct{}

// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
type PaymentMethodCreateZipParams struct{}

// Creates a PaymentMethod object. Read the [Stripe.js reference](https://docs.stripe.com/docs/stripe-js/reference#stripe-create-payment-method) to learn how to create PaymentMethods via Stripe.js.
//
// Instead of creating a PaymentMethod directly, we recommend using the [PaymentIntents API to accept a payment immediately or the <a href="/docs/payments/save-and-reuse">SetupIntent](https://docs.stripe.com/docs/payments/accept-a-payment) API to collect payment method details ahead of a future payment.
type PaymentMethodCreateParams struct {
	Params `form:"*"`
	// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
	ACSSDebit *PaymentMethodCreateACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
	AeonPay *PaymentMethodCreateAeonPayParams `form:"aeon_pay" json:"aeon_pay,omitempty"`
	// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
	Affirm *PaymentMethodCreateAffirmParams `form:"affirm" json:"affirm,omitempty"`
	// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
	AfterpayClearpay *PaymentMethodCreateAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
	Alipay *PaymentMethodCreateAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to `unspecified`.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
	Alma *PaymentMethodCreateAlmaParams `form:"alma" json:"alma,omitempty"`
	// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
	AmazonPay *PaymentMethodCreateAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
	AUBECSDebit *PaymentMethodCreateAUBECSDebitParams `form:"au_becs_debit" json:"au_becs_debit,omitempty"`
	// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
	AuPay *PaymentMethodCreateAuPayParams `form:"au_pay" json:"au_pay,omitempty"`
	// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
	BACSDebit *PaymentMethodCreateBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
	Bancontact *PaymentMethodCreateBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
	Billie *PaymentMethodCreateBillieParams `form:"billie" json:"billie,omitempty"`
	// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
	BillingDetails *PaymentMethodCreateBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
	Bizum *PaymentMethodCreateBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
	BLIK *PaymentMethodCreateBLIKParams `form:"blik" json:"blik,omitempty"`
	// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
	Boleto *PaymentMethodCreateBoletoParams `form:"boleto" json:"boleto,omitempty"`
	// If this is a `card` PaymentMethod, this hash contains the user's card details. For backwards compatibility, you can alternatively provide a Stripe token (e.g., for Apple Pay, Amex Express Checkout, or legacy Checkout) into the card hash with format `card: {token: "tok_visa"}`. When providing a card number, you must meet the requirements for [PCI compliance](https://stripe.com/docs/security#validating-pci-compliance). We strongly recommend using Stripe.js instead of interacting with this API directly.
	Card *PaymentMethodCreateCardParams `form:"card" json:"card,omitempty"`
	// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
	Carecredit *PaymentMethodCreateCarecreditParams `form:"carecredit" json:"carecredit,omitempty"`
	// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
	CashApp *PaymentMethodCreateCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
	Crypto *PaymentMethodCreateCryptoParams `form:"crypto" json:"crypto,omitempty"`
	// If this is a `custom` PaymentMethod, this hash contains details about the Custom payment method.
	Custom *PaymentMethodCreateCustomParams `form:"custom" json:"custom,omitempty"`
	// The `Customer` to whom the original PaymentMethod is attached.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
	CustomerBalance *PaymentMethodCreateCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
	Dbarai *PaymentMethodCreateDbaraiParams `form:"dbarai" json:"dbarai,omitempty"`
	// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
	EPS *PaymentMethodCreateEPSParams `form:"eps" json:"eps,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
	FPX *PaymentMethodCreateFPXParams `form:"fpx" json:"fpx,omitempty"`
	// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
	Getflex *PaymentMethodCreateGetflexParams `form:"getflex" json:"getflex,omitempty"`
	// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
	GiftCard *PaymentMethodCreateGiftCardParams `form:"gift_card" json:"gift_card,omitempty"`
	// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
	Giropay *PaymentMethodCreateGiropayParams `form:"giropay" json:"giropay,omitempty"`
	// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
	Gopay *PaymentMethodCreateGopayParams `form:"gopay" json:"gopay,omitempty"`
	// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
	Grabpay *PaymentMethodCreateGrabpayParams `form:"grabpay" json:"grabpay,omitempty"`
	// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
	IDBankTransfer *PaymentMethodCreateIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
	IDEAL *PaymentMethodCreateIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
	InteracPresent *PaymentMethodCreateInteracPresentParams `form:"interac_present" json:"interac_present,omitempty"`
	// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
	KakaoPay *PaymentMethodCreateKakaoPayParams `form:"kakao_pay" json:"kakao_pay,omitempty"`
	// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
	Klarna *PaymentMethodCreateKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
	Konbini *PaymentMethodCreateKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
	KrCard *PaymentMethodCreateKrCardParams `form:"kr_card" json:"kr_card,omitempty"`
	// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
	Link *PaymentMethodCreateLinkParams `form:"link" json:"link,omitempty"`
	// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
	MbWay *PaymentMethodCreateMbWayParams `form:"mb_way" json:"mb_way,omitempty"`
	// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
	Merpay *PaymentMethodCreateMerpayParams `form:"merpay" json:"merpay,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
	Mobilepay *PaymentMethodCreateMobilepayParams `form:"mobilepay" json:"mobilepay,omitempty"`
	// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
	Multibanco *PaymentMethodCreateMultibancoParams `form:"multibanco" json:"multibanco,omitempty"`
	// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
	NaverPay *PaymentMethodCreateNaverPayParams `form:"naver_pay" json:"naver_pay,omitempty"`
	// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
	NzBankAccount *PaymentMethodCreateNzBankAccountParams `form:"nz_bank_account" json:"nz_bank_account,omitempty"`
	// If this is an `oxxo` PaymentMethod, this hash contains details about the OXXO payment method.
	OXXO *PaymentMethodCreateOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
	P24 *PaymentMethodCreateP24Params `form:"p24" json:"p24,omitempty"`
	// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
	PayByBank *PaymentMethodCreatePayByBankParams `form:"pay_by_bank" json:"pay_by_bank,omitempty"`
	// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
	Payco *PaymentMethodCreatePaycoParams `form:"payco" json:"payco,omitempty"`
	// The PaymentMethod to share.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
	PayNow *PaymentMethodCreatePayNowParams `form:"paynow" json:"paynow,omitempty"`
	// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
	Paypal *PaymentMethodCreatePaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
	Paypay *PaymentMethodCreatePaypayParams `form:"paypay" json:"paypay,omitempty"`
	// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
	Payto *PaymentMethodCreatePaytoParams `form:"payto" json:"payto,omitempty"`
	// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
	Pix *PaymentMethodCreatePixParams `form:"pix" json:"pix,omitempty"`
	// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
	PromptPay *PaymentMethodCreatePromptPayParams `form:"promptpay" json:"promptpay,omitempty"`
	// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
	Qris *PaymentMethodCreateQrisParams `form:"qris" json:"qris,omitempty"`
	// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
	RadarOptions *PaymentMethodCreateRadarOptionsParams `form:"radar_options" json:"radar_options,omitempty"`
	// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
	RakutenPay *PaymentMethodCreateRakutenPayParams `form:"rakuten_pay" json:"rakuten_pay,omitempty"`
	// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
	Rechnung *PaymentMethodCreateRechnungParams `form:"rechnung" json:"rechnung,omitempty"`
	// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
	RevolutPay *PaymentMethodCreateRevolutPayParams `form:"revolut_pay" json:"revolut_pay,omitempty"`
	// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
	SamsungPay *PaymentMethodCreateSamsungPayParams `form:"samsung_pay" json:"samsung_pay,omitempty"`
	// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
	Satispay *PaymentMethodCreateSatispayParams `form:"satispay" json:"satispay,omitempty"`
	// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
	Scalapay *PaymentMethodCreateScalapayParams `form:"scalapay" json:"scalapay,omitempty"`
	// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
	SEPADebit *PaymentMethodCreateSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
	Sequra *PaymentMethodCreateSequraParams `form:"sequra" json:"sequra,omitempty"`
	// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
	Sezzle *PaymentMethodCreateSezzleParams `form:"sezzle" json:"sezzle,omitempty"`
	// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
	Shopeepay *PaymentMethodCreateShopeepayParams `form:"shopeepay" json:"shopeepay,omitempty"`
	// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
	Sofort *PaymentMethodCreateSofortParams `form:"sofort" json:"sofort,omitempty"`
	// This hash contains details about the Stripe balance payment method.
	StripeBalance *PaymentMethodCreateStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
	Sunbit *PaymentMethodCreateSunbitParams `form:"sunbit" json:"sunbit,omitempty"`
	// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
	Swish *PaymentMethodCreateSwishParams `form:"swish" json:"swish,omitempty"`
	// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
	Tamara *PaymentMethodCreateTamaraParams `form:"tamara" json:"tamara,omitempty"`
	// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
	TossPay *PaymentMethodCreateTossPayParams `form:"toss_pay" json:"toss_pay,omitempty"`
	// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
	TWINT *PaymentMethodCreateTWINTParams `form:"twint" json:"twint,omitempty"`
	// The type of the PaymentMethod. An additional hash is included on the PaymentMethod with a name matching this value. It contains additional information specific to the PaymentMethod type.
	Type *string `form:"type" json:"type,omitempty"`
	// If this is a `upi` PaymentMethod, this hash contains details about the UPI payment method.
	Upi *PaymentMethodCreateUpiParams `form:"upi" json:"upi,omitempty"`
	// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
	USBankAccount *PaymentMethodCreateUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
	Vipps *PaymentMethodCreateVippsParams `form:"vipps" json:"vipps,omitempty"`
	// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
	WeChatPay *PaymentMethodCreateWeChatPayParams `form:"wechat_pay" json:"wechat_pay,omitempty"`
	// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
	Zip *PaymentMethodCreateZipParams `form:"zip" json:"zip,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentMethodCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentMethodCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves a PaymentMethod object attached to the StripeAccount. To retrieve a payment method attached to a Customer, you should use [Retrieve a Customer's PaymentMethods](https://docs.stripe.com/docs/api/payment_methods/customer)
type PaymentMethodRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PaymentMethodRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
type PaymentMethodUpdateBillingDetailsParams struct {
	// Billing address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Billing phone number (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Taxpayer identification number. Used only for transactions between LATAM buyers and non-LATAM sellers.
	TaxID       *string                                             `form:"tax_id" json:"tax_id,omitempty"`
	UnsetFields []PaymentMethodUpdateBillingDetailsParamsUnsetField `form:"-" json:"-"`
}

// PaymentMethodUpdateBillingDetailsParamsUnsetField is the list of fields that can be cleared/unset on PaymentMethodUpdateBillingDetailsParams.
type PaymentMethodUpdateBillingDetailsParamsUnsetField string

const (
	PaymentMethodUpdateBillingDetailsParamsUnsetFieldAddress PaymentMethodUpdateBillingDetailsParamsUnsetField = "address"
	PaymentMethodUpdateBillingDetailsParamsUnsetFieldEmail   PaymentMethodUpdateBillingDetailsParamsUnsetField = "email"
	PaymentMethodUpdateBillingDetailsParamsUnsetFieldName    PaymentMethodUpdateBillingDetailsParamsUnsetField = "name"
	PaymentMethodUpdateBillingDetailsParamsUnsetFieldPhone   PaymentMethodUpdateBillingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentMethodUpdateBillingDetailsParams) AddUnsetField(field PaymentMethodUpdateBillingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Updates the network token's expiration. The network token number can't be updated; create a new PaymentMethod instead.
type PaymentMethodUpdateCardNetworkTokenParams struct {
	// Two-digit number representing the card's expiration month.
	ExpMonth *int64 `form:"exp_month" json:"exp_month,omitempty"`
	// Four-digit number representing the card's expiration year.
	ExpYear *int64 `form:"exp_year" json:"exp_year,omitempty"`
}

// Contains information about card networks used to process the payment.
type PaymentMethodUpdateCardNetworksParams struct {
	// The customer's preferred card network for co-branded cards. Supports `cartes_bancaires`, `mastercard`, or `visa`. Selection of a network that does not apply to the card will be stored as `invalid_preference` on the card.
	Preferred   *string                                           `form:"preferred" json:"preferred,omitempty"`
	UnsetFields []PaymentMethodUpdateCardNetworksParamsUnsetField `form:"-" json:"-"`
}

// PaymentMethodUpdateCardNetworksParamsUnsetField is the list of fields that can be cleared/unset on PaymentMethodUpdateCardNetworksParams.
type PaymentMethodUpdateCardNetworksParamsUnsetField string

const (
	PaymentMethodUpdateCardNetworksParamsUnsetFieldPreferred PaymentMethodUpdateCardNetworksParamsUnsetField = "preferred"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentMethodUpdateCardNetworksParams) AddUnsetField(field PaymentMethodUpdateCardNetworksParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `card` PaymentMethod, this hash contains the user's card details.
type PaymentMethodUpdateCardParams struct {
	// Two-digit number representing the card's expiration month.
	ExpMonth *int64 `form:"exp_month" json:"exp_month,omitempty"`
	// Four-digit number representing the card's expiration year.
	ExpYear *int64 `form:"exp_year" json:"exp_year,omitempty"`
	// Contains information about card networks used to process the payment.
	Networks *PaymentMethodUpdateCardNetworksParams `form:"networks" json:"networks,omitempty"`
	// Updates the network token's expiration. The network token number can't be updated; create a new PaymentMethod instead.
	NetworkToken *PaymentMethodUpdateCardNetworkTokenParams `form:"network_token" json:"network_token,omitempty"`
}

// If this is a `custom` PaymentMethod, this hash contains details about the Custom payment method.
type PaymentMethodUpdateCustomParams struct {
	// A reference to an external payment method, such as a PayPal Billing Agreement ID.
	PaymentMethodReference *string `form:"payment_method_reference" json:"payment_method_reference,omitempty"`
	// Indicates whether the payment method supports off-session payments.
	Usage *string `form:"usage" json:"usage,omitempty"`
}

// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
type PaymentMethodUpdateUSBankAccountParams struct {
	// Bank account holder type.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// Bank account type.
	AccountType *string `form:"account_type" json:"account_type,omitempty"`
}

// Updates a PaymentMethod object. A PaymentMethod must be attached to a customer to be updated.
type PaymentMethodUpdateParams struct {
	Params `form:"*"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to `unspecified`.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
	BillingDetails *PaymentMethodUpdateBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// If this is a `card` PaymentMethod, this hash contains the user's card details.
	Card *PaymentMethodUpdateCardParams `form:"card" json:"card,omitempty"`
	// If this is a `custom` PaymentMethod, this hash contains details about the Custom payment method.
	Custom *PaymentMethodUpdateCustomParams `form:"custom" json:"custom,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
	USBankAccount *PaymentMethodUpdateUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	UnsetFields   []PaymentMethodUpdateParamsUnsetField   `form:"-" json:"-"`
}

// PaymentMethodUpdateParamsUnsetField is the list of fields that can be cleared/unset on PaymentMethodUpdateParams.
type PaymentMethodUpdateParamsUnsetField string

const (
	PaymentMethodUpdateParamsUnsetFieldMetadata PaymentMethodUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PaymentMethodUpdateParams) AddUnsetField(field PaymentMethodUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PaymentMethodUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PaymentMethodUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type PaymentMethodACSSDebit struct {
	// Account number of the bank account.
	AccountNumber string `json:"account_number,omitempty"`
	// Name of the bank associated with the bank account.
	BankName string `json:"bank_name"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Institution number of the bank account.
	InstitutionNumber string `json:"institution_number"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// Transit number of the bank account.
	TransitNumber string `json:"transit_number"`
}
type PaymentMethodAeonPay struct{}
type PaymentMethodAffirm struct{}
type PaymentMethodAfterpayClearpay struct{}
type PaymentMethodAlipay struct{}
type PaymentMethodAlma struct{}
type PaymentMethodAmazonPay struct{}
type PaymentMethodAUBECSDebit struct {
	// Six-digit number identifying bank and branch associated with this bank account.
	BSBNumber string `json:"bsb_number"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
}
type PaymentMethodAuPay struct{}
type PaymentMethodBACSDebit struct {
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// Sort code of the bank account. (e.g., `10-20-30`)
	SortCode string `json:"sort_code"`
}
type PaymentMethodBancontact struct{}
type PaymentMethodBillie struct{}
type PaymentMethodBillingDetails struct {
	// Billing address.
	Address *Address `json:"address"`
	// Email address.
	Email string `json:"email"`
	// Full name.
	Name string `json:"name"`
	// Billing phone number (including extension).
	Phone string `json:"phone"`
	// Taxpayer identification number. Used only for transactions between LATAM buyers and non-LATAM sellers.
	TaxID string `json:"tax_id"`
}
type PaymentMethodBizum struct {
	// A unique identifier for the buyer as determined by the local payment processor.
	BuyerID string `json:"buyer_id,omitempty"`
}
type PaymentMethodBLIK struct {
	// A unique and immutable identifier assigned by BLIK to every buyer.
	BuyerID string `json:"buyer_id,omitempty"`
}
type PaymentMethodBoleto struct {
	// Uniquely identifies the customer tax id (CNPJ or CPF)
	TaxID string `json:"tax_id"`
}
type PaymentMethodCardBenefits struct {
	// Issuer of this benefit card
	Issuer string `json:"issuer"`
	// Available benefit programs for this card
	Programs []string `json:"programs"`
}

// Checks on Card address and CVC if provided.
type PaymentMethodCardChecks struct {
	// If an address line1 was provided, results of the check, one of `pass`, `fail`, `unavailable`, or `unchecked`.
	AddressLine1Check PaymentMethodCardChecksAddressLine1Check `json:"address_line1_check"`
	// If an address postal code was provided, results of the check, one of `pass`, `fail`, `unavailable`, or `unchecked`.
	AddressPostalCodeCheck PaymentMethodCardChecksAddressPostalCodeCheck `json:"address_postal_code_check"`
	// If a CVC was provided, results of the check, one of `pass`, `fail`, `unavailable`, or `unchecked`.
	CVCCheck PaymentMethodCardChecksCVCCheck `json:"cvc_check"`
}
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentBenefitsFRMealVoucher struct {
	// The 14-digit SIRET of the meal voucher acceptor used for this charge.
	Siret string `json:"siret"`
}
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentBenefits struct {
	FRMealVoucher *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentBenefitsFRMealVoucher `json:"fr_meal_voucher,omitempty"`
	// Issuer of the benefit card utilized on this payment
	Issuer string `json:"issuer"`
}

// Fleet prompts and values collected for this transaction.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatum struct {
	// The prompt that the Terminal SDK displays to collect this Fleet value.
	Prompt PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumPrompt `json:"prompt"`
	// Whether the collected value is printed on the receipt.
	ReceiptBehavior PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatumReceiptBehavior `json:"receipt_behavior"`
	// The value collected for this Fleet prompt.
	Value string `json:"value"`
}
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleet struct {
	// Fleet prompts and values collected for this transaction.
	TransactionData []*PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleetTransactionDatum `json:"transaction_data"`
}
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentMulticapture struct {
	// Indicates whether or not multiple captures are supported.
	Status PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentMulticaptureStatus `json:"status"`
}

// Details about payments collected offline.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentOffline struct {
	// Time at which the payment was collected while offline
	StoredAt int64 `json:"stored_at"`
	// The method used to process this payment method offline. Only deferred is allowed.
	Type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentOfflineType `json:"type"`
}

// Whether the PaymentIntent can be reauthorized or not.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReauthorization struct {
	// Indicates whether or not the reauthorization feature is supported.
	Status PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReauthorizationStatus `json:"status"`
}

// A message from the card issuer to show to the cardholder, and where it must be shown.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessage struct {
	// Where the message must be printed or displayed. An empty list means the message must not be shown.
	Destinations []PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessageDestination `json:"destinations"`
	// The message from the card issuer, such as the remaining balance.
	Value string `json:"value"`
}

// A collection of fields required to be displayed on receipts. Only required for EMV transactions.
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceipt struct {
	// The type of account being debited or credited
	AccountType PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptAccountType `json:"account_type,omitempty"`
	// The Application Cryptogram, a unique value generated by the card to authenticate the transaction with issuers.
	ApplicationCryptogram string `json:"application_cryptogram"`
	// The Application Identifier (AID) on the card used to determine which networks are eligible to process the transaction. Referenced from EMV tag 9F12, data encoded on the card's chip.
	ApplicationPreferredName string `json:"application_preferred_name"`
	// Identifier for this transaction.
	AuthorizationCode string `json:"authorization_code"`
	// EMV tag 8A. A code returned by the card issuer.
	AuthorizationResponseCode string `json:"authorization_response_code"`
	// A message from the card issuer to show to the cardholder, and where it must be shown.
	CardholderMessage *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceiptCardholderMessage `json:"cardholder_message,omitempty"`
	// Describes the method used by the cardholder to verify ownership of the card. One of the following: `approval`, `failure`, `none`, `offline_pin`, `offline_pin_and_signature`, `online_pin`, or `signature`.
	CardholderVerificationMethod string `json:"cardholder_verification_method"`
	// Similar to the application_preferred_name, identifying the applications (AIDs) available on the card. Referenced from EMV tag 84.
	DedicatedFileName string `json:"dedicated_file_name"`
	// A 5-byte string that records the checks and validations that occur between the card and the terminal. These checks determine how the terminal processes the transaction and what risk tolerance is acceptable. Referenced from EMV Tag 95.
	TerminalVerificationResults string `json:"terminal_verification_results"`
	// An indication of which steps were completed during the card read process. Referenced from EMV Tag 9B.
	TransactionStatusInformation string `json:"transaction_status_information"`
}
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWallet struct {
	// The type of mobile wallet, one of `apple_pay`, `google_pay`, `samsung_pay`, or `unknown`.
	Type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWalletType `json:"type"`
}
type PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresent struct {
	// The authorized amount
	AmountAuthorized int64                                                                  `json:"amount_authorized"`
	Benefits         *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentBenefits `json:"benefits,omitempty"`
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
	Fingerprint string                                                              `json:"fingerprint"`
	Fleet       *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentFleet `json:"fleet,omitempty"`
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
	Location     string                                                                     `json:"location,omitempty"`
	Multicapture *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentMulticapture `json:"multicapture,omitempty"`
	// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
	Network string `json:"network"`
	// This is used by the financial networks to identify a transaction. Visa calls this the Transaction ID, Mastercard calls this the Trace ID, and American Express calls this the Acquirer Reference Data. This value will be present if it is returned by the financial network in the authorization response, and null otherwise.
	NetworkTransactionID string `json:"network_transaction_id"`
	// Details about payments collected offline.
	Offline *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentOffline `json:"offline"`
	// Defines whether the authorized amount can be over-captured or not
	OvercaptureSupported bool `json:"overcapture_supported"`
	// The languages that the issuing bank recommends using for localizing any customer-facing text, as read from the card. Referenced from EMV tag 5F2D, data encoded on the card's chip.
	PreferredLocales []string `json:"preferred_locales"`
	// ID of the [reader](https://docs.stripe.com/api/terminal/readers) this transaction was made on.
	Reader string `json:"reader,omitempty"`
	// How card details were read in this transaction.
	ReadMethod PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReadMethod `json:"read_method"`
	// Whether the PaymentIntent can be reauthorized or not.
	Reauthorization *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReauthorization `json:"reauthorization,omitempty"`
	// The time at which the associated PaymentIntent will transition to a terminal state if it is not reauthorized.
	ReauthorizeBefore int64 `json:"reauthorize_before,omitempty"`
	// A collection of fields required to be displayed on receipts. Only required for EMV transactions.
	Receipt *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentReceipt `json:"receipt"`
	// The retrieval reference number assigned to this transaction.
	RetrievalReferenceNumber string                                                               `json:"retrieval_reference_number,omitempty"`
	Wallet                   *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentWallet `json:"wallet,omitempty"`
}

// Transaction-specific details of the payment method used in the payment.
type PaymentMethodCardGeneratedFromPaymentMethodDetails struct {
	CardPresent *PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresent `json:"card_present,omitempty"`
	// The type of payment method transaction-specific details from the transaction that generated this `card` payment method. Always `card_present`.
	Type string `json:"type"`
}

// Details of the original PaymentMethod that created this object.
type PaymentMethodCardGeneratedFrom struct {
	// The charge that created this object.
	Charge string `json:"charge"`
	// Transaction-specific details of the payment method used in the payment.
	PaymentMethodDetails *PaymentMethodCardGeneratedFromPaymentMethodDetails `json:"payment_method_details"`
	// The ID of the SetupAttempt that generated this PaymentMethod, if any.
	SetupAttempt *SetupAttempt `json:"setup_attempt"`
}

// If this card has a network token credential, this contains the details of the network token credential.
type PaymentMethodCardNetworkToken struct {
	// Two-digit number representing the network token's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the network token's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies this particular network token number.
	Fingerprint string `json:"fingerprint"`
	// The last four digits of the network token.
	Last4 string `json:"last4"`
	// The source integration type of the network token.
	Source PaymentMethodCardNetworkTokenSource `json:"source"`
	// The status of the network token.
	Status PaymentMethodCardNetworkTokenStatus `json:"status"`
}

// Contains information about card networks that can be used to process the payment.
type PaymentMethodCardNetworks struct {
	// All networks available for selection via [payment_method_options.card.network](https://docs.stripe.com/api/payment_intents/confirm#confirm_payment_intent-payment_method_options-card-network).
	Available []PaymentMethodCardNetworksAvailable `json:"available"`
	// The preferred network for co-branded cards. Can be `cartes_bancaires`, `mastercard`, `visa` or `invalid_preference` if requested network is not valid for the card.
	Preferred PaymentMethodCardNetworksPreferred `json:"preferred"`
}

// Contains details on how this Card may be used for 3D Secure authentication.
type PaymentMethodCardThreeDSecureUsage struct {
	// Whether 3D Secure is supported on this card.
	Supported bool `json:"supported"`
}
type PaymentMethodCardWalletAmexExpressCheckout struct{}
type PaymentMethodCardWalletApplePay struct{}
type PaymentMethodCardWalletGooglePay struct{}
type PaymentMethodCardWalletLink struct{}
type PaymentMethodCardWalletMasterpass struct {
	// Owner's verified billing address. Values are verified or provided by the wallet directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	BillingAddress *Address `json:"billing_address"`
	// Owner's verified email. Values are verified or provided by the wallet directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	Email string `json:"email"`
	// Owner's verified full name. Values are verified or provided by the wallet directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	Name string `json:"name"`
	// Owner's verified shipping address. Values are verified or provided by the wallet directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	ShippingAddress *Address `json:"shipping_address"`
}
type PaymentMethodCardWalletSamsungPay struct{}
type PaymentMethodCardWalletVisaCheckout struct {
	// Owner's verified billing address. Values are verified or provided by the wallet directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	BillingAddress *Address `json:"billing_address"`
	// Owner's verified email. Values are verified or provided by the wallet directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	Email string `json:"email"`
	// Owner's verified full name. Values are verified or provided by the wallet directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	Name string `json:"name"`
	// Owner's verified shipping address. Values are verified or provided by the wallet directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	ShippingAddress *Address `json:"shipping_address"`
}

// If this Card is part of a card wallet, this contains the details of the card wallet.
type PaymentMethodCardWallet struct {
	AmexExpressCheckout *PaymentMethodCardWalletAmexExpressCheckout `json:"amex_express_checkout,omitempty"`
	ApplePay            *PaymentMethodCardWalletApplePay            `json:"apple_pay,omitempty"`
	// (For tokenized numbers only.) The last four digits of the device account number.
	DynamicLast4 string                             `json:"dynamic_last4"`
	GooglePay    *PaymentMethodCardWalletGooglePay  `json:"google_pay,omitempty"`
	Link         *PaymentMethodCardWalletLink       `json:"link,omitempty"`
	Masterpass   *PaymentMethodCardWalletMasterpass `json:"masterpass,omitempty"`
	SamsungPay   *PaymentMethodCardWalletSamsungPay `json:"samsung_pay,omitempty"`
	// The type of the card wallet, one of `amex_express_checkout`, `apple_pay`, `google_pay`, `masterpass`, `samsung_pay`, `visa_checkout`, or `link`. An additional hash is included on the Wallet subhash with a name matching this value. It contains additional information specific to the card wallet type.
	Type         PaymentMethodCardWalletType          `json:"type"`
	VisaCheckout *PaymentMethodCardWalletVisaCheckout `json:"visa_checkout,omitempty"`
}
type PaymentMethodCard struct {
	Benefits *PaymentMethodCardBenefits `json:"benefits,omitempty"`
	// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
	Brand PaymentMethodCardBrand `json:"brand"`
	// Checks on Card address and CVC if provided.
	Checks *PaymentMethodCardChecks `json:"checks"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// The brand to use when displaying the card, this accounts for customer's brand choice on dual-branded cards. Can be `american_express`, `cartes_bancaires`, `diners_club`, `discover`, `eftpos_australia`, `interac`, `jcb`, `mastercard`, `union_pay`, `visa`, or `other` and may contain more values in the future.
	DisplayBrand string `json:"display_brand"`
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies this particular card number. You can use this attribute to check whether two customers who've signed up with you are using the same card number, for example. For payment methods that tokenize card information (Apple Pay, Google Pay), the tokenized number might be provided instead of the underlying card number.
	//
	// *As of May 1, 2021, card fingerprint in India for Connect changed to allow two fingerprints for the same card---one for India and one for the rest of the world.*
	Fingerprint string `json:"fingerprint,omitempty"`
	// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
	Funding CardFunding `json:"funding"`
	// Details of the original PaymentMethod that created this object.
	GeneratedFrom *PaymentMethodCardGeneratedFrom `json:"generated_from"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
	// Contains information about card networks that can be used to process the payment.
	Networks *PaymentMethodCardNetworks `json:"networks"`
	// If this card has a network token credential, this contains the details of the network token credential.
	NetworkToken *PaymentMethodCardNetworkToken `json:"network_token,omitempty"`
	// Status of a card based on the card issuer.
	RegulatedStatus PaymentMethodCardRegulatedStatus `json:"regulated_status"`
	// Contains details on how this Card may be used for 3D Secure authentication.
	ThreeDSecureUsage *PaymentMethodCardThreeDSecureUsage `json:"three_d_secure_usage"`
	// If this Card is part of a card wallet, this contains the details of the card wallet.
	Wallet *PaymentMethodCardWallet `json:"wallet"`
	// Please note that the fields below are for internal use only and are not returned
	// as part of standard API requests.
	// A high-level description of the type of cards issued in this range. (For internal use only and not typically available in standard API requests.)
	Description string `json:"description,omitempty"`
	// Issuer identification number of the card. (For internal use only and not typically available in standard API requests.)
	IIN string `json:"iin,omitempty"`
	// The name of the card's issuing bank. (For internal use only and not typically available in standard API requests.)
	Issuer string `json:"issuer,omitempty"`
}
type PaymentMethodCardPresentBenefits struct {
	// Issuer of this benefit card
	Issuer string `json:"issuer"`
	// Available benefit programs for this card
	Programs []string `json:"programs"`
}

// Contains information about card networks that can be used to process the payment.
type PaymentMethodCardPresentNetworks struct {
	// All networks available for selection via [payment_method_options.card.network](https://docs.stripe.com/api/payment_intents/confirm#confirm_payment_intent-payment_method_options-card-network).
	Available []string `json:"available"`
	// The preferred network for the card.
	Preferred string `json:"preferred"`
}

// Details about payment methods collected offline.
type PaymentMethodCardPresentOffline struct {
	// Time at which the payment was collected while offline
	StoredAt int64 `json:"stored_at"`
	// The method used to process this payment method offline. Only deferred is allowed.
	Type PaymentMethodCardPresentOfflineType `json:"type"`
}
type PaymentMethodCardPresentWallet struct {
	// The type of mobile wallet, one of `apple_pay`, `google_pay`, `samsung_pay`, or `unknown`.
	Type PaymentMethodCardPresentWalletType `json:"type"`
}
type PaymentMethodCardPresent struct {
	Benefits *PaymentMethodCardPresentBenefits `json:"benefits,omitempty"`
	// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
	Brand string `json:"brand"`
	// The [product code](https://stripe.com/docs/card-product-codes) that identifies the specific program or product associated with a card.
	BrandProduct string `json:"brand_product"`
	// The cardholder name as read from the card, in [ISO 7813](https://en.wikipedia.org/wiki/ISO/IEC_7813) format. May include alphanumeric characters, special characters and first/last name separator (`/`). In some cases, the cardholder name may not be available depending on how the issuer has configured the card. Cardholder name is typically not available on swipe or contactless payments, such as those made with Apple Pay and Google Pay.
	CardholderName string `json:"cardholder_name"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// A high-level description of the type of cards issued in this range. (For internal use only and not typically available in standard API requests.)
	Description string `json:"description,omitempty"`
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
	// Issuer identification number of the card. (For internal use only and not typically available in standard API requests.)
	IIN string `json:"iin,omitempty"`
	// The name of the card's issuing bank. (For internal use only and not typically available in standard API requests.)
	Issuer string `json:"issuer,omitempty"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
	// Contains information about card networks that can be used to process the payment.
	Networks *PaymentMethodCardPresentNetworks `json:"networks"`
	// Details about payment methods collected offline.
	Offline *PaymentMethodCardPresentOffline `json:"offline"`
	// The languages that the issuing bank recommends using for localizing any customer-facing text, as read from the card. Referenced from EMV tag 5F2D, data encoded on the card's chip.
	PreferredLocales []string `json:"preferred_locales"`
	// How card details were read in this transaction.
	ReadMethod PaymentMethodCardPresentReadMethod `json:"read_method"`
	Wallet     *PaymentMethodCardPresentWallet    `json:"wallet,omitempty"`
}
type PaymentMethodCarecredit struct{}
type PaymentMethodCashApp struct {
	// A unique and immutable identifier assigned by Cash App to every buyer.
	BuyerID string `json:"buyer_id"`
	// A public identifier for buyers using Cash App.
	Cashtag string `json:"cashtag"`
}
type PaymentMethodCrypto struct{}

// Contains information about the Dashboard-only CustomPaymentMethodType logo.
type PaymentMethodCustomLogo struct {
	// Content type of the Dashboard-only CustomPaymentMethodType logo.
	ContentType string `json:"content_type"`
	// URL of the Dashboard-only CustomPaymentMethodType logo.
	URL string `json:"url"`
}
type PaymentMethodCustom struct {
	// Display name of the Dashboard-only CustomPaymentMethodType.
	DisplayName string `json:"display_name"`
	// Contains information about the Dashboard-only CustomPaymentMethodType logo.
	Logo *PaymentMethodCustomLogo `json:"logo"`
	// A reference to an external payment method, such as a PayPal Billing Agreement ID.
	PaymentMethodReference string `json:"payment_method_reference,omitempty"`
	// ID of the Dashboard-only CustomPaymentMethodType. Not expandable.
	Type string `json:"type"`
	// Indicates whether the payment method supports off-session payments.
	Usage PaymentMethodCustomUsage `json:"usage,omitempty"`
}
type PaymentMethodCustomerBalance struct{}
type PaymentMethodDbarai struct{}
type PaymentMethodEPS struct {
	// The customer's bank. Should be one of `arzte_und_apotheker_bank`, `austrian_anadi_bank_ag`, `bank_austria`, `bankhaus_carl_spangler`, `bankhaus_schelhammer_und_schattera_ag`, `bawag_psk_ag`, `bks_bank_ag`, `brull_kallmus_bank_ag`, `btv_vier_lander_bank`, `capital_bank_grawe_gruppe_ag`, `deutsche_bank_ag`, `dolomitenbank`, `easybank_ag`, `erste_bank_und_sparkassen`, `hypo_alpeadriabank_international_ag`, `hypo_noe_lb_fur_niederosterreich_u_wien`, `hypo_oberosterreich_salzburg_steiermark`, `hypo_tirol_bank_ag`, `hypo_vorarlberg_bank_ag`, `hypo_bank_burgenland_aktiengesellschaft`, `marchfelder_bank`, `oberbank_ag`, `raiffeisen_bankengruppe_osterreich`, `schoellerbank_ag`, `sparda_bank_wien`, `volksbank_gruppe`, `volkskreditbank_ag`, or `vr_bank_braunau`.
	Bank string `json:"bank"`
}
type PaymentMethodFPX struct {
	// Account holder type, if provided. Can be one of `individual` or `company`.
	AccountHolderType PaymentMethodFPXAccountHolderType `json:"account_holder_type"`
	// The customer's bank, if provided. Can be one of `affin_bank`, `agrobank`, `alliance_bank`, `ambank`, `bank_islam`, `bank_muamalat`, `bnp_paribas`, `bank_rakyat`, `bsn`, `cimb`, `citibank`, `hong_leong_bank`, `hsbc`, `kfh`, `maybank2u`, `ocbc`, `public_bank`, `rhb`, `standard_chartered`, `uob`, `deutsche_bank`, `maybank2e`, `mbsb_bank`, `pb_enterprise`, or `bank_of_china`.
	Bank string `json:"bank"`
}
type PaymentMethodGetflex struct{}
type PaymentMethodGiftCard struct {
	// The brand of the gift card.
	Brand PaymentMethodGiftCardBrand `json:"brand"`
	// The expiration month of the gift card.
	ExpMonth int64 `json:"exp_month"`
	// The expiration year of the gift card.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies the gift card.
	Fingerprint string `json:"fingerprint,omitempty"`
	// The last four digits of the gift card number.
	Last4 string `json:"last4"`
}
type PaymentMethodGiropay struct{}
type PaymentMethodGopay struct{}
type PaymentMethodGrabpay struct{}
type PaymentMethodIDBankTransfer struct {
	Bank        PaymentMethodIDBankTransferBank `json:"bank"`
	BankCode    string                          `json:"bank_code"`
	BankName    string                          `json:"bank_name"`
	DisplayName string                          `json:"display_name"`
}
type PaymentMethodIDEAL struct {
	// The customer's bank, if provided. Can be one of `abn_amro`, `adyen`, `asn_bank`, `bunq`, `buut`, `finom`, `handelsbanken`, `ing`, `knab`, `mollie`, `moneyou`, `n26`, `nn`, `rabobank`, `regiobank`, `revolut`, `sns_bank`, `triodos_bank`, `van_lanschot`, or `yoursafe`.
	Bank string `json:"bank"`
	// The Bank Identifier Code of the customer's bank, if the bank was provided.
	BIC string `json:"bic"`
}

// Contains information about card networks that can be used to process the payment.
type PaymentMethodInteracPresentNetworks struct {
	// All networks available for selection via [payment_method_options.card.network](https://docs.stripe.com/api/payment_intents/confirm#confirm_payment_intent-payment_method_options-card-network).
	Available []string `json:"available"`
	// The preferred network for the card.
	Preferred string `json:"preferred"`
}
type PaymentMethodInteracPresent struct {
	// Card brand. Can be `interac`, `mastercard` or `visa`.
	Brand string `json:"brand"`
	// The cardholder name as read from the card, in [ISO 7813](https://en.wikipedia.org/wiki/ISO/IEC_7813) format. May include alphanumeric characters, special characters and first/last name separator (`/`). In some cases, the cardholder name may not be available depending on how the issuer has configured the card. Cardholder name is typically not available on swipe or contactless payments, such as those made with Apple Pay and Google Pay.
	CardholderName string `json:"cardholder_name"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// A high-level description of the type of cards issued in this range. (For internal use only and not typically available in standard API requests.)
	Description string `json:"description,omitempty"`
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
	// Issuer identification number of the card. (For internal use only and not typically available in standard API requests.)
	IIN string `json:"iin,omitempty"`
	// The name of the card's issuing bank. (For internal use only and not typically available in standard API requests.)
	Issuer string `json:"issuer,omitempty"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
	// Contains information about card networks that can be used to process the payment.
	Networks *PaymentMethodInteracPresentNetworks `json:"networks"`
	// The languages that the issuing bank recommends using for localizing any customer-facing text, as read from the card. Referenced from EMV tag 5F2D, data encoded on the card's chip.
	PreferredLocales []string `json:"preferred_locales"`
	// How card details were read in this transaction.
	ReadMethod PaymentMethodInteracPresentReadMethod `json:"read_method"`
}
type PaymentMethodKakaoPay struct{}

// The customer's date of birth, if provided.
type PaymentMethodKlarnaDOB struct {
	// The day of birth, between 1 and 31.
	Day int64 `json:"day"`
	// The month of birth, between 1 and 12.
	Month int64 `json:"month"`
	// The four-digit year of birth.
	Year int64 `json:"year"`
}
type PaymentMethodKlarna struct {
	// The customer's date of birth, if provided.
	DOB *PaymentMethodKlarnaDOB `json:"dob,omitempty"`
}
type PaymentMethodKonbini struct{}
type PaymentMethodKrCard struct {
	// The local credit or debit card brand.
	Brand PaymentMethodKrCardBrand `json:"brand"`
	// The last four digits of the card. This may not be present for American Express cards.
	Last4 string `json:"last4"`
}
type PaymentMethodLink struct {
	// Account owner's email address.
	Email string `json:"email"`
	// [Deprecated] This is a legacy parameter that no longer has any function.
	// Deprecated:
	PersistentToken string `json:"persistent_token,omitempty"`
}
type PaymentMethodMbWay struct{}
type PaymentMethodMerpay struct{}
type PaymentMethodMobilepay struct{}
type PaymentMethodMultibanco struct{}
type PaymentMethodNaverPay struct {
	// Uniquely identifies this particular Naver Pay account. You can use this attribute to check whether two Naver Pay accounts are the same.
	BuyerID string `json:"buyer_id"`
	// Whether to fund this transaction with Naver Pay points or a card.
	Funding PaymentMethodNaverPayFunding `json:"funding"`
}
type PaymentMethodNzBankAccount struct {
	// The name on the bank account. Only present if the account holder name is different from the name of the authorized signatory collected in the PaymentMethod's billing details.
	AccountHolderName string `json:"account_holder_name"`
	// The numeric code for the bank account's bank.
	BankCode string `json:"bank_code"`
	// The name of the bank.
	BankName string `json:"bank_name"`
	// The numeric code for the bank account's bank branch.
	BranchCode string `json:"branch_code"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// The suffix of the bank account number.
	Suffix string `json:"suffix"`
}
type PaymentMethodOXXO struct{}
type PaymentMethodP24 struct {
	// The customer's bank, if provided.
	Bank string `json:"bank"`
}
type PaymentMethodPayByBank struct{}
type PaymentMethodPayco struct{}
type PaymentMethodPayNow struct{}
type PaymentMethodPaypal struct {
	// Two-letter ISO code representing the buyer's country. Values are provided by PayPal directly (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	Country string `json:"country"`
	// Uniquely identifies this particular PayPal account. You can use this attribute to check whether two PayPal accounts are the same.
	Fingerprint string `json:"fingerprint,omitempty"`
	// Owner's email. Values are provided by PayPal directly
	// (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	PayerEmail string `json:"payer_email"`
	// PayPal account PayerID. This identifier uniquely identifies the PayPal customer.
	PayerID string `json:"payer_id"`
	// Owner's verified email. Values are verified or provided by PayPal directly
	// (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	VerifiedEmail string `json:"verified_email,omitempty"`
}
type PaymentMethodPaypay struct{}
type PaymentMethodPayto struct {
	// Bank-State-Branch number of the bank account.
	BSBNumber string `json:"bsb_number"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// The PayID alias for the bank account.
	PayID string `json:"pay_id"`
}
type PaymentMethodPix struct {
	// Uniquely identifies this particular Pix account. You can use this attribute to check whether two Pix accounts are the same.
	Fingerprint string `json:"fingerprint,omitempty"`
}
type PaymentMethodPromptPay struct{}
type PaymentMethodQris struct{}

// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
type PaymentMethodRadarOptions struct {
	// A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	Session string `json:"session,omitempty"`
}
type PaymentMethodRakutenPay struct{}
type PaymentMethodRechnungDOB struct {
	// The day of birth, between 1 and 31.
	Day int64 `json:"day"`
	// The month of birth, between 1 and 12.
	Month int64 `json:"month"`
	// The four-digit year of birth.
	Year int64 `json:"year"`
}
type PaymentMethodRechnung struct {
	DOB *PaymentMethodRechnungDOB `json:"dob,omitempty"`
}

// Redaction status of this PaymentMethod. If the PaymentMethod is not redacted, this field will be null.
type PaymentMethodRedaction struct {
	// Indicates whether this object and its related objects have been redacted or not.
	Status PaymentMethodRedactionStatus `json:"status"`
}
type PaymentMethodRevolutPay struct{}
type PaymentMethodSamsungPay struct{}
type PaymentMethodSatispay struct{}
type PaymentMethodScalapay struct{}

// Information about the object that generated this PaymentMethod.
type PaymentMethodSEPADebitGeneratedFrom struct {
	// The ID of the Charge that generated this PaymentMethod, if any.
	Charge *Charge `json:"charge"`
	// The ID of the PaymentMethod that generated this PaymentMethod, if any.
	PaymentMethod *PaymentMethod `json:"payment_method,omitempty"`
	// The ID of the SetupAttempt that generated this PaymentMethod, if any.
	SetupAttempt *SetupAttempt `json:"setup_attempt"`
}
type PaymentMethodSEPADebit struct {
	// Bank code of bank associated with the bank account.
	BankCode string `json:"bank_code"`
	// Branch code of bank associated with the bank account.
	BranchCode string `json:"branch_code"`
	// Two-letter ISO code representing the country the bank account is located in.
	Country string `json:"country"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Information about the object that generated this PaymentMethod.
	GeneratedFrom *PaymentMethodSEPADebitGeneratedFrom `json:"generated_from"`
	// Last four characters of the IBAN.
	Last4 string `json:"last4"`
}
type PaymentMethodSequra struct{}
type PaymentMethodSezzle struct{}
type PaymentMethodShopeepay struct{}
type PaymentMethodSofort struct {
	// Two-letter ISO code representing the country the bank account is located in.
	Country string `json:"country"`
}
type PaymentMethodStripeBalance struct {
	// The connected account ID whose Stripe balance to use as the source of payment
	Account string `json:"account,omitempty"`
}
type PaymentMethodSunbit struct{}
type PaymentMethodSwish struct{}
type PaymentMethodTamara struct{}
type PaymentMethodTossPay struct {
	// The buyer identifier provided by NICE for this Toss Pay account, when available.
	BuyerID string `json:"buyer_id"`
}
type PaymentMethodTWINT struct{}
type PaymentMethodUpi struct {
	// Customer's unique Virtual Payment Address
	Vpa string `json:"vpa"`
}

// Contains information about US bank account networks that can be used.
type PaymentMethodUSBankAccountNetworks struct {
	// The preferred network.
	Preferred string `json:"preferred"`
	// All supported networks.
	Supported []PaymentMethodUSBankAccountNetworksSupported `json:"supported"`
}
type PaymentMethodUSBankAccountStatusDetailsBlocked struct {
	// The ACH network code that resulted in this block.
	NetworkCode PaymentMethodUSBankAccountStatusDetailsBlockedNetworkCode `json:"network_code"`
	// The reason why this PaymentMethod's fingerprint has been blocked
	Reason PaymentMethodUSBankAccountStatusDetailsBlockedReason `json:"reason"`
}

// Contains information about the future reusability of this PaymentMethod.
type PaymentMethodUSBankAccountStatusDetails struct {
	Blocked *PaymentMethodUSBankAccountStatusDetailsBlocked `json:"blocked,omitempty"`
}
type PaymentMethodUSBankAccount struct {
	// Account holder type: individual or company.
	AccountHolderType PaymentMethodUSBankAccountAccountHolderType `json:"account_holder_type"`
	// Account number of the bank account.
	AccountNumber string `json:"account_number,omitempty"`
	// Account type: checkings or savings. Defaults to checking if omitted.
	AccountType PaymentMethodUSBankAccountAccountType `json:"account_type"`
	// The name of the bank.
	BankName string `json:"bank_name"`
	// The ID of the Financial Connections Account used to create the payment method.
	FinancialConnectionsAccount string `json:"financial_connections_account"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two bank accounts are the same.
	Fingerprint string `json:"fingerprint"`
	// Last four digits of the bank account number.
	Last4 string `json:"last4"`
	// Contains information about US bank account networks that can be used.
	Networks *PaymentMethodUSBankAccountNetworks `json:"networks"`
	// Routing number of the bank account.
	RoutingNumber string `json:"routing_number"`
	// Contains information about the future reusability of this PaymentMethod.
	StatusDetails *PaymentMethodUSBankAccountStatusDetails `json:"status_details"`
}
type PaymentMethodVipps struct{}
type PaymentMethodWeChatPay struct{}
type PaymentMethodZip struct{}

// PaymentMethod objects represent your customer's payment instruments.
// You can use them with [PaymentIntents](https://docs.stripe.com/payments/payment-intents) to collect payments or save them to
// Customer objects to store instrument details for future payments.
//
// Related guides: [Payment Methods](https://docs.stripe.com/payments/payment-methods) and [More Payment Scenarios](https://docs.stripe.com/payments/more-payment-scenarios).
type PaymentMethod struct {
	APIResource
	ACSSDebit        *PaymentMethodACSSDebit        `json:"acss_debit,omitempty"`
	AeonPay          *PaymentMethodAeonPay          `json:"aeon_pay,omitempty"`
	Affirm           *PaymentMethodAffirm           `json:"affirm,omitempty"`
	AfterpayClearpay *PaymentMethodAfterpayClearpay `json:"afterpay_clearpay,omitempty"`
	Alipay           *PaymentMethodAlipay           `json:"alipay,omitempty"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to “unspecified”.
	AllowRedisplay PaymentMethodAllowRedisplay  `json:"allow_redisplay,omitempty"`
	Alma           *PaymentMethodAlma           `json:"alma,omitempty"`
	AmazonPay      *PaymentMethodAmazonPay      `json:"amazon_pay,omitempty"`
	AUBECSDebit    *PaymentMethodAUBECSDebit    `json:"au_becs_debit,omitempty"`
	AuPay          *PaymentMethodAuPay          `json:"au_pay,omitempty"`
	BACSDebit      *PaymentMethodBACSDebit      `json:"bacs_debit,omitempty"`
	Bancontact     *PaymentMethodBancontact     `json:"bancontact,omitempty"`
	Billie         *PaymentMethodBillie         `json:"billie,omitempty"`
	BillingDetails *PaymentMethodBillingDetails `json:"billing_details"`
	Bizum          *PaymentMethodBizum          `json:"bizum,omitempty"`
	BLIK           *PaymentMethodBLIK           `json:"blik,omitempty"`
	Boleto         *PaymentMethodBoleto         `json:"boleto,omitempty"`
	Card           *PaymentMethodCard           `json:"card,omitempty"`
	CardPresent    *PaymentMethodCardPresent    `json:"card_present,omitempty"`
	Carecredit     *PaymentMethodCarecredit     `json:"carecredit,omitempty"`
	CashApp        *PaymentMethodCashApp        `json:"cashapp,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64                `json:"created"`
	Crypto  *PaymentMethodCrypto `json:"crypto,omitempty"`
	Custom  *PaymentMethodCustom `json:"custom,omitempty"`
	// The ID of the Customer to which this PaymentMethod is saved. This will not be set when the PaymentMethod has not been saved to a Customer.
	Customer        *Customer                     `json:"customer"`
	CustomerAccount string                        `json:"customer_account"`
	CustomerBalance *PaymentMethodCustomerBalance `json:"customer_balance,omitempty"`
	Dbarai          *PaymentMethodDbarai          `json:"dbarai,omitempty"`
	EPS             *PaymentMethodEPS             `json:"eps,omitempty"`
	FPX             *PaymentMethodFPX             `json:"fpx,omitempty"`
	Getflex         *PaymentMethodGetflex         `json:"getflex,omitempty"`
	GiftCard        *PaymentMethodGiftCard        `json:"gift_card,omitempty"`
	Giropay         *PaymentMethodGiropay         `json:"giropay,omitempty"`
	Gopay           *PaymentMethodGopay           `json:"gopay,omitempty"`
	Grabpay         *PaymentMethodGrabpay         `json:"grabpay,omitempty"`
	// Unique identifier for the object.
	ID             string                       `json:"id"`
	IDBankTransfer *PaymentMethodIDBankTransfer `json:"id_bank_transfer,omitempty"`
	IDEAL          *PaymentMethodIDEAL          `json:"ideal,omitempty"`
	InteracPresent *PaymentMethodInteracPresent `json:"interac_present,omitempty"`
	KakaoPay       *PaymentMethodKakaoPay       `json:"kakao_pay,omitempty"`
	Klarna         *PaymentMethodKlarna         `json:"klarna,omitempty"`
	Konbini        *PaymentMethodKonbini        `json:"konbini,omitempty"`
	KrCard         *PaymentMethodKrCard         `json:"kr_card,omitempty"`
	// The Mandate object of the most recently created Mandate associated with this payment method
	LatestActiveMandate *Mandate           `json:"latest_active_mandate,omitempty"`
	Link                *PaymentMethodLink `json:"link,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool                 `json:"livemode"`
	MbWay    *PaymentMethodMbWay  `json:"mb_way,omitempty"`
	Merpay   *PaymentMethodMerpay `json:"merpay,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata      map[string]string           `json:"metadata"`
	Mobilepay     *PaymentMethodMobilepay     `json:"mobilepay,omitempty"`
	Multibanco    *PaymentMethodMultibanco    `json:"multibanco,omitempty"`
	NaverPay      *PaymentMethodNaverPay      `json:"naver_pay,omitempty"`
	NzBankAccount *PaymentMethodNzBankAccount `json:"nz_bank_account,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object    string                  `json:"object"`
	OXXO      *PaymentMethodOXXO      `json:"oxxo,omitempty"`
	P24       *PaymentMethodP24       `json:"p24,omitempty"`
	PayByBank *PaymentMethodPayByBank `json:"pay_by_bank,omitempty"`
	Payco     *PaymentMethodPayco     `json:"payco,omitempty"`
	PayNow    *PaymentMethodPayNow    `json:"paynow,omitempty"`
	Paypal    *PaymentMethodPaypal    `json:"paypal,omitempty"`
	Paypay    *PaymentMethodPaypay    `json:"paypay,omitempty"`
	Payto     *PaymentMethodPayto     `json:"payto,omitempty"`
	Pix       *PaymentMethodPix       `json:"pix,omitempty"`
	PromptPay *PaymentMethodPromptPay `json:"promptpay,omitempty"`
	Qris      *PaymentMethodQris      `json:"qris,omitempty"`
	// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
	RadarOptions *PaymentMethodRadarOptions `json:"radar_options,omitempty"`
	RakutenPay   *PaymentMethodRakutenPay   `json:"rakuten_pay,omitempty"`
	Rechnung     *PaymentMethodRechnung     `json:"rechnung,omitempty"`
	// Redaction status of this PaymentMethod. If the PaymentMethod is not redacted, this field will be null.
	Redaction  *PaymentMethodRedaction  `json:"redaction,omitempty"`
	RevolutPay *PaymentMethodRevolutPay `json:"revolut_pay,omitempty"`
	SamsungPay *PaymentMethodSamsungPay `json:"samsung_pay,omitempty"`
	Satispay   *PaymentMethodSatispay   `json:"satispay,omitempty"`
	Scalapay   *PaymentMethodScalapay   `json:"scalapay,omitempty"`
	SEPADebit  *PaymentMethodSEPADebit  `json:"sepa_debit,omitempty"`
	Sequra     *PaymentMethodSequra     `json:"sequra,omitempty"`
	Sezzle     *PaymentMethodSezzle     `json:"sezzle,omitempty"`
	// ID of the shared payment granted token used in the creation of this PaymentMethod.
	SharedPaymentGrantedToken string                      `json:"shared_payment_granted_token,omitempty"`
	Shopeepay                 *PaymentMethodShopeepay     `json:"shopeepay,omitempty"`
	Sofort                    *PaymentMethodSofort        `json:"sofort,omitempty"`
	StripeBalance             *PaymentMethodStripeBalance `json:"stripe_balance,omitempty"`
	Sunbit                    *PaymentMethodSunbit        `json:"sunbit,omitempty"`
	Swish                     *PaymentMethodSwish         `json:"swish,omitempty"`
	Tamara                    *PaymentMethodTamara        `json:"tamara,omitempty"`
	TossPay                   *PaymentMethodTossPay       `json:"toss_pay,omitempty"`
	TWINT                     *PaymentMethodTWINT         `json:"twint,omitempty"`
	// The type of the PaymentMethod. An additional hash is included on the PaymentMethod with a name matching this value. It contains additional information specific to the PaymentMethod type.
	Type          PaymentMethodType           `json:"type"`
	Upi           *PaymentMethodUpi           `json:"upi,omitempty"`
	USBankAccount *PaymentMethodUSBankAccount `json:"us_bank_account,omitempty"`
	Vipps         *PaymentMethodVipps         `json:"vipps,omitempty"`
	WeChatPay     *PaymentMethodWeChatPay     `json:"wechat_pay,omitempty"`
	Zip           *PaymentMethodZip           `json:"zip,omitempty"`
}

// PaymentMethodList is a list of PaymentMethods as retrieved from a list endpoint.
type PaymentMethodList struct {
	APIResource
	ListMeta
	Data []*PaymentMethod `json:"data"`
}

// UnmarshalJSON handles deserialization of a PaymentMethod.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (p *PaymentMethod) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		p.ID = id
		return nil
	}

	type paymentMethod PaymentMethod
	var v paymentMethod
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*p = PaymentMethod(v)
	return nil
}
