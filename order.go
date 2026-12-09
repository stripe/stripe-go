//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "github.com/shopspring/decimal"

// The status of the most recent automated tax calculation for this Order.
type OrderAutomaticTaxStatus string

// List of values that OrderAutomaticTaxStatus can take
const (
	OrderAutomaticTaxStatusComplete               OrderAutomaticTaxStatus = "complete"
	OrderAutomaticTaxStatusFailed                 OrderAutomaticTaxStatus = "failed"
	OrderAutomaticTaxStatusRequiresLocationInputs OrderAutomaticTaxStatus = "requires_location_inputs"
)

// Payment schedule for the mandate.
type OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule string

// List of values that OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule can take
const (
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsPaymentScheduleCombined OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule = "combined"
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsPaymentScheduleInterval OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule = "interval"
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsPaymentScheduleSporadic OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule = "sporadic"
)

// Transaction type of the mandate.
type OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType string

// List of values that OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType can take
const (
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypeBusiness OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "business"
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypePersonal OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "personal"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsACSSDebitSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsACSSDebitSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitSetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsACSSDebitSetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitSetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsACSSDebitSetupFutureUsage = "off_session"
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitSetupFutureUsageOnSession  OrderPaymentSettingsPaymentMethodOptionsACSSDebitSetupFutureUsage = "on_session"
)

// Bank account verification method. The default value is `automatic`.
type OrderPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod string

// List of values that OrderPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod can take
const (
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodAutomatic     OrderPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "automatic"
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodInstant       OrderPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "instant"
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodMicrodeposits OrderPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "microdeposits"
)

// Controls when the funds will be captured from the customer's account.
type OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayCaptureMethod string

// List of values that OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayCaptureMethod can take
const (
	OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayCaptureMethodAutomatic      OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayCaptureMethod = "automatic"
	OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayCaptureMethodAutomaticAsync OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayCaptureMethod = "automatic_async"
	OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayCaptureMethodManual         OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with the payment method.
//
// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
//
// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
//
// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
type OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpaySetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpaySetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpaySetupFutureUsageNone OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpaySetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsAlipaySetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsAlipaySetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsAlipaySetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsAlipaySetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsAlipaySetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsAlipaySetupFutureUsage = "off_session"
)

// Preferred language of the Bancontact authorization page that the customer is redirected to.
type OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguageDE OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage = "de"
	OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguageEN OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage = "en"
	OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguageFR OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage = "fr"
	OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguageNL OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage = "nl"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsBancontactSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsBancontactSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsBancontactSetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsBancontactSetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsBancontactSetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsBancontactSetupFutureUsage = "off_session"
)

// Controls when the funds will be captured from the customer's account.
type OrderPaymentSettingsPaymentMethodOptionsCardCaptureMethod string

// List of values that OrderPaymentSettingsPaymentMethodOptionsCardCaptureMethod can take
const (
	OrderPaymentSettingsPaymentMethodOptionsCardCaptureMethodAutomatic      OrderPaymentSettingsPaymentMethodOptionsCardCaptureMethod = "automatic"
	OrderPaymentSettingsPaymentMethodOptionsCardCaptureMethodAutomaticAsync OrderPaymentSettingsPaymentMethodOptionsCardCaptureMethod = "automatic_async"
	OrderPaymentSettingsPaymentMethodOptionsCardCaptureMethodManual         OrderPaymentSettingsPaymentMethodOptionsCardCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with the payment method.
//
// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
//
// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
//
// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
type OrderPaymentSettingsPaymentMethodOptionsCardSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsCardSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsCardSetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsCardSetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsCardSetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsCardSetupFutureUsage = "off_session"
	OrderPaymentSettingsPaymentMethodOptionsCardSetupFutureUsageOnSession  OrderPaymentSettingsPaymentMethodOptionsCardSetupFutureUsage = "on_session"
)

// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry string

// List of values that OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry can take
const (
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryBE OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "BE"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryDE OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "DE"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryES OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "ES"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryFR OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "FR"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryIE OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "IE"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryNL OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "NL"
)

// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
//
// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType string

// List of values that OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType can take
const (
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeABA      OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "aba"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeIBAN     OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "iban"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeSEPA     OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "sepa"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeSortCode OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "sort_code"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeSpei     OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "spei"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeSwift    OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "swift"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypeZengin   OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType = "zengin"
)

// The bank transfer type that this PaymentIntent is allowed to use for funding Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType string

// List of values that OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType can take
const (
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferTypeEUBankTransfer OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType = "eu_bank_transfer"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferTypeGBBankTransfer OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType = "gb_bank_transfer"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferTypeJPBankTransfer OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType = "jp_bank_transfer"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferTypeMXBankTransfer OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType = "mx_bank_transfer"
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferTypeUSBankTransfer OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType = "us_bank_transfer"
)

// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType string

// List of values that OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType can take
const (
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingTypeBankTransfer OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType = "bank_transfer"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceSetupFutureUsageNone OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsIDEALSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsIDEALSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsIDEALSetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsIDEALSetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsIDEALSetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsIDEALSetupFutureUsage = "off_session"
)

// Controls when the funds will be captured from the customer's account.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaCaptureMethod string

// List of values that OrderPaymentSettingsPaymentMethodOptionsKlarnaCaptureMethod can take
const (
	OrderPaymentSettingsPaymentMethodOptionsKlarnaCaptureMethodManual OrderPaymentSettingsPaymentMethodOptionsKlarnaCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsKlarnaSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsKlarnaSetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsKlarnaSetupFutureUsage = "off_session"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSetupFutureUsageOnSession  OrderPaymentSettingsPaymentMethodOptionsKlarnaSetupFutureUsage = "on_session"
)

// Controls when the funds will be captured from the customer's account.
type OrderPaymentSettingsPaymentMethodOptionsLinkCaptureMethod string

// List of values that OrderPaymentSettingsPaymentMethodOptionsLinkCaptureMethod can take
const (
	OrderPaymentSettingsPaymentMethodOptionsLinkCaptureMethodManual OrderPaymentSettingsPaymentMethodOptionsLinkCaptureMethod = "manual"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsLinkSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsLinkSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsLinkSetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsLinkSetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsLinkSetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsLinkSetupFutureUsage = "off_session"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsOXXOSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsOXXOSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsOXXOSetupFutureUsageNone OrderPaymentSettingsPaymentMethodOptionsOXXOSetupFutureUsage = "none"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsP24SetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsP24SetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsP24SetupFutureUsageNone OrderPaymentSettingsPaymentMethodOptionsP24SetupFutureUsage = "none"
)

// Controls when the funds will be captured from the customer's account.
type OrderPaymentSettingsPaymentMethodOptionsPaypalCaptureMethod string

// List of values that OrderPaymentSettingsPaymentMethodOptionsPaypalCaptureMethod can take
const (
	OrderPaymentSettingsPaymentMethodOptionsPaypalCaptureMethodManual OrderPaymentSettingsPaymentMethodOptionsPaypalCaptureMethod = "manual"
)

// Type of the line item.
type OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemCategory string

// List of values that OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemCategory can take
const (
	OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemCategoryDigitalGoods  OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemCategory = "digital_goods"
	OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemCategoryDonation      OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemCategory = "donation"
	OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemCategoryPhysicalGoods OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemCategory = "physical_goods"
)

// The tax behavior for the line item.
type OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTaxBehavior string

// List of values that OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTaxBehavior can take
const (
	OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTaxBehaviorExclusive OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTaxBehavior = "exclusive"
	OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTaxBehaviorInclusive OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTaxBehavior = "inclusive"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsPaypalSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsPaypalSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsPaypalSetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsPaypalSetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsPaypalSetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsPaypalSetupFutureUsage = "off_session"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsSEPADebitSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsSEPADebitSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsSEPADebitSetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsSEPADebitSetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsSEPADebitSetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsSEPADebitSetupFutureUsage = "off_session"
	OrderPaymentSettingsPaymentMethodOptionsSEPADebitSetupFutureUsageOnSession  OrderPaymentSettingsPaymentMethodOptionsSEPADebitSetupFutureUsage = "on_session"
)

// Preferred language of the SOFORT authorization page that the customer is redirected to.
type OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguageDE OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage = "de"
	OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguageEN OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage = "en"
	OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguageES OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage = "es"
	OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguageFR OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage = "fr"
	OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguageIT OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage = "it"
	OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguageNL OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage = "nl"
	OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguagePL OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage = "pl"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsSofortSetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsSofortSetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsSofortSetupFutureUsageNone       OrderPaymentSettingsPaymentMethodOptionsSofortSetupFutureUsage = "none"
	OrderPaymentSettingsPaymentMethodOptionsSofortSetupFutureUsageOffSession OrderPaymentSettingsPaymentMethodOptionsSofortSetupFutureUsage = "off_session"
)

// The client type that the end customer will pay from
type OrderPaymentSettingsPaymentMethodOptionsWeChatPayClient string

// List of values that OrderPaymentSettingsPaymentMethodOptionsWeChatPayClient can take
const (
	OrderPaymentSettingsPaymentMethodOptionsWeChatPayClientAndroid     OrderPaymentSettingsPaymentMethodOptionsWeChatPayClient = "android"
	OrderPaymentSettingsPaymentMethodOptionsWeChatPayClientIOS         OrderPaymentSettingsPaymentMethodOptionsWeChatPayClient = "ios"
	OrderPaymentSettingsPaymentMethodOptionsWeChatPayClientMiniProgram OrderPaymentSettingsPaymentMethodOptionsWeChatPayClient = "mini_program"
	OrderPaymentSettingsPaymentMethodOptionsWeChatPayClientWeb         OrderPaymentSettingsPaymentMethodOptionsWeChatPayClient = "web"
)

// Indicates that you intend to make future payments with this PaymentIntent's payment method.
//
// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
//
// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
//
// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
type OrderPaymentSettingsPaymentMethodOptionsWeChatPaySetupFutureUsage string

// List of values that OrderPaymentSettingsPaymentMethodOptionsWeChatPaySetupFutureUsage can take
const (
	OrderPaymentSettingsPaymentMethodOptionsWeChatPaySetupFutureUsageNone OrderPaymentSettingsPaymentMethodOptionsWeChatPaySetupFutureUsage = "none"
)

// The list of [payment method types](https://docs.stripe.com/payments/payment-methods/overview) to provide to the order's PaymentIntent. Do not include this attribute if you prefer to manage your payment methods from the [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods).
type OrderPaymentSettingsPaymentMethodType string

// List of values that OrderPaymentSettingsPaymentMethodType can take
const (
	OrderPaymentSettingsPaymentMethodTypeACSSDebit        OrderPaymentSettingsPaymentMethodType = "acss_debit"
	OrderPaymentSettingsPaymentMethodTypeAfterpayClearpay OrderPaymentSettingsPaymentMethodType = "afterpay_clearpay"
	OrderPaymentSettingsPaymentMethodTypeAlipay           OrderPaymentSettingsPaymentMethodType = "alipay"
	OrderPaymentSettingsPaymentMethodTypeAUBECSDebit      OrderPaymentSettingsPaymentMethodType = "au_becs_debit"
	OrderPaymentSettingsPaymentMethodTypeBACSDebit        OrderPaymentSettingsPaymentMethodType = "bacs_debit"
	OrderPaymentSettingsPaymentMethodTypeBancontact       OrderPaymentSettingsPaymentMethodType = "bancontact"
	OrderPaymentSettingsPaymentMethodTypeCard             OrderPaymentSettingsPaymentMethodType = "card"
	OrderPaymentSettingsPaymentMethodTypeCustomerBalance  OrderPaymentSettingsPaymentMethodType = "customer_balance"
	OrderPaymentSettingsPaymentMethodTypeEPS              OrderPaymentSettingsPaymentMethodType = "eps"
	OrderPaymentSettingsPaymentMethodTypeFPX              OrderPaymentSettingsPaymentMethodType = "fpx"
	OrderPaymentSettingsPaymentMethodTypeGiropay          OrderPaymentSettingsPaymentMethodType = "giropay"
	OrderPaymentSettingsPaymentMethodTypeGrabpay          OrderPaymentSettingsPaymentMethodType = "grabpay"
	OrderPaymentSettingsPaymentMethodTypeIDEAL            OrderPaymentSettingsPaymentMethodType = "ideal"
	OrderPaymentSettingsPaymentMethodTypeKlarna           OrderPaymentSettingsPaymentMethodType = "klarna"
	OrderPaymentSettingsPaymentMethodTypeLink             OrderPaymentSettingsPaymentMethodType = "link"
	OrderPaymentSettingsPaymentMethodTypeOXXO             OrderPaymentSettingsPaymentMethodType = "oxxo"
	OrderPaymentSettingsPaymentMethodTypeP24              OrderPaymentSettingsPaymentMethodType = "p24"
	OrderPaymentSettingsPaymentMethodTypePaypal           OrderPaymentSettingsPaymentMethodType = "paypal"
	OrderPaymentSettingsPaymentMethodTypeSEPADebit        OrderPaymentSettingsPaymentMethodType = "sepa_debit"
	OrderPaymentSettingsPaymentMethodTypeSofort           OrderPaymentSettingsPaymentMethodType = "sofort"
	OrderPaymentSettingsPaymentMethodTypeWeChatPay        OrderPaymentSettingsPaymentMethodType = "wechat_pay"
)

// The status of the underlying payment associated with this order, if any. Null when the order is `open`.
type OrderPaymentStatus string

