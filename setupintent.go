//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// The list of payment method types to allow for this SetupIntent. Stripe will only use methods in this list when determining the payment methods to offer.
type SetupIntentAllowedPaymentMethodType string

// List of values that SetupIntentAllowedPaymentMethodType can take
const (
	SetupIntentAllowedPaymentMethodTypeACSSDebit            SetupIntentAllowedPaymentMethodType = "acss_debit"
	SetupIntentAllowedPaymentMethodTypeAeonPay              SetupIntentAllowedPaymentMethodType = "aeon_pay"
	SetupIntentAllowedPaymentMethodTypeAffirm               SetupIntentAllowedPaymentMethodType = "affirm"
	SetupIntentAllowedPaymentMethodTypeAfterpayClearpay     SetupIntentAllowedPaymentMethodType = "afterpay_clearpay"
	SetupIntentAllowedPaymentMethodTypeAlipay               SetupIntentAllowedPaymentMethodType = "alipay"
	SetupIntentAllowedPaymentMethodTypeAlma                 SetupIntentAllowedPaymentMethodType = "alma"
	SetupIntentAllowedPaymentMethodTypeAmazonPay            SetupIntentAllowedPaymentMethodType = "amazon_pay"
	SetupIntentAllowedPaymentMethodTypeAUBECSDebit          SetupIntentAllowedPaymentMethodType = "au_becs_debit"
	SetupIntentAllowedPaymentMethodTypeAuPay                SetupIntentAllowedPaymentMethodType = "au_pay"
	SetupIntentAllowedPaymentMethodTypeBACSDebit            SetupIntentAllowedPaymentMethodType = "bacs_debit"
	SetupIntentAllowedPaymentMethodTypeBancontact           SetupIntentAllowedPaymentMethodType = "bancontact"
	SetupIntentAllowedPaymentMethodTypeBillie               SetupIntentAllowedPaymentMethodType = "billie"
	SetupIntentAllowedPaymentMethodTypeBizum                SetupIntentAllowedPaymentMethodType = "bizum"
	SetupIntentAllowedPaymentMethodTypeBLIK                 SetupIntentAllowedPaymentMethodType = "blik"
	SetupIntentAllowedPaymentMethodTypeBokuPromptPay        SetupIntentAllowedPaymentMethodType = "boku_promptpay"
	SetupIntentAllowedPaymentMethodTypeBoleto               SetupIntentAllowedPaymentMethodType = "boleto"
	SetupIntentAllowedPaymentMethodTypeCapchasePay          SetupIntentAllowedPaymentMethodType = "capchase_pay"
	SetupIntentAllowedPaymentMethodTypeCard                 SetupIntentAllowedPaymentMethodType = "card"
	SetupIntentAllowedPaymentMethodTypeCardPresent          SetupIntentAllowedPaymentMethodType = "card_present"
	SetupIntentAllowedPaymentMethodTypeCarecredit           SetupIntentAllowedPaymentMethodType = "carecredit"
	SetupIntentAllowedPaymentMethodTypeCashApp              SetupIntentAllowedPaymentMethodType = "cashapp"
	SetupIntentAllowedPaymentMethodTypeCheckScan            SetupIntentAllowedPaymentMethodType = "check_scan"
	SetupIntentAllowedPaymentMethodTypeClickToPay           SetupIntentAllowedPaymentMethodType = "click_to_pay"
	SetupIntentAllowedPaymentMethodTypeCrypto               SetupIntentAllowedPaymentMethodType = "crypto"
	SetupIntentAllowedPaymentMethodTypeCustomerBalance      SetupIntentAllowedPaymentMethodType = "customer_balance"
	SetupIntentAllowedPaymentMethodTypeDbarai               SetupIntentAllowedPaymentMethodType = "dbarai"
	SetupIntentAllowedPaymentMethodTypeDemoPay              SetupIntentAllowedPaymentMethodType = "demo_pay"
	SetupIntentAllowedPaymentMethodTypeDuitnow              SetupIntentAllowedPaymentMethodType = "duitnow"
	SetupIntentAllowedPaymentMethodTypeDummyAuthPush        SetupIntentAllowedPaymentMethodType = "dummy_auth_push"
	SetupIntentAllowedPaymentMethodTypeDummyPassthroughCard SetupIntentAllowedPaymentMethodType = "dummy_passthrough_card"
	SetupIntentAllowedPaymentMethodTypeEdenred              SetupIntentAllowedPaymentMethodType = "edenred"
	SetupIntentAllowedPaymentMethodTypeEPS                  SetupIntentAllowedPaymentMethodType = "eps"
	SetupIntentAllowedPaymentMethodTypeFPX                  SetupIntentAllowedPaymentMethodType = "fpx"
	SetupIntentAllowedPaymentMethodTypeGcash                SetupIntentAllowedPaymentMethodType = "gcash"
	SetupIntentAllowedPaymentMethodTypeGetbalance           SetupIntentAllowedPaymentMethodType = "getbalance"
	SetupIntentAllowedPaymentMethodTypeGetflex              SetupIntentAllowedPaymentMethodType = "getflex"
	SetupIntentAllowedPaymentMethodTypeGiftCard             SetupIntentAllowedPaymentMethodType = "gift_card"
	SetupIntentAllowedPaymentMethodTypeGiropay              SetupIntentAllowedPaymentMethodType = "giropay"
	SetupIntentAllowedPaymentMethodTypeGopay                SetupIntentAllowedPaymentMethodType = "gopay"
	SetupIntentAllowedPaymentMethodTypeGrabpay              SetupIntentAllowedPaymentMethodType = "grabpay"
	SetupIntentAllowedPaymentMethodTypeIDBankTransfer       SetupIntentAllowedPaymentMethodType = "id_bank_transfer"
	SetupIntentAllowedPaymentMethodTypeIDEAL                SetupIntentAllowedPaymentMethodType = "ideal"
	SetupIntentAllowedPaymentMethodTypeInteracPresent       SetupIntentAllowedPaymentMethodType = "interac_present"
	SetupIntentAllowedPaymentMethodTypeKakaoPay             SetupIntentAllowedPaymentMethodType = "kakao_pay"
	SetupIntentAllowedPaymentMethodTypeKlarna               SetupIntentAllowedPaymentMethodType = "klarna"
	SetupIntentAllowedPaymentMethodTypeKnet                 SetupIntentAllowedPaymentMethodType = "knet"
	SetupIntentAllowedPaymentMethodTypeKonbini              SetupIntentAllowedPaymentMethodType = "konbini"
	SetupIntentAllowedPaymentMethodTypeKrCard               SetupIntentAllowedPaymentMethodType = "kr_card"
	SetupIntentAllowedPaymentMethodTypeKrMarket             SetupIntentAllowedPaymentMethodType = "kr_market"
	SetupIntentAllowedPaymentMethodTypeKriya                SetupIntentAllowedPaymentMethodType = "kriya"
	SetupIntentAllowedPaymentMethodTypeLink                 SetupIntentAllowedPaymentMethodType = "link"
	SetupIntentAllowedPaymentMethodTypeMbWay                SetupIntentAllowedPaymentMethodType = "mb_way"
	SetupIntentAllowedPaymentMethodTypeMerpay               SetupIntentAllowedPaymentMethodType = "merpay"
	SetupIntentAllowedPaymentMethodTypeMobilepay            SetupIntentAllowedPaymentMethodType = "mobilepay"
	SetupIntentAllowedPaymentMethodTypeMomo                 SetupIntentAllowedPaymentMethodType = "momo"
	SetupIntentAllowedPaymentMethodTypeMondu                SetupIntentAllowedPaymentMethodType = "mondu"
	SetupIntentAllowedPaymentMethodTypeMultibanco           SetupIntentAllowedPaymentMethodType = "multibanco"
	SetupIntentAllowedPaymentMethodTypeNaverPay             SetupIntentAllowedPaymentMethodType = "naver_pay"
	SetupIntentAllowedPaymentMethodTypeNetbanking           SetupIntentAllowedPaymentMethodType = "netbanking"
	SetupIntentAllowedPaymentMethodTypeNgBank               SetupIntentAllowedPaymentMethodType = "ng_bank"
	SetupIntentAllowedPaymentMethodTypeNgBankTransfer       SetupIntentAllowedPaymentMethodType = "ng_bank_transfer"
	SetupIntentAllowedPaymentMethodTypeNgCard               SetupIntentAllowedPaymentMethodType = "ng_card"
	SetupIntentAllowedPaymentMethodTypeNgMarket             SetupIntentAllowedPaymentMethodType = "ng_market"
	SetupIntentAllowedPaymentMethodTypeNgUssd               SetupIntentAllowedPaymentMethodType = "ng_ussd"
	SetupIntentAllowedPaymentMethodTypeNgWallet             SetupIntentAllowedPaymentMethodType = "ng_wallet"
	SetupIntentAllowedPaymentMethodTypeNzBankAccount        SetupIntentAllowedPaymentMethodType = "nz_bank_account"
	SetupIntentAllowedPaymentMethodTypeOctopus              SetupIntentAllowedPaymentMethodType = "octopus"
	SetupIntentAllowedPaymentMethodTypeOXXO                 SetupIntentAllowedPaymentMethodType = "oxxo"
	SetupIntentAllowedPaymentMethodTypeP24                  SetupIntentAllowedPaymentMethodType = "p24"
	SetupIntentAllowedPaymentMethodTypePaperCheck           SetupIntentAllowedPaymentMethodType = "paper_check"
	SetupIntentAllowedPaymentMethodTypePayByBank            SetupIntentAllowedPaymentMethodType = "pay_by_bank"
	SetupIntentAllowedPaymentMethodTypePayco                SetupIntentAllowedPaymentMethodType = "payco"
	SetupIntentAllowedPaymentMethodTypePayNow               SetupIntentAllowedPaymentMethodType = "paynow"
	SetupIntentAllowedPaymentMethodTypePaypal               SetupIntentAllowedPaymentMethodType = "paypal"
	SetupIntentAllowedPaymentMethodTypePaypay               SetupIntentAllowedPaymentMethodType = "paypay"
	SetupIntentAllowedPaymentMethodTypePayto                SetupIntentAllowedPaymentMethodType = "payto"
	SetupIntentAllowedPaymentMethodTypePix                  SetupIntentAllowedPaymentMethodType = "pix"
	SetupIntentAllowedPaymentMethodTypePromptPay            SetupIntentAllowedPaymentMethodType = "promptpay"
	SetupIntentAllowedPaymentMethodTypeQris                 SetupIntentAllowedPaymentMethodType = "qris"
	SetupIntentAllowedPaymentMethodTypeRakutenPay           SetupIntentAllowedPaymentMethodType = "rakuten_pay"
	SetupIntentAllowedPaymentMethodTypeRechnung             SetupIntentAllowedPaymentMethodType = "rechnung"
	SetupIntentAllowedPaymentMethodTypeRevolutPay           SetupIntentAllowedPaymentMethodType = "revolut_pay"
	SetupIntentAllowedPaymentMethodTypeSamsungPay           SetupIntentAllowedPaymentMethodType = "samsung_pay"
	SetupIntentAllowedPaymentMethodTypeSatispay             SetupIntentAllowedPaymentMethodType = "satispay"
	SetupIntentAllowedPaymentMethodTypeScalapay             SetupIntentAllowedPaymentMethodType = "scalapay"
	SetupIntentAllowedPaymentMethodTypeSEPADebit            SetupIntentAllowedPaymentMethodType = "sepa_debit"
	SetupIntentAllowedPaymentMethodTypeSequra               SetupIntentAllowedPaymentMethodType = "sequra"
	SetupIntentAllowedPaymentMethodTypeSezzle               SetupIntentAllowedPaymentMethodType = "sezzle"
	SetupIntentAllowedPaymentMethodTypeShopPay              SetupIntentAllowedPaymentMethodType = "shop_pay"
	SetupIntentAllowedPaymentMethodTypeShopeepay            SetupIntentAllowedPaymentMethodType = "shopeepay"
	SetupIntentAllowedPaymentMethodTypeSofort               SetupIntentAllowedPaymentMethodType = "sofort"
	SetupIntentAllowedPaymentMethodTypeSouthKoreaMarket     SetupIntentAllowedPaymentMethodType = "south_korea_market"
	SetupIntentAllowedPaymentMethodTypeStripeBalance        SetupIntentAllowedPaymentMethodType = "stripe_balance"
	SetupIntentAllowedPaymentMethodTypeSunbit               SetupIntentAllowedPaymentMethodType = "sunbit"
	SetupIntentAllowedPaymentMethodTypeSwish                SetupIntentAllowedPaymentMethodType = "swish"
	SetupIntentAllowedPaymentMethodTypeTamara               SetupIntentAllowedPaymentMethodType = "tamara"
	SetupIntentAllowedPaymentMethodTypeTestPay              SetupIntentAllowedPaymentMethodType = "test_pay"
	SetupIntentAllowedPaymentMethodTypeTossPay              SetupIntentAllowedPaymentMethodType = "toss_pay"
	SetupIntentAllowedPaymentMethodTypeTouchNGo             SetupIntentAllowedPaymentMethodType = "touch_n_go"
	SetupIntentAllowedPaymentMethodTypeTruemoney            SetupIntentAllowedPaymentMethodType = "truemoney"
	SetupIntentAllowedPaymentMethodTypeTWINT                SetupIntentAllowedPaymentMethodType = "twint"
	SetupIntentAllowedPaymentMethodTypeUpi                  SetupIntentAllowedPaymentMethodType = "upi"
	SetupIntentAllowedPaymentMethodTypeUSBankAccount        SetupIntentAllowedPaymentMethodType = "us_bank_account"
	SetupIntentAllowedPaymentMethodTypeUSCashVoucher        SetupIntentAllowedPaymentMethodType = "us_cash_voucher"
	SetupIntentAllowedPaymentMethodTypeVipps                SetupIntentAllowedPaymentMethodType = "vipps"
	SetupIntentAllowedPaymentMethodTypeWeChatPay            SetupIntentAllowedPaymentMethodType = "wechat_pay"
	SetupIntentAllowedPaymentMethodTypeWero                 SetupIntentAllowedPaymentMethodType = "wero"
	SetupIntentAllowedPaymentMethodTypeZip                  SetupIntentAllowedPaymentMethodType = "zip"
)

// Controls whether this SetupIntent will accept redirect-based payment methods.
//
// Redirect-based payment methods may require your customer to be redirected to a payment method's app or site for authentication or additional steps. To [confirm](https://docs.stripe.com/api/setup_intents/confirm) this SetupIntent, you may be required to provide a `return_url` to redirect customers back to your site after they authenticate or complete the setup.
type SetupIntentAutomaticPaymentMethodsAllowRedirects string

// List of values that SetupIntentAutomaticPaymentMethodsAllowRedirects can take
const (
	SetupIntentAutomaticPaymentMethodsAllowRedirectsAlways SetupIntentAutomaticPaymentMethodsAllowRedirects = "always"
	SetupIntentAutomaticPaymentMethodsAllowRedirectsNever  SetupIntentAutomaticPaymentMethodsAllowRedirects = "never"
)

// Reason for cancellation of this SetupIntent, one of `abandoned`, `requested_by_customer`, or `duplicate`.
type SetupIntentCancellationReason string

// List of values that SetupIntentCancellationReason can take
const (
	SetupIntentCancellationReasonAbandoned           SetupIntentCancellationReason = "abandoned"
	SetupIntentCancellationReasonDuplicate           SetupIntentCancellationReason = "duplicate"
	SetupIntentCancellationReasonRequestedByCustomer SetupIntentCancellationReason = "requested_by_customer"
)

// Payment method types that are excluded from this SetupIntent.
type SetupIntentExcludedPaymentMethodType string

// List of values that SetupIntentExcludedPaymentMethodType can take
const (
	SetupIntentExcludedPaymentMethodTypeACSSDebit        SetupIntentExcludedPaymentMethodType = "acss_debit"
	SetupIntentExcludedPaymentMethodTypeAeonPay          SetupIntentExcludedPaymentMethodType = "aeon_pay"
	SetupIntentExcludedPaymentMethodTypeAffirm           SetupIntentExcludedPaymentMethodType = "affirm"
	SetupIntentExcludedPaymentMethodTypeAfterpayClearpay SetupIntentExcludedPaymentMethodType = "afterpay_clearpay"
	SetupIntentExcludedPaymentMethodTypeAlipay           SetupIntentExcludedPaymentMethodType = "alipay"
	SetupIntentExcludedPaymentMethodTypeAlma             SetupIntentExcludedPaymentMethodType = "alma"
	SetupIntentExcludedPaymentMethodTypeAmazonPay        SetupIntentExcludedPaymentMethodType = "amazon_pay"
	SetupIntentExcludedPaymentMethodTypeAUBECSDebit      SetupIntentExcludedPaymentMethodType = "au_becs_debit"
	SetupIntentExcludedPaymentMethodTypeAuPay            SetupIntentExcludedPaymentMethodType = "au_pay"
	SetupIntentExcludedPaymentMethodTypeBACSDebit        SetupIntentExcludedPaymentMethodType = "bacs_debit"
	SetupIntentExcludedPaymentMethodTypeBancontact       SetupIntentExcludedPaymentMethodType = "bancontact"
	SetupIntentExcludedPaymentMethodTypeBillie           SetupIntentExcludedPaymentMethodType = "billie"
	SetupIntentExcludedPaymentMethodTypeBizum            SetupIntentExcludedPaymentMethodType = "bizum"
	SetupIntentExcludedPaymentMethodTypeBLIK             SetupIntentExcludedPaymentMethodType = "blik"
	SetupIntentExcludedPaymentMethodTypeBoleto           SetupIntentExcludedPaymentMethodType = "boleto"
	SetupIntentExcludedPaymentMethodTypeCard             SetupIntentExcludedPaymentMethodType = "card"
	SetupIntentExcludedPaymentMethodTypeCarecredit       SetupIntentExcludedPaymentMethodType = "carecredit"
	SetupIntentExcludedPaymentMethodTypeCashApp          SetupIntentExcludedPaymentMethodType = "cashapp"
	SetupIntentExcludedPaymentMethodTypeCrypto           SetupIntentExcludedPaymentMethodType = "crypto"
	SetupIntentExcludedPaymentMethodTypeCustomerBalance  SetupIntentExcludedPaymentMethodType = "customer_balance"
	SetupIntentExcludedPaymentMethodTypeDbarai           SetupIntentExcludedPaymentMethodType = "dbarai"
	SetupIntentExcludedPaymentMethodTypeEPS              SetupIntentExcludedPaymentMethodType = "eps"
	SetupIntentExcludedPaymentMethodTypeFPX              SetupIntentExcludedPaymentMethodType = "fpx"
	SetupIntentExcludedPaymentMethodTypeGetflex          SetupIntentExcludedPaymentMethodType = "getflex"
	SetupIntentExcludedPaymentMethodTypeGiftCard         SetupIntentExcludedPaymentMethodType = "gift_card"
	SetupIntentExcludedPaymentMethodTypeGiropay          SetupIntentExcludedPaymentMethodType = "giropay"
	SetupIntentExcludedPaymentMethodTypeGopay            SetupIntentExcludedPaymentMethodType = "gopay"
	SetupIntentExcludedPaymentMethodTypeGrabpay          SetupIntentExcludedPaymentMethodType = "grabpay"
	SetupIntentExcludedPaymentMethodTypeIDBankTransfer   SetupIntentExcludedPaymentMethodType = "id_bank_transfer"
	SetupIntentExcludedPaymentMethodTypeIDEAL            SetupIntentExcludedPaymentMethodType = "ideal"
	SetupIntentExcludedPaymentMethodTypeKakaoPay         SetupIntentExcludedPaymentMethodType = "kakao_pay"
	SetupIntentExcludedPaymentMethodTypeKlarna           SetupIntentExcludedPaymentMethodType = "klarna"
	SetupIntentExcludedPaymentMethodTypeKonbini          SetupIntentExcludedPaymentMethodType = "konbini"
	SetupIntentExcludedPaymentMethodTypeKrCard           SetupIntentExcludedPaymentMethodType = "kr_card"
	SetupIntentExcludedPaymentMethodTypeMbWay            SetupIntentExcludedPaymentMethodType = "mb_way"
	SetupIntentExcludedPaymentMethodTypeMerpay           SetupIntentExcludedPaymentMethodType = "merpay"
	SetupIntentExcludedPaymentMethodTypeMobilepay        SetupIntentExcludedPaymentMethodType = "mobilepay"
	SetupIntentExcludedPaymentMethodTypeMultibanco       SetupIntentExcludedPaymentMethodType = "multibanco"
	SetupIntentExcludedPaymentMethodTypeNaverPay         SetupIntentExcludedPaymentMethodType = "naver_pay"
	SetupIntentExcludedPaymentMethodTypeNzBankAccount    SetupIntentExcludedPaymentMethodType = "nz_bank_account"
	SetupIntentExcludedPaymentMethodTypeOXXO             SetupIntentExcludedPaymentMethodType = "oxxo"
	SetupIntentExcludedPaymentMethodTypeP24              SetupIntentExcludedPaymentMethodType = "p24"
	SetupIntentExcludedPaymentMethodTypePayByBank        SetupIntentExcludedPaymentMethodType = "pay_by_bank"
	SetupIntentExcludedPaymentMethodTypePayco            SetupIntentExcludedPaymentMethodType = "payco"
	SetupIntentExcludedPaymentMethodTypePayNow           SetupIntentExcludedPaymentMethodType = "paynow"
	SetupIntentExcludedPaymentMethodTypePaypal           SetupIntentExcludedPaymentMethodType = "paypal"
	SetupIntentExcludedPaymentMethodTypePaypay           SetupIntentExcludedPaymentMethodType = "paypay"
	SetupIntentExcludedPaymentMethodTypePayto            SetupIntentExcludedPaymentMethodType = "payto"
	SetupIntentExcludedPaymentMethodTypePix              SetupIntentExcludedPaymentMethodType = "pix"
	SetupIntentExcludedPaymentMethodTypePromptPay        SetupIntentExcludedPaymentMethodType = "promptpay"
	SetupIntentExcludedPaymentMethodTypeQris             SetupIntentExcludedPaymentMethodType = "qris"
	SetupIntentExcludedPaymentMethodTypeRakutenPay       SetupIntentExcludedPaymentMethodType = "rakuten_pay"
	SetupIntentExcludedPaymentMethodTypeRechnung         SetupIntentExcludedPaymentMethodType = "rechnung"
	SetupIntentExcludedPaymentMethodTypeRevolutPay       SetupIntentExcludedPaymentMethodType = "revolut_pay"
	SetupIntentExcludedPaymentMethodTypeSamsungPay       SetupIntentExcludedPaymentMethodType = "samsung_pay"
	SetupIntentExcludedPaymentMethodTypeSatispay         SetupIntentExcludedPaymentMethodType = "satispay"
	SetupIntentExcludedPaymentMethodTypeScalapay         SetupIntentExcludedPaymentMethodType = "scalapay"
	SetupIntentExcludedPaymentMethodTypeSEPADebit        SetupIntentExcludedPaymentMethodType = "sepa_debit"
	SetupIntentExcludedPaymentMethodTypeSequra           SetupIntentExcludedPaymentMethodType = "sequra"
	SetupIntentExcludedPaymentMethodTypeSezzle           SetupIntentExcludedPaymentMethodType = "sezzle"
	SetupIntentExcludedPaymentMethodTypeShopeepay        SetupIntentExcludedPaymentMethodType = "shopeepay"
	SetupIntentExcludedPaymentMethodTypeSofort           SetupIntentExcludedPaymentMethodType = "sofort"
	SetupIntentExcludedPaymentMethodTypeStripeBalance    SetupIntentExcludedPaymentMethodType = "stripe_balance"
	SetupIntentExcludedPaymentMethodTypeSunbit           SetupIntentExcludedPaymentMethodType = "sunbit"
	SetupIntentExcludedPaymentMethodTypeSwish            SetupIntentExcludedPaymentMethodType = "swish"
	SetupIntentExcludedPaymentMethodTypeTamara           SetupIntentExcludedPaymentMethodType = "tamara"
	SetupIntentExcludedPaymentMethodTypeTossPay          SetupIntentExcludedPaymentMethodType = "toss_pay"
	SetupIntentExcludedPaymentMethodTypeTWINT            SetupIntentExcludedPaymentMethodType = "twint"
	SetupIntentExcludedPaymentMethodTypeUpi              SetupIntentExcludedPaymentMethodType = "upi"
	SetupIntentExcludedPaymentMethodTypeUSBankAccount    SetupIntentExcludedPaymentMethodType = "us_bank_account"
	SetupIntentExcludedPaymentMethodTypeVipps            SetupIntentExcludedPaymentMethodType = "vipps"
	SetupIntentExcludedPaymentMethodTypeWeChatPay        SetupIntentExcludedPaymentMethodType = "wechat_pay"
	SetupIntentExcludedPaymentMethodTypeZip              SetupIntentExcludedPaymentMethodType = "zip"
)

// Indicates the directions of money movement for which this payment method is intended to be used.
//
// Include `inbound` if you intend to use the payment method as the origin to pull funds from. Include `outbound` if you intend to use the payment method as the destination to send funds to. You can include both if you intend to use the payment method for both purposes.
type SetupIntentFlowDirection string

// List of values that SetupIntentFlowDirection can take
const (
	SetupIntentFlowDirectionInbound  SetupIntentFlowDirection = "inbound"
	SetupIntentFlowDirectionOutbound SetupIntentFlowDirection = "outbound"
)

// Type of the next action to perform. Refer to the other child attributes under `next_action` for available values. Examples include: `redirect_to_url`, `use_stripe_sdk`, `alipay_handle_redirect`, `oxxo_display_details`, or `verify_with_microdeposits`.
type SetupIntentNextActionType string

// List of values that SetupIntentNextActionType can take
const (
	SetupIntentNextActionTypeRedirectToURL                    SetupIntentNextActionType = "redirect_to_url"
	SetupIntentNextActionTypeUseStripeSDK                     SetupIntentNextActionType = "use_stripe_sdk"
	SetupIntentNextActionTypeAlipayHandleRedirect             SetupIntentNextActionType = "alipay_handle_redirect"
	SetupIntentNextActionTypeOXXODisplayDetails               SetupIntentNextActionType = "oxxo_display_details"
	SetupIntentNextActionTypeVerifyWithMicrodeposits          SetupIntentNextActionType = "verify_with_microdeposits"
	SetupIntentNextActionTypeUpiHandleRedirectOrDisplayQRCode SetupIntentNextActionType = "upi_handle_redirect_or_display_qr_code"
)

// The type of the microdeposit sent to the customer. Used to distinguish between different verification methods.
type SetupIntentNextActionVerifyWithMicrodepositsMicrodepositType string

// List of values that SetupIntentNextActionVerifyWithMicrodepositsMicrodepositType can take
const (
	SetupIntentNextActionVerifyWithMicrodepositsMicrodepositTypeAmounts        SetupIntentNextActionVerifyWithMicrodepositsMicrodepositType = "amounts"
	SetupIntentNextActionVerifyWithMicrodepositsMicrodepositTypeDescriptorCode SetupIntentNextActionVerifyWithMicrodepositsMicrodepositType = "descriptor_code"
)

// Currency supported by the bank account
type SetupIntentPaymentMethodOptionsACSSDebitCurrency string

// List of values that SetupIntentPaymentMethodOptionsACSSDebitCurrency can take
const (
	SetupIntentPaymentMethodOptionsACSSDebitCurrencyCAD SetupIntentPaymentMethodOptionsACSSDebitCurrency = "cad"
	SetupIntentPaymentMethodOptionsACSSDebitCurrencyUSD SetupIntentPaymentMethodOptionsACSSDebitCurrency = "usd"
)

// List of Stripe products where this mandate can be selected automatically.
type SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor string

// List of values that SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor can take
const (
	SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsDefaultForInvoice      SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor = "invoice"
	SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsDefaultForSubscription SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor = "subscription"
)

// Payment schedule for the mandate.
type SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule string

// List of values that SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule can take
const (
	SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsPaymentScheduleCombined SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule = "combined"
	SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsPaymentScheduleInterval SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule = "interval"
	SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsPaymentScheduleSporadic SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule = "sporadic"
)

// Transaction type of the mandate.
type SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsTransactionType string

// List of values that SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsTransactionType can take
const (
	SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypeBusiness SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "business"
	SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypePersonal SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "personal"
)

// Bank account verification method. The default value is `automatic`.
type SetupIntentPaymentMethodOptionsACSSDebitVerificationMethod string

// List of values that SetupIntentPaymentMethodOptionsACSSDebitVerificationMethod can take
const (
	SetupIntentPaymentMethodOptionsACSSDebitVerificationMethodAutomatic     SetupIntentPaymentMethodOptionsACSSDebitVerificationMethod = "automatic"
	SetupIntentPaymentMethodOptionsACSSDebitVerificationMethodInstant       SetupIntentPaymentMethodOptionsACSSDebitVerificationMethod = "instant"
	SetupIntentPaymentMethodOptionsACSSDebitVerificationMethodMicrodeposits SetupIntentPaymentMethodOptionsACSSDebitVerificationMethod = "microdeposits"
)

type SetupIntentPaymentMethodOptionsBACSDebitVerificationMethod string

// List of values that SetupIntentPaymentMethodOptionsBACSDebitVerificationMethod can take
const (
	SetupIntentPaymentMethodOptionsBACSDebitVerificationMethodAutomatic             SetupIntentPaymentMethodOptionsBACSDebitVerificationMethod = "automatic"
	SetupIntentPaymentMethodOptionsBACSDebitVerificationMethodInstant               SetupIntentPaymentMethodOptionsBACSDebitVerificationMethod = "instant"
	SetupIntentPaymentMethodOptionsBACSDebitVerificationMethodPayerNameVerification SetupIntentPaymentMethodOptionsBACSDebitVerificationMethod = "payer_name_verification"
)

// Type of the mandate.
type SetupIntentPaymentMethodOptionsBLIKMandateOptionsType string

// List of values that SetupIntentPaymentMethodOptionsBLIKMandateOptionsType can take
const (
	SetupIntentPaymentMethodOptionsBLIKMandateOptionsTypeOffSession SetupIntentPaymentMethodOptionsBLIKMandateOptionsType = "off_session"
)

// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
type SetupIntentPaymentMethodOptionsCardMandateOptionsAmountType string

// List of values that SetupIntentPaymentMethodOptionsCardMandateOptionsAmountType can take
const (
	SetupIntentPaymentMethodOptionsCardMandateOptionsAmountTypeFixed   SetupIntentPaymentMethodOptionsCardMandateOptionsAmountType = "fixed"
	SetupIntentPaymentMethodOptionsCardMandateOptionsAmountTypeMaximum SetupIntentPaymentMethodOptionsCardMandateOptionsAmountType = "maximum"
)

// Specifies payment frequency. One of `day`, `week`, `month`, `year`, or `sporadic`.
type SetupIntentPaymentMethodOptionsCardMandateOptionsInterval string

// List of values that SetupIntentPaymentMethodOptionsCardMandateOptionsInterval can take
const (
	SetupIntentPaymentMethodOptionsCardMandateOptionsIntervalDay      SetupIntentPaymentMethodOptionsCardMandateOptionsInterval = "day"
	SetupIntentPaymentMethodOptionsCardMandateOptionsIntervalMonth    SetupIntentPaymentMethodOptionsCardMandateOptionsInterval = "month"
	SetupIntentPaymentMethodOptionsCardMandateOptionsIntervalSporadic SetupIntentPaymentMethodOptionsCardMandateOptionsInterval = "sporadic"
	SetupIntentPaymentMethodOptionsCardMandateOptionsIntervalWeek     SetupIntentPaymentMethodOptionsCardMandateOptionsInterval = "week"
	SetupIntentPaymentMethodOptionsCardMandateOptionsIntervalYear     SetupIntentPaymentMethodOptionsCardMandateOptionsInterval = "year"
)

// Specifies the type of mandates supported. Possible values are `india`.
type SetupIntentPaymentMethodOptionsCardMandateOptionsSupportedType string

// List of values that SetupIntentPaymentMethodOptionsCardMandateOptionsSupportedType can take
const (
	SetupIntentPaymentMethodOptionsCardMandateOptionsSupportedTypeIndia SetupIntentPaymentMethodOptionsCardMandateOptionsSupportedType = "india"
)

// Selected network to process this SetupIntent on. Depends on the available networks of the card attached to the setup intent. Can be only set confirm-time.
type SetupIntentPaymentMethodOptionsCardNetwork string

// List of values that SetupIntentPaymentMethodOptionsCardNetwork can take
const (
	SetupIntentPaymentMethodOptionsCardNetworkAmex            SetupIntentPaymentMethodOptionsCardNetwork = "amex"
	SetupIntentPaymentMethodOptionsCardNetworkCartesBancaires SetupIntentPaymentMethodOptionsCardNetwork = "cartes_bancaires"
	SetupIntentPaymentMethodOptionsCardNetworkDiners          SetupIntentPaymentMethodOptionsCardNetwork = "diners"
	SetupIntentPaymentMethodOptionsCardNetworkDiscover        SetupIntentPaymentMethodOptionsCardNetwork = "discover"
	SetupIntentPaymentMethodOptionsCardNetworkEFTPOSAU        SetupIntentPaymentMethodOptionsCardNetwork = "eftpos_au"
	SetupIntentPaymentMethodOptionsCardNetworkGirocard        SetupIntentPaymentMethodOptionsCardNetwork = "girocard"
	SetupIntentPaymentMethodOptionsCardNetworkInterac         SetupIntentPaymentMethodOptionsCardNetwork = "interac"
	SetupIntentPaymentMethodOptionsCardNetworkJCB             SetupIntentPaymentMethodOptionsCardNetwork = "jcb"
	SetupIntentPaymentMethodOptionsCardNetworkLink            SetupIntentPaymentMethodOptionsCardNetwork = "link"
	SetupIntentPaymentMethodOptionsCardNetworkMastercard      SetupIntentPaymentMethodOptionsCardNetwork = "mastercard"
	SetupIntentPaymentMethodOptionsCardNetworkUnionpay        SetupIntentPaymentMethodOptionsCardNetwork = "unionpay"
	SetupIntentPaymentMethodOptionsCardNetworkUnknown         SetupIntentPaymentMethodOptionsCardNetwork = "unknown"
	SetupIntentPaymentMethodOptionsCardNetworkVisa            SetupIntentPaymentMethodOptionsCardNetwork = "visa"
)

// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. If not provided, this value defaults to `automatic`. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
type SetupIntentPaymentMethodOptionsCardRequestThreeDSecure string

// List of values that SetupIntentPaymentMethodOptionsCardRequestThreeDSecure can take
const (
	SetupIntentPaymentMethodOptionsCardRequestThreeDSecureAny       SetupIntentPaymentMethodOptionsCardRequestThreeDSecure = "any"
	SetupIntentPaymentMethodOptionsCardRequestThreeDSecureAutomatic SetupIntentPaymentMethodOptionsCardRequestThreeDSecure = "automatic"
	SetupIntentPaymentMethodOptionsCardRequestThreeDSecureChallenge SetupIntentPaymentMethodOptionsCardRequestThreeDSecure = "challenge"
)

// Set to indicate the future transaction type usage for the card being set up.
type SetupIntentPaymentMethodOptionsCardSetupCredentialUsage string

// List of values that SetupIntentPaymentMethodOptionsCardSetupCredentialUsage can take
const (
	SetupIntentPaymentMethodOptionsCardSetupCredentialUsageInstallment SetupIntentPaymentMethodOptionsCardSetupCredentialUsage = "installment"
	SetupIntentPaymentMethodOptionsCardSetupCredentialUsageRecurring   SetupIntentPaymentMethodOptionsCardSetupCredentialUsage = "recurring"
	SetupIntentPaymentMethodOptionsCardSetupCredentialUsageUnscheduled SetupIntentPaymentMethodOptionsCardSetupCredentialUsage = "unscheduled"
)

// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
type SetupIntentPaymentMethodOptionsPaytoMandateOptionsAmountType string

// List of values that SetupIntentPaymentMethodOptionsPaytoMandateOptionsAmountType can take
const (
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsAmountTypeFixed   SetupIntentPaymentMethodOptionsPaytoMandateOptionsAmountType = "fixed"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsAmountTypeMaximum SetupIntentPaymentMethodOptionsPaytoMandateOptionsAmountType = "maximum"
)

// The periodicity at which payments will be collected. Defaults to `adhoc`.
type SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule string

// List of values that SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule can take
const (
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleAdhoc       SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "adhoc"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleAnnual      SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "annual"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleDaily       SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "daily"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleFortnightly SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "fortnightly"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleMonthly     SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "monthly"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleQuarterly   SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "quarterly"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleSemiAnnual  SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "semi_annual"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentScheduleWeekly      SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule = "weekly"
)

// The purpose for which payments are made. Has a default value based on your merchant category code.
type SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose string

// List of values that SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose can take
const (
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposeDependantSupport SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "dependant_support"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposeGovernment       SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "government"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposeLoan             SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "loan"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposeMortgage         SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "mortgage"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposeOther            SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "other"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposePension          SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "pension"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposePersonal         SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "personal"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposeRetail           SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "retail"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposeSalary           SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "salary"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposeTax              SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "tax"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurposeUtility          SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose = "utility"
)

// Determines if the amount includes the IOF tax.
type SetupIntentPaymentMethodOptionsPixMandateOptionsAmountIncludesIof string

// List of values that SetupIntentPaymentMethodOptionsPixMandateOptionsAmountIncludesIof can take
const (
	SetupIntentPaymentMethodOptionsPixMandateOptionsAmountIncludesIofAlways SetupIntentPaymentMethodOptionsPixMandateOptionsAmountIncludesIof = "always"
	SetupIntentPaymentMethodOptionsPixMandateOptionsAmountIncludesIofNever  SetupIntentPaymentMethodOptionsPixMandateOptionsAmountIncludesIof = "never"
)

// Type of amount.
type SetupIntentPaymentMethodOptionsPixMandateOptionsAmountType string

// List of values that SetupIntentPaymentMethodOptionsPixMandateOptionsAmountType can take
const (
	SetupIntentPaymentMethodOptionsPixMandateOptionsAmountTypeFixed   SetupIntentPaymentMethodOptionsPixMandateOptionsAmountType = "fixed"
	SetupIntentPaymentMethodOptionsPixMandateOptionsAmountTypeMaximum SetupIntentPaymentMethodOptionsPixMandateOptionsAmountType = "maximum"
)

// Schedule at which the future payments will be charged.
type SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentSchedule string

// List of values that SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentSchedule can take
const (
	SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentScheduleHalfyearly SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "halfyearly"
	SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentScheduleMonthly    SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "monthly"
	SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentScheduleQuarterly  SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "quarterly"
	SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentScheduleWeekly     SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "weekly"
	SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentScheduleYearly     SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentSchedule = "yearly"
)

// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
type SetupIntentPaymentMethodOptionsUpiMandateOptionsAmountType string

// List of values that SetupIntentPaymentMethodOptionsUpiMandateOptionsAmountType can take
const (
	SetupIntentPaymentMethodOptionsUpiMandateOptionsAmountTypeFixed   SetupIntentPaymentMethodOptionsUpiMandateOptionsAmountType = "fixed"
	SetupIntentPaymentMethodOptionsUpiMandateOptionsAmountTypeMaximum SetupIntentPaymentMethodOptionsUpiMandateOptionsAmountType = "maximum"
)

// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory string

// List of values that SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory can take
const (
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategoryChecking SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "checking"
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategorySavings  SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "savings"
)

// Settings for configuring manual entry of account details.
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode string

// List of values that SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode can take
const (
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryModeAutomatic SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode = "automatic"
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryModeCustom    SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode = "custom"
)

// The list of permissions to request. The `payment_method` permission must be included.
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission string

// List of values that SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission can take
const (
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionBalances      SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "balances"
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionOwnership     SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "ownership"
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionPaymentMethod SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "payment_method"
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionTransactions  SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "transactions"
)

// Data features requested to be retrieved upon account creation.
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch string

// List of values that SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch can take
const (
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchBalances         SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "balances"
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchInferredBalances SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "inferred_balances"
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchOwnership        SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "ownership"
	SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchTransactions     SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "transactions"
)

// Mandate collection method
type SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsCollectionMethod string

// List of values that SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsCollectionMethod can take
const (
	SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsCollectionMethodPaper SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsCollectionMethod = "paper"
)

// Bank account verification method. The default value is `automatic`.
type SetupIntentPaymentMethodOptionsUSBankAccountVerificationMethod string

// List of values that SetupIntentPaymentMethodOptionsUSBankAccountVerificationMethod can take
const (
	SetupIntentPaymentMethodOptionsUSBankAccountVerificationMethodAutomatic     SetupIntentPaymentMethodOptionsUSBankAccountVerificationMethod = "automatic"
	SetupIntentPaymentMethodOptionsUSBankAccountVerificationMethodInstant       SetupIntentPaymentMethodOptionsUSBankAccountVerificationMethod = "instant"
	SetupIntentPaymentMethodOptionsUSBankAccountVerificationMethodMicrodeposits SetupIntentPaymentMethodOptionsUSBankAccountVerificationMethod = "microdeposits"
)

// Indicates whether this object and its related objects have been redacted or not.
type SetupIntentRedactionStatus string

// List of values that SetupIntentRedactionStatus can take
const (
	SetupIntentRedactionStatusProcessing SetupIntentRedactionStatus = "processing"
	SetupIntentRedactionStatusRedacted   SetupIntentRedactionStatus = "redacted"
	SetupIntentRedactionStatusValidated  SetupIntentRedactionStatus = "validated"
)

// Whether meal voucher benefit is enabled for this setup intent.
type SetupIntentSetupDetailsBenefitFRMealVoucherEnabled string

// List of values that SetupIntentSetupDetailsBenefitFRMealVoucherEnabled can take
const (
	SetupIntentSetupDetailsBenefitFRMealVoucherEnabledIfPaymentMethodIsEligible SetupIntentSetupDetailsBenefitFRMealVoucherEnabled = "if_payment_method_is_eligible"
	SetupIntentSetupDetailsBenefitFRMealVoucherEnabledNever                     SetupIntentSetupDetailsBenefitFRMealVoucherEnabled = "never"
)

// [Status](https://docs.stripe.com/payments/paymentintents/lifecycle#lifecycle) of this SetupIntent, one of `requires_payment_method`, `requires_confirmation`, `requires_action`, `processing`, `canceled`, or `succeeded`.
type SetupIntentStatus string

// List of values that SetupIntentStatus can take
const (
	SetupIntentStatusCanceled              SetupIntentStatus = "canceled"
	SetupIntentStatusProcessing            SetupIntentStatus = "processing"
	SetupIntentStatusRequiresAction        SetupIntentStatus = "requires_action"
	SetupIntentStatusRequiresConfirmation  SetupIntentStatus = "requires_confirmation"
	SetupIntentStatusRequiresPaymentMethod SetupIntentStatus = "requires_payment_method"
	SetupIntentStatusSucceeded             SetupIntentStatus = "succeeded"
)

// Indicates how the payment method is intended to be used in the future.
//
// Use `on_session` if you intend to only reuse the payment method when the customer is in your checkout flow. Use `off_session` if your customer may or may not be in your checkout flow. If not provided, this value defaults to `off_session`.
type SetupIntentUsage string

// List of values that SetupIntentUsage can take
const (
	SetupIntentUsageOffSession SetupIntentUsage = "off_session"
	SetupIntentUsageOnSession  SetupIntentUsage = "on_session"
)

// Returns a list of SetupIntents.
type SetupIntentListParams struct {
	ListParams `form:"*"`
	// If present, the SetupIntent's payment method will be attached to the in-context Stripe Account.
	//
	// It can only be used for this Stripe Account's own money movement flows like InboundTransfer and OutboundTransfers. It cannot be set to true when setting up a PaymentMethod for a Customer, and defaults to false when attaching a PaymentMethod to a Customer.
	AttachToSelf *bool `form:"attach_to_self" json:"attach_to_self,omitempty"`
	// A filter on the list, based on the object `created` field. The value can be a string with an integer Unix timestamp, or it can be a dictionary with a number of different query options.
	Created *int64 `form:"created" json:"created,omitempty"`
	// A filter on the list, based on the object `created` field. The value can be a string with an integer Unix timestamp, or it can be a dictionary with a number of different query options.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Only return SetupIntents for the customer specified by this customer ID.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Only return SetupIntents for the account representing the customer that this ID specifies.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Only return SetupIntents that associate with the specified payment method.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SetupIntentListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// When you enable this parameter, this SetupIntent accepts payment methods that you enable in the Dashboard and that are compatible with its other parameters.
type SetupIntentAutomaticPaymentMethodsParams struct {
	// Controls whether this SetupIntent will accept redirect-based payment methods.
	//
	// Redirect-based payment methods may require your customer to be redirected to a payment method's app or site for authentication or additional steps. To [confirm](https://docs.stripe.com/api/setup_intents/confirm) this SetupIntent, you may be required to provide a `return_url` to redirect customers back to your site after they authenticate or complete the setup.
	AllowRedirects *string `form:"allow_redirects" json:"allow_redirects,omitempty"`
	// Whether this feature is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// If this is a Mandate accepted offline, this hash contains details about the offline acceptance.
type SetupIntentMandateDataCustomerAcceptanceOfflineParams struct{}

// If this is a Mandate accepted online, this hash contains details about the online acceptance.
type SetupIntentMandateDataCustomerAcceptanceOnlineParams struct {
	// The IP address from which the Mandate was accepted by the customer.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// The user agent of the browser from which the Mandate was accepted by the customer.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// This hash contains details about the customer acceptance of the Mandate.
type SetupIntentMandateDataCustomerAcceptanceParams struct {
	// The time at which the customer accepted the Mandate.
	AcceptedAt *int64 `form:"accepted_at" json:"accepted_at,omitempty"`
	// If this is a Mandate accepted offline, this hash contains details about the offline acceptance.
	Offline *SetupIntentMandateDataCustomerAcceptanceOfflineParams `form:"offline" json:"offline,omitempty"`
	// If this is a Mandate accepted online, this hash contains details about the online acceptance.
	Online *SetupIntentMandateDataCustomerAcceptanceOnlineParams `form:"online" json:"online,omitempty"`
	// The type of customer acceptance information included with the Mandate. One of `online` or `offline`.
	Type MandateCustomerAcceptanceType `form:"type" json:"type"`
}

// This hash contains details about the mandate to create. This parameter can only be used with [`confirm=true`](https://docs.stripe.com/api/setup_intents/create#create_setup_intent-confirm).
type SetupIntentMandateDataParams struct {
	// This hash contains details about the customer acceptance of the Mandate.
	CustomerAcceptance *SetupIntentMandateDataCustomerAcceptanceParams `form:"customer_acceptance" json:"customer_acceptance,omitempty"`
}

// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
type SetupIntentPaymentMethodDataACSSDebitParams struct {
	// Customer's bank account number.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Institution number of the customer's bank.
	InstitutionNumber *string `form:"institution_number" json:"institution_number"`
	// Transit number of the customer's bank.
	TransitNumber *string `form:"transit_number" json:"transit_number"`
}

// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
type SetupIntentPaymentMethodDataAeonPayParams struct{}

// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
type SetupIntentPaymentMethodDataAffirmParams struct{}

// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
type SetupIntentPaymentMethodDataAfterpayClearpayParams struct{}

// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
type SetupIntentPaymentMethodDataAlipayParams struct{}

// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
type SetupIntentPaymentMethodDataAlmaParams struct{}

// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
type SetupIntentPaymentMethodDataAmazonPayParams struct{}

// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
type SetupIntentPaymentMethodDataAUBECSDebitParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number"`
}

// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
type SetupIntentPaymentMethodDataAuPayParams struct{}

// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
type SetupIntentPaymentMethodDataBACSDebitParams struct {
	// Account number of the bank account that the funds will be debited from.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Sort code of the bank account. (e.g., `10-20-30`)
	SortCode *string `form:"sort_code" json:"sort_code,omitempty"`
}

// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
type SetupIntentPaymentMethodDataBancontactParams struct{}

// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
type SetupIntentPaymentMethodDataBillieParams struct{}

// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
type SetupIntentPaymentMethodDataBillingDetailsParams struct {
	// Billing address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Billing phone number (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Taxpayer identification number. Used only for transactions between LATAM buyers and non-LATAM sellers.
	TaxID       *string                                                      `form:"tax_id" json:"tax_id,omitempty"`
	UnsetFields []SetupIntentPaymentMethodDataBillingDetailsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentPaymentMethodDataBillingDetailsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentPaymentMethodDataBillingDetailsParams.
type SetupIntentPaymentMethodDataBillingDetailsParamsUnsetField string

const (
	SetupIntentPaymentMethodDataBillingDetailsParamsUnsetFieldAddress SetupIntentPaymentMethodDataBillingDetailsParamsUnsetField = "address"
	SetupIntentPaymentMethodDataBillingDetailsParamsUnsetFieldEmail   SetupIntentPaymentMethodDataBillingDetailsParamsUnsetField = "email"
	SetupIntentPaymentMethodDataBillingDetailsParamsUnsetFieldName    SetupIntentPaymentMethodDataBillingDetailsParamsUnsetField = "name"
	SetupIntentPaymentMethodDataBillingDetailsParamsUnsetFieldPhone   SetupIntentPaymentMethodDataBillingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentPaymentMethodDataBillingDetailsParams) AddUnsetField(field SetupIntentPaymentMethodDataBillingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
type SetupIntentPaymentMethodDataBizumParams struct{}

// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
type SetupIntentPaymentMethodDataBLIKParams struct{}

// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
type SetupIntentPaymentMethodDataBoletoParams struct {
	// The tax ID of the customer (CPF for individual consumers or CNPJ for businesses consumers)
	TaxID *string `form:"tax_id" json:"tax_id"`
}

// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
type SetupIntentPaymentMethodDataCarecreditParams struct{}

// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
type SetupIntentPaymentMethodDataCashAppParams struct{}

// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
type SetupIntentPaymentMethodDataCryptoParams struct{}

// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
type SetupIntentPaymentMethodDataCustomerBalanceParams struct{}

// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
type SetupIntentPaymentMethodDataDbaraiParams struct{}

// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
type SetupIntentPaymentMethodDataEPSParams struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
type SetupIntentPaymentMethodDataFPXParams struct {
	// Account holder type for FPX transaction
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// The customer's bank.
	Bank *string `form:"bank" json:"bank"`
}

// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
type SetupIntentPaymentMethodDataGetflexParams struct{}

// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
type SetupIntentPaymentMethodDataGiftCardParams struct {
	// The gift card ID to redeem
	GiftCard *string `form:"gift_card" json:"gift_card"`
}

// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
type SetupIntentPaymentMethodDataGiropayParams struct{}

// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
type SetupIntentPaymentMethodDataGopayParams struct{}

// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
type SetupIntentPaymentMethodDataGrabpayParams struct{}

// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
type SetupIntentPaymentMethodDataIDBankTransferParams struct {
	// Bank where the account is held.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
type SetupIntentPaymentMethodDataIDEALParams struct {
	// The customer's bank. Only use this parameter for existing customers. Don't use it for new customers.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
type SetupIntentPaymentMethodDataInteracPresentParams struct{}

// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
type SetupIntentPaymentMethodDataKakaoPayParams struct{}

// Customer's date of birth
type SetupIntentPaymentMethodDataKlarnaDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
type SetupIntentPaymentMethodDataKlarnaParams struct {
	// Customer's date of birth
	DOB *SetupIntentPaymentMethodDataKlarnaDOBParams `form:"dob" json:"dob,omitempty"`
}

// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
type SetupIntentPaymentMethodDataKonbiniParams struct{}

// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
type SetupIntentPaymentMethodDataKrCardParams struct{}

// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
type SetupIntentPaymentMethodDataLinkParams struct{}

// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
type SetupIntentPaymentMethodDataMbWayParams struct{}

// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
type SetupIntentPaymentMethodDataMerpayParams struct{}

// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
type SetupIntentPaymentMethodDataMobilepayParams struct{}

// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
type SetupIntentPaymentMethodDataMultibancoParams struct{}

// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
type SetupIntentPaymentMethodDataNaverPayParams struct {
	// Whether to use Naver Pay points or a card to fund this transaction. If not provided, this defaults to `card`.
	Funding *string `form:"funding" json:"funding,omitempty"`
}

// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
type SetupIntentPaymentMethodDataNzBankAccountParams struct {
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
type SetupIntentPaymentMethodDataOXXOParams struct{}

// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
type SetupIntentPaymentMethodDataP24Params struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
type SetupIntentPaymentMethodDataPayByBankParams struct{}

// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
type SetupIntentPaymentMethodDataPaycoParams struct{}

// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
type SetupIntentPaymentMethodDataPayNowParams struct{}

// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
type SetupIntentPaymentMethodDataPaypalParams struct{}

// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
type SetupIntentPaymentMethodDataPaypayParams struct{}

// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
type SetupIntentPaymentMethodDataPaytoParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number,omitempty"`
	// The PayID alias for the bank account.
	PayID *string `form:"pay_id" json:"pay_id,omitempty"`
}

// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
type SetupIntentPaymentMethodDataPixParams struct{}

// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
type SetupIntentPaymentMethodDataPromptPayParams struct{}

// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
type SetupIntentPaymentMethodDataQrisParams struct{}

// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
type SetupIntentPaymentMethodDataRadarOptionsParams struct {
	// A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	Session *string `form:"session" json:"session,omitempty"`
}

// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
type SetupIntentPaymentMethodDataRakutenPayParams struct{}

// Customer's date of birth
type SetupIntentPaymentMethodDataRechnungDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
type SetupIntentPaymentMethodDataRechnungParams struct {
	// Customer's date of birth
	DOB *SetupIntentPaymentMethodDataRechnungDOBParams `form:"dob" json:"dob"`
}

// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
type SetupIntentPaymentMethodDataRevolutPayParams struct{}

// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
type SetupIntentPaymentMethodDataSamsungPayParams struct{}

// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
type SetupIntentPaymentMethodDataSatispayParams struct{}

// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
type SetupIntentPaymentMethodDataScalapayParams struct{}

// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
type SetupIntentPaymentMethodDataSEPADebitParams struct {
	// IBAN of the bank account.
	IBAN *string `form:"iban" json:"iban"`
}

// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
type SetupIntentPaymentMethodDataSequraParams struct{}

// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
type SetupIntentPaymentMethodDataSezzleParams struct{}

// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
type SetupIntentPaymentMethodDataShopeepayParams struct{}

// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
type SetupIntentPaymentMethodDataSofortParams struct {
	// Two-letter ISO code representing the country the bank account is located in.
	Country *string `form:"country" json:"country"`
}

// This hash contains details about the Stripe balance payment method.
type SetupIntentPaymentMethodDataStripeBalanceParams struct {
	// The connected account ID whose Stripe balance to use as the source of payment
	Account *string `form:"account" json:"account,omitempty"`
}

// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
type SetupIntentPaymentMethodDataSunbitParams struct{}

// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
type SetupIntentPaymentMethodDataSwishParams struct{}

// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
type SetupIntentPaymentMethodDataTamaraParams struct{}

// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
type SetupIntentPaymentMethodDataTossPayParams struct{}

// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
type SetupIntentPaymentMethodDataTWINTParams struct{}

// Configuration options for setting up an eMandate
type SetupIntentPaymentMethodDataUpiMandateOptionsParams struct {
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
type SetupIntentPaymentMethodDataUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions *SetupIntentPaymentMethodDataUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// An external token used to create a payment method.
type SetupIntentPaymentMethodDataUSBankAccountExternalTokenParams struct {
	// The Plaid processor token to use for this bank account.
	PlaidProcessorToken *string `form:"plaid_processor_token" json:"plaid_processor_token,omitempty"`
	// The type of external token.
	Type *string `form:"type" json:"type"`
}

// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
type SetupIntentPaymentMethodDataUSBankAccountParams struct {
	// Account holder type: individual or company.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// Account number of the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Account type: checkings or savings. Defaults to checking if omitted.
	AccountType *string `form:"account_type" json:"account_type,omitempty"`
	// An external token used to create a payment method.
	ExternalToken *SetupIntentPaymentMethodDataUSBankAccountExternalTokenParams `form:"external_token" json:"external_token,omitempty"`
	// The ID of a Financial Connections Account to use as a payment method.
	FinancialConnectionsAccount *string `form:"financial_connections_account" json:"financial_connections_account,omitempty"`
	// Routing number of the bank account.
	RoutingNumber *string `form:"routing_number" json:"routing_number,omitempty"`
	// The ID of a bank account [Token](https://docs.stripe.com/api/tokens/object) to use as a payment method.
	Token *string `form:"token" json:"token,omitempty"`
}

// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
type SetupIntentPaymentMethodDataVippsParams struct{}

// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
type SetupIntentPaymentMethodDataWeChatPayParams struct{}

// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
type SetupIntentPaymentMethodDataZipParams struct{}

// When included, this hash creates a PaymentMethod that is set as the [`payment_method`](https://docs.stripe.com/api/setup_intents/object#setup_intent_object-payment_method)
// value in the SetupIntent.
type SetupIntentPaymentMethodDataParams struct {
	// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
	ACSSDebit *SetupIntentPaymentMethodDataACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
	AeonPay *SetupIntentPaymentMethodDataAeonPayParams `form:"aeon_pay" json:"aeon_pay,omitempty"`
	// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
	Affirm *SetupIntentPaymentMethodDataAffirmParams `form:"affirm" json:"affirm,omitempty"`
	// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
	AfterpayClearpay *SetupIntentPaymentMethodDataAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
	Alipay *SetupIntentPaymentMethodDataAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to `unspecified`.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
	Alma *SetupIntentPaymentMethodDataAlmaParams `form:"alma" json:"alma,omitempty"`
	// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
	AmazonPay *SetupIntentPaymentMethodDataAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
	AUBECSDebit *SetupIntentPaymentMethodDataAUBECSDebitParams `form:"au_becs_debit" json:"au_becs_debit,omitempty"`
	// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
	AuPay *SetupIntentPaymentMethodDataAuPayParams `form:"au_pay" json:"au_pay,omitempty"`
	// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
	BACSDebit *SetupIntentPaymentMethodDataBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
	Bancontact *SetupIntentPaymentMethodDataBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
	Billie *SetupIntentPaymentMethodDataBillieParams `form:"billie" json:"billie,omitempty"`
	// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
	BillingDetails *SetupIntentPaymentMethodDataBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
	Bizum *SetupIntentPaymentMethodDataBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
	BLIK *SetupIntentPaymentMethodDataBLIKParams `form:"blik" json:"blik,omitempty"`
	// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
	Boleto *SetupIntentPaymentMethodDataBoletoParams `form:"boleto" json:"boleto,omitempty"`
	// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
	Carecredit *SetupIntentPaymentMethodDataCarecreditParams `form:"carecredit" json:"carecredit,omitempty"`
	// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
	CashApp *SetupIntentPaymentMethodDataCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
	Crypto *SetupIntentPaymentMethodDataCryptoParams `form:"crypto" json:"crypto,omitempty"`
	// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
	CustomerBalance *SetupIntentPaymentMethodDataCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
	Dbarai *SetupIntentPaymentMethodDataDbaraiParams `form:"dbarai" json:"dbarai,omitempty"`
	// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
	EPS *SetupIntentPaymentMethodDataEPSParams `form:"eps" json:"eps,omitempty"`
	// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
	FPX *SetupIntentPaymentMethodDataFPXParams `form:"fpx" json:"fpx,omitempty"`
	// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
	Getflex *SetupIntentPaymentMethodDataGetflexParams `form:"getflex" json:"getflex,omitempty"`
	// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
	GiftCard *SetupIntentPaymentMethodDataGiftCardParams `form:"gift_card" json:"gift_card,omitempty"`
	// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
	Giropay *SetupIntentPaymentMethodDataGiropayParams `form:"giropay" json:"giropay,omitempty"`
	// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
	Gopay *SetupIntentPaymentMethodDataGopayParams `form:"gopay" json:"gopay,omitempty"`
	// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
	Grabpay *SetupIntentPaymentMethodDataGrabpayParams `form:"grabpay" json:"grabpay,omitempty"`
	// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
	IDBankTransfer *SetupIntentPaymentMethodDataIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
	IDEAL *SetupIntentPaymentMethodDataIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
	InteracPresent *SetupIntentPaymentMethodDataInteracPresentParams `form:"interac_present" json:"interac_present,omitempty"`
	// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
	KakaoPay *SetupIntentPaymentMethodDataKakaoPayParams `form:"kakao_pay" json:"kakao_pay,omitempty"`
	// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
	Klarna *SetupIntentPaymentMethodDataKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
	Konbini *SetupIntentPaymentMethodDataKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
	KrCard *SetupIntentPaymentMethodDataKrCardParams `form:"kr_card" json:"kr_card,omitempty"`
	// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
	Link *SetupIntentPaymentMethodDataLinkParams `form:"link" json:"link,omitempty"`
	// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
	MbWay *SetupIntentPaymentMethodDataMbWayParams `form:"mb_way" json:"mb_way,omitempty"`
	// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
	Merpay *SetupIntentPaymentMethodDataMerpayParams `form:"merpay" json:"merpay,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
	Mobilepay *SetupIntentPaymentMethodDataMobilepayParams `form:"mobilepay" json:"mobilepay,omitempty"`
	// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
	Multibanco *SetupIntentPaymentMethodDataMultibancoParams `form:"multibanco" json:"multibanco,omitempty"`
	// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
	NaverPay *SetupIntentPaymentMethodDataNaverPayParams `form:"naver_pay" json:"naver_pay,omitempty"`
	// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
	NzBankAccount *SetupIntentPaymentMethodDataNzBankAccountParams `form:"nz_bank_account" json:"nz_bank_account,omitempty"`
	// If this is an `oxxo` PaymentMethod, this hash contains details about the OXXO payment method.
	OXXO *SetupIntentPaymentMethodDataOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
	P24 *SetupIntentPaymentMethodDataP24Params `form:"p24" json:"p24,omitempty"`
	// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
	PayByBank *SetupIntentPaymentMethodDataPayByBankParams `form:"pay_by_bank" json:"pay_by_bank,omitempty"`
	// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
	Payco *SetupIntentPaymentMethodDataPaycoParams `form:"payco" json:"payco,omitempty"`
	// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
	PayNow *SetupIntentPaymentMethodDataPayNowParams `form:"paynow" json:"paynow,omitempty"`
	// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
	Paypal *SetupIntentPaymentMethodDataPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
	Paypay *SetupIntentPaymentMethodDataPaypayParams `form:"paypay" json:"paypay,omitempty"`
	// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
	Payto *SetupIntentPaymentMethodDataPaytoParams `form:"payto" json:"payto,omitempty"`
	// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
	Pix *SetupIntentPaymentMethodDataPixParams `form:"pix" json:"pix,omitempty"`
	// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
	PromptPay *SetupIntentPaymentMethodDataPromptPayParams `form:"promptpay" json:"promptpay,omitempty"`
	// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
	Qris *SetupIntentPaymentMethodDataQrisParams `form:"qris" json:"qris,omitempty"`
	// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
	RadarOptions *SetupIntentPaymentMethodDataRadarOptionsParams `form:"radar_options" json:"radar_options,omitempty"`
	// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
	RakutenPay *SetupIntentPaymentMethodDataRakutenPayParams `form:"rakuten_pay" json:"rakuten_pay,omitempty"`
	// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
	Rechnung *SetupIntentPaymentMethodDataRechnungParams `form:"rechnung" json:"rechnung,omitempty"`
	// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
	RevolutPay *SetupIntentPaymentMethodDataRevolutPayParams `form:"revolut_pay" json:"revolut_pay,omitempty"`
	// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
	SamsungPay *SetupIntentPaymentMethodDataSamsungPayParams `form:"samsung_pay" json:"samsung_pay,omitempty"`
	// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
	Satispay *SetupIntentPaymentMethodDataSatispayParams `form:"satispay" json:"satispay,omitempty"`
	// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
	Scalapay *SetupIntentPaymentMethodDataScalapayParams `form:"scalapay" json:"scalapay,omitempty"`
	// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
	SEPADebit *SetupIntentPaymentMethodDataSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
	Sequra *SetupIntentPaymentMethodDataSequraParams `form:"sequra" json:"sequra,omitempty"`
	// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
	Sezzle *SetupIntentPaymentMethodDataSezzleParams `form:"sezzle" json:"sezzle,omitempty"`
	// ID of the SharedPaymentGrantedToken used to confirm this PaymentIntent.
	SharedPaymentGrantedToken *string `form:"shared_payment_granted_token" json:"shared_payment_granted_token,omitempty"`
	// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
	Shopeepay *SetupIntentPaymentMethodDataShopeepayParams `form:"shopeepay" json:"shopeepay,omitempty"`
	// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
	Sofort *SetupIntentPaymentMethodDataSofortParams `form:"sofort" json:"sofort,omitempty"`
	// This hash contains details about the Stripe balance payment method.
	StripeBalance *SetupIntentPaymentMethodDataStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
	Sunbit *SetupIntentPaymentMethodDataSunbitParams `form:"sunbit" json:"sunbit,omitempty"`
	// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
	Swish *SetupIntentPaymentMethodDataSwishParams `form:"swish" json:"swish,omitempty"`
	// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
	Tamara *SetupIntentPaymentMethodDataTamaraParams `form:"tamara" json:"tamara,omitempty"`
	// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
	TossPay *SetupIntentPaymentMethodDataTossPayParams `form:"toss_pay" json:"toss_pay,omitempty"`
	// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
	TWINT *SetupIntentPaymentMethodDataTWINTParams `form:"twint" json:"twint,omitempty"`
	// The type of the PaymentMethod. An additional hash is included on the PaymentMethod with a name matching this value. It contains additional information specific to the PaymentMethod type.
	Type *string `form:"type" json:"type"`
	// If this is a `upi` PaymentMethod, this hash contains details about the UPI payment method.
	Upi *SetupIntentPaymentMethodDataUpiParams `form:"upi" json:"upi,omitempty"`
	// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
	USBankAccount *SetupIntentPaymentMethodDataUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
	Vipps *SetupIntentPaymentMethodDataVippsParams `form:"vipps" json:"vipps,omitempty"`
	// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
	WeChatPay *SetupIntentPaymentMethodDataWeChatPayParams `form:"wechat_pay" json:"wechat_pay,omitempty"`
	// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
	Zip *SetupIntentPaymentMethodDataZipParams `form:"zip" json:"zip,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SetupIntentPaymentMethodDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Additional fields for Mandate creation
type SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// A URL for custom mandate text to render during confirmation step.
	// The URL will be rendered with additional GET parameters `payment_intent` and `payment_intent_client_secret` when confirming a Payment Intent,
	// or `setup_intent` and `setup_intent_client_secret` when confirming a Setup Intent.
	CustomMandateURL *string `form:"custom_mandate_url" json:"custom_mandate_url,omitempty"`
	// List of Stripe products where this mandate can be selected automatically.
	DefaultFor []*string `form:"default_for" json:"default_for,omitempty"`
	// Description of the mandate interval. Only required if 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription *string `form:"interval_description" json:"interval_description,omitempty"`
	// Payment schedule for the mandate.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Transaction type of the mandate.
	TransactionType *string                                                                  `form:"transaction_type" json:"transaction_type,omitempty"`
	UnsetFields     []SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParams.
type SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField string

const (
	SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetFieldCustomMandateURL SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField = "custom_mandate_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParams) AddUnsetField(field SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `acss_debit` SetupIntent, this sub-hash contains details about the ACSS Debit payment method options.
type SetupIntentPaymentMethodOptionsACSSDebitParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions *SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If this is a `amazon_pay` SetupIntent, this sub-hash contains details about the AmazonPay payment method options.
type SetupIntentPaymentMethodOptionsAmazonPayParams struct{}

// Additional fields for Financial Connections session creation.
type SetupIntentPaymentMethodOptionsBACSDebitFinancialConnectionsParams struct {
	// For webview integrations only. Upon completing OAuth login in the native browser, the user will be redirected to this URL to return to your app.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// Additional fields for Mandate creation
type SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'DDIC' or 'STRIPE'.
	ReferencePrefix *string                                                                  `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParams.
type SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField string

const (
	SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetFieldReferencePrefix SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParams) AddUnsetField(field SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `bacs_debit` SetupIntent, this sub-hash contains details about the Bacs Debit payment method options.
type SetupIntentPaymentMethodOptionsBACSDebitParams struct {
	// Additional fields for Financial Connections session creation.
	FinancialConnections *SetupIntentPaymentMethodOptionsBACSDebitFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions     *SetupIntentPaymentMethodOptionsBACSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	VerificationMethod *string                                                       `form:"verification_method" json:"verification_method,omitempty"`
}

// If this is a `bizum` SetupIntent, this sub-hash contains details about the Bizum payment method options.
type SetupIntentPaymentMethodOptionsBizumParams struct{}

// Details of the BLIK mandate
type SetupIntentPaymentMethodOptionsBLIKMandateOptionsParams struct {
	// Expiry date of the mandate.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
}

// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
type SetupIntentPaymentMethodOptionsBLIKParams struct {
	// The 6-digit BLIK code that a customer has generated using their banking application. Can only be set on confirmation.
	Code *string `form:"code" json:"code,omitempty"`
	// Details of the BLIK mandate
	MandateOptions *SetupIntentPaymentMethodOptionsBLIKMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate for cards issued in India.
type SetupIntentPaymentMethodOptionsCardMandateOptionsParams struct {
	// Amount to be charged for future payments, specified in the presentment currency.
	Amount *int64 `form:"amount" json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type"`
	// Currency in which future payments will be charged. Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
	// Specifies payment frequency. One of `day`, `week`, `month`, `year`, or `sporadic`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between payments. For example, `interval=month` and `interval_count=3` indicates one payment every three months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks). This parameter is optional when `interval=sporadic`.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Unique identifier for the mandate or subscription.
	Reference *string `form:"reference" json:"reference"`
	// Start date of the mandate or subscription. Start date should not be lesser than yesterday.
	StartDate *int64 `form:"start_date" json:"start_date"`
	// Specifies the type of mandates supported. Possible values are `india`.
	SupportedTypes []*string `form:"supported_types" json:"supported_types,omitempty"`
}

// Network Token specific transaction options.
type SetupIntentPaymentMethodOptionsCardNetworkTokenParams struct {
	// The cryptogram, also known as the "token authentication verification value" (TAVV).
	// This value is base64-encoded and is retrieved from your Token Service
	// Provider.
	Cryptogram *string `form:"cryptogram" json:"cryptogram,omitempty"`
	// The dynamic CVC (dCVC) for an externally provisioned American Express or
	// Discover network token. This is a 3 to 6 digit one-time value retrieved from
	// your Token Service Provider, and is the credential those networks use in
	// place of a cryptogram. It is not the card's CVC.
	DynamicCVC *string `form:"dynamic_cvc" json:"dynamic_cvc,omitempty"`
	// The Electronic Commerce Indicator (ECI) is returned by your Token Service
	// Provider along with a cryptogram for some networks. Please note that if
	// used alongside 3-D Secure, this ECI should still be the ECI returned by
	// your Token Service Provider.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
}

// Cartes Bancaires-specific 3DS fields.
type SetupIntentPaymentMethodOptionsCardThreeDSecureNetworkOptionsCartesBancairesParams struct {
	// The cryptogram calculation algorithm used by the card Issuer's ACS
	// to calculate the Authentication cryptogram. Also known as `cavvAlgorithm`.
	// messageExtension: CB-AVALGO
	CbAvalgo *string `form:"cb_avalgo" json:"cb_avalgo"`
	// The exemption indicator returned from Cartes Bancaires in the ARes.
	// message extension: CB-EXEMPTION; string (4 characters)
	// This is a 3 byte bitmap (low significant byte first and most significant
	// bit first) that has been Base64 encoded
	CbExemption *string `form:"cb_exemption" json:"cb_exemption,omitempty"`
	// The risk score returned from Cartes Bancaires in the ARes.
	// message extension: CB-SCORE; numeric value 0-99
	CbScore *int64 `form:"cb_score" json:"cb_score,omitempty"`
}

// Network specific 3DS fields. Network specific arguments require an
// explicit card brand choice. The parameter `payment_method_options.card.network“
// must be populated accordingly
type SetupIntentPaymentMethodOptionsCardThreeDSecureNetworkOptionsParams struct {
	// Cartes Bancaires-specific 3DS fields.
	CartesBancaires *SetupIntentPaymentMethodOptionsCardThreeDSecureNetworkOptionsCartesBancairesParams `form:"cartes_bancaires" json:"cartes_bancaires,omitempty"`
}

// If 3D Secure authentication was performed with a third-party provider,
// the authentication details to use for this setup.
type SetupIntentPaymentMethodOptionsCardThreeDSecureParams struct {
	// The `transStatus` returned from the card Issuer's ACS in the ARes.
	AresTransStatus *string `form:"ares_trans_status" json:"ares_trans_status,omitempty"`
	// The cryptogram, also known as the "authentication value" (AAV, CAVV or
	// AEVV). This value is 20 bytes, base64-encoded into a 28-character string.
	// (Most 3D Secure providers will return the base64-encoded version, which
	// is what you should specify here.)
	Cryptogram *string `form:"cryptogram" json:"cryptogram,omitempty"`
	// The Electronic Commerce Indicator (ECI) is returned by your 3D Secure
	// provider and indicates what degree of authentication was performed.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// Network specific 3DS fields. Network specific arguments require an
	// explicit card brand choice. The parameter `payment_method_options.card.network``
	// must be populated accordingly
	NetworkOptions *SetupIntentPaymentMethodOptionsCardThreeDSecureNetworkOptionsParams `form:"network_options" json:"network_options,omitempty"`
	// The challenge indicator (`threeDSRequestorChallengeInd`) which was requested in the
	// AReq sent to the card Issuer's ACS. A string containing 2 digits from 01-99.
	RequestorChallengeIndicator *string `form:"requestor_challenge_indicator" json:"requestor_challenge_indicator,omitempty"`
	// For 3D Secure 1, the XID. For 3D Secure 2, the Directory Server
	// Transaction ID (dsTransID).
	TransactionID *string `form:"transaction_id" json:"transaction_id,omitempty"`
	// The version of 3D Secure that was performed.
	Version *string `form:"version" json:"version,omitempty"`
}

// Configuration for any card setup attempted on this SetupIntent.
type SetupIntentPaymentMethodOptionsCardParams struct {
	// Configuration options for setting up an eMandate for cards issued in India.
	MandateOptions *SetupIntentPaymentMethodOptionsCardMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// When specified, this parameter signals that a card has been collected
	// as MOTO (Mail Order Telephone Order) and thus out of scope for SCA. This
	// parameter can only be provided during confirmation.
	MOTO *bool `form:"moto" json:"moto,omitempty"`
	// Selected network to process this SetupIntent on. Depends on the available networks of the card attached to the SetupIntent. Can be only set confirm-time.
	Network *string `form:"network" json:"network,omitempty"`
	// Network Token specific transaction options.
	NetworkToken *SetupIntentPaymentMethodOptionsCardNetworkTokenParams `form:"network_token" json:"network_token,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. If not provided, this value defaults to `automatic`. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
	// Set to indicate the future transaction type usage for the card being set up.
	SetupCredentialUsage *string `form:"setup_credential_usage" json:"setup_credential_usage,omitempty"`
	// If 3D Secure authentication was performed with a third-party provider,
	// the authentication details to use for this setup.
	ThreeDSecure *SetupIntentPaymentMethodOptionsCardThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
}

// If this is a `card_present` PaymentMethod, this sub-hash contains details about the card-present payment method options.
type SetupIntentPaymentMethodOptionsCardPresentParams struct{}

// On-demand details if setting up a payment method for on-demand payments.
type SetupIntentPaymentMethodOptionsKlarnaOnDemandParams struct {
	// Your average amount value. You can use a value across your customer base, or segment based on customer type, country, etc.
	AverageAmount *int64 `form:"average_amount" json:"average_amount,omitempty"`
	// The maximum value you may charge a customer per purchase. You can use a value across your customer base, or segment based on customer type, country, etc.
	MaximumAmount *int64 `form:"maximum_amount" json:"maximum_amount,omitempty"`
	// The lowest or minimum value you may charge a customer per purchase. You can use a value across your customer base, or segment based on customer type, country, etc.
	MinimumAmount *int64 `form:"minimum_amount" json:"minimum_amount,omitempty"`
	// Interval at which the customer is making purchases
	PurchaseInterval *string `form:"purchase_interval" json:"purchase_interval,omitempty"`
	// The number of `purchase_interval` between charges
	PurchaseIntervalCount *int64 `form:"purchase_interval_count" json:"purchase_interval_count,omitempty"`
}

// Describes the upcoming charge for this subscription.
type SetupIntentPaymentMethodOptionsKlarnaSubscriptionNextBillingParams struct {
	// The amount of the next charge for the subscription.
	Amount *int64 `form:"amount" json:"amount"`
	// The date of the next charge for the subscription in YYYY-MM-DD format.
	Date *string `form:"date" json:"date"`
}

// Subscription details if setting up or charging a subscription
type SetupIntentPaymentMethodOptionsKlarnaSubscriptionParams struct {
	// Unit of time between subscription charges.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals (specified in the `interval` attribute) between subscription charges. For example, `interval=month` and `interval_count=3` charges every 3 months.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Name for subscription.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes the upcoming charge for this subscription.
	NextBilling *SetupIntentPaymentMethodOptionsKlarnaSubscriptionNextBillingParams `form:"next_billing" json:"next_billing"`
	// A non-customer-facing reference to correlate subscription charges in the Klarna app. Use a value that persists across subscription charges.
	Reference *string `form:"reference" json:"reference"`
}

// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method options.
type SetupIntentPaymentMethodOptionsKlarnaParams struct {
	// The currency of the SetupIntent. Three letter ISO currency code.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// On-demand details if setting up a payment method for on-demand payments.
	OnDemand *SetupIntentPaymentMethodOptionsKlarnaOnDemandParams `form:"on_demand" json:"on_demand,omitempty"`
	// Preferred language of the Klarna authorization page that the customer is redirected to
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// Subscription details if setting up or charging a subscription
	Subscriptions []*SetupIntentPaymentMethodOptionsKlarnaSubscriptionParams `form:"subscriptions" json:"subscriptions,omitempty"`
	UnsetFields   []SetupIntentPaymentMethodOptionsKlarnaParamsUnsetField    `form:"-" json:"-"`
}

// SetupIntentPaymentMethodOptionsKlarnaParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentPaymentMethodOptionsKlarnaParams.
type SetupIntentPaymentMethodOptionsKlarnaParamsUnsetField string

const (
	SetupIntentPaymentMethodOptionsKlarnaParamsUnsetFieldSubscriptions SetupIntentPaymentMethodOptionsKlarnaParamsUnsetField = "subscriptions"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentPaymentMethodOptionsKlarnaParams) AddUnsetField(field SetupIntentPaymentMethodOptionsKlarnaParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `link` PaymentMethod, this sub-hash contains details about the Link payment method options (Link is also known as Onelink in the UK).
type SetupIntentPaymentMethodOptionsLinkParams struct {
	// [Deprecated] This is a legacy parameter that no longer has any function.
	// Deprecated:
	PersistentToken *string `form:"persistent_token" json:"persistent_token,omitempty"`
}

// If this is a `paypal` PaymentMethod, this sub-hash contains details about the PayPal payment method options.
type SetupIntentPaymentMethodOptionsPaypalParams struct {
	// The PayPal Billing Agreement ID (BAID). This is an ID generated by PayPal which represents the mandate between the merchant and the customer.
	BillingAgreementID *string `form:"billing_agreement_id" json:"billing_agreement_id,omitempty"`
	Currency           *string `form:"currency" json:"currency,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers []*string `form:"subsellers" json:"subsellers,omitempty"`
}

// Additional fields for Mandate creation.
type SetupIntentPaymentMethodOptionsPaytoMandateOptionsParams struct {
	// Amount that will be collected. It is required when `amount_type` is `fixed`.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Date, in YYYY-MM-DD format, after which payments will not be collected. Defaults to no end date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// The periodicity at which payments will be collected. Defaults to `adhoc`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// The number of payments that will be made during a payment period. Defaults to 1 except for when `payment_schedule` is `adhoc`. In that case, it defaults to no limit.
	PaymentsPerPeriod *int64 `form:"payments_per_period" json:"payments_per_period,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
	// Date, in YYYY-MM-DD format, from which payments will be collected. Defaults to confirmation time.
	StartDate   *string                                                              `form:"start_date" json:"start_date,omitempty"`
	UnsetFields []SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentPaymentMethodOptionsPaytoMandateOptionsParams.
type SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField string

const (
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmount            SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmountType        SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount_type"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldEndDate           SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "end_date"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentSchedule   SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payment_schedule"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentsPerPeriod SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payments_per_period"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPurpose           SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "purpose"
	SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldStartDate         SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "start_date"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentPaymentMethodOptionsPaytoMandateOptionsParams) AddUnsetField(field SetupIntentPaymentMethodOptionsPaytoMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `payto` SetupIntent, this sub-hash contains details about the PayTo payment method options.
type SetupIntentPaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation.
	MandateOptions *SetupIntentPaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for mandate creation.
type SetupIntentPaymentMethodOptionsPixMandateOptionsParams struct {
	// Amount to be charged for future payments. Required when `amount_type=fixed`. If not provided for `amount_type=maximum`, defaults to 40000.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// Type of amount. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Only `brl` is supported currently.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged. Defaults to `monthly`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Subscription name displayed to buyers in their bank app. Defaults to the displayable business name.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Start date of the mandate, in `YYYY-MM-DD`. Start date should be at least 3 days in the future. Defaults to 3 days after the current date.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// If this is a `pix` SetupIntent, this sub-hash contains details about the Pix payment method options.
type SetupIntentPaymentMethodOptionsPixParams struct {
	// Additional fields for mandate creation.
	MandateOptions *SetupIntentPaymentMethodOptionsPixMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for Mandate creation
type SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix *string                                                                  `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParams.
type SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField string

const (
	SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetFieldReferencePrefix SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParams) AddUnsetField(field SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `sepa_debit` SetupIntent, this sub-hash contains details about the SEPA Debit payment method options.
type SetupIntentPaymentMethodOptionsSEPADebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *SetupIntentPaymentMethodOptionsSEPADebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for mandate creation.
type SetupIntentPaymentMethodOptionsStripeBalanceMandateOptionsParams struct {
	// The ID of the Stripe Balance Debit Agreement used for this mandate.
	StripeBalanceDebitAgreement *string `form:"stripe_balance_debit_agreement" json:"stripe_balance_debit_agreement,omitempty"`
}

// If this is a `stripe_balance` PaymentMethod, this sub-hash contains details about the Stripe Balance payment method options.
type SetupIntentPaymentMethodOptionsStripeBalanceParams struct {
	// Additional fields for mandate creation.
	MandateOptions *SetupIntentPaymentMethodOptionsStripeBalanceMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate
type SetupIntentPaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// If this is a `upi` SetupIntent, this sub-hash contains details about the UPI payment method options.
type SetupIntentPaymentMethodOptionsUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions   *SetupIntentPaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	SetupFutureUsage *string                                                 `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []SetupIntentPaymentMethodOptionsUpiParamsUnsetField    `form:"-" json:"-"`
}

// SetupIntentPaymentMethodOptionsUpiParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentPaymentMethodOptionsUpiParams.
type SetupIntentPaymentMethodOptionsUpiParamsUnsetField string

const (
	SetupIntentPaymentMethodOptionsUpiParamsUnsetFieldSetupFutureUsage SetupIntentPaymentMethodOptionsUpiParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentPaymentMethodOptionsUpiParams) AddUnsetField(field SetupIntentPaymentMethodOptionsUpiParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Provide filters for the linked accounts that the customer can select for the payment method.
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams struct {
	// The account subcategories to use to filter for selectable accounts. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []*string `form:"account_subcategories" json:"account_subcategories,omitempty"`
	// ID of the institution to use to filter for selectable accounts.
	Institution *string `form:"institution" json:"institution,omitempty"`
}

// Customize manual entry behavior
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryParams struct {
	// Settings for configuring manual entry of account details.
	Mode *string `form:"mode" json:"mode"`
}

// Additional fields for Financial Connections Session creation
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// Provide filters for the linked accounts that the customer can select for the payment method.
	Filters *SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams `form:"filters" json:"filters,omitempty"`
	// Customize manual entry behavior
	ManualEntry *SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryParams `form:"manual_entry" json:"manual_entry,omitempty"`
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
	// For webview integrations only. Upon completing OAuth login in the native browser, the user will be redirected to this URL to return to your app.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// Additional fields for Mandate creation
type SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParams struct {
	// The method used to collect offline mandate customer acceptance.
	CollectionMethod *string                                                                      `form:"collection_method" json:"collection_method,omitempty"`
	UnsetFields      []SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParams.
type SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField string

const (
	SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetFieldCollectionMethod SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField = "collection_method"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParams) AddUnsetField(field SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for network related functions
type SetupIntentPaymentMethodOptionsUSBankAccountNetworksParams struct {
	// Triggers validations to run across the selected networks
	Requested []*string `form:"requested" json:"requested,omitempty"`
}

// If this is a `us_bank_account` SetupIntent, this sub-hash contains details about the US bank account payment method options.
type SetupIntentPaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions *SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Additional fields for network related functions
	Networks *SetupIntentPaymentMethodOptionsUSBankAccountNetworksParams `form:"networks" json:"networks,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// Details of the Vipps agreement to create.
type SetupIntentPaymentMethodOptionsVippsMandateOptionsParams struct {
	// Three-letter ISO currency code for the agreement, in lowercase.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// HTTPS URL where the customer can manage the agreement. Required for Norwegian merchants.
	ManagementURL *string `form:"management_url" json:"management_url,omitempty"`
	// Product name displayed when the customer approves the agreement.
	ProductName *string `form:"product_name" json:"product_name,omitempty"`
}

// Details of the Vipps agreement to create.
type SetupIntentPaymentMethodOptionsVippsParams struct {
	// Details of the Vipps agreement to create.
	MandateOptions *SetupIntentPaymentMethodOptionsVippsMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Payment method-specific configuration for this SetupIntent.
type SetupIntentPaymentMethodOptionsParams struct {
	// If this is a `acss_debit` SetupIntent, this sub-hash contains details about the ACSS Debit payment method options.
	ACSSDebit *SetupIntentPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If this is a `amazon_pay` SetupIntent, this sub-hash contains details about the AmazonPay payment method options.
	AmazonPay *SetupIntentPaymentMethodOptionsAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// If this is a `bacs_debit` SetupIntent, this sub-hash contains details about the Bacs Debit payment method options.
	BACSDebit *SetupIntentPaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If this is a `bizum` SetupIntent, this sub-hash contains details about the Bizum payment method options.
	Bizum *SetupIntentPaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
	BLIK *SetupIntentPaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// Configuration for any card setup attempted on this SetupIntent.
	Card *SetupIntentPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// If this is a `card_present` PaymentMethod, this sub-hash contains details about the card-present payment method options.
	CardPresent *SetupIntentPaymentMethodOptionsCardPresentParams `form:"card_present" json:"card_present,omitempty"`
	// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method options.
	Klarna *SetupIntentPaymentMethodOptionsKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If this is a `link` PaymentMethod, this sub-hash contains details about the Link payment method options (Link is also known as Onelink in the UK).
	Link *SetupIntentPaymentMethodOptionsLinkParams `form:"link" json:"link,omitempty"`
	// If this is a `paypal` PaymentMethod, this sub-hash contains details about the PayPal payment method options.
	Paypal *SetupIntentPaymentMethodOptionsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If this is a `payto` SetupIntent, this sub-hash contains details about the PayTo payment method options.
	Payto *SetupIntentPaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// If this is a `pix` SetupIntent, this sub-hash contains details about the Pix payment method options.
	Pix *SetupIntentPaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// If this is a `sepa_debit` SetupIntent, this sub-hash contains details about the SEPA Debit payment method options.
	SEPADebit *SetupIntentPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If this is a `stripe_balance` PaymentMethod, this sub-hash contains details about the Stripe Balance payment method options.
	StripeBalance *SetupIntentPaymentMethodOptionsStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// If this is a `upi` SetupIntent, this sub-hash contains details about the UPI payment method options.
	Upi *SetupIntentPaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// If this is a `us_bank_account` SetupIntent, this sub-hash contains details about the US bank account payment method options.
	USBankAccount *SetupIntentPaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// Details of the Vipps agreement to create.
	Vipps *SetupIntentPaymentMethodOptionsVippsParams `form:"vipps" json:"vipps,omitempty"`
}

// Options to configure Radar.
type SetupIntentRadarOptionsParams struct {
	// Whether this transaction starts a free trial. Set to `true` for a free trial or `false` otherwise. If omitted, retains the previously set value. If never set, Stripe uses Billing or metadata to determine trial status.
	IsFreeTrial *bool `form:"is_free_trial" json:"is_free_trial,omitempty"`
	// Deprecated. Use `is_free_trial` instead, which takes precedence when both are provided.
	IsFreeTrialTransaction *bool `form:"is_free_trial_transaction" json:"is_free_trial_transaction,omitempty"`
}

// French meal voucher benefit details for this SetupIntent.
type SetupIntentSetupDetailsBenefitFRMealVoucherParams struct {
	// Whether to enable meal voucher benefit for this setup intent.
	Enabled *string `form:"enabled" json:"enabled,omitempty"`
	// The 14-digit SIRET of the meal voucher acceptor.
	Siret *string `form:"siret" json:"siret,omitempty"`
}

// Benefit details for this SetupIntent
type SetupIntentSetupDetailsBenefitParams struct {
	// French meal voucher benefit details for this SetupIntent.
	FRMealVoucher *SetupIntentSetupDetailsBenefitFRMealVoucherParams `form:"fr_meal_voucher" json:"fr_meal_voucher,omitempty"`
	UnsetFields   []SetupIntentSetupDetailsBenefitParamsUnsetField   `form:"-" json:"-"`
}

// SetupIntentSetupDetailsBenefitParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentSetupDetailsBenefitParams.
type SetupIntentSetupDetailsBenefitParamsUnsetField string

const (
	SetupIntentSetupDetailsBenefitParamsUnsetFieldFRMealVoucher SetupIntentSetupDetailsBenefitParamsUnsetField = "fr_meal_voucher"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentSetupDetailsBenefitParams) AddUnsetField(field SetupIntentSetupDetailsBenefitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Provides industry-specific information about the SetupIntent.
type SetupIntentSetupDetailsParams struct {
	// Benefit details for this SetupIntent
	Benefit *SetupIntentSetupDetailsBenefitParams `form:"benefit" json:"benefit,omitempty"`
	// The ID of the Payment Location for this SetupIntent.
	Location *string `form:"location" json:"location,omitempty"`
}

// If you populate this hash, this SetupIntent generates a `single_use` mandate after successful completion.
//
// Single-use mandates are only valid for the following payment methods: `acss_debit`, `alipay`, `au_becs_debit`, `bacs_debit`, `bancontact`, `boleto`, `ideal`, `link`, `nz_bank_account`, `sepa_debit`, and `us_bank_account`.
type SetupIntentSingleUseParams struct {
	// Amount the customer is granting permission to collect later. A positive integer representing how much to charge in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal) (e.g., 100 cents to charge $1.00 or 100 to charge ¥100, a zero-decimal currency). The minimum amount is $0.50 US or [equivalent in charge currency](https://docs.stripe.com/currencies#minimum-and-maximum-charge-amounts). The amount value supports up to eight digits (e.g., a value of 99999999 for a USD charge of $999,999.99).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// Creates a SetupIntent object.
//
// After you create the SetupIntent, attach a payment method and [confirm](https://docs.stripe.com/docs/api/setup_intents/confirm)
// it to collect any required permissions to charge the payment method later.
type SetupIntentParams struct {
	Params `form:"*"`
	// The list of payment method types to allow for this SetupIntent. Stripe will only use methods in this list when determining the payment methods to offer. A list of valid payment method types can be found [here](https://docs.stripe.com/api/payment_methods/object#payment_method_object-type).
	AllowedPaymentMethodTypes []*string `form:"allowed_payment_method_types" json:"allowed_payment_method_types,omitempty"`
	// If present, the SetupIntent's payment method will be attached to the in-context Stripe Account.
	//
	// It can only be used for this Stripe Account's own money movement flows like InboundTransfer and OutboundTransfers. It cannot be set to true when setting up a PaymentMethod for a Customer, and defaults to false when attaching a PaymentMethod to a Customer.
	AttachToSelf *bool `form:"attach_to_self" json:"attach_to_self,omitempty"`
	// When you enable this parameter, this SetupIntent accepts payment methods that you enable in the Dashboard and that are compatible with its other parameters.
	AutomaticPaymentMethods *SetupIntentAutomaticPaymentMethodsParams `form:"automatic_payment_methods" json:"automatic_payment_methods,omitempty"`
	// The client secret of the SetupIntent. We require this string if you use a publishable key to retrieve the SetupIntent.
	ClientSecret *string `form:"client_secret" json:"client_secret,omitempty"`
	// Set to `true` to attempt to confirm this SetupIntent immediately. This parameter defaults to `false`. If a card is the attached payment method, you can provide a `return_url` in case further authentication is necessary.
	Confirm *bool `form:"confirm" json:"confirm,omitempty"`
	// ID of the ConfirmationToken used to confirm this SetupIntent.
	//
	// If the provided ConfirmationToken contains properties that are also being provided in this request, such as `payment_method`, then the values in this request will take precedence.
	ConfirmationToken *string `form:"confirmation_token" json:"confirmation_token,omitempty"`
	// ID of the Customer this SetupIntent belongs to, if one exists.
	//
	// If present, the SetupIntent's payment method will be attached to the Customer on successful setup. Payment methods attached to other Customers cannot be used with this SetupIntent.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// ID of the Account this SetupIntent belongs to, if one exists.
	//
	// If present, the SetupIntent's payment method will be attached to the Account on successful setup. Payment methods attached to other Accounts cannot be used with this SetupIntent.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// The list of payment method types to exclude from use with this SetupIntent.
	ExcludedPaymentMethodTypes []*string `form:"excluded_payment_method_types" json:"excluded_payment_method_types,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Indicates the directions of money movement for which this payment method is intended to be used.
	//
	// Include `inbound` if you intend to use the payment method as the origin to pull funds from. Include `outbound` if you intend to use the payment method as the destination to send funds to. You can include both if you intend to use the payment method for both purposes.
	FlowDirections []*string `form:"flow_directions" json:"flow_directions,omitempty"`
	// This hash contains details about the mandate to create. This parameter can only be used with [`confirm=true`](https://docs.stripe.com/api/setup_intents/create#create_setup_intent-confirm).
	MandateData *SetupIntentMandateDataParams `form:"mandate_data" json:"mandate_data,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The Stripe account ID for which this SetupIntent is created.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// The ID of a PaymentMethod to attach to this SetupIntent. To unset this field to null, pass in an empty string.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// The ID of the [payment method configuration](https://docs.stripe.com/api/payment_method_configurations) to use with this SetupIntent.
	PaymentMethodConfiguration *string `form:"payment_method_configuration" json:"payment_method_configuration,omitempty"`
	// When included, this hash creates a PaymentMethod that is set as the [`payment_method`](https://docs.stripe.com/api/setup_intents/object#setup_intent_object-payment_method)
	// value in the SetupIntent.
	PaymentMethodData *SetupIntentPaymentMethodDataParams `form:"payment_method_data" json:"payment_method_data,omitempty"`
	// Payment method-specific configuration for this SetupIntent.
	PaymentMethodOptions *SetupIntentPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// Options to configure Radar.
	RadarOptions *SetupIntentRadarOptionsParams `form:"radar_options" json:"radar_options,omitempty"`
	// The URL to redirect your customer back to after they authenticate or cancel their payment on the payment method's app or site. To redirect to a mobile application, you can alternatively supply an application URI scheme. This parameter can only be used with [`confirm=true`](https://docs.stripe.com/api/setup_intents/create#create_setup_intent-confirm).
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// Provides industry-specific information about the SetupIntent.
	SetupDetails *SetupIntentSetupDetailsParams `form:"setup_details" json:"setup_details,omitempty"`
	// If you populate this hash, this SetupIntent generates a `single_use` mandate after successful completion.
	//
	// Single-use mandates are only valid for the following payment methods: `acss_debit`, `alipay`, `au_becs_debit`, `bacs_debit`, `bancontact`, `boleto`, `ideal`, `link`, `nz_bank_account`, `sepa_debit`, and `us_bank_account`.
	SingleUse *SetupIntentSingleUseParams `form:"single_use" json:"single_use,omitempty"`
	// Indicates how the payment method is intended to be used in the future. If not provided, this value defaults to `off_session`.
	Usage *string `form:"usage" json:"usage,omitempty"`
	// Set to `true` when confirming server-side and using Stripe.js, iOS, or Android client-side SDKs to handle the next actions.
	UseStripeSDK *bool                         `form:"use_stripe_sdk" json:"use_stripe_sdk,omitempty"`
	UnsetFields  []SetupIntentParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentParams.
type SetupIntentParamsUnsetField string

const (
	SetupIntentParamsUnsetFieldAllowedPaymentMethodTypes  SetupIntentParamsUnsetField = "allowed_payment_method_types"
	SetupIntentParamsUnsetFieldExcludedPaymentMethodTypes SetupIntentParamsUnsetField = "excluded_payment_method_types"
	SetupIntentParamsUnsetFieldMandateData                SetupIntentParamsUnsetField = "mandate_data"
	SetupIntentParamsUnsetFieldMetadata                   SetupIntentParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentParams) AddUnsetField(field SetupIntentParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *SetupIntentParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SetupIntentParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// You can cancel a SetupIntent object when it's in one of these statuses: requires_payment_method, requires_confirmation, or requires_action.
//
// After you cancel it, setup is abandoned and any operations on the SetupIntent fail with an error. You can't cancel the SetupIntent for a Checkout Session. [Expire the Checkout Session](https://docs.stripe.com/docs/api/checkout/sessions/expire) instead.
type SetupIntentCancelParams struct {
	Params `form:"*"`
	// Reason for canceling this SetupIntent. Possible values are: `abandoned`, `requested_by_customer`, or `duplicate`
	CancellationReason *string `form:"cancellation_reason" json:"cancellation_reason,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SetupIntentCancelParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
type SetupIntentConfirmPaymentMethodDataACSSDebitParams struct {
	// Customer's bank account number.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Institution number of the customer's bank.
	InstitutionNumber *string `form:"institution_number" json:"institution_number"`
	// Transit number of the customer's bank.
	TransitNumber *string `form:"transit_number" json:"transit_number"`
}

// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
type SetupIntentConfirmPaymentMethodDataAeonPayParams struct{}

// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
type SetupIntentConfirmPaymentMethodDataAffirmParams struct{}

// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
type SetupIntentConfirmPaymentMethodDataAfterpayClearpayParams struct{}

// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
type SetupIntentConfirmPaymentMethodDataAlipayParams struct{}

// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
type SetupIntentConfirmPaymentMethodDataAlmaParams struct{}

// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
type SetupIntentConfirmPaymentMethodDataAmazonPayParams struct{}

// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
type SetupIntentConfirmPaymentMethodDataAUBECSDebitParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number"`
}

// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
type SetupIntentConfirmPaymentMethodDataAuPayParams struct{}

// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
type SetupIntentConfirmPaymentMethodDataBACSDebitParams struct {
	// Account number of the bank account that the funds will be debited from.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Sort code of the bank account. (e.g., `10-20-30`)
	SortCode *string `form:"sort_code" json:"sort_code,omitempty"`
}

// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
type SetupIntentConfirmPaymentMethodDataBancontactParams struct{}

// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
type SetupIntentConfirmPaymentMethodDataBillieParams struct{}

// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
type SetupIntentConfirmPaymentMethodDataBillingDetailsParams struct {
	// Billing address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Billing phone number (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Taxpayer identification number. Used only for transactions between LATAM buyers and non-LATAM sellers.
	TaxID       *string                                                             `form:"tax_id" json:"tax_id,omitempty"`
	UnsetFields []SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentConfirmPaymentMethodDataBillingDetailsParams.
type SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetField string

const (
	SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetFieldAddress SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetField = "address"
	SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetFieldEmail   SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetField = "email"
	SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetFieldName    SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetField = "name"
	SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetFieldPhone   SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentConfirmPaymentMethodDataBillingDetailsParams) AddUnsetField(field SetupIntentConfirmPaymentMethodDataBillingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
type SetupIntentConfirmPaymentMethodDataBizumParams struct{}

// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
type SetupIntentConfirmPaymentMethodDataBLIKParams struct{}

// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
type SetupIntentConfirmPaymentMethodDataBoletoParams struct {
	// The tax ID of the customer (CPF for individual consumers or CNPJ for businesses consumers)
	TaxID *string `form:"tax_id" json:"tax_id"`
}

// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
type SetupIntentConfirmPaymentMethodDataCarecreditParams struct{}

// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
type SetupIntentConfirmPaymentMethodDataCashAppParams struct{}

// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
type SetupIntentConfirmPaymentMethodDataCryptoParams struct{}

// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
type SetupIntentConfirmPaymentMethodDataCustomerBalanceParams struct{}

// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
type SetupIntentConfirmPaymentMethodDataDbaraiParams struct{}

// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
type SetupIntentConfirmPaymentMethodDataEPSParams struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
type SetupIntentConfirmPaymentMethodDataFPXParams struct {
	// Account holder type for FPX transaction
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// The customer's bank.
	Bank *string `form:"bank" json:"bank"`
}

// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
type SetupIntentConfirmPaymentMethodDataGetflexParams struct{}

// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
type SetupIntentConfirmPaymentMethodDataGiftCardParams struct {
	// The gift card ID to redeem
	GiftCard *string `form:"gift_card" json:"gift_card"`
}

// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
type SetupIntentConfirmPaymentMethodDataGiropayParams struct{}

// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
type SetupIntentConfirmPaymentMethodDataGopayParams struct{}

// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
type SetupIntentConfirmPaymentMethodDataGrabpayParams struct{}

// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
type SetupIntentConfirmPaymentMethodDataIDBankTransferParams struct {
	// Bank where the account is held.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
type SetupIntentConfirmPaymentMethodDataIDEALParams struct {
	// The customer's bank. Only use this parameter for existing customers. Don't use it for new customers.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
type SetupIntentConfirmPaymentMethodDataInteracPresentParams struct{}

// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
type SetupIntentConfirmPaymentMethodDataKakaoPayParams struct{}

// Customer's date of birth
type SetupIntentConfirmPaymentMethodDataKlarnaDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
type SetupIntentConfirmPaymentMethodDataKlarnaParams struct {
	// Customer's date of birth
	DOB *SetupIntentConfirmPaymentMethodDataKlarnaDOBParams `form:"dob" json:"dob,omitempty"`
}

// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
type SetupIntentConfirmPaymentMethodDataKonbiniParams struct{}

// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
type SetupIntentConfirmPaymentMethodDataKrCardParams struct{}

// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
type SetupIntentConfirmPaymentMethodDataLinkParams struct{}

// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
type SetupIntentConfirmPaymentMethodDataMbWayParams struct{}

// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
type SetupIntentConfirmPaymentMethodDataMerpayParams struct{}

// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
type SetupIntentConfirmPaymentMethodDataMobilepayParams struct{}

// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
type SetupIntentConfirmPaymentMethodDataMultibancoParams struct{}

// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
type SetupIntentConfirmPaymentMethodDataNaverPayParams struct {
	// Whether to use Naver Pay points or a card to fund this transaction. If not provided, this defaults to `card`.
	Funding *string `form:"funding" json:"funding,omitempty"`
}

// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
type SetupIntentConfirmPaymentMethodDataNzBankAccountParams struct {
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
type SetupIntentConfirmPaymentMethodDataOXXOParams struct{}

// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
type SetupIntentConfirmPaymentMethodDataP24Params struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
type SetupIntentConfirmPaymentMethodDataPayByBankParams struct{}

// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
type SetupIntentConfirmPaymentMethodDataPaycoParams struct{}

// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
type SetupIntentConfirmPaymentMethodDataPayNowParams struct{}

// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
type SetupIntentConfirmPaymentMethodDataPaypalParams struct{}

// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
type SetupIntentConfirmPaymentMethodDataPaypayParams struct{}

// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
type SetupIntentConfirmPaymentMethodDataPaytoParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number,omitempty"`
	// The PayID alias for the bank account.
	PayID *string `form:"pay_id" json:"pay_id,omitempty"`
}

// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
type SetupIntentConfirmPaymentMethodDataPixParams struct{}

// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
type SetupIntentConfirmPaymentMethodDataPromptPayParams struct{}

// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
type SetupIntentConfirmPaymentMethodDataQrisParams struct{}

// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
type SetupIntentConfirmPaymentMethodDataRadarOptionsParams struct {
	// A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	Session *string `form:"session" json:"session,omitempty"`
}

// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
type SetupIntentConfirmPaymentMethodDataRakutenPayParams struct{}

// Customer's date of birth
type SetupIntentConfirmPaymentMethodDataRechnungDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
type SetupIntentConfirmPaymentMethodDataRechnungParams struct {
	// Customer's date of birth
	DOB *SetupIntentConfirmPaymentMethodDataRechnungDOBParams `form:"dob" json:"dob"`
}

// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
type SetupIntentConfirmPaymentMethodDataRevolutPayParams struct{}

// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
type SetupIntentConfirmPaymentMethodDataSamsungPayParams struct{}

// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
type SetupIntentConfirmPaymentMethodDataSatispayParams struct{}

// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
type SetupIntentConfirmPaymentMethodDataScalapayParams struct{}

// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
type SetupIntentConfirmPaymentMethodDataSEPADebitParams struct {
	// IBAN of the bank account.
	IBAN *string `form:"iban" json:"iban"`
}

// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
type SetupIntentConfirmPaymentMethodDataSequraParams struct{}

// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
type SetupIntentConfirmPaymentMethodDataSezzleParams struct{}

// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
type SetupIntentConfirmPaymentMethodDataShopeepayParams struct{}

// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
type SetupIntentConfirmPaymentMethodDataSofortParams struct {
	// Two-letter ISO code representing the country the bank account is located in.
	Country *string `form:"country" json:"country"`
}

// This hash contains details about the Stripe balance payment method.
type SetupIntentConfirmPaymentMethodDataStripeBalanceParams struct {
	// The connected account ID whose Stripe balance to use as the source of payment
	Account *string `form:"account" json:"account,omitempty"`
}

// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
type SetupIntentConfirmPaymentMethodDataSunbitParams struct{}

// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
type SetupIntentConfirmPaymentMethodDataSwishParams struct{}

// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
type SetupIntentConfirmPaymentMethodDataTamaraParams struct{}

// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
type SetupIntentConfirmPaymentMethodDataTossPayParams struct{}

// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
type SetupIntentConfirmPaymentMethodDataTWINTParams struct{}

// Configuration options for setting up an eMandate
type SetupIntentConfirmPaymentMethodDataUpiMandateOptionsParams struct {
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
type SetupIntentConfirmPaymentMethodDataUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions *SetupIntentConfirmPaymentMethodDataUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// An external token used to create a payment method.
type SetupIntentConfirmPaymentMethodDataUSBankAccountExternalTokenParams struct {
	// The Plaid processor token to use for this bank account.
	PlaidProcessorToken *string `form:"plaid_processor_token" json:"plaid_processor_token,omitempty"`
	// The type of external token.
	Type *string `form:"type" json:"type"`
}

// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
type SetupIntentConfirmPaymentMethodDataUSBankAccountParams struct {
	// Account holder type: individual or company.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// Account number of the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Account type: checkings or savings. Defaults to checking if omitted.
	AccountType *string `form:"account_type" json:"account_type,omitempty"`
	// An external token used to create a payment method.
	ExternalToken *SetupIntentConfirmPaymentMethodDataUSBankAccountExternalTokenParams `form:"external_token" json:"external_token,omitempty"`
	// The ID of a Financial Connections Account to use as a payment method.
	FinancialConnectionsAccount *string `form:"financial_connections_account" json:"financial_connections_account,omitempty"`
	// Routing number of the bank account.
	RoutingNumber *string `form:"routing_number" json:"routing_number,omitempty"`
	// The ID of a bank account [Token](https://docs.stripe.com/api/tokens/object) to use as a payment method.
	Token *string `form:"token" json:"token,omitempty"`
}

// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
type SetupIntentConfirmPaymentMethodDataVippsParams struct{}

// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
type SetupIntentConfirmPaymentMethodDataWeChatPayParams struct{}

// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
type SetupIntentConfirmPaymentMethodDataZipParams struct{}

// When included, this hash creates a PaymentMethod that is set as the [`payment_method`](https://docs.stripe.com/api/setup_intents/object#setup_intent_object-payment_method)
// value in the SetupIntent.
type SetupIntentConfirmPaymentMethodDataParams struct {
	// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
	ACSSDebit *SetupIntentConfirmPaymentMethodDataACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
	AeonPay *SetupIntentConfirmPaymentMethodDataAeonPayParams `form:"aeon_pay" json:"aeon_pay,omitempty"`
	// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
	Affirm *SetupIntentConfirmPaymentMethodDataAffirmParams `form:"affirm" json:"affirm,omitempty"`
	// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
	AfterpayClearpay *SetupIntentConfirmPaymentMethodDataAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
	Alipay *SetupIntentConfirmPaymentMethodDataAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to `unspecified`.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
	Alma *SetupIntentConfirmPaymentMethodDataAlmaParams `form:"alma" json:"alma,omitempty"`
	// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
	AmazonPay *SetupIntentConfirmPaymentMethodDataAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
	AUBECSDebit *SetupIntentConfirmPaymentMethodDataAUBECSDebitParams `form:"au_becs_debit" json:"au_becs_debit,omitempty"`
	// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
	AuPay *SetupIntentConfirmPaymentMethodDataAuPayParams `form:"au_pay" json:"au_pay,omitempty"`
	// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
	BACSDebit *SetupIntentConfirmPaymentMethodDataBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
	Bancontact *SetupIntentConfirmPaymentMethodDataBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
	Billie *SetupIntentConfirmPaymentMethodDataBillieParams `form:"billie" json:"billie,omitempty"`
	// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
	BillingDetails *SetupIntentConfirmPaymentMethodDataBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
	Bizum *SetupIntentConfirmPaymentMethodDataBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
	BLIK *SetupIntentConfirmPaymentMethodDataBLIKParams `form:"blik" json:"blik,omitempty"`
	// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
	Boleto *SetupIntentConfirmPaymentMethodDataBoletoParams `form:"boleto" json:"boleto,omitempty"`
	// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
	Carecredit *SetupIntentConfirmPaymentMethodDataCarecreditParams `form:"carecredit" json:"carecredit,omitempty"`
	// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
	CashApp *SetupIntentConfirmPaymentMethodDataCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
	Crypto *SetupIntentConfirmPaymentMethodDataCryptoParams `form:"crypto" json:"crypto,omitempty"`
	// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
	CustomerBalance *SetupIntentConfirmPaymentMethodDataCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
	Dbarai *SetupIntentConfirmPaymentMethodDataDbaraiParams `form:"dbarai" json:"dbarai,omitempty"`
	// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
	EPS *SetupIntentConfirmPaymentMethodDataEPSParams `form:"eps" json:"eps,omitempty"`
	// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
	FPX *SetupIntentConfirmPaymentMethodDataFPXParams `form:"fpx" json:"fpx,omitempty"`
	// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
	Getflex *SetupIntentConfirmPaymentMethodDataGetflexParams `form:"getflex" json:"getflex,omitempty"`
	// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
	GiftCard *SetupIntentConfirmPaymentMethodDataGiftCardParams `form:"gift_card" json:"gift_card,omitempty"`
	// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
	Giropay *SetupIntentConfirmPaymentMethodDataGiropayParams `form:"giropay" json:"giropay,omitempty"`
	// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
	Gopay *SetupIntentConfirmPaymentMethodDataGopayParams `form:"gopay" json:"gopay,omitempty"`
	// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
	Grabpay *SetupIntentConfirmPaymentMethodDataGrabpayParams `form:"grabpay" json:"grabpay,omitempty"`
	// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
	IDBankTransfer *SetupIntentConfirmPaymentMethodDataIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
	IDEAL *SetupIntentConfirmPaymentMethodDataIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
	InteracPresent *SetupIntentConfirmPaymentMethodDataInteracPresentParams `form:"interac_present" json:"interac_present,omitempty"`
	// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
	KakaoPay *SetupIntentConfirmPaymentMethodDataKakaoPayParams `form:"kakao_pay" json:"kakao_pay,omitempty"`
	// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
	Klarna *SetupIntentConfirmPaymentMethodDataKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
	Konbini *SetupIntentConfirmPaymentMethodDataKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
	KrCard *SetupIntentConfirmPaymentMethodDataKrCardParams `form:"kr_card" json:"kr_card,omitempty"`
	// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
	Link *SetupIntentConfirmPaymentMethodDataLinkParams `form:"link" json:"link,omitempty"`
	// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
	MbWay *SetupIntentConfirmPaymentMethodDataMbWayParams `form:"mb_way" json:"mb_way,omitempty"`
	// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
	Merpay *SetupIntentConfirmPaymentMethodDataMerpayParams `form:"merpay" json:"merpay,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
	Mobilepay *SetupIntentConfirmPaymentMethodDataMobilepayParams `form:"mobilepay" json:"mobilepay,omitempty"`
	// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
	Multibanco *SetupIntentConfirmPaymentMethodDataMultibancoParams `form:"multibanco" json:"multibanco,omitempty"`
	// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
	NaverPay *SetupIntentConfirmPaymentMethodDataNaverPayParams `form:"naver_pay" json:"naver_pay,omitempty"`
	// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
	NzBankAccount *SetupIntentConfirmPaymentMethodDataNzBankAccountParams `form:"nz_bank_account" json:"nz_bank_account,omitempty"`
	// If this is an `oxxo` PaymentMethod, this hash contains details about the OXXO payment method.
	OXXO *SetupIntentConfirmPaymentMethodDataOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
	P24 *SetupIntentConfirmPaymentMethodDataP24Params `form:"p24" json:"p24,omitempty"`
	// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
	PayByBank *SetupIntentConfirmPaymentMethodDataPayByBankParams `form:"pay_by_bank" json:"pay_by_bank,omitempty"`
	// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
	Payco *SetupIntentConfirmPaymentMethodDataPaycoParams `form:"payco" json:"payco,omitempty"`
	// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
	PayNow *SetupIntentConfirmPaymentMethodDataPayNowParams `form:"paynow" json:"paynow,omitempty"`
	// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
	Paypal *SetupIntentConfirmPaymentMethodDataPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
	Paypay *SetupIntentConfirmPaymentMethodDataPaypayParams `form:"paypay" json:"paypay,omitempty"`
	// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
	Payto *SetupIntentConfirmPaymentMethodDataPaytoParams `form:"payto" json:"payto,omitempty"`
	// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
	Pix *SetupIntentConfirmPaymentMethodDataPixParams `form:"pix" json:"pix,omitempty"`
	// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
	PromptPay *SetupIntentConfirmPaymentMethodDataPromptPayParams `form:"promptpay" json:"promptpay,omitempty"`
	// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
	Qris *SetupIntentConfirmPaymentMethodDataQrisParams `form:"qris" json:"qris,omitempty"`
	// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
	RadarOptions *SetupIntentConfirmPaymentMethodDataRadarOptionsParams `form:"radar_options" json:"radar_options,omitempty"`
	// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
	RakutenPay *SetupIntentConfirmPaymentMethodDataRakutenPayParams `form:"rakuten_pay" json:"rakuten_pay,omitempty"`
	// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
	Rechnung *SetupIntentConfirmPaymentMethodDataRechnungParams `form:"rechnung" json:"rechnung,omitempty"`
	// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
	RevolutPay *SetupIntentConfirmPaymentMethodDataRevolutPayParams `form:"revolut_pay" json:"revolut_pay,omitempty"`
	// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
	SamsungPay *SetupIntentConfirmPaymentMethodDataSamsungPayParams `form:"samsung_pay" json:"samsung_pay,omitempty"`
	// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
	Satispay *SetupIntentConfirmPaymentMethodDataSatispayParams `form:"satispay" json:"satispay,omitempty"`
	// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
	Scalapay *SetupIntentConfirmPaymentMethodDataScalapayParams `form:"scalapay" json:"scalapay,omitempty"`
	// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
	SEPADebit *SetupIntentConfirmPaymentMethodDataSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
	Sequra *SetupIntentConfirmPaymentMethodDataSequraParams `form:"sequra" json:"sequra,omitempty"`
	// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
	Sezzle *SetupIntentConfirmPaymentMethodDataSezzleParams `form:"sezzle" json:"sezzle,omitempty"`
	// ID of the SharedPaymentGrantedToken used to confirm this PaymentIntent.
	SharedPaymentGrantedToken *string `form:"shared_payment_granted_token" json:"shared_payment_granted_token,omitempty"`
	// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
	Shopeepay *SetupIntentConfirmPaymentMethodDataShopeepayParams `form:"shopeepay" json:"shopeepay,omitempty"`
	// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
	Sofort *SetupIntentConfirmPaymentMethodDataSofortParams `form:"sofort" json:"sofort,omitempty"`
	// This hash contains details about the Stripe balance payment method.
	StripeBalance *SetupIntentConfirmPaymentMethodDataStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
	Sunbit *SetupIntentConfirmPaymentMethodDataSunbitParams `form:"sunbit" json:"sunbit,omitempty"`
	// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
	Swish *SetupIntentConfirmPaymentMethodDataSwishParams `form:"swish" json:"swish,omitempty"`
	// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
	Tamara *SetupIntentConfirmPaymentMethodDataTamaraParams `form:"tamara" json:"tamara,omitempty"`
	// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
	TossPay *SetupIntentConfirmPaymentMethodDataTossPayParams `form:"toss_pay" json:"toss_pay,omitempty"`
	// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
	TWINT *SetupIntentConfirmPaymentMethodDataTWINTParams `form:"twint" json:"twint,omitempty"`
	// The type of the PaymentMethod. An additional hash is included on the PaymentMethod with a name matching this value. It contains additional information specific to the PaymentMethod type.
	Type *string `form:"type" json:"type"`
	// If this is a `upi` PaymentMethod, this hash contains details about the UPI payment method.
	Upi *SetupIntentConfirmPaymentMethodDataUpiParams `form:"upi" json:"upi,omitempty"`
	// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
	USBankAccount *SetupIntentConfirmPaymentMethodDataUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
	Vipps *SetupIntentConfirmPaymentMethodDataVippsParams `form:"vipps" json:"vipps,omitempty"`
	// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
	WeChatPay *SetupIntentConfirmPaymentMethodDataWeChatPayParams `form:"wechat_pay" json:"wechat_pay,omitempty"`
	// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
	Zip *SetupIntentConfirmPaymentMethodDataZipParams `form:"zip" json:"zip,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SetupIntentConfirmPaymentMethodDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Options to configure Radar.
type SetupIntentConfirmRadarOptionsParams struct {
	// Whether this transaction starts a free trial. Set to `true` for a free trial or `false` otherwise. If omitted, retains the previously set value. If never set, Stripe uses Billing or metadata to determine trial status.
	IsFreeTrial *bool `form:"is_free_trial" json:"is_free_trial,omitempty"`
	// Deprecated. Use `is_free_trial` instead, which takes precedence when both are provided.
	IsFreeTrialTransaction *bool `form:"is_free_trial_transaction" json:"is_free_trial_transaction,omitempty"`
}

// French meal voucher benefit details for this SetupIntent.
type SetupIntentConfirmSetupDetailsBenefitFRMealVoucherParams struct {
	// Whether to enable meal voucher benefit for this setup intent.
	Enabled *string `form:"enabled" json:"enabled,omitempty"`
	// The 14-digit SIRET of the meal voucher acceptor.
	Siret *string `form:"siret" json:"siret,omitempty"`
}

// Benefit details for this SetupIntent
type SetupIntentConfirmSetupDetailsBenefitParams struct {
	// French meal voucher benefit details for this SetupIntent.
	FRMealVoucher *SetupIntentConfirmSetupDetailsBenefitFRMealVoucherParams `form:"fr_meal_voucher" json:"fr_meal_voucher,omitempty"`
	UnsetFields   []SetupIntentConfirmSetupDetailsBenefitParamsUnsetField   `form:"-" json:"-"`
}

// SetupIntentConfirmSetupDetailsBenefitParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentConfirmSetupDetailsBenefitParams.
type SetupIntentConfirmSetupDetailsBenefitParamsUnsetField string

const (
	SetupIntentConfirmSetupDetailsBenefitParamsUnsetFieldFRMealVoucher SetupIntentConfirmSetupDetailsBenefitParamsUnsetField = "fr_meal_voucher"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentConfirmSetupDetailsBenefitParams) AddUnsetField(field SetupIntentConfirmSetupDetailsBenefitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Provides industry-specific information about the SetupIntent.
type SetupIntentConfirmSetupDetailsParams struct {
	// Benefit details for this SetupIntent
	Benefit *SetupIntentConfirmSetupDetailsBenefitParams `form:"benefit" json:"benefit,omitempty"`
	// The ID of the Payment Location for this SetupIntent.
	Location *string `form:"location" json:"location,omitempty"`
}

// Confirm that your customer intends to set up the current or
// provided payment method. For example, you would confirm a SetupIntent
// when a customer hits the “Save” button on a payment method management
// page on your website.
//
// If the selected payment method does not require any additional
// steps from the customer, the SetupIntent will transition to the
// succeeded status.
//
// Otherwise, it will transition to the requires_action status and
// suggest additional actions via next_action. If setup fails,
// the SetupIntent will transition to the
// requires_payment_method status or the canceled status if the
// confirmation limit is reached.
type SetupIntentConfirmParams struct {
	Params `form:"*"`
	// The list of payment method types to allow for this SetupIntent. Stripe will only use methods in this list when determining the payment methods to offer. A list of valid payment method types can be found [here](https://docs.stripe.com/api/payment_methods/object#payment_method_object-type).
	AllowedPaymentMethodTypes []*string `form:"allowed_payment_method_types" json:"allowed_payment_method_types,omitempty"`
	// ID of the ConfirmationToken used to confirm this SetupIntent.
	//
	// If the provided ConfirmationToken contains properties that are also being provided in this request, such as `payment_method`, then the values in this request will take precedence.
	ConfirmationToken *string `form:"confirmation_token" json:"confirmation_token,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand      []*string                     `form:"expand" json:"expand,omitempty"`
	MandateData *SetupIntentMandateDataParams `form:"mandate_data" json:"mandate_data,omitempty"`
	// The ID of a PaymentMethod to attach to this SetupIntent.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// When included, this hash creates a PaymentMethod that is set as the [`payment_method`](https://docs.stripe.com/api/setup_intents/object#setup_intent_object-payment_method)
	// value in the SetupIntent.
	PaymentMethodData *SetupIntentConfirmPaymentMethodDataParams `form:"payment_method_data" json:"payment_method_data,omitempty"`
	// Payment method-specific configuration for this SetupIntent.
	PaymentMethodOptions *SetupIntentPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// Options to configure Radar.
	RadarOptions *SetupIntentConfirmRadarOptionsParams `form:"radar_options" json:"radar_options,omitempty"`
	// The URL to redirect your customer back to after they authenticate on the payment method's app or site.
	// If you'd prefer to redirect to a mobile application, you can alternatively supply an application URI scheme.
	// This parameter is only used for cards and other redirect-based payment methods.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// Provides industry-specific information about the SetupIntent.
	SetupDetails *SetupIntentConfirmSetupDetailsParams `form:"setup_details" json:"setup_details,omitempty"`
	// Set to `true` when confirming server-side and using Stripe.js, iOS, or Android client-side SDKs to handle the next actions.
	UseStripeSDK *bool                                `form:"use_stripe_sdk" json:"use_stripe_sdk,omitempty"`
	UnsetFields  []SetupIntentConfirmParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentConfirmParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentConfirmParams.
type SetupIntentConfirmParamsUnsetField string

const (
	SetupIntentConfirmParamsUnsetFieldMandateData SetupIntentConfirmParamsUnsetField = "mandate_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentConfirmParams) AddUnsetField(field SetupIntentConfirmParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *SetupIntentConfirmParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Verifies microdeposits on a SetupIntent object.
type SetupIntentVerifyMicrodepositsParams struct {
	Params `form:"*"`
	// Two positive integers, in *cents*, equal to the values of the microdeposits sent to the bank account.
	Amounts []*int64 `form:"amounts" json:"amounts,omitempty"`
	// A six-character code starting with SM present in the microdeposit sent to the bank account.
	DescriptorCode *string `form:"descriptor_code" json:"descriptor_code,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SetupIntentVerifyMicrodepositsParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// When you enable this parameter, this SetupIntent accepts payment methods that you enable in the Dashboard and that are compatible with its other parameters.
type SetupIntentCreateAutomaticPaymentMethodsParams struct {
	// Controls whether this SetupIntent will accept redirect-based payment methods.
	//
	// Redirect-based payment methods may require your customer to be redirected to a payment method's app or site for authentication or additional steps. To [confirm](https://docs.stripe.com/api/setup_intents/confirm) this SetupIntent, you may be required to provide a `return_url` to redirect customers back to your site after they authenticate or complete the setup.
	AllowRedirects *string `form:"allow_redirects" json:"allow_redirects,omitempty"`
	// Whether this feature is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// If this is a Mandate accepted offline, this hash contains details about the offline acceptance.
type SetupIntentCreateMandateDataCustomerAcceptanceOfflineParams struct{}

// If this is a Mandate accepted online, this hash contains details about the online acceptance.
type SetupIntentCreateMandateDataCustomerAcceptanceOnlineParams struct {
	// The IP address from which the Mandate was accepted by the customer.
	IPAddress *string `form:"ip_address" json:"ip_address"`
	// The user agent of the browser from which the Mandate was accepted by the customer.
	UserAgent *string `form:"user_agent" json:"user_agent"`
}

// This hash contains details about the customer acceptance of the Mandate.
type SetupIntentCreateMandateDataCustomerAcceptanceParams struct {
	// The time at which the customer accepted the Mandate.
	AcceptedAt *int64 `form:"accepted_at" json:"accepted_at,omitempty"`
	// If this is a Mandate accepted offline, this hash contains details about the offline acceptance.
	Offline *SetupIntentCreateMandateDataCustomerAcceptanceOfflineParams `form:"offline" json:"offline,omitempty"`
	// If this is a Mandate accepted online, this hash contains details about the online acceptance.
	Online *SetupIntentCreateMandateDataCustomerAcceptanceOnlineParams `form:"online" json:"online,omitempty"`
	// The type of customer acceptance information included with the Mandate. One of `online` or `offline`.
	Type *string `form:"type" json:"type"`
}

// This hash contains details about the mandate to create. This parameter can only be used with [`confirm=true`](https://docs.stripe.com/api/setup_intents/create#create_setup_intent-confirm).
type SetupIntentCreateMandateDataParams struct {
	// This hash contains details about the customer acceptance of the Mandate.
	CustomerAcceptance *SetupIntentCreateMandateDataCustomerAcceptanceParams `form:"customer_acceptance" json:"customer_acceptance"`
}

// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
type SetupIntentCreatePaymentMethodDataACSSDebitParams struct {
	// Customer's bank account number.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Institution number of the customer's bank.
	InstitutionNumber *string `form:"institution_number" json:"institution_number"`
	// Transit number of the customer's bank.
	TransitNumber *string `form:"transit_number" json:"transit_number"`
}

// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
type SetupIntentCreatePaymentMethodDataAeonPayParams struct{}

// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
type SetupIntentCreatePaymentMethodDataAffirmParams struct{}

// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
type SetupIntentCreatePaymentMethodDataAfterpayClearpayParams struct{}

// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
type SetupIntentCreatePaymentMethodDataAlipayParams struct{}

// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
type SetupIntentCreatePaymentMethodDataAlmaParams struct{}

// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
type SetupIntentCreatePaymentMethodDataAmazonPayParams struct{}

// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
type SetupIntentCreatePaymentMethodDataAUBECSDebitParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number"`
}

// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
type SetupIntentCreatePaymentMethodDataAuPayParams struct{}

// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
type SetupIntentCreatePaymentMethodDataBACSDebitParams struct {
	// Account number of the bank account that the funds will be debited from.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Sort code of the bank account. (e.g., `10-20-30`)
	SortCode *string `form:"sort_code" json:"sort_code,omitempty"`
}

// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
type SetupIntentCreatePaymentMethodDataBancontactParams struct{}

// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
type SetupIntentCreatePaymentMethodDataBillieParams struct{}

// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
type SetupIntentCreatePaymentMethodDataBillingDetailsParams struct {
	// Billing address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Billing phone number (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Taxpayer identification number. Used only for transactions between LATAM buyers and non-LATAM sellers.
	TaxID       *string                                                            `form:"tax_id" json:"tax_id,omitempty"`
	UnsetFields []SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreatePaymentMethodDataBillingDetailsParams.
type SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetField string

const (
	SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetFieldAddress SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetField = "address"
	SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetFieldEmail   SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetField = "email"
	SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetFieldName    SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetField = "name"
	SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetFieldPhone   SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreatePaymentMethodDataBillingDetailsParams) AddUnsetField(field SetupIntentCreatePaymentMethodDataBillingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
type SetupIntentCreatePaymentMethodDataBizumParams struct{}

// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
type SetupIntentCreatePaymentMethodDataBLIKParams struct{}

// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
type SetupIntentCreatePaymentMethodDataBoletoParams struct {
	// The tax ID of the customer (CPF for individual consumers or CNPJ for businesses consumers)
	TaxID *string `form:"tax_id" json:"tax_id"`
}

// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
type SetupIntentCreatePaymentMethodDataCarecreditParams struct{}

// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
type SetupIntentCreatePaymentMethodDataCashAppParams struct{}

// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
type SetupIntentCreatePaymentMethodDataCryptoParams struct{}

// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
type SetupIntentCreatePaymentMethodDataCustomerBalanceParams struct{}

// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
type SetupIntentCreatePaymentMethodDataDbaraiParams struct{}

// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
type SetupIntentCreatePaymentMethodDataEPSParams struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
type SetupIntentCreatePaymentMethodDataFPXParams struct {
	// Account holder type for FPX transaction
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// The customer's bank.
	Bank *string `form:"bank" json:"bank"`
}

// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
type SetupIntentCreatePaymentMethodDataGetflexParams struct{}

// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
type SetupIntentCreatePaymentMethodDataGiftCardParams struct {
	// The gift card ID to redeem
	GiftCard *string `form:"gift_card" json:"gift_card"`
}

// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
type SetupIntentCreatePaymentMethodDataGiropayParams struct{}

// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
type SetupIntentCreatePaymentMethodDataGopayParams struct{}

// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
type SetupIntentCreatePaymentMethodDataGrabpayParams struct{}

// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
type SetupIntentCreatePaymentMethodDataIDBankTransferParams struct {
	// Bank where the account is held.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
type SetupIntentCreatePaymentMethodDataIDEALParams struct {
	// The customer's bank. Only use this parameter for existing customers. Don't use it for new customers.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
type SetupIntentCreatePaymentMethodDataInteracPresentParams struct{}

// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
type SetupIntentCreatePaymentMethodDataKakaoPayParams struct{}

// Customer's date of birth
type SetupIntentCreatePaymentMethodDataKlarnaDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
type SetupIntentCreatePaymentMethodDataKlarnaParams struct {
	// Customer's date of birth
	DOB *SetupIntentCreatePaymentMethodDataKlarnaDOBParams `form:"dob" json:"dob,omitempty"`
}

// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
type SetupIntentCreatePaymentMethodDataKonbiniParams struct{}

// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
type SetupIntentCreatePaymentMethodDataKrCardParams struct{}

// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
type SetupIntentCreatePaymentMethodDataLinkParams struct{}

// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
type SetupIntentCreatePaymentMethodDataMbWayParams struct{}

// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
type SetupIntentCreatePaymentMethodDataMerpayParams struct{}

// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
type SetupIntentCreatePaymentMethodDataMobilepayParams struct{}

// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
type SetupIntentCreatePaymentMethodDataMultibancoParams struct{}

// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
type SetupIntentCreatePaymentMethodDataNaverPayParams struct {
	// Whether to use Naver Pay points or a card to fund this transaction. If not provided, this defaults to `card`.
	Funding *string `form:"funding" json:"funding,omitempty"`
}

// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
type SetupIntentCreatePaymentMethodDataNzBankAccountParams struct {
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
type SetupIntentCreatePaymentMethodDataOXXOParams struct{}

// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
type SetupIntentCreatePaymentMethodDataP24Params struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
type SetupIntentCreatePaymentMethodDataPayByBankParams struct{}

// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
type SetupIntentCreatePaymentMethodDataPaycoParams struct{}

// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
type SetupIntentCreatePaymentMethodDataPayNowParams struct{}

// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
type SetupIntentCreatePaymentMethodDataPaypalParams struct{}

// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
type SetupIntentCreatePaymentMethodDataPaypayParams struct{}

// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
type SetupIntentCreatePaymentMethodDataPaytoParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number,omitempty"`
	// The PayID alias for the bank account.
	PayID *string `form:"pay_id" json:"pay_id,omitempty"`
}

// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
type SetupIntentCreatePaymentMethodDataPixParams struct{}

// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
type SetupIntentCreatePaymentMethodDataPromptPayParams struct{}

// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
type SetupIntentCreatePaymentMethodDataQrisParams struct{}

// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
type SetupIntentCreatePaymentMethodDataRadarOptionsParams struct {
	// A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	Session *string `form:"session" json:"session,omitempty"`
}

// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
type SetupIntentCreatePaymentMethodDataRakutenPayParams struct{}

// Customer's date of birth
type SetupIntentCreatePaymentMethodDataRechnungDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
type SetupIntentCreatePaymentMethodDataRechnungParams struct {
	// Customer's date of birth
	DOB *SetupIntentCreatePaymentMethodDataRechnungDOBParams `form:"dob" json:"dob"`
}

// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
type SetupIntentCreatePaymentMethodDataRevolutPayParams struct{}

// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
type SetupIntentCreatePaymentMethodDataSamsungPayParams struct{}

// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
type SetupIntentCreatePaymentMethodDataSatispayParams struct{}

// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
type SetupIntentCreatePaymentMethodDataScalapayParams struct{}

// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
type SetupIntentCreatePaymentMethodDataSEPADebitParams struct {
	// IBAN of the bank account.
	IBAN *string `form:"iban" json:"iban"`
}

// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
type SetupIntentCreatePaymentMethodDataSequraParams struct{}

// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
type SetupIntentCreatePaymentMethodDataSezzleParams struct{}

// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
type SetupIntentCreatePaymentMethodDataShopeepayParams struct{}

// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
type SetupIntentCreatePaymentMethodDataSofortParams struct {
	// Two-letter ISO code representing the country the bank account is located in.
	Country *string `form:"country" json:"country"`
}

// This hash contains details about the Stripe balance payment method.
type SetupIntentCreatePaymentMethodDataStripeBalanceParams struct {
	// The connected account ID whose Stripe balance to use as the source of payment
	Account *string `form:"account" json:"account,omitempty"`
}

// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
type SetupIntentCreatePaymentMethodDataSunbitParams struct{}

// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
type SetupIntentCreatePaymentMethodDataSwishParams struct{}

// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
type SetupIntentCreatePaymentMethodDataTamaraParams struct{}

// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
type SetupIntentCreatePaymentMethodDataTossPayParams struct{}

// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
type SetupIntentCreatePaymentMethodDataTWINTParams struct{}

// Configuration options for setting up an eMandate
type SetupIntentCreatePaymentMethodDataUpiMandateOptionsParams struct {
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
type SetupIntentCreatePaymentMethodDataUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions *SetupIntentCreatePaymentMethodDataUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// An external token used to create a payment method.
type SetupIntentCreatePaymentMethodDataUSBankAccountExternalTokenParams struct {
	// The Plaid processor token to use for this bank account.
	PlaidProcessorToken *string `form:"plaid_processor_token" json:"plaid_processor_token,omitempty"`
	// The type of external token.
	Type *string `form:"type" json:"type"`
}

// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
type SetupIntentCreatePaymentMethodDataUSBankAccountParams struct {
	// Account holder type: individual or company.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// Account number of the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Account type: checkings or savings. Defaults to checking if omitted.
	AccountType *string `form:"account_type" json:"account_type,omitempty"`
	// An external token used to create a payment method.
	ExternalToken *SetupIntentCreatePaymentMethodDataUSBankAccountExternalTokenParams `form:"external_token" json:"external_token,omitempty"`
	// The ID of a Financial Connections Account to use as a payment method.
	FinancialConnectionsAccount *string `form:"financial_connections_account" json:"financial_connections_account,omitempty"`
	// Routing number of the bank account.
	RoutingNumber *string `form:"routing_number" json:"routing_number,omitempty"`
	// The ID of a bank account [Token](https://docs.stripe.com/api/tokens/object) to use as a payment method.
	Token *string `form:"token" json:"token,omitempty"`
}

// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
type SetupIntentCreatePaymentMethodDataVippsParams struct{}

// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
type SetupIntentCreatePaymentMethodDataWeChatPayParams struct{}

// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
type SetupIntentCreatePaymentMethodDataZipParams struct{}

// When included, this hash creates a PaymentMethod that is set as the [`payment_method`](https://docs.stripe.com/api/setup_intents/object#setup_intent_object-payment_method)
// value in the SetupIntent.
type SetupIntentCreatePaymentMethodDataParams struct {
	// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
	ACSSDebit *SetupIntentCreatePaymentMethodDataACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
	AeonPay *SetupIntentCreatePaymentMethodDataAeonPayParams `form:"aeon_pay" json:"aeon_pay,omitempty"`
	// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
	Affirm *SetupIntentCreatePaymentMethodDataAffirmParams `form:"affirm" json:"affirm,omitempty"`
	// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
	AfterpayClearpay *SetupIntentCreatePaymentMethodDataAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
	Alipay *SetupIntentCreatePaymentMethodDataAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to `unspecified`.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
	Alma *SetupIntentCreatePaymentMethodDataAlmaParams `form:"alma" json:"alma,omitempty"`
	// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
	AmazonPay *SetupIntentCreatePaymentMethodDataAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
	AUBECSDebit *SetupIntentCreatePaymentMethodDataAUBECSDebitParams `form:"au_becs_debit" json:"au_becs_debit,omitempty"`
	// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
	AuPay *SetupIntentCreatePaymentMethodDataAuPayParams `form:"au_pay" json:"au_pay,omitempty"`
	// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
	BACSDebit *SetupIntentCreatePaymentMethodDataBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
	Bancontact *SetupIntentCreatePaymentMethodDataBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
	Billie *SetupIntentCreatePaymentMethodDataBillieParams `form:"billie" json:"billie,omitempty"`
	// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
	BillingDetails *SetupIntentCreatePaymentMethodDataBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
	Bizum *SetupIntentCreatePaymentMethodDataBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
	BLIK *SetupIntentCreatePaymentMethodDataBLIKParams `form:"blik" json:"blik,omitempty"`
	// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
	Boleto *SetupIntentCreatePaymentMethodDataBoletoParams `form:"boleto" json:"boleto,omitempty"`
	// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
	Carecredit *SetupIntentCreatePaymentMethodDataCarecreditParams `form:"carecredit" json:"carecredit,omitempty"`
	// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
	CashApp *SetupIntentCreatePaymentMethodDataCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
	Crypto *SetupIntentCreatePaymentMethodDataCryptoParams `form:"crypto" json:"crypto,omitempty"`
	// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
	CustomerBalance *SetupIntentCreatePaymentMethodDataCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
	Dbarai *SetupIntentCreatePaymentMethodDataDbaraiParams `form:"dbarai" json:"dbarai,omitempty"`
	// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
	EPS *SetupIntentCreatePaymentMethodDataEPSParams `form:"eps" json:"eps,omitempty"`
	// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
	FPX *SetupIntentCreatePaymentMethodDataFPXParams `form:"fpx" json:"fpx,omitempty"`
	// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
	Getflex *SetupIntentCreatePaymentMethodDataGetflexParams `form:"getflex" json:"getflex,omitempty"`
	// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
	GiftCard *SetupIntentCreatePaymentMethodDataGiftCardParams `form:"gift_card" json:"gift_card,omitempty"`
	// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
	Giropay *SetupIntentCreatePaymentMethodDataGiropayParams `form:"giropay" json:"giropay,omitempty"`
	// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
	Gopay *SetupIntentCreatePaymentMethodDataGopayParams `form:"gopay" json:"gopay,omitempty"`
	// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
	Grabpay *SetupIntentCreatePaymentMethodDataGrabpayParams `form:"grabpay" json:"grabpay,omitempty"`
	// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
	IDBankTransfer *SetupIntentCreatePaymentMethodDataIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
	IDEAL *SetupIntentCreatePaymentMethodDataIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
	InteracPresent *SetupIntentCreatePaymentMethodDataInteracPresentParams `form:"interac_present" json:"interac_present,omitempty"`
	// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
	KakaoPay *SetupIntentCreatePaymentMethodDataKakaoPayParams `form:"kakao_pay" json:"kakao_pay,omitempty"`
	// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
	Klarna *SetupIntentCreatePaymentMethodDataKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
	Konbini *SetupIntentCreatePaymentMethodDataKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
	KrCard *SetupIntentCreatePaymentMethodDataKrCardParams `form:"kr_card" json:"kr_card,omitempty"`
	// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
	Link *SetupIntentCreatePaymentMethodDataLinkParams `form:"link" json:"link,omitempty"`
	// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
	MbWay *SetupIntentCreatePaymentMethodDataMbWayParams `form:"mb_way" json:"mb_way,omitempty"`
	// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
	Merpay *SetupIntentCreatePaymentMethodDataMerpayParams `form:"merpay" json:"merpay,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
	Mobilepay *SetupIntentCreatePaymentMethodDataMobilepayParams `form:"mobilepay" json:"mobilepay,omitempty"`
	// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
	Multibanco *SetupIntentCreatePaymentMethodDataMultibancoParams `form:"multibanco" json:"multibanco,omitempty"`
	// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
	NaverPay *SetupIntentCreatePaymentMethodDataNaverPayParams `form:"naver_pay" json:"naver_pay,omitempty"`
	// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
	NzBankAccount *SetupIntentCreatePaymentMethodDataNzBankAccountParams `form:"nz_bank_account" json:"nz_bank_account,omitempty"`
	// If this is an `oxxo` PaymentMethod, this hash contains details about the OXXO payment method.
	OXXO *SetupIntentCreatePaymentMethodDataOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
	P24 *SetupIntentCreatePaymentMethodDataP24Params `form:"p24" json:"p24,omitempty"`
	// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
	PayByBank *SetupIntentCreatePaymentMethodDataPayByBankParams `form:"pay_by_bank" json:"pay_by_bank,omitempty"`
	// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
	Payco *SetupIntentCreatePaymentMethodDataPaycoParams `form:"payco" json:"payco,omitempty"`
	// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
	PayNow *SetupIntentCreatePaymentMethodDataPayNowParams `form:"paynow" json:"paynow,omitempty"`
	// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
	Paypal *SetupIntentCreatePaymentMethodDataPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
	Paypay *SetupIntentCreatePaymentMethodDataPaypayParams `form:"paypay" json:"paypay,omitempty"`
	// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
	Payto *SetupIntentCreatePaymentMethodDataPaytoParams `form:"payto" json:"payto,omitempty"`
	// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
	Pix *SetupIntentCreatePaymentMethodDataPixParams `form:"pix" json:"pix,omitempty"`
	// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
	PromptPay *SetupIntentCreatePaymentMethodDataPromptPayParams `form:"promptpay" json:"promptpay,omitempty"`
	// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
	Qris *SetupIntentCreatePaymentMethodDataQrisParams `form:"qris" json:"qris,omitempty"`
	// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
	RadarOptions *SetupIntentCreatePaymentMethodDataRadarOptionsParams `form:"radar_options" json:"radar_options,omitempty"`
	// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
	RakutenPay *SetupIntentCreatePaymentMethodDataRakutenPayParams `form:"rakuten_pay" json:"rakuten_pay,omitempty"`
	// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
	Rechnung *SetupIntentCreatePaymentMethodDataRechnungParams `form:"rechnung" json:"rechnung,omitempty"`
	// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
	RevolutPay *SetupIntentCreatePaymentMethodDataRevolutPayParams `form:"revolut_pay" json:"revolut_pay,omitempty"`
	// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
	SamsungPay *SetupIntentCreatePaymentMethodDataSamsungPayParams `form:"samsung_pay" json:"samsung_pay,omitempty"`
	// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
	Satispay *SetupIntentCreatePaymentMethodDataSatispayParams `form:"satispay" json:"satispay,omitempty"`
	// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
	Scalapay *SetupIntentCreatePaymentMethodDataScalapayParams `form:"scalapay" json:"scalapay,omitempty"`
	// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
	SEPADebit *SetupIntentCreatePaymentMethodDataSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
	Sequra *SetupIntentCreatePaymentMethodDataSequraParams `form:"sequra" json:"sequra,omitempty"`
	// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
	Sezzle *SetupIntentCreatePaymentMethodDataSezzleParams `form:"sezzle" json:"sezzle,omitempty"`
	// ID of the SharedPaymentGrantedToken used to confirm this PaymentIntent.
	SharedPaymentGrantedToken *string `form:"shared_payment_granted_token" json:"shared_payment_granted_token,omitempty"`
	// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
	Shopeepay *SetupIntentCreatePaymentMethodDataShopeepayParams `form:"shopeepay" json:"shopeepay,omitempty"`
	// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
	Sofort *SetupIntentCreatePaymentMethodDataSofortParams `form:"sofort" json:"sofort,omitempty"`
	// This hash contains details about the Stripe balance payment method.
	StripeBalance *SetupIntentCreatePaymentMethodDataStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
	Sunbit *SetupIntentCreatePaymentMethodDataSunbitParams `form:"sunbit" json:"sunbit,omitempty"`
	// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
	Swish *SetupIntentCreatePaymentMethodDataSwishParams `form:"swish" json:"swish,omitempty"`
	// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
	Tamara *SetupIntentCreatePaymentMethodDataTamaraParams `form:"tamara" json:"tamara,omitempty"`
	// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
	TossPay *SetupIntentCreatePaymentMethodDataTossPayParams `form:"toss_pay" json:"toss_pay,omitempty"`
	// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
	TWINT *SetupIntentCreatePaymentMethodDataTWINTParams `form:"twint" json:"twint,omitempty"`
	// The type of the PaymentMethod. An additional hash is included on the PaymentMethod with a name matching this value. It contains additional information specific to the PaymentMethod type.
	Type *string `form:"type" json:"type"`
	// If this is a `upi` PaymentMethod, this hash contains details about the UPI payment method.
	Upi *SetupIntentCreatePaymentMethodDataUpiParams `form:"upi" json:"upi,omitempty"`
	// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
	USBankAccount *SetupIntentCreatePaymentMethodDataUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
	Vipps *SetupIntentCreatePaymentMethodDataVippsParams `form:"vipps" json:"vipps,omitempty"`
	// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
	WeChatPay *SetupIntentCreatePaymentMethodDataWeChatPayParams `form:"wechat_pay" json:"wechat_pay,omitempty"`
	// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
	Zip *SetupIntentCreatePaymentMethodDataZipParams `form:"zip" json:"zip,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SetupIntentCreatePaymentMethodDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Additional fields for Mandate creation
type SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// A URL for custom mandate text to render during confirmation step.
	// The URL will be rendered with additional GET parameters `payment_intent` and `payment_intent_client_secret` when confirming a Payment Intent,
	// or `setup_intent` and `setup_intent_client_secret` when confirming a Setup Intent.
	CustomMandateURL *string `form:"custom_mandate_url" json:"custom_mandate_url,omitempty"`
	// List of Stripe products where this mandate can be selected automatically.
	DefaultFor []*string `form:"default_for" json:"default_for,omitempty"`
	// Description of the mandate interval. Only required if 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription *string `form:"interval_description" json:"interval_description,omitempty"`
	// Payment schedule for the mandate.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Transaction type of the mandate.
	TransactionType *string                                                                        `form:"transaction_type" json:"transaction_type,omitempty"`
	UnsetFields     []SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParams.
type SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField string

const (
	SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetFieldCustomMandateURL SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField = "custom_mandate_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParams) AddUnsetField(field SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `acss_debit` SetupIntent, this sub-hash contains details about the ACSS Debit payment method options.
type SetupIntentCreatePaymentMethodOptionsACSSDebitParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions *SetupIntentCreatePaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If this is a `amazon_pay` SetupIntent, this sub-hash contains details about the AmazonPay payment method options.
type SetupIntentCreatePaymentMethodOptionsAmazonPayParams struct{}

// Additional fields for Financial Connections session creation.
type SetupIntentCreatePaymentMethodOptionsBACSDebitFinancialConnectionsParams struct {
	// For webview integrations only. Upon completing OAuth login in the native browser, the user will be redirected to this URL to return to your app.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// Additional fields for Mandate creation
type SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'DDIC' or 'STRIPE'.
	ReferencePrefix *string                                                                        `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParams.
type SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField string

const (
	SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetFieldReferencePrefix SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParams) AddUnsetField(field SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `bacs_debit` SetupIntent, this sub-hash contains details about the Bacs Debit payment method options.
type SetupIntentCreatePaymentMethodOptionsBACSDebitParams struct {
	// Additional fields for Financial Connections session creation.
	FinancialConnections *SetupIntentCreatePaymentMethodOptionsBACSDebitFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions     *SetupIntentCreatePaymentMethodOptionsBACSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	VerificationMethod *string                                                             `form:"verification_method" json:"verification_method,omitempty"`
}

// If this is a `bizum` SetupIntent, this sub-hash contains details about the Bizum payment method options.
type SetupIntentCreatePaymentMethodOptionsBizumParams struct{}

// Details of the BLIK mandate
type SetupIntentCreatePaymentMethodOptionsBLIKMandateOptionsParams struct {
	// Expiry date of the mandate.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
}

// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
type SetupIntentCreatePaymentMethodOptionsBLIKParams struct {
	// The 6-digit BLIK code that a customer has generated using their banking application. Can only be set on confirmation.
	Code *string `form:"code" json:"code,omitempty"`
	// Details of the BLIK mandate
	MandateOptions *SetupIntentCreatePaymentMethodOptionsBLIKMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate for cards issued in India.
type SetupIntentCreatePaymentMethodOptionsCardMandateOptionsParams struct {
	// Amount to be charged for future payments, specified in the presentment currency.
	Amount *int64 `form:"amount" json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type"`
	// Currency in which future payments will be charged. Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
	// Specifies payment frequency. One of `day`, `week`, `month`, `year`, or `sporadic`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between payments. For example, `interval=month` and `interval_count=3` indicates one payment every three months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks). This parameter is optional when `interval=sporadic`.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Unique identifier for the mandate or subscription.
	Reference *string `form:"reference" json:"reference"`
	// Start date of the mandate or subscription. Start date should not be lesser than yesterday.
	StartDate *int64 `form:"start_date" json:"start_date"`
	// Specifies the type of mandates supported. Possible values are `india`.
	SupportedTypes []*string `form:"supported_types" json:"supported_types,omitempty"`
}

// Network Token specific transaction options.
type SetupIntentCreatePaymentMethodOptionsCardNetworkTokenParams struct {
	// The cryptogram, also known as the "token authentication verification value" (TAVV).
	// This value is base64-encoded and is retrieved from your Token Service
	// Provider.
	Cryptogram *string `form:"cryptogram" json:"cryptogram,omitempty"`
	// The dynamic CVC (dCVC) for an externally provisioned American Express or
	// Discover network token. This is a 3 to 6 digit one-time value retrieved from
	// your Token Service Provider, and is the credential those networks use in
	// place of a cryptogram. It is not the card's CVC.
	DynamicCVC *string `form:"dynamic_cvc" json:"dynamic_cvc,omitempty"`
	// The Electronic Commerce Indicator (ECI) is returned by your Token Service
	// Provider along with a cryptogram for some networks. Please note that if
	// used alongside 3-D Secure, this ECI should still be the ECI returned by
	// your Token Service Provider.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
}

// Cartes Bancaires-specific 3DS fields.
type SetupIntentCreatePaymentMethodOptionsCardThreeDSecureNetworkOptionsCartesBancairesParams struct {
	// The cryptogram calculation algorithm used by the card Issuer's ACS
	// to calculate the Authentication cryptogram. Also known as `cavvAlgorithm`.
	// messageExtension: CB-AVALGO
	CbAvalgo *string `form:"cb_avalgo" json:"cb_avalgo"`
	// The exemption indicator returned from Cartes Bancaires in the ARes.
	// message extension: CB-EXEMPTION; string (4 characters)
	// This is a 3 byte bitmap (low significant byte first and most significant
	// bit first) that has been Base64 encoded
	CbExemption *string `form:"cb_exemption" json:"cb_exemption,omitempty"`
	// The risk score returned from Cartes Bancaires in the ARes.
	// message extension: CB-SCORE; numeric value 0-99
	CbScore *int64 `form:"cb_score" json:"cb_score,omitempty"`
}

// Network specific 3DS fields. Network specific arguments require an
// explicit card brand choice. The parameter `payment_method_options.card.network“
// must be populated accordingly
type SetupIntentCreatePaymentMethodOptionsCardThreeDSecureNetworkOptionsParams struct {
	// Cartes Bancaires-specific 3DS fields.
	CartesBancaires *SetupIntentCreatePaymentMethodOptionsCardThreeDSecureNetworkOptionsCartesBancairesParams `form:"cartes_bancaires" json:"cartes_bancaires,omitempty"`
}

// If 3D Secure authentication was performed with a third-party provider,
// the authentication details to use for this setup.
type SetupIntentCreatePaymentMethodOptionsCardThreeDSecureParams struct {
	// The `transStatus` returned from the card Issuer's ACS in the ARes.
	AresTransStatus *string `form:"ares_trans_status" json:"ares_trans_status,omitempty"`
	// The cryptogram, also known as the "authentication value" (AAV, CAVV or
	// AEVV). This value is 20 bytes, base64-encoded into a 28-character string.
	// (Most 3D Secure providers will return the base64-encoded version, which
	// is what you should specify here.)
	Cryptogram *string `form:"cryptogram" json:"cryptogram,omitempty"`
	// The Electronic Commerce Indicator (ECI) is returned by your 3D Secure
	// provider and indicates what degree of authentication was performed.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// Network specific 3DS fields. Network specific arguments require an
	// explicit card brand choice. The parameter `payment_method_options.card.network``
	// must be populated accordingly
	NetworkOptions *SetupIntentCreatePaymentMethodOptionsCardThreeDSecureNetworkOptionsParams `form:"network_options" json:"network_options,omitempty"`
	// The challenge indicator (`threeDSRequestorChallengeInd`) which was requested in the
	// AReq sent to the card Issuer's ACS. A string containing 2 digits from 01-99.
	RequestorChallengeIndicator *string `form:"requestor_challenge_indicator" json:"requestor_challenge_indicator,omitempty"`
	// For 3D Secure 1, the XID. For 3D Secure 2, the Directory Server
	// Transaction ID (dsTransID).
	TransactionID *string `form:"transaction_id" json:"transaction_id,omitempty"`
	// The version of 3D Secure that was performed.
	Version *string `form:"version" json:"version,omitempty"`
}

// Configuration for any card setup attempted on this SetupIntent.
type SetupIntentCreatePaymentMethodOptionsCardParams struct {
	// Configuration options for setting up an eMandate for cards issued in India.
	MandateOptions *SetupIntentCreatePaymentMethodOptionsCardMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// When specified, this parameter signals that a card has been collected
	// as MOTO (Mail Order Telephone Order) and thus out of scope for SCA. This
	// parameter can only be provided during confirmation.
	MOTO *bool `form:"moto" json:"moto,omitempty"`
	// Selected network to process this SetupIntent on. Depends on the available networks of the card attached to the SetupIntent. Can be only set confirm-time.
	Network *string `form:"network" json:"network,omitempty"`
	// Network Token specific transaction options.
	NetworkToken *SetupIntentCreatePaymentMethodOptionsCardNetworkTokenParams `form:"network_token" json:"network_token,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. If not provided, this value defaults to `automatic`. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
	// Set to indicate the future transaction type usage for the card being set up.
	SetupCredentialUsage *string `form:"setup_credential_usage" json:"setup_credential_usage,omitempty"`
	// If 3D Secure authentication was performed with a third-party provider,
	// the authentication details to use for this setup.
	ThreeDSecure *SetupIntentCreatePaymentMethodOptionsCardThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
}

// If this is a `card_present` PaymentMethod, this sub-hash contains details about the card-present payment method options.
type SetupIntentCreatePaymentMethodOptionsCardPresentParams struct{}

// On-demand details if setting up a payment method for on-demand payments.
type SetupIntentCreatePaymentMethodOptionsKlarnaOnDemandParams struct {
	// Your average amount value. You can use a value across your customer base, or segment based on customer type, country, etc.
	AverageAmount *int64 `form:"average_amount" json:"average_amount,omitempty"`
	// The maximum value you may charge a customer per purchase. You can use a value across your customer base, or segment based on customer type, country, etc.
	MaximumAmount *int64 `form:"maximum_amount" json:"maximum_amount,omitempty"`
	// The lowest or minimum value you may charge a customer per purchase. You can use a value across your customer base, or segment based on customer type, country, etc.
	MinimumAmount *int64 `form:"minimum_amount" json:"minimum_amount,omitempty"`
	// Interval at which the customer is making purchases
	PurchaseInterval *string `form:"purchase_interval" json:"purchase_interval,omitempty"`
	// The number of `purchase_interval` between charges
	PurchaseIntervalCount *int64 `form:"purchase_interval_count" json:"purchase_interval_count,omitempty"`
}

// Describes the upcoming charge for this subscription.
type SetupIntentCreatePaymentMethodOptionsKlarnaSubscriptionNextBillingParams struct {
	// The amount of the next charge for the subscription.
	Amount *int64 `form:"amount" json:"amount"`
	// The date of the next charge for the subscription in YYYY-MM-DD format.
	Date *string `form:"date" json:"date"`
}

// Subscription details if setting up or charging a subscription
type SetupIntentCreatePaymentMethodOptionsKlarnaSubscriptionParams struct {
	// Unit of time between subscription charges.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals (specified in the `interval` attribute) between subscription charges. For example, `interval=month` and `interval_count=3` charges every 3 months.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Name for subscription.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes the upcoming charge for this subscription.
	NextBilling *SetupIntentCreatePaymentMethodOptionsKlarnaSubscriptionNextBillingParams `form:"next_billing" json:"next_billing"`
	// A non-customer-facing reference to correlate subscription charges in the Klarna app. Use a value that persists across subscription charges.
	Reference *string `form:"reference" json:"reference"`
}

// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method options.
type SetupIntentCreatePaymentMethodOptionsKlarnaParams struct {
	// The currency of the SetupIntent. Three letter ISO currency code.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// On-demand details if setting up a payment method for on-demand payments.
	OnDemand *SetupIntentCreatePaymentMethodOptionsKlarnaOnDemandParams `form:"on_demand" json:"on_demand,omitempty"`
	// Preferred language of the Klarna authorization page that the customer is redirected to
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// Subscription details if setting up or charging a subscription
	Subscriptions []*SetupIntentCreatePaymentMethodOptionsKlarnaSubscriptionParams `form:"subscriptions" json:"subscriptions,omitempty"`
	UnsetFields   []SetupIntentCreatePaymentMethodOptionsKlarnaParamsUnsetField    `form:"-" json:"-"`
}

// SetupIntentCreatePaymentMethodOptionsKlarnaParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreatePaymentMethodOptionsKlarnaParams.
type SetupIntentCreatePaymentMethodOptionsKlarnaParamsUnsetField string

const (
	SetupIntentCreatePaymentMethodOptionsKlarnaParamsUnsetFieldSubscriptions SetupIntentCreatePaymentMethodOptionsKlarnaParamsUnsetField = "subscriptions"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreatePaymentMethodOptionsKlarnaParams) AddUnsetField(field SetupIntentCreatePaymentMethodOptionsKlarnaParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `link` PaymentMethod, this sub-hash contains details about the Link payment method options (Link is also known as Onelink in the UK).
type SetupIntentCreatePaymentMethodOptionsLinkParams struct {
	// [Deprecated] This is a legacy parameter that no longer has any function.
	// Deprecated:
	PersistentToken *string `form:"persistent_token" json:"persistent_token,omitempty"`
}

// If this is a `paypal` PaymentMethod, this sub-hash contains details about the PayPal payment method options.
type SetupIntentCreatePaymentMethodOptionsPaypalParams struct {
	// The PayPal Billing Agreement ID (BAID). This is an ID generated by PayPal which represents the mandate between the merchant and the customer.
	BillingAgreementID *string `form:"billing_agreement_id" json:"billing_agreement_id,omitempty"`
	Currency           *string `form:"currency" json:"currency,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers []*string `form:"subsellers" json:"subsellers,omitempty"`
}

// Additional fields for Mandate creation.
type SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParams struct {
	// Amount that will be collected. It is required when `amount_type` is `fixed`.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Date, in YYYY-MM-DD format, after which payments will not be collected. Defaults to no end date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// The periodicity at which payments will be collected. Defaults to `adhoc`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// The number of payments that will be made during a payment period. Defaults to 1 except for when `payment_schedule` is `adhoc`. In that case, it defaults to no limit.
	PaymentsPerPeriod *int64 `form:"payments_per_period" json:"payments_per_period,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
	// Date, in YYYY-MM-DD format, from which payments will be collected. Defaults to confirmation time.
	StartDate   *string                                                                    `form:"start_date" json:"start_date,omitempty"`
	UnsetFields []SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParams.
type SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField string

const (
	SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmount            SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount"
	SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmountType        SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount_type"
	SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldEndDate           SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "end_date"
	SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentSchedule   SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payment_schedule"
	SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentsPerPeriod SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payments_per_period"
	SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPurpose           SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "purpose"
	SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldStartDate         SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "start_date"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParams) AddUnsetField(field SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `payto` SetupIntent, this sub-hash contains details about the PayTo payment method options.
type SetupIntentCreatePaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation.
	MandateOptions *SetupIntentCreatePaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for mandate creation.
type SetupIntentCreatePaymentMethodOptionsPixMandateOptionsParams struct {
	// Amount to be charged for future payments. Required when `amount_type=fixed`. If not provided for `amount_type=maximum`, defaults to 40000.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// Type of amount. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Only `brl` is supported currently.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged. Defaults to `monthly`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Subscription name displayed to buyers in their bank app. Defaults to the displayable business name.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Start date of the mandate, in `YYYY-MM-DD`. Start date should be at least 3 days in the future. Defaults to 3 days after the current date.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// If this is a `pix` SetupIntent, this sub-hash contains details about the Pix payment method options.
type SetupIntentCreatePaymentMethodOptionsPixParams struct {
	// Additional fields for mandate creation.
	MandateOptions *SetupIntentCreatePaymentMethodOptionsPixMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for Mandate creation
type SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix *string                                                                        `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParams.
type SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField string

const (
	SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetFieldReferencePrefix SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParams) AddUnsetField(field SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `sepa_debit` SetupIntent, this sub-hash contains details about the SEPA Debit payment method options.
type SetupIntentCreatePaymentMethodOptionsSEPADebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *SetupIntentCreatePaymentMethodOptionsSEPADebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for mandate creation.
type SetupIntentCreatePaymentMethodOptionsStripeBalanceMandateOptionsParams struct {
	// The ID of the Stripe Balance Debit Agreement used for this mandate.
	StripeBalanceDebitAgreement *string `form:"stripe_balance_debit_agreement" json:"stripe_balance_debit_agreement,omitempty"`
}

// If this is a `stripe_balance` PaymentMethod, this sub-hash contains details about the Stripe Balance payment method options.
type SetupIntentCreatePaymentMethodOptionsStripeBalanceParams struct {
	// Additional fields for mandate creation.
	MandateOptions *SetupIntentCreatePaymentMethodOptionsStripeBalanceMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate
type SetupIntentCreatePaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// If this is a `upi` SetupIntent, this sub-hash contains details about the UPI payment method options.
type SetupIntentCreatePaymentMethodOptionsUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions   *SetupIntentCreatePaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	SetupFutureUsage *string                                                       `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []SetupIntentCreatePaymentMethodOptionsUpiParamsUnsetField    `form:"-" json:"-"`
}

// SetupIntentCreatePaymentMethodOptionsUpiParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreatePaymentMethodOptionsUpiParams.
type SetupIntentCreatePaymentMethodOptionsUpiParamsUnsetField string

const (
	SetupIntentCreatePaymentMethodOptionsUpiParamsUnsetFieldSetupFutureUsage SetupIntentCreatePaymentMethodOptionsUpiParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreatePaymentMethodOptionsUpiParams) AddUnsetField(field SetupIntentCreatePaymentMethodOptionsUpiParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Provide filters for the linked accounts that the customer can select for the payment method.
type SetupIntentCreatePaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams struct {
	// The account subcategories to use to filter for selectable accounts. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []*string `form:"account_subcategories" json:"account_subcategories,omitempty"`
	// ID of the institution to use to filter for selectable accounts.
	Institution *string `form:"institution" json:"institution,omitempty"`
}

// Customize manual entry behavior
type SetupIntentCreatePaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryParams struct {
	// Settings for configuring manual entry of account details.
	Mode *string `form:"mode" json:"mode"`
}

// Additional fields for Financial Connections Session creation
type SetupIntentCreatePaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// Provide filters for the linked accounts that the customer can select for the payment method.
	Filters *SetupIntentCreatePaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams `form:"filters" json:"filters,omitempty"`
	// Customize manual entry behavior
	ManualEntry *SetupIntentCreatePaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryParams `form:"manual_entry" json:"manual_entry,omitempty"`
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
	// For webview integrations only. Upon completing OAuth login in the native browser, the user will be redirected to this URL to return to your app.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// Additional fields for Mandate creation
type SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParams struct {
	// The method used to collect offline mandate customer acceptance.
	CollectionMethod *string                                                                            `form:"collection_method" json:"collection_method,omitempty"`
	UnsetFields      []SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParams.
type SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField string

const (
	SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetFieldCollectionMethod SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField = "collection_method"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParams) AddUnsetField(field SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for network related functions
type SetupIntentCreatePaymentMethodOptionsUSBankAccountNetworksParams struct {
	// Triggers validations to run across the selected networks
	Requested []*string `form:"requested" json:"requested,omitempty"`
}

// If this is a `us_bank_account` SetupIntent, this sub-hash contains details about the US bank account payment method options.
type SetupIntentCreatePaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *SetupIntentCreatePaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions *SetupIntentCreatePaymentMethodOptionsUSBankAccountMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Additional fields for network related functions
	Networks *SetupIntentCreatePaymentMethodOptionsUSBankAccountNetworksParams `form:"networks" json:"networks,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// Details of the Vipps agreement to create.
type SetupIntentCreatePaymentMethodOptionsVippsMandateOptionsParams struct {
	// Three-letter ISO currency code for the agreement, in lowercase.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// HTTPS URL where the customer can manage the agreement. Required for Norwegian merchants.
	ManagementURL *string `form:"management_url" json:"management_url,omitempty"`
	// Product name displayed when the customer approves the agreement.
	ProductName *string `form:"product_name" json:"product_name,omitempty"`
}

// Details of the Vipps agreement to create.
type SetupIntentCreatePaymentMethodOptionsVippsParams struct {
	// Details of the Vipps agreement to create.
	MandateOptions *SetupIntentCreatePaymentMethodOptionsVippsMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Payment method-specific configuration for this SetupIntent.
type SetupIntentCreatePaymentMethodOptionsParams struct {
	// If this is a `acss_debit` SetupIntent, this sub-hash contains details about the ACSS Debit payment method options.
	ACSSDebit *SetupIntentCreatePaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If this is a `amazon_pay` SetupIntent, this sub-hash contains details about the AmazonPay payment method options.
	AmazonPay *SetupIntentCreatePaymentMethodOptionsAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// If this is a `bacs_debit` SetupIntent, this sub-hash contains details about the Bacs Debit payment method options.
	BACSDebit *SetupIntentCreatePaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If this is a `bizum` SetupIntent, this sub-hash contains details about the Bizum payment method options.
	Bizum *SetupIntentCreatePaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
	BLIK *SetupIntentCreatePaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// Configuration for any card setup attempted on this SetupIntent.
	Card *SetupIntentCreatePaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// If this is a `card_present` PaymentMethod, this sub-hash contains details about the card-present payment method options.
	CardPresent *SetupIntentCreatePaymentMethodOptionsCardPresentParams `form:"card_present" json:"card_present,omitempty"`
	// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method options.
	Klarna *SetupIntentCreatePaymentMethodOptionsKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If this is a `link` PaymentMethod, this sub-hash contains details about the Link payment method options (Link is also known as Onelink in the UK).
	Link *SetupIntentCreatePaymentMethodOptionsLinkParams `form:"link" json:"link,omitempty"`
	// If this is a `paypal` PaymentMethod, this sub-hash contains details about the PayPal payment method options.
	Paypal *SetupIntentCreatePaymentMethodOptionsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If this is a `payto` SetupIntent, this sub-hash contains details about the PayTo payment method options.
	Payto *SetupIntentCreatePaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// If this is a `pix` SetupIntent, this sub-hash contains details about the Pix payment method options.
	Pix *SetupIntentCreatePaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// If this is a `sepa_debit` SetupIntent, this sub-hash contains details about the SEPA Debit payment method options.
	SEPADebit *SetupIntentCreatePaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If this is a `stripe_balance` PaymentMethod, this sub-hash contains details about the Stripe Balance payment method options.
	StripeBalance *SetupIntentCreatePaymentMethodOptionsStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// If this is a `upi` SetupIntent, this sub-hash contains details about the UPI payment method options.
	Upi *SetupIntentCreatePaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// If this is a `us_bank_account` SetupIntent, this sub-hash contains details about the US bank account payment method options.
	USBankAccount *SetupIntentCreatePaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// Details of the Vipps agreement to create.
	Vipps *SetupIntentCreatePaymentMethodOptionsVippsParams `form:"vipps" json:"vipps,omitempty"`
}

// Options to configure Radar.
type SetupIntentCreateRadarOptionsParams struct {
	// Whether this transaction starts a free trial. Set to `true` for a free trial or `false` otherwise. If omitted, retains the previously set value. If never set, Stripe uses Billing or metadata to determine trial status.
	IsFreeTrial *bool `form:"is_free_trial" json:"is_free_trial,omitempty"`
	// Deprecated. Use `is_free_trial` instead, which takes precedence when both are provided.
	IsFreeTrialTransaction *bool `form:"is_free_trial_transaction" json:"is_free_trial_transaction,omitempty"`
}

// French meal voucher benefit details for this SetupIntent.
type SetupIntentCreateSetupDetailsBenefitFRMealVoucherParams struct {
	// Whether to enable meal voucher benefit for this setup intent.
	Enabled *string `form:"enabled" json:"enabled,omitempty"`
	// The 14-digit SIRET of the meal voucher acceptor.
	Siret *string `form:"siret" json:"siret,omitempty"`
}

// Benefit details for this SetupIntent
type SetupIntentCreateSetupDetailsBenefitParams struct {
	// French meal voucher benefit details for this SetupIntent.
	FRMealVoucher *SetupIntentCreateSetupDetailsBenefitFRMealVoucherParams `form:"fr_meal_voucher" json:"fr_meal_voucher,omitempty"`
	UnsetFields   []SetupIntentCreateSetupDetailsBenefitParamsUnsetField   `form:"-" json:"-"`
}

// SetupIntentCreateSetupDetailsBenefitParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreateSetupDetailsBenefitParams.
type SetupIntentCreateSetupDetailsBenefitParamsUnsetField string

const (
	SetupIntentCreateSetupDetailsBenefitParamsUnsetFieldFRMealVoucher SetupIntentCreateSetupDetailsBenefitParamsUnsetField = "fr_meal_voucher"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreateSetupDetailsBenefitParams) AddUnsetField(field SetupIntentCreateSetupDetailsBenefitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Provides industry-specific information about the SetupIntent.
type SetupIntentCreateSetupDetailsParams struct {
	// Benefit details for this SetupIntent
	Benefit *SetupIntentCreateSetupDetailsBenefitParams `form:"benefit" json:"benefit,omitempty"`
	// The ID of the Payment Location for this SetupIntent.
	Location *string `form:"location" json:"location,omitempty"`
}

// If you populate this hash, this SetupIntent generates a `single_use` mandate after successful completion.
//
// Single-use mandates are only valid for the following payment methods: `acss_debit`, `alipay`, `au_becs_debit`, `bacs_debit`, `bancontact`, `boleto`, `ideal`, `link`, `nz_bank_account`, `sepa_debit`, and `us_bank_account`.
type SetupIntentCreateSingleUseParams struct {
	// Amount the customer is granting permission to collect later. A positive integer representing how much to charge in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal) (e.g., 100 cents to charge $1.00 or 100 to charge ¥100, a zero-decimal currency). The minimum amount is $0.50 US or [equivalent in charge currency](https://docs.stripe.com/currencies#minimum-and-maximum-charge-amounts). The amount value supports up to eight digits (e.g., a value of 99999999 for a USD charge of $999,999.99).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// Creates a SetupIntent object.
//
// After you create the SetupIntent, attach a payment method and [confirm](https://docs.stripe.com/docs/api/setup_intents/confirm)
// it to collect any required permissions to charge the payment method later.
type SetupIntentCreateParams struct {
	Params `form:"*"`
	// The list of payment method types to allow for this SetupIntent. Stripe will only use methods in this list when determining the payment methods to offer. A list of valid payment method types can be found [here](https://docs.stripe.com/api/payment_methods/object#payment_method_object-type).
	AllowedPaymentMethodTypes []*string `form:"allowed_payment_method_types" json:"allowed_payment_method_types,omitempty"`
	// If present, the SetupIntent's payment method will be attached to the in-context Stripe Account.
	//
	// It can only be used for this Stripe Account's own money movement flows like InboundTransfer and OutboundTransfers. It cannot be set to true when setting up a PaymentMethod for a Customer, and defaults to false when attaching a PaymentMethod to a Customer.
	AttachToSelf *bool `form:"attach_to_self" json:"attach_to_self,omitempty"`
	// When you enable this parameter, this SetupIntent accepts payment methods that you enable in the Dashboard and that are compatible with its other parameters.
	AutomaticPaymentMethods *SetupIntentCreateAutomaticPaymentMethodsParams `form:"automatic_payment_methods" json:"automatic_payment_methods,omitempty"`
	// Set to `true` to attempt to confirm this SetupIntent immediately. This parameter defaults to `false`. If a card is the attached payment method, you can provide a `return_url` in case further authentication is necessary.
	Confirm *bool `form:"confirm" json:"confirm,omitempty"`
	// ID of the ConfirmationToken used to confirm this SetupIntent.
	//
	// If the provided ConfirmationToken contains properties that are also being provided in this request, such as `payment_method`, then the values in this request will take precedence.
	ConfirmationToken *string `form:"confirmation_token" json:"confirmation_token,omitempty"`
	// ID of the Customer this SetupIntent belongs to, if one exists.
	//
	// If present, the SetupIntent's payment method will be attached to the Customer on successful setup. Payment methods attached to other Customers cannot be used with this SetupIntent.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// ID of the Account this SetupIntent belongs to, if one exists.
	//
	// If present, the SetupIntent's payment method will be attached to the Account on successful setup. Payment methods attached to other Accounts cannot be used with this SetupIntent.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// The list of payment method types to exclude from use with this SetupIntent.
	ExcludedPaymentMethodTypes []*string `form:"excluded_payment_method_types" json:"excluded_payment_method_types,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Indicates the directions of money movement for which this payment method is intended to be used.
	//
	// Include `inbound` if you intend to use the payment method as the origin to pull funds from. Include `outbound` if you intend to use the payment method as the destination to send funds to. You can include both if you intend to use the payment method for both purposes.
	FlowDirections []*string `form:"flow_directions" json:"flow_directions,omitempty"`
	// This hash contains details about the mandate to create. This parameter can only be used with [`confirm=true`](https://docs.stripe.com/api/setup_intents/create#create_setup_intent-confirm).
	MandateData *SetupIntentCreateMandateDataParams `form:"mandate_data" json:"mandate_data,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The Stripe account ID for which this SetupIntent is created.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// The ID of a PaymentMethod to attach to this SetupIntent.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// The ID of the [payment method configuration](https://docs.stripe.com/api/payment_method_configurations) to use with this SetupIntent.
	PaymentMethodConfiguration *string `form:"payment_method_configuration" json:"payment_method_configuration,omitempty"`
	// When included, this hash creates a PaymentMethod that is set as the [`payment_method`](https://docs.stripe.com/api/setup_intents/object#setup_intent_object-payment_method)
	// value in the SetupIntent.
	PaymentMethodData *SetupIntentCreatePaymentMethodDataParams `form:"payment_method_data" json:"payment_method_data,omitempty"`
	// Payment method-specific configuration for this SetupIntent.
	PaymentMethodOptions *SetupIntentCreatePaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// Options to configure Radar.
	RadarOptions *SetupIntentCreateRadarOptionsParams `form:"radar_options" json:"radar_options,omitempty"`
	// The URL to redirect your customer back to after they authenticate or cancel their payment on the payment method's app or site. To redirect to a mobile application, you can alternatively supply an application URI scheme. This parameter can only be used with [`confirm=true`](https://docs.stripe.com/api/setup_intents/create#create_setup_intent-confirm).
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// Provides industry-specific information about the SetupIntent.
	SetupDetails *SetupIntentCreateSetupDetailsParams `form:"setup_details" json:"setup_details,omitempty"`
	// If you populate this hash, this SetupIntent generates a `single_use` mandate after successful completion.
	//
	// Single-use mandates are only valid for the following payment methods: `acss_debit`, `alipay`, `au_becs_debit`, `bacs_debit`, `bancontact`, `boleto`, `ideal`, `link`, `nz_bank_account`, `sepa_debit`, and `us_bank_account`.
	SingleUse *SetupIntentCreateSingleUseParams `form:"single_use" json:"single_use,omitempty"`
	// Indicates how the payment method is intended to be used in the future. If not provided, this value defaults to `off_session`.
	Usage *string `form:"usage" json:"usage,omitempty"`
	// Set to `true` when confirming server-side and using Stripe.js, iOS, or Android client-side SDKs to handle the next actions.
	UseStripeSDK *bool                               `form:"use_stripe_sdk" json:"use_stripe_sdk,omitempty"`
	UnsetFields  []SetupIntentCreateParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentCreateParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentCreateParams.
type SetupIntentCreateParamsUnsetField string

const (
	SetupIntentCreateParamsUnsetFieldMandateData SetupIntentCreateParamsUnsetField = "mandate_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentCreateParams) AddUnsetField(field SetupIntentCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *SetupIntentCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SetupIntentCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves the details of a SetupIntent that has previously been created.
//
// Client-side retrieval using a publishable key is allowed when the client_secret is provided in the query string.
//
// When retrieved with a publishable key, only a subset of properties will be returned. Please refer to the [SetupIntent](https://docs.stripe.com/api#setup_intent_object) object reference for more details.
type SetupIntentRetrieveParams struct {
	Params `form:"*"`
	// The client secret of the SetupIntent. We require this string if you use a publishable key to retrieve the SetupIntent.
	ClientSecret *string `form:"client_secret" json:"client_secret,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SetupIntentRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
type SetupIntentUpdatePaymentMethodDataACSSDebitParams struct {
	// Customer's bank account number.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Institution number of the customer's bank.
	InstitutionNumber *string `form:"institution_number" json:"institution_number"`
	// Transit number of the customer's bank.
	TransitNumber *string `form:"transit_number" json:"transit_number"`
}

// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
type SetupIntentUpdatePaymentMethodDataAeonPayParams struct{}

// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
type SetupIntentUpdatePaymentMethodDataAffirmParams struct{}

// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
type SetupIntentUpdatePaymentMethodDataAfterpayClearpayParams struct{}

// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
type SetupIntentUpdatePaymentMethodDataAlipayParams struct{}

// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
type SetupIntentUpdatePaymentMethodDataAlmaParams struct{}

// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
type SetupIntentUpdatePaymentMethodDataAmazonPayParams struct{}

// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
type SetupIntentUpdatePaymentMethodDataAUBECSDebitParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number"`
}

// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
type SetupIntentUpdatePaymentMethodDataAuPayParams struct{}

// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
type SetupIntentUpdatePaymentMethodDataBACSDebitParams struct {
	// Account number of the bank account that the funds will be debited from.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Sort code of the bank account. (e.g., `10-20-30`)
	SortCode *string `form:"sort_code" json:"sort_code,omitempty"`
}

// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
type SetupIntentUpdatePaymentMethodDataBancontactParams struct{}

// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
type SetupIntentUpdatePaymentMethodDataBillieParams struct{}

// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
type SetupIntentUpdatePaymentMethodDataBillingDetailsParams struct {
	// Billing address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Billing phone number (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Taxpayer identification number. Used only for transactions between LATAM buyers and non-LATAM sellers.
	TaxID       *string                                                            `form:"tax_id" json:"tax_id,omitempty"`
	UnsetFields []SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdatePaymentMethodDataBillingDetailsParams.
type SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetField string

const (
	SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetFieldAddress SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetField = "address"
	SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetFieldEmail   SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetField = "email"
	SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetFieldName    SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetField = "name"
	SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetFieldPhone   SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdatePaymentMethodDataBillingDetailsParams) AddUnsetField(field SetupIntentUpdatePaymentMethodDataBillingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
type SetupIntentUpdatePaymentMethodDataBizumParams struct{}

// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
type SetupIntentUpdatePaymentMethodDataBLIKParams struct{}

// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
type SetupIntentUpdatePaymentMethodDataBoletoParams struct {
	// The tax ID of the customer (CPF for individual consumers or CNPJ for businesses consumers)
	TaxID *string `form:"tax_id" json:"tax_id"`
}

// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
type SetupIntentUpdatePaymentMethodDataCarecreditParams struct{}

// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
type SetupIntentUpdatePaymentMethodDataCashAppParams struct{}

// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
type SetupIntentUpdatePaymentMethodDataCryptoParams struct{}

// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
type SetupIntentUpdatePaymentMethodDataCustomerBalanceParams struct{}

// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
type SetupIntentUpdatePaymentMethodDataDbaraiParams struct{}

// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
type SetupIntentUpdatePaymentMethodDataEPSParams struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
type SetupIntentUpdatePaymentMethodDataFPXParams struct {
	// Account holder type for FPX transaction
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// The customer's bank.
	Bank *string `form:"bank" json:"bank"`
}

// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
type SetupIntentUpdatePaymentMethodDataGetflexParams struct{}

// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
type SetupIntentUpdatePaymentMethodDataGiftCardParams struct {
	// The gift card ID to redeem
	GiftCard *string `form:"gift_card" json:"gift_card"`
}

// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
type SetupIntentUpdatePaymentMethodDataGiropayParams struct{}

// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
type SetupIntentUpdatePaymentMethodDataGopayParams struct{}

// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
type SetupIntentUpdatePaymentMethodDataGrabpayParams struct{}

// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
type SetupIntentUpdatePaymentMethodDataIDBankTransferParams struct {
	// Bank where the account is held.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
type SetupIntentUpdatePaymentMethodDataIDEALParams struct {
	// The customer's bank. Only use this parameter for existing customers. Don't use it for new customers.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
type SetupIntentUpdatePaymentMethodDataInteracPresentParams struct{}

// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
type SetupIntentUpdatePaymentMethodDataKakaoPayParams struct{}

// Customer's date of birth
type SetupIntentUpdatePaymentMethodDataKlarnaDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
type SetupIntentUpdatePaymentMethodDataKlarnaParams struct {
	// Customer's date of birth
	DOB *SetupIntentUpdatePaymentMethodDataKlarnaDOBParams `form:"dob" json:"dob,omitempty"`
}

// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
type SetupIntentUpdatePaymentMethodDataKonbiniParams struct{}

// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
type SetupIntentUpdatePaymentMethodDataKrCardParams struct{}

// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
type SetupIntentUpdatePaymentMethodDataLinkParams struct{}

// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
type SetupIntentUpdatePaymentMethodDataMbWayParams struct{}

// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
type SetupIntentUpdatePaymentMethodDataMerpayParams struct{}

// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
type SetupIntentUpdatePaymentMethodDataMobilepayParams struct{}

// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
type SetupIntentUpdatePaymentMethodDataMultibancoParams struct{}

// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
type SetupIntentUpdatePaymentMethodDataNaverPayParams struct {
	// Whether to use Naver Pay points or a card to fund this transaction. If not provided, this defaults to `card`.
	Funding *string `form:"funding" json:"funding,omitempty"`
}

// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
type SetupIntentUpdatePaymentMethodDataNzBankAccountParams struct {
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
type SetupIntentUpdatePaymentMethodDataOXXOParams struct{}

// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
type SetupIntentUpdatePaymentMethodDataP24Params struct {
	// The customer's bank.
	Bank *string `form:"bank" json:"bank,omitempty"`
}

// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
type SetupIntentUpdatePaymentMethodDataPayByBankParams struct{}

// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
type SetupIntentUpdatePaymentMethodDataPaycoParams struct{}

// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
type SetupIntentUpdatePaymentMethodDataPayNowParams struct{}

// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
type SetupIntentUpdatePaymentMethodDataPaypalParams struct{}

// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
type SetupIntentUpdatePaymentMethodDataPaypayParams struct{}

// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
type SetupIntentUpdatePaymentMethodDataPaytoParams struct {
	// The account number for the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Bank-State-Branch number of the bank account.
	BSBNumber *string `form:"bsb_number" json:"bsb_number,omitempty"`
	// The PayID alias for the bank account.
	PayID *string `form:"pay_id" json:"pay_id,omitempty"`
}

// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
type SetupIntentUpdatePaymentMethodDataPixParams struct{}

// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
type SetupIntentUpdatePaymentMethodDataPromptPayParams struct{}

// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
type SetupIntentUpdatePaymentMethodDataQrisParams struct{}

// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
type SetupIntentUpdatePaymentMethodDataRadarOptionsParams struct {
	// A [Radar Session](https://docs.stripe.com/radar/radar-session) is a snapshot of the browser metadata and device details that help Radar make more accurate predictions on your payments.
	Session *string `form:"session" json:"session,omitempty"`
}

// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
type SetupIntentUpdatePaymentMethodDataRakutenPayParams struct{}

// Customer's date of birth
type SetupIntentUpdatePaymentMethodDataRechnungDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
type SetupIntentUpdatePaymentMethodDataRechnungParams struct {
	// Customer's date of birth
	DOB *SetupIntentUpdatePaymentMethodDataRechnungDOBParams `form:"dob" json:"dob"`
}

// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
type SetupIntentUpdatePaymentMethodDataRevolutPayParams struct{}

// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
type SetupIntentUpdatePaymentMethodDataSamsungPayParams struct{}

// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
type SetupIntentUpdatePaymentMethodDataSatispayParams struct{}

// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
type SetupIntentUpdatePaymentMethodDataScalapayParams struct{}

// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
type SetupIntentUpdatePaymentMethodDataSEPADebitParams struct {
	// IBAN of the bank account.
	IBAN *string `form:"iban" json:"iban"`
}

// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
type SetupIntentUpdatePaymentMethodDataSequraParams struct{}

// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
type SetupIntentUpdatePaymentMethodDataSezzleParams struct{}

// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
type SetupIntentUpdatePaymentMethodDataShopeepayParams struct{}

// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
type SetupIntentUpdatePaymentMethodDataSofortParams struct {
	// Two-letter ISO code representing the country the bank account is located in.
	Country *string `form:"country" json:"country"`
}

// This hash contains details about the Stripe balance payment method.
type SetupIntentUpdatePaymentMethodDataStripeBalanceParams struct {
	// The connected account ID whose Stripe balance to use as the source of payment
	Account *string `form:"account" json:"account,omitempty"`
}

// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
type SetupIntentUpdatePaymentMethodDataSunbitParams struct{}

// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
type SetupIntentUpdatePaymentMethodDataSwishParams struct{}

// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
type SetupIntentUpdatePaymentMethodDataTamaraParams struct{}

// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
type SetupIntentUpdatePaymentMethodDataTossPayParams struct{}

// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
type SetupIntentUpdatePaymentMethodDataTWINTParams struct{}

// Configuration options for setting up an eMandate
type SetupIntentUpdatePaymentMethodDataUpiMandateOptionsParams struct {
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
type SetupIntentUpdatePaymentMethodDataUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions *SetupIntentUpdatePaymentMethodDataUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// An external token used to create a payment method.
type SetupIntentUpdatePaymentMethodDataUSBankAccountExternalTokenParams struct {
	// The Plaid processor token to use for this bank account.
	PlaidProcessorToken *string `form:"plaid_processor_token" json:"plaid_processor_token,omitempty"`
	// The type of external token.
	Type *string `form:"type" json:"type"`
}

// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
type SetupIntentUpdatePaymentMethodDataUSBankAccountParams struct {
	// Account holder type: individual or company.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// Account number of the bank account.
	AccountNumber *string `form:"account_number" json:"account_number,omitempty"`
	// Account type: checkings or savings. Defaults to checking if omitted.
	AccountType *string `form:"account_type" json:"account_type,omitempty"`
	// An external token used to create a payment method.
	ExternalToken *SetupIntentUpdatePaymentMethodDataUSBankAccountExternalTokenParams `form:"external_token" json:"external_token,omitempty"`
	// The ID of a Financial Connections Account to use as a payment method.
	FinancialConnectionsAccount *string `form:"financial_connections_account" json:"financial_connections_account,omitempty"`
	// Routing number of the bank account.
	RoutingNumber *string `form:"routing_number" json:"routing_number,omitempty"`
	// The ID of a bank account [Token](https://docs.stripe.com/api/tokens/object) to use as a payment method.
	Token *string `form:"token" json:"token,omitempty"`
}

// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
type SetupIntentUpdatePaymentMethodDataVippsParams struct{}

// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
type SetupIntentUpdatePaymentMethodDataWeChatPayParams struct{}

// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
type SetupIntentUpdatePaymentMethodDataZipParams struct{}

// When included, this hash creates a PaymentMethod that is set as the [`payment_method`](https://docs.stripe.com/api/setup_intents/object#setup_intent_object-payment_method)
// value in the SetupIntent.
type SetupIntentUpdatePaymentMethodDataParams struct {
	// If this is an `acss_debit` PaymentMethod, this hash contains details about the ACSS Debit payment method.
	ACSSDebit *SetupIntentUpdatePaymentMethodDataACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If this is a `aeon_pay` PaymentMethod, this hash contains details about the AEON Pay payment method.
	AeonPay *SetupIntentUpdatePaymentMethodDataAeonPayParams `form:"aeon_pay" json:"aeon_pay,omitempty"`
	// If this is an `affirm` PaymentMethod, this hash contains details about the Affirm payment method.
	Affirm *SetupIntentUpdatePaymentMethodDataAffirmParams `form:"affirm" json:"affirm,omitempty"`
	// If this is an `AfterpayClearpay` PaymentMethod, this hash contains details about the AfterpayClearpay payment method.
	AfterpayClearpay *SetupIntentUpdatePaymentMethodDataAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// If this is an `Alipay` PaymentMethod, this hash contains details about the Alipay payment method.
	Alipay *SetupIntentUpdatePaymentMethodDataAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to `unspecified`.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// If this is an Alma PaymentMethod, this hash contains details about the Alma payment method.
	Alma *SetupIntentUpdatePaymentMethodDataAlmaParams `form:"alma" json:"alma,omitempty"`
	// If this is an AmazonPay PaymentMethod, this hash contains details about the AmazonPay payment method.
	AmazonPay *SetupIntentUpdatePaymentMethodDataAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// If this is an `au_becs_debit` PaymentMethod, this hash contains details about the bank account.
	AUBECSDebit *SetupIntentUpdatePaymentMethodDataAUBECSDebitParams `form:"au_becs_debit" json:"au_becs_debit,omitempty"`
	// If this is a `au_pay` PaymentMethod, this hash contains details about the au PAY payment method.
	AuPay *SetupIntentUpdatePaymentMethodDataAuPayParams `form:"au_pay" json:"au_pay,omitempty"`
	// If this is a `bacs_debit` PaymentMethod, this hash contains details about the Bacs Direct Debit bank account.
	BACSDebit *SetupIntentUpdatePaymentMethodDataBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If this is a `bancontact` PaymentMethod, this hash contains details about the Bancontact payment method.
	Bancontact *SetupIntentUpdatePaymentMethodDataBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If this is a `billie` PaymentMethod, this hash contains details about the Billie payment method.
	Billie *SetupIntentUpdatePaymentMethodDataBillieParams `form:"billie" json:"billie,omitempty"`
	// Billing information associated with the PaymentMethod that may be used or required by particular types of payment methods.
	BillingDetails *SetupIntentUpdatePaymentMethodDataBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// If this is a `bizum` PaymentMethod, this hash contains details about the Bizum payment method.
	Bizum *SetupIntentUpdatePaymentMethodDataBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
	BLIK *SetupIntentUpdatePaymentMethodDataBLIKParams `form:"blik" json:"blik,omitempty"`
	// If this is a `boleto` PaymentMethod, this hash contains details about the Boleto payment method.
	Boleto *SetupIntentUpdatePaymentMethodDataBoletoParams `form:"boleto" json:"boleto,omitempty"`
	// If this is a `carecredit` PaymentMethod, this hash contains details about the CareCredit payment method.
	Carecredit *SetupIntentUpdatePaymentMethodDataCarecreditParams `form:"carecredit" json:"carecredit,omitempty"`
	// If this is a `cashapp` PaymentMethod, this hash contains details about the Cash App Pay payment method.
	CashApp *SetupIntentUpdatePaymentMethodDataCashAppParams `form:"cashapp" json:"cashapp,omitempty"`
	// If this is a Crypto PaymentMethod, this hash contains details about the Crypto payment method.
	Crypto *SetupIntentUpdatePaymentMethodDataCryptoParams `form:"crypto" json:"crypto,omitempty"`
	// If this is a `customer_balance` PaymentMethod, this hash contains details about the CustomerBalance payment method.
	CustomerBalance *SetupIntentUpdatePaymentMethodDataCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If this is a `dbarai` PaymentMethod, this hash contains details about the d-Barai payment method.
	Dbarai *SetupIntentUpdatePaymentMethodDataDbaraiParams `form:"dbarai" json:"dbarai,omitempty"`
	// If this is an `eps` PaymentMethod, this hash contains details about the EPS payment method.
	EPS *SetupIntentUpdatePaymentMethodDataEPSParams `form:"eps" json:"eps,omitempty"`
	// If this is an `fpx` PaymentMethod, this hash contains details about the FPX payment method.
	FPX *SetupIntentUpdatePaymentMethodDataFPXParams `form:"fpx" json:"fpx,omitempty"`
	// If this is a `getflex` PaymentMethod, this hash contains details about the GetFlex payment method.
	Getflex *SetupIntentUpdatePaymentMethodDataGetflexParams `form:"getflex" json:"getflex,omitempty"`
	// If this is a `gift_card` PaymentMethod, this hash contains details about the gift card payment method.
	GiftCard *SetupIntentUpdatePaymentMethodDataGiftCardParams `form:"gift_card" json:"gift_card,omitempty"`
	// If this is a `giropay` PaymentMethod, this hash contains details about the Giropay payment method.
	Giropay *SetupIntentUpdatePaymentMethodDataGiropayParams `form:"giropay" json:"giropay,omitempty"`
	// If this is a Gopay PaymentMethod, this hash contains details about the Gopay payment method.
	Gopay *SetupIntentUpdatePaymentMethodDataGopayParams `form:"gopay" json:"gopay,omitempty"`
	// If this is a `grabpay` PaymentMethod, this hash contains details about the GrabPay payment method.
	Grabpay *SetupIntentUpdatePaymentMethodDataGrabpayParams `form:"grabpay" json:"grabpay,omitempty"`
	// If this is an `IdBankTransfer` PaymentMethod, this hash contains details about the IdBankTransfer payment method.
	IDBankTransfer *SetupIntentUpdatePaymentMethodDataIDBankTransferParams `form:"id_bank_transfer" json:"id_bank_transfer,omitempty"`
	// If this is an `ideal` PaymentMethod, this hash contains details about the iDEAL payment method.
	IDEAL *SetupIntentUpdatePaymentMethodDataIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// If this is an `interac_present` PaymentMethod, this hash contains details about the Interac Present payment method.
	InteracPresent *SetupIntentUpdatePaymentMethodDataInteracPresentParams `form:"interac_present" json:"interac_present,omitempty"`
	// If this is a `kakao_pay` PaymentMethod, this hash contains details about the Kakao Pay payment method.
	KakaoPay *SetupIntentUpdatePaymentMethodDataKakaoPayParams `form:"kakao_pay" json:"kakao_pay,omitempty"`
	// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method.
	Klarna *SetupIntentUpdatePaymentMethodDataKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If this is a `konbini` PaymentMethod, this hash contains details about the Konbini payment method.
	Konbini *SetupIntentUpdatePaymentMethodDataKonbiniParams `form:"konbini" json:"konbini,omitempty"`
	// If this is a `kr_card` PaymentMethod, this hash contains details about the Korean Card payment method.
	KrCard *SetupIntentUpdatePaymentMethodDataKrCardParams `form:"kr_card" json:"kr_card,omitempty"`
	// If this is an `Link` PaymentMethod, this hash contains details about the Link payment method (Link is also known as Onelink in the UK).
	Link *SetupIntentUpdatePaymentMethodDataLinkParams `form:"link" json:"link,omitempty"`
	// If this is a MB WAY PaymentMethod, this hash contains details about the MB WAY payment method.
	MbWay *SetupIntentUpdatePaymentMethodDataMbWayParams `form:"mb_way" json:"mb_way,omitempty"`
	// If this is a `merpay` PaymentMethod, this hash contains details about the Merpay payment method.
	Merpay *SetupIntentUpdatePaymentMethodDataMerpayParams `form:"merpay" json:"merpay,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// If this is a `mobilepay` PaymentMethod, this hash contains details about the MobilePay payment method.
	Mobilepay *SetupIntentUpdatePaymentMethodDataMobilepayParams `form:"mobilepay" json:"mobilepay,omitempty"`
	// If this is a `multibanco` PaymentMethod, this hash contains details about the Multibanco payment method.
	Multibanco *SetupIntentUpdatePaymentMethodDataMultibancoParams `form:"multibanco" json:"multibanco,omitempty"`
	// If this is a `naver_pay` PaymentMethod, this hash contains details about the Naver Pay payment method.
	NaverPay *SetupIntentUpdatePaymentMethodDataNaverPayParams `form:"naver_pay" json:"naver_pay,omitempty"`
	// If this is an nz_bank_account PaymentMethod, this hash contains details about the nz_bank_account payment method.
	NzBankAccount *SetupIntentUpdatePaymentMethodDataNzBankAccountParams `form:"nz_bank_account" json:"nz_bank_account,omitempty"`
	// If this is an `oxxo` PaymentMethod, this hash contains details about the OXXO payment method.
	OXXO *SetupIntentUpdatePaymentMethodDataOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// If this is a `p24` PaymentMethod, this hash contains details about the P24 payment method.
	P24 *SetupIntentUpdatePaymentMethodDataP24Params `form:"p24" json:"p24,omitempty"`
	// If this is a `pay_by_bank` PaymentMethod, this hash contains details about the PayByBank payment method.
	PayByBank *SetupIntentUpdatePaymentMethodDataPayByBankParams `form:"pay_by_bank" json:"pay_by_bank,omitempty"`
	// If this is a `payco` PaymentMethod, this hash contains details about the PAYCO payment method.
	Payco *SetupIntentUpdatePaymentMethodDataPaycoParams `form:"payco" json:"payco,omitempty"`
	// If this is a `paynow` PaymentMethod, this hash contains details about the PayNow payment method.
	PayNow *SetupIntentUpdatePaymentMethodDataPayNowParams `form:"paynow" json:"paynow,omitempty"`
	// If this is a `paypal` PaymentMethod, this hash contains details about the PayPal payment method.
	Paypal *SetupIntentUpdatePaymentMethodDataPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If this is a `paypay` PaymentMethod, this hash contains details about the PayPay payment method.
	Paypay *SetupIntentUpdatePaymentMethodDataPaypayParams `form:"paypay" json:"paypay,omitempty"`
	// If this is a `payto` PaymentMethod, this hash contains details about the PayTo payment method.
	Payto *SetupIntentUpdatePaymentMethodDataPaytoParams `form:"payto" json:"payto,omitempty"`
	// If this is a `pix` PaymentMethod, this hash contains details about the Pix payment method.
	Pix *SetupIntentUpdatePaymentMethodDataPixParams `form:"pix" json:"pix,omitempty"`
	// If this is a `promptpay` PaymentMethod, this hash contains details about the PromptPay payment method.
	PromptPay *SetupIntentUpdatePaymentMethodDataPromptPayParams `form:"promptpay" json:"promptpay,omitempty"`
	// If this is a `qris` PaymentMethod, this hash contains details about the QRIS payment method.
	Qris *SetupIntentUpdatePaymentMethodDataQrisParams `form:"qris" json:"qris,omitempty"`
	// Options to configure Radar. See [Radar Session](https://docs.stripe.com/radar/radar-session) for more information.
	RadarOptions *SetupIntentUpdatePaymentMethodDataRadarOptionsParams `form:"radar_options" json:"radar_options,omitempty"`
	// If this is a `rakuten_pay` PaymentMethod, this hash contains details about the Rakuten Pay payment method.
	RakutenPay *SetupIntentUpdatePaymentMethodDataRakutenPayParams `form:"rakuten_pay" json:"rakuten_pay,omitempty"`
	// If this is a `rechnung` PaymentMethod, this hash contains details about the Rechnung payment method.
	Rechnung *SetupIntentUpdatePaymentMethodDataRechnungParams `form:"rechnung" json:"rechnung,omitempty"`
	// If this is a `revolut_pay` PaymentMethod, this hash contains details about the Revolut Pay payment method.
	RevolutPay *SetupIntentUpdatePaymentMethodDataRevolutPayParams `form:"revolut_pay" json:"revolut_pay,omitempty"`
	// If this is a `samsung_pay` PaymentMethod, this hash contains details about the SamsungPay payment method.
	SamsungPay *SetupIntentUpdatePaymentMethodDataSamsungPayParams `form:"samsung_pay" json:"samsung_pay,omitempty"`
	// If this is a `satispay` PaymentMethod, this hash contains details about the Satispay payment method.
	Satispay *SetupIntentUpdatePaymentMethodDataSatispayParams `form:"satispay" json:"satispay,omitempty"`
	// If this is a Scalapay PaymentMethod, this hash contains details about the Scalapay payment method.
	Scalapay *SetupIntentUpdatePaymentMethodDataScalapayParams `form:"scalapay" json:"scalapay,omitempty"`
	// If this is a `sepa_debit` PaymentMethod, this hash contains details about the SEPA debit bank account.
	SEPADebit *SetupIntentUpdatePaymentMethodDataSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If this is a SeQura PaymentMethod, this hash contains details about the SeQura payment method.
	Sequra *SetupIntentUpdatePaymentMethodDataSequraParams `form:"sequra" json:"sequra,omitempty"`
	// If this is a `sezzle` PaymentMethod, this hash contains details about the Sezzle payment method.
	Sezzle *SetupIntentUpdatePaymentMethodDataSezzleParams `form:"sezzle" json:"sezzle,omitempty"`
	// ID of the SharedPaymentGrantedToken used to confirm this PaymentIntent.
	SharedPaymentGrantedToken *string `form:"shared_payment_granted_token" json:"shared_payment_granted_token,omitempty"`
	// If this is a Shopeepay PaymentMethod, this hash contains details about the Shopeepay payment method.
	Shopeepay *SetupIntentUpdatePaymentMethodDataShopeepayParams `form:"shopeepay" json:"shopeepay,omitempty"`
	// If this is a `sofort` PaymentMethod, this hash contains details about the SOFORT payment method.
	Sofort *SetupIntentUpdatePaymentMethodDataSofortParams `form:"sofort" json:"sofort,omitempty"`
	// This hash contains details about the Stripe balance payment method.
	StripeBalance *SetupIntentUpdatePaymentMethodDataStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// If this is a `sunbit` PaymentMethod, this hash contains details about the Sunbit payment method.
	Sunbit *SetupIntentUpdatePaymentMethodDataSunbitParams `form:"sunbit" json:"sunbit,omitempty"`
	// If this is a `swish` PaymentMethod, this hash contains details about the Swish payment method.
	Swish *SetupIntentUpdatePaymentMethodDataSwishParams `form:"swish" json:"swish,omitempty"`
	// If this is a `tamara` PaymentMethod, this hash contains details about the Tamara payment method.
	Tamara *SetupIntentUpdatePaymentMethodDataTamaraParams `form:"tamara" json:"tamara,omitempty"`
	// If this is a `toss_pay` PaymentMethod, this hash contains details about the Toss Pay payment method.
	TossPay *SetupIntentUpdatePaymentMethodDataTossPayParams `form:"toss_pay" json:"toss_pay,omitempty"`
	// If this is a TWINT PaymentMethod, this hash contains details about the TWINT payment method.
	TWINT *SetupIntentUpdatePaymentMethodDataTWINTParams `form:"twint" json:"twint,omitempty"`
	// The type of the PaymentMethod. An additional hash is included on the PaymentMethod with a name matching this value. It contains additional information specific to the PaymentMethod type.
	Type *string `form:"type" json:"type"`
	// If this is a `upi` PaymentMethod, this hash contains details about the UPI payment method.
	Upi *SetupIntentUpdatePaymentMethodDataUpiParams `form:"upi" json:"upi,omitempty"`
	// If this is an `us_bank_account` PaymentMethod, this hash contains details about the US bank account payment method.
	USBankAccount *SetupIntentUpdatePaymentMethodDataUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// If this is a `vipps` PaymentMethod, this hash contains details about the Vipps payment method.
	Vipps *SetupIntentUpdatePaymentMethodDataVippsParams `form:"vipps" json:"vipps,omitempty"`
	// If this is an `wechat_pay` PaymentMethod, this hash contains details about the wechat_pay payment method.
	WeChatPay *SetupIntentUpdatePaymentMethodDataWeChatPayParams `form:"wechat_pay" json:"wechat_pay,omitempty"`
	// If this is a `zip` PaymentMethod, this hash contains details about the Zip payment method.
	Zip *SetupIntentUpdatePaymentMethodDataZipParams `form:"zip" json:"zip,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SetupIntentUpdatePaymentMethodDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Additional fields for Mandate creation
type SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// A URL for custom mandate text to render during confirmation step.
	// The URL will be rendered with additional GET parameters `payment_intent` and `payment_intent_client_secret` when confirming a Payment Intent,
	// or `setup_intent` and `setup_intent_client_secret` when confirming a Setup Intent.
	CustomMandateURL *string `form:"custom_mandate_url" json:"custom_mandate_url,omitempty"`
	// List of Stripe products where this mandate can be selected automatically.
	DefaultFor []*string `form:"default_for" json:"default_for,omitempty"`
	// Description of the mandate interval. Only required if 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription *string `form:"interval_description" json:"interval_description,omitempty"`
	// Payment schedule for the mandate.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Transaction type of the mandate.
	TransactionType *string                                                                        `form:"transaction_type" json:"transaction_type,omitempty"`
	UnsetFields     []SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParams.
type SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField string

const (
	SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetFieldCustomMandateURL SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField = "custom_mandate_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParams) AddUnsetField(field SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `acss_debit` SetupIntent, this sub-hash contains details about the ACSS Debit payment method options.
type SetupIntentUpdatePaymentMethodOptionsACSSDebitParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions *SetupIntentUpdatePaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// If this is a `amazon_pay` SetupIntent, this sub-hash contains details about the AmazonPay payment method options.
type SetupIntentUpdatePaymentMethodOptionsAmazonPayParams struct{}

// Additional fields for Financial Connections session creation.
type SetupIntentUpdatePaymentMethodOptionsBACSDebitFinancialConnectionsParams struct {
	// For webview integrations only. Upon completing OAuth login in the native browser, the user will be redirected to this URL to return to your app.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// Additional fields for Mandate creation
type SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'DDIC' or 'STRIPE'.
	ReferencePrefix *string                                                                        `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParams.
type SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField string

const (
	SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetFieldReferencePrefix SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParams) AddUnsetField(field SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `bacs_debit` SetupIntent, this sub-hash contains details about the Bacs Debit payment method options.
type SetupIntentUpdatePaymentMethodOptionsBACSDebitParams struct {
	// Additional fields for Financial Connections session creation.
	FinancialConnections *SetupIntentUpdatePaymentMethodOptionsBACSDebitFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions     *SetupIntentUpdatePaymentMethodOptionsBACSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	VerificationMethod *string                                                             `form:"verification_method" json:"verification_method,omitempty"`
}

// If this is a `bizum` SetupIntent, this sub-hash contains details about the Bizum payment method options.
type SetupIntentUpdatePaymentMethodOptionsBizumParams struct{}

// Details of the BLIK mandate
type SetupIntentUpdatePaymentMethodOptionsBLIKMandateOptionsParams struct {
	// Expiry date of the mandate.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
}

// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
type SetupIntentUpdatePaymentMethodOptionsBLIKParams struct {
	// The 6-digit BLIK code that a customer has generated using their banking application. Can only be set on confirmation.
	Code *string `form:"code" json:"code,omitempty"`
	// Details of the BLIK mandate
	MandateOptions *SetupIntentUpdatePaymentMethodOptionsBLIKMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate for cards issued in India.
type SetupIntentUpdatePaymentMethodOptionsCardMandateOptionsParams struct {
	// Amount to be charged for future payments, specified in the presentment currency.
	Amount *int64 `form:"amount" json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type"`
	// Currency in which future payments will be charged. Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
	// Specifies payment frequency. One of `day`, `week`, `month`, `year`, or `sporadic`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between payments. For example, `interval=month` and `interval_count=3` indicates one payment every three months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks). This parameter is optional when `interval=sporadic`.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Unique identifier for the mandate or subscription.
	Reference *string `form:"reference" json:"reference"`
	// Start date of the mandate or subscription. Start date should not be lesser than yesterday.
	StartDate *int64 `form:"start_date" json:"start_date"`
	// Specifies the type of mandates supported. Possible values are `india`.
	SupportedTypes []*string `form:"supported_types" json:"supported_types,omitempty"`
}

// Network Token specific transaction options.
type SetupIntentUpdatePaymentMethodOptionsCardNetworkTokenParams struct {
	// The cryptogram, also known as the "token authentication verification value" (TAVV).
	// This value is base64-encoded and is retrieved from your Token Service
	// Provider.
	Cryptogram *string `form:"cryptogram" json:"cryptogram,omitempty"`
	// The dynamic CVC (dCVC) for an externally provisioned American Express or
	// Discover network token. This is a 3 to 6 digit one-time value retrieved from
	// your Token Service Provider, and is the credential those networks use in
	// place of a cryptogram. It is not the card's CVC.
	DynamicCVC *string `form:"dynamic_cvc" json:"dynamic_cvc,omitempty"`
	// The Electronic Commerce Indicator (ECI) is returned by your Token Service
	// Provider along with a cryptogram for some networks. Please note that if
	// used alongside 3-D Secure, this ECI should still be the ECI returned by
	// your Token Service Provider.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
}

// Cartes Bancaires-specific 3DS fields.
type SetupIntentUpdatePaymentMethodOptionsCardThreeDSecureNetworkOptionsCartesBancairesParams struct {
	// The cryptogram calculation algorithm used by the card Issuer's ACS
	// to calculate the Authentication cryptogram. Also known as `cavvAlgorithm`.
	// messageExtension: CB-AVALGO
	CbAvalgo *string `form:"cb_avalgo" json:"cb_avalgo"`
	// The exemption indicator returned from Cartes Bancaires in the ARes.
	// message extension: CB-EXEMPTION; string (4 characters)
	// This is a 3 byte bitmap (low significant byte first and most significant
	// bit first) that has been Base64 encoded
	CbExemption *string `form:"cb_exemption" json:"cb_exemption,omitempty"`
	// The risk score returned from Cartes Bancaires in the ARes.
	// message extension: CB-SCORE; numeric value 0-99
	CbScore *int64 `form:"cb_score" json:"cb_score,omitempty"`
}

// Network specific 3DS fields. Network specific arguments require an
// explicit card brand choice. The parameter `payment_method_options.card.network“
// must be populated accordingly
type SetupIntentUpdatePaymentMethodOptionsCardThreeDSecureNetworkOptionsParams struct {
	// Cartes Bancaires-specific 3DS fields.
	CartesBancaires *SetupIntentUpdatePaymentMethodOptionsCardThreeDSecureNetworkOptionsCartesBancairesParams `form:"cartes_bancaires" json:"cartes_bancaires,omitempty"`
}

// If 3D Secure authentication was performed with a third-party provider,
// the authentication details to use for this setup.
type SetupIntentUpdatePaymentMethodOptionsCardThreeDSecureParams struct {
	// The `transStatus` returned from the card Issuer's ACS in the ARes.
	AresTransStatus *string `form:"ares_trans_status" json:"ares_trans_status,omitempty"`
	// The cryptogram, also known as the "authentication value" (AAV, CAVV or
	// AEVV). This value is 20 bytes, base64-encoded into a 28-character string.
	// (Most 3D Secure providers will return the base64-encoded version, which
	// is what you should specify here.)
	Cryptogram *string `form:"cryptogram" json:"cryptogram,omitempty"`
	// The Electronic Commerce Indicator (ECI) is returned by your 3D Secure
	// provider and indicates what degree of authentication was performed.
	ElectronicCommerceIndicator *string `form:"electronic_commerce_indicator" json:"electronic_commerce_indicator,omitempty"`
	// Network specific 3DS fields. Network specific arguments require an
	// explicit card brand choice. The parameter `payment_method_options.card.network``
	// must be populated accordingly
	NetworkOptions *SetupIntentUpdatePaymentMethodOptionsCardThreeDSecureNetworkOptionsParams `form:"network_options" json:"network_options,omitempty"`
	// The challenge indicator (`threeDSRequestorChallengeInd`) which was requested in the
	// AReq sent to the card Issuer's ACS. A string containing 2 digits from 01-99.
	RequestorChallengeIndicator *string `form:"requestor_challenge_indicator" json:"requestor_challenge_indicator,omitempty"`
	// For 3D Secure 1, the XID. For 3D Secure 2, the Directory Server
	// Transaction ID (dsTransID).
	TransactionID *string `form:"transaction_id" json:"transaction_id,omitempty"`
	// The version of 3D Secure that was performed.
	Version *string `form:"version" json:"version,omitempty"`
}

// Configuration for any card setup attempted on this SetupIntent.
type SetupIntentUpdatePaymentMethodOptionsCardParams struct {
	// Configuration options for setting up an eMandate for cards issued in India.
	MandateOptions *SetupIntentUpdatePaymentMethodOptionsCardMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// When specified, this parameter signals that a card has been collected
	// as MOTO (Mail Order Telephone Order) and thus out of scope for SCA. This
	// parameter can only be provided during confirmation.
	MOTO *bool `form:"moto" json:"moto,omitempty"`
	// Selected network to process this SetupIntent on. Depends on the available networks of the card attached to the SetupIntent. Can be only set confirm-time.
	Network *string `form:"network" json:"network,omitempty"`
	// Network Token specific transaction options.
	NetworkToken *SetupIntentUpdatePaymentMethodOptionsCardNetworkTokenParams `form:"network_token" json:"network_token,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. If not provided, this value defaults to `automatic`. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure *string `form:"request_three_d_secure" json:"request_three_d_secure,omitempty"`
	// Set to indicate the future transaction type usage for the card being set up.
	SetupCredentialUsage *string `form:"setup_credential_usage" json:"setup_credential_usage,omitempty"`
	// If 3D Secure authentication was performed with a third-party provider,
	// the authentication details to use for this setup.
	ThreeDSecure *SetupIntentUpdatePaymentMethodOptionsCardThreeDSecureParams `form:"three_d_secure" json:"three_d_secure,omitempty"`
}

// If this is a `card_present` PaymentMethod, this sub-hash contains details about the card-present payment method options.
type SetupIntentUpdatePaymentMethodOptionsCardPresentParams struct{}

// On-demand details if setting up a payment method for on-demand payments.
type SetupIntentUpdatePaymentMethodOptionsKlarnaOnDemandParams struct {
	// Your average amount value. You can use a value across your customer base, or segment based on customer type, country, etc.
	AverageAmount *int64 `form:"average_amount" json:"average_amount,omitempty"`
	// The maximum value you may charge a customer per purchase. You can use a value across your customer base, or segment based on customer type, country, etc.
	MaximumAmount *int64 `form:"maximum_amount" json:"maximum_amount,omitempty"`
	// The lowest or minimum value you may charge a customer per purchase. You can use a value across your customer base, or segment based on customer type, country, etc.
	MinimumAmount *int64 `form:"minimum_amount" json:"minimum_amount,omitempty"`
	// Interval at which the customer is making purchases
	PurchaseInterval *string `form:"purchase_interval" json:"purchase_interval,omitempty"`
	// The number of `purchase_interval` between charges
	PurchaseIntervalCount *int64 `form:"purchase_interval_count" json:"purchase_interval_count,omitempty"`
}

// Describes the upcoming charge for this subscription.
type SetupIntentUpdatePaymentMethodOptionsKlarnaSubscriptionNextBillingParams struct {
	// The amount of the next charge for the subscription.
	Amount *int64 `form:"amount" json:"amount"`
	// The date of the next charge for the subscription in YYYY-MM-DD format.
	Date *string `form:"date" json:"date"`
}

// Subscription details if setting up or charging a subscription
type SetupIntentUpdatePaymentMethodOptionsKlarnaSubscriptionParams struct {
	// Unit of time between subscription charges.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals (specified in the `interval` attribute) between subscription charges. For example, `interval=month` and `interval_count=3` charges every 3 months.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Name for subscription.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes the upcoming charge for this subscription.
	NextBilling *SetupIntentUpdatePaymentMethodOptionsKlarnaSubscriptionNextBillingParams `form:"next_billing" json:"next_billing"`
	// A non-customer-facing reference to correlate subscription charges in the Klarna app. Use a value that persists across subscription charges.
	Reference *string `form:"reference" json:"reference"`
}

// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method options.
type SetupIntentUpdatePaymentMethodOptionsKlarnaParams struct {
	// The currency of the SetupIntent. Three letter ISO currency code.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// On-demand details if setting up a payment method for on-demand payments.
	OnDemand *SetupIntentUpdatePaymentMethodOptionsKlarnaOnDemandParams `form:"on_demand" json:"on_demand,omitempty"`
	// Preferred language of the Klarna authorization page that the customer is redirected to
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// Subscription details if setting up or charging a subscription
	Subscriptions []*SetupIntentUpdatePaymentMethodOptionsKlarnaSubscriptionParams `form:"subscriptions" json:"subscriptions,omitempty"`
	UnsetFields   []SetupIntentUpdatePaymentMethodOptionsKlarnaParamsUnsetField    `form:"-" json:"-"`
}

// SetupIntentUpdatePaymentMethodOptionsKlarnaParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdatePaymentMethodOptionsKlarnaParams.
type SetupIntentUpdatePaymentMethodOptionsKlarnaParamsUnsetField string

const (
	SetupIntentUpdatePaymentMethodOptionsKlarnaParamsUnsetFieldSubscriptions SetupIntentUpdatePaymentMethodOptionsKlarnaParamsUnsetField = "subscriptions"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdatePaymentMethodOptionsKlarnaParams) AddUnsetField(field SetupIntentUpdatePaymentMethodOptionsKlarnaParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `link` PaymentMethod, this sub-hash contains details about the Link payment method options (Link is also known as Onelink in the UK).
type SetupIntentUpdatePaymentMethodOptionsLinkParams struct {
	// [Deprecated] This is a legacy parameter that no longer has any function.
	// Deprecated:
	PersistentToken *string `form:"persistent_token" json:"persistent_token,omitempty"`
}

// If this is a `paypal` PaymentMethod, this sub-hash contains details about the PayPal payment method options.
type SetupIntentUpdatePaymentMethodOptionsPaypalParams struct {
	// The PayPal Billing Agreement ID (BAID). This is an ID generated by PayPal which represents the mandate between the merchant and the customer.
	BillingAgreementID *string `form:"billing_agreement_id" json:"billing_agreement_id,omitempty"`
	Currency           *string `form:"currency" json:"currency,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers []*string `form:"subsellers" json:"subsellers,omitempty"`
}

// Additional fields for Mandate creation.
type SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParams struct {
	// Amount that will be collected. It is required when `amount_type` is `fixed`.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Date, in YYYY-MM-DD format, after which payments will not be collected. Defaults to no end date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// The periodicity at which payments will be collected. Defaults to `adhoc`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// The number of payments that will be made during a payment period. Defaults to 1 except for when `payment_schedule` is `adhoc`. In that case, it defaults to no limit.
	PaymentsPerPeriod *int64 `form:"payments_per_period" json:"payments_per_period,omitempty"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose *string `form:"purpose" json:"purpose,omitempty"`
	// Date, in YYYY-MM-DD format, from which payments will be collected. Defaults to confirmation time.
	StartDate   *string                                                                    `form:"start_date" json:"start_date,omitempty"`
	UnsetFields []SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParams.
type SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField string

const (
	SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmount            SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount"
	SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldAmountType        SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "amount_type"
	SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldEndDate           SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "end_date"
	SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentSchedule   SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payment_schedule"
	SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPaymentsPerPeriod SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "payments_per_period"
	SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldPurpose           SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "purpose"
	SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetFieldStartDate         SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField = "start_date"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParams) AddUnsetField(field SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `payto` SetupIntent, this sub-hash contains details about the PayTo payment method options.
type SetupIntentUpdatePaymentMethodOptionsPaytoParams struct {
	// Additional fields for Mandate creation.
	MandateOptions *SetupIntentUpdatePaymentMethodOptionsPaytoMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for mandate creation.
type SetupIntentUpdatePaymentMethodOptionsPixMandateOptionsParams struct {
	// Amount to be charged for future payments. Required when `amount_type=fixed`. If not provided for `amount_type=maximum`, defaults to 40000.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax. Defaults to `never`.
	AmountIncludesIof *string `form:"amount_includes_iof" json:"amount_includes_iof,omitempty"`
	// Type of amount. Defaults to `maximum`.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Only `brl` is supported currently.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate *string `form:"end_date" json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged. Defaults to `monthly`.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Subscription name displayed to buyers in their bank app. Defaults to the displayable business name.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Start date of the mandate, in `YYYY-MM-DD`. Start date should be at least 3 days in the future. Defaults to 3 days after the current date.
	StartDate *string `form:"start_date" json:"start_date,omitempty"`
}

// If this is a `pix` SetupIntent, this sub-hash contains details about the Pix payment method options.
type SetupIntentUpdatePaymentMethodOptionsPixParams struct {
	// Additional fields for mandate creation.
	MandateOptions *SetupIntentUpdatePaymentMethodOptionsPixMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for Mandate creation
type SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix *string                                                                        `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParams.
type SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField string

const (
	SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetFieldReferencePrefix SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParams) AddUnsetField(field SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If this is a `sepa_debit` SetupIntent, this sub-hash contains details about the SEPA Debit payment method options.
type SetupIntentUpdatePaymentMethodOptionsSEPADebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *SetupIntentUpdatePaymentMethodOptionsSEPADebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Additional fields for mandate creation.
type SetupIntentUpdatePaymentMethodOptionsStripeBalanceMandateOptionsParams struct {
	// The ID of the Stripe Balance Debit Agreement used for this mandate.
	StripeBalanceDebitAgreement *string `form:"stripe_balance_debit_agreement" json:"stripe_balance_debit_agreement,omitempty"`
}

// If this is a `stripe_balance` PaymentMethod, this sub-hash contains details about the Stripe Balance payment method options.
type SetupIntentUpdatePaymentMethodOptionsStripeBalanceParams struct {
	// Additional fields for mandate creation.
	MandateOptions *SetupIntentUpdatePaymentMethodOptionsStripeBalanceMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate
type SetupIntentUpdatePaymentMethodOptionsUpiMandateOptionsParams struct {
	// Amount to be charged for future payments.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType *string `form:"amount_type" json:"amount_type,omitempty"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description *string `form:"description" json:"description,omitempty"`
	// End date of the mandate or subscription.
	EndDate *int64 `form:"end_date" json:"end_date,omitempty"`
}

// If this is a `upi` SetupIntent, this sub-hash contains details about the UPI payment method options.
type SetupIntentUpdatePaymentMethodOptionsUpiParams struct {
	// Configuration options for setting up an eMandate
	MandateOptions   *SetupIntentUpdatePaymentMethodOptionsUpiMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	SetupFutureUsage *string                                                       `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []SetupIntentUpdatePaymentMethodOptionsUpiParamsUnsetField    `form:"-" json:"-"`
}

// SetupIntentUpdatePaymentMethodOptionsUpiParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdatePaymentMethodOptionsUpiParams.
type SetupIntentUpdatePaymentMethodOptionsUpiParamsUnsetField string

const (
	SetupIntentUpdatePaymentMethodOptionsUpiParamsUnsetFieldSetupFutureUsage SetupIntentUpdatePaymentMethodOptionsUpiParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdatePaymentMethodOptionsUpiParams) AddUnsetField(field SetupIntentUpdatePaymentMethodOptionsUpiParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Provide filters for the linked accounts that the customer can select for the payment method.
type SetupIntentUpdatePaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams struct {
	// The account subcategories to use to filter for selectable accounts. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []*string `form:"account_subcategories" json:"account_subcategories,omitempty"`
	// ID of the institution to use to filter for selectable accounts.
	Institution *string `form:"institution" json:"institution,omitempty"`
}

// Customize manual entry behavior
type SetupIntentUpdatePaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryParams struct {
	// Settings for configuring manual entry of account details.
	Mode *string `form:"mode" json:"mode"`
}

// Additional fields for Financial Connections Session creation
type SetupIntentUpdatePaymentMethodOptionsUSBankAccountFinancialConnectionsParams struct {
	// Provide filters for the linked accounts that the customer can select for the payment method.
	Filters *SetupIntentUpdatePaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersParams `form:"filters" json:"filters,omitempty"`
	// Customize manual entry behavior
	ManualEntry *SetupIntentUpdatePaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryParams `form:"manual_entry" json:"manual_entry,omitempty"`
	// The list of permissions to request. If this parameter is passed, the `payment_method` permission must be included. Valid permissions include: `balances`, `ownership`, `payment_method`, and `transactions`.
	Permissions []*string `form:"permissions" json:"permissions,omitempty"`
	// List of data features that you would like to retrieve upon account creation.
	Prefetch []*string `form:"prefetch" json:"prefetch,omitempty"`
	// For webview integrations only. Upon completing OAuth login in the native browser, the user will be redirected to this URL to return to your app.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// Additional fields for Mandate creation
type SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParams struct {
	// The method used to collect offline mandate customer acceptance.
	CollectionMethod *string                                                                            `form:"collection_method" json:"collection_method,omitempty"`
	UnsetFields      []SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParams.
type SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField string

const (
	SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetFieldCollectionMethod SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField = "collection_method"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParams) AddUnsetField(field SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for network related functions
type SetupIntentUpdatePaymentMethodOptionsUSBankAccountNetworksParams struct {
	// Triggers validations to run across the selected networks
	Requested []*string `form:"requested" json:"requested,omitempty"`
}

// If this is a `us_bank_account` SetupIntent, this sub-hash contains details about the US bank account payment method options.
type SetupIntentUpdatePaymentMethodOptionsUSBankAccountParams struct {
	// Additional fields for Financial Connections Session creation
	FinancialConnections *SetupIntentUpdatePaymentMethodOptionsUSBankAccountFinancialConnectionsParams `form:"financial_connections" json:"financial_connections,omitempty"`
	// Additional fields for Mandate creation
	MandateOptions *SetupIntentUpdatePaymentMethodOptionsUSBankAccountMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Additional fields for network related functions
	Networks *SetupIntentUpdatePaymentMethodOptionsUSBankAccountNetworksParams `form:"networks" json:"networks,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod *string `form:"verification_method" json:"verification_method,omitempty"`
}

// Details of the Vipps agreement to create.
type SetupIntentUpdatePaymentMethodOptionsVippsMandateOptionsParams struct {
	// Three-letter ISO currency code for the agreement, in lowercase.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// HTTPS URL where the customer can manage the agreement. Required for Norwegian merchants.
	ManagementURL *string `form:"management_url" json:"management_url,omitempty"`
	// Product name displayed when the customer approves the agreement.
	ProductName *string `form:"product_name" json:"product_name,omitempty"`
}

// Details of the Vipps agreement to create.
type SetupIntentUpdatePaymentMethodOptionsVippsParams struct {
	// Details of the Vipps agreement to create.
	MandateOptions *SetupIntentUpdatePaymentMethodOptionsVippsMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
}

// Payment method-specific configuration for this SetupIntent.
type SetupIntentUpdatePaymentMethodOptionsParams struct {
	// If this is a `acss_debit` SetupIntent, this sub-hash contains details about the ACSS Debit payment method options.
	ACSSDebit *SetupIntentUpdatePaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If this is a `amazon_pay` SetupIntent, this sub-hash contains details about the AmazonPay payment method options.
	AmazonPay *SetupIntentUpdatePaymentMethodOptionsAmazonPayParams `form:"amazon_pay" json:"amazon_pay,omitempty"`
	// If this is a `bacs_debit` SetupIntent, this sub-hash contains details about the Bacs Debit payment method options.
	BACSDebit *SetupIntentUpdatePaymentMethodOptionsBACSDebitParams `form:"bacs_debit" json:"bacs_debit,omitempty"`
	// If this is a `bizum` SetupIntent, this sub-hash contains details about the Bizum payment method options.
	Bizum *SetupIntentUpdatePaymentMethodOptionsBizumParams `form:"bizum" json:"bizum,omitempty"`
	// If this is a `blik` PaymentMethod, this hash contains details about the BLIK payment method.
	BLIK *SetupIntentUpdatePaymentMethodOptionsBLIKParams `form:"blik" json:"blik,omitempty"`
	// Configuration for any card setup attempted on this SetupIntent.
	Card *SetupIntentUpdatePaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// If this is a `card_present` PaymentMethod, this sub-hash contains details about the card-present payment method options.
	CardPresent *SetupIntentUpdatePaymentMethodOptionsCardPresentParams `form:"card_present" json:"card_present,omitempty"`
	// If this is a `klarna` PaymentMethod, this hash contains details about the Klarna payment method options.
	Klarna *SetupIntentUpdatePaymentMethodOptionsKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If this is a `link` PaymentMethod, this sub-hash contains details about the Link payment method options (Link is also known as Onelink in the UK).
	Link *SetupIntentUpdatePaymentMethodOptionsLinkParams `form:"link" json:"link,omitempty"`
	// If this is a `paypal` PaymentMethod, this sub-hash contains details about the PayPal payment method options.
	Paypal *SetupIntentUpdatePaymentMethodOptionsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If this is a `payto` SetupIntent, this sub-hash contains details about the PayTo payment method options.
	Payto *SetupIntentUpdatePaymentMethodOptionsPaytoParams `form:"payto" json:"payto,omitempty"`
	// If this is a `pix` SetupIntent, this sub-hash contains details about the Pix payment method options.
	Pix *SetupIntentUpdatePaymentMethodOptionsPixParams `form:"pix" json:"pix,omitempty"`
	// If this is a `sepa_debit` SetupIntent, this sub-hash contains details about the SEPA Debit payment method options.
	SEPADebit *SetupIntentUpdatePaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If this is a `stripe_balance` PaymentMethod, this sub-hash contains details about the Stripe Balance payment method options.
	StripeBalance *SetupIntentUpdatePaymentMethodOptionsStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
	// If this is a `upi` SetupIntent, this sub-hash contains details about the UPI payment method options.
	Upi *SetupIntentUpdatePaymentMethodOptionsUpiParams `form:"upi" json:"upi,omitempty"`
	// If this is a `us_bank_account` SetupIntent, this sub-hash contains details about the US bank account payment method options.
	USBankAccount *SetupIntentUpdatePaymentMethodOptionsUSBankAccountParams `form:"us_bank_account" json:"us_bank_account,omitempty"`
	// Details of the Vipps agreement to create.
	Vipps *SetupIntentUpdatePaymentMethodOptionsVippsParams `form:"vipps" json:"vipps,omitempty"`
}

// French meal voucher benefit details for this SetupIntent.
type SetupIntentUpdateSetupDetailsBenefitFRMealVoucherParams struct {
	// Whether to enable meal voucher benefit for this setup intent.
	Enabled *string `form:"enabled" json:"enabled,omitempty"`
	// The 14-digit SIRET of the meal voucher acceptor.
	Siret *string `form:"siret" json:"siret,omitempty"`
}

// Benefit details for this SetupIntent
type SetupIntentUpdateSetupDetailsBenefitParams struct {
	// French meal voucher benefit details for this SetupIntent.
	FRMealVoucher *SetupIntentUpdateSetupDetailsBenefitFRMealVoucherParams `form:"fr_meal_voucher" json:"fr_meal_voucher,omitempty"`
	UnsetFields   []SetupIntentUpdateSetupDetailsBenefitParamsUnsetField   `form:"-" json:"-"`
}

// SetupIntentUpdateSetupDetailsBenefitParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdateSetupDetailsBenefitParams.
type SetupIntentUpdateSetupDetailsBenefitParamsUnsetField string

const (
	SetupIntentUpdateSetupDetailsBenefitParamsUnsetFieldFRMealVoucher SetupIntentUpdateSetupDetailsBenefitParamsUnsetField = "fr_meal_voucher"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdateSetupDetailsBenefitParams) AddUnsetField(field SetupIntentUpdateSetupDetailsBenefitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Provides industry-specific information about the SetupIntent.
type SetupIntentUpdateSetupDetailsParams struct {
	// Benefit details for this SetupIntent
	Benefit *SetupIntentUpdateSetupDetailsBenefitParams `form:"benefit" json:"benefit,omitempty"`
	// The ID of the Payment Location for this SetupIntent.
	Location *string `form:"location" json:"location,omitempty"`
}

// Updates a SetupIntent object.
type SetupIntentUpdateParams struct {
	Params `form:"*"`
	// The list of payment method types to allow for this SetupIntent. Stripe will only use methods in this list when determining the payment methods to offer. A list of valid payment method types can be found [here](https://docs.stripe.com/api/payment_methods/object#payment_method_object-type).
	AllowedPaymentMethodTypes []*string `form:"allowed_payment_method_types" json:"allowed_payment_method_types,omitempty"`
	// If present, the SetupIntent's payment method will be attached to the in-context Stripe Account.
	//
	// It can only be used for this Stripe Account's own money movement flows like InboundTransfer and OutboundTransfers. It cannot be set to true when setting up a PaymentMethod for a Customer, and defaults to false when attaching a PaymentMethod to a Customer.
	AttachToSelf *bool `form:"attach_to_self" json:"attach_to_self,omitempty"`
	// ID of the Customer this SetupIntent belongs to, if one exists.
	//
	// If present, the SetupIntent's payment method will be attached to the Customer on successful setup. Payment methods attached to other Customers cannot be used with this SetupIntent.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// ID of the Account this SetupIntent belongs to, if one exists.
	//
	// If present, the SetupIntent's payment method will be attached to the Account on successful setup. Payment methods attached to other Accounts cannot be used with this SetupIntent.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// The list of payment method types to exclude from use with this SetupIntent.
	ExcludedPaymentMethodTypes []*string `form:"excluded_payment_method_types" json:"excluded_payment_method_types,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Indicates the directions of money movement for which this payment method is intended to be used.
	//
	// Include `inbound` if you intend to use the payment method as the origin to pull funds from. Include `outbound` if you intend to use the payment method as the destination to send funds to. You can include both if you intend to use the payment method for both purposes.
	FlowDirections []*string `form:"flow_directions" json:"flow_directions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The ID of a PaymentMethod to attach to this SetupIntent. To unset this field to null, pass in an empty string.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// The ID of the [payment method configuration](https://docs.stripe.com/api/payment_method_configurations) to use with this SetupIntent.
	PaymentMethodConfiguration *string `form:"payment_method_configuration" json:"payment_method_configuration,omitempty"`
	// When included, this hash creates a PaymentMethod that is set as the [`payment_method`](https://docs.stripe.com/api/setup_intents/object#setup_intent_object-payment_method)
	// value in the SetupIntent.
	PaymentMethodData *SetupIntentUpdatePaymentMethodDataParams `form:"payment_method_data" json:"payment_method_data,omitempty"`
	// Payment method-specific configuration for this SetupIntent.
	PaymentMethodOptions *SetupIntentUpdatePaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// Provides industry-specific information about the SetupIntent.
	SetupDetails *SetupIntentUpdateSetupDetailsParams `form:"setup_details" json:"setup_details,omitempty"`
	UnsetFields  []SetupIntentUpdateParamsUnsetField  `form:"-" json:"-"`
}

// SetupIntentUpdateParamsUnsetField is the list of fields that can be cleared/unset on SetupIntentUpdateParams.
type SetupIntentUpdateParamsUnsetField string

const (
	SetupIntentUpdateParamsUnsetFieldAllowedPaymentMethodTypes  SetupIntentUpdateParamsUnsetField = "allowed_payment_method_types"
	SetupIntentUpdateParamsUnsetFieldExcludedPaymentMethodTypes SetupIntentUpdateParamsUnsetField = "excluded_payment_method_types"
	SetupIntentUpdateParamsUnsetFieldMetadata                   SetupIntentUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *SetupIntentUpdateParams) AddUnsetField(field SetupIntentUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *SetupIntentUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *SetupIntentUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for dynamic payment methods compatible with this Setup Intent
type SetupIntentAutomaticPaymentMethods struct {
	// Controls whether this SetupIntent will accept redirect-based payment methods.
	//
	// Redirect-based payment methods may require your customer to be redirected to a payment method's app or site for authentication or additional steps. To [confirm](https://docs.stripe.com/api/setup_intents/confirm) this SetupIntent, you may be required to provide a `return_url` to redirect customers back to your site after they authenticate or complete the setup.
	AllowRedirects SetupIntentAutomaticPaymentMethodsAllowRedirects `json:"allow_redirects,omitempty"`
	// Automatically calculates compatible payment methods
	Enabled bool `json:"enabled"`
}
type SetupIntentManagedPayments struct {
	// Set to `true` to enable [Managed Payments](https://docs.stripe.com/payments/managed-payments), Stripe's merchant of record solution, for this session.
	Enabled bool `json:"enabled"`
}
type SetupIntentNextActionBLIKAuthorize struct{}
type SetupIntentNextActionCashAppHandleRedirectOrDisplayQRCodeQRCode struct {
	// The date (unix timestamp) when the QR code expires.
	ExpiresAt int64 `json:"expires_at"`
	// The image_url_png string used to render QR code
	ImageURLPNG string `json:"image_url_png"`
	// The image_url_svg string used to render QR code
	ImageURLSVG string `json:"image_url_svg"`
}
type SetupIntentNextActionCashAppHandleRedirectOrDisplayQRCode struct {
	// The URL to the hosted Cash App Pay instructions page, which allows customers to view the QR code, and supports QR code refreshing on expiration.
	HostedInstructionsURL string `json:"hosted_instructions_url"`
	// The url for mobile redirect based auth
	MobileAuthURL string                                                           `json:"mobile_auth_url"`
	QRCode        *SetupIntentNextActionCashAppHandleRedirectOrDisplayQRCodeQRCode `json:"qr_code"`
}
type SetupIntentNextActionPixDisplayQRCode struct {
	// The raw data string used to generate QR code, it should be used together with QR code library.
	Data string `json:"data"`
	// The date (unix timestamp) when the PIX expires.
	ExpiresAt int64 `json:"expires_at"`
	// The URL to the hosted pix instructions page, which allows customers to view the pix QR code.
	HostedInstructionsURL string `json:"hosted_instructions_url"`
	// The image_url_png string used to render png QR code
	ImageURLPNG string `json:"image_url_png"`
	// The image_url_svg string used to render svg QR code
	ImageURLSVG string `json:"image_url_svg"`
}
type SetupIntentNextActionRedirectToURL struct {
	// If the customer does not exit their browser while authenticating, they will be redirected to this specified URL after completion.
	ReturnURL string `json:"return_url"`
	// The URL you must redirect your customer to in order to authenticate.
	URL string `json:"url"`
}
type SetupIntentNextActionSwishAwaitAuthorization struct{}
type SetupIntentNextActionSwishHandleRedirectOrDisplayQRCodeQRCode struct {
	// The raw data string used to generate QR code, it should be used together with QR code library.
	Data string `json:"data"`
	// The timestamp at which the QR code expires.
	ExpiresAt int64 `json:"expires_at"`
	// The image_url_png string used to render QR code
	ImageURLPNG string `json:"image_url_png"`
	// The image_url_svg string used to render QR code
	ImageURLSVG string `json:"image_url_svg"`
}
type SetupIntentNextActionSwishHandleRedirectOrDisplayQRCode struct {
	// The URL to the hosted Swish instructions page, which allows customers to view the QR code.
	HostedInstructionsURL string `json:"hosted_instructions_url"`
	// The url for mobile redirect based auth (for internal use only and not typically available in standard API requests).
	MobileAuthURL string                                                         `json:"mobile_auth_url"`
	QRCode        *SetupIntentNextActionSwishHandleRedirectOrDisplayQRCodeQRCode `json:"qr_code"`
}
type SetupIntentNextActionUpiHandleRedirectOrDisplayQRCodeQRCode struct {
	// The date (unix timestamp) when the QR code expires.
	ExpiresAt int64 `json:"expires_at"`
	// The image_url_png string used to render QR code
	ImageURLPNG string `json:"image_url_png"`
	// The image_url_svg string used to render QR code
	ImageURLSVG string `json:"image_url_svg"`
}
type SetupIntentNextActionUpiHandleRedirectOrDisplayQRCode struct {
	// The URL to the hosted UPI instructions page, which allows customers to view the QR code.
	HostedInstructionsURL string                                                       `json:"hosted_instructions_url"`
	QRCode                *SetupIntentNextActionUpiHandleRedirectOrDisplayQRCodeQRCode `json:"qr_code"`
}
type SetupIntentNextActionVerifyWithMicrodeposits struct {
	// The timestamp when the microdeposits are expected to land. Null for instant microdeposits.
	ArrivalDate int64 `json:"arrival_date"`
	// The URL for the hosted verification page, which allows customers to verify their bank account.
	HostedVerificationURL string `json:"hosted_verification_url"`
	// The type of the microdeposit sent to the customer. Used to distinguish between different verification methods.
	MicrodepositType SetupIntentNextActionVerifyWithMicrodepositsMicrodepositType `json:"microdeposit_type"`
}
type SetupIntentNextActionWeChatPayHandleAppRedirect struct {
	// Session ID of the WeChat Pay signing session
	SessionID string `json:"session_id"`
}

// If present, this property tells you what actions you need to take in order for your customer to continue payment setup.
type SetupIntentNextAction struct {
	BLIKAuthorize                        *SetupIntentNextActionBLIKAuthorize                        `json:"blik_authorize,omitempty"`
	CashAppHandleRedirectOrDisplayQRCode *SetupIntentNextActionCashAppHandleRedirectOrDisplayQRCode `json:"cashapp_handle_redirect_or_display_qr_code,omitempty"`
	PixDisplayQRCode                     *SetupIntentNextActionPixDisplayQRCode                     `json:"pix_display_qr_code,omitempty"`
	RedirectToURL                        *SetupIntentNextActionRedirectToURL                        `json:"redirect_to_url,omitempty"`
	SwishAwaitAuthorization              *SetupIntentNextActionSwishAwaitAuthorization              `json:"swish_await_authorization,omitempty"`
	SwishHandleRedirectOrDisplayQRCode   *SetupIntentNextActionSwishHandleRedirectOrDisplayQRCode   `json:"swish_handle_redirect_or_display_qr_code,omitempty"`
	// Type of the next action to perform. Refer to the other child attributes under `next_action` for available values. Examples include: `redirect_to_url`, `use_stripe_sdk`, `alipay_handle_redirect`, `oxxo_display_details`, or `verify_with_microdeposits`.
	Type                             SetupIntentNextActionType                              `json:"type"`
	UpiHandleRedirectOrDisplayQRCode *SetupIntentNextActionUpiHandleRedirectOrDisplayQRCode `json:"upi_handle_redirect_or_display_qr_code,omitempty"`
	// When confirming a SetupIntent with Stripe.js, Stripe.js depends on the contents of this dictionary to invoke authentication flows. The shape of the contents is subject to change and is only intended to be used by Stripe.js.
	UseStripeSDK               map[string]any                                   `json:"use_stripe_sdk,omitempty"`
	VerifyWithMicrodeposits    *SetupIntentNextActionVerifyWithMicrodeposits    `json:"verify_with_microdeposits,omitempty"`
	WeChatPayHandleAppRedirect *SetupIntentNextActionWeChatPayHandleAppRedirect `json:"wechat_pay_handle_app_redirect,omitempty"`
}

// Information about the [payment method configuration](https://docs.stripe.com/api/payment_method_configurations) used for this Setup Intent.
type SetupIntentPaymentMethodConfigurationDetails struct {
	// ID of the payment method configuration used.
	ID string `json:"id"`
	// ID of the parent payment method configuration used.
	Parent string `json:"parent"`
}
type SetupIntentPaymentMethodOptionsACSSDebitMandateOptions struct {
	// A URL for custom mandate text
	CustomMandateURL string `json:"custom_mandate_url,omitempty"`
	// List of Stripe products where this mandate can be selected automatically.
	DefaultFor []SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsDefaultFor `json:"default_for,omitempty"`
	// Description of the interval. Only required if the 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription string `json:"interval_description"`
	// Payment schedule for the mandate.
	PaymentSchedule SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule `json:"payment_schedule"`
	// Transaction type of the mandate.
	TransactionType SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsTransactionType `json:"transaction_type"`
}
type SetupIntentPaymentMethodOptionsACSSDebit struct {
	// Currency supported by the bank account
	Currency       SetupIntentPaymentMethodOptionsACSSDebitCurrency        `json:"currency"`
	MandateOptions *SetupIntentPaymentMethodOptionsACSSDebitMandateOptions `json:"mandate_options,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod SetupIntentPaymentMethodOptionsACSSDebitVerificationMethod `json:"verification_method,omitempty"`
}
type SetupIntentPaymentMethodOptionsAmazonPay struct{}
type SetupIntentPaymentMethodOptionsBACSDebitFinancialConnections struct {
	ReturnURL string `json:"return_url,omitempty"`
}
type SetupIntentPaymentMethodOptionsBACSDebitMandateOptions struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'DDIC' or 'STRIPE'.
	ReferencePrefix string `json:"reference_prefix,omitempty"`
}
type SetupIntentPaymentMethodOptionsBACSDebit struct {
	FinancialConnections *SetupIntentPaymentMethodOptionsBACSDebitFinancialConnections `json:"financial_connections,omitempty"`
	MandateOptions       *SetupIntentPaymentMethodOptionsBACSDebitMandateOptions       `json:"mandate_options,omitempty"`
	VerificationMethod   SetupIntentPaymentMethodOptionsBACSDebitVerificationMethod    `json:"verification_method,omitempty"`
}
type SetupIntentPaymentMethodOptionsBizum struct{}
type SetupIntentPaymentMethodOptionsBLIKMandateOptions struct {
	// Date at which the mandate expires.
	ExpiresAt int64 `json:"expires_at"`
	// Type of the mandate.
	Type SetupIntentPaymentMethodOptionsBLIKMandateOptionsType `json:"type"`
}
type SetupIntentPaymentMethodOptionsBLIK struct {
	MandateOptions *SetupIntentPaymentMethodOptionsBLIKMandateOptions `json:"mandate_options,omitempty"`
}

// Configuration options for setting up an eMandate for cards issued in India.
type SetupIntentPaymentMethodOptionsCardMandateOptions struct {
	// Amount to be charged for future payments, specified in the presentment currency.
	Amount int64 `json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType SetupIntentPaymentMethodOptionsCardMandateOptionsAmountType `json:"amount_type"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description string `json:"description"`
	// End date of the mandate or subscription. If not provided, the mandate will be active until canceled. If provided, end date should be after start date.
	EndDate int64 `json:"end_date"`
	// Specifies payment frequency. One of `day`, `week`, `month`, `year`, or `sporadic`.
	Interval SetupIntentPaymentMethodOptionsCardMandateOptionsInterval `json:"interval"`
	// The number of intervals between payments. For example, `interval=month` and `interval_count=3` indicates one payment every three months. Maximum of one year interval allowed (1 year, 12 months, or 52 weeks). This parameter is optional when `interval=sporadic`.
	IntervalCount int64 `json:"interval_count"`
	// Unique identifier for the mandate or subscription.
	Reference string `json:"reference"`
	// Start date of the mandate or subscription. Start date should not be lesser than yesterday.
	StartDate int64 `json:"start_date"`
	// Specifies the type of mandates supported. Possible values are `india`.
	SupportedTypes []SetupIntentPaymentMethodOptionsCardMandateOptionsSupportedType `json:"supported_types"`
}
type SetupIntentPaymentMethodOptionsCard struct {
	// Configuration options for setting up an eMandate for cards issued in India.
	MandateOptions *SetupIntentPaymentMethodOptionsCardMandateOptions `json:"mandate_options"`
	// Selected network to process this SetupIntent on. Depends on the available networks of the card attached to the setup intent. Can be only set confirm-time.
	Network SetupIntentPaymentMethodOptionsCardNetwork `json:"network"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. If not provided, this value defaults to `automatic`. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure SetupIntentPaymentMethodOptionsCardRequestThreeDSecure `json:"request_three_d_secure"`
	// Set to indicate the future transaction type usage for the card being set up.
	SetupCredentialUsage SetupIntentPaymentMethodOptionsCardSetupCredentialUsage `json:"setup_credential_usage,omitempty"`
}
type SetupIntentPaymentMethodOptionsCardPresent struct{}
type SetupIntentPaymentMethodOptionsKlarna struct {
	// The currency of the setup intent. Three letter ISO currency code.
	Currency Currency `json:"currency"`
	// Preferred locale of the Klarna checkout page that the customer is redirected to.
	PreferredLocale string `json:"preferred_locale"`
}
type SetupIntentPaymentMethodOptionsLink struct {
	// [Deprecated] This is a legacy parameter that no longer has any function.
	// Deprecated:
	PersistentToken string `json:"persistent_token"`
}
type SetupIntentPaymentMethodOptionsPaypal struct {
	// The PayPal Billing Agreement ID (BAID). This is an ID generated by PayPal which represents the mandate between the merchant and the customer.
	BillingAgreementID string `json:"billing_agreement_id"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers []string `json:"subsellers,omitempty"`
}
type SetupIntentPaymentMethodOptionsPaytoMandateOptions struct {
	// Amount that will be collected. It is required when `amount_type` is `fixed`.
	Amount int64 `json:"amount"`
	// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
	AmountType SetupIntentPaymentMethodOptionsPaytoMandateOptionsAmountType `json:"amount_type"`
	// Date, in YYYY-MM-DD format, after which payments will not be collected. Defaults to no end date.
	EndDate string `json:"end_date"`
	// The periodicity at which payments will be collected. Defaults to `adhoc`.
	PaymentSchedule SetupIntentPaymentMethodOptionsPaytoMandateOptionsPaymentSchedule `json:"payment_schedule"`
	// The number of payments that will be made during a payment period. Defaults to 1 except for when `payment_schedule` is `adhoc`. In that case, it defaults to no limit.
	PaymentsPerPeriod int64 `json:"payments_per_period"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose SetupIntentPaymentMethodOptionsPaytoMandateOptionsPurpose `json:"purpose"`
	// Date, in YYYY-MM-DD format, from which payments will be collected. Defaults to confirmation time.
	StartDate string `json:"start_date"`
}
type SetupIntentPaymentMethodOptionsPayto struct {
	MandateOptions *SetupIntentPaymentMethodOptionsPaytoMandateOptions `json:"mandate_options,omitempty"`
}
type SetupIntentPaymentMethodOptionsPixMandateOptions struct {
	// Amount to be charged for future payments.
	Amount int64 `json:"amount,omitempty"`
	// Determines if the amount includes the IOF tax.
	AmountIncludesIof SetupIntentPaymentMethodOptionsPixMandateOptionsAmountIncludesIof `json:"amount_includes_iof,omitempty"`
	// Type of amount.
	AmountType SetupIntentPaymentMethodOptionsPixMandateOptionsAmountType `json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase.
	Currency Currency `json:"currency,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`.
	EndDate string `json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged.
	PaymentSchedule SetupIntentPaymentMethodOptionsPixMandateOptionsPaymentSchedule `json:"payment_schedule,omitempty"`
	// Subscription name displayed to buyers in their bank app.
	Reference string `json:"reference,omitempty"`
	// Start date of the mandate, in `YYYY-MM-DD`.
	StartDate string `json:"start_date,omitempty"`
}
type SetupIntentPaymentMethodOptionsPix struct {
	MandateOptions *SetupIntentPaymentMethodOptionsPixMandateOptions `json:"mandate_options,omitempty"`
}
type SetupIntentPaymentMethodOptionsSEPADebitMandateOptions struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix string `json:"reference_prefix,omitempty"`
}
type SetupIntentPaymentMethodOptionsSEPADebit struct {
	MandateOptions *SetupIntentPaymentMethodOptionsSEPADebitMandateOptions `json:"mandate_options,omitempty"`
}
type SetupIntentPaymentMethodOptionsStripeBalanceMandateOptions struct {
	// The ID of the Stripe Balance Debit Agreement used for this mandate.
	StripeBalanceDebitAgreement string `json:"stripe_balance_debit_agreement,omitempty"`
}
type SetupIntentPaymentMethodOptionsStripeBalance struct {
	MandateOptions *SetupIntentPaymentMethodOptionsStripeBalanceMandateOptions `json:"mandate_options,omitempty"`
}
type SetupIntentPaymentMethodOptionsUpiMandateOptions struct {
	// Amount to be charged for future payments.
	Amount int64 `json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType SetupIntentPaymentMethodOptionsUpiMandateOptionsAmountType `json:"amount_type"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description string `json:"description"`
	// End date of the mandate or subscription.
	EndDate int64 `json:"end_date"`
}
type SetupIntentPaymentMethodOptionsUpi struct {
	MandateOptions *SetupIntentPaymentMethodOptionsUpiMandateOptions `json:"mandate_options,omitempty"`
}
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters struct {
	// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory `json:"account_subcategories,omitempty"`
	// The institution to use to filter for possible accounts to link.
	Institution string `json:"institution,omitempty"`
}
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntry struct {
	// Settings for configuring manual entry of account details.
	Mode SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntryMode `json:"mode,omitempty"`
}
type SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnections struct {
	Filters     *SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters     `json:"filters,omitempty"`
	ManualEntry *SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsManualEntry `json:"manual_entry,omitempty"`
	// The list of permissions to request. The `payment_method` permission must be included.
	Permissions []SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission `json:"permissions,omitempty"`
	// Data features requested to be retrieved upon account creation.
	Prefetch []SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch `json:"prefetch"`
	// For webview integrations only. Upon completing OAuth login in the native browser, the user will be redirected to this URL to return to your app.
	ReturnURL string `json:"return_url,omitempty"`
}
type SetupIntentPaymentMethodOptionsUSBankAccountMandateOptions struct {
	// Mandate collection method
	CollectionMethod SetupIntentPaymentMethodOptionsUSBankAccountMandateOptionsCollectionMethod `json:"collection_method,omitempty"`
}
type SetupIntentPaymentMethodOptionsUSBankAccount struct {
	FinancialConnections *SetupIntentPaymentMethodOptionsUSBankAccountFinancialConnections `json:"financial_connections,omitempty"`
	MandateOptions       *SetupIntentPaymentMethodOptionsUSBankAccountMandateOptions       `json:"mandate_options,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod SetupIntentPaymentMethodOptionsUSBankAccountVerificationMethod `json:"verification_method,omitempty"`
}
type SetupIntentPaymentMethodOptionsVippsMandateOptions struct {
	// Three-letter ISO currency code for the agreement, in lowercase.
	Currency Currency `json:"currency,omitempty"`
	// HTTPS URL where the customer can manage the agreement. Required for Norwegian merchants.
	ManagementURL string `json:"management_url,omitempty"`
	// Product name displayed when the customer approves the agreement.
	ProductName string `json:"product_name,omitempty"`
}
type SetupIntentPaymentMethodOptionsVipps struct {
	MandateOptions *SetupIntentPaymentMethodOptionsVippsMandateOptions `json:"mandate_options,omitempty"`
}

// Payment method-specific configuration for this SetupIntent.
type SetupIntentPaymentMethodOptions struct {
	ACSSDebit     *SetupIntentPaymentMethodOptionsACSSDebit     `json:"acss_debit,omitempty"`
	AmazonPay     *SetupIntentPaymentMethodOptionsAmazonPay     `json:"amazon_pay,omitempty"`
	BACSDebit     *SetupIntentPaymentMethodOptionsBACSDebit     `json:"bacs_debit,omitempty"`
	Bizum         *SetupIntentPaymentMethodOptionsBizum         `json:"bizum,omitempty"`
	BLIK          *SetupIntentPaymentMethodOptionsBLIK          `json:"blik,omitempty"`
	Card          *SetupIntentPaymentMethodOptionsCard          `json:"card,omitempty"`
	CardPresent   *SetupIntentPaymentMethodOptionsCardPresent   `json:"card_present,omitempty"`
	Klarna        *SetupIntentPaymentMethodOptionsKlarna        `json:"klarna,omitempty"`
	Link          *SetupIntentPaymentMethodOptionsLink          `json:"link,omitempty"`
	Paypal        *SetupIntentPaymentMethodOptionsPaypal        `json:"paypal,omitempty"`
	Payto         *SetupIntentPaymentMethodOptionsPayto         `json:"payto,omitempty"`
	Pix           *SetupIntentPaymentMethodOptionsPix           `json:"pix,omitempty"`
	SEPADebit     *SetupIntentPaymentMethodOptionsSEPADebit     `json:"sepa_debit,omitempty"`
	StripeBalance *SetupIntentPaymentMethodOptionsStripeBalance `json:"stripe_balance,omitempty"`
	Upi           *SetupIntentPaymentMethodOptionsUpi           `json:"upi,omitempty"`
	USBankAccount *SetupIntentPaymentMethodOptionsUSBankAccount `json:"us_bank_account,omitempty"`
	Vipps         *SetupIntentPaymentMethodOptionsVipps         `json:"vipps,omitempty"`
}

// Redaction status of this SetupIntent. If the SetupIntent isn't redacted, this field is null.
type SetupIntentRedaction struct {
	// Indicates whether this object and its related objects have been redacted or not.
	Status SetupIntentRedactionStatus `json:"status"`
}
type SetupIntentSetupDetailsBenefitFRMealVoucher struct {
	// Whether meal voucher benefit is enabled for this setup intent.
	Enabled SetupIntentSetupDetailsBenefitFRMealVoucherEnabled `json:"enabled,omitempty"`
	// The 14-digit SIRET of the meal voucher acceptor.
	Siret string `json:"siret,omitempty"`
}
type SetupIntentSetupDetailsBenefit struct {
	FRMealVoucher *SetupIntentSetupDetailsBenefitFRMealVoucher `json:"fr_meal_voucher,omitempty"`
}
type SetupIntentSetupDetails struct {
	Benefit *SetupIntentSetupDetailsBenefit `json:"benefit,omitempty"`
	// The Payment Location associated with this SetupIntent.
	Location string `json:"location,omitempty"`
}

// A SetupIntent guides you through the process of setting up and saving a customer's payment credentials for future payments.
// For example, you can use a SetupIntent to set up and save your customer's card without immediately collecting a payment.
// Later, you can use [PaymentIntents](https://docs.stripe.com/api#payment_intents) to drive the payment flow.
//
// Create a SetupIntent when you're ready to collect your customer's payment credentials.
// Don't maintain long-lived, unconfirmed SetupIntents because they might not be valid.
// The SetupIntent transitions through multiple [statuses](https://docs.stripe.com/payments/paymentintents/lifecycle#lifecycle) as it guides
// you through the setup process.
//
// Successful SetupIntents result in payment credentials that are optimized for future payments.
// For example, cardholders in [certain regions](https://stripe.com/guides/strong-customer-authentication) might need to be run through
// [Strong Customer Authentication](https://docs.stripe.com/strong-customer-authentication) during payment method collection
// to streamline later [off-session payments](https://docs.stripe.com/payments/setup-intents).
// If you use the SetupIntent with a [Customer](https://docs.stripe.com/api#setup_intent_object-customer),
// it automatically attaches the resulting payment method to that Customer after successful setup.
// We recommend using SetupIntents or [setup_future_usage](https://docs.stripe.com/api#payment_intent_object-setup_future_usage) on
// PaymentIntents to save payment methods to prevent saving invalid or unoptimized payment methods.
//
// By using SetupIntents, you can reduce friction for your customers, even as regulations change over time.
//
// Related guide: [Setup Intents API](https://docs.stripe.com/payments/setup-intents)
type SetupIntent struct {
	APIResource
	// The list of payment method types to allow for this SetupIntent. Stripe will only use methods in this list when determining the payment methods to offer.
	AllowedPaymentMethodTypes []SetupIntentAllowedPaymentMethodType `json:"allowed_payment_method_types"`
	// ID of the Connect application that created the SetupIntent.
	Application *Application `json:"application"`
	// If present, the SetupIntent's payment method will be attached to the in-context Stripe Account.
	//
	// It can only be used for this Stripe Account's own money movement flows like InboundTransfer and OutboundTransfers. It cannot be set to true when setting up a PaymentMethod for a Customer, and defaults to false when attaching a PaymentMethod to a Customer.
	AttachToSelf bool `json:"attach_to_self,omitempty"`
	// Settings for dynamic payment methods compatible with this Setup Intent
	AutomaticPaymentMethods *SetupIntentAutomaticPaymentMethods `json:"automatic_payment_methods"`
	// Reason for cancellation of this SetupIntent, one of `abandoned`, `requested_by_customer`, or `duplicate`.
	CancellationReason SetupIntentCancellationReason `json:"cancellation_reason"`
	// The client secret of this SetupIntent. Used for client-side retrieval using a publishable key.
	//
	// The client secret can be used to complete payment setup from your frontend. It should not be stored, logged, or exposed to anyone other than the customer. Make sure that you have TLS enabled on any page that includes the client secret.
	ClientSecret string `json:"client_secret"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// ID of the Customer this SetupIntent belongs to, if one exists.
	//
	// If present, the SetupIntent's payment method will be attached to the Customer on successful setup. Payment methods attached to other Customers cannot be used with this SetupIntent.
	Customer *Customer `json:"customer"`
	// ID of the Account this SetupIntent belongs to, if one exists.
	//
	// If present, the SetupIntent's payment method will be attached to the Account on successful setup. Payment methods attached to other Accounts cannot be used with this SetupIntent.
	CustomerAccount string `json:"customer_account,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Payment method types that are excluded from this SetupIntent.
	ExcludedPaymentMethodTypes []SetupIntentExcludedPaymentMethodType `json:"excluded_payment_method_types"`
	// Indicates the directions of money movement for which this payment method is intended to be used.
	//
	// Include `inbound` if you intend to use the payment method as the origin to pull funds from. Include `outbound` if you intend to use the payment method as the destination to send funds to. You can include both if you intend to use the payment method for both purposes.
	FlowDirections []SetupIntentFlowDirection `json:"flow_directions,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// The error encountered in the previous SetupIntent confirmation.
	LastSetupError *Error `json:"last_setup_error"`
	// The most recent SetupAttempt for this SetupIntent.
	LatestAttempt *SetupAttempt `json:"latest_attempt"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode        bool                        `json:"livemode"`
	ManagedPayments *SetupIntentManagedPayments `json:"managed_payments,omitempty"`
	// ID of the multi use Mandate generated by the SetupIntent.
	Mandate *Mandate `json:"mandate"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// If present, this property tells you what actions you need to take in order for your customer to continue payment setup.
	NextAction *SetupIntentNextAction `json:"next_action"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The account (if any) for which the setup is intended.
	OnBehalfOf *Account `json:"on_behalf_of"`
	// ID of the payment method used with this SetupIntent. If the payment method is `card_present` and isn't a digital wallet, then the [generated_card](https://docs.stripe.com/api/setup_attempts/object#setup_attempt_object-payment_method_details-card_present-generated_card) associated with the `latest_attempt` is attached to the Customer instead.
	PaymentMethod *PaymentMethod `json:"payment_method"`
	// Information about the [payment method configuration](https://docs.stripe.com/api/payment_method_configurations) used for this Setup Intent.
	PaymentMethodConfigurationDetails *SetupIntentPaymentMethodConfigurationDetails `json:"payment_method_configuration_details"`
	// Payment method-specific configuration for this SetupIntent.
	PaymentMethodOptions *SetupIntentPaymentMethodOptions `json:"payment_method_options"`
	// The list of payment method types (e.g. card) that this SetupIntent is allowed to set up. A list of valid payment method types can be found [here](https://docs.stripe.com/api/payment_methods/object#payment_method_object-type).
	PaymentMethodTypes []string `json:"payment_method_types"`
	// Redaction status of this SetupIntent. If the SetupIntent isn't redacted, this field is null.
	Redaction    *SetupIntentRedaction    `json:"redaction,omitempty"`
	SetupDetails *SetupIntentSetupDetails `json:"setup_details,omitempty"`
	// ID of the single_use Mandate generated by the SetupIntent.
	SingleUseMandate *Mandate `json:"single_use_mandate"`
	// [Status](https://docs.stripe.com/payments/paymentintents/lifecycle#lifecycle) of this SetupIntent, one of `requires_payment_method`, `requires_confirmation`, `requires_action`, `processing`, `canceled`, or `succeeded`.
	Status SetupIntentStatus `json:"status"`
	// Indicates how the payment method is intended to be used in the future.
	//
	// Use `on_session` if you intend to only reuse the payment method when the customer is in your checkout flow. Use `off_session` if your customer may or may not be in your checkout flow. If not provided, this value defaults to `off_session`.
	Usage SetupIntentUsage `json:"usage"`
}

// SetupIntentList is a list of SetupIntents as retrieved from a list endpoint.
type SetupIntentList struct {
	APIResource
	ListMeta
	Data []*SetupIntent `json:"data"`
}

// UnmarshalJSON handles deserialization of a SetupIntent.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (s *SetupIntent) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		s.ID = id
		return nil
	}

	type setupIntent SetupIntent
	var v setupIntent
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*s = SetupIntent(v)
	return nil
}