// List of values that OrderPaymentStatus can take
const (
	OrderPaymentStatusCanceled              OrderPaymentStatus = "canceled"
	OrderPaymentStatusComplete              OrderPaymentStatus = "complete"
	OrderPaymentStatusNotRequired           OrderPaymentStatus = "not_required"
	OrderPaymentStatusProcessing            OrderPaymentStatus = "processing"
	OrderPaymentStatusRequiresAction        OrderPaymentStatus = "requires_action"
	OrderPaymentStatusRequiresCapture       OrderPaymentStatus = "requires_capture"
	OrderPaymentStatusRequiresConfirmation  OrderPaymentStatus = "requires_confirmation"
	OrderPaymentStatusRequiresPaymentMethod OrderPaymentStatus = "requires_payment_method"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type OrderShippingCostTaxTaxabilityReason string

// List of values that OrderShippingCostTaxTaxabilityReason can take
const (
	OrderShippingCostTaxTaxabilityReasonCustomerExempt       OrderShippingCostTaxTaxabilityReason = "customer_exempt"
	OrderShippingCostTaxTaxabilityReasonNotCollecting        OrderShippingCostTaxTaxabilityReason = "not_collecting"
	OrderShippingCostTaxTaxabilityReasonNotSubjectToTax      OrderShippingCostTaxTaxabilityReason = "not_subject_to_tax"
	OrderShippingCostTaxTaxabilityReasonNotSupported         OrderShippingCostTaxTaxabilityReason = "not_supported"
	OrderShippingCostTaxTaxabilityReasonPortionProductExempt OrderShippingCostTaxTaxabilityReason = "portion_product_exempt"
	OrderShippingCostTaxTaxabilityReasonPortionReducedRated  OrderShippingCostTaxTaxabilityReason = "portion_reduced_rated"
	OrderShippingCostTaxTaxabilityReasonPortionStandardRated OrderShippingCostTaxTaxabilityReason = "portion_standard_rated"
	OrderShippingCostTaxTaxabilityReasonProductExempt        OrderShippingCostTaxTaxabilityReason = "product_exempt"
	OrderShippingCostTaxTaxabilityReasonProductExemptHoliday OrderShippingCostTaxTaxabilityReason = "product_exempt_holiday"
	OrderShippingCostTaxTaxabilityReasonProportionallyRated  OrderShippingCostTaxTaxabilityReason = "proportionally_rated"
	OrderShippingCostTaxTaxabilityReasonReducedRated         OrderShippingCostTaxTaxabilityReason = "reduced_rated"
	OrderShippingCostTaxTaxabilityReasonReverseCharge        OrderShippingCostTaxTaxabilityReason = "reverse_charge"
	OrderShippingCostTaxTaxabilityReasonStandardRated        OrderShippingCostTaxTaxabilityReason = "standard_rated"
	OrderShippingCostTaxTaxabilityReasonTaxableBasisReduced  OrderShippingCostTaxTaxabilityReason = "taxable_basis_reduced"
	OrderShippingCostTaxTaxabilityReasonZeroRated            OrderShippingCostTaxTaxabilityReason = "zero_rated"
)

// The overall status of the order.
type OrderStatus string

// List of values that OrderStatus can take
const (
	OrderStatusCanceled   OrderStatus = "canceled"
	OrderStatusComplete   OrderStatus = "complete"
	OrderStatusOpen       OrderStatus = "open"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusSubmitted  OrderStatus = "submitted"
)

// Describes the purchaser's tax exemption status. One of `none`, `exempt`, or `reverse`.
type OrderTaxDetailsTaxExempt string

// List of values that OrderTaxDetailsTaxExempt can take
const (
	OrderTaxDetailsTaxExemptExempt  OrderTaxDetailsTaxExempt = "exempt"
	OrderTaxDetailsTaxExemptNone    OrderTaxDetailsTaxExempt = "none"
	OrderTaxDetailsTaxExemptReverse OrderTaxDetailsTaxExempt = "reverse"
)

// The type of the tax ID, one of `ad_nrt`, `ar_cuit`, `eu_vat`, `bo_tin`, `br_cnpj`, `br_cpf`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `eu_oss_vat`, `hr_oib`, `pe_ruc`, `ro_tin`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, `vn_tin`, `gb_vat`, `nz_gst`, `au_abn`, `au_arn`, `in_gst`, `no_vat`, `no_voec`, `za_vat`, `ch_vat`, `mx_rfc`, `sg_uen`, `ru_inn`, `ru_kpp`, `ca_bn`, `hk_br`, `es_cif`, `pl_nip`, `it_cf`, `fo_vat`, `gi_tin`, `py_ruc`, `tw_vat`, `th_vat`, `jp_cn`, `jp_rn`, `jp_trn`, `li_uid`, `li_vat`, `lk_vat`, `my_itn`, `us_ein`, `kr_brn`, `ca_qst`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `my_sst`, `sg_gst`, `ae_trn`, `cl_tin`, `sa_vat`, `id_npwp`, `my_frp`, `il_vat`, `ge_vat`, `ua_vat`, `is_vat`, `bg_uic`, `hu_tin`, `si_tin`, `ke_pin`, `tr_tin`, `eg_tin`, `ph_tin`, `al_tin`, `bh_vat`, `kz_bin`, `ng_tin`, `om_vat`, `de_stn`, `ch_uid`, `tz_vat`, `uz_vat`, `uz_tin`, `md_vat`, `ma_vat`, `by_tin`, `ao_tin`, `bs_tin`, `bb_tin`, `cd_nif`, `mr_nif`, `me_pib`, `zw_tin`, `ba_tin`, `gn_nif`, `mk_vat`, `sr_fin`, `sn_ninea`, `am_tin`, `np_pan`, `tj_tin`, `ug_tin`, `zm_tin`, `kh_tin`, `aw_tin`, `az_tin`, `bd_bin`, `au_acn`, `nz_bn`, `pt_nif`, `cz_dic`, `fr_siret`, `fr_siren`, `fr_spi`, `sm_coe`, `tt_vat`, `tt_bir`, `mu_vat`, `mz_nuit`, `au_wpn`, `md_cf`, `is_kt`, `bj_ifu`, `et_tin`, `kg_tin`, `la_tin`, `cm_niu`, `cv_nif`, `bf_ifu`, `ic_nif`, `gh_tin`, `bw_vat`, `ci_vat`, or `unknown`
type OrderTaxDetailsTaxIDType string

// List of values that OrderTaxDetailsTaxIDType can take
const (
	OrderTaxDetailsTaxIDTypeADNRT    OrderTaxDetailsTaxIDType = "ad_nrt"
	OrderTaxDetailsTaxIDTypeAETRN    OrderTaxDetailsTaxIDType = "ae_trn"
	OrderTaxDetailsTaxIDTypeAlTin    OrderTaxDetailsTaxIDType = "al_tin"
	OrderTaxDetailsTaxIDTypeAmTin    OrderTaxDetailsTaxIDType = "am_tin"
	OrderTaxDetailsTaxIDTypeAoTin    OrderTaxDetailsTaxIDType = "ao_tin"
	OrderTaxDetailsTaxIDTypeARCUIT   OrderTaxDetailsTaxIDType = "ar_cuit"
	OrderTaxDetailsTaxIDTypeAUABN    OrderTaxDetailsTaxIDType = "au_abn"
	OrderTaxDetailsTaxIDTypeAuAcn    OrderTaxDetailsTaxIDType = "au_acn"
	OrderTaxDetailsTaxIDTypeAUARN    OrderTaxDetailsTaxIDType = "au_arn"
	OrderTaxDetailsTaxIDTypeAuWpn    OrderTaxDetailsTaxIDType = "au_wpn"
	OrderTaxDetailsTaxIDTypeAwTin    OrderTaxDetailsTaxIDType = "aw_tin"
	OrderTaxDetailsTaxIDTypeAzTin    OrderTaxDetailsTaxIDType = "az_tin"
	OrderTaxDetailsTaxIDTypeBaTin    OrderTaxDetailsTaxIDType = "ba_tin"
	OrderTaxDetailsTaxIDTypeBbTin    OrderTaxDetailsTaxIDType = "bb_tin"
	OrderTaxDetailsTaxIDTypeBdBin    OrderTaxDetailsTaxIDType = "bd_bin"
	OrderTaxDetailsTaxIDTypeBfIfu    OrderTaxDetailsTaxIDType = "bf_ifu"
	OrderTaxDetailsTaxIDTypeBGUIC    OrderTaxDetailsTaxIDType = "bg_uic"
	OrderTaxDetailsTaxIDTypeBhVAT    OrderTaxDetailsTaxIDType = "bh_vat"
	OrderTaxDetailsTaxIDTypeBjIfu    OrderTaxDetailsTaxIDType = "bj_ifu"
	OrderTaxDetailsTaxIDTypeBOTIN    OrderTaxDetailsTaxIDType = "bo_tin"
	OrderTaxDetailsTaxIDTypeBRCNPJ   OrderTaxDetailsTaxIDType = "br_cnpj"
	OrderTaxDetailsTaxIDTypeBRCPF    OrderTaxDetailsTaxIDType = "br_cpf"
	OrderTaxDetailsTaxIDTypeBsTin    OrderTaxDetailsTaxIDType = "bs_tin"
	OrderTaxDetailsTaxIDTypeBwVAT    OrderTaxDetailsTaxIDType = "bw_vat"
	OrderTaxDetailsTaxIDTypeByTin    OrderTaxDetailsTaxIDType = "by_tin"
	OrderTaxDetailsTaxIDTypeCABN     OrderTaxDetailsTaxIDType = "ca_bn"
	OrderTaxDetailsTaxIDTypeCAGSTHST OrderTaxDetailsTaxIDType = "ca_gst_hst"
	OrderTaxDetailsTaxIDTypeCAPSTBC  OrderTaxDetailsTaxIDType = "ca_pst_bc"
	OrderTaxDetailsTaxIDTypeCAPSTMB  OrderTaxDetailsTaxIDType = "ca_pst_mb"
	OrderTaxDetailsTaxIDTypeCAPSTSK  OrderTaxDetailsTaxIDType = "ca_pst_sk"
	OrderTaxDetailsTaxIDTypeCAQST    OrderTaxDetailsTaxIDType = "ca_qst"
	OrderTaxDetailsTaxIDTypeCdNif    OrderTaxDetailsTaxIDType = "cd_nif"
	OrderTaxDetailsTaxIDTypeCHUID    OrderTaxDetailsTaxIDType = "ch_uid"
	OrderTaxDetailsTaxIDTypeCHVAT    OrderTaxDetailsTaxIDType = "ch_vat"
	OrderTaxDetailsTaxIDTypeCiVAT    OrderTaxDetailsTaxIDType = "ci_vat"
	OrderTaxDetailsTaxIDTypeCLTIN    OrderTaxDetailsTaxIDType = "cl_tin"
	OrderTaxDetailsTaxIDTypeCmNiu    OrderTaxDetailsTaxIDType = "cm_niu"
	OrderTaxDetailsTaxIDTypeCNTIN    OrderTaxDetailsTaxIDType = "cn_tin"
	OrderTaxDetailsTaxIDTypeCONIT    OrderTaxDetailsTaxIDType = "co_nit"
	OrderTaxDetailsTaxIDTypeCRTIN    OrderTaxDetailsTaxIDType = "cr_tin"
	OrderTaxDetailsTaxIDTypeCvNif    OrderTaxDetailsTaxIDType = "cv_nif"
	OrderTaxDetailsTaxIDTypeCzDic    OrderTaxDetailsTaxIDType = "cz_dic"
	OrderTaxDetailsTaxIDTypeDEStn    OrderTaxDetailsTaxIDType = "de_stn"
	OrderTaxDetailsTaxIDTypeDORCN    OrderTaxDetailsTaxIDType = "do_rcn"
	OrderTaxDetailsTaxIDTypeECRUC    OrderTaxDetailsTaxIDType = "ec_ruc"
	OrderTaxDetailsTaxIDTypeEGTIN    OrderTaxDetailsTaxIDType = "eg_tin"
	OrderTaxDetailsTaxIDTypeESCIF    OrderTaxDetailsTaxIDType = "es_cif"
	OrderTaxDetailsTaxIDTypeETTin    OrderTaxDetailsTaxIDType = "et_tin"
	OrderTaxDetailsTaxIDTypeEUOSSVAT OrderTaxDetailsTaxIDType = "eu_oss_vat"
	OrderTaxDetailsTaxIDTypeEUVAT    OrderTaxDetailsTaxIDType = "eu_vat"
	OrderTaxDetailsTaxIDTypeFoVAT    OrderTaxDetailsTaxIDType = "fo_vat"
	OrderTaxDetailsTaxIDTypeFRSiren  OrderTaxDetailsTaxIDType = "fr_siren"
	OrderTaxDetailsTaxIDTypeFRSiret  OrderTaxDetailsTaxIDType = "fr_siret"
	OrderTaxDetailsTaxIDTypeFRSpi    OrderTaxDetailsTaxIDType = "fr_spi"
	OrderTaxDetailsTaxIDTypeGBVAT    OrderTaxDetailsTaxIDType = "gb_vat"
	OrderTaxDetailsTaxIDTypeGEVAT    OrderTaxDetailsTaxIDType = "ge_vat"
	OrderTaxDetailsTaxIDTypeGhTin    OrderTaxDetailsTaxIDType = "gh_tin"
	OrderTaxDetailsTaxIDTypeGiTin    OrderTaxDetailsTaxIDType = "gi_tin"
	OrderTaxDetailsTaxIDTypeGnNif    OrderTaxDetailsTaxIDType = "gn_nif"
	OrderTaxDetailsTaxIDTypeHKBR     OrderTaxDetailsTaxIDType = "hk_br"
	OrderTaxDetailsTaxIDTypeHROIB    OrderTaxDetailsTaxIDType = "hr_oib"
	OrderTaxDetailsTaxIDTypeHUTIN    OrderTaxDetailsTaxIDType = "hu_tin"
	OrderTaxDetailsTaxIDTypeIcNif    OrderTaxDetailsTaxIDType = "ic_nif"
	OrderTaxDetailsTaxIDTypeIDNPWP   OrderTaxDetailsTaxIDType = "id_npwp"
	OrderTaxDetailsTaxIDTypeILVAT    OrderTaxDetailsTaxIDType = "il_vat"
	OrderTaxDetailsTaxIDTypeINGST    OrderTaxDetailsTaxIDType = "in_gst"
	OrderTaxDetailsTaxIDTypeIsKt     OrderTaxDetailsTaxIDType = "is_kt"
	OrderTaxDetailsTaxIDTypeISVAT    OrderTaxDetailsTaxIDType = "is_vat"
	OrderTaxDetailsTaxIDTypeITCf     OrderTaxDetailsTaxIDType = "it_cf"
	OrderTaxDetailsTaxIDTypeJPCN     OrderTaxDetailsTaxIDType = "jp_cn"
	OrderTaxDetailsTaxIDTypeJPRN     OrderTaxDetailsTaxIDType = "jp_rn"
	OrderTaxDetailsTaxIDTypeJPTRN    OrderTaxDetailsTaxIDType = "jp_trn"
	OrderTaxDetailsTaxIDTypeKEPIN    OrderTaxDetailsTaxIDType = "ke_pin"
	OrderTaxDetailsTaxIDTypeKgTin    OrderTaxDetailsTaxIDType = "kg_tin"
	OrderTaxDetailsTaxIDTypeKhTin    OrderTaxDetailsTaxIDType = "kh_tin"
	OrderTaxDetailsTaxIDTypeKRBRN    OrderTaxDetailsTaxIDType = "kr_brn"
	OrderTaxDetailsTaxIDTypeKzBin    OrderTaxDetailsTaxIDType = "kz_bin"
	OrderTaxDetailsTaxIDTypeLaTin    OrderTaxDetailsTaxIDType = "la_tin"
	OrderTaxDetailsTaxIDTypeLIUID    OrderTaxDetailsTaxIDType = "li_uid"
	OrderTaxDetailsTaxIDTypeLiVAT    OrderTaxDetailsTaxIDType = "li_vat"
	OrderTaxDetailsTaxIDTypeLkVAT    OrderTaxDetailsTaxIDType = "lk_vat"
	OrderTaxDetailsTaxIDTypeMaVAT    OrderTaxDetailsTaxIDType = "ma_vat"
	OrderTaxDetailsTaxIDTypeMdCf     OrderTaxDetailsTaxIDType = "md_cf"
	OrderTaxDetailsTaxIDTypeMdVAT    OrderTaxDetailsTaxIDType = "md_vat"
	OrderTaxDetailsTaxIDTypeMePib    OrderTaxDetailsTaxIDType = "me_pib"
	OrderTaxDetailsTaxIDTypeMkVAT    OrderTaxDetailsTaxIDType = "mk_vat"
	OrderTaxDetailsTaxIDTypeMrNif    OrderTaxDetailsTaxIDType = "mr_nif"
	OrderTaxDetailsTaxIDTypeMuVAT    OrderTaxDetailsTaxIDType = "mu_vat"
	OrderTaxDetailsTaxIDTypeMXRFC    OrderTaxDetailsTaxIDType = "mx_rfc"
	OrderTaxDetailsTaxIDTypeMYFRP    OrderTaxDetailsTaxIDType = "my_frp"
	OrderTaxDetailsTaxIDTypeMYITN    OrderTaxDetailsTaxIDType = "my_itn"
	OrderTaxDetailsTaxIDTypeMYSST    OrderTaxDetailsTaxIDType = "my_sst"
	OrderTaxDetailsTaxIDTypeMzNuit   OrderTaxDetailsTaxIDType = "mz_nuit"
	OrderTaxDetailsTaxIDTypeNgTin    OrderTaxDetailsTaxIDType = "ng_tin"
	OrderTaxDetailsTaxIDTypeNOVAT    OrderTaxDetailsTaxIDType = "no_vat"
	OrderTaxDetailsTaxIDTypeNOVOEC   OrderTaxDetailsTaxIDType = "no_voec"
	OrderTaxDetailsTaxIDTypeNpPan    OrderTaxDetailsTaxIDType = "np_pan"
	OrderTaxDetailsTaxIDTypeNzBn     OrderTaxDetailsTaxIDType = "nz_bn"
	OrderTaxDetailsTaxIDTypeNZGST    OrderTaxDetailsTaxIDType = "nz_gst"
	OrderTaxDetailsTaxIDTypeOmVAT    OrderTaxDetailsTaxIDType = "om_vat"
	OrderTaxDetailsTaxIDTypePERUC    OrderTaxDetailsTaxIDType = "pe_ruc"
	OrderTaxDetailsTaxIDTypePHTIN    OrderTaxDetailsTaxIDType = "ph_tin"
	OrderTaxDetailsTaxIDTypePLNip    OrderTaxDetailsTaxIDType = "pl_nip"
	OrderTaxDetailsTaxIDTypePTNif    OrderTaxDetailsTaxIDType = "pt_nif"
	OrderTaxDetailsTaxIDTypePyRuc    OrderTaxDetailsTaxIDType = "py_ruc"
	OrderTaxDetailsTaxIDTypeROTIN    OrderTaxDetailsTaxIDType = "ro_tin"
	OrderTaxDetailsTaxIDTypeRSPIB    OrderTaxDetailsTaxIDType = "rs_pib"
	OrderTaxDetailsTaxIDTypeRUINN    OrderTaxDetailsTaxIDType = "ru_inn"
	OrderTaxDetailsTaxIDTypeRUKPP    OrderTaxDetailsTaxIDType = "ru_kpp"
	OrderTaxDetailsTaxIDTypeSAVAT    OrderTaxDetailsTaxIDType = "sa_vat"
	OrderTaxDetailsTaxIDTypeSGGST    OrderTaxDetailsTaxIDType = "sg_gst"
	OrderTaxDetailsTaxIDTypeSGUEN    OrderTaxDetailsTaxIDType = "sg_uen"
	OrderTaxDetailsTaxIDTypeSITIN    OrderTaxDetailsTaxIDType = "si_tin"
	OrderTaxDetailsTaxIDTypeSmCoe    OrderTaxDetailsTaxIDType = "sm_coe"
	OrderTaxDetailsTaxIDTypeSnNinea  OrderTaxDetailsTaxIDType = "sn_ninea"
	OrderTaxDetailsTaxIDTypeSrFin    OrderTaxDetailsTaxIDType = "sr_fin"
	OrderTaxDetailsTaxIDTypeSVNIT    OrderTaxDetailsTaxIDType = "sv_nit"
	OrderTaxDetailsTaxIDTypeTHVAT    OrderTaxDetailsTaxIDType = "th_vat"
	OrderTaxDetailsTaxIDTypeTjTin    OrderTaxDetailsTaxIDType = "tj_tin"
	OrderTaxDetailsTaxIDTypeTRTIN    OrderTaxDetailsTaxIDType = "tr_tin"
	OrderTaxDetailsTaxIDTypeTtBir    OrderTaxDetailsTaxIDType = "tt_bir"
	OrderTaxDetailsTaxIDTypeTtVAT    OrderTaxDetailsTaxIDType = "tt_vat"
	OrderTaxDetailsTaxIDTypeTWVAT    OrderTaxDetailsTaxIDType = "tw_vat"
	OrderTaxDetailsTaxIDTypeTzVAT    OrderTaxDetailsTaxIDType = "tz_vat"
	OrderTaxDetailsTaxIDTypeUAVAT    OrderTaxDetailsTaxIDType = "ua_vat"
	OrderTaxDetailsTaxIDTypeUgTin    OrderTaxDetailsTaxIDType = "ug_tin"
	OrderTaxDetailsTaxIDTypeUnknown  OrderTaxDetailsTaxIDType = "unknown"
	OrderTaxDetailsTaxIDTypeUSEIN    OrderTaxDetailsTaxIDType = "us_ein"
	OrderTaxDetailsTaxIDTypeUYRUC    OrderTaxDetailsTaxIDType = "uy_ruc"
	OrderTaxDetailsTaxIDTypeUzTin    OrderTaxDetailsTaxIDType = "uz_tin"
	OrderTaxDetailsTaxIDTypeUzVAT    OrderTaxDetailsTaxIDType = "uz_vat"
	OrderTaxDetailsTaxIDTypeVERIF    OrderTaxDetailsTaxIDType = "ve_rif"
	OrderTaxDetailsTaxIDTypeVNTIN    OrderTaxDetailsTaxIDType = "vn_tin"
	OrderTaxDetailsTaxIDTypeZAVAT    OrderTaxDetailsTaxIDType = "za_vat"
	OrderTaxDetailsTaxIDTypeZmTin    OrderTaxDetailsTaxIDType = "zm_tin"
	OrderTaxDetailsTaxIDTypeZwTin    OrderTaxDetailsTaxIDType = "zw_tin"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type OrderTotalDetailsBreakdownTaxTaxabilityReason string

// List of values that OrderTotalDetailsBreakdownTaxTaxabilityReason can take
const (
	OrderTotalDetailsBreakdownTaxTaxabilityReasonCustomerExempt       OrderTotalDetailsBreakdownTaxTaxabilityReason = "customer_exempt"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonNotCollecting        OrderTotalDetailsBreakdownTaxTaxabilityReason = "not_collecting"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonNotSubjectToTax      OrderTotalDetailsBreakdownTaxTaxabilityReason = "not_subject_to_tax"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonNotSupported         OrderTotalDetailsBreakdownTaxTaxabilityReason = "not_supported"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonPortionProductExempt OrderTotalDetailsBreakdownTaxTaxabilityReason = "portion_product_exempt"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonPortionReducedRated  OrderTotalDetailsBreakdownTaxTaxabilityReason = "portion_reduced_rated"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonPortionStandardRated OrderTotalDetailsBreakdownTaxTaxabilityReason = "portion_standard_rated"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonProductExempt        OrderTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonProductExemptHoliday OrderTotalDetailsBreakdownTaxTaxabilityReason = "product_exempt_holiday"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonProportionallyRated  OrderTotalDetailsBreakdownTaxTaxabilityReason = "proportionally_rated"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonReducedRated         OrderTotalDetailsBreakdownTaxTaxabilityReason = "reduced_rated"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonReverseCharge        OrderTotalDetailsBreakdownTaxTaxabilityReason = "reverse_charge"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonStandardRated        OrderTotalDetailsBreakdownTaxTaxabilityReason = "standard_rated"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonTaxableBasisReduced  OrderTotalDetailsBreakdownTaxTaxabilityReason = "taxable_basis_reduced"
	OrderTotalDetailsBreakdownTaxTaxabilityReasonZeroRated            OrderTotalDetailsBreakdownTaxTaxabilityReason = "zero_rated"
)

// Returns a list of your orders. The orders are returned sorted by creation date, with the most recently created orders appearing first.
type OrderListParams struct {
	ListParams `form:"*"`
	// Only return orders for the given customer.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *OrderListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Settings for automatic tax calculation for this order.
type OrderAutomaticTaxParams struct {
	// Enable automatic tax calculation which will automatically compute tax rates on this order.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// Billing details for the customer. If a customer is provided, this will be automatically populated with values from that customer if override values are not provided.
type OrderBillingDetailsParams struct {
	// The billing address provided by the customer.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The billing email provided by the customer.
	Email *string `form:"email" json:"email,omitempty"`
	// The billing name provided by the customer.
	Name *string `form:"name" json:"name,omitempty"`
	// The billing phone number provided by the customer.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// The coupons, promotion codes, and/or discounts to apply to the order.
type OrderDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The discounts applied to this line item.
type OrderLineItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
}

// Data used to generate a new Price object inline.
//
// The `price_data` parameter is an alternative to using the `product` or `price` parameters. If you create a Product upfront and configure a `Product.default_price`, pass the `product` parameter when creating a line item. If you prefer not to define Products upfront, or if you charge variable prices, pass the `price_data` parameter to describe the price for this line item.
//
// Each time you pass `price_data` we create a Price for the Product. This Price is hidden in both the Dashboard and API lists and cannot be reused.
type OrderLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// ID of the [Product](https://docs.stripe.com/api/products) this [Price](https://docs.stripe.com/api/prices) belongs to.
	//
	// Use this to implement a variable-pricing model in your integration. This is required if `product_data` is not specified.
	Product *string `form:"product" json:"product,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// Other identifiers for this product.
type OrderLineItemProductDataIdentifiersParams struct {
	// European Article Number (EAN) consisting of 8 or 13 digits and optional dashes. You may optionally provide a leading 0 for a total of 14 digits. The final digit is a validated check digit.
	Ean *string `form:"ean" json:"ean,omitempty"`
	// Global Trade Item Number (GTIN) consisting of 8, 12, 13, or 14 digits and optional dashes. The final digit is a validated check digit.
	Gtin *string `form:"gtin" json:"gtin,omitempty"`
	// International Standard Book Number (ISBN) consisting of 10 or 13 digits and optional dashes. The final digit is a validated check digit. For ISBN-10, the final digit may be a `X`.
	Isbn *string `form:"isbn" json:"isbn,omitempty"`
	// Japanese Article Number (JAN) consisting of 13 digits and optional dashes. The first two digits must either be `45` or `49`. The final digit is a validated check digit.
	Jan *string `form:"jan" json:"jan,omitempty"`
	// Manufacturer Part Number (MPN). May include up to 70 alphanumeric characters and dashes.
	Mpn *string `form:"mpn" json:"mpn,omitempty"`
	// National Stock Number (NSN) consisting of 13 digits and optional dashes. The seventh character may also be alphanumeric.
	Nsn *string `form:"nsn" json:"nsn,omitempty"`
	// Universal Product Code (UPC) consisting of 12 digits and optional dashes. The final digit is a validated check digit.
	Upc         *string                                               `form:"upc" json:"upc,omitempty"`
	UnsetFields []OrderLineItemProductDataIdentifiersParamsUnsetField `form:"-" json:"-"`
}

// OrderLineItemProductDataIdentifiersParamsUnsetField is the list of fields that can be cleared/unset on OrderLineItemProductDataIdentifiersParams.
type OrderLineItemProductDataIdentifiersParamsUnsetField string

const (
	OrderLineItemProductDataIdentifiersParamsUnsetFieldEan  OrderLineItemProductDataIdentifiersParamsUnsetField = "ean"
	OrderLineItemProductDataIdentifiersParamsUnsetFieldGtin OrderLineItemProductDataIdentifiersParamsUnsetField = "gtin"
	OrderLineItemProductDataIdentifiersParamsUnsetFieldIsbn OrderLineItemProductDataIdentifiersParamsUnsetField = "isbn"
	OrderLineItemProductDataIdentifiersParamsUnsetFieldJan  OrderLineItemProductDataIdentifiersParamsUnsetField = "jan"
	OrderLineItemProductDataIdentifiersParamsUnsetFieldMpn  OrderLineItemProductDataIdentifiersParamsUnsetField = "mpn"
	OrderLineItemProductDataIdentifiersParamsUnsetFieldNsn  OrderLineItemProductDataIdentifiersParamsUnsetField = "nsn"
	OrderLineItemProductDataIdentifiersParamsUnsetFieldUpc  OrderLineItemProductDataIdentifiersParamsUnsetField = "upc"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderLineItemProductDataIdentifiersParams) AddUnsetField(field OrderLineItemProductDataIdentifiersParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The dimensions of this product for shipping purposes.
type OrderLineItemProductDataPackageDimensionsParams struct {
	// Height, in inches. Maximum precision is 2 decimal places.
	Height *float64 `form:"height" json:"height"`
	// Length, in inches. Maximum precision is 2 decimal places.
	Length *float64 `form:"length" json:"length"`
	// Weight, in ounces. Maximum precision is 2 decimal places.
	Weight *float64 `form:"weight" json:"weight"`
	// Width, in inches. Maximum precision is 2 decimal places.
	Width *float64 `form:"width" json:"width"`
}

// Defines a [Product](https://docs.stripe.com/api/products) inline and adds it to the Order.
//
// `product_data` is an alternative to the `product` parameter. If you created a Product upfront, use the `product` parameter to refer to the existing Product. But if you prefer not to create Products upfront, pass the `product_data` parameter to define a Product inline as part of configuring the Order.
//
// `product_data` automatically creates a Product, just as if you had manually created the Product. If a Product with the same ID already exists, then `product_data` re-uses it to avoid duplicates.
type OrderLineItemProductDataParams struct {
	// The product's description, meant to be displayable to the customer. Use this field to optionally store a long form explanation of the product being sold for your own rendering purposes.
	Description *string `form:"description" json:"description,omitempty"`
	// A unique identifier for this product.
	//
	// `product_data` automatically creates a Product with this ID. If a Product with the same ID already exists, then `product_data` re-uses it to avoid duplicates. If any of the fields in the existing Product are different from the values in `product_data`, `product_data` updates the existing Product with the new information. So set `product_data[id]` to the same string every time you sell the same product, but don't re-use the same string for different products.
	ID *string `form:"id" json:"id"`
	// Other identifiers for this product.
	Identifiers *OrderLineItemProductDataIdentifiersParams `form:"identifiers" json:"identifiers,omitempty"`
	// A list of up to 8 URLs of images for this product, meant to be displayable to the customer.
	Images []*string `form:"images" json:"images,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The product's name, meant to be displayable to the customer.
	Name *string `form:"name" json:"name"`
	// The dimensions of this product for shipping purposes.
	PackageDimensions *OrderLineItemProductDataPackageDimensionsParams `form:"package_dimensions" json:"package_dimensions,omitempty"`
	// Whether this product is shipped (i.e., physical goods).
	Shippable *bool `form:"shippable" json:"shippable,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// A URL of a publicly-accessible webpage for this product.
	URL         *string                                    `form:"url" json:"url,omitempty"`
	UnsetFields []OrderLineItemProductDataParamsUnsetField `form:"-" json:"-"`
}

// OrderLineItemProductDataParamsUnsetField is the list of fields that can be cleared/unset on OrderLineItemProductDataParams.
type OrderLineItemProductDataParamsUnsetField string

const (
	OrderLineItemProductDataParamsUnsetFieldDescription       OrderLineItemProductDataParamsUnsetField = "description"
	OrderLineItemProductDataParamsUnsetFieldImages            OrderLineItemProductDataParamsUnsetField = "images"
	OrderLineItemProductDataParamsUnsetFieldMetadata          OrderLineItemProductDataParamsUnsetField = "metadata"
	OrderLineItemProductDataParamsUnsetFieldPackageDimensions OrderLineItemProductDataParamsUnsetField = "package_dimensions"
	OrderLineItemProductDataParamsUnsetFieldTaxCode           OrderLineItemProductDataParamsUnsetField = "tax_code"
	OrderLineItemProductDataParamsUnsetFieldURL               OrderLineItemProductDataParamsUnsetField = "url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderLineItemProductDataParams) AddUnsetField(field OrderLineItemProductDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *OrderLineItemProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A list of line items the customer is ordering. Each line item includes information about the product, the quantity, and the resulting cost.
type OrderLineItemParams struct {
	// The description for the line item. Will default to the name of the associated product.
	Description *string `form:"description" json:"description,omitempty"`
	// The discounts applied to this line item.
	Discounts []*OrderLineItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The ID of an existing line item on the order.
	ID *string `form:"id" json:"id,omitempty"`
	// The ID of a [Price](https://docs.stripe.com/api/prices) to add to the Order.
	//
	// The `price` parameter is an alternative to using the `product` parameter. If each of your products are sold at a single price, you can set `Product.default_price` and then pass the `product` parameter when creating a line item. If your products are sold at several possible prices, use the `price` parameter to explicitly specify which one to use.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new Price object inline.
	//
	// The `price_data` parameter is an alternative to using the `product` or `price` parameters. If you create a Product upfront and configure a `Product.default_price`, pass the `product` parameter when creating a line item. If you prefer not to define Products upfront, or if you charge variable prices, pass the `price_data` parameter to describe the price for this line item.
	//
	// Each time you pass `price_data` we create a Price for the Product. This Price is hidden in both the Dashboard and API lists and cannot be reused.
	PriceData *OrderLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The ID of a [Product](https://docs.stripe.com/api/products) to add to the Order.
	//
	// The Product must have a `default_price` specified. Otherwise, specify the price by passing the `price` or `price_data` parameter.
	Product *string `form:"product" json:"product,omitempty"`
	// Defines a [Product](https://docs.stripe.com/api/products) inline and adds it to the Order.
	//
	// `product_data` is an alternative to the `product` parameter. If you created a Product upfront, use the `product` parameter to refer to the existing Product. But if you prefer not to create Products upfront, pass the `product_data` parameter to define a Product inline as part of configuring the Order.
	//
	// `product_data` automatically creates a Product, just as if you had manually created the Product. If a Product with the same ID already exists, then `product_data` re-uses it to avoid duplicates.
	ProductData *OrderLineItemProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// The quantity of the line item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates applied to this line item.
	TaxRates    []*string                       `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []OrderLineItemParamsUnsetField `form:"-" json:"-"`
}

// OrderLineItemParamsUnsetField is the list of fields that can be cleared/unset on OrderLineItemParams.
type OrderLineItemParamsUnsetField string

const (
	OrderLineItemParamsUnsetFieldDiscounts OrderLineItemParamsUnsetField = "discounts"
	OrderLineItemParamsUnsetFieldTaxRates  OrderLineItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderLineItemParams) AddUnsetField(field OrderLineItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for Mandate creation
type OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// A URL for custom mandate text to render during confirmation step.
	// The URL will be rendered with additional GET parameters `payment_intent` and `payment_intent_client_secret` when confirming a Payment Intent,
	// or `setup_intent` and `setup_intent_client_secret` when confirming a Setup Intent.
	CustomMandateURL *string `form:"custom_mandate_url" json:"custom_mandate_url,omitempty"`
	// Description of the mandate interval. Only required if 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription *string `form:"interval_description" json:"interval_description,omitempty"`
	// Payment schedule for the mandate.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Transaction type of the mandate.
	TransactionType *string                                                                           `form:"transaction_type" json:"transaction_type,omitempty"`
	UnsetFields     []OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams.
type OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetFieldCustomMandateURL OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField = "custom_mandate_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `acss_debit`, this sub-hash contains details about the ACSS Debit payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsACSSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod *string                                                             `form:"verification_method" json:"verification_method,omitempty"`
	UnsetFields        []OrderPaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsACSSDebitParams.
type OrderPaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetFieldSetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsACSSDebitParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `afterpay_clearpay`, this sub-hash contains details about the AfterpayClearpay payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayParams struct {
	// Controls when the funds are captured from the customer's account.
	//
	// If provided, this parameter overrides the behavior of the top-level [capture_method](https://docs.stripe.com/api/payment_intents/update#update_payment_intent-capture_method) for this payment method type when finalizing the payment with this payment method type.
	//
	// If `capture_method` is already set on the PaymentIntent, providing an empty value for this parameter unsets the stored value for this payment method type.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// An internal identifier or reference this payment corresponds to. The identifier is limited to 128 characters and may contain only letters, digits, underscores, backslashes and dashes.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Indicates that you intend to make future payments with the payment method.
	//
	// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
	//
	// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// If paying by `alipay`, this sub-hash contains details about the Alipay payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsAlipayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                          `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderPaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsAlipayParams.
type OrderPaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsAlipayParamsUnsetFieldSetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsAlipayParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsBancontactParams struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                              `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderPaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsBancontactParams.
type OrderPaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsBancontactParamsUnsetFieldSetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsBancontactParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsCardParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with the payment method.
	//
	// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
	//
	// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Configuration for the eu_bank_transfer funding type.
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for the eu_bank_transfer funding type.
	EUBankTransfer *OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
	//
	// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
	RequestedAddressTypes []*string `form:"requested_address_types" json:"requested_address_types,omitempty"`
	// The list of bank transfer types that this PaymentIntent is allowed to use for funding Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type *string `form:"type" json:"type"`
}

// If paying by `customer_balance`, this sub-hash contains details about the Customer Balance payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// If paying by `ideal`, this sub-hash contains details about the iDEAL payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsIDEALParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                         `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderPaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsIDEALParams.
type OrderPaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsIDEALParamsUnsetFieldSetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsIDEALParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// On-demand details if setting up or charging an on-demand payment.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaOnDemandParams struct {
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
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSubscriptionNextBillingParams struct {
	// The amount of the next charge for the subscription.
	Amount *int64 `form:"amount" json:"amount"`
	// The date of the next charge for the subscription in YYYY-MM-DD format.
	Date *string `form:"date" json:"date"`
}

// Subscription details if setting up or charging a subscription.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSubscriptionParams struct {
	// Unit of time between subscription charges.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals (specified in the `interval` attribute) between subscription charges. For example, `interval=month` and `interval_count=3` charges every 3 months.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Name for subscription.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes the upcoming charge for this subscription.
	NextBilling *OrderPaymentSettingsPaymentMethodOptionsKlarnaSubscriptionNextBillingParams `form:"next_billing" json:"next_billing,omitempty"`
	// A non-customer-facing reference to correlate subscription charges in the Klarna app. Use a value that persists across subscription charges.
	Reference *string `form:"reference" json:"reference"`
}

// Address of the arrival location.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary bus reservation details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Address of the event.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// List of insurances for this event.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// Supplementary event reservation details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailParams struct {
	// Indicates if the tickets are digitally checked when entering the venue.
	AccessControlledVenue *bool `form:"access_controlled_venue" json:"access_controlled_venue,omitempty"`
	// Address of the event.
	Address *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailAddressParams `form:"address" json:"address,omitempty"`
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// End timestamp of the event.
	EndsAt *int64 `form:"ends_at" json:"ends_at,omitempty"`
	// Company selling the ticket.
	EventCompanyName *string `form:"event_company_name" json:"event_company_name,omitempty"`
	// Name of the event.
	EventName *string `form:"event_name" json:"event_name,omitempty"`
	// Type of the event.
	EventType *string `form:"event_type" json:"event_type,omitempty"`
	// List of insurances for this event.
	Insurances []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// Start timestamp of the event.
	StartsAt *int64 `form:"starts_at" json:"starts_at,omitempty"`
	// Name of the venue where the event takes place.
	VenueName *string `form:"venue_name" json:"venue_name,omitempty"`
}

// Address of the arrival location.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary ferry reservation details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Supplementary insurance details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// The address of the selling or delivering merchant.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerMarketplaceSellerAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Supplementary marketplace seller details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerParams struct {
	// The references to line items for purchases with multiple associated sub-sellers.
	LineItemReferences []*string `form:"line_item_references" json:"line_item_references,omitempty"`
	// The address of the selling or delivering merchant.
	MarketplaceSellerAddress *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerMarketplaceSellerAddressParams `form:"marketplace_seller_address" json:"marketplace_seller_address,omitempty"`
	// The name of the marketplace seller.
	MarketplaceSellerName *string `form:"marketplace_seller_name" json:"marketplace_seller_name,omitempty"`
	// The unique identifier for the marketplace seller.
	MarketplaceSellerReference *string `form:"marketplace_seller_reference" json:"marketplace_seller_reference,omitempty"`
	// The number of transactions the sub-seller completed in the last 12 months.
	NumberOfTransactions *int64 `form:"number_of_transactions" json:"number_of_transactions,omitempty"`
	// The category of the product.
	ProductCategory *string `form:"product_category" json:"product_category,omitempty"`
	// The date when the seller's account with the marketplace was last logged in.
	SellerLastLoginAt *int64 `form:"seller_last_login_at" json:"seller_last_login_at,omitempty"`
	// The current rating of the marketplace seller. If the marketplace uses numeric ranking, map these to the enum values.
	SellerRating *string `form:"seller_rating" json:"seller_rating,omitempty"`
	// The date when the seller's account with the marketplace was created.
	SellerRegisteredAt *int64 `form:"seller_registered_at" json:"seller_registered_at,omitempty"`
	// The date when the seller's account with the marketplace was last updated.
	SellerUpdatedAt *int64 `form:"seller_updated_at" json:"seller_updated_at,omitempty"`
	// The references to shipping addresses for purchases with multiple associated sub-sellers.
	ShippingReferences []*string `form:"shipping_references" json:"shipping_references,omitempty"`
	// The accumulated amount of sales transactions made by the sub-merchant or sub-seller within the past 12 months in the payment currency. These transactions are in minor currency units.
	VolumeOfTransactions *int64 `form:"volume_of_transactions" json:"volume_of_transactions,omitempty"`
}

// Address of the arrival location.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary round trip reservation details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Address of the arrival location.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary train reservation details.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Voucher details, such as a gift card or discount code.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataVoucherParams struct {
	// Name of associated or partner company for this voucher.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// The voucher validity end time.
	EndsAt *int64 `form:"ends_at" json:"ends_at,omitempty"`
	// The voucher validity start time.
	StartsAt *int64 `form:"starts_at" json:"starts_at,omitempty"`
	// The issuer or provider of this voucher.
	VoucherCompany *string `form:"voucher_company" json:"voucher_company,omitempty"`
	// The name or reference to identify the voucher.
	VoucherName *string `form:"voucher_name" json:"voucher_name,omitempty"`
	// The type of this voucher.
	VoucherType *string `form:"voucher_type" json:"voucher_type,omitempty"`
}

// Supplementary Purchase Data for the corresponding Klarna payment
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams struct {
	// Supplementary bus reservation details.
	BusReservationDetails []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailParams `form:"bus_reservation_details" json:"bus_reservation_details,omitempty"`
	// Supplementary event reservation details.
	EventReservationDetails []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailParams `form:"event_reservation_details" json:"event_reservation_details,omitempty"`
	// Supplementary ferry reservation details.
	FerryReservationDetails []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailParams `form:"ferry_reservation_details" json:"ferry_reservation_details,omitempty"`
	// Supplementary insurance details.
	Insurances []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// Supplementary marketplace seller details.
	MarketplaceSellers []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerParams `form:"marketplace_sellers" json:"marketplace_sellers,omitempty"`
	// Supplementary round trip reservation details.
	RoundTripReservationDetails []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailParams `form:"round_trip_reservation_details" json:"round_trip_reservation_details,omitempty"`
	// Supplementary train reservation details.
	TrainReservationDetails []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailParams `form:"train_reservation_details" json:"train_reservation_details,omitempty"`
	// Voucher details, such as a gift card or discount code.
	Vouchers    []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataVoucherParams   `form:"vouchers" json:"vouchers,omitempty"`
	UnsetFields []OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldBusReservationDetails       OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "bus_reservation_details"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldEventReservationDetails     OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "event_reservation_details"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldFerryReservationDetails     OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "ferry_reservation_details"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldInsurances                  OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "insurances"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldMarketplaceSellers          OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "marketplace_sellers"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldRoundTripReservationDetails OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "round_trip_reservation_details"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldTrainReservationDetails     OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "train_reservation_details"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldVouchers                    OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "vouchers"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `klarna`, this sub-hash contains details about the Klarna payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaParams struct {
	// Controls when the funds are captured from the customer's account.
	//
	// If provided, this parameter overrides the behavior of the top-level [capture_method](https://docs.stripe.com/api/payment_intents/update#update_payment_intent-capture_method) for this payment method type when finalizing the payment with this payment method type.
	//
	// If `capture_method` is already set on the PaymentIntent, providing an empty value for this parameter unsets the stored value for this payment method type.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// On-demand details if setting up or charging an on-demand payment.
	OnDemand *OrderPaymentSettingsPaymentMethodOptionsKlarnaOnDemandParams `form:"on_demand" json:"on_demand,omitempty"`
	// Preferred language of the Klarna authorization page that the customer is redirected to
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Subscription details if setting up or charging a subscription.
	Subscriptions []*OrderPaymentSettingsPaymentMethodOptionsKlarnaSubscriptionParams `form:"subscriptions" json:"subscriptions,omitempty"`
	// Supplementary Purchase Data for the corresponding Klarna payment
	SupplementaryPurchaseData *OrderPaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams `form:"supplementary_purchase_data" json:"supplementary_purchase_data,omitempty"`
	UnsetFields               []OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField               `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsKlarnaParams.
type OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetFieldCaptureMethod             OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField = "capture_method"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetFieldSubscriptions             OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField = "subscriptions"
	OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetFieldSupplementaryPurchaseData OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField = "supplementary_purchase_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsKlarnaParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `link`, this sub-hash contains details about the Link payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsLinkParams struct {
	// Controls when the funds are captured from the customer's account.
	//
	// If provided, this parameter overrides the behavior of the top-level [capture_method](https://docs.stripe.com/api/payment_intents/update#update_payment_intent-capture_method) for this payment method type when finalizing the payment with this payment method type.
	//
	// If `capture_method` is already set on the PaymentIntent, providing an empty value for this parameter unsets the stored value for this payment method type.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// [Deprecated] This is a legacy parameter that no longer has any function.
	// Deprecated:
	PersistentToken *string `form:"persistent_token" json:"persistent_token,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                        `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderPaymentSettingsPaymentMethodOptionsLinkParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsLinkParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsLinkParams.
type OrderPaymentSettingsPaymentMethodOptionsLinkParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsLinkParamsUnsetFieldCaptureMethod    OrderPaymentSettingsPaymentMethodOptionsLinkParamsUnsetField = "capture_method"
	OrderPaymentSettingsPaymentMethodOptionsLinkParamsUnsetFieldSetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsLinkParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsLinkParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsLinkParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `oxxo`, this sub-hash contains details about the OXXO payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsOXXOParams struct {
	// The number of calendar days before an OXXO voucher expires. For example, if you create an OXXO voucher on Monday and you set expires_after_days to 2, the OXXO invoice will expire on Wednesday at 23:59 America/Mexico_City time.
	ExpiresAfterDays *int64 `form:"expires_after_days" json:"expires_after_days,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// If paying by `p24`, this sub-hash contains details about the P24 payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsP24Params struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Confirm that the payer has accepted the P24 terms and conditions.
	TOSShownAndAccepted *bool `form:"tos_shown_and_accepted" json:"tos_shown_and_accepted,omitempty"`
}

// The tax information for the line item.
type OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTaxParams struct {
	// The tax for a single unit of the line item in minor units. Cannot be a negative number.
	Amount *int64 `form:"amount" json:"amount"`
	// The tax behavior for the line item.
	Behavior *string `form:"behavior" json:"behavior"`
}

// The line items purchased by the customer.
type OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemParams struct {
	// Type of the line item.
	Category *string `form:"category" json:"category,omitempty"`
	// Description of the line item.
	Description *string `form:"description" json:"description,omitempty"`
	// Descriptive name of the line item.
	Name *string `form:"name" json:"name"`
	// Quantity of the line item. Must be a positive number.
	Quantity *int64 `form:"quantity" json:"quantity"`
	// Client facing stock keeping unit, article number or similar.
	SKU *string `form:"sku" json:"sku,omitempty"`
	// The Stripe account ID of the connected account that sells the item.
	SoldBy *string `form:"sold_by" json:"sold_by,omitempty"`
	// The tax information for the line item.
	Tax *OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTaxParams `form:"tax" json:"tax,omitempty"`
	// Price for a single unit of the line item in minor units. Cannot be a negative number.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount"`
}

// If paying by `paypal`, this sub-hash contains details about the PayPal payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsPaypalParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// The line items purchased by the customer.
	LineItems []*OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// [Preferred locale](https://docs.stripe.com/payments/paypal/supported-locales) of the PayPal checkout page that the customer is redirected to.
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	ReferenceID *string `form:"reference_id" json:"reference_id,omitempty"`
	// The risk correlation ID for an on-session payment using a saved PayPal payment method.
	RiskCorrelationID *string `form:"risk_correlation_id" json:"risk_correlation_id,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers  []*string                                                        `form:"subsellers" json:"subsellers,omitempty"`
	UnsetFields []OrderPaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsPaypalParams.
type OrderPaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsPaypalParamsUnsetFieldCaptureMethod    OrderPaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField = "capture_method"
	OrderPaymentSettingsPaymentMethodOptionsPaypalParamsUnsetFieldSetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsPaypalParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for Mandate creation
type OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix *string                                                                           `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams.
type OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetFieldReferencePrefix OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Debit payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsSEPADebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate  *string                                                             `form:"target_date" json:"target_date,omitempty"`
	UnsetFields []OrderPaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsSEPADebitParams.
type OrderPaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetFieldSetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsSEPADebitParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `sofort`, this sub-hash contains details about the Sofort payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsSofortParams struct {
	// Language shown to the payer on redirect.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                          `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderPaymentSettingsPaymentMethodOptionsSofortParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsSofortParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsSofortParams.
type OrderPaymentSettingsPaymentMethodOptionsSofortParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsSofortParamsUnsetFieldPreferredLanguage OrderPaymentSettingsPaymentMethodOptionsSofortParamsUnsetField = "preferred_language"
	OrderPaymentSettingsPaymentMethodOptionsSofortParamsUnsetFieldSetupFutureUsage  OrderPaymentSettingsPaymentMethodOptionsSofortParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsSofortParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsSofortParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is ios, android, or mini_program.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The unique buyer ID for the app ID registered with WeChat Pay. Only required when client is mini_program.
	BuyerID *string `form:"buyer_id" json:"buyer_id,omitempty"`
	// The client type that the end customer will pay from
	Client *string `form:"client" json:"client,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// PaymentMethod-specific configuration to provide to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptionsParams struct {
	// If paying by `acss_debit`, this sub-hash contains details about the ACSS Debit payment method options to pass to the order's PaymentIntent.
	ACSSDebit *OrderPaymentSettingsPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If paying by `afterpay_clearpay`, this sub-hash contains details about the AfterpayClearpay payment method options to pass to the order's PaymentIntent.
	AfterpayClearpay *OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// If paying by `alipay`, this sub-hash contains details about the Alipay payment method options to pass to the order's PaymentIntent.
	Alipay *OrderPaymentSettingsPaymentMethodOptionsAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the order's PaymentIntent.
	Bancontact *OrderPaymentSettingsPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the order's PaymentIntent.
	Card *OrderPaymentSettingsPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// If paying by `customer_balance`, this sub-hash contains details about the Customer Balance payment method options to pass to the order's PaymentIntent.
	CustomerBalance *OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If paying by `ideal`, this sub-hash contains details about the iDEAL payment method options to pass to the order's PaymentIntent.
	IDEAL *OrderPaymentSettingsPaymentMethodOptionsIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// If paying by `klarna`, this sub-hash contains details about the Klarna payment method options to pass to the order's PaymentIntent.
	Klarna *OrderPaymentSettingsPaymentMethodOptionsKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If paying by `link`, this sub-hash contains details about the Link payment method options to pass to the order's PaymentIntent.
	Link *OrderPaymentSettingsPaymentMethodOptionsLinkParams `form:"link" json:"link,omitempty"`
	// If paying by `oxxo`, this sub-hash contains details about the OXXO payment method options to pass to the order's PaymentIntent.
	OXXO *OrderPaymentSettingsPaymentMethodOptionsOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// If paying by `p24`, this sub-hash contains details about the P24 payment method options to pass to the order's PaymentIntent.
	P24 *OrderPaymentSettingsPaymentMethodOptionsP24Params `form:"p24" json:"p24,omitempty"`
	// If paying by `paypal`, this sub-hash contains details about the PayPal payment method options to pass to the order's PaymentIntent.
	Paypal *OrderPaymentSettingsPaymentMethodOptionsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Debit payment method options to pass to the order's PaymentIntent.
	SEPADebit *OrderPaymentSettingsPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If paying by `sofort`, this sub-hash contains details about the Sofort payment method options to pass to the order's PaymentIntent.
	Sofort *OrderPaymentSettingsPaymentMethodOptionsSofortParams `form:"sofort" json:"sofort,omitempty"`
	// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the order's PaymentIntent.
	WeChatPay   *OrderPaymentSettingsPaymentMethodOptionsWeChatPayParams   `form:"wechat_pay" json:"wechat_pay,omitempty"`
	UnsetFields []OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField `form:"-" json:"-"`
}

// OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsPaymentMethodOptionsParams.
type OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField string

const (
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldACSSDebit        OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "acss_debit"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldAfterpayClearpay OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "afterpay_clearpay"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldAlipay           OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "alipay"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldBancontact       OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "bancontact"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldCard             OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "card"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldCustomerBalance  OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "customer_balance"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldIDEAL            OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "ideal"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldKlarna           OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "klarna"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldLink             OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "link"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldOXXO             OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "oxxo"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldP24              OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "p24"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldPaypal           OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "paypal"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldSEPADebit        OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "sepa_debit"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldSofort           OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "sofort"
	OrderPaymentSettingsPaymentMethodOptionsParamsUnsetFieldWeChatPay        OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField = "wechat_pay"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsPaymentMethodOptionsParams) AddUnsetField(field OrderPaymentSettingsPaymentMethodOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Provides configuration for completing a transfer for the order after it is paid.
type OrderPaymentSettingsTransferDataParams struct {
	// The amount that will be transferred automatically when the order is paid. If no amount is set, the full amount is transferred. There cannot be any line items with recurring prices when using this field.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// ID of the Connected account receiving the transfer.
	Destination *string `form:"destination" json:"destination"`
}

// Settings describing how the order should configure generated PaymentIntents.
type OrderPaymentSettingsParams struct {
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account.
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// PaymentMethod-specific configuration to provide to the order's PaymentIntent.
	PaymentMethodOptions *OrderPaymentSettingsPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The list of [payment method types](https://docs.stripe.com/payments/payment-methods/overview) to provide to the order's PaymentIntent. Do not include this attribute if you prefer to manage your payment methods from the [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods).
	PaymentMethodTypes []*string `form:"payment_method_types" json:"payment_method_types,omitempty"`
	// The URL to redirect the customer to after they authenticate their payment.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// For non-card charges, you can use this value as the complete description that appears on your customers' statements. Must contain at least one letter, maximum 22 characters.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the prefix (shortened descriptor) or statement descriptor that's set on the account to form the complete statement descriptor. Maximum 22 characters for the concatenated descriptor.
	StatementDescriptorSuffix *string `form:"statement_descriptor_suffix" json:"statement_descriptor_suffix,omitempty"`
	// Provides configuration for completing a transfer for the order after it is paid.
	TransferData *OrderPaymentSettingsTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	UnsetFields  []OrderPaymentSettingsParamsUnsetField  `form:"-" json:"-"`
}

// OrderPaymentSettingsParamsUnsetField is the list of fields that can be cleared/unset on OrderPaymentSettingsParams.
type OrderPaymentSettingsParamsUnsetField string

const (
	OrderPaymentSettingsParamsUnsetFieldApplicationFeeAmount OrderPaymentSettingsParamsUnsetField = "application_fee_amount"
	OrderPaymentSettingsParamsUnsetFieldReturnURL            OrderPaymentSettingsParamsUnsetField = "return_url"
	OrderPaymentSettingsParamsUnsetFieldTransferData         OrderPaymentSettingsParamsUnsetField = "transfer_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderPaymentSettingsParams) AddUnsetField(field OrderPaymentSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Payment information associated with the order, including payment settings.
type OrderPaymentParams struct {
	// Settings describing how the order should configure generated PaymentIntents.
	Settings *OrderPaymentSettingsParams `form:"settings" json:"settings"`
}

// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
type OrderShippingCostShippingRateDataDeliveryEstimateMaximumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The lower bound of the estimated range. If empty, represents no lower bound.
type OrderShippingCostShippingRateDataDeliveryEstimateMinimumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
type OrderShippingCostShippingRateDataDeliveryEstimateParams struct {
	// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
	Maximum *OrderShippingCostShippingRateDataDeliveryEstimateMaximumParams `form:"maximum" json:"maximum,omitempty"`
	// The lower bound of the estimated range. If empty, represents no lower bound.
	Minimum *OrderShippingCostShippingRateDataDeliveryEstimateMinimumParams `form:"minimum" json:"minimum,omitempty"`
}

// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type OrderShippingCostShippingRateDataFixedAmountCurrencyOptionsParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
type OrderShippingCostShippingRateDataFixedAmountParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*OrderShippingCostShippingRateDataFixedAmountCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
}

// Parameters to create a new ad-hoc shipping rate for this order.
type OrderShippingCostShippingRateDataParams struct {
	// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DeliveryEstimate *OrderShippingCostShippingRateDataDeliveryEstimateParams `form:"delivery_estimate" json:"delivery_estimate,omitempty"`
	// The name of the shipping rate, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DisplayName *string `form:"display_name" json:"display_name"`
	// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
	FixedAmount *OrderShippingCostShippingRateDataFixedAmountParams `form:"fixed_amount" json:"fixed_amount,omitempty"`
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
func (p *OrderShippingCostShippingRateDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for the customer cost of shipping for this order.
type OrderShippingCostParams struct {
	// The ID of the shipping rate to use for this order.
	ShippingRate *string `form:"shipping_rate" json:"shipping_rate,omitempty"`
	// Parameters to create a new ad-hoc shipping rate for this order.
	ShippingRateData *OrderShippingCostShippingRateDataParams `form:"shipping_rate_data" json:"shipping_rate_data,omitempty"`
}

// Shipping details for the order.
type OrderShippingDetailsParams struct {
	// The shipping address for the order.
	Address *AddressParams `form:"address" json:"address"`
	// The name of the recipient of the order.
	Name *string `form:"name" json:"name"`
	// The phone number (including extension) for the recipient of the order.
	Phone       *string                                `form:"phone" json:"phone,omitempty"`
	UnsetFields []OrderShippingDetailsParamsUnsetField `form:"-" json:"-"`
}

// OrderShippingDetailsParamsUnsetField is the list of fields that can be cleared/unset on OrderShippingDetailsParams.
type OrderShippingDetailsParamsUnsetField string

const (
	OrderShippingDetailsParamsUnsetFieldPhone OrderShippingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderShippingDetailsParams) AddUnsetField(field OrderShippingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The purchaser's tax IDs to be used for this order.
type OrderTaxDetailsTaxIDParams struct {
	// Type of the tax ID, one of `ad_nrt`, `ae_trn`, `al_tin`, `am_tin`, `ao_tin`, `ar_cuit`, `au_abn`, `au_acn`, `au_arn`, `au_wpn`, `aw_tin`, `az_tin`, `ba_tin`, `bb_tin`, `bd_bin`, `bf_ifu`, `bg_uic`, `bh_vat`, `bj_ifu`, `bo_tin`, `br_cnpj`, `br_cpf`, `bs_tin`, `bw_vat`, `by_tin`, `ca_bn`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `ca_qst`, `cd_nif`, `ch_uid`, `ch_vat`, `ci_vat`, `cl_tin`, `cm_niu`, `cn_tin`, `co_nit`, `cr_tin`, `cv_nif`, `cz_dic`, `de_stn`, `do_rcn`, `ec_ruc`, `eg_tin`, `es_cif`, `et_tin`, `eu_oss_vat`, `eu_vat`, `fo_vat`, `fr_siren`, `fr_siret`, `fr_spi`, `gb_vat`, `ge_vat`, `gh_tin`, `gi_tin`, `gn_nif`, `hk_br`, `hr_oib`, `hu_tin`, `ic_nif`, `id_npwp`, `il_vat`, `in_gst`, `is_kt`, `is_vat`, `it_cf`, `jp_cn`, `jp_rn`, `jp_trn`, `ke_pin`, `kg_tin`, `kh_tin`, `kr_brn`, `kz_bin`, `la_tin`, `li_uid`, `li_vat`, `lk_vat`, `ma_vat`, `md_cf`, `md_vat`, `me_pib`, `mk_vat`, `mr_nif`, `mu_vat`, `mx_rfc`, `my_frp`, `my_itn`, `my_sst`, `mz_nuit`, `ng_tin`, `no_vat`, `no_voec`, `np_pan`, `nz_bn`, `nz_gst`, `om_vat`, `pe_ruc`, `ph_tin`, `pl_nip`, `pt_nif`, `py_ruc`, `ro_tin`, `rs_pib`, `ru_inn`, `ru_kpp`, `sa_vat`, `sg_gst`, `sg_uen`, `si_tin`, `sm_coe`, `sn_ninea`, `sr_fin`, `sv_nit`, `th_vat`, `tj_tin`, `tr_tin`, `tt_bir`, `tt_vat`, `tw_vat`, `tz_vat`, `ua_vat`, `ug_tin`, `us_ein`, `uy_ruc`, `uz_tin`, `uz_vat`, `ve_rif`, `vn_tin`, `za_vat`, `zm_tin`, or `zw_tin`
	Type *string `form:"type" json:"type"`
	// Value of the tax ID.
	Value *string `form:"value" json:"value"`
}

// Additional tax details about the purchaser to be used for this order.
type OrderTaxDetailsParams struct {
	// The purchaser's tax exemption status. One of `none`, `exempt`, or `reverse`.
	TaxExempt *string `form:"tax_exempt" json:"tax_exempt,omitempty"`
	// The purchaser's tax IDs to be used for this order.
	TaxIDs      []*OrderTaxDetailsTaxIDParams     `form:"tax_ids" json:"tax_ids,omitempty"`
	UnsetFields []OrderTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// OrderTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on OrderTaxDetailsParams.
type OrderTaxDetailsParamsUnsetField string

const (
	OrderTaxDetailsParamsUnsetFieldTaxExempt OrderTaxDetailsParamsUnsetField = "tax_exempt"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderTaxDetailsParams) AddUnsetField(field OrderTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Creates a new open order object.
type OrderParams struct {
	Params `form:"*"`
	// Settings for automatic tax calculation for this order.
	AutomaticTax *OrderAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Billing details for the customer. If a customer is provided, this will be automatically populated with values from that customer if override values are not provided.
	BillingDetails *OrderBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The customer associated with this order.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// The coupons, promotion codes, and/or discounts to apply to the order. Pass the empty string `""` to unset this field.
	Discounts []*OrderDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The IP address of the purchaser for this order.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// A list of line items the customer is ordering. Each line item includes information about the product, the quantity, and the resulting cost.
	LineItems []*OrderLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Payment information associated with the order, including payment settings.
	Payment *OrderPaymentParams `form:"payment" json:"payment,omitempty"`
	// Settings for the customer cost of shipping for this order.
	ShippingCost *OrderShippingCostParams `form:"shipping_cost" json:"shipping_cost,omitempty"`
	// Shipping details for the order.
	ShippingDetails *OrderShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	// Additional tax details about the purchaser to be used for this order.
	TaxDetails  *OrderTaxDetailsParams  `form:"tax_details" json:"tax_details,omitempty"`
	UnsetFields []OrderParamsUnsetField `form:"-" json:"-"`
}

// OrderParamsUnsetField is the list of fields that can be cleared/unset on OrderParams.
type OrderParamsUnsetField string

const (
	OrderParamsUnsetFieldBillingDetails  OrderParamsUnsetField = "billing_details"
	OrderParamsUnsetFieldDescription     OrderParamsUnsetField = "description"
	OrderParamsUnsetFieldDiscounts       OrderParamsUnsetField = "discounts"
	OrderParamsUnsetFieldMetadata        OrderParamsUnsetField = "metadata"
	OrderParamsUnsetFieldShippingCost    OrderParamsUnsetField = "shipping_cost"
	OrderParamsUnsetFieldShippingDetails OrderParamsUnsetField = "shipping_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderParams) AddUnsetField(field OrderParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *OrderParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *OrderParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Submitting an Order transitions the status to processing and creates a PaymentIntent object so the order can be paid. If the Order has an amount_total of 0, no PaymentIntent object will be created. Once the order is submitted, its contents cannot be changed, unless the [reopen](https://docs.stripe.com/api#reopen_order) method is called.
type OrderSubmitParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// `expected_total` should always be set to the order's `amount_total` field. If they don't match, submitting the order will fail. This helps detect race conditions where something else concurrently modifies the order.
	ExpectedTotal *int64 `form:"expected_total" json:"expected_total"`
}

// AddExpand appends a new field to expand.
func (p *OrderSubmitParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Settings for automatic tax calculation for this order.
type OrderCreateAutomaticTaxParams struct {
	// Enable automatic tax calculation which will automatically compute tax rates on this order.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// Billing details for the customer. If a customer is provided, this will be automatically populated with values from that customer if override values are not provided.
type OrderCreateBillingDetailsParams struct {
	// The billing address provided by the customer.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The billing email provided by the customer.
	Email *string `form:"email" json:"email,omitempty"`
	// The billing name provided by the customer.
	Name *string `form:"name" json:"name,omitempty"`
	// The billing phone number provided by the customer.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// The coupons, promotion codes, and/or discounts to apply to the order.
type OrderCreateDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The discounts applied to this line item.
type OrderCreateLineItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
}

// Data used to generate a new Price object inline.
//
// The `price_data` parameter is an alternative to using the `product` or `price` parameters. If you create a Product upfront and configure a `Product.default_price`, pass the `product` parameter when creating a line item. If you prefer not to define Products upfront, or if you charge variable prices, pass the `price_data` parameter to describe the price for this line item.
//
// Each time you pass `price_data` we create a Price for the Product. This Price is hidden in both the Dashboard and API lists and cannot be reused.
type OrderCreateLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// ID of the [Product](https://docs.stripe.com/api/products) this [Price](https://docs.stripe.com/api/prices) belongs to.
	//
	// Use this to implement a variable-pricing model in your integration. This is required if `product_data` is not specified.
	Product *string `form:"product" json:"product,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// Other identifiers for this product.
type OrderCreateLineItemProductDataIdentifiersParams struct {
	// European Article Number (EAN) consisting of 8 or 13 digits and optional dashes. You may optionally provide a leading 0 for a total of 14 digits. The final digit is a validated check digit.
	Ean *string `form:"ean" json:"ean,omitempty"`
	// Global Trade Item Number (GTIN) consisting of 8, 12, 13, or 14 digits and optional dashes. The final digit is a validated check digit.
	Gtin *string `form:"gtin" json:"gtin,omitempty"`
	// International Standard Book Number (ISBN) consisting of 10 or 13 digits and optional dashes. The final digit is a validated check digit. For ISBN-10, the final digit may be a `X`.
	Isbn *string `form:"isbn" json:"isbn,omitempty"`
	// Japanese Article Number (JAN) consisting of 13 digits and optional dashes. The first two digits must either be `45` or `49`. The final digit is a validated check digit.
	Jan *string `form:"jan" json:"jan,omitempty"`
	// Manufacturer Part Number (MPN). May include up to 70 alphanumeric characters and dashes.
	Mpn *string `form:"mpn" json:"mpn,omitempty"`
	// National Stock Number (NSN) consisting of 13 digits and optional dashes. The seventh character may also be alphanumeric.
	Nsn *string `form:"nsn" json:"nsn,omitempty"`
	// Universal Product Code (UPC) consisting of 12 digits and optional dashes. The final digit is a validated check digit.
	Upc         *string                                                     `form:"upc" json:"upc,omitempty"`
	UnsetFields []OrderCreateLineItemProductDataIdentifiersParamsUnsetField `form:"-" json:"-"`
}

// OrderCreateLineItemProductDataIdentifiersParamsUnsetField is the list of fields that can be cleared/unset on OrderCreateLineItemProductDataIdentifiersParams.
type OrderCreateLineItemProductDataIdentifiersParamsUnsetField string

const (
	OrderCreateLineItemProductDataIdentifiersParamsUnsetFieldEan  OrderCreateLineItemProductDataIdentifiersParamsUnsetField = "ean"
	OrderCreateLineItemProductDataIdentifiersParamsUnsetFieldGtin OrderCreateLineItemProductDataIdentifiersParamsUnsetField = "gtin"
	OrderCreateLineItemProductDataIdentifiersParamsUnsetFieldIsbn OrderCreateLineItemProductDataIdentifiersParamsUnsetField = "isbn"
	OrderCreateLineItemProductDataIdentifiersParamsUnsetFieldJan  OrderCreateLineItemProductDataIdentifiersParamsUnsetField = "jan"
	OrderCreateLineItemProductDataIdentifiersParamsUnsetFieldMpn  OrderCreateLineItemProductDataIdentifiersParamsUnsetField = "mpn"
	OrderCreateLineItemProductDataIdentifiersParamsUnsetFieldNsn  OrderCreateLineItemProductDataIdentifiersParamsUnsetField = "nsn"
	OrderCreateLineItemProductDataIdentifiersParamsUnsetFieldUpc  OrderCreateLineItemProductDataIdentifiersParamsUnsetField = "upc"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreateLineItemProductDataIdentifiersParams) AddUnsetField(field OrderCreateLineItemProductDataIdentifiersParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The dimensions of this product for shipping purposes.
type OrderCreateLineItemProductDataPackageDimensionsParams struct {
	// Height, in inches. Maximum precision is 2 decimal places.
	Height *float64 `form:"height" json:"height"`
	// Length, in inches. Maximum precision is 2 decimal places.
	Length *float64 `form:"length" json:"length"`
	// Weight, in ounces. Maximum precision is 2 decimal places.
	Weight *float64 `form:"weight" json:"weight"`
	// Width, in inches. Maximum precision is 2 decimal places.
	Width *float64 `form:"width" json:"width"`
}

// Defines a [Product](https://docs.stripe.com/api/products) inline and adds it to the Order.
//
// `product_data` is an alternative to the `product` parameter. If you created a Product upfront, use the `product` parameter to refer to the existing Product. But if you prefer not to create Products upfront, pass the `product_data` parameter to define a Product inline as part of configuring the Order.
//
// `product_data` automatically creates a Product, just as if you had manually created the Product. If a Product with the same ID already exists, then `product_data` re-uses it to avoid duplicates.
type OrderCreateLineItemProductDataParams struct {
	// The product's description, meant to be displayable to the customer. Use this field to optionally store a long form explanation of the product being sold for your own rendering purposes.
	Description *string `form:"description" json:"description,omitempty"`
	// A unique identifier for this product.
	//
	// `product_data` automatically creates a Product with this ID. If a Product with the same ID already exists, then `product_data` re-uses it to avoid duplicates. If any of the fields in the existing Product are different from the values in `product_data`, `product_data` updates the existing Product with the new information. So set `product_data[id]` to the same string every time you sell the same product, but don't re-use the same string for different products.
	ID *string `form:"id" json:"id"`
	// Other identifiers for this product.
	Identifiers *OrderCreateLineItemProductDataIdentifiersParams `form:"identifiers" json:"identifiers,omitempty"`
	// A list of up to 8 URLs of images for this product, meant to be displayable to the customer.
	Images []*string `form:"images" json:"images,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The product's name, meant to be displayable to the customer.
	Name *string `form:"name" json:"name"`
	// The dimensions of this product for shipping purposes.
	PackageDimensions *OrderCreateLineItemProductDataPackageDimensionsParams `form:"package_dimensions" json:"package_dimensions,omitempty"`
	// Whether this product is shipped (i.e., physical goods).
	Shippable *bool `form:"shippable" json:"shippable,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// A URL of a publicly-accessible webpage for this product.
	URL         *string                                          `form:"url" json:"url,omitempty"`
	UnsetFields []OrderCreateLineItemProductDataParamsUnsetField `form:"-" json:"-"`
}

// OrderCreateLineItemProductDataParamsUnsetField is the list of fields that can be cleared/unset on OrderCreateLineItemProductDataParams.
type OrderCreateLineItemProductDataParamsUnsetField string

const (
	OrderCreateLineItemProductDataParamsUnsetFieldDescription       OrderCreateLineItemProductDataParamsUnsetField = "description"
	OrderCreateLineItemProductDataParamsUnsetFieldImages            OrderCreateLineItemProductDataParamsUnsetField = "images"
	OrderCreateLineItemProductDataParamsUnsetFieldMetadata          OrderCreateLineItemProductDataParamsUnsetField = "metadata"
	OrderCreateLineItemProductDataParamsUnsetFieldPackageDimensions OrderCreateLineItemProductDataParamsUnsetField = "package_dimensions"
	OrderCreateLineItemProductDataParamsUnsetFieldTaxCode           OrderCreateLineItemProductDataParamsUnsetField = "tax_code"
	OrderCreateLineItemProductDataParamsUnsetFieldURL               OrderCreateLineItemProductDataParamsUnsetField = "url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreateLineItemProductDataParams) AddUnsetField(field OrderCreateLineItemProductDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *OrderCreateLineItemProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A list of line items the customer is ordering. Each line item includes information about the product, the quantity, and the resulting cost.
type OrderCreateLineItemParams struct {
	// The description for the line item. Will default to the name of the associated product.
	Description *string `form:"description" json:"description,omitempty"`
	// The discounts applied to this line item.
	Discounts []*OrderCreateLineItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The ID of a [Price](https://docs.stripe.com/api/prices) to add to the Order.
	//
	// The `price` parameter is an alternative to using the `product` parameter. If each of your products are sold at a single price, you can set `Product.default_price` and then pass the `product` parameter when creating a line item. If your products are sold at several possible prices, use the `price` parameter to explicitly specify which one to use.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new Price object inline.
	//
	// The `price_data` parameter is an alternative to using the `product` or `price` parameters. If you create a Product upfront and configure a `Product.default_price`, pass the `product` parameter when creating a line item. If you prefer not to define Products upfront, or if you charge variable prices, pass the `price_data` parameter to describe the price for this line item.
	//
	// Each time you pass `price_data` we create a Price for the Product. This Price is hidden in both the Dashboard and API lists and cannot be reused.
	PriceData *OrderCreateLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The ID of a [Product](https://docs.stripe.com/api/products) to add to the Order.
	//
	// The Product must have a `default_price` specified. Otherwise, specify the price by passing the `price` or `price_data` parameter.
	Product *string `form:"product" json:"product,omitempty"`
	// Defines a [Product](https://docs.stripe.com/api/products) inline and adds it to the Order.
	//
	// `product_data` is an alternative to the `product` parameter. If you created a Product upfront, use the `product` parameter to refer to the existing Product. But if you prefer not to create Products upfront, pass the `product_data` parameter to define a Product inline as part of configuring the Order.
	//
	// `product_data` automatically creates a Product, just as if you had manually created the Product. If a Product with the same ID already exists, then `product_data` re-uses it to avoid duplicates.
	ProductData *OrderCreateLineItemProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// The quantity of the line item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates applied to this line item.
	TaxRates    []*string                             `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []OrderCreateLineItemParamsUnsetField `form:"-" json:"-"`
}

// OrderCreateLineItemParamsUnsetField is the list of fields that can be cleared/unset on OrderCreateLineItemParams.
type OrderCreateLineItemParamsUnsetField string

const (
	OrderCreateLineItemParamsUnsetFieldDiscounts OrderCreateLineItemParamsUnsetField = "discounts"
	OrderCreateLineItemParamsUnsetFieldTaxRates  OrderCreateLineItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreateLineItemParams) AddUnsetField(field OrderCreateLineItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for Mandate creation
type OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// A URL for custom mandate text to render during confirmation step.
	// The URL will be rendered with additional GET parameters `payment_intent` and `payment_intent_client_secret` when confirming a Payment Intent,
	// or `setup_intent` and `setup_intent_client_secret` when confirming a Setup Intent.
	CustomMandateURL *string `form:"custom_mandate_url" json:"custom_mandate_url,omitempty"`
	// Description of the mandate interval. Only required if 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription *string `form:"interval_description" json:"interval_description,omitempty"`
	// Payment schedule for the mandate.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Transaction type of the mandate.
	TransactionType *string                                                                                 `form:"transaction_type" json:"transaction_type,omitempty"`
	UnsetFields     []OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetFieldCustomMandateURL OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField = "custom_mandate_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `acss_debit`, this sub-hash contains details about the ACSS Debit payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod *string                                                                   `form:"verification_method" json:"verification_method,omitempty"`
	UnsetFields        []OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetFieldSetupFutureUsage OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `afterpay_clearpay`, this sub-hash contains details about the AfterpayClearpay payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsAfterpayClearpayParams struct {
	// Controls when the funds are captured from the customer's account.
	//
	// If provided, this parameter overrides the behavior of the top-level [capture_method](https://docs.stripe.com/api/payment_intents/update#update_payment_intent-capture_method) for this payment method type when finalizing the payment with this payment method type.
	//
	// If `capture_method` is already set on the PaymentIntent, providing an empty value for this parameter unsets the stored value for this payment method type.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// An internal identifier or reference this payment corresponds to. The identifier is limited to 128 characters and may contain only letters, digits, underscores, backslashes and dashes.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Indicates that you intend to make future payments with the payment method.
	//
	// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
	//
	// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// If paying by `alipay`, this sub-hash contains details about the Alipay payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                                `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetFieldSetupFutureUsage OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParams struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                                    `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetFieldSetupFutureUsage OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsCardParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with the payment method.
	//
	// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
	//
	// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Configuration for the eu_bank_transfer funding type.
type OrderCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type OrderCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for the eu_bank_transfer funding type.
	EUBankTransfer *OrderCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
	//
	// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
	RequestedAddressTypes []*string `form:"requested_address_types" json:"requested_address_types,omitempty"`
	// The list of bank transfer types that this PaymentIntent is allowed to use for funding Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type *string `form:"type" json:"type"`
}

// If paying by `customer_balance`, this sub-hash contains details about the Customer Balance payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *OrderCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// If paying by `ideal`, this sub-hash contains details about the iDEAL payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                               `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetFieldSetupFutureUsage OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// On-demand details if setting up or charging an on-demand payment.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaOnDemandParams struct {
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
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSubscriptionNextBillingParams struct {
	// The amount of the next charge for the subscription.
	Amount *int64 `form:"amount" json:"amount"`
	// The date of the next charge for the subscription in YYYY-MM-DD format.
	Date *string `form:"date" json:"date"`
}

// Subscription details if setting up or charging a subscription.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSubscriptionParams struct {
	// Unit of time between subscription charges.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals (specified in the `interval` attribute) between subscription charges. For example, `interval=month` and `interval_count=3` charges every 3 months.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Name for subscription.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes the upcoming charge for this subscription.
	NextBilling *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSubscriptionNextBillingParams `form:"next_billing" json:"next_billing,omitempty"`
	// A non-customer-facing reference to correlate subscription charges in the Klarna app. Use a value that persists across subscription charges.
	Reference *string `form:"reference" json:"reference"`
}

// Address of the arrival location.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary bus reservation details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Address of the event.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// List of insurances for this event.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// Supplementary event reservation details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailParams struct {
	// Indicates if the tickets are digitally checked when entering the venue.
	AccessControlledVenue *bool `form:"access_controlled_venue" json:"access_controlled_venue,omitempty"`
	// Address of the event.
	Address *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailAddressParams `form:"address" json:"address,omitempty"`
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// End timestamp of the event.
	EndsAt *int64 `form:"ends_at" json:"ends_at,omitempty"`
	// Company selling the ticket.
	EventCompanyName *string `form:"event_company_name" json:"event_company_name,omitempty"`
	// Name of the event.
	EventName *string `form:"event_name" json:"event_name,omitempty"`
	// Type of the event.
	EventType *string `form:"event_type" json:"event_type,omitempty"`
	// List of insurances for this event.
	Insurances []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// Start timestamp of the event.
	StartsAt *int64 `form:"starts_at" json:"starts_at,omitempty"`
	// Name of the venue where the event takes place.
	VenueName *string `form:"venue_name" json:"venue_name,omitempty"`
}

// Address of the arrival location.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary ferry reservation details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Supplementary insurance details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// The address of the selling or delivering merchant.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerMarketplaceSellerAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Supplementary marketplace seller details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerParams struct {
	// The references to line items for purchases with multiple associated sub-sellers.
	LineItemReferences []*string `form:"line_item_references" json:"line_item_references,omitempty"`
	// The address of the selling or delivering merchant.
	MarketplaceSellerAddress *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerMarketplaceSellerAddressParams `form:"marketplace_seller_address" json:"marketplace_seller_address,omitempty"`
	// The name of the marketplace seller.
	MarketplaceSellerName *string `form:"marketplace_seller_name" json:"marketplace_seller_name,omitempty"`
	// The unique identifier for the marketplace seller.
	MarketplaceSellerReference *string `form:"marketplace_seller_reference" json:"marketplace_seller_reference,omitempty"`
	// The number of transactions the sub-seller completed in the last 12 months.
	NumberOfTransactions *int64 `form:"number_of_transactions" json:"number_of_transactions,omitempty"`
	// The category of the product.
	ProductCategory *string `form:"product_category" json:"product_category,omitempty"`
	// The date when the seller's account with the marketplace was last logged in.
	SellerLastLoginAt *int64 `form:"seller_last_login_at" json:"seller_last_login_at,omitempty"`
	// The current rating of the marketplace seller. If the marketplace uses numeric ranking, map these to the enum values.
	SellerRating *string `form:"seller_rating" json:"seller_rating,omitempty"`
	// The date when the seller's account with the marketplace was created.
	SellerRegisteredAt *int64 `form:"seller_registered_at" json:"seller_registered_at,omitempty"`
	// The date when the seller's account with the marketplace was last updated.
	SellerUpdatedAt *int64 `form:"seller_updated_at" json:"seller_updated_at,omitempty"`
	// The references to shipping addresses for purchases with multiple associated sub-sellers.
	ShippingReferences []*string `form:"shipping_references" json:"shipping_references,omitempty"`
	// The accumulated amount of sales transactions made by the sub-merchant or sub-seller within the past 12 months in the payment currency. These transactions are in minor currency units.
	VolumeOfTransactions *int64 `form:"volume_of_transactions" json:"volume_of_transactions,omitempty"`
}

// Address of the arrival location.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary round trip reservation details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Address of the arrival location.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary train reservation details.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Voucher details, such as a gift card or discount code.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataVoucherParams struct {
	// Name of associated or partner company for this voucher.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// The voucher validity end time.
	EndsAt *int64 `form:"ends_at" json:"ends_at,omitempty"`
	// The voucher validity start time.
	StartsAt *int64 `form:"starts_at" json:"starts_at,omitempty"`
	// The issuer or provider of this voucher.
	VoucherCompany *string `form:"voucher_company" json:"voucher_company,omitempty"`
	// The name or reference to identify the voucher.
	VoucherName *string `form:"voucher_name" json:"voucher_name,omitempty"`
	// The type of this voucher.
	VoucherType *string `form:"voucher_type" json:"voucher_type,omitempty"`
}

// Supplementary Purchase Data for the corresponding Klarna payment
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams struct {
	// Supplementary bus reservation details.
	BusReservationDetails []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailParams `form:"bus_reservation_details" json:"bus_reservation_details,omitempty"`
	// Supplementary event reservation details.
	EventReservationDetails []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailParams `form:"event_reservation_details" json:"event_reservation_details,omitempty"`
	// Supplementary ferry reservation details.
	FerryReservationDetails []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailParams `form:"ferry_reservation_details" json:"ferry_reservation_details,omitempty"`
	// Supplementary insurance details.
	Insurances []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// Supplementary marketplace seller details.
	MarketplaceSellers []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerParams `form:"marketplace_sellers" json:"marketplace_sellers,omitempty"`
	// Supplementary round trip reservation details.
	RoundTripReservationDetails []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailParams `form:"round_trip_reservation_details" json:"round_trip_reservation_details,omitempty"`
	// Supplementary train reservation details.
	TrainReservationDetails []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailParams `form:"train_reservation_details" json:"train_reservation_details,omitempty"`
	// Voucher details, such as a gift card or discount code.
	Vouchers    []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataVoucherParams   `form:"vouchers" json:"vouchers,omitempty"`
	UnsetFields []OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldBusReservationDetails       OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "bus_reservation_details"
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldEventReservationDetails     OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "event_reservation_details"
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldFerryReservationDetails     OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "ferry_reservation_details"
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldInsurances                  OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "insurances"
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldMarketplaceSellers          OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "marketplace_sellers"
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldRoundTripReservationDetails OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "round_trip_reservation_details"
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldTrainReservationDetails     OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "train_reservation_details"
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldVouchers                    OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "vouchers"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `klarna`, this sub-hash contains details about the Klarna payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParams struct {
	// Controls when the funds are captured from the customer's account.
	//
	// If provided, this parameter overrides the behavior of the top-level [capture_method](https://docs.stripe.com/api/payment_intents/update#update_payment_intent-capture_method) for this payment method type when finalizing the payment with this payment method type.
	//
	// If `capture_method` is already set on the PaymentIntent, providing an empty value for this parameter unsets the stored value for this payment method type.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// On-demand details if setting up or charging an on-demand payment.
	OnDemand *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaOnDemandParams `form:"on_demand" json:"on_demand,omitempty"`
	// Preferred language of the Klarna authorization page that the customer is redirected to
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Subscription details if setting up or charging a subscription.
	Subscriptions []*OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSubscriptionParams `form:"subscriptions" json:"subscriptions,omitempty"`
	// Supplementary Purchase Data for the corresponding Klarna payment
	SupplementaryPurchaseData *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams `form:"supplementary_purchase_data" json:"supplementary_purchase_data,omitempty"`
	UnsetFields               []OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField               `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetFieldCaptureMethod             OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField = "capture_method"
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetFieldSubscriptions             OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField = "subscriptions"
	OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetFieldSupplementaryPurchaseData OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField = "supplementary_purchase_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `link`, this sub-hash contains details about the Link payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsLinkParams struct {
	// Controls when the funds are captured from the customer's account.
	//
	// If provided, this parameter overrides the behavior of the top-level [capture_method](https://docs.stripe.com/api/payment_intents/update#update_payment_intent-capture_method) for this payment method type when finalizing the payment with this payment method type.
	//
	// If `capture_method` is already set on the PaymentIntent, providing an empty value for this parameter unsets the stored value for this payment method type.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// [Deprecated] This is a legacy parameter that no longer has any function.
	// Deprecated:
	PersistentToken *string `form:"persistent_token" json:"persistent_token,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                              `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderCreatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsLinkParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetFieldCaptureMethod    OrderCreatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField = "capture_method"
	OrderCreatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetFieldSetupFutureUsage OrderCreatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsLinkParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `oxxo`, this sub-hash contains details about the OXXO payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsOXXOParams struct {
	// The number of calendar days before an OXXO voucher expires. For example, if you create an OXXO voucher on Monday and you set expires_after_days to 2, the OXXO invoice will expire on Wednesday at 23:59 America/Mexico_City time.
	ExpiresAfterDays *int64 `form:"expires_after_days" json:"expires_after_days,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// If paying by `p24`, this sub-hash contains details about the P24 payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsP24Params struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Confirm that the payer has accepted the P24 terms and conditions.
	TOSShownAndAccepted *bool `form:"tos_shown_and_accepted" json:"tos_shown_and_accepted,omitempty"`
}

// The tax information for the line item.
type OrderCreatePaymentSettingsPaymentMethodOptionsPaypalLineItemTaxParams struct {
	// The tax for a single unit of the line item in minor units. Cannot be a negative number.
	Amount *int64 `form:"amount" json:"amount"`
	// The tax behavior for the line item.
	Behavior *string `form:"behavior" json:"behavior"`
}

// The line items purchased by the customer.
type OrderCreatePaymentSettingsPaymentMethodOptionsPaypalLineItemParams struct {
	// Type of the line item.
	Category *string `form:"category" json:"category,omitempty"`
	// Description of the line item.
	Description *string `form:"description" json:"description,omitempty"`
	// Descriptive name of the line item.
	Name *string `form:"name" json:"name"`
	// Quantity of the line item. Must be a positive number.
	Quantity *int64 `form:"quantity" json:"quantity"`
	// Client facing stock keeping unit, article number or similar.
	SKU *string `form:"sku" json:"sku,omitempty"`
	// The Stripe account ID of the connected account that sells the item.
	SoldBy *string `form:"sold_by" json:"sold_by,omitempty"`
	// The tax information for the line item.
	Tax *OrderCreatePaymentSettingsPaymentMethodOptionsPaypalLineItemTaxParams `form:"tax" json:"tax,omitempty"`
	// Price for a single unit of the line item in minor units. Cannot be a negative number.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount"`
}

// If paying by `paypal`, this sub-hash contains details about the PayPal payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// The line items purchased by the customer.
	LineItems []*OrderCreatePaymentSettingsPaymentMethodOptionsPaypalLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// [Preferred locale](https://docs.stripe.com/payments/paypal/supported-locales) of the PayPal checkout page that the customer is redirected to.
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	ReferenceID *string `form:"reference_id" json:"reference_id,omitempty"`
	// The risk correlation ID for an on-session payment using a saved PayPal payment method.
	RiskCorrelationID *string `form:"risk_correlation_id" json:"risk_correlation_id,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers  []*string                                                              `form:"subsellers" json:"subsellers,omitempty"`
	UnsetFields []OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetFieldCaptureMethod    OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField = "capture_method"
	OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetFieldSetupFutureUsage OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for Mandate creation
type OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix *string                                                                                 `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetFieldReferencePrefix OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Debit payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate  *string                                                                   `form:"target_date" json:"target_date,omitempty"`
	UnsetFields []OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetFieldSetupFutureUsage OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `sofort`, this sub-hash contains details about the Sofort payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsSofortParams struct {
	// Language shown to the payer on redirect.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                                `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderCreatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField `form:"-" json:"-"`
}

// OrderCreatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField is the list of fields that can be cleared/unset on OrderCreatePaymentSettingsPaymentMethodOptionsSofortParams.
type OrderCreatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField string

const (
	OrderCreatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetFieldPreferredLanguage OrderCreatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField = "preferred_language"
	OrderCreatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetFieldSetupFutureUsage  OrderCreatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreatePaymentSettingsPaymentMethodOptionsSofortParams) AddUnsetField(field OrderCreatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is ios, android, or mini_program.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The unique buyer ID for the app ID registered with WeChat Pay. Only required when client is mini_program.
	BuyerID *string `form:"buyer_id" json:"buyer_id,omitempty"`
	// The client type that the end customer will pay from
	Client *string `form:"client" json:"client,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// PaymentMethod-specific configuration to provide to the order's PaymentIntent.
type OrderCreatePaymentSettingsPaymentMethodOptionsParams struct {
	// If paying by `acss_debit`, this sub-hash contains details about the ACSS Debit payment method options to pass to the order's PaymentIntent.
	ACSSDebit *OrderCreatePaymentSettingsPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If paying by `afterpay_clearpay`, this sub-hash contains details about the AfterpayClearpay payment method options to pass to the order's PaymentIntent.
	AfterpayClearpay *OrderCreatePaymentSettingsPaymentMethodOptionsAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// If paying by `alipay`, this sub-hash contains details about the Alipay payment method options to pass to the order's PaymentIntent.
	Alipay *OrderCreatePaymentSettingsPaymentMethodOptionsAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the order's PaymentIntent.
	Bancontact *OrderCreatePaymentSettingsPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the order's PaymentIntent.
	Card *OrderCreatePaymentSettingsPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// If paying by `customer_balance`, this sub-hash contains details about the Customer Balance payment method options to pass to the order's PaymentIntent.
	CustomerBalance *OrderCreatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If paying by `ideal`, this sub-hash contains details about the iDEAL payment method options to pass to the order's PaymentIntent.
	IDEAL *OrderCreatePaymentSettingsPaymentMethodOptionsIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// If paying by `klarna`, this sub-hash contains details about the Klarna payment method options to pass to the order's PaymentIntent.
	Klarna *OrderCreatePaymentSettingsPaymentMethodOptionsKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If paying by `link`, this sub-hash contains details about the Link payment method options to pass to the order's PaymentIntent.
	Link *OrderCreatePaymentSettingsPaymentMethodOptionsLinkParams `form:"link" json:"link,omitempty"`
	// If paying by `oxxo`, this sub-hash contains details about the OXXO payment method options to pass to the order's PaymentIntent.
	OXXO *OrderCreatePaymentSettingsPaymentMethodOptionsOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// If paying by `p24`, this sub-hash contains details about the P24 payment method options to pass to the order's PaymentIntent.
	P24 *OrderCreatePaymentSettingsPaymentMethodOptionsP24Params `form:"p24" json:"p24,omitempty"`
	// If paying by `paypal`, this sub-hash contains details about the PayPal payment method options to pass to the order's PaymentIntent.
	Paypal *OrderCreatePaymentSettingsPaymentMethodOptionsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Debit payment method options to pass to the order's PaymentIntent.
	SEPADebit *OrderCreatePaymentSettingsPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If paying by `sofort`, this sub-hash contains details about the Sofort payment method options to pass to the order's PaymentIntent.
	Sofort *OrderCreatePaymentSettingsPaymentMethodOptionsSofortParams `form:"sofort" json:"sofort,omitempty"`
	// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the order's PaymentIntent.
	WeChatPay *OrderCreatePaymentSettingsPaymentMethodOptionsWeChatPayParams `form:"wechat_pay" json:"wechat_pay,omitempty"`
}

// Provides configuration for completing a transfer for the order after it is paid.
type OrderCreatePaymentSettingsTransferDataParams struct {
	// The amount that will be transferred automatically when the order is paid. If no amount is set, the full amount is transferred. There cannot be any line items with recurring prices when using this field.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// ID of the Connected account receiving the transfer.
	Destination *string `form:"destination" json:"destination"`
}

// Settings describing how the order should configure generated PaymentIntents.
type OrderCreatePaymentSettingsParams struct {
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account.
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// PaymentMethod-specific configuration to provide to the order's PaymentIntent.
	PaymentMethodOptions *OrderCreatePaymentSettingsPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The list of [payment method types](https://docs.stripe.com/payments/payment-methods/overview) to provide to the order's PaymentIntent. Do not include this attribute if you prefer to manage your payment methods from the [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods).
	PaymentMethodTypes []*string `form:"payment_method_types" json:"payment_method_types,omitempty"`
	// The URL to redirect the customer to after they authenticate their payment.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// For non-card charges, you can use this value as the complete description that appears on your customers' statements. Must contain at least one letter, maximum 22 characters.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the prefix (shortened descriptor) or statement descriptor that's set on the account to form the complete statement descriptor. Maximum 22 characters for the concatenated descriptor.
	StatementDescriptorSuffix *string `form:"statement_descriptor_suffix" json:"statement_descriptor_suffix,omitempty"`
	// Provides configuration for completing a transfer for the order after it is paid.
	TransferData *OrderCreatePaymentSettingsTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
}

// Payment information associated with the order, including payment settings.
type OrderCreatePaymentParams struct {
	// Settings describing how the order should configure generated PaymentIntents.
	Settings *OrderCreatePaymentSettingsParams `form:"settings" json:"settings"`
}

// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
type OrderCreateShippingCostShippingRateDataDeliveryEstimateMaximumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The lower bound of the estimated range. If empty, represents no lower bound.
type OrderCreateShippingCostShippingRateDataDeliveryEstimateMinimumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
type OrderCreateShippingCostShippingRateDataDeliveryEstimateParams struct {
	// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
	Maximum *OrderCreateShippingCostShippingRateDataDeliveryEstimateMaximumParams `form:"maximum" json:"maximum,omitempty"`
	// The lower bound of the estimated range. If empty, represents no lower bound.
	Minimum *OrderCreateShippingCostShippingRateDataDeliveryEstimateMinimumParams `form:"minimum" json:"minimum,omitempty"`
}

// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type OrderCreateShippingCostShippingRateDataFixedAmountCurrencyOptionsParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
type OrderCreateShippingCostShippingRateDataFixedAmountParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*OrderCreateShippingCostShippingRateDataFixedAmountCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
}

// Parameters to create a new ad-hoc shipping rate for this order.
type OrderCreateShippingCostShippingRateDataParams struct {
	// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DeliveryEstimate *OrderCreateShippingCostShippingRateDataDeliveryEstimateParams `form:"delivery_estimate" json:"delivery_estimate,omitempty"`
	// The name of the shipping rate, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DisplayName *string `form:"display_name" json:"display_name"`
	// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
	FixedAmount *OrderCreateShippingCostShippingRateDataFixedAmountParams `form:"fixed_amount" json:"fixed_amount,omitempty"`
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
func (p *OrderCreateShippingCostShippingRateDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for the customer cost of shipping for this order.
type OrderCreateShippingCostParams struct {
	// The ID of the shipping rate to use for this order.
	ShippingRate *string `form:"shipping_rate" json:"shipping_rate,omitempty"`
	// Parameters to create a new ad-hoc shipping rate for this order.
	ShippingRateData *OrderCreateShippingCostShippingRateDataParams `form:"shipping_rate_data" json:"shipping_rate_data,omitempty"`
}

// Shipping details for the order.
type OrderCreateShippingDetailsParams struct {
	// The shipping address for the order.
	Address *AddressParams `form:"address" json:"address"`
	// The name of the recipient of the order.
	Name *string `form:"name" json:"name"`
	// The phone number (including extension) for the recipient of the order.
	Phone       *string                                      `form:"phone" json:"phone,omitempty"`
	UnsetFields []OrderCreateShippingDetailsParamsUnsetField `form:"-" json:"-"`
}

// OrderCreateShippingDetailsParamsUnsetField is the list of fields that can be cleared/unset on OrderCreateShippingDetailsParams.
type OrderCreateShippingDetailsParamsUnsetField string

const (
	OrderCreateShippingDetailsParamsUnsetFieldPhone OrderCreateShippingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreateShippingDetailsParams) AddUnsetField(field OrderCreateShippingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The purchaser's tax IDs to be used for this order.
type OrderCreateTaxDetailsTaxIDParams struct {
	// Type of the tax ID, one of `ad_nrt`, `ae_trn`, `al_tin`, `am_tin`, `ao_tin`, `ar_cuit`, `au_abn`, `au_acn`, `au_arn`, `au_wpn`, `aw_tin`, `az_tin`, `ba_tin`, `bb_tin`, `bd_bin`, `bf_ifu`, `bg_uic`, `bh_vat`, `bj_ifu`, `bo_tin`, `br_cnpj`, `br_cpf`, `bs_tin`, `bw_vat`, `by_tin`, `ca_bn`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `ca_qst`, `cd_nif`, `ch_uid`, `ch_vat`, `ci_vat`, `cl_tin`, `cm_niu`, `cn_tin`, `co_nit`, `cr_tin`, `cv_nif`, `cz_dic`, `de_stn`, `do_rcn`, `ec_ruc`, `eg_tin`, `es_cif`, `et_tin`, `eu_oss_vat`, `eu_vat`, `fo_vat`, `fr_siren`, `fr_siret`, `fr_spi`, `gb_vat`, `ge_vat`, `gh_tin`, `gi_tin`, `gn_nif`, `hk_br`, `hr_oib`, `hu_tin`, `ic_nif`, `id_npwp`, `il_vat`, `in_gst`, `is_kt`, `is_vat`, `it_cf`, `jp_cn`, `jp_rn`, `jp_trn`, `ke_pin`, `kg_tin`, `kh_tin`, `kr_brn`, `kz_bin`, `la_tin`, `li_uid`, `li_vat`, `lk_vat`, `ma_vat`, `md_cf`, `md_vat`, `me_pib`, `mk_vat`, `mr_nif`, `mu_vat`, `mx_rfc`, `my_frp`, `my_itn`, `my_sst`, `mz_nuit`, `ng_tin`, `no_vat`, `no_voec`, `np_pan`, `nz_bn`, `nz_gst`, `om_vat`, `pe_ruc`, `ph_tin`, `pl_nip`, `pt_nif`, `py_ruc`, `ro_tin`, `rs_pib`, `ru_inn`, `ru_kpp`, `sa_vat`, `sg_gst`, `sg_uen`, `si_tin`, `sm_coe`, `sn_ninea`, `sr_fin`, `sv_nit`, `th_vat`, `tj_tin`, `tr_tin`, `tt_bir`, `tt_vat`, `tw_vat`, `tz_vat`, `ua_vat`, `ug_tin`, `us_ein`, `uy_ruc`, `uz_tin`, `uz_vat`, `ve_rif`, `vn_tin`, `za_vat`, `zm_tin`, or `zw_tin`
	Type *string `form:"type" json:"type"`
	// Value of the tax ID.
	Value *string `form:"value" json:"value"`
}

// Additional tax details about the purchaser to be used for this order.
type OrderCreateTaxDetailsParams struct {
	// The purchaser's tax exemption status. One of `none`, `exempt`, or `reverse`.
	TaxExempt *string `form:"tax_exempt" json:"tax_exempt,omitempty"`
	// The purchaser's tax IDs to be used for this order.
	TaxIDs      []*OrderCreateTaxDetailsTaxIDParams     `form:"tax_ids" json:"tax_ids,omitempty"`
	UnsetFields []OrderCreateTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// OrderCreateTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on OrderCreateTaxDetailsParams.
type OrderCreateTaxDetailsParamsUnsetField string

const (
	OrderCreateTaxDetailsParamsUnsetFieldTaxExempt OrderCreateTaxDetailsParamsUnsetField = "tax_exempt"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreateTaxDetailsParams) AddUnsetField(field OrderCreateTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Creates a new open order object.
type OrderCreateParams struct {
	Params `form:"*"`
	// Settings for automatic tax calculation for this order.
	AutomaticTax *OrderCreateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Billing details for the customer. If a customer is provided, this will be automatically populated with values from that customer if override values are not provided.
	BillingDetails *OrderCreateBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The customer associated with this order.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// The coupons, promotion codes, and/or discounts to apply to the order.
	Discounts []*OrderCreateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The IP address of the purchaser for this order.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// A list of line items the customer is ordering. Each line item includes information about the product, the quantity, and the resulting cost.
	LineItems []*OrderCreateLineItemParams `form:"line_items" json:"line_items"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Payment information associated with the order, including payment settings.
	Payment *OrderCreatePaymentParams `form:"payment" json:"payment,omitempty"`
	// Settings for the customer cost of shipping for this order.
	ShippingCost *OrderCreateShippingCostParams `form:"shipping_cost" json:"shipping_cost,omitempty"`
	// Shipping details for the order.
	ShippingDetails *OrderCreateShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	// Additional tax details about the purchaser to be used for this order.
	TaxDetails  *OrderCreateTaxDetailsParams  `form:"tax_details" json:"tax_details,omitempty"`
	UnsetFields []OrderCreateParamsUnsetField `form:"-" json:"-"`
}

// OrderCreateParamsUnsetField is the list of fields that can be cleared/unset on OrderCreateParams.
type OrderCreateParamsUnsetField string

const (
	OrderCreateParamsUnsetFieldBillingDetails  OrderCreateParamsUnsetField = "billing_details"
	OrderCreateParamsUnsetFieldDiscounts       OrderCreateParamsUnsetField = "discounts"
	OrderCreateParamsUnsetFieldShippingCost    OrderCreateParamsUnsetField = "shipping_cost"
	OrderCreateParamsUnsetFieldShippingDetails OrderCreateParamsUnsetField = "shipping_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderCreateParams) AddUnsetField(field OrderCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *OrderCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *OrderCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves the details of an existing order. Supply the unique order ID from either an order creation request or the order list, and Stripe will return the corresponding order information.
type OrderRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *OrderRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Settings for automatic tax calculation for this order.
type OrderUpdateAutomaticTaxParams struct {
	// Enable automatic tax calculation which will automatically compute tax rates on this order.
	Enabled *bool `form:"enabled" json:"enabled"`
}

// Billing details for the customer. If a customer is provided, this will be automatically populated with values from that customer if override values are not provided.
type OrderUpdateBillingDetailsParams struct {
	// The billing address provided by the customer.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The billing email provided by the customer.
	Email *string `form:"email" json:"email,omitempty"`
	// The billing name provided by the customer.
	Name *string `form:"name" json:"name,omitempty"`
	// The billing phone number provided by the customer.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// The coupons, promotion codes, and/or discounts to apply to the order. Pass the empty string `""` to unset this field.
type OrderUpdateDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The discounts applied to this line item.
type OrderUpdateLineItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
}

// Data used to generate a new Price object inline.
//
// The `price_data` parameter is an alternative to using the `product` or `price` parameters. If you create a Product upfront and configure a `Product.default_price`, pass the `product` parameter when creating a line item. If you prefer not to define Products upfront, or if you charge variable prices, pass the `price_data` parameter to describe the price for this line item.
//
// Each time you pass `price_data` we create a Price for the Product. This Price is hidden in both the Dashboard and API lists and cannot be reused.
type OrderUpdateLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// ID of the [Product](https://docs.stripe.com/api/products) this [Price](https://docs.stripe.com/api/prices) belongs to.
	//
	// Use this to implement a variable-pricing model in your integration. This is required if `product_data` is not specified.
	Product *string `form:"product" json:"product,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-categories-tax-behavior#setting-a-default-tax-behavior-(recommended)) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A positive integer in cents (or local equivalent) (or 0 for a free price) representing how much to charge.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// Other identifiers for this product.
type OrderUpdateLineItemProductDataIdentifiersParams struct {
	// European Article Number (EAN) consisting of 8 or 13 digits and optional dashes. You may optionally provide a leading 0 for a total of 14 digits. The final digit is a validated check digit.
	Ean *string `form:"ean" json:"ean,omitempty"`
	// Global Trade Item Number (GTIN) consisting of 8, 12, 13, or 14 digits and optional dashes. The final digit is a validated check digit.
	Gtin *string `form:"gtin" json:"gtin,omitempty"`
	// International Standard Book Number (ISBN) consisting of 10 or 13 digits and optional dashes. The final digit is a validated check digit. For ISBN-10, the final digit may be a `X`.
	Isbn *string `form:"isbn" json:"isbn,omitempty"`
	// Japanese Article Number (JAN) consisting of 13 digits and optional dashes. The first two digits must either be `45` or `49`. The final digit is a validated check digit.
	Jan *string `form:"jan" json:"jan,omitempty"`
	// Manufacturer Part Number (MPN). May include up to 70 alphanumeric characters and dashes.
	Mpn *string `form:"mpn" json:"mpn,omitempty"`
	// National Stock Number (NSN) consisting of 13 digits and optional dashes. The seventh character may also be alphanumeric.
	Nsn *string `form:"nsn" json:"nsn,omitempty"`
	// Universal Product Code (UPC) consisting of 12 digits and optional dashes. The final digit is a validated check digit.
	Upc         *string                                                     `form:"upc" json:"upc,omitempty"`
	UnsetFields []OrderUpdateLineItemProductDataIdentifiersParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdateLineItemProductDataIdentifiersParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdateLineItemProductDataIdentifiersParams.
type OrderUpdateLineItemProductDataIdentifiersParamsUnsetField string

const (
	OrderUpdateLineItemProductDataIdentifiersParamsUnsetFieldEan  OrderUpdateLineItemProductDataIdentifiersParamsUnsetField = "ean"
	OrderUpdateLineItemProductDataIdentifiersParamsUnsetFieldGtin OrderUpdateLineItemProductDataIdentifiersParamsUnsetField = "gtin"
	OrderUpdateLineItemProductDataIdentifiersParamsUnsetFieldIsbn OrderUpdateLineItemProductDataIdentifiersParamsUnsetField = "isbn"
	OrderUpdateLineItemProductDataIdentifiersParamsUnsetFieldJan  OrderUpdateLineItemProductDataIdentifiersParamsUnsetField = "jan"
	OrderUpdateLineItemProductDataIdentifiersParamsUnsetFieldMpn  OrderUpdateLineItemProductDataIdentifiersParamsUnsetField = "mpn"
	OrderUpdateLineItemProductDataIdentifiersParamsUnsetFieldNsn  OrderUpdateLineItemProductDataIdentifiersParamsUnsetField = "nsn"
	OrderUpdateLineItemProductDataIdentifiersParamsUnsetFieldUpc  OrderUpdateLineItemProductDataIdentifiersParamsUnsetField = "upc"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdateLineItemProductDataIdentifiersParams) AddUnsetField(field OrderUpdateLineItemProductDataIdentifiersParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The dimensions of this product for shipping purposes.
type OrderUpdateLineItemProductDataPackageDimensionsParams struct {
	// Height, in inches. Maximum precision is 2 decimal places.
	Height *float64 `form:"height" json:"height"`
	// Length, in inches. Maximum precision is 2 decimal places.
	Length *float64 `form:"length" json:"length"`
	// Weight, in ounces. Maximum precision is 2 decimal places.
	Weight *float64 `form:"weight" json:"weight"`
	// Width, in inches. Maximum precision is 2 decimal places.
	Width *float64 `form:"width" json:"width"`
}

// Defines a [Product](https://docs.stripe.com/api/products) inline and adds it to the Order.
//
// `product_data` is an alternative to the `product` parameter. If you created a Product upfront, use the `product` parameter to refer to the existing Product. But if you prefer not to create Products upfront, pass the `product_data` parameter to define a Product inline as part of configuring the Order.
//
// `product_data` automatically creates a Product, just as if you had manually created the Product. If a Product with the same ID already exists, then `product_data` re-uses it to avoid duplicates.
type OrderUpdateLineItemProductDataParams struct {
	// The product's description, meant to be displayable to the customer. Use this field to optionally store a long form explanation of the product being sold for your own rendering purposes.
	Description *string `form:"description" json:"description,omitempty"`
	// A unique identifier for this product.
	//
	// `product_data` automatically creates a Product with this ID. If a Product with the same ID already exists, then `product_data` re-uses it to avoid duplicates. If any of the fields in the existing Product are different from the values in `product_data`, `product_data` updates the existing Product with the new information. So set `product_data[id]` to the same string every time you sell the same product, but don't re-use the same string for different products.
	ID *string `form:"id" json:"id"`
	// Other identifiers for this product.
	Identifiers *OrderUpdateLineItemProductDataIdentifiersParams `form:"identifiers" json:"identifiers,omitempty"`
	// A list of up to 8 URLs of images for this product, meant to be displayable to the customer.
	Images []*string `form:"images" json:"images,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The product's name, meant to be displayable to the customer.
	Name *string `form:"name" json:"name"`
	// The dimensions of this product for shipping purposes.
	PackageDimensions *OrderUpdateLineItemProductDataPackageDimensionsParams `form:"package_dimensions" json:"package_dimensions,omitempty"`
	// Whether this product is shipped (i.e., physical goods).
	Shippable *bool `form:"shippable" json:"shippable,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// A URL of a publicly-accessible webpage for this product.
	URL         *string                                          `form:"url" json:"url,omitempty"`
	UnsetFields []OrderUpdateLineItemProductDataParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdateLineItemProductDataParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdateLineItemProductDataParams.
type OrderUpdateLineItemProductDataParamsUnsetField string

const (
	OrderUpdateLineItemProductDataParamsUnsetFieldDescription       OrderUpdateLineItemProductDataParamsUnsetField = "description"
	OrderUpdateLineItemProductDataParamsUnsetFieldImages            OrderUpdateLineItemProductDataParamsUnsetField = "images"
	OrderUpdateLineItemProductDataParamsUnsetFieldMetadata          OrderUpdateLineItemProductDataParamsUnsetField = "metadata"
	OrderUpdateLineItemProductDataParamsUnsetFieldPackageDimensions OrderUpdateLineItemProductDataParamsUnsetField = "package_dimensions"
	OrderUpdateLineItemProductDataParamsUnsetFieldTaxCode           OrderUpdateLineItemProductDataParamsUnsetField = "tax_code"
	OrderUpdateLineItemProductDataParamsUnsetFieldURL               OrderUpdateLineItemProductDataParamsUnsetField = "url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdateLineItemProductDataParams) AddUnsetField(field OrderUpdateLineItemProductDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *OrderUpdateLineItemProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A list of line items the customer is ordering. Each line item includes information about the product, the quantity, and the resulting cost.
type OrderUpdateLineItemParams struct {
	// The description for the line item. Will default to the name of the associated product.
	Description *string `form:"description" json:"description,omitempty"`
	// The discounts applied to this line item.
	Discounts []*OrderUpdateLineItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// The ID of an existing line item on the order.
	ID *string `form:"id" json:"id,omitempty"`
	// The ID of a [Price](https://docs.stripe.com/api/prices) to add to the Order.
	//
	// The `price` parameter is an alternative to using the `product` parameter. If each of your products are sold at a single price, you can set `Product.default_price` and then pass the `product` parameter when creating a line item. If your products are sold at several possible prices, use the `price` parameter to explicitly specify which one to use.
	Price *string `form:"price" json:"price,omitempty"`
	// Data used to generate a new Price object inline.
	//
	// The `price_data` parameter is an alternative to using the `product` or `price` parameters. If you create a Product upfront and configure a `Product.default_price`, pass the `product` parameter when creating a line item. If you prefer not to define Products upfront, or if you charge variable prices, pass the `price_data` parameter to describe the price for this line item.
	//
	// Each time you pass `price_data` we create a Price for the Product. This Price is hidden in both the Dashboard and API lists and cannot be reused.
	PriceData *OrderUpdateLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The ID of a [Product](https://docs.stripe.com/api/products) to add to the Order.
	//
	// The Product must have a `default_price` specified. Otherwise, specify the price by passing the `price` or `price_data` parameter.
	Product *string `form:"product" json:"product,omitempty"`
	// Defines a [Product](https://docs.stripe.com/api/products) inline and adds it to the Order.
	//
	// `product_data` is an alternative to the `product` parameter. If you created a Product upfront, use the `product` parameter to refer to the existing Product. But if you prefer not to create Products upfront, pass the `product_data` parameter to define a Product inline as part of configuring the Order.
	//
	// `product_data` automatically creates a Product, just as if you had manually created the Product. If a Product with the same ID already exists, then `product_data` re-uses it to avoid duplicates.
	ProductData *OrderUpdateLineItemProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// The quantity of the line item.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// The tax rates applied to this line item.
	TaxRates    []*string                             `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []OrderUpdateLineItemParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdateLineItemParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdateLineItemParams.
type OrderUpdateLineItemParamsUnsetField string

const (
	OrderUpdateLineItemParamsUnsetFieldDiscounts OrderUpdateLineItemParamsUnsetField = "discounts"
	OrderUpdateLineItemParamsUnsetFieldTaxRates  OrderUpdateLineItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdateLineItemParams) AddUnsetField(field OrderUpdateLineItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for Mandate creation
type OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams struct {
	// A URL for custom mandate text to render during confirmation step.
	// The URL will be rendered with additional GET parameters `payment_intent` and `payment_intent_client_secret` when confirming a Payment Intent,
	// or `setup_intent` and `setup_intent_client_secret` when confirming a Setup Intent.
	CustomMandateURL *string `form:"custom_mandate_url" json:"custom_mandate_url,omitempty"`
	// Description of the mandate interval. Only required if 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription *string `form:"interval_description" json:"interval_description,omitempty"`
	// Payment schedule for the mandate.
	PaymentSchedule *string `form:"payment_schedule" json:"payment_schedule,omitempty"`
	// Transaction type of the mandate.
	TransactionType *string                                                                                 `form:"transaction_type" json:"transaction_type,omitempty"`
	UnsetFields     []OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetFieldCustomMandateURL OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField = "custom_mandate_url"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `acss_debit`, this sub-hash contains details about the ACSS Debit payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate *string `form:"target_date" json:"target_date,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod *string                                                                   `form:"verification_method" json:"verification_method,omitempty"`
	UnsetFields        []OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetFieldSetupFutureUsage OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `afterpay_clearpay`, this sub-hash contains details about the AfterpayClearpay payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsAfterpayClearpayParams struct {
	// Controls when the funds are captured from the customer's account.
	//
	// If provided, this parameter overrides the behavior of the top-level [capture_method](https://docs.stripe.com/api/payment_intents/update#update_payment_intent-capture_method) for this payment method type when finalizing the payment with this payment method type.
	//
	// If `capture_method` is already set on the PaymentIntent, providing an empty value for this parameter unsets the stored value for this payment method type.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// An internal identifier or reference this payment corresponds to. The identifier is limited to 128 characters and may contain only letters, digits, underscores, backslashes and dashes.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// Indicates that you intend to make future payments with the payment method.
	//
	// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
	//
	// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// If paying by `alipay`, this sub-hash contains details about the Alipay payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                                `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetFieldSetupFutureUsage OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParams struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                                    `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetFieldSetupFutureUsage OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsCardParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// Indicates that you intend to make future payments with the payment method.
	//
	// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
	//
	// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// Configuration for the eu_bank_transfer funding type.
type OrderUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
type OrderUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams struct {
	// Configuration for the eu_bank_transfer funding type.
	EUBankTransfer *OrderUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
	//
	// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
	RequestedAddressTypes []*string `form:"requested_address_types" json:"requested_address_types,omitempty"`
	// The list of bank transfer types that this PaymentIntent is allowed to use for funding Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type *string `form:"type" json:"type"`
}

// If paying by `customer_balance`, this sub-hash contains details about the Customer Balance payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams struct {
	// Configuration for the bank transfer funding type, if the `funding_type` is set to `bank_transfer`.
	BankTransfer *OrderUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams `form:"bank_transfer" json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType *string `form:"funding_type" json:"funding_type,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// If paying by `ideal`, this sub-hash contains details about the iDEAL payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParams struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                               `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetFieldSetupFutureUsage OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// On-demand details if setting up or charging an on-demand payment.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaOnDemandParams struct {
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
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSubscriptionNextBillingParams struct {
	// The amount of the next charge for the subscription.
	Amount *int64 `form:"amount" json:"amount"`
	// The date of the next charge for the subscription in YYYY-MM-DD format.
	Date *string `form:"date" json:"date"`
}

// Subscription details if setting up or charging a subscription.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSubscriptionParams struct {
	// Unit of time between subscription charges.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals (specified in the `interval` attribute) between subscription charges. For example, `interval=month` and `interval_count=3` charges every 3 months.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
	// Name for subscription.
	Name *string `form:"name" json:"name,omitempty"`
	// Describes the upcoming charge for this subscription.
	NextBilling *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSubscriptionNextBillingParams `form:"next_billing" json:"next_billing,omitempty"`
	// A non-customer-facing reference to correlate subscription charges in the Klarna app. Use a value that persists across subscription charges.
	Reference *string `form:"reference" json:"reference"`
}

// Address of the arrival location.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary bus reservation details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Address of the event.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// List of insurances for this event.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// Supplementary event reservation details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailParams struct {
	// Indicates if the tickets are digitally checked when entering the venue.
	AccessControlledVenue *bool `form:"access_controlled_venue" json:"access_controlled_venue,omitempty"`
	// Address of the event.
	Address *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailAddressParams `form:"address" json:"address,omitempty"`
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// End timestamp of the event.
	EndsAt *int64 `form:"ends_at" json:"ends_at,omitempty"`
	// Company selling the ticket.
	EventCompanyName *string `form:"event_company_name" json:"event_company_name,omitempty"`
	// Name of the event.
	EventName *string `form:"event_name" json:"event_name,omitempty"`
	// Type of the event.
	EventType *string `form:"event_type" json:"event_type,omitempty"`
	// List of insurances for this event.
	Insurances []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// Start timestamp of the event.
	StartsAt *int64 `form:"starts_at" json:"starts_at,omitempty"`
	// Name of the venue where the event takes place.
	VenueName *string `form:"venue_name" json:"venue_name,omitempty"`
}

// Address of the arrival location.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary ferry reservation details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Supplementary insurance details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// The address of the selling or delivering merchant.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerMarketplaceSellerAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Supplementary marketplace seller details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerParams struct {
	// The references to line items for purchases with multiple associated sub-sellers.
	LineItemReferences []*string `form:"line_item_references" json:"line_item_references,omitempty"`
	// The address of the selling or delivering merchant.
	MarketplaceSellerAddress *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerMarketplaceSellerAddressParams `form:"marketplace_seller_address" json:"marketplace_seller_address,omitempty"`
	// The name of the marketplace seller.
	MarketplaceSellerName *string `form:"marketplace_seller_name" json:"marketplace_seller_name,omitempty"`
	// The unique identifier for the marketplace seller.
	MarketplaceSellerReference *string `form:"marketplace_seller_reference" json:"marketplace_seller_reference,omitempty"`
	// The number of transactions the sub-seller completed in the last 12 months.
	NumberOfTransactions *int64 `form:"number_of_transactions" json:"number_of_transactions,omitempty"`
	// The category of the product.
	ProductCategory *string `form:"product_category" json:"product_category,omitempty"`
	// The date when the seller's account with the marketplace was last logged in.
	SellerLastLoginAt *int64 `form:"seller_last_login_at" json:"seller_last_login_at,omitempty"`
	// The current rating of the marketplace seller. If the marketplace uses numeric ranking, map these to the enum values.
	SellerRating *string `form:"seller_rating" json:"seller_rating,omitempty"`
	// The date when the seller's account with the marketplace was created.
	SellerRegisteredAt *int64 `form:"seller_registered_at" json:"seller_registered_at,omitempty"`
	// The date when the seller's account with the marketplace was last updated.
	SellerUpdatedAt *int64 `form:"seller_updated_at" json:"seller_updated_at,omitempty"`
	// The references to shipping addresses for purchases with multiple associated sub-sellers.
	ShippingReferences []*string `form:"shipping_references" json:"shipping_references,omitempty"`
	// The accumulated amount of sales transactions made by the sub-merchant or sub-seller within the past 12 months in the payment currency. These transactions are in minor currency units.
	VolumeOfTransactions *int64 `form:"volume_of_transactions" json:"volume_of_transactions,omitempty"`
}

// Address of the arrival location.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary round trip reservation details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Address of the arrival location.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Arrival details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalParams struct {
	// Address of the arrival location.
	Address *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalAddressParams `form:"address" json:"address,omitempty"`
	// Identifier name or reference for the arrival location.
	ArrivalLocation *string `form:"arrival_location" json:"arrival_location,omitempty"`
}

// Address of the departure location.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureAddressParams struct {
	// The city or town.
	City *string `form:"city" json:"city,omitempty"`
	// The country in ISO 3166-1 alpha-2 format.
	Country *string `form:"country" json:"country,omitempty"`
	// The postal code formatted according to country.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// The state, county, province, or region formatted according to country.
	Region *string `form:"region" json:"region,omitempty"`
	// Line 1 of the street address.
	StreetAddress *string `form:"street_address" json:"street_address,omitempty"`
	// Line 2 of the street address.
	StreetAddress2 *string `form:"street_address2" json:"street_address2,omitempty"`
}

// Departure details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureParams struct {
	// Address of the departure location.
	Address *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureAddressParams `form:"address" json:"address,omitempty"`
	// Timestamp of departure.
	DepartsAt *int64 `form:"departs_at" json:"departs_at,omitempty"`
	// Identifier name or reference for the origin location.
	DepartureLocation *string `form:"departure_location" json:"departure_location,omitempty"`
}

// List of insurances for this reservation.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailInsuranceParams struct {
	// Insurance currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Name of the company providing the insurance.
	InsuranceCompanyName *string `form:"insurance_company_name" json:"insurance_company_name,omitempty"`
	// Type of insurance.
	InsuranceType *string `form:"insurance_type" json:"insurance_type,omitempty"`
	// Price of insurance in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
}

// List of passengers that this reservation applies to.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailPassengerParams struct {
	// The family name of the person.
	FamilyName *string `form:"family_name" json:"family_name,omitempty"`
	// The given name of the person.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
}

// Supplementary train reservation details.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailParams struct {
	// Name of associated or partner company for the service.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// Arrival details.
	Arrival *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailArrivalParams `form:"arrival" json:"arrival,omitempty"`
	// Name of transportation company.
	CarrierName *string `form:"carrier_name" json:"carrier_name,omitempty"`
	// Currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Departure details.
	Departure *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailDepartureParams `form:"departure" json:"departure,omitempty"`
	// List of insurances for this reservation.
	Insurances []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// List of passengers that this reservation applies to.
	Passengers []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailPassengerParams `form:"passengers" json:"passengers,omitempty"`
	// Price in cents.
	Price *int64 `form:"price" json:"price,omitempty"`
	// Ticket class.
	TicketClass *string `form:"ticket_class" json:"ticket_class,omitempty"`
}

// Voucher details, such as a gift card or discount code.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataVoucherParams struct {
	// Name of associated or partner company for this voucher.
	AffiliateName *string `form:"affiliate_name" json:"affiliate_name,omitempty"`
	// The voucher validity end time.
	EndsAt *int64 `form:"ends_at" json:"ends_at,omitempty"`
	// The voucher validity start time.
	StartsAt *int64 `form:"starts_at" json:"starts_at,omitempty"`
	// The issuer or provider of this voucher.
	VoucherCompany *string `form:"voucher_company" json:"voucher_company,omitempty"`
	// The name or reference to identify the voucher.
	VoucherName *string `form:"voucher_name" json:"voucher_name,omitempty"`
	// The type of this voucher.
	VoucherType *string `form:"voucher_type" json:"voucher_type,omitempty"`
}

// Supplementary Purchase Data for the corresponding Klarna payment
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams struct {
	// Supplementary bus reservation details.
	BusReservationDetails []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataBusReservationDetailParams `form:"bus_reservation_details" json:"bus_reservation_details,omitempty"`
	// Supplementary event reservation details.
	EventReservationDetails []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataEventReservationDetailParams `form:"event_reservation_details" json:"event_reservation_details,omitempty"`
	// Supplementary ferry reservation details.
	FerryReservationDetails []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataFerryReservationDetailParams `form:"ferry_reservation_details" json:"ferry_reservation_details,omitempty"`
	// Supplementary insurance details.
	Insurances []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataInsuranceParams `form:"insurances" json:"insurances,omitempty"`
	// Supplementary marketplace seller details.
	MarketplaceSellers []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataMarketplaceSellerParams `form:"marketplace_sellers" json:"marketplace_sellers,omitempty"`
	// Supplementary round trip reservation details.
	RoundTripReservationDetails []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataRoundTripReservationDetailParams `form:"round_trip_reservation_details" json:"round_trip_reservation_details,omitempty"`
	// Supplementary train reservation details.
	TrainReservationDetails []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataTrainReservationDetailParams `form:"train_reservation_details" json:"train_reservation_details,omitempty"`
	// Voucher details, such as a gift card or discount code.
	Vouchers    []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataVoucherParams   `form:"vouchers" json:"vouchers,omitempty"`
	UnsetFields []OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldBusReservationDetails       OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "bus_reservation_details"
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldEventReservationDetails     OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "event_reservation_details"
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldFerryReservationDetails     OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "ferry_reservation_details"
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldInsurances                  OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "insurances"
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldMarketplaceSellers          OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "marketplace_sellers"
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldRoundTripReservationDetails OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "round_trip_reservation_details"
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldTrainReservationDetails     OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "train_reservation_details"
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetFieldVouchers                    OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField = "vouchers"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `klarna`, this sub-hash contains details about the Klarna payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParams struct {
	// Controls when the funds are captured from the customer's account.
	//
	// If provided, this parameter overrides the behavior of the top-level [capture_method](https://docs.stripe.com/api/payment_intents/update#update_payment_intent-capture_method) for this payment method type when finalizing the payment with this payment method type.
	//
	// If `capture_method` is already set on the PaymentIntent, providing an empty value for this parameter unsets the stored value for this payment method type.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// On-demand details if setting up or charging an on-demand payment.
	OnDemand *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaOnDemandParams `form:"on_demand" json:"on_demand,omitempty"`
	// Preferred language of the Klarna authorization page that the customer is redirected to
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Subscription details if setting up or charging a subscription.
	Subscriptions []*OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSubscriptionParams `form:"subscriptions" json:"subscriptions,omitempty"`
	// Supplementary Purchase Data for the corresponding Klarna payment
	SupplementaryPurchaseData *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaSupplementaryPurchaseDataParams `form:"supplementary_purchase_data" json:"supplementary_purchase_data,omitempty"`
	UnsetFields               []OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField               `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetFieldCaptureMethod             OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField = "capture_method"
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetFieldSubscriptions             OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField = "subscriptions"
	OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetFieldSupplementaryPurchaseData OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField = "supplementary_purchase_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `link`, this sub-hash contains details about the Link payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParams struct {
	// Controls when the funds are captured from the customer's account.
	//
	// If provided, this parameter overrides the behavior of the top-level [capture_method](https://docs.stripe.com/api/payment_intents/update#update_payment_intent-capture_method) for this payment method type when finalizing the payment with this payment method type.
	//
	// If `capture_method` is already set on the PaymentIntent, providing an empty value for this parameter unsets the stored value for this payment method type.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// [Deprecated] This is a legacy parameter that no longer has any function.
	// Deprecated:
	PersistentToken *string `form:"persistent_token" json:"persistent_token,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                              `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetFieldCaptureMethod    OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField = "capture_method"
	OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetFieldSetupFutureUsage OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `oxxo`, this sub-hash contains details about the OXXO payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsOXXOParams struct {
	// The number of calendar days before an OXXO voucher expires. For example, if you create an OXXO voucher on Monday and you set expires_after_days to 2, the OXXO invoice will expire on Wednesday at 23:59 America/Mexico_City time.
	ExpiresAfterDays *int64 `form:"expires_after_days" json:"expires_after_days,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// If paying by `p24`, this sub-hash contains details about the P24 payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsP24Params struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Confirm that the payer has accepted the P24 terms and conditions.
	TOSShownAndAccepted *bool `form:"tos_shown_and_accepted" json:"tos_shown_and_accepted,omitempty"`
}

// The tax information for the line item.
type OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalLineItemTaxParams struct {
	// The tax for a single unit of the line item in minor units. Cannot be a negative number.
	Amount *int64 `form:"amount" json:"amount"`
	// The tax behavior for the line item.
	Behavior *string `form:"behavior" json:"behavior"`
}

// The line items purchased by the customer.
type OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalLineItemParams struct {
	// Type of the line item.
	Category *string `form:"category" json:"category,omitempty"`
	// Description of the line item.
	Description *string `form:"description" json:"description,omitempty"`
	// Descriptive name of the line item.
	Name *string `form:"name" json:"name"`
	// Quantity of the line item. Must be a positive number.
	Quantity *int64 `form:"quantity" json:"quantity"`
	// Client facing stock keeping unit, article number or similar.
	SKU *string `form:"sku" json:"sku,omitempty"`
	// The Stripe account ID of the connected account that sells the item.
	SoldBy *string `form:"sold_by" json:"sold_by,omitempty"`
	// The tax information for the line item.
	Tax *OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalLineItemTaxParams `form:"tax" json:"tax,omitempty"`
	// Price for a single unit of the line item in minor units. Cannot be a negative number.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount"`
}

// If paying by `paypal`, this sub-hash contains details about the PayPal payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParams struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod *string `form:"capture_method" json:"capture_method,omitempty"`
	// The line items purchased by the customer.
	LineItems []*OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// [Preferred locale](https://docs.stripe.com/payments/paypal/supported-locales) of the PayPal checkout page that the customer is redirected to.
	PreferredLocale *string `form:"preferred_locale" json:"preferred_locale,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	Reference *string `form:"reference" json:"reference,omitempty"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	ReferenceID *string `form:"reference_id" json:"reference_id,omitempty"`
	// The risk correlation ID for an on-session payment using a saved PayPal payment method.
	RiskCorrelationID *string `form:"risk_correlation_id" json:"risk_correlation_id,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers  []*string                                                              `form:"subsellers" json:"subsellers,omitempty"`
	UnsetFields []OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetFieldCaptureMethod    OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField = "capture_method"
	OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetFieldSetupFutureUsage OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Additional fields for Mandate creation
type OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix *string                                                                                 `form:"reference_prefix" json:"reference_prefix,omitempty"`
	UnsetFields     []OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetFieldReferencePrefix OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField = "reference_prefix"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Debit payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParams struct {
	// Additional fields for Mandate creation
	MandateOptions *OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitMandateOptionsParams `form:"mandate_options" json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate  *string                                                                   `form:"target_date" json:"target_date,omitempty"`
	UnsetFields []OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetFieldSetupFutureUsage OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `sofort`, this sub-hash contains details about the Sofort payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParams struct {
	// Language shown to the payer on redirect.
	PreferredLanguage *string `form:"preferred_language" json:"preferred_language,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string                                                                `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	UnsetFields      []OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetFieldPreferredLanguage OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField = "preferred_language"
	OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetFieldSetupFutureUsage  OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField = "setup_future_usage"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsWeChatPayParams struct {
	// The app ID registered with WeChat Pay. Only required when client is ios, android, or mini_program.
	AppID *string `form:"app_id" json:"app_id,omitempty"`
	// The unique buyer ID for the app ID registered with WeChat Pay. Only required when client is mini_program.
	BuyerID *string `form:"buyer_id" json:"buyer_id,omitempty"`
	// The client type that the end customer will pay from
	Client *string `form:"client" json:"client,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If you've already set `setup_future_usage` and you're performing a request using a publishable key, you can only update the value from `on_session` to `off_session`.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
}

// PaymentMethod-specific configuration to provide to the order's PaymentIntent.
type OrderUpdatePaymentSettingsPaymentMethodOptionsParams struct {
	// If paying by `acss_debit`, this sub-hash contains details about the ACSS Debit payment method options to pass to the order's PaymentIntent.
	ACSSDebit *OrderUpdatePaymentSettingsPaymentMethodOptionsACSSDebitParams `form:"acss_debit" json:"acss_debit,omitempty"`
	// If paying by `afterpay_clearpay`, this sub-hash contains details about the AfterpayClearpay payment method options to pass to the order's PaymentIntent.
	AfterpayClearpay *OrderUpdatePaymentSettingsPaymentMethodOptionsAfterpayClearpayParams `form:"afterpay_clearpay" json:"afterpay_clearpay,omitempty"`
	// If paying by `alipay`, this sub-hash contains details about the Alipay payment method options to pass to the order's PaymentIntent.
	Alipay *OrderUpdatePaymentSettingsPaymentMethodOptionsAlipayParams `form:"alipay" json:"alipay,omitempty"`
	// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the order's PaymentIntent.
	Bancontact *OrderUpdatePaymentSettingsPaymentMethodOptionsBancontactParams `form:"bancontact" json:"bancontact,omitempty"`
	// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the order's PaymentIntent.
	Card *OrderUpdatePaymentSettingsPaymentMethodOptionsCardParams `form:"card" json:"card,omitempty"`
	// If paying by `customer_balance`, this sub-hash contains details about the Customer Balance payment method options to pass to the order's PaymentIntent.
	CustomerBalance *OrderUpdatePaymentSettingsPaymentMethodOptionsCustomerBalanceParams `form:"customer_balance" json:"customer_balance,omitempty"`
	// If paying by `ideal`, this sub-hash contains details about the iDEAL payment method options to pass to the order's PaymentIntent.
	IDEAL *OrderUpdatePaymentSettingsPaymentMethodOptionsIDEALParams `form:"ideal" json:"ideal,omitempty"`
	// If paying by `klarna`, this sub-hash contains details about the Klarna payment method options to pass to the order's PaymentIntent.
	Klarna *OrderUpdatePaymentSettingsPaymentMethodOptionsKlarnaParams `form:"klarna" json:"klarna,omitempty"`
	// If paying by `link`, this sub-hash contains details about the Link payment method options to pass to the order's PaymentIntent.
	Link *OrderUpdatePaymentSettingsPaymentMethodOptionsLinkParams `form:"link" json:"link,omitempty"`
	// If paying by `oxxo`, this sub-hash contains details about the OXXO payment method options to pass to the order's PaymentIntent.
	OXXO *OrderUpdatePaymentSettingsPaymentMethodOptionsOXXOParams `form:"oxxo" json:"oxxo,omitempty"`
	// If paying by `p24`, this sub-hash contains details about the P24 payment method options to pass to the order's PaymentIntent.
	P24 *OrderUpdatePaymentSettingsPaymentMethodOptionsP24Params `form:"p24" json:"p24,omitempty"`
	// If paying by `paypal`, this sub-hash contains details about the PayPal payment method options to pass to the order's PaymentIntent.
	Paypal *OrderUpdatePaymentSettingsPaymentMethodOptionsPaypalParams `form:"paypal" json:"paypal,omitempty"`
	// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Debit payment method options to pass to the order's PaymentIntent.
	SEPADebit *OrderUpdatePaymentSettingsPaymentMethodOptionsSEPADebitParams `form:"sepa_debit" json:"sepa_debit,omitempty"`
	// If paying by `sofort`, this sub-hash contains details about the Sofort payment method options to pass to the order's PaymentIntent.
	Sofort *OrderUpdatePaymentSettingsPaymentMethodOptionsSofortParams `form:"sofort" json:"sofort,omitempty"`
	// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the order's PaymentIntent.
	WeChatPay   *OrderUpdatePaymentSettingsPaymentMethodOptionsWeChatPayParams   `form:"wechat_pay" json:"wechat_pay,omitempty"`
	UnsetFields []OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsPaymentMethodOptionsParams.
type OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField string

const (
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldACSSDebit        OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "acss_debit"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldAfterpayClearpay OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "afterpay_clearpay"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldAlipay           OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "alipay"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldBancontact       OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "bancontact"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCard             OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "card"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldCustomerBalance  OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "customer_balance"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldIDEAL            OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "ideal"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldKlarna           OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "klarna"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldLink             OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "link"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldOXXO             OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "oxxo"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldP24              OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "p24"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldPaypal           OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "paypal"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldSEPADebit        OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "sepa_debit"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldSofort           OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "sofort"
	OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetFieldWeChatPay        OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField = "wechat_pay"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsPaymentMethodOptionsParams) AddUnsetField(field OrderUpdatePaymentSettingsPaymentMethodOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Provides configuration for completing a transfer for the order after it is paid.
type OrderUpdatePaymentSettingsTransferDataParams struct {
	// The amount that will be transferred automatically when the order is paid. If no amount is set, the full amount is transferred. There cannot be any line items with recurring prices when using this field.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// ID of the Connected account receiving the transfer.
	Destination *string `form:"destination" json:"destination"`
}

// Settings describing how the order should configure generated PaymentIntents.
type OrderUpdatePaymentSettingsParams struct {
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account.
	ApplicationFeeAmount *int64 `form:"application_fee_amount" json:"application_fee_amount,omitempty"`
	// PaymentMethod-specific configuration to provide to the order's PaymentIntent.
	PaymentMethodOptions *OrderUpdatePaymentSettingsPaymentMethodOptionsParams `form:"payment_method_options" json:"payment_method_options,omitempty"`
	// The list of [payment method types](https://docs.stripe.com/payments/payment-methods/overview) to provide to the order's PaymentIntent. Do not include this attribute if you prefer to manage your payment methods from the [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods).
	PaymentMethodTypes []*string `form:"payment_method_types" json:"payment_method_types,omitempty"`
	// The URL to redirect the customer to after they authenticate their payment.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// For non-card charges, you can use this value as the complete description that appears on your customers' statements. Must contain at least one letter, maximum 22 characters.
	StatementDescriptor *string `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the prefix (shortened descriptor) or statement descriptor that's set on the account to form the complete statement descriptor. Maximum 22 characters for the concatenated descriptor.
	StatementDescriptorSuffix *string `form:"statement_descriptor_suffix" json:"statement_descriptor_suffix,omitempty"`
	// Provides configuration for completing a transfer for the order after it is paid.
	TransferData *OrderUpdatePaymentSettingsTransferDataParams `form:"transfer_data" json:"transfer_data,omitempty"`
	UnsetFields  []OrderUpdatePaymentSettingsParamsUnsetField  `form:"-" json:"-"`
}

// OrderUpdatePaymentSettingsParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdatePaymentSettingsParams.
type OrderUpdatePaymentSettingsParamsUnsetField string

const (
	OrderUpdatePaymentSettingsParamsUnsetFieldApplicationFeeAmount OrderUpdatePaymentSettingsParamsUnsetField = "application_fee_amount"
	OrderUpdatePaymentSettingsParamsUnsetFieldReturnURL            OrderUpdatePaymentSettingsParamsUnsetField = "return_url"
	OrderUpdatePaymentSettingsParamsUnsetFieldTransferData         OrderUpdatePaymentSettingsParamsUnsetField = "transfer_data"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdatePaymentSettingsParams) AddUnsetField(field OrderUpdatePaymentSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Payment information associated with the order, including payment settings.
type OrderUpdatePaymentParams struct {
	// Settings describing how the order should configure generated PaymentIntents.
	Settings *OrderUpdatePaymentSettingsParams `form:"settings" json:"settings"`
}

// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
type OrderUpdateShippingCostShippingRateDataDeliveryEstimateMaximumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The lower bound of the estimated range. If empty, represents no lower bound.
type OrderUpdateShippingCostShippingRateDataDeliveryEstimateMinimumParams struct {
	// A unit of time.
	Unit *string `form:"unit" json:"unit"`
	// Must be greater than 0.
	Value *int64 `form:"value" json:"value"`
}

// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
type OrderUpdateShippingCostShippingRateDataDeliveryEstimateParams struct {
	// The upper bound of the estimated range. If empty, represents no upper bound i.e., infinite.
	Maximum *OrderUpdateShippingCostShippingRateDataDeliveryEstimateMaximumParams `form:"maximum" json:"maximum,omitempty"`
	// The lower bound of the estimated range. If empty, represents no lower bound.
	Minimum *OrderUpdateShippingCostShippingRateDataDeliveryEstimateMinimumParams `form:"minimum" json:"minimum,omitempty"`
}

// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type OrderUpdateShippingCostShippingRateDataFixedAmountCurrencyOptionsParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Specifies whether the rate is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
}

// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
type OrderUpdateShippingCostShippingRateDataFixedAmountParams struct {
	// A non-negative integer in cents representing how much to charge.
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Shipping rates defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*OrderUpdateShippingCostShippingRateDataFixedAmountCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
}

// Parameters to create a new ad-hoc shipping rate for this order.
type OrderUpdateShippingCostShippingRateDataParams struct {
	// The estimated range for how long shipping will take, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DeliveryEstimate *OrderUpdateShippingCostShippingRateDataDeliveryEstimateParams `form:"delivery_estimate" json:"delivery_estimate,omitempty"`
	// The name of the shipping rate, meant to be displayable to the customer. This will appear on CheckoutSessions.
	DisplayName *string `form:"display_name" json:"display_name"`
	// Describes a fixed amount to charge for shipping. Must be present if type is `fixed_amount`.
	FixedAmount *OrderUpdateShippingCostShippingRateDataFixedAmountParams `form:"fixed_amount" json:"fixed_amount,omitempty"`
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
func (p *OrderUpdateShippingCostShippingRateDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings for the customer cost of shipping for this order.
type OrderUpdateShippingCostParams struct {
	// The ID of the shipping rate to use for this order.
	ShippingRate *string `form:"shipping_rate" json:"shipping_rate,omitempty"`
	// Parameters to create a new ad-hoc shipping rate for this order.
	ShippingRateData *OrderUpdateShippingCostShippingRateDataParams `form:"shipping_rate_data" json:"shipping_rate_data,omitempty"`
}

// Shipping details for the order.
type OrderUpdateShippingDetailsParams struct {
	// The shipping address for the order.
	Address *AddressParams `form:"address" json:"address"`
	// The name of the recipient of the order.
	Name *string `form:"name" json:"name"`
	// The phone number (including extension) for the recipient of the order.
	Phone       *string                                      `form:"phone" json:"phone,omitempty"`
	UnsetFields []OrderUpdateShippingDetailsParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdateShippingDetailsParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdateShippingDetailsParams.
type OrderUpdateShippingDetailsParamsUnsetField string

const (
	OrderUpdateShippingDetailsParamsUnsetFieldPhone OrderUpdateShippingDetailsParamsUnsetField = "phone"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdateShippingDetailsParams) AddUnsetField(field OrderUpdateShippingDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The purchaser's tax IDs to be used for this order.
type OrderUpdateTaxDetailsTaxIDParams struct {
	// Type of the tax ID, one of `ad_nrt`, `ae_trn`, `al_tin`, `am_tin`, `ao_tin`, `ar_cuit`, `au_abn`, `au_acn`, `au_arn`, `au_wpn`, `aw_tin`, `az_tin`, `ba_tin`, `bb_tin`, `bd_bin`, `bf_ifu`, `bg_uic`, `bh_vat`, `bj_ifu`, `bo_tin`, `br_cnpj`, `br_cpf`, `bs_tin`, `bw_vat`, `by_tin`, `ca_bn`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `ca_qst`, `cd_nif`, `ch_uid`, `ch_vat`, `ci_vat`, `cl_tin`, `cm_niu`, `cn_tin`, `co_nit`, `cr_tin`, `cv_nif`, `cz_dic`, `de_stn`, `do_rcn`, `ec_ruc`, `eg_tin`, `es_cif`, `et_tin`, `eu_oss_vat`, `eu_vat`, `fo_vat`, `fr_siren`, `fr_siret`, `fr_spi`, `gb_vat`, `ge_vat`, `gh_tin`, `gi_tin`, `gn_nif`, `hk_br`, `hr_oib`, `hu_tin`, `ic_nif`, `id_npwp`, `il_vat`, `in_gst`, `is_kt`, `is_vat`, `it_cf`, `jp_cn`, `jp_rn`, `jp_trn`, `ke_pin`, `kg_tin`, `kh_tin`, `kr_brn`, `kz_bin`, `la_tin`, `li_uid`, `li_vat`, `lk_vat`, `ma_vat`, `md_cf`, `md_vat`, `me_pib`, `mk_vat`, `mr_nif`, `mu_vat`, `mx_rfc`, `my_frp`, `my_itn`, `my_sst`, `mz_nuit`, `ng_tin`, `no_vat`, `no_voec`, `np_pan`, `nz_bn`, `nz_gst`, `om_vat`, `pe_ruc`, `ph_tin`, `pl_nip`, `pt_nif`, `py_ruc`, `ro_tin`, `rs_pib`, `ru_inn`, `ru_kpp`, `sa_vat`, `sg_gst`, `sg_uen`, `si_tin`, `sm_coe`, `sn_ninea`, `sr_fin`, `sv_nit`, `th_vat`, `tj_tin`, `tr_tin`, `tt_bir`, `tt_vat`, `tw_vat`, `tz_vat`, `ua_vat`, `ug_tin`, `us_ein`, `uy_ruc`, `uz_tin`, `uz_vat`, `ve_rif`, `vn_tin`, `za_vat`, `zm_tin`, or `zw_tin`
	Type *string `form:"type" json:"type"`
	// Value of the tax ID.
	Value *string `form:"value" json:"value"`
}

// Additional tax details about the purchaser to be used for this order.
type OrderUpdateTaxDetailsParams struct {
	// The purchaser's tax exemption status. One of `none`, `exempt`, or `reverse`.
	TaxExempt *string `form:"tax_exempt" json:"tax_exempt,omitempty"`
	// The purchaser's tax IDs to be used for this order.
	TaxIDs      []*OrderUpdateTaxDetailsTaxIDParams     `form:"tax_ids" json:"tax_ids,omitempty"`
	UnsetFields []OrderUpdateTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdateTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdateTaxDetailsParams.
type OrderUpdateTaxDetailsParamsUnsetField string

const (
	OrderUpdateTaxDetailsParamsUnsetFieldTaxExempt OrderUpdateTaxDetailsParamsUnsetField = "tax_exempt"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdateTaxDetailsParams) AddUnsetField(field OrderUpdateTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Updates the specific order by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
type OrderUpdateParams struct {
	Params `form:"*"`
	// Settings for automatic tax calculation for this order.
	AutomaticTax *OrderUpdateAutomaticTaxParams `form:"automatic_tax" json:"automatic_tax,omitempty"`
	// Billing details for the customer. If a customer is provided, this will be automatically populated with values from that customer if override values are not provided.
	BillingDetails *OrderUpdateBillingDetailsParams `form:"billing_details" json:"billing_details,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The customer associated with this order.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description *string `form:"description" json:"description,omitempty"`
	// The coupons, promotion codes, and/or discounts to apply to the order. Pass the empty string `""` to unset this field.
	Discounts []*OrderUpdateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The IP address of the purchaser for this order.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// A list of line items the customer is ordering. Each line item includes information about the product, the quantity, and the resulting cost.
	LineItems []*OrderUpdateLineItemParams `form:"line_items" json:"line_items,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Payment information associated with the order, including payment settings.
	Payment *OrderUpdatePaymentParams `form:"payment" json:"payment,omitempty"`
	// Settings for the customer cost of shipping for this order.
	ShippingCost *OrderUpdateShippingCostParams `form:"shipping_cost" json:"shipping_cost,omitempty"`
	// Shipping details for the order.
	ShippingDetails *OrderUpdateShippingDetailsParams `form:"shipping_details" json:"shipping_details,omitempty"`
	// Additional tax details about the purchaser to be used for this order.
	TaxDetails  *OrderUpdateTaxDetailsParams  `form:"tax_details" json:"tax_details,omitempty"`
	UnsetFields []OrderUpdateParamsUnsetField `form:"-" json:"-"`
}

// OrderUpdateParamsUnsetField is the list of fields that can be cleared/unset on OrderUpdateParams.
type OrderUpdateParamsUnsetField string

const (
	OrderUpdateParamsUnsetFieldBillingDetails  OrderUpdateParamsUnsetField = "billing_details"
	OrderUpdateParamsUnsetFieldDescription     OrderUpdateParamsUnsetField = "description"
	OrderUpdateParamsUnsetFieldDiscounts       OrderUpdateParamsUnsetField = "discounts"
	OrderUpdateParamsUnsetFieldMetadata        OrderUpdateParamsUnsetField = "metadata"
	OrderUpdateParamsUnsetFieldShippingCost    OrderUpdateParamsUnsetField = "shipping_cost"
	OrderUpdateParamsUnsetFieldShippingDetails OrderUpdateParamsUnsetField = "shipping_details"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *OrderUpdateParams) AddUnsetField(field OrderUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *OrderUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *OrderUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type OrderAutomaticTax struct {
	// Whether Stripe automatically computes tax on this Order.
	Enabled bool `json:"enabled"`
	// The status of the most recent automated tax calculation for this Order.
	Status OrderAutomaticTaxStatus `json:"status"`
}

// Customer billing details associated with the order.
type OrderBillingDetails struct {
	// Billing address for the order.
	Address *Address `json:"address"`
	// Email address for the order.
	Email string `json:"email"`
	// Full name for the order.
	Name string `json:"name"`
	// Billing phone number for the order (including extension).
	Phone string `json:"phone"`
}

// Indicates whether order has been opted into using [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods) to manage payment method types.
type OrderPaymentSettingsAutomaticPaymentMethods struct {
	// Whether this Order has been opted into managing payment method types via the [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods).
	Enabled bool `json:"enabled"`
}
type OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptions struct {
	// A URL for custom mandate text
	CustomMandateURL string `json:"custom_mandate_url,omitempty"`
	// Description of the interval. Only required if the 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription string `json:"interval_description"`
	// Payment schedule for the mandate.
	PaymentSchedule OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsPaymentSchedule `json:"payment_schedule"`
	// Transaction type of the mandate.
	TransactionType OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType `json:"transaction_type"`
}
type OrderPaymentSettingsPaymentMethodOptionsACSSDebit struct {
	MandateOptions *OrderPaymentSettingsPaymentMethodOptionsACSSDebitMandateOptions `json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsACSSDebitSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate string `json:"target_date,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod OrderPaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod `json:"verification_method,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpay struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpayCaptureMethod `json:"capture_method,omitempty"`
	// Order identifier shown to the user in Afterpay's online portal. We recommend using a value that helps you answer any questions a customer might have about the payment. The identifier is limited to 128 characters and may contain only letters, digits, underscores, backslashes and dashes.
	Reference string `json:"reference"`
	// Indicates that you intend to make future payments with the payment method.
	//
	// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
	//
	// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsAlipay struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsAlipaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsBancontact struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage OrderPaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage `json:"preferred_language"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsBancontactSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsCard struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod OrderPaymentSettingsPaymentMethodOptionsCardCaptureMethod `json:"capture_method"`
	// Indicates that you intend to make future payments with the payment method.
	//
	// Providing this parameter will [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the order's Customer, if present, after the order's PaymentIntent is confirmed and any required actions from the user are complete. If no Customer was provided, the payment method can still be [attached](https://docs.stripe.com/api/payment_methods/attach) to a Customer after the transaction completes.
	//
	// When processing card payments, Stripe also uses `setup_future_usage` to dynamically optimize your payment flow and comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	//
	// If `setup_future_usage` is already set and you are performing a request using a publishable key, you may only update the value from `on_session` to `off_session`.
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsCardSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry `json:"country"`
}
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer struct {
	EUBankTransfer *OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer `json:"eu_bank_transfer,omitempty"`
	// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
	//
	// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
	RequestedAddressTypes []OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressType `json:"requested_address_types,omitempty"`
	// The bank transfer type that this PaymentIntent is allowed to use for funding Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType `json:"type"`
}
type OrderPaymentSettingsPaymentMethodOptionsCustomerBalance struct {
	BankTransfer *OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer `json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType `json:"funding_type"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsIDEAL struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsIDEALSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsKlarna struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod OrderPaymentSettingsPaymentMethodOptionsKlarnaCaptureMethod `json:"capture_method,omitempty"`
	// Preferred locale of the Klarna checkout page that the customer is redirected to.
	PreferredLocale string `json:"preferred_locale"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsKlarnaSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsLink struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod OrderPaymentSettingsPaymentMethodOptionsLinkCaptureMethod `json:"capture_method,omitempty"`
	// [Deprecated] This is a legacy parameter that no longer has any function.
	// Deprecated:
	PersistentToken string `json:"persistent_token"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsLinkSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsOXXO struct {
	// The number of calendar days before an OXXO invoice expires. For example, if you create an OXXO invoice on Monday and you set expires_after_days to 2, the OXXO invoice will expire on Wednesday at 23:59 America/Mexico_City time.
	ExpiresAfterDays int64 `json:"expires_after_days"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsOXXOSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsP24 struct {
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsP24SetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTax struct {
	// The tax for a single unit of the line item in minor units. Cannot be a negative number.
	Amount int64 `json:"amount"`
	// The tax behavior for the line item.
	Behavior OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTaxBehavior `json:"behavior"`
}

// The line items purchased by the customer.
type OrderPaymentSettingsPaymentMethodOptionsPaypalLineItem struct {
	// Type of the line item.
	Category OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemCategory `json:"category,omitempty"`
	// Description of the line item.
	Description string `json:"description,omitempty"`
	// Descriptive name of the line item.
	Name string `json:"name"`
	// Quantity of the line item. Cannot be a negative number.
	Quantity int64 `json:"quantity"`
	// Client facing stock keeping unit, article number or similar.
	SKU string `json:"sku,omitempty"`
	// The Stripe account ID of the connected account that sells the item. This is only needed when using [Separate Charges and Transfers](https://docs.stripe.com/connect/separate-charges-and-transfers).
	SoldBy string                                                     `json:"sold_by,omitempty"`
	Tax    *OrderPaymentSettingsPaymentMethodOptionsPaypalLineItemTax `json:"tax,omitempty"`
	// Price for a single unit of the line item in minor units. Cannot be a negative number.
	UnitAmount int64 `json:"unit_amount"`
}
type OrderPaymentSettingsPaymentMethodOptionsPaypal struct {
	// Controls when the funds will be captured from the customer's account.
	CaptureMethod OrderPaymentSettingsPaymentMethodOptionsPaypalCaptureMethod `json:"capture_method,omitempty"`
	// The line items purchased by the customer.
	LineItems []*OrderPaymentSettingsPaymentMethodOptionsPaypalLineItem `json:"line_items,omitempty"`
	// Preferred locale of the PayPal checkout page that the customer is redirected to.
	PreferredLocale string `json:"preferred_locale"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	Reference string `json:"reference"`
	// A reference of the PayPal transaction visible to customer which is mapped to PayPal's invoice ID. This must be a globally unique ID if you have configured in your PayPal settings to block multiple payments per invoice ID.
	ReferenceID string `json:"reference_id,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsPaypalSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// The Stripe connected account IDs of the sellers on the platform for this transaction (optional). Only allowed when [separate charges and transfers](https://stripe.com/docs/connect/separate-charges-and-transfers) are used.
	Subsellers []string `json:"subsellers,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptions struct {
	// Prefix used to generate the Mandate reference. Must be at most 12 characters long. Must consist of only uppercase letters, numbers, spaces, or the following special characters: '/', '_', '-', '&', '.'. Cannot begin with 'STRIPE'.
	ReferencePrefix string `json:"reference_prefix,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsSEPADebit struct {
	MandateOptions *OrderPaymentSettingsPaymentMethodOptionsSEPADebitMandateOptions `json:"mandate_options,omitempty"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsSEPADebitSetupFutureUsage `json:"setup_future_usage,omitempty"`
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate string `json:"target_date,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsSofort struct {
	// Preferred language of the SOFORT authorization page that the customer is redirected to.
	PreferredLanguage OrderPaymentSettingsPaymentMethodOptionsSofortPreferredLanguage `json:"preferred_language"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsSofortSetupFutureUsage `json:"setup_future_usage,omitempty"`
}
type OrderPaymentSettingsPaymentMethodOptionsWeChatPay struct {
	// The app ID registered with WeChat Pay. Only required when client is ios, android, or mini_program.
	AppID string `json:"app_id"`
	// The unique buyer ID for the app ID registered with WeChat Pay. Only required when client is mini_program.
	BuyerID string `json:"buyer_id,omitempty"`
	// The client type that the end customer will pay from
	Client OrderPaymentSettingsPaymentMethodOptionsWeChatPayClient `json:"client"`
	// Indicates that you intend to make future payments with this PaymentIntent's payment method.
	//
	// If you provide a Customer with the PaymentIntent, you can use this parameter to [attach the payment method](https://docs.stripe.com/payments/save-during-payment) to the Customer after the PaymentIntent is confirmed and the customer completes any required actions. If you don't provide a Customer, you can still [attach](https://docs.stripe.com/api/payment_methods/attach) the payment method to a Customer after the transaction completes.
	//
	// If the payment method is `card_present` and isn't a digital wallet, Stripe creates and attaches a [generated_card](https://docs.stripe.com/api/charges/object#charge_object-payment_method_details-card_present-generated_card) payment method representing the card to the Customer instead.
	//
	// When processing card payments, Stripe uses `setup_future_usage` to help you comply with regional legislation and network rules, such as [SCA](https://docs.stripe.com/strong-customer-authentication).
	SetupFutureUsage OrderPaymentSettingsPaymentMethodOptionsWeChatPaySetupFutureUsage `json:"setup_future_usage,omitempty"`
}

// PaymentMethod-specific configuration to provide to the order's PaymentIntent.
type OrderPaymentSettingsPaymentMethodOptions struct {
	ACSSDebit        *OrderPaymentSettingsPaymentMethodOptionsACSSDebit        `json:"acss_debit,omitempty"`
	AfterpayClearpay *OrderPaymentSettingsPaymentMethodOptionsAfterpayClearpay `json:"afterpay_clearpay,omitempty"`
	Alipay           *OrderPaymentSettingsPaymentMethodOptionsAlipay           `json:"alipay,omitempty"`
	Bancontact       *OrderPaymentSettingsPaymentMethodOptionsBancontact       `json:"bancontact,omitempty"`
	Card             *OrderPaymentSettingsPaymentMethodOptionsCard             `json:"card,omitempty"`
	CustomerBalance  *OrderPaymentSettingsPaymentMethodOptionsCustomerBalance  `json:"customer_balance,omitempty"`
	IDEAL            *OrderPaymentSettingsPaymentMethodOptionsIDEAL            `json:"ideal,omitempty"`
	Klarna           *OrderPaymentSettingsPaymentMethodOptionsKlarna           `json:"klarna,omitempty"`
	Link             *OrderPaymentSettingsPaymentMethodOptionsLink             `json:"link,omitempty"`
	OXXO             *OrderPaymentSettingsPaymentMethodOptionsOXXO             `json:"oxxo,omitempty"`
	P24              *OrderPaymentSettingsPaymentMethodOptionsP24              `json:"p24,omitempty"`
	Paypal           *OrderPaymentSettingsPaymentMethodOptionsPaypal           `json:"paypal,omitempty"`
	SEPADebit        *OrderPaymentSettingsPaymentMethodOptionsSEPADebit        `json:"sepa_debit,omitempty"`
	Sofort           *OrderPaymentSettingsPaymentMethodOptionsSofort           `json:"sofort,omitempty"`
	WeChatPay        *OrderPaymentSettingsPaymentMethodOptionsWeChatPay        `json:"wechat_pay,omitempty"`
}

// Provides configuration for completing a transfer for the order after it is paid.
type OrderPaymentSettingsTransferData struct {
	// The amount that will be transferred automatically when the order is paid. If no amount is set, the full amount is transferred. There cannot be any line items with recurring prices when using this field.
	Amount int64 `json:"amount"`
	// ID of the Connected account receiving the transfer.
	Destination *Account `json:"destination"`
}

// Settings describing how the order should configure generated PaymentIntents.
type OrderPaymentSettings struct {
	// The amount of the application fee (if any) that will be requested to be applied to the payment and transferred to the application owner's Stripe account.
	ApplicationFeeAmount int64 `json:"application_fee_amount"`
	// Indicates whether order has been opted into using [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods) to manage payment method types.
	AutomaticPaymentMethods *OrderPaymentSettingsAutomaticPaymentMethods `json:"automatic_payment_methods"`
	// PaymentMethod-specific configuration to provide to the order's PaymentIntent.
	PaymentMethodOptions *OrderPaymentSettingsPaymentMethodOptions `json:"payment_method_options"`
	// The list of [payment method types](https://docs.stripe.com/payments/payment-methods/overview) to provide to the order's PaymentIntent. Do not include this attribute if you prefer to manage your payment methods from the [Stripe Dashboard](https://dashboard.stripe.com/settings/payment_methods).
	PaymentMethodTypes []OrderPaymentSettingsPaymentMethodType `json:"payment_method_types"`
	// The URL to redirect the customer to after they authenticate their payment.
	ReturnURL string `json:"return_url"`
	// For non-card charges, you can use this value as the complete description that appears on your customers' statements. Must contain at least one letter, maximum 22 characters.
	StatementDescriptor string `json:"statement_descriptor"`
	// Provides information about a card payment that customers see on their statements. Concatenated with the prefix (shortened descriptor) or statement descriptor that's set on the account to form the complete statement descriptor. Maximum 22 characters for the concatenated descriptor.
	StatementDescriptorSuffix string `json:"statement_descriptor_suffix"`
	// Provides configuration for completing a transfer for the order after it is paid.
	TransferData *OrderPaymentSettingsTransferData `json:"transfer_data"`
}
type OrderPayment struct {
	// ID of the payment intent associated with this order. Null when the order is `open`.
	PaymentIntent *PaymentIntent `json:"payment_intent"`
	// Settings describing how the order should configure generated PaymentIntents.
	Settings *OrderPaymentSettings `json:"settings"`
	// The status of the underlying payment associated with this order, if any. Null when the order is `open`.
	Status OrderPaymentStatus `json:"status"`
}

// The taxes applied to the shipping rate.
type OrderShippingCostTax struct {
	// Amount of tax applied for this rate.
	Amount int64 `json:"amount"`
	// Tax rates can be applied to [invoices](https://docs.stripe.com/invoicing/taxes/tax-rates), [subscriptions](https://docs.stripe.com/billing/taxes/tax-rates) and [Checkout Sessions](https://docs.stripe.com/payments/checkout/use-manual-tax-rates) to collect tax.
	//
	// Related guide: [Tax rates](https://docs.stripe.com/billing/taxes/tax-rates)
	Rate *TaxRate `json:"rate"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason OrderShippingCostTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
}

// The details of the customer cost of shipping, including the customer chosen ShippingRate.
type OrderShippingCost struct {
	// Total shipping cost before any discounts or taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total tax amount applied due to shipping costs. If no tax was applied, defaults to 0.
	AmountTax int64 `json:"amount_tax"`
	// Total shipping cost after discounts and taxes are applied.
	AmountTotal int64 `json:"amount_total"`
	// The ID of the ShippingRate for this order.
	ShippingRate *ShippingRate `json:"shipping_rate"`
	// The taxes applied to the shipping rate.
	Taxes []*OrderShippingCostTax `json:"taxes,omitempty"`
}

// Customer shipping information associated with the order.
type OrderShippingDetails struct {
	// Recipient shipping address. Required if the order includes products that are shippable.
	Address *Address `json:"address"`
	// Recipient name.
	Name string `json:"name"`
	// Recipient phone (including extension).
	Phone string `json:"phone"`
}

// The purchaser's tax IDs to be used in calculation of tax for this Order.
type OrderTaxDetailsTaxID struct {
	// The type of the tax ID, one of `ad_nrt`, `ar_cuit`, `eu_vat`, `bo_tin`, `br_cnpj`, `br_cpf`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `eu_oss_vat`, `hr_oib`, `pe_ruc`, `ro_tin`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, `vn_tin`, `gb_vat`, `nz_gst`, `au_abn`, `au_arn`, `in_gst`, `no_vat`, `no_voec`, `za_vat`, `ch_vat`, `mx_rfc`, `sg_uen`, `ru_inn`, `ru_kpp`, `ca_bn`, `hk_br`, `es_cif`, `pl_nip`, `it_cf`, `fo_vat`, `gi_tin`, `py_ruc`, `tw_vat`, `th_vat`, `jp_cn`, `jp_rn`, `jp_trn`, `li_uid`, `li_vat`, `lk_vat`, `my_itn`, `us_ein`, `kr_brn`, `ca_qst`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `my_sst`, `sg_gst`, `ae_trn`, `cl_tin`, `sa_vat`, `id_npwp`, `my_frp`, `il_vat`, `ge_vat`, `ua_vat`, `is_vat`, `bg_uic`, `hu_tin`, `si_tin`, `ke_pin`, `tr_tin`, `eg_tin`, `ph_tin`, `al_tin`, `bh_vat`, `kz_bin`, `ng_tin`, `om_vat`, `de_stn`, `ch_uid`, `tz_vat`, `uz_vat`, `uz_tin`, `md_vat`, `ma_vat`, `by_tin`, `ao_tin`, `bs_tin`, `bb_tin`, `cd_nif`, `mr_nif`, `me_pib`, `zw_tin`, `ba_tin`, `gn_nif`, `mk_vat`, `sr_fin`, `sn_ninea`, `am_tin`, `np_pan`, `tj_tin`, `ug_tin`, `zm_tin`, `kh_tin`, `aw_tin`, `az_tin`, `bd_bin`, `au_acn`, `nz_bn`, `pt_nif`, `cz_dic`, `fr_siret`, `fr_siren`, `fr_spi`, `sm_coe`, `tt_vat`, `tt_bir`, `mu_vat`, `mz_nuit`, `au_wpn`, `md_cf`, `is_kt`, `bj_ifu`, `et_tin`, `kg_tin`, `la_tin`, `cm_niu`, `cv_nif`, `bf_ifu`, `ic_nif`, `gh_tin`, `bw_vat`, `ci_vat`, or `unknown`
	Type OrderTaxDetailsTaxIDType `json:"type"`
	// The value of the tax ID.
	Value string `json:"value"`
}
type OrderTaxDetails struct {
	// Describes the purchaser's tax exemption status. One of `none`, `exempt`, or `reverse`.
	TaxExempt OrderTaxDetailsTaxExempt `json:"tax_exempt"`
	// The purchaser's tax IDs to be used in calculation of tax for this Order.
	TaxIDs []*OrderTaxDetailsTaxID `json:"tax_ids"`
}

// The aggregated discounts.
type OrderTotalDetailsBreakdownDiscount struct {
	// The amount discounted.
	Amount int64 `json:"amount"`
	// A discount represents the actual application of a [coupon](https://docs.stripe.com/api#coupons) or [promotion code](https://docs.stripe.com/api#promotion_codes).
	// It contains information about when the discount began, when it will end, and what it is applied to.
	//
	// Related guide: [Applying discounts to subscriptions](https://docs.stripe.com/billing/subscriptions/discounts)
	Discount *Discount `json:"discount"`
}

// The aggregated tax amounts by rate.
type OrderTotalDetailsBreakdownTax struct {
	// Amount of tax applied for this rate.
	Amount int64 `json:"amount"`
	// Tax rates can be applied to [invoices](https://docs.stripe.com/invoicing/taxes/tax-rates), [subscriptions](https://docs.stripe.com/billing/taxes/tax-rates) and [Checkout Sessions](https://docs.stripe.com/payments/checkout/use-manual-tax-rates) to collect tax.
	//
	// Related guide: [Tax rates](https://docs.stripe.com/billing/taxes/tax-rates)
	Rate *TaxRate `json:"rate"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason OrderTotalDetailsBreakdownTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
}
type OrderTotalDetailsBreakdown struct {
	// The aggregated discounts.
	Discounts []*OrderTotalDetailsBreakdownDiscount `json:"discounts"`
	// The aggregated tax amounts by rate.
	Taxes []*OrderTotalDetailsBreakdownTax `json:"taxes"`
}
type OrderTotalDetails struct {
	// This is the sum of all the discounts.
	AmountDiscount int64 `json:"amount_discount"`
	// This is the sum of all the shipping amounts.
	AmountShipping int64 `json:"amount_shipping"`
	// This is the sum of all the tax amounts.
	AmountTax int64                       `json:"amount_tax"`
	Breakdown *OrderTotalDetailsBreakdown `json:"breakdown,omitempty"`
}

// An Order describes a purchase being made by a customer, including the
// products & quantities being purchased, the order status, the payment information,
// and the billing/shipping details.
//
// Related guide: [Orders overview](https://stripe.com/docs/orders)
type Order struct {
	APIResource
	// Order cost before any discounts or taxes are applied. A positive integer representing the subtotal of the order in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal) (e.g., 100 cents to charge $1.00 or 100 to charge ¥100, a zero-decimal currency).
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total order cost after discounts and taxes are applied. A positive integer representing the cost of the order in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal) (e.g., 100 cents to charge $1.00 or 100 to charge ¥100, a zero-decimal currency). To submit an order, the total must be either 0 or at least $0.50 USD or [equivalent in charge currency](https://docs.stripe.com/currencies#minimum-and-maximum-charge-amounts).
	AmountTotal int64 `json:"amount_total"`
	// ID of the Connect application that created the Order, if any.
	Application  *Application       `json:"application"`
	AutomaticTax *OrderAutomaticTax `json:"automatic_tax,omitempty"`
	// Customer billing details associated with the order.
	BillingDetails *OrderBillingDetails `json:"billing_details"`
	// The client secret of this Order. Used for client-side retrieval using a publishable key.
	//
	// The client secret can be used to complete a payment for an Order from your frontend. It should not be stored, logged, embedded in URLs, or exposed to anyone other than the customer. Make sure that you have TLS enabled on any page that includes the client secret.
	//
	// Refer to our docs for [creating and processing an order](https://docs.stripe.com/orders-beta/create-and-process) to learn about how client_secret should be handled.
	ClientSecret string `json:"client_secret"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// The customer which this orders belongs to.
	Customer *Customer `json:"customer"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// The discounts applied to the order. Use `expand[]=discounts` to expand each discount.
	Discounts []*Discount `json:"discounts"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// A recent IP address of the purchaser used for tax reporting and tax location inference.
	IPAddress string `json:"ip_address"`
	// A list of line items the customer is ordering. Each line item includes information about the product, the quantity, and the resulting cost. There is a maximum of 100 line items.
	LineItems *LineItemList `json:"line_items,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// String representing the object's type. Objects of the same type share the same value.
	Object  string        `json:"object"`
	Payment *OrderPayment `json:"payment"`
	// The details of the customer cost of shipping, including the customer chosen ShippingRate.
	ShippingCost *OrderShippingCost `json:"shipping_cost"`
	// Customer shipping information associated with the order.
	ShippingDetails *OrderShippingDetails `json:"shipping_details"`
	// The overall status of the order.
	Status       OrderStatus        `json:"status"`
	TaxDetails   *OrderTaxDetails   `json:"tax_details,omitempty"`
	TotalDetails *OrderTotalDetails `json:"total_details"`
}

// OrderList is a list of Orders as retrieved from a list endpoint.
type OrderList struct {
	APIResource
	ListMeta
	Data []*Order `json:"data"`
}
