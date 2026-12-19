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

// Returns a list of Accounts.
type V2CoreAccountListParams struct {
	Params `form:"*"`
	// Filter only accounts that have all of the configurations specified. If omitted, returns all accounts regardless of which configurations they have.
	AppliedConfigurations []*string `form:"applied_configurations" json:"applied_configurations,omitempty"`
	// Filter by whether the account is closed. If omitted, returns only Accounts that are not closed.
	Closed *bool `form:"closed" json:"closed,omitempty"`
	// The maximum number of items per page, from `1` to `20` inclusive. Defaults to `20`.
	Limit *int64 `form:"limit" json:"limit,omitempty"`
}

// Automatic indirect tax settings to be used when automatic tax calculation is enabled on the customer's invoices, subscriptions, checkout sessions, or payment links. Surfaces if automatic tax calculation is possible given the current customer location information.
type V2CoreAccountConfigurationCustomerAutomaticIndirectTaxParams struct {
	// Describes the customer's tax exemption status, which is `none`, `exempt`, or `reverse`. When set to reverse, invoice and receipt PDFs include the following text: "Reverse charge".
	Exempt *string `form:"exempt" json:"exempt,omitempty"`
	// A recent IP address of the customer used for tax reporting and tax location inference.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// The data source used to identify the customer's tax location - defaults to `identity_address`. Will only be used for automatic tax calculation on the customer's Invoices and Subscriptions. This behavior is now deprecated for new users.
	LocationSource *string `form:"location_source" json:"location_source,omitempty"`
	// A per-request flag that indicates when Stripe should validate the customer tax location - defaults to `auto`.
	ValidateLocation *string `form:"validate_location" json:"validate_location,omitempty"`
}

// The list of up to 4 default custom fields to be displayed on invoices for this customer.
type V2CoreAccountConfigurationCustomerBillingInvoiceCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters. When updating, pass an empty string to remove previously-defined values.
	Value *string `form:"value" json:"value"`
}

// Default invoice PDF rendering options.
type V2CoreAccountConfigurationCustomerBillingInvoiceRenderingParams struct {
	// Indicates whether displayed line item prices and amounts on invoice PDFs include inclusive tax amounts. Must be either `include_inclusive_tax` or `exclude_tax`.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// ID of the invoice rendering template to use for future invoices.
	Template *string `form:"template" json:"template,omitempty"`
}

// Default invoice settings for the customer account.
type V2CoreAccountConfigurationCustomerBillingInvoiceParams struct {
	// The list of up to 4 default custom fields to be displayed on invoices for this customer.
	CustomFields []*V2CoreAccountConfigurationCustomerBillingInvoiceCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// Default invoice footer.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Sequence number to use on the customer account's next invoice. Defaults to 1.
	NextSequence *int64 `form:"next_sequence" json:"next_sequence,omitempty"`
	// Prefix used to generate unique invoice numbers. Must be 3-12 uppercase letters or numbers.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
	// Default invoice PDF rendering options.
	Rendering *V2CoreAccountConfigurationCustomerBillingInvoiceRenderingParams `form:"rendering" json:"rendering,omitempty"`
}

// Billing settings - default settings used for this customer in Billing flows such as Invoices and Subscriptions.
type V2CoreAccountConfigurationCustomerBillingParams struct {
	// The ID of a `PaymentMethod` attached to this Account's `customer` configuration, used as the default payment method for invoices and subscriptions.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// Default invoice settings for the customer account.
	Invoice *V2CoreAccountConfigurationCustomerBillingInvoiceParams `form:"invoice" json:"invoice,omitempty"`
}

// Generates requirements for enabling automatic indirect tax calculation on this customer's invoices or subscriptions. Recommended to request this capability if planning to enable automatic tax calculation on this customer's invoices or subscriptions.
type V2CoreAccountConfigurationCustomerCapabilitiesAutomaticIndirectTaxParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities that have been requested on the Customer Configuration.
type V2CoreAccountConfigurationCustomerCapabilitiesParams struct {
	// Generates requirements for enabling automatic indirect tax calculation on this customer's invoices or subscriptions. Recommended to request this capability if planning to enable automatic tax calculation on this customer's invoices or subscriptions.
	AutomaticIndirectTax *V2CoreAccountConfigurationCustomerCapabilitiesAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
}

// The customer's shipping information. Appears on invoices emailed to this customer.
type V2CoreAccountConfigurationCustomerShippingParams struct {
	// Customer shipping address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Customer name.
	Name *string `form:"name" json:"name,omitempty"`
	// Customer phone (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// The Customer Configuration allows the Account to be used in inbound payment flows (i.e. customer-facing payment and billing flows).
type V2CoreAccountConfigurationCustomerParams struct {
	// Represents the state of the configuration, and can be updated to deactivate or re-apply a configuration.
	Applied *bool `form:"applied" json:"applied,omitempty"`
	// Automatic indirect tax settings to be used when automatic tax calculation is enabled on the customer's invoices, subscriptions, checkout sessions, or payment links. Surfaces if automatic tax calculation is possible given the current customer location information.
	AutomaticIndirectTax *V2CoreAccountConfigurationCustomerAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
	// Billing settings - default settings used for this customer in Billing flows such as Invoices and Subscriptions.
	Billing *V2CoreAccountConfigurationCustomerBillingParams `form:"billing" json:"billing,omitempty"`
	// Capabilities that have been requested on the Customer Configuration.
	Capabilities *V2CoreAccountConfigurationCustomerCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
	// The customer's shipping information. Appears on invoices emailed to this customer.
	Shipping *V2CoreAccountConfigurationCustomerShippingParams `form:"shipping" json:"shipping,omitempty"`
	// ID of the test clock to attach to the customer. Can only be set on testmode Accounts, and when the Customer Configuration is first set on an Account.
	TestClock *string `form:"test_clock" json:"test_clock,omitempty"`
}

// Settings used for Bacs debit payments.
type V2CoreAccountConfigurationMerchantBACSDebitPaymentsParams struct {
	// Display name for Bacs Direct Debit payments.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
}

// Settings used to apply the merchant's branding to email receipts, invoices, Checkout, and other products.
type V2CoreAccountConfigurationMerchantBrandingParams struct {
	// ID of a [file upload](https://docs.stripe.com/api/files/create): An icon for the merchant. Must be square and at least 128px x 128px.
	Icon *string `form:"icon" json:"icon,omitempty"`
	// ID of a [file upload](https://docs.stripe.com/api/files/create): A logo for the merchant that will be used in Checkout instead of the icon and without the merchant's name next to it if provided. Must be at least 128px x 128px.
	Logo *string `form:"logo" json:"logo,omitempty"`
	// A CSS hex color value representing the primary branding color for the merchant.
	PrimaryColor *string `form:"primary_color" json:"primary_color,omitempty"`
	// A CSS hex color value representing the secondary branding color for the merchant.
	SecondaryColor *string `form:"secondary_color" json:"secondary_color,omitempty"`
}

// Allow the merchant to process ACH debit payments.
type V2CoreAccountConfigurationMerchantCapabilitiesACHDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process ACSS debit payments.
type V2CoreAccountConfigurationMerchantCapabilitiesACSSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Affirm payments.
type V2CoreAccountConfigurationMerchantCapabilitiesAffirmPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Afterpay/Clearpay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesAfterpayClearpayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Alma payments.
type V2CoreAccountConfigurationMerchantCapabilitiesAlmaPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Amazon Pay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesAmazonPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Australian BECS Direct Debit payments.
type V2CoreAccountConfigurationMerchantCapabilitiesAUBECSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to be a "tax-only" merchant, enabling a reduced set of KYC requirements strictly focused on enabling Stripe Tax.
type V2CoreAccountConfigurationMerchantCapabilitiesAutomaticIndirectTaxParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process BACS Direct Debit payments.
type V2CoreAccountConfigurationMerchantCapabilitiesBACSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Bancontact payments.
type V2CoreAccountConfigurationMerchantCapabilitiesBancontactPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Billie payments.
type V2CoreAccountConfigurationMerchantCapabilitiesBilliePaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process BLIK payments.
type V2CoreAccountConfigurationMerchantCapabilitiesBLIKPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process recurring BLIK payments.
type V2CoreAccountConfigurationMerchantCapabilitiesBLIKRecurringPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Boleto payments.
type V2CoreAccountConfigurationMerchantCapabilitiesBoletoPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to collect card payments.
type V2CoreAccountConfigurationMerchantCapabilitiesCardPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Cartes Bancaires payments.
type V2CoreAccountConfigurationMerchantCapabilitiesCartesBancairesPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Cash App payments.
type V2CoreAccountConfigurationMerchantCapabilitiesCashAppPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process EPS payments.
type V2CoreAccountConfigurationMerchantCapabilitiesEPSPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process FPX payments.
type V2CoreAccountConfigurationMerchantCapabilitiesFPXPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process UK bank transfer payments.
type V2CoreAccountConfigurationMerchantCapabilitiesGBBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process GrabPay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesGrabpayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process iDEAL payments.
type V2CoreAccountConfigurationMerchantCapabilitiesIDEALPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process JCB card payments.
type V2CoreAccountConfigurationMerchantCapabilitiesJCBPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Japanese bank transfer payments.
type V2CoreAccountConfigurationMerchantCapabilitiesJPBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Kakao Pay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesKakaoPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Klarna payments.
type V2CoreAccountConfigurationMerchantCapabilitiesKlarnaPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Konbini convenience store payments.
type V2CoreAccountConfigurationMerchantCapabilitiesKonbiniPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Korean card payments.
type V2CoreAccountConfigurationMerchantCapabilitiesKrCardPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Link payments.
type V2CoreAccountConfigurationMerchantCapabilitiesLinkPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process MB WAY payments.
type V2CoreAccountConfigurationMerchantCapabilitiesMbWayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process MobilePay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesMobilepayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Multibanco payments.
type V2CoreAccountConfigurationMerchantCapabilitiesMultibancoPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Mexican bank transfer payments.
type V2CoreAccountConfigurationMerchantCapabilitiesMXBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Naver Pay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesNaverPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process New Zealand BECS Direct Debit payments.
type V2CoreAccountConfigurationMerchantCapabilitiesNzBankAccountBECSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process OXXO payments.
type V2CoreAccountConfigurationMerchantCapabilitiesOXXOPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Przelewy24 (P24) payments.
type V2CoreAccountConfigurationMerchantCapabilitiesP24PaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Pay by Bank payments.
type V2CoreAccountConfigurationMerchantCapabilitiesPayByBankPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process PAYCO payments.
type V2CoreAccountConfigurationMerchantCapabilitiesPaycoPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process PayNow payments.
type V2CoreAccountConfigurationMerchantCapabilitiesPayNowPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process PayPay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesPaypayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Pix payments.
type V2CoreAccountConfigurationMerchantCapabilitiesPixPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process PromptPay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesPromptPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Revolut Pay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesRevolutPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Samsung Pay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesSamsungPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Satispay payments.
type V2CoreAccountConfigurationMerchantCapabilitiesSatispayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process SEPA bank transfer payments.
type V2CoreAccountConfigurationMerchantCapabilitiesSEPABankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process SEPA Direct Debit payments.
type V2CoreAccountConfigurationMerchantCapabilitiesSEPADebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process SeQura payments.
type V2CoreAccountConfigurationMerchantCapabilitiesSequraPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Sunbit payments.
type V2CoreAccountConfigurationMerchantCapabilitiesSunbitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Swish payments.
type V2CoreAccountConfigurationMerchantCapabilitiesSwishPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process TWINT payments.
type V2CoreAccountConfigurationMerchantCapabilitiesTWINTPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process US bank transfer payments.
type V2CoreAccountConfigurationMerchantCapabilitiesUSBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Wero payments.
type V2CoreAccountConfigurationMerchantCapabilitiesWeroPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Zip payments.
type V2CoreAccountConfigurationMerchantCapabilitiesZipPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities to request on the Merchant Configuration.
type V2CoreAccountConfigurationMerchantCapabilitiesParams struct {
	// Allow the merchant to process ACH debit payments.
	ACHDebitPayments *V2CoreAccountConfigurationMerchantCapabilitiesACHDebitPaymentsParams `form:"ach_debit_payments" json:"ach_debit_payments,omitempty"`
	// Allow the merchant to process ACSS debit payments.
	ACSSDebitPayments *V2CoreAccountConfigurationMerchantCapabilitiesACSSDebitPaymentsParams `form:"acss_debit_payments" json:"acss_debit_payments,omitempty"`
	// Allow the merchant to process Affirm payments.
	AffirmPayments *V2CoreAccountConfigurationMerchantCapabilitiesAffirmPaymentsParams `form:"affirm_payments" json:"affirm_payments,omitempty"`
	// Allow the merchant to process Afterpay/Clearpay payments.
	AfterpayClearpayPayments *V2CoreAccountConfigurationMerchantCapabilitiesAfterpayClearpayPaymentsParams `form:"afterpay_clearpay_payments" json:"afterpay_clearpay_payments,omitempty"`
	// Allow the merchant to process Alma payments.
	AlmaPayments *V2CoreAccountConfigurationMerchantCapabilitiesAlmaPaymentsParams `form:"alma_payments" json:"alma_payments,omitempty"`
	// Allow the merchant to process Amazon Pay payments.
	AmazonPayPayments *V2CoreAccountConfigurationMerchantCapabilitiesAmazonPayPaymentsParams `form:"amazon_pay_payments" json:"amazon_pay_payments,omitempty"`
	// Allow the merchant to process Australian BECS Direct Debit payments.
	AUBECSDebitPayments *V2CoreAccountConfigurationMerchantCapabilitiesAUBECSDebitPaymentsParams `form:"au_becs_debit_payments" json:"au_becs_debit_payments,omitempty"`
	// Allow the merchant to be a "tax-only" merchant, enabling a reduced set of KYC requirements strictly focused on enabling Stripe Tax.
	AutomaticIndirectTax *V2CoreAccountConfigurationMerchantCapabilitiesAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
	// Allow the merchant to process BACS Direct Debit payments.
	BACSDebitPayments *V2CoreAccountConfigurationMerchantCapabilitiesBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// Allow the merchant to process Bancontact payments.
	BancontactPayments *V2CoreAccountConfigurationMerchantCapabilitiesBancontactPaymentsParams `form:"bancontact_payments" json:"bancontact_payments,omitempty"`
	// Allow the merchant to process Billie payments.
	BilliePayments *V2CoreAccountConfigurationMerchantCapabilitiesBilliePaymentsParams `form:"billie_payments" json:"billie_payments,omitempty"`
	// Allow the merchant to process BLIK payments.
	BLIKPayments *V2CoreAccountConfigurationMerchantCapabilitiesBLIKPaymentsParams `form:"blik_payments" json:"blik_payments,omitempty"`
	// Allow the merchant to process recurring BLIK payments.
	BLIKRecurringPayments *V2CoreAccountConfigurationMerchantCapabilitiesBLIKRecurringPaymentsParams `form:"blik_recurring_payments" json:"blik_recurring_payments,omitempty"`
	// Allow the merchant to process Boleto payments.
	BoletoPayments *V2CoreAccountConfigurationMerchantCapabilitiesBoletoPaymentsParams `form:"boleto_payments" json:"boleto_payments,omitempty"`
	// Allow the merchant to collect card payments.
	CardPayments *V2CoreAccountConfigurationMerchantCapabilitiesCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// Allow the merchant to process Cartes Bancaires payments.
	CartesBancairesPayments *V2CoreAccountConfigurationMerchantCapabilitiesCartesBancairesPaymentsParams `form:"cartes_bancaires_payments" json:"cartes_bancaires_payments,omitempty"`
	// Allow the merchant to process Cash App payments.
	CashAppPayments *V2CoreAccountConfigurationMerchantCapabilitiesCashAppPaymentsParams `form:"cashapp_payments" json:"cashapp_payments,omitempty"`
	// Allow the merchant to process EPS payments.
	EPSPayments *V2CoreAccountConfigurationMerchantCapabilitiesEPSPaymentsParams `form:"eps_payments" json:"eps_payments,omitempty"`
	// Allow the merchant to process FPX payments.
	FPXPayments *V2CoreAccountConfigurationMerchantCapabilitiesFPXPaymentsParams `form:"fpx_payments" json:"fpx_payments,omitempty"`
	// Allow the merchant to process UK bank transfer payments.
	GBBankTransferPayments *V2CoreAccountConfigurationMerchantCapabilitiesGBBankTransferPaymentsParams `form:"gb_bank_transfer_payments" json:"gb_bank_transfer_payments,omitempty"`
	// Allow the merchant to process GrabPay payments.
	GrabpayPayments *V2CoreAccountConfigurationMerchantCapabilitiesGrabpayPaymentsParams `form:"grabpay_payments" json:"grabpay_payments,omitempty"`
	// Allow the merchant to process iDEAL payments.
	IDEALPayments *V2CoreAccountConfigurationMerchantCapabilitiesIDEALPaymentsParams `form:"ideal_payments" json:"ideal_payments,omitempty"`
	// Allow the merchant to process JCB card payments.
	JCBPayments *V2CoreAccountConfigurationMerchantCapabilitiesJCBPaymentsParams `form:"jcb_payments" json:"jcb_payments,omitempty"`
	// Allow the merchant to process Japanese bank transfer payments.
	JPBankTransferPayments *V2CoreAccountConfigurationMerchantCapabilitiesJPBankTransferPaymentsParams `form:"jp_bank_transfer_payments" json:"jp_bank_transfer_payments,omitempty"`
	// Allow the merchant to process Kakao Pay payments.
	KakaoPayPayments *V2CoreAccountConfigurationMerchantCapabilitiesKakaoPayPaymentsParams `form:"kakao_pay_payments" json:"kakao_pay_payments,omitempty"`
	// Allow the merchant to process Klarna payments.
	KlarnaPayments *V2CoreAccountConfigurationMerchantCapabilitiesKlarnaPaymentsParams `form:"klarna_payments" json:"klarna_payments,omitempty"`
	// Allow the merchant to process Konbini convenience store payments.
	KonbiniPayments *V2CoreAccountConfigurationMerchantCapabilitiesKonbiniPaymentsParams `form:"konbini_payments" json:"konbini_payments,omitempty"`
	// Allow the merchant to process Korean card payments.
	KrCardPayments *V2CoreAccountConfigurationMerchantCapabilitiesKrCardPaymentsParams `form:"kr_card_payments" json:"kr_card_payments,omitempty"`
	// Allow the merchant to process Link payments.
	LinkPayments *V2CoreAccountConfigurationMerchantCapabilitiesLinkPaymentsParams `form:"link_payments" json:"link_payments,omitempty"`
	// Allow the merchant to process MB WAY payments.
	MbWayPayments *V2CoreAccountConfigurationMerchantCapabilitiesMbWayPaymentsParams `form:"mb_way_payments" json:"mb_way_payments,omitempty"`
	// Allow the merchant to process MobilePay payments.
	MobilepayPayments *V2CoreAccountConfigurationMerchantCapabilitiesMobilepayPaymentsParams `form:"mobilepay_payments" json:"mobilepay_payments,omitempty"`
	// Allow the merchant to process Multibanco payments.
	MultibancoPayments *V2CoreAccountConfigurationMerchantCapabilitiesMultibancoPaymentsParams `form:"multibanco_payments" json:"multibanco_payments,omitempty"`
	// Allow the merchant to process Mexican bank transfer payments.
	MXBankTransferPayments *V2CoreAccountConfigurationMerchantCapabilitiesMXBankTransferPaymentsParams `form:"mx_bank_transfer_payments" json:"mx_bank_transfer_payments,omitempty"`
	// Allow the merchant to process Naver Pay payments.
	NaverPayPayments *V2CoreAccountConfigurationMerchantCapabilitiesNaverPayPaymentsParams `form:"naver_pay_payments" json:"naver_pay_payments,omitempty"`
	// Allow the merchant to process New Zealand BECS Direct Debit payments.
	NzBankAccountBECSDebitPayments *V2CoreAccountConfigurationMerchantCapabilitiesNzBankAccountBECSDebitPaymentsParams `form:"nz_bank_account_becs_debit_payments" json:"nz_bank_account_becs_debit_payments,omitempty"`
	// Allow the merchant to process OXXO payments.
	OXXOPayments *V2CoreAccountConfigurationMerchantCapabilitiesOXXOPaymentsParams `form:"oxxo_payments" json:"oxxo_payments,omitempty"`
	// Allow the merchant to process Przelewy24 (P24) payments.
	P24Payments *V2CoreAccountConfigurationMerchantCapabilitiesP24PaymentsParams `form:"p24_payments" json:"p24_payments,omitempty"`
	// Allow the merchant to process Pay by Bank payments.
	PayByBankPayments *V2CoreAccountConfigurationMerchantCapabilitiesPayByBankPaymentsParams `form:"pay_by_bank_payments" json:"pay_by_bank_payments,omitempty"`
	// Allow the merchant to process PAYCO payments.
	PaycoPayments *V2CoreAccountConfigurationMerchantCapabilitiesPaycoPaymentsParams `form:"payco_payments" json:"payco_payments,omitempty"`
	// Allow the merchant to process PayNow payments.
	PayNowPayments *V2CoreAccountConfigurationMerchantCapabilitiesPayNowPaymentsParams `form:"paynow_payments" json:"paynow_payments,omitempty"`
	// Allow the merchant to process PayPay payments.
	PaypayPayments *V2CoreAccountConfigurationMerchantCapabilitiesPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// Allow the merchant to process Pix payments.
	PixPayments *V2CoreAccountConfigurationMerchantCapabilitiesPixPaymentsParams `form:"pix_payments" json:"pix_payments,omitempty"`
	// Allow the merchant to process PromptPay payments.
	PromptPayPayments *V2CoreAccountConfigurationMerchantCapabilitiesPromptPayPaymentsParams `form:"promptpay_payments" json:"promptpay_payments,omitempty"`
	// Allow the merchant to process Revolut Pay payments.
	RevolutPayPayments *V2CoreAccountConfigurationMerchantCapabilitiesRevolutPayPaymentsParams `form:"revolut_pay_payments" json:"revolut_pay_payments,omitempty"`
	// Allow the merchant to process Samsung Pay payments.
	SamsungPayPayments *V2CoreAccountConfigurationMerchantCapabilitiesSamsungPayPaymentsParams `form:"samsung_pay_payments" json:"samsung_pay_payments,omitempty"`
	// Allow the merchant to process Satispay payments.
	SatispayPayments *V2CoreAccountConfigurationMerchantCapabilitiesSatispayPaymentsParams `form:"satispay_payments" json:"satispay_payments,omitempty"`
	// Allow the merchant to process SEPA bank transfer payments.
	SEPABankTransferPayments *V2CoreAccountConfigurationMerchantCapabilitiesSEPABankTransferPaymentsParams `form:"sepa_bank_transfer_payments" json:"sepa_bank_transfer_payments,omitempty"`
	// Allow the merchant to process SEPA Direct Debit payments.
	SEPADebitPayments *V2CoreAccountConfigurationMerchantCapabilitiesSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// Allow the merchant to process SeQura payments.
	SequraPayments *V2CoreAccountConfigurationMerchantCapabilitiesSequraPaymentsParams `form:"sequra_payments" json:"sequra_payments,omitempty"`
	// Allow the merchant to process Sunbit payments.
	SunbitPayments *V2CoreAccountConfigurationMerchantCapabilitiesSunbitPaymentsParams `form:"sunbit_payments" json:"sunbit_payments,omitempty"`
	// Allow the merchant to process Swish payments.
	SwishPayments *V2CoreAccountConfigurationMerchantCapabilitiesSwishPaymentsParams `form:"swish_payments" json:"swish_payments,omitempty"`
	// Allow the merchant to process TWINT payments.
	TWINTPayments *V2CoreAccountConfigurationMerchantCapabilitiesTWINTPaymentsParams `form:"twint_payments" json:"twint_payments,omitempty"`
	// Allow the merchant to process US bank transfer payments.
	USBankTransferPayments *V2CoreAccountConfigurationMerchantCapabilitiesUSBankTransferPaymentsParams `form:"us_bank_transfer_payments" json:"us_bank_transfer_payments,omitempty"`
	// Allow the merchant to process Wero payments.
	WeroPayments *V2CoreAccountConfigurationMerchantCapabilitiesWeroPaymentsParams `form:"wero_payments" json:"wero_payments,omitempty"`
	// Allow the merchant to process Zip payments.
	ZipPayments *V2CoreAccountConfigurationMerchantCapabilitiesZipPaymentsParams `form:"zip_payments" json:"zip_payments,omitempty"`
}

// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
type V2CoreAccountConfigurationMerchantCardPaymentsDeclineOnParams struct {
	// Whether Stripe automatically declines charges with an incorrect ZIP or postal code. This setting only applies when a ZIP or postal code is provided and they fail bank verification.
	AVSFailure *bool `form:"avs_failure" json:"avs_failure,omitempty"`
	// Whether Stripe automatically declines charges with an incorrect CVC. This setting only applies when a CVC is provided and it fails bank verification.
	CVCFailure *bool `form:"cvc_failure" json:"cvc_failure,omitempty"`
}

// Card payments settings.
type V2CoreAccountConfigurationMerchantCardPaymentsParams struct {
	// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
	DeclineOn *V2CoreAccountConfigurationMerchantCardPaymentsDeclineOnParams `form:"decline_on" json:"decline_on,omitempty"`
}

// Support hours for Konbini payments.
type V2CoreAccountConfigurationMerchantKonbiniPaymentsSupportHoursParams struct {
	// Support hours end time (JST time of day) for in `HH:MM` format.
	EndTime *string `form:"end_time" json:"end_time,omitempty"`
	// Support hours start time (JST time of day) for in `HH:MM` format.
	StartTime *string `form:"start_time" json:"start_time,omitempty"`
}

// Support for Konbini payments.
type V2CoreAccountConfigurationMerchantKonbiniPaymentsSupportParams struct {
	// Support email address for Konbini payments.
	Email *string `form:"email" json:"email,omitempty"`
	// Support hours for Konbini payments.
	Hours *V2CoreAccountConfigurationMerchantKonbiniPaymentsSupportHoursParams `form:"hours" json:"hours,omitempty"`
	// Support phone number for Konbini payments.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Settings specific to Konbini payments on the account.
type V2CoreAccountConfigurationMerchantKonbiniPaymentsParams struct {
	// Information provided to support the onboarding process for Konbini payments.
	AdditionalMaterial *string `form:"additional_material" json:"additional_material,omitempty"`
	// Support for Konbini payments.
	Support *V2CoreAccountConfigurationMerchantKonbiniPaymentsSupportParams `form:"support" json:"support,omitempty"`
}

// Additional information about the business's website when it's accessible.
type V2CoreAccountConfigurationMerchantPaypayPaymentsSiteAccessibleParams struct{}

// Additional information about the business's website when it's in development.
type V2CoreAccountConfigurationMerchantPaypayPaymentsSiteInDevelopmentParams struct {
	// The password needed to access the business's website.
	Password *string `form:"password" json:"password,omitempty"`
	// The username needed to access the business's website.
	Username *string `form:"username" json:"username,omitempty"`
}

// Additional information about the business's website when it has restricted access.
type V2CoreAccountConfigurationMerchantPaypayPaymentsSiteRestrictedParams struct {
	// The file explaining the payment flow for the business.
	PaymentFlowFile *string `form:"payment_flow_file" json:"payment_flow_file,omitempty"`
}

// The business's website for PayPay payments.
type V2CoreAccountConfigurationMerchantPaypayPaymentsSiteParams struct {
	// Additional information about the business's website when it's accessible.
	Accessible *V2CoreAccountConfigurationMerchantPaypayPaymentsSiteAccessibleParams `form:"accessible" json:"accessible,omitempty"`
	// Additional information about the business's website when it's in development.
	InDevelopment *V2CoreAccountConfigurationMerchantPaypayPaymentsSiteInDevelopmentParams `form:"in_development" json:"in_development,omitempty"`
	// Additional information about the business's website when it has restricted access.
	Restricted *V2CoreAccountConfigurationMerchantPaypayPaymentsSiteRestrictedParams `form:"restricted" json:"restricted,omitempty"`
	// The status of the business's website.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for PayPay payments.
type V2CoreAccountConfigurationMerchantPaypayPaymentsParams struct {
	// Additional files supporting PayPay payments configuration.
	AdditionalFiles []*string `form:"additional_files" json:"additional_files,omitempty"`
	// The type of goods sold by the merchant for PayPay payments.
	GoodsType *string `form:"goods_type" json:"goods_type,omitempty"`
	// The business's website for PayPay payments.
	Site *V2CoreAccountConfigurationMerchantPaypayPaymentsSiteParams `form:"site" json:"site,omitempty"`
	// URL to the Specified Commercial Transactions Act page for PayPay payments.
	SpecifiedCommercialTransactionsActURL *string `form:"specified_commercial_transactions_act_url" json:"specified_commercial_transactions_act_url,omitempty"`
}

// The Kana variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
type V2CoreAccountConfigurationMerchantScriptStatementDescriptorKanaParams struct {
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a statement_descriptor_prefix, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the statement_descriptor text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Descriptor *string `form:"descriptor" json:"descriptor,omitempty"`
	// Default text that appears on statements for card charges outside of Japan, prefixing any dynamic statement_descriptor_suffix specified on the charge. To maximize space for the dynamic part of the descriptor, keep this text short. If you don't specify this value, statement_descriptor is used as the prefix. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
}

// The Kanji variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
type V2CoreAccountConfigurationMerchantScriptStatementDescriptorKanjiParams struct {
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a statement_descriptor_prefix, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the statement_descriptor text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Descriptor *string `form:"descriptor" json:"descriptor,omitempty"`
	// Default text that appears on statements for card charges outside of Japan, prefixing any dynamic statement_descriptor_suffix specified on the charge. To maximize space for the dynamic part of the descriptor, keep this text short. If you don't specify this value, statement_descriptor is used as the prefix. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
}

// Settings for the default text that appears on statements for language variations.
type V2CoreAccountConfigurationMerchantScriptStatementDescriptorParams struct {
	// The Kana variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	Kana *V2CoreAccountConfigurationMerchantScriptStatementDescriptorKanaParams `form:"kana" json:"kana,omitempty"`
	// The Kanji variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	Kanji *V2CoreAccountConfigurationMerchantScriptStatementDescriptorKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Settings used for SEPA Direct Debit payments.
type V2CoreAccountConfigurationMerchantSEPADebitPaymentsParams struct {
	// Creditor ID for SEPA Direct Debit payments.
	CreditorID *string `form:"creditor_id" json:"creditor_id,omitempty"`
}

// Settings for Smart Disputes auto_respond.
type V2CoreAccountConfigurationMerchantSmartDisputesAutoRespondParams struct {
	// The preference for automatic dispute responses.
	Preference *string `form:"preference" json:"preference,omitempty"`
}

// Settings used for Smart Disputes.
type V2CoreAccountConfigurationMerchantSmartDisputesParams struct {
	// Settings for Smart Disputes auto_respond.
	AutoRespond *V2CoreAccountConfigurationMerchantSmartDisputesAutoRespondParams `form:"auto_respond" json:"auto_respond,omitempty"`
}

// Statement descriptor.
type V2CoreAccountConfigurationMerchantStatementDescriptorParams struct {
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a statement_descriptor_prefix, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the statement_descriptor text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Descriptor *string `form:"descriptor" json:"descriptor,omitempty"`
	// Default text that appears on statements for card charges outside of Japan, prefixing any dynamic statement_descriptor_suffix specified on the charge. To maximize space for the dynamic part of the descriptor, keep this text short. If you don't specify this value, statement_descriptor is used as the prefix. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
}

// A publicly available mailing address for sending support issues to.
type V2CoreAccountConfigurationMerchantSupportAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Publicly available contact information for sending support issues to.
type V2CoreAccountConfigurationMerchantSupportParams struct {
	// A publicly available mailing address for sending support issues to.
	Address *V2CoreAccountConfigurationMerchantSupportAddressParams `form:"address" json:"address,omitempty"`
	// A publicly available email address for sending support issues to.
	Email *string `form:"email" json:"email,omitempty"`
	// A publicly available phone number to call with support issues.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// A publicly available website for handling support issues.
	URL *string `form:"url" json:"url,omitempty"`
}

// Enables the Account to act as a connected account and collect payments facilitated by a Connect platform. You must onboard your platform to Connect before you can add this configuration to your connected accounts. Utilize this configuration when the Account will be the Merchant of Record, like with Direct charges or Destination Charges with on_behalf_of set.
type V2CoreAccountConfigurationMerchantParams struct {
	// Represents the state of the configuration, and can be updated to deactivate or re-apply a configuration.
	Applied *bool `form:"applied" json:"applied,omitempty"`
	// Settings for Bacs Direct Debit payments.
	BACSDebitPayments *V2CoreAccountConfigurationMerchantBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// Settings used to apply the merchant's branding to email receipts, invoices, Checkout, and other products.
	Branding *V2CoreAccountConfigurationMerchantBrandingParams `form:"branding" json:"branding,omitempty"`
	// Capabilities to request on the Merchant Configuration.
	Capabilities *V2CoreAccountConfigurationMerchantCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
	// Card payments settings.
	CardPayments *V2CoreAccountConfigurationMerchantCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// Settings specific to Konbini payments on the account.
	KonbiniPayments *V2CoreAccountConfigurationMerchantKonbiniPaymentsParams `form:"konbini_payments" json:"konbini_payments,omitempty"`
	// The Merchant Category Code (MCC) for the Merchant Configuration. MCCs classify businesses based on the goods or services they provide.
	MCC *string `form:"mcc" json:"mcc,omitempty"`
	// Settings for PayPay payments.
	PaypayPayments *V2CoreAccountConfigurationMerchantPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// Settings for the default text that appears on statements for language variations.
	ScriptStatementDescriptor *V2CoreAccountConfigurationMerchantScriptStatementDescriptorParams `form:"script_statement_descriptor" json:"script_statement_descriptor,omitempty"`
	// Settings used for SEPA Direct Debit payments.
	SEPADebitPayments *V2CoreAccountConfigurationMerchantSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// Settings for Smart Disputes automatic response feature.
	SmartDisputes *V2CoreAccountConfigurationMerchantSmartDisputesParams `form:"smart_disputes" json:"smart_disputes,omitempty"`
	// Settings for the default statement descriptor text.
	StatementDescriptor *V2CoreAccountConfigurationMerchantStatementDescriptorParams `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Publicly available contact information for sending support issues to.
	Support *V2CoreAccountConfigurationMerchantSupportParams `form:"support" json:"support,omitempty"`
}

// Can receive business storage-type funds on Stripe in AUD.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundAUDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in CAD.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundCADParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in DKK.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundDKKParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in EUR.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundEURParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in GBP.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundGBPParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in USD.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundUSDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundParams struct {
	// Can receive business storage-type funds on Stripe in AUD.
	AUD *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundAUDParams `form:"aud" json:"aud,omitempty"`
	// Can receive business storage-type funds on Stripe in CAD.
	CAD *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundCADParams `form:"cad" json:"cad,omitempty"`
	// Can receive business storage-type funds on Stripe in DKK.
	DKK *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundDKKParams `form:"dkk" json:"dkk,omitempty"`
	// Can receive business storage-type funds on Stripe in EUR.
	EUR *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundEURParams `form:"eur" json:"eur,omitempty"`
	// Can receive business storage-type funds on Stripe in GBP.
	GBP *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundGBPParams `form:"gbp" json:"gbp,omitempty"`
	// Can receive business storage-type funds on Stripe in USD.
	USD *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundUSDParams `form:"usd" json:"usd,omitempty"`
}

// Can send business storage-type funds on Stripe in AUD.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundAUDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in CAD.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundCADParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in DKK.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundDKKParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in EUR.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundEURParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in GBP.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundGBPParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in USD.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundUSDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundParams struct {
	// Can send business storage-type funds on Stripe in AUD.
	AUD *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundAUDParams `form:"aud" json:"aud,omitempty"`
	// Can send business storage-type funds on Stripe in CAD.
	CAD *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundCADParams `form:"cad" json:"cad,omitempty"`
	// Can send business storage-type funds on Stripe in DKK.
	DKK *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundDKKParams `form:"dkk" json:"dkk,omitempty"`
	// Can send business storage-type funds on Stripe in EUR.
	EUR *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundEURParams `form:"eur" json:"eur,omitempty"`
	// Can send business storage-type funds on Stripe in GBP.
	GBP *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundGBPParams `form:"gbp" json:"gbp,omitempty"`
	// Can send business storage-type funds on Stripe in USD.
	USD *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundUSDParams `form:"usd" json:"usd,omitempty"`
}

// Can send or receive business storage-type funds on Stripe.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageParams struct {
	// Can receive business storage-type funds on Stripe.
	Inbound *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundParams `form:"inbound" json:"inbound,omitempty"`
	// Can send business storage-type funds on Stripe.
	Outbound *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundParams `form:"outbound" json:"outbound,omitempty"`
}

// Can pull funds from an external bank account owned by yourself to a FinancialAccount.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesInboundTransfersBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can pull funds from an external source, owned by yourself, to a FinancialAccount.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesInboundTransfersParams struct {
	// Can pull funds from an external bank account owned by yourself to a FinancialAccount.
	BankAccounts *V2CoreAccountConfigurationMoneyManagerCapabilitiesInboundTransfersBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
}

// Can send funds from a FinancialAccount to a bank account owned by someone else.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundPaymentsBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to a debit card owned by someone else.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundPaymentsCardsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to another FinancialAccount owned by someone else.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundPaymentsFinancialAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to a destination owned by someone else.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundPaymentsParams struct {
	// Can send funds from a FinancialAccount to a bank account owned by someone else.
	BankAccounts *V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundPaymentsBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
	// Can send funds from a FinancialAccount to a debit card owned by someone else.
	Cards *V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundPaymentsCardsParams `form:"cards" json:"cards,omitempty"`
	// Can send funds from a FinancialAccount to another FinancialAccount owned by someone else.
	FinancialAccounts *V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundPaymentsFinancialAccountsParams `form:"financial_accounts" json:"financial_accounts,omitempty"`
}

// Can send funds from a FinancialAccount to a bank account owned by yourself.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundTransfersBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to another FinancialAccount owned by yourself.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundTransfersFinancialAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to a destination owned by yourself.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundTransfersParams struct {
	// Can send funds from a FinancialAccount to a bank account owned by yourself.
	BankAccounts *V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundTransfersBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
	// Can send funds from a FinancialAccount to another FinancialAccount owned by yourself.
	FinancialAccounts *V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundTransfersFinancialAccountsParams `form:"financial_accounts" json:"financial_accounts,omitempty"`
}

// Can receive funds on a bank-account-like financial address (VBAN) to credit a FinancialAccount.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesReceivedCreditsBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive funds into a FinancialAccount.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesReceivedCreditsParams struct {
	// Can receive funds on a bank-account-like financial address (VBAN) to credit a FinancialAccount.
	BankAccounts *V2CoreAccountConfigurationMoneyManagerCapabilitiesReceivedCreditsBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
}

// Can receive debits to a FinancialAccount from a bank account.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesReceivedDebitsBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive debits to a FinancialAccount.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesReceivedDebitsParams struct {
	// Can receive debits to a FinancialAccount from a bank account.
	BankAccounts *V2CoreAccountConfigurationMoneyManagerCapabilitiesReceivedDebitsBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
}

// Capabilities to request on the Money Manager Configuration.
type V2CoreAccountConfigurationMoneyManagerCapabilitiesParams struct {
	// Can send or receive business storage-type funds on Stripe.
	BusinessStorage *V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageParams `form:"business_storage" json:"business_storage,omitempty"`
	// Can pull funds from an external source, owned by yourself, to a FinancialAccount.
	InboundTransfers *V2CoreAccountConfigurationMoneyManagerCapabilitiesInboundTransfersParams `form:"inbound_transfers" json:"inbound_transfers,omitempty"`
	// Can send funds from a FinancialAccount to a destination owned by someone else.
	OutboundPayments *V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundPaymentsParams `form:"outbound_payments" json:"outbound_payments,omitempty"`
	// Can send funds from a FinancialAccount to a destination owned by yourself.
	OutboundTransfers *V2CoreAccountConfigurationMoneyManagerCapabilitiesOutboundTransfersParams `form:"outbound_transfers" json:"outbound_transfers,omitempty"`
	// Can receive funds on a financial address to credit a FinancialAccount.
	ReceivedCredits *V2CoreAccountConfigurationMoneyManagerCapabilitiesReceivedCreditsParams `form:"received_credits" json:"received_credits,omitempty"`
	// Can receive debits to a FinancialAccount.
	ReceivedDebits *V2CoreAccountConfigurationMoneyManagerCapabilitiesReceivedDebitsParams `form:"received_debits" json:"received_debits,omitempty"`
}

// The Money Manager Configuration allows the Account to store and move funds using FinancialAccounts.
type V2CoreAccountConfigurationMoneyManagerParams struct {
	// Represents the state of the configuration, and can be updated to deactivate or re-apply a configuration.
	Applied *bool `form:"applied" json:"applied,omitempty"`
	// Capabilities to request on the Money Manager Configuration.
	Capabilities *V2CoreAccountConfigurationMoneyManagerCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over ACH rails.
type V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsACHParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over Fedwire or CHIPS.
type V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsFedwireParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over FPS rails.
type V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsFPSParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over local networks.
type V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsLocalParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over RTP rails.
type V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsRTPParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA rails.
type V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsSEPAParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA instant (real time) rails.
type V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsSEPAInstantParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over SWIFT.
type V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsSwiftParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities that enable OutboundPayments to a bank account linked to this Account.
type V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsParams struct {
	// Enables this Account to receive OutboundPayments to linked bank accounts over ACH rails.
	ACH *V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsACHParams `form:"ach" json:"ach,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over Fedwire or CHIPS.
	Fedwire *V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsFedwireParams `form:"fedwire" json:"fedwire,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over FPS rails.
	FPS *V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsFPSParams `form:"fps" json:"fps,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over local networks.
	Local *V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsLocalParams `form:"local" json:"local,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over RTP rails.
	RTP *V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsRTPParams `form:"rtp" json:"rtp,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA rails.
	SEPA *V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsSEPAParams `form:"sepa" json:"sepa,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA instant (real time) rails.
	SEPAInstant *V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsSEPAInstantParams `form:"sepa_instant" json:"sepa_instant,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over SWIFT.
	Swift *V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsSwiftParams `form:"swift" json:"swift,omitempty"`
}

// Capabilities that enable OutboundPayments to a card linked to this Account.
type V2CoreAccountConfigurationRecipientCapabilitiesCardsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities that enable OutboundPayments to a crypto wallet linked to this Account.
type V2CoreAccountConfigurationRecipientCapabilitiesCryptoWalletsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive /v1/transfers into their Stripe Balance (/v1/balance). Use this capability if the Account will not be the Merchant of Record, like with Separate Charges & Transfers, or Destination Charges without on_behalf_of set.
type V2CoreAccountConfigurationRecipientCapabilitiesStripeBalanceStripeTransfersParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities that enable the recipient to manage their Stripe Balance (/v1/balance).
type V2CoreAccountConfigurationRecipientCapabilitiesStripeBalanceParams struct {
	// Enables this Account to receive /v1/transfers into their Stripe Balance (/v1/balance). Use this capability if the Account will not be the Merchant of Record, like with Separate Charges & Transfers, or Destination Charges without on_behalf_of set.
	StripeTransfers *V2CoreAccountConfigurationRecipientCapabilitiesStripeBalanceStripeTransfersParams `form:"stripe_transfers" json:"stripe_transfers,omitempty"`
}

// Capabilities to be requested on the Recipient Configuration.
type V2CoreAccountConfigurationRecipientCapabilitiesParams struct {
	// Capabilities that enable OutboundPayments to a bank account linked to this Account.
	BankAccounts *V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
	// Capability that enable OutboundPayments to a debit card linked to this Account.
	Cards *V2CoreAccountConfigurationRecipientCapabilitiesCardsParams `form:"cards" json:"cards,omitempty"`
	// Capabilities that enable OutboundPayments to a crypto wallet linked to this Account.
	CryptoWallets *V2CoreAccountConfigurationRecipientCapabilitiesCryptoWalletsParams `form:"crypto_wallets" json:"crypto_wallets,omitempty"`
	// Capabilities that enable the recipient to manage their Stripe Balance (/v1/balance).
	StripeBalance *V2CoreAccountConfigurationRecipientCapabilitiesStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
}

// The Recipient Configuration allows the Account to receive funds from you.
type V2CoreAccountConfigurationRecipientParams struct {
	// Represents the state of the configuration, and can be updated to deactivate or re-apply a configuration.
	Applied *bool `form:"applied" json:"applied,omitempty"`
	// Capabilities to be requested on the Recipient Configuration.
	Capabilities *V2CoreAccountConfigurationRecipientCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
}

// An Account Configuration which allows the Account to take on a key persona across Stripe products.
type V2CoreAccountConfigurationParams struct {
	// The Customer Configuration allows the Account to be used in inbound payment flows (i.e. customer-facing payment and billing flows).
	Customer *V2CoreAccountConfigurationCustomerParams `form:"customer" json:"customer,omitempty"`
	// Enables the Account to act as a connected account and collect payments facilitated by a Connect platform. You must onboard your platform to Connect before you can add this configuration to your connected accounts. Utilize this configuration when the Account will be the Merchant of Record, like with Direct charges or Destination Charges with on_behalf_of set.
	Merchant *V2CoreAccountConfigurationMerchantParams `form:"merchant" json:"merchant,omitempty"`
	// The Money Manager Configuration allows the Account to store and move funds using FinancialAccounts.
	MoneyManager *V2CoreAccountConfigurationMoneyManagerParams `form:"money_manager" json:"money_manager,omitempty"`
	// The Recipient Configuration allows the Account to receive funds from you.
	Recipient *V2CoreAccountConfigurationRecipientParams `form:"recipient" json:"recipient,omitempty"`
}

// Account profile information.
type V2CoreAccountDefaultsProfileParams struct {
	// The business's publicly-available website.
	BusinessURL *string `form:"business_url" json:"business_url,omitempty"`
	// The name which is used by the business.
	DoingBusinessAs *string `form:"doing_business_as" json:"doing_business_as,omitempty"`
	// Internal-only description of the product sold or service provided by the business. It's used by Stripe for risk and underwriting purposes.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
}

// Default responsibilities held by either Stripe or the platform.
type V2CoreAccountDefaultsResponsibilitiesParams struct {
	// Controls who pays Stripe fees for direct charges and other pricing-control-eligible Stripe products. For new integrations, setting `losses_collector=application` requires `fees_collector=application`; legacy Custom and Express accounts can also use `application_custom` or `application_express`. For destination charges and separate charges and transfers, Stripe bills the platform regardless of this setting. Learn more about [fee behavior on connected accounts](https://docs.stripe.com/connect/direct-charges-fee-payer-behavior), including application fees and pricing considerations. Set this value when adding an applicable configuration to the account. You can't change it after it's set.
	FeesCollector *string `form:"fees_collector" json:"fees_collector"`
	// Controls who is responsible for payment-related negative balances on this account. The platform remains liable for negative balances on its own account. To use Stripe negative balance liability, your integration must meet [Managed Risk requirements](https://docs.stripe.com/connect/risk-management/managed-risk). Set this value when adding an applicable configuration to the account. You can't change it after it's set.
	LossesCollector *string `form:"losses_collector" json:"losses_collector"`
}

// Default values to be used on Account Configurations.
type V2CoreAccountDefaultsParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The Account's preferred locales (languages), ordered by preference.
	Locales []*string `form:"locales" json:"locales,omitempty"`
	// Default payout methods per currency. Keys are three-letter [ISO currency codes](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Values are v2 Payout Method IDs.
	PayoutMethods map[string]string `form:"payout_methods" json:"payout_methods,omitempty"`
	// Account profile information.
	Profile *V2CoreAccountDefaultsProfileParams `form:"profile" json:"profile,omitempty"`
	// Default responsibilities held by either Stripe or the platform.
	Responsibilities *V2CoreAccountDefaultsResponsibilitiesParams `form:"responsibilities" json:"responsibilities,omitempty"`
	// The Account's local timezone. A list of possible time zone values is maintained at the [IANA Time Zone Database](https://www.iana.org/time-zones).
	Timezone *string `form:"timezone" json:"timezone,omitempty"`
}

// This hash is used to attest that the directors information provided to Stripe is both current and correct.
type V2CoreAccountIdentityAttestationsDirectorshipDeclarationParams struct {
	// The time marking when the director attestation was made. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the director attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the director attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
type V2CoreAccountIdentityAttestationsOwnershipDeclarationParams struct {
	// The time marking when the beneficial owner attestation was made. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the beneficial owner attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the beneficial owner attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Attestation that all Persons with a specific Relationship value have been provided.
type V2CoreAccountIdentityAttestationsPersonsProvidedParams struct {
	// Whether the company's directors have been provided. Set this Boolean to true after creating all the company's directors with the [Persons API](https://docs.stripe.com/api/v2/core/persons/create).
	Directors *bool `form:"directors" json:"directors,omitempty"`
	// Whether the company's executives have been provided. Set this Boolean to true after creating all the company's executives with the [Persons API](https://docs.stripe.com/api/v2/core/persons/create).
	Executives *bool `form:"executives" json:"executives,omitempty"`
	// Whether the company's owners have been provided. Set this Boolean to true after creating all the company's owners with the [Persons API](https://docs.stripe.com/api/v2/core/persons/create).
	Owners *bool `form:"owners" json:"owners,omitempty"`
	// Reason for why the company is exempt from providing ownership information.
	OwnershipExemptionReason *string `form:"ownership_exemption_reason" json:"ownership_exemption_reason,omitempty"`
}

// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
type V2CoreAccountIdentityAttestationsRepresentativeDeclarationParams struct {
	// The time marking when the representative attestation was made. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the representative attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the representative attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Details on the Account's acceptance of the Stripe Services Agreement.
type V2CoreAccountIdentityAttestationsTermsOfServiceAccountParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Details on the Account's acceptance of Treasury-specific terms of service.
type V2CoreAccountIdentityAttestationsTermsOfServiceMoneyManagerParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Attestations of accepted terms of service agreements.
type V2CoreAccountIdentityAttestationsTermsOfServiceParams struct {
	// Details on the Account's acceptance of the Stripe Services Agreement.
	Account *V2CoreAccountIdentityAttestationsTermsOfServiceAccountParams `form:"account" json:"account,omitempty"`
	// Details on the Account's acceptance of Crypto-specific terms of service.
	CryptoMoneyManager *V2CoreAccountIdentityAttestationsTermsOfServiceCryptoMoneyManagerParams `form:"crypto_money_manager" json:"crypto_money_manager,omitempty"`
	// Details on the Account's acceptance of ZeroHash recipient-specific terms of service.
	CryptoTransfersZerohashRecipient *V2CoreAccountIdentityAttestationsTermsOfServiceCryptoTransfersZerohashRecipientParams `form:"crypto_transfers_zerohash_recipient" json:"crypto_transfers_zerohash_recipient,omitempty"`
	// Details on the Account's acceptance of Treasury-specific terms of service.
	MoneyManager *V2CoreAccountIdentityAttestationsTermsOfServiceMoneyManagerParams `form:"money_manager" json:"money_manager,omitempty"`
}

// Attestations from the identity's key people, e.g. owners, executives, directors, representatives.
type V2CoreAccountIdentityAttestationsParams struct {
	// This hash is used to attest that the directors information provided to Stripe is both current and correct.
	DirectorshipDeclaration *V2CoreAccountIdentityAttestationsDirectorshipDeclarationParams `form:"directorship_declaration" json:"directorship_declaration,omitempty"`
	// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
	OwnershipDeclaration *V2CoreAccountIdentityAttestationsOwnershipDeclarationParams `form:"ownership_declaration" json:"ownership_declaration,omitempty"`
	// Attestation that all Persons with a specific Relationship value have been provided.
	PersonsProvided *V2CoreAccountIdentityAttestationsPersonsProvidedParams `form:"persons_provided" json:"persons_provided,omitempty"`
	// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
	RepresentativeDeclaration *V2CoreAccountIdentityAttestationsRepresentativeDeclarationParams `form:"representative_declaration" json:"representative_declaration,omitempty"`
	// Attestations of accepted terms of service agreements.
	TermsOfService *V2CoreAccountIdentityAttestationsTermsOfServiceParams `form:"terms_of_service" json:"terms_of_service,omitempty"`
}

// Additional addresses associated with the business.
type V2CoreAccountIdentityBusinessDetailsAdditionalAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Purpose of additional address.
	Purpose *string `form:"purpose" json:"purpose"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The business registration address of the business entity.
type V2CoreAccountIdentityBusinessDetailsAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The business gross annual revenue for its preceding fiscal year.
type V2CoreAccountIdentityBusinessDetailsAnnualRevenueParams struct {
	// The amount, as a non-negative integer `value` in the smallest currency unit and its `currency`.
	Amount *Amount `form:"amount" json:"amount,omitempty"`
	// The close-out date of the preceding fiscal year in ISO 8601 format. E.g. 2023-12-31 for the 31st of December, 2023.
	FiscalYearEnd *string `form:"fiscal_year_end" json:"fiscal_year_end,omitempty"`
}

// One or more documents that support the bank account ownership verification requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
type V2CoreAccountIdentityBusinessDetailsDocumentsBankAccountOwnershipVerificationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of a company's license to operate.
type V2CoreAccountIdentityBusinessDetailsDocumentsCompanyLicenseParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents showing the company's Memorandum of Association.
type V2CoreAccountIdentityBusinessDetailsDocumentsCompanyMemorandumOfAssociationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Certain countries only: One or more documents showing the ministerial decree legalizing the company's establishment.
type V2CoreAccountIdentityBusinessDetailsDocumentsCompanyMinisterialDecreeParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
type V2CoreAccountIdentityBusinessDetailsDocumentsCompanyRegistrationVerificationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of a company's tax ID.
type V2CoreAccountIdentityBusinessDetailsDocumentsCompanyTaxIDVerificationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
type V2CoreAccountIdentityBusinessDetailsDocumentsPrimaryVerificationFrontBackParams struct {
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the back of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the front of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// A document verifying the business.
type V2CoreAccountIdentityBusinessDetailsDocumentsPrimaryVerificationParams struct {
	// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
	FrontBack *V2CoreAccountIdentityBusinessDetailsDocumentsPrimaryVerificationFrontBackParams `form:"front_back" json:"front_back"`
	// The format of the verification document. Currently supports `front_back` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of address.
type V2CoreAccountIdentityBusinessDetailsDocumentsProofOfAddressParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of business presence.
type V2CoreAccountIdentityBusinessDetailsDocumentsProofOfBusinessPresenceParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Person that is signing the document.
type V2CoreAccountIdentityBusinessDetailsDocumentsProofOfRegistrationSignerParams struct {
	// Person signing the document.
	Person *string `form:"person" json:"person"`
}

// One or more documents showing the company's proof of registration with the national business registry.
type V2CoreAccountIdentityBusinessDetailsDocumentsProofOfRegistrationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// Person that is signing the document.
	Signer *V2CoreAccountIdentityBusinessDetailsDocumentsProofOfRegistrationSignerParams `form:"signer" json:"signer,omitempty"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Person that is signing the document.
type V2CoreAccountIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipSignerParams struct {
	// Person signing the document.
	Person *string `form:"person" json:"person"`
}

// One or more documents that demonstrate proof of ultimate beneficial ownership.
type V2CoreAccountIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// Person that is signing the document.
	Signer *V2CoreAccountIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipSignerParams `form:"signer" json:"signer,omitempty"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Documents that may be submitted to satisfy various informational requests.
type V2CoreAccountIdentityBusinessDetailsDocumentsParams struct {
	// One or more documents that support the bank account ownership verification requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
	BankAccountOwnershipVerification *V2CoreAccountIdentityBusinessDetailsDocumentsBankAccountOwnershipVerificationParams `form:"bank_account_ownership_verification" json:"bank_account_ownership_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's license to operate.
	CompanyLicense *V2CoreAccountIdentityBusinessDetailsDocumentsCompanyLicenseParams `form:"company_license" json:"company_license,omitempty"`
	// One or more documents showing the company's Memorandum of Association.
	CompanyMemorandumOfAssociation *V2CoreAccountIdentityBusinessDetailsDocumentsCompanyMemorandumOfAssociationParams `form:"company_memorandum_of_association" json:"company_memorandum_of_association,omitempty"`
	// Certain countries only: One or more documents showing the ministerial decree legalizing the company's establishment.
	CompanyMinisterialDecree *V2CoreAccountIdentityBusinessDetailsDocumentsCompanyMinisterialDecreeParams `form:"company_ministerial_decree" json:"company_ministerial_decree,omitempty"`
	// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
	CompanyRegistrationVerification *V2CoreAccountIdentityBusinessDetailsDocumentsCompanyRegistrationVerificationParams `form:"company_registration_verification" json:"company_registration_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's tax ID.
	CompanyTaxIDVerification *V2CoreAccountIdentityBusinessDetailsDocumentsCompanyTaxIDVerificationParams `form:"company_tax_id_verification" json:"company_tax_id_verification,omitempty"`
	// A document verifying the business.
	PrimaryVerification *V2CoreAccountIdentityBusinessDetailsDocumentsPrimaryVerificationParams `form:"primary_verification" json:"primary_verification,omitempty"`
	// One or more documents that demonstrate proof of address.
	ProofOfAddress *V2CoreAccountIdentityBusinessDetailsDocumentsProofOfAddressParams `form:"proof_of_address" json:"proof_of_address,omitempty"`
	// One or more documents that demonstrate proof of business presence.
	ProofOfBusinessPresence *V2CoreAccountIdentityBusinessDetailsDocumentsProofOfBusinessPresenceParams `form:"proof_of_business_presence" json:"proof_of_business_presence,omitempty"`
	// One or more documents showing the company's proof of registration with the national business registry.
	ProofOfRegistration *V2CoreAccountIdentityBusinessDetailsDocumentsProofOfRegistrationParams `form:"proof_of_registration" json:"proof_of_registration,omitempty"`
	// One or more documents that demonstrate proof of ultimate beneficial ownership.
	ProofOfUltimateBeneficialOwnership *V2CoreAccountIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipParams `form:"proof_of_ultimate_beneficial_ownership" json:"proof_of_ultimate_beneficial_ownership,omitempty"`
}

// The ID numbers of a business entity.
type V2CoreAccountIdentityBusinessDetailsIDNumberParams struct {
	// The registrar of the ID number (Only valid for DE ID number types).
	Registrar *string `form:"registrar" json:"registrar,omitempty"`
	// Open Enum. The ID number type of a business entity.
	Type *string `form:"type" json:"type"`
	// The value of the ID number.
	Value *string `form:"value" json:"value"`
}

// An estimate of the monthly revenue of the business.
type V2CoreAccountIdentityBusinessDetailsMonthlyEstimatedRevenueParams struct {
	// The amount, as a non-negative integer `value` in the smallest currency unit and its `currency`.
	Amount *Amount `form:"amount" json:"amount,omitempty"`
}

// When the business was incorporated or registered.
type V2CoreAccountIdentityBusinessDetailsRegistrationDateParams struct {
	// The day of registration, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of registration, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of registration.
	Year *int64 `form:"year" json:"year"`
}

// Kana Address.
type V2CoreAccountIdentityBusinessDetailsScriptAddressesKanaParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Kanji Address.
type V2CoreAccountIdentityBusinessDetailsScriptAddressesKanjiParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The business registration address of the business entity in non latin script.
type V2CoreAccountIdentityBusinessDetailsScriptAddressesParams struct {
	// Kana Address.
	Kana *V2CoreAccountIdentityBusinessDetailsScriptAddressesKanaParams `form:"kana" json:"kana,omitempty"`
	// Kanji Address.
	Kanji *V2CoreAccountIdentityBusinessDetailsScriptAddressesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Chinese name. The registered name can't exceed 32 characters.
type V2CoreAccountIdentityBusinessDetailsScriptNamesChineseParams struct {
	// Registered name of the business.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
}

// Kana name.
type V2CoreAccountIdentityBusinessDetailsScriptNamesKanaParams struct {
	// Registered name of the business.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
}

// Kanji name.
type V2CoreAccountIdentityBusinessDetailsScriptNamesKanjiParams struct {
	// Registered name of the business.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
}

// The business legal name in non latin script.
type V2CoreAccountIdentityBusinessDetailsScriptNamesParams struct {
	// Chinese name. The registered name can't exceed 32 characters.
	Chinese *V2CoreAccountIdentityBusinessDetailsScriptNamesChineseParams `form:"chinese" json:"chinese,omitempty"`
	// Kana name.
	Kana *V2CoreAccountIdentityBusinessDetailsScriptNamesKanaParams `form:"kana" json:"kana,omitempty"`
	// Kanji name.
	Kanji *V2CoreAccountIdentityBusinessDetailsScriptNamesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Information about the company or business.
type V2CoreAccountIdentityBusinessDetailsParams struct {
	// Additional addresses associated with the business.
	AdditionalAddresses []*V2CoreAccountIdentityBusinessDetailsAdditionalAddressParams `form:"additional_addresses" json:"additional_addresses,omitempty"`
	// The business registration address of the business entity.
	Address *V2CoreAccountIdentityBusinessDetailsAddressParams `form:"address" json:"address,omitempty"`
	// The business gross annual revenue for its preceding fiscal year.
	AnnualRevenue *V2CoreAccountIdentityBusinessDetailsAnnualRevenueParams `form:"annual_revenue" json:"annual_revenue,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *V2CoreAccountIdentityBusinessDetailsDocumentsParams `form:"documents" json:"documents,omitempty"`
	// Estimated maximum number of workers currently engaged by the business (including employees, contractors, and vendors).
	EstimatedWorkerCount *int64 `form:"estimated_worker_count" json:"estimated_worker_count,omitempty"`
	// The ID numbers of a business entity.
	IDNumbers []*V2CoreAccountIdentityBusinessDetailsIDNumberParams `form:"id_numbers" json:"id_numbers,omitempty"`
	// An estimate of the monthly revenue of the business.
	MonthlyEstimatedRevenue *V2CoreAccountIdentityBusinessDetailsMonthlyEstimatedRevenueParams `form:"monthly_estimated_revenue" json:"monthly_estimated_revenue,omitempty"`
	// The phone number of the Business Entity.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// The business legal name.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
	// When the business was incorporated or registered.
	RegistrationDate *V2CoreAccountIdentityBusinessDetailsRegistrationDateParams `form:"registration_date" json:"registration_date,omitempty"`
	// The business registration address of the business entity in non latin script.
	ScriptAddresses *V2CoreAccountIdentityBusinessDetailsScriptAddressesParams `form:"script_addresses" json:"script_addresses,omitempty"`
	// The business legal name in non latin script.
	ScriptNames *V2CoreAccountIdentityBusinessDetailsScriptNamesParams `form:"script_names" json:"script_names,omitempty"`
	// The category identifying the legal structure of the business.
	Structure *string `form:"structure" json:"structure,omitempty"`
}

// Additional addresses associated with the individual.
type V2CoreAccountIdentityIndividualAdditionalAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Purpose of additional address.
	Purpose *string `form:"purpose" json:"purpose"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Additional names (e.g. aliases) associated with the individual.
type V2CoreAccountIdentityIndividualAdditionalNameParams struct {
	// The person's full name.
	FullName *string `form:"full_name" json:"full_name,omitempty"`
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The purpose or type of the additional name.
	Purpose *string `form:"purpose" json:"purpose"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// The individual's residential address.
type V2CoreAccountIdentityIndividualAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The individual's date of birth.
type V2CoreAccountIdentityIndividualDateOfBirthParams struct {
	// The day of the birth.
	Day *int64 `form:"day" json:"day"`
	// The month of birth.
	Month *int64 `form:"month" json:"month"`
	// The year of birth.
	Year *int64 `form:"year" json:"year"`
}

// One or more documents that demonstrate proof that this person is authorized to represent the company.
type V2CoreAccountIdentityIndividualDocumentsCompanyAuthorizationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents showing the person's passport page with photo and personal data.
type V2CoreAccountIdentityIndividualDocumentsPassportParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
type V2CoreAccountIdentityIndividualDocumentsPrimaryVerificationFrontBackParams struct {
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the back of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the front of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// An identifying document showing the person's name, either a passport or local ID card.
type V2CoreAccountIdentityIndividualDocumentsPrimaryVerificationParams struct {
	// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
	FrontBack *V2CoreAccountIdentityIndividualDocumentsPrimaryVerificationFrontBackParams `form:"front_back" json:"front_back"`
	// The format of the verification document. Currently supports `front_back` only.
	Type *string `form:"type" json:"type"`
}

// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
type V2CoreAccountIdentityIndividualDocumentsSecondaryVerificationFrontBackParams struct {
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the back of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the front of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
type V2CoreAccountIdentityIndividualDocumentsSecondaryVerificationParams struct {
	// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
	FrontBack *V2CoreAccountIdentityIndividualDocumentsSecondaryVerificationFrontBackParams `form:"front_back" json:"front_back"`
	// The format of the verification document. Currently supports `front_back` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents showing the person's visa required for living in the country where they are residing.
type V2CoreAccountIdentityIndividualDocumentsVisaParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Documents that may be submitted to satisfy various informational requests.
type V2CoreAccountIdentityIndividualDocumentsParams struct {
	// One or more documents that demonstrate proof that this person is authorized to represent the company.
	CompanyAuthorization *V2CoreAccountIdentityIndividualDocumentsCompanyAuthorizationParams `form:"company_authorization" json:"company_authorization,omitempty"`
	// One or more documents showing the person's passport page with photo and personal data.
	Passport *V2CoreAccountIdentityIndividualDocumentsPassportParams `form:"passport" json:"passport,omitempty"`
	// An identifying document showing the person's name, either a passport or local ID card.
	PrimaryVerification *V2CoreAccountIdentityIndividualDocumentsPrimaryVerificationParams `form:"primary_verification" json:"primary_verification,omitempty"`
	// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
	SecondaryVerification *V2CoreAccountIdentityIndividualDocumentsSecondaryVerificationParams `form:"secondary_verification" json:"secondary_verification,omitempty"`
	// One or more documents showing the person's visa required for living in the country where they are residing.
	Visa *V2CoreAccountIdentityIndividualDocumentsVisaParams `form:"visa" json:"visa,omitempty"`
}

// The identification numbers (e.g., SSN) associated with the individual.
type V2CoreAccountIdentityIndividualIDNumberParams struct {
	// The ID number type of an individual.
	Type *string `form:"type" json:"type"`
	// The value of the ID number.
	Value *string `form:"value" json:"value"`
}

// The relationship that this individual has with the account's identity.
type V2CoreAccountIdentityIndividualRelationshipParams struct {
	// Whether the person is a director of the account's identity. Directors are typically members of the governing board of the company, or responsible for ensuring the company meets its regulatory obligations.
	Director *bool `form:"director" json:"director,omitempty"`
	// Whether the person has significant responsibility to control, manage, or direct the organization.
	Executive *bool `form:"executive" json:"executive,omitempty"`
	// Whether the person is an owner of the account's identity.
	Owner *bool `form:"owner" json:"owner,omitempty"`
	// The percent owned by the person of the account's legal entity.
	PercentOwnership *decimal.Decimal `form:"percent_ownership" json:"percent_ownership,omitempty"`
	// The person's title (e.g., CEO, Support Engineer).
	Title *string `form:"title" json:"title,omitempty"`
}

// Kana Address.
type V2CoreAccountIdentityIndividualScriptAddressesKanaParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Kanji Address.
type V2CoreAccountIdentityIndividualScriptAddressesKanjiParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The script addresses (e.g., non-Latin characters) associated with the individual.
type V2CoreAccountIdentityIndividualScriptAddressesParams struct {
	// Kana Address.
	Kana *V2CoreAccountIdentityIndividualScriptAddressesKanaParams `form:"kana" json:"kana,omitempty"`
	// Kanji Address.
	Kanji *V2CoreAccountIdentityIndividualScriptAddressesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Persons name in Chinese script. The surname and given name combined can't exceed 32 characters.
type V2CoreAccountIdentityIndividualScriptNamesChineseParams struct {
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// Persons name in kana script.
type V2CoreAccountIdentityIndividualScriptNamesKanaParams struct {
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// Persons name in kanji script.
type V2CoreAccountIdentityIndividualScriptNamesKanjiParams struct {
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// The individuals primary name in non latin script.
type V2CoreAccountIdentityIndividualScriptNamesParams struct {
	// Persons name in Chinese script. The surname and given name combined can't exceed 32 characters.
	Chinese *V2CoreAccountIdentityIndividualScriptNamesChineseParams `form:"chinese" json:"chinese,omitempty"`
	// Persons name in kana script.
	Kana *V2CoreAccountIdentityIndividualScriptNamesKanaParams `form:"kana" json:"kana,omitempty"`
	// Persons name in kanji script.
	Kanji *V2CoreAccountIdentityIndividualScriptNamesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Information about the person represented by the account.
type V2CoreAccountIdentityIndividualParams struct {
	// Additional addresses associated with the individual.
	AdditionalAddresses []*V2CoreAccountIdentityIndividualAdditionalAddressParams `form:"additional_addresses" json:"additional_addresses,omitempty"`
	// Additional names (e.g. aliases) associated with the individual.
	AdditionalNames []*V2CoreAccountIdentityIndividualAdditionalNameParams `form:"additional_names" json:"additional_names,omitempty"`
	// The individual's residential address.
	Address *V2CoreAccountIdentityIndividualAddressParams `form:"address" json:"address,omitempty"`
	// The individual's date of birth.
	DateOfBirth *V2CoreAccountIdentityIndividualDateOfBirthParams `form:"date_of_birth" json:"date_of_birth,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *V2CoreAccountIdentityIndividualDocumentsParams `form:"documents" json:"documents,omitempty"`
	// The individual's email address. Use `contact_email` as the primary contact email for this Account.
	Email *string `form:"email" json:"email,omitempty"`
	// The individual's first name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The identification numbers (e.g., SSN) associated with the individual.
	IDNumbers []*V2CoreAccountIdentityIndividualIDNumberParams `form:"id_numbers" json:"id_numbers,omitempty"`
	// The individual's gender (International regulations require either "male" or "female").
	LegalGender *string `form:"legal_gender" json:"legal_gender,omitempty"`
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]*string `form:"metadata" json:"metadata,omitempty"`
	// The countries where the individual is a national. Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Nationalities []*string `form:"nationalities" json:"nationalities,omitempty"`
	// The individual's phone number. You can include a country calling code prefixed with `+`,
	// for example `+12025550123`, or omit it, for example `2025550123`. Spaces, hyphens, periods,
	// and parentheses are optional and accepted. Numbers beginning with `+` are checked against
	// the numbering rules for their country calling code, including valid prefixes and number lengths.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// The individual's political exposure.
	PoliticalExposure *string `form:"political_exposure" json:"political_exposure,omitempty"`
	// The relationship that this individual has with the account's identity.
	Relationship *V2CoreAccountIdentityIndividualRelationshipParams `form:"relationship" json:"relationship,omitempty"`
	// The script addresses (e.g., non-Latin characters) associated with the individual.
	ScriptAddresses *V2CoreAccountIdentityIndividualScriptAddressesParams `form:"script_addresses" json:"script_addresses,omitempty"`
	// The individuals primary name in non latin script.
	ScriptNames *V2CoreAccountIdentityIndividualScriptNamesParams `form:"script_names" json:"script_names,omitempty"`
	// The individual's last name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2CoreAccountIdentityIndividualParams) AddMetadata(key string, value *string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]*string)
	}

	p.Metadata[key] = value
}

// Information about the company, individual, and business represented by the Account.
type V2CoreAccountIdentityParams struct {
	// Attestations from the identity's key people, e.g. owners, executives, directors, representatives.
	Attestations *V2CoreAccountIdentityAttestationsParams `form:"attestations" json:"attestations,omitempty"`
	// Information about the company or business.
	BusinessDetails *V2CoreAccountIdentityBusinessDetailsParams `form:"business_details" json:"business_details,omitempty"`
	// The country in which the account holder resides, or in which the business is legally established. This should be an [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country code.
	Country *string `form:"country" json:"country,omitempty"`
	// The entity type represented by the Account. Ensure this field is accurate before adding configurations that rely on identity information, as it determines which identity fields apply and how the Account is validated.
	EntityType *string `form:"entity_type" json:"entity_type,omitempty"`
	// Information about the individual represented by the Account. This property is `null` unless `entity_type` is set to `individual`.
	Individual *V2CoreAccountIdentityIndividualParams `form:"individual" json:"individual,omitempty"`
}

// Create an Account that represents a company, individual, or other entity that your business interacts with. Accounts contain identifying information about the entity, and configurations that store the features an account has access to. An account can be configured as any or all of the following configurations: Customer, Merchant and/or Recipient.
type V2CoreAccountParams struct {
	Params `form:"*"`
	// The account token generated by the account token API.
	AccountToken *string `form:"account_token" json:"account_token,omitempty"`
	// An Account Configuration which allows the Account to take on a key persona across Stripe products.
	Configuration *V2CoreAccountConfigurationParams `form:"configuration" json:"configuration,omitempty"`
	// The primary contact email address for the Account.
	ContactEmail *string `form:"contact_email" json:"contact_email,omitempty"`
	// The default contact phone for the Account.
	ContactPhone *string `form:"contact_phone" json:"contact_phone,omitempty"`
	// Specifies the account's Stripe-hosted Dashboard access. Available values depend on the configurations enabled for the account. Learn more about [configuring Dashboard access](https://docs.stripe.com/connect/accounts-v2/connected-account-configuration#set-dashboard-access).
	Dashboard *string `form:"dashboard" json:"dashboard,omitempty"`
	// Default values to be used on Account Configurations.
	Defaults *V2CoreAccountDefaultsParams `form:"defaults" json:"defaults,omitempty"`
	// A descriptive name for the Account. This name will be surfaced in the Stripe Dashboard and on any invoices sent to the Account.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
	// Information about the company, individual, and business represented by the Account.
	Identity *V2CoreAccountIdentityParams `form:"identity" json:"identity,omitempty"`
	// Additional fields to include in the response.
	Include []*string `form:"include" json:"include,omitempty"`
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]*string `form:"metadata" json:"metadata,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2CoreAccountParams) AddMetadata(key string, value *string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]*string)
	}

	p.Metadata[key] = value
}

// Details on the Account's acceptance of Crypto-specific terms of service.
type V2CoreAccountIdentityAttestationsTermsOfServiceCryptoMoneyManagerParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Details on the Account's acceptance of ZeroHash recipient-specific terms of service.
type V2CoreAccountIdentityAttestationsTermsOfServiceCryptoTransfersZerohashRecipientParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Removes access to the Account and its associated resources. Closed Accounts can no longer be operated on, but limited information can still be retrieved through the API in order to be able to track their history.
type V2CoreAccountCloseParams struct {
	Params `form:"*"`
	// Configurations on the Account to be closed. All configurations on the Account must be passed in for this request to succeed.
	AppliedConfigurations []*string `form:"applied_configurations" json:"applied_configurations,omitempty"`
}

// Rejects an Account and prevents it from operating across its configurations.
type V2CoreAccountRejectParams struct {
	Params `form:"*"`
	// Additional fields to include in the response.
	Include []*string `form:"include" json:"include,omitempty"`
	// Operations that remain unaffected by the rejection. Repeated requests replace the previous set; omitting this field clears any preserved operations.
	PreserveOperations []*string `form:"preserve_operations" json:"preserve_operations,omitempty"`
	// The reason for rejecting the Account. Repeated requests replace the previously recorded reason.
	Reason *string `form:"reason" json:"reason"`
}

// Reverses a platform rejection on an Account. Restrictions applied by Stripe or other risk controls remain in place.
type V2CoreAccountUnrejectParams struct {
	Params `form:"*"`
	// Additional fields to include in the response.
	Include []*string `form:"include" json:"include,omitempty"`
}

// Automatic indirect tax settings to be used when automatic tax calculation is enabled on the customer's invoices, subscriptions, checkout sessions, or payment links. Surfaces if automatic tax calculation is possible given the current customer location information.
type V2CoreAccountCreateConfigurationCustomerAutomaticIndirectTaxParams struct {
	// Describes the customer's tax exemption status, which is `none`, `exempt`, or `reverse`. When set to reverse, invoice and receipt PDFs include the following text: "Reverse charge".
	Exempt *string `form:"exempt" json:"exempt,omitempty"`
	// A recent IP address of the customer used for tax reporting and tax location inference.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// The data source used to identify the customer's tax location - defaults to `identity_address`. Will only be used for automatic tax calculation on the customer's Invoices and Subscriptions. This behavior is now deprecated for new users.
	LocationSource *string `form:"location_source" json:"location_source,omitempty"`
}

// The list of up to 4 default custom fields to be displayed on invoices for this customer.
type V2CoreAccountCreateConfigurationCustomerBillingInvoiceCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters. When updating, pass an empty string to remove previously-defined values.
	Value *string `form:"value" json:"value"`
}

// Default invoice PDF rendering options.
type V2CoreAccountCreateConfigurationCustomerBillingInvoiceRenderingParams struct {
	// Indicates whether displayed line item prices and amounts on invoice PDFs include inclusive tax amounts. Must be either `include_inclusive_tax` or `exclude_tax`.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// ID of the invoice rendering template to use for future invoices.
	Template *string `form:"template" json:"template,omitempty"`
}

// Default invoice settings for the customer account.
type V2CoreAccountCreateConfigurationCustomerBillingInvoiceParams struct {
	// The list of up to 4 default custom fields to be displayed on invoices for this customer.
	CustomFields []*V2CoreAccountCreateConfigurationCustomerBillingInvoiceCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// Default invoice footer.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Sequence number to use on the customer account's next invoice. Defaults to 1.
	NextSequence *int64 `form:"next_sequence" json:"next_sequence,omitempty"`
	// Prefix used to generate unique invoice numbers. Must be 3-12 uppercase letters or numbers.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
	// Default invoice PDF rendering options.
	Rendering *V2CoreAccountCreateConfigurationCustomerBillingInvoiceRenderingParams `form:"rendering" json:"rendering,omitempty"`
}

// Billing settings - default settings used for this customer in Billing flows such as Invoices and Subscriptions.
type V2CoreAccountCreateConfigurationCustomerBillingParams struct {
	// Default invoice settings for the customer account.
	Invoice *V2CoreAccountCreateConfigurationCustomerBillingInvoiceParams `form:"invoice" json:"invoice,omitempty"`
}

// Generates requirements for enabling automatic indirect tax calculation on this customer's invoices or subscriptions. Recommended to request this capability if planning to enable automatic tax calculation on this customer's invoices or subscriptions.
type V2CoreAccountCreateConfigurationCustomerCapabilitiesAutomaticIndirectTaxParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Capabilities that have been requested on the Customer Configuration.
type V2CoreAccountCreateConfigurationCustomerCapabilitiesParams struct {
	// Generates requirements for enabling automatic indirect tax calculation on this customer's invoices or subscriptions. Recommended to request this capability if planning to enable automatic tax calculation on this customer's invoices or subscriptions.
	AutomaticIndirectTax *V2CoreAccountCreateConfigurationCustomerCapabilitiesAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
}

// The customer's shipping information. Appears on invoices emailed to this customer.
type V2CoreAccountCreateConfigurationCustomerShippingParams struct {
	// Customer shipping address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Customer name.
	Name *string `form:"name" json:"name,omitempty"`
	// Customer phone (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// The Customer Configuration allows the Account to be used in inbound payment flows (i.e. customer-facing payment and billing flows).
type V2CoreAccountCreateConfigurationCustomerParams struct {
	// Automatic indirect tax settings to be used when automatic tax calculation is enabled on the customer's invoices, subscriptions, checkout sessions, or payment links. Surfaces if automatic tax calculation is possible given the current customer location information.
	AutomaticIndirectTax *V2CoreAccountCreateConfigurationCustomerAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
	// Billing settings - default settings used for this customer in Billing flows such as Invoices and Subscriptions.
	Billing *V2CoreAccountCreateConfigurationCustomerBillingParams `form:"billing" json:"billing,omitempty"`
	// Capabilities that have been requested on the Customer Configuration.
	Capabilities *V2CoreAccountCreateConfigurationCustomerCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
	// The customer's shipping information. Appears on invoices emailed to this customer.
	Shipping *V2CoreAccountCreateConfigurationCustomerShippingParams `form:"shipping" json:"shipping,omitempty"`
	// ID of the test clock to attach to the customer. Can only be set on testmode Accounts, and when the Customer Configuration is first set on an Account.
	TestClock *string `form:"test_clock" json:"test_clock,omitempty"`
}

// Settings used for Bacs debit payments.
type V2CoreAccountCreateConfigurationMerchantBACSDebitPaymentsParams struct {
	// Display name for Bacs Direct Debit payments.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
}

// Settings used to apply the merchant's branding to email receipts, invoices, Checkout, and other products.
type V2CoreAccountCreateConfigurationMerchantBrandingParams struct {
	// ID of a [file upload](https://docs.stripe.com/api/files/create): An icon for the merchant. Must be square and at least 128px x 128px.
	Icon *string `form:"icon" json:"icon,omitempty"`
	// ID of a [file upload](https://docs.stripe.com/api/files/create): A logo for the merchant that will be used in Checkout instead of the icon and without the merchant's name next to it if provided. Must be at least 128px x 128px.
	Logo *string `form:"logo" json:"logo,omitempty"`
	// A CSS hex color value representing the primary branding color for the merchant.
	PrimaryColor *string `form:"primary_color" json:"primary_color,omitempty"`
	// A CSS hex color value representing the secondary branding color for the merchant.
	SecondaryColor *string `form:"secondary_color" json:"secondary_color,omitempty"`
}

// Allow the merchant to process ACH debit payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesACHDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process ACSS debit payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesACSSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Affirm payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesAffirmPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Afterpay/Clearpay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesAfterpayClearpayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Alma payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesAlmaPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Amazon Pay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesAmazonPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Australian BECS Direct Debit payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesAUBECSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to be a "tax-only" merchant, enabling a reduced set of KYC requirements strictly focused on enabling Stripe Tax.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesAutomaticIndirectTaxParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process BACS Direct Debit payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesBACSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Bancontact payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesBancontactPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Billie payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesBilliePaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process BLIK payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesBLIKPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process recurring BLIK payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesBLIKRecurringPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Boleto payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesBoletoPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to collect card payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesCardPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Cartes Bancaires payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesCartesBancairesPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Cash App payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesCashAppPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process EPS payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesEPSPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process FPX payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesFPXPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process UK bank transfer payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesGBBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process GrabPay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesGrabpayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process iDEAL payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesIDEALPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process JCB card payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesJCBPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Japanese bank transfer payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesJPBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Kakao Pay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesKakaoPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Klarna payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesKlarnaPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Konbini convenience store payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesKonbiniPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Korean card payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesKrCardPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Link payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesLinkPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process MB WAY payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesMbWayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process MobilePay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesMobilepayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Multibanco payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesMultibancoPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Mexican bank transfer payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesMXBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Naver Pay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesNaverPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process New Zealand BECS Direct Debit payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesNzBankAccountBECSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process OXXO payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesOXXOPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Przelewy24 (P24) payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesP24PaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Pay by Bank payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesPayByBankPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process PAYCO payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesPaycoPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process PayNow payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesPayNowPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process PayPay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesPaypayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Pix payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesPixPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process PromptPay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesPromptPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Revolut Pay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesRevolutPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Samsung Pay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesSamsungPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Satispay payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesSatispayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process SEPA bank transfer payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesSEPABankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process SEPA Direct Debit payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesSEPADebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process SeQura payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesSequraPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Sunbit payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesSunbitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Swish payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesSwishPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process TWINT payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesTWINTPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process US bank transfer payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesUSBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Wero payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesWeroPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Allow the merchant to process Zip payments.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesZipPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Capabilities to request on the Merchant Configuration.
type V2CoreAccountCreateConfigurationMerchantCapabilitiesParams struct {
	// Allow the merchant to process ACH debit payments.
	ACHDebitPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesACHDebitPaymentsParams `form:"ach_debit_payments" json:"ach_debit_payments,omitempty"`
	// Allow the merchant to process ACSS debit payments.
	ACSSDebitPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesACSSDebitPaymentsParams `form:"acss_debit_payments" json:"acss_debit_payments,omitempty"`
	// Allow the merchant to process Affirm payments.
	AffirmPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesAffirmPaymentsParams `form:"affirm_payments" json:"affirm_payments,omitempty"`
	// Allow the merchant to process Afterpay/Clearpay payments.
	AfterpayClearpayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesAfterpayClearpayPaymentsParams `form:"afterpay_clearpay_payments" json:"afterpay_clearpay_payments,omitempty"`
	// Allow the merchant to process Alma payments.
	AlmaPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesAlmaPaymentsParams `form:"alma_payments" json:"alma_payments,omitempty"`
	// Allow the merchant to process Amazon Pay payments.
	AmazonPayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesAmazonPayPaymentsParams `form:"amazon_pay_payments" json:"amazon_pay_payments,omitempty"`
	// Allow the merchant to process Australian BECS Direct Debit payments.
	AUBECSDebitPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesAUBECSDebitPaymentsParams `form:"au_becs_debit_payments" json:"au_becs_debit_payments,omitempty"`
	// Allow the merchant to be a "tax-only" merchant, enabling a reduced set of KYC requirements strictly focused on enabling Stripe Tax.
	AutomaticIndirectTax *V2CoreAccountCreateConfigurationMerchantCapabilitiesAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
	// Allow the merchant to process BACS Direct Debit payments.
	BACSDebitPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// Allow the merchant to process Bancontact payments.
	BancontactPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesBancontactPaymentsParams `form:"bancontact_payments" json:"bancontact_payments,omitempty"`
	// Allow the merchant to process Billie payments.
	BilliePayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesBilliePaymentsParams `form:"billie_payments" json:"billie_payments,omitempty"`
	// Allow the merchant to process BLIK payments.
	BLIKPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesBLIKPaymentsParams `form:"blik_payments" json:"blik_payments,omitempty"`
	// Allow the merchant to process recurring BLIK payments.
	BLIKRecurringPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesBLIKRecurringPaymentsParams `form:"blik_recurring_payments" json:"blik_recurring_payments,omitempty"`
	// Allow the merchant to process Boleto payments.
	BoletoPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesBoletoPaymentsParams `form:"boleto_payments" json:"boleto_payments,omitempty"`
	// Allow the merchant to collect card payments.
	CardPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// Allow the merchant to process Cartes Bancaires payments.
	CartesBancairesPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesCartesBancairesPaymentsParams `form:"cartes_bancaires_payments" json:"cartes_bancaires_payments,omitempty"`
	// Allow the merchant to process Cash App payments.
	CashAppPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesCashAppPaymentsParams `form:"cashapp_payments" json:"cashapp_payments,omitempty"`
	// Allow the merchant to process EPS payments.
	EPSPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesEPSPaymentsParams `form:"eps_payments" json:"eps_payments,omitempty"`
	// Allow the merchant to process FPX payments.
	FPXPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesFPXPaymentsParams `form:"fpx_payments" json:"fpx_payments,omitempty"`
	// Allow the merchant to process UK bank transfer payments.
	GBBankTransferPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesGBBankTransferPaymentsParams `form:"gb_bank_transfer_payments" json:"gb_bank_transfer_payments,omitempty"`
	// Allow the merchant to process GrabPay payments.
	GrabpayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesGrabpayPaymentsParams `form:"grabpay_payments" json:"grabpay_payments,omitempty"`
	// Allow the merchant to process iDEAL payments.
	IDEALPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesIDEALPaymentsParams `form:"ideal_payments" json:"ideal_payments,omitempty"`
	// Allow the merchant to process JCB card payments.
	JCBPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesJCBPaymentsParams `form:"jcb_payments" json:"jcb_payments,omitempty"`
	// Allow the merchant to process Japanese bank transfer payments.
	JPBankTransferPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesJPBankTransferPaymentsParams `form:"jp_bank_transfer_payments" json:"jp_bank_transfer_payments,omitempty"`
	// Allow the merchant to process Kakao Pay payments.
	KakaoPayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesKakaoPayPaymentsParams `form:"kakao_pay_payments" json:"kakao_pay_payments,omitempty"`
	// Allow the merchant to process Klarna payments.
	KlarnaPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesKlarnaPaymentsParams `form:"klarna_payments" json:"klarna_payments,omitempty"`
	// Allow the merchant to process Konbini convenience store payments.
	KonbiniPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesKonbiniPaymentsParams `form:"konbini_payments" json:"konbini_payments,omitempty"`
	// Allow the merchant to process Korean card payments.
	KrCardPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesKrCardPaymentsParams `form:"kr_card_payments" json:"kr_card_payments,omitempty"`
	// Allow the merchant to process Link payments.
	LinkPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesLinkPaymentsParams `form:"link_payments" json:"link_payments,omitempty"`
	// Allow the merchant to process MB WAY payments.
	MbWayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesMbWayPaymentsParams `form:"mb_way_payments" json:"mb_way_payments,omitempty"`
	// Allow the merchant to process MobilePay payments.
	MobilepayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesMobilepayPaymentsParams `form:"mobilepay_payments" json:"mobilepay_payments,omitempty"`
	// Allow the merchant to process Multibanco payments.
	MultibancoPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesMultibancoPaymentsParams `form:"multibanco_payments" json:"multibanco_payments,omitempty"`
	// Allow the merchant to process Mexican bank transfer payments.
	MXBankTransferPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesMXBankTransferPaymentsParams `form:"mx_bank_transfer_payments" json:"mx_bank_transfer_payments,omitempty"`
	// Allow the merchant to process Naver Pay payments.
	NaverPayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesNaverPayPaymentsParams `form:"naver_pay_payments" json:"naver_pay_payments,omitempty"`
	// Allow the merchant to process New Zealand BECS Direct Debit payments.
	NzBankAccountBECSDebitPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesNzBankAccountBECSDebitPaymentsParams `form:"nz_bank_account_becs_debit_payments" json:"nz_bank_account_becs_debit_payments,omitempty"`
	// Allow the merchant to process OXXO payments.
	OXXOPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesOXXOPaymentsParams `form:"oxxo_payments" json:"oxxo_payments,omitempty"`
	// Allow the merchant to process Przelewy24 (P24) payments.
	P24Payments *V2CoreAccountCreateConfigurationMerchantCapabilitiesP24PaymentsParams `form:"p24_payments" json:"p24_payments,omitempty"`
	// Allow the merchant to process Pay by Bank payments.
	PayByBankPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesPayByBankPaymentsParams `form:"pay_by_bank_payments" json:"pay_by_bank_payments,omitempty"`
	// Allow the merchant to process PAYCO payments.
	PaycoPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesPaycoPaymentsParams `form:"payco_payments" json:"payco_payments,omitempty"`
	// Allow the merchant to process PayNow payments.
	PayNowPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesPayNowPaymentsParams `form:"paynow_payments" json:"paynow_payments,omitempty"`
	// Allow the merchant to process PayPay payments.
	PaypayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// Allow the merchant to process Pix payments.
	PixPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesPixPaymentsParams `form:"pix_payments" json:"pix_payments,omitempty"`
	// Allow the merchant to process PromptPay payments.
	PromptPayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesPromptPayPaymentsParams `form:"promptpay_payments" json:"promptpay_payments,omitempty"`
	// Allow the merchant to process Revolut Pay payments.
	RevolutPayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesRevolutPayPaymentsParams `form:"revolut_pay_payments" json:"revolut_pay_payments,omitempty"`
	// Allow the merchant to process Samsung Pay payments.
	SamsungPayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesSamsungPayPaymentsParams `form:"samsung_pay_payments" json:"samsung_pay_payments,omitempty"`
	// Allow the merchant to process Satispay payments.
	SatispayPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesSatispayPaymentsParams `form:"satispay_payments" json:"satispay_payments,omitempty"`
	// Allow the merchant to process SEPA bank transfer payments.
	SEPABankTransferPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesSEPABankTransferPaymentsParams `form:"sepa_bank_transfer_payments" json:"sepa_bank_transfer_payments,omitempty"`
	// Allow the merchant to process SEPA Direct Debit payments.
	SEPADebitPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// Allow the merchant to process SeQura payments.
	SequraPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesSequraPaymentsParams `form:"sequra_payments" json:"sequra_payments,omitempty"`
	// Allow the merchant to process Sunbit payments.
	SunbitPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesSunbitPaymentsParams `form:"sunbit_payments" json:"sunbit_payments,omitempty"`
	// Allow the merchant to process Swish payments.
	SwishPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesSwishPaymentsParams `form:"swish_payments" json:"swish_payments,omitempty"`
	// Allow the merchant to process TWINT payments.
	TWINTPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesTWINTPaymentsParams `form:"twint_payments" json:"twint_payments,omitempty"`
	// Allow the merchant to process US bank transfer payments.
	USBankTransferPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesUSBankTransferPaymentsParams `form:"us_bank_transfer_payments" json:"us_bank_transfer_payments,omitempty"`
	// Allow the merchant to process Wero payments.
	WeroPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesWeroPaymentsParams `form:"wero_payments" json:"wero_payments,omitempty"`
	// Allow the merchant to process Zip payments.
	ZipPayments *V2CoreAccountCreateConfigurationMerchantCapabilitiesZipPaymentsParams `form:"zip_payments" json:"zip_payments,omitempty"`
}

// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
type V2CoreAccountCreateConfigurationMerchantCardPaymentsDeclineOnParams struct {
	// Whether Stripe automatically declines charges with an incorrect ZIP or postal code. This setting only applies when a ZIP or postal code is provided and they fail bank verification.
	AVSFailure *bool `form:"avs_failure" json:"avs_failure,omitempty"`
	// Whether Stripe automatically declines charges with an incorrect CVC. This setting only applies when a CVC is provided and it fails bank verification.
	CVCFailure *bool `form:"cvc_failure" json:"cvc_failure,omitempty"`
}

// Card payments settings.
type V2CoreAccountCreateConfigurationMerchantCardPaymentsParams struct {
	// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
	DeclineOn *V2CoreAccountCreateConfigurationMerchantCardPaymentsDeclineOnParams `form:"decline_on" json:"decline_on,omitempty"`
}

// Support hours for Konbini payments.
type V2CoreAccountCreateConfigurationMerchantKonbiniPaymentsSupportHoursParams struct {
	// Support hours end time (JST time of day) for in `HH:MM` format.
	EndTime *string `form:"end_time" json:"end_time,omitempty"`
	// Support hours start time (JST time of day) for in `HH:MM` format.
	StartTime *string `form:"start_time" json:"start_time,omitempty"`
}

// Support for Konbini payments.
type V2CoreAccountCreateConfigurationMerchantKonbiniPaymentsSupportParams struct {
	// Support email address for Konbini payments.
	Email *string `form:"email" json:"email,omitempty"`
	// Support hours for Konbini payments.
	Hours *V2CoreAccountCreateConfigurationMerchantKonbiniPaymentsSupportHoursParams `form:"hours" json:"hours,omitempty"`
	// Support phone number for Konbini payments.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Settings specific to Konbini payments on the account.
type V2CoreAccountCreateConfigurationMerchantKonbiniPaymentsParams struct {
	// Information provided to support the onboarding process for Konbini payments.
	AdditionalMaterial *string `form:"additional_material" json:"additional_material,omitempty"`
	// Support for Konbini payments.
	Support *V2CoreAccountCreateConfigurationMerchantKonbiniPaymentsSupportParams `form:"support" json:"support,omitempty"`
}

// Additional information about the business's website when it's accessible.
type V2CoreAccountCreateConfigurationMerchantPaypayPaymentsSiteAccessibleParams struct{}

// Additional information about the business's website when it's in development.
type V2CoreAccountCreateConfigurationMerchantPaypayPaymentsSiteInDevelopmentParams struct {
	// The password needed to access the business's website.
	Password *string `form:"password" json:"password,omitempty"`
	// The username needed to access the business's website.
	Username *string `form:"username" json:"username,omitempty"`
}

// Additional information about the business's website when it has restricted access.
type V2CoreAccountCreateConfigurationMerchantPaypayPaymentsSiteRestrictedParams struct {
	// The file explaining the payment flow for the business.
	PaymentFlowFile *string `form:"payment_flow_file" json:"payment_flow_file,omitempty"`
}

// The business's website for PayPay payments.
type V2CoreAccountCreateConfigurationMerchantPaypayPaymentsSiteParams struct {
	// Additional information about the business's website when it's accessible.
	Accessible *V2CoreAccountCreateConfigurationMerchantPaypayPaymentsSiteAccessibleParams `form:"accessible" json:"accessible,omitempty"`
	// Additional information about the business's website when it's in development.
	InDevelopment *V2CoreAccountCreateConfigurationMerchantPaypayPaymentsSiteInDevelopmentParams `form:"in_development" json:"in_development,omitempty"`
	// Additional information about the business's website when it has restricted access.
	Restricted *V2CoreAccountCreateConfigurationMerchantPaypayPaymentsSiteRestrictedParams `form:"restricted" json:"restricted,omitempty"`
	// The status of the business's website.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for PayPay payments.
type V2CoreAccountCreateConfigurationMerchantPaypayPaymentsParams struct {
	// Additional files supporting PayPay payments configuration.
	AdditionalFiles []*string `form:"additional_files" json:"additional_files"`
	// The type of goods sold by the merchant for PayPay payments.
	GoodsType *string `form:"goods_type" json:"goods_type,omitempty"`
	// The business's website for PayPay payments.
	Site *V2CoreAccountCreateConfigurationMerchantPaypayPaymentsSiteParams `form:"site" json:"site,omitempty"`
	// URL to the Specified Commercial Transactions Act page for PayPay payments.
	SpecifiedCommercialTransactionsActURL *string `form:"specified_commercial_transactions_act_url" json:"specified_commercial_transactions_act_url,omitempty"`
}

// The Kana variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
type V2CoreAccountCreateConfigurationMerchantScriptStatementDescriptorKanaParams struct {
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a statement_descriptor_prefix, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the statement_descriptor text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Descriptor *string `form:"descriptor" json:"descriptor,omitempty"`
	// Default text that appears on statements for card charges outside of Japan, prefixing any dynamic statement_descriptor_suffix specified on the charge. To maximize space for the dynamic part of the descriptor, keep this text short. If you don't specify this value, statement_descriptor is used as the prefix. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
}

// The Kanji variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
type V2CoreAccountCreateConfigurationMerchantScriptStatementDescriptorKanjiParams struct {
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a statement_descriptor_prefix, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the statement_descriptor text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Descriptor *string `form:"descriptor" json:"descriptor,omitempty"`
	// Default text that appears on statements for card charges outside of Japan, prefixing any dynamic statement_descriptor_suffix specified on the charge. To maximize space for the dynamic part of the descriptor, keep this text short. If you don't specify this value, statement_descriptor is used as the prefix. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
}

// Settings for the default text that appears on statements for language variations.
type V2CoreAccountCreateConfigurationMerchantScriptStatementDescriptorParams struct {
	// The Kana variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	Kana *V2CoreAccountCreateConfigurationMerchantScriptStatementDescriptorKanaParams `form:"kana" json:"kana,omitempty"`
	// The Kanji variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	Kanji *V2CoreAccountCreateConfigurationMerchantScriptStatementDescriptorKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Settings used for SEPA Direct Debit payments.
type V2CoreAccountCreateConfigurationMerchantSEPADebitPaymentsParams struct {
	// Creditor ID for SEPA Direct Debit payments.
	CreditorID *string `form:"creditor_id" json:"creditor_id,omitempty"`
}

// Settings for Smart Disputes auto_respond.
type V2CoreAccountCreateConfigurationMerchantSmartDisputesAutoRespondParams struct {
	// The preference for Smart Disputes auto-respond.
	Preference *string `form:"preference" json:"preference,omitempty"`
}

// Settings used for Smart Disputes.
type V2CoreAccountCreateConfigurationMerchantSmartDisputesParams struct {
	// Settings for Smart Disputes auto_respond.
	AutoRespond *V2CoreAccountCreateConfigurationMerchantSmartDisputesAutoRespondParams `form:"auto_respond" json:"auto_respond,omitempty"`
}

// Statement descriptor.
type V2CoreAccountCreateConfigurationMerchantStatementDescriptorParams struct {
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a statement_descriptor_prefix, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the statement_descriptor text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Descriptor *string `form:"descriptor" json:"descriptor,omitempty"`
	// Default text that appears on statements for card charges outside of Japan, prefixing any dynamic statement_descriptor_suffix specified on the charge. To maximize space for the dynamic part of the descriptor, keep this text short. If you don't specify this value, statement_descriptor is used as the prefix. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
}

// A publicly available mailing address for sending support issues to.
type V2CoreAccountCreateConfigurationMerchantSupportAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Publicly available contact information for sending support issues to.
type V2CoreAccountCreateConfigurationMerchantSupportParams struct {
	// A publicly available mailing address for sending support issues to.
	Address *V2CoreAccountCreateConfigurationMerchantSupportAddressParams `form:"address" json:"address,omitempty"`
	// A publicly available email address for sending support issues to.
	Email *string `form:"email" json:"email,omitempty"`
	// A publicly available phone number to call with support issues.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// A publicly available website for handling support issues.
	URL *string `form:"url" json:"url,omitempty"`
}

// Enables the Account to act as a connected account and collect payments facilitated by a Connect platform. You must onboard your platform to Connect before you can add this configuration to your connected accounts. Utilize this configuration when the Account will be the Merchant of Record, like with Direct charges or Destination Charges with on_behalf_of set.
type V2CoreAccountCreateConfigurationMerchantParams struct {
	// Settings used for Bacs debit payments.
	BACSDebitPayments *V2CoreAccountCreateConfigurationMerchantBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// Settings used to apply the merchant's branding to email receipts, invoices, Checkout, and other products.
	Branding *V2CoreAccountCreateConfigurationMerchantBrandingParams `form:"branding" json:"branding,omitempty"`
	// Capabilities to request on the Merchant Configuration.
	Capabilities *V2CoreAccountCreateConfigurationMerchantCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
	// Card payments settings.
	CardPayments *V2CoreAccountCreateConfigurationMerchantCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// Settings specific to Konbini payments on the account.
	KonbiniPayments *V2CoreAccountCreateConfigurationMerchantKonbiniPaymentsParams `form:"konbini_payments" json:"konbini_payments,omitempty"`
	// The Merchant Category Code (MCC) for the Merchant Configuration. MCCs classify businesses based on the goods or services they provide.
	MCC *string `form:"mcc" json:"mcc,omitempty"`
	// Settings for PayPay payments.
	PaypayPayments *V2CoreAccountCreateConfigurationMerchantPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// Settings for the default text that appears on statements for language variations.
	ScriptStatementDescriptor *V2CoreAccountCreateConfigurationMerchantScriptStatementDescriptorParams `form:"script_statement_descriptor" json:"script_statement_descriptor,omitempty"`
	// Settings used for SEPA Direct Debit payments.
	SEPADebitPayments *V2CoreAccountCreateConfigurationMerchantSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// Settings used for Smart Disputes.
	SmartDisputes *V2CoreAccountCreateConfigurationMerchantSmartDisputesParams `form:"smart_disputes" json:"smart_disputes,omitempty"`
	// Statement descriptor.
	StatementDescriptor *V2CoreAccountCreateConfigurationMerchantStatementDescriptorParams `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Publicly available contact information for sending support issues to.
	Support *V2CoreAccountCreateConfigurationMerchantSupportParams `form:"support" json:"support,omitempty"`
}

// Can receive business storage-type funds on Stripe in AUD.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundAUDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can receive business storage-type funds on Stripe in CAD.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundCADParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can receive business storage-type funds on Stripe in DKK.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundDKKParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can receive business storage-type funds on Stripe in EUR.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundEURParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can receive business storage-type funds on Stripe in GBP.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundGBPParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can receive business storage-type funds on Stripe in USD.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundUSDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can receive business storage-type funds on Stripe.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundParams struct {
	// Can receive business storage-type funds on Stripe in AUD.
	AUD *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundAUDParams `form:"aud" json:"aud,omitempty"`
	// Can receive business storage-type funds on Stripe in CAD.
	CAD *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundCADParams `form:"cad" json:"cad,omitempty"`
	// Can receive business storage-type funds on Stripe in DKK.
	DKK *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundDKKParams `form:"dkk" json:"dkk,omitempty"`
	// Can receive business storage-type funds on Stripe in EUR.
	EUR *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundEURParams `form:"eur" json:"eur,omitempty"`
	// Can receive business storage-type funds on Stripe in GBP.
	GBP *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundGBPParams `form:"gbp" json:"gbp,omitempty"`
	// Can receive business storage-type funds on Stripe in USD.
	USD *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundUSDParams `form:"usd" json:"usd,omitempty"`
}

// Can send business storage-type funds on Stripe in AUD.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundAUDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send business storage-type funds on Stripe in CAD.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundCADParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send business storage-type funds on Stripe in DKK.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundDKKParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send business storage-type funds on Stripe in EUR.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundEURParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send business storage-type funds on Stripe in GBP.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundGBPParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send business storage-type funds on Stripe in USD.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundUSDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send business storage-type funds on Stripe.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundParams struct {
	// Can send business storage-type funds on Stripe in AUD.
	AUD *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundAUDParams `form:"aud" json:"aud,omitempty"`
	// Can send business storage-type funds on Stripe in CAD.
	CAD *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundCADParams `form:"cad" json:"cad,omitempty"`
	// Can send business storage-type funds on Stripe in DKK.
	DKK *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundDKKParams `form:"dkk" json:"dkk,omitempty"`
	// Can send business storage-type funds on Stripe in EUR.
	EUR *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundEURParams `form:"eur" json:"eur,omitempty"`
	// Can send business storage-type funds on Stripe in GBP.
	GBP *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundGBPParams `form:"gbp" json:"gbp,omitempty"`
	// Can send business storage-type funds on Stripe in USD.
	USD *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundUSDParams `form:"usd" json:"usd,omitempty"`
}

// Can send or receive business storage-type funds on Stripe.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageParams struct {
	// Can receive business storage-type funds on Stripe.
	Inbound *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundParams `form:"inbound" json:"inbound,omitempty"`
	// Can send business storage-type funds on Stripe.
	Outbound *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundParams `form:"outbound" json:"outbound,omitempty"`
}

// Can pull funds from an external bank account owned by yourself to a FinancialAccount.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesInboundTransfersBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can pull funds from an external source, owned by yourself, to a FinancialAccount.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesInboundTransfersParams struct {
	// Can pull funds from an external bank account owned by yourself to a FinancialAccount.
	BankAccounts *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesInboundTransfersBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
}

// Can send funds from a FinancialAccount to a bank account owned by someone else.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundPaymentsBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send funds from a FinancialAccount to a debit card owned by someone else.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundPaymentsCardsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send funds from a FinancialAccount to another FinancialAccount owned by someone else.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundPaymentsFinancialAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send funds from a FinancialAccount to a destination owned by someone else.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundPaymentsParams struct {
	// Can send funds from a FinancialAccount to a bank account owned by someone else.
	BankAccounts *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundPaymentsBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
	// Can send funds from a FinancialAccount to a debit card owned by someone else.
	Cards *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundPaymentsCardsParams `form:"cards" json:"cards,omitempty"`
	// Can send funds from a FinancialAccount to another FinancialAccount owned by someone else.
	FinancialAccounts *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundPaymentsFinancialAccountsParams `form:"financial_accounts" json:"financial_accounts,omitempty"`
}

// Can send funds from a FinancialAccount to a bank account owned by yourself.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundTransfersBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send funds from a FinancialAccount to another FinancialAccount owned by yourself.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundTransfersFinancialAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can send funds from a FinancialAccount to a destination owned by yourself.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundTransfersParams struct {
	// Can send funds from a FinancialAccount to a bank account owned by yourself.
	BankAccounts *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundTransfersBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
	// Can send funds from a FinancialAccount to another FinancialAccount owned by yourself.
	FinancialAccounts *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundTransfersFinancialAccountsParams `form:"financial_accounts" json:"financial_accounts,omitempty"`
}

// Can receive funds on a bank-account-like financial address (VBAN) to credit a FinancialAccount.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesReceivedCreditsBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can receive funds into a FinancialAccount.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesReceivedCreditsParams struct {
	// Can receive funds on a bank-account-like financial address (VBAN) to credit a FinancialAccount.
	BankAccounts *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesReceivedCreditsBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
}

// Can receive debits to a FinancialAccount from a bank account.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesReceivedDebitsBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Can receive debits to a FinancialAccount.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesReceivedDebitsParams struct {
	// Can receive debits to a FinancialAccount from a bank account.
	BankAccounts *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesReceivedDebitsBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
}

// Capabilities to request on the Money Manager Configuration.
type V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesParams struct {
	// Can send or receive business storage-type funds on Stripe.
	BusinessStorage *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesBusinessStorageParams `form:"business_storage" json:"business_storage,omitempty"`
	// Can pull funds from an external source, owned by yourself, to a FinancialAccount.
	InboundTransfers *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesInboundTransfersParams `form:"inbound_transfers" json:"inbound_transfers,omitempty"`
	// Can send funds from a FinancialAccount to a destination owned by someone else.
	OutboundPayments *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundPaymentsParams `form:"outbound_payments" json:"outbound_payments,omitempty"`
	// Can send funds from a FinancialAccount to a destination owned by yourself.
	OutboundTransfers *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesOutboundTransfersParams `form:"outbound_transfers" json:"outbound_transfers,omitempty"`
	// Can receive funds into a FinancialAccount.
	ReceivedCredits *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesReceivedCreditsParams `form:"received_credits" json:"received_credits,omitempty"`
	// Can receive debits to a FinancialAccount.
	ReceivedDebits *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesReceivedDebitsParams `form:"received_debits" json:"received_debits,omitempty"`
}

// The Money Manager Configuration allows the Account to store and move funds using FinancialAccounts.
type V2CoreAccountCreateConfigurationMoneyManagerParams struct {
	// Capabilities to request on the Money Manager Configuration.
	Capabilities *V2CoreAccountCreateConfigurationMoneyManagerCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over ACH rails.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsACHParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over Fedwire or CHIPS.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsFedwireParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over FPS rails.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsFPSParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over local networks.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsLocalParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over RTP rails.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsRTPParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA rails.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsSEPAParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA instant (real time) rails.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsSEPAInstantParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over SWIFT.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsSwiftParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Capabilities that enable OutboundPayments to a bank account linked to this Account.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsParams struct {
	// Enables this Account to receive OutboundPayments to linked bank accounts over ACH rails.
	ACH *V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsACHParams `form:"ach" json:"ach,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over Fedwire or CHIPS.
	Fedwire *V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsFedwireParams `form:"fedwire" json:"fedwire,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over FPS rails.
	FPS *V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsFPSParams `form:"fps" json:"fps,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over local networks.
	Local *V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsLocalParams `form:"local" json:"local,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over RTP rails.
	RTP *V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsRTPParams `form:"rtp" json:"rtp,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA rails.
	SEPA *V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsSEPAParams `form:"sepa" json:"sepa,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA instant (real time) rails.
	SEPAInstant *V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsSEPAInstantParams `form:"sepa_instant" json:"sepa_instant,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over SWIFT.
	Swift *V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsSwiftParams `form:"swift" json:"swift,omitempty"`
}

// Capabilities that enable OutboundPayments to a card linked to this Account.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesCardsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Capabilities that enable OutboundPayments to a crypto wallet linked to this Account.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesCryptoWalletsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Enables this Account to receive /v1/transfers into their Stripe Balance (/v1/balance). Use this capability if the Account will not be the Merchant of Record, like with Separate Charges & Transfers, or Destination Charges without on_behalf_of set.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesStripeBalanceStripeTransfersParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested"`
}

// Capabilities that enable the recipient to manage their Stripe Balance (/v1/balance).
type V2CoreAccountCreateConfigurationRecipientCapabilitiesStripeBalanceParams struct {
	// Enables this Account to receive /v1/transfers into their Stripe Balance (/v1/balance). Use this capability if the Account will not be the Merchant of Record, like with Separate Charges & Transfers, or Destination Charges without on_behalf_of set.
	StripeTransfers *V2CoreAccountCreateConfigurationRecipientCapabilitiesStripeBalanceStripeTransfersParams `form:"stripe_transfers" json:"stripe_transfers,omitempty"`
}

// Capabilities to be requested on the Recipient Configuration.
type V2CoreAccountCreateConfigurationRecipientCapabilitiesParams struct {
	// Capabilities that enable OutboundPayments to a bank account linked to this Account.
	BankAccounts *V2CoreAccountCreateConfigurationRecipientCapabilitiesBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
	// Capabilities that enable OutboundPayments to a card linked to this Account.
	Cards *V2CoreAccountCreateConfigurationRecipientCapabilitiesCardsParams `form:"cards" json:"cards,omitempty"`
	// Capabilities that enable OutboundPayments to a crypto wallet linked to this Account.
	CryptoWallets *V2CoreAccountCreateConfigurationRecipientCapabilitiesCryptoWalletsParams `form:"crypto_wallets" json:"crypto_wallets,omitempty"`
	// Capabilities that enable the recipient to manage their Stripe Balance (/v1/balance).
	StripeBalance *V2CoreAccountCreateConfigurationRecipientCapabilitiesStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
}

// The Recipient Configuration allows the Account to receive funds from you.
type V2CoreAccountCreateConfigurationRecipientParams struct {
	// Capabilities to be requested on the Recipient Configuration.
	Capabilities *V2CoreAccountCreateConfigurationRecipientCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
}

// An Account Configuration which allows the Account to take on a key persona across Stripe products.
type V2CoreAccountCreateConfigurationParams struct {
	// The Customer Configuration allows the Account to be used in inbound payment flows (i.e. customer-facing payment and billing flows).
	Customer *V2CoreAccountCreateConfigurationCustomerParams `form:"customer" json:"customer,omitempty"`
	// Enables the Account to act as a connected account and collect payments facilitated by a Connect platform. You must onboard your platform to Connect before you can add this configuration to your connected accounts. Utilize this configuration when the Account will be the Merchant of Record, like with Direct charges or Destination Charges with on_behalf_of set.
	Merchant *V2CoreAccountCreateConfigurationMerchantParams `form:"merchant" json:"merchant,omitempty"`
	// The Money Manager Configuration allows the Account to store and move funds using FinancialAccounts.
	MoneyManager *V2CoreAccountCreateConfigurationMoneyManagerParams `form:"money_manager" json:"money_manager,omitempty"`
	// The Recipient Configuration allows the Account to receive funds from you.
	Recipient *V2CoreAccountCreateConfigurationRecipientParams `form:"recipient" json:"recipient,omitempty"`
}

// Account profile information.
type V2CoreAccountCreateDefaultsProfileParams struct {
	// The business's publicly-available website.
	BusinessURL *string `form:"business_url" json:"business_url,omitempty"`
	// The name which is used by the business.
	DoingBusinessAs *string `form:"doing_business_as" json:"doing_business_as,omitempty"`
	// Internal-only description of the product sold or service provided by the business. It's used by Stripe for risk and underwriting purposes.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
}

// Default responsibilities held by either Stripe or the platform.
type V2CoreAccountCreateDefaultsResponsibilitiesParams struct {
	// Controls who pays Stripe fees for direct charges and other pricing-control-eligible Stripe products. For new integrations, setting `losses_collector=application` requires `fees_collector=application`; legacy Custom and Express accounts can also use `application_custom` or `application_express`. For destination charges and separate charges and transfers, Stripe bills the platform regardless of this setting. Learn more about [fee behavior on connected accounts](https://docs.stripe.com/connect/direct-charges-fee-payer-behavior), including application fees and pricing considerations.
	FeesCollector *string `form:"fees_collector" json:"fees_collector"`
	// Controls who is responsible for payment-related negative balances on this account. The platform remains liable for negative balances on its own account. To use Stripe negative balance liability, your integration must meet [Managed Risk requirements](https://docs.stripe.com/connect/risk-management/managed-risk).
	LossesCollector *string `form:"losses_collector" json:"losses_collector"`
}

// Default values to be used on Account Configurations.
type V2CoreAccountCreateDefaultsParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The Account's preferred locales (languages), ordered by preference.
	Locales []*string `form:"locales" json:"locales,omitempty"`
	// Account profile information.
	Profile *V2CoreAccountCreateDefaultsProfileParams `form:"profile" json:"profile,omitempty"`
	// Default responsibilities held by either Stripe or the platform.
	Responsibilities *V2CoreAccountCreateDefaultsResponsibilitiesParams `form:"responsibilities" json:"responsibilities,omitempty"`
	// The Account's local timezone. A list of possible time zone values is maintained at the [IANA Time Zone Database](https://www.iana.org/time-zones).
	Timezone *string `form:"timezone" json:"timezone,omitempty"`
}

// This hash is used to attest that the directors information provided to Stripe is both current and correct.
type V2CoreAccountCreateIdentityAttestationsDirectorshipDeclarationParams struct {
	// The time marking when the director attestation was made. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the director attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the director attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
type V2CoreAccountCreateIdentityAttestationsOwnershipDeclarationParams struct {
	// The time marking when the beneficial owner attestation was made. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the beneficial owner attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the beneficial owner attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Attestation that all Persons with a specific Relationship value have been provided.
type V2CoreAccountCreateIdentityAttestationsPersonsProvidedParams struct {
	// Whether the company's directors have been provided. Set this Boolean to true after creating all the company's directors with the [Persons API](https://docs.stripe.com/api/v2/core/persons/create).
	Directors *bool `form:"directors" json:"directors,omitempty"`
	// Whether the company's executives have been provided. Set this Boolean to true after creating all the company's executives with the [Persons API](https://docs.stripe.com/api/v2/core/persons/create).
	Executives *bool `form:"executives" json:"executives,omitempty"`
	// Whether the company's owners have been provided. Set this Boolean to true after creating all the company's owners with the [Persons API](https://docs.stripe.com/api/v2/core/persons/create).
	Owners *bool `form:"owners" json:"owners,omitempty"`
	// Reason for why the company is exempt from providing ownership information.
	OwnershipExemptionReason *string `form:"ownership_exemption_reason" json:"ownership_exemption_reason,omitempty"`
}

// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
type V2CoreAccountCreateIdentityAttestationsRepresentativeDeclarationParams struct {
	// The time marking when the representative attestation was made. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the representative attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the representative attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Details on the Account's acceptance of the Stripe Services Agreement.
type V2CoreAccountCreateIdentityAttestationsTermsOfServiceAccountParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Details on the Account's acceptance of Treasury-specific terms of service.
type V2CoreAccountCreateIdentityAttestationsTermsOfServiceMoneyManagerParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Attestations of accepted terms of service agreements.
type V2CoreAccountCreateIdentityAttestationsTermsOfServiceParams struct {
	// Details on the Account's acceptance of the Stripe Services Agreement.
	Account *V2CoreAccountCreateIdentityAttestationsTermsOfServiceAccountParams `form:"account" json:"account,omitempty"`
	// Details on the Account's acceptance of Treasury-specific terms of service.
	MoneyManager *V2CoreAccountCreateIdentityAttestationsTermsOfServiceMoneyManagerParams `form:"money_manager" json:"money_manager,omitempty"`
}

// Attestations from the identity's key people, e.g. owners, executives, directors, representatives.
type V2CoreAccountCreateIdentityAttestationsParams struct {
	// This hash is used to attest that the directors information provided to Stripe is both current and correct.
	DirectorshipDeclaration *V2CoreAccountCreateIdentityAttestationsDirectorshipDeclarationParams `form:"directorship_declaration" json:"directorship_declaration,omitempty"`
	// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
	OwnershipDeclaration *V2CoreAccountCreateIdentityAttestationsOwnershipDeclarationParams `form:"ownership_declaration" json:"ownership_declaration,omitempty"`
	// Attestation that all Persons with a specific Relationship value have been provided.
	PersonsProvided *V2CoreAccountCreateIdentityAttestationsPersonsProvidedParams `form:"persons_provided" json:"persons_provided,omitempty"`
	// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
	RepresentativeDeclaration *V2CoreAccountCreateIdentityAttestationsRepresentativeDeclarationParams `form:"representative_declaration" json:"representative_declaration,omitempty"`
	// Attestations of accepted terms of service agreements.
	TermsOfService *V2CoreAccountCreateIdentityAttestationsTermsOfServiceParams `form:"terms_of_service" json:"terms_of_service,omitempty"`
}

// Additional addresses associated with the business.
type V2CoreAccountCreateIdentityBusinessDetailsAdditionalAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Purpose of additional address.
	Purpose *string `form:"purpose" json:"purpose"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The business registration address of the business entity.
type V2CoreAccountCreateIdentityBusinessDetailsAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The business gross annual revenue for its preceding fiscal year.
type V2CoreAccountCreateIdentityBusinessDetailsAnnualRevenueParams struct {
	// The amount, as a non-negative integer `value` in the smallest currency unit and its `currency`.
	Amount *Amount `form:"amount" json:"amount,omitempty"`
	// The close-out date of the preceding fiscal year in ISO 8601 format. E.g. 2023-12-31 for the 31st of December, 2023.
	FiscalYearEnd *string `form:"fiscal_year_end" json:"fiscal_year_end,omitempty"`
}

// One or more documents that support the bank account ownership verification requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsBankAccountOwnershipVerificationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of a company's license to operate.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyLicenseParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents showing the company's Memorandum of Association.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyMemorandumOfAssociationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Certain countries only: One or more documents showing the ministerial decree legalizing the company's establishment.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyMinisterialDecreeParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyRegistrationVerificationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of a company's tax ID.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyTaxIDVerificationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsPrimaryVerificationFrontBackParams struct {
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the back of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the front of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front"`
}

// A document verifying the business.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsPrimaryVerificationParams struct {
	// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
	FrontBack *V2CoreAccountCreateIdentityBusinessDetailsDocumentsPrimaryVerificationFrontBackParams `form:"front_back" json:"front_back"`
	// The format of the verification document. Currently supports `front_back` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of address.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfAddressParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of business presence.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfBusinessPresenceParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Person that is signing the document.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfRegistrationSignerParams struct {
	// Person signing the document.
	Person *string `form:"person" json:"person"`
}

// One or more documents showing the company's proof of registration with the national business registry.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfRegistrationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// Person that is signing the document.
	Signer *V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfRegistrationSignerParams `form:"signer" json:"signer,omitempty"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Person that is signing the document.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipSignerParams struct {
	// Person signing the document.
	Person *string `form:"person" json:"person"`
}

// One or more documents that demonstrate proof of ultimate beneficial ownership.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// Person that is signing the document.
	Signer *V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipSignerParams `form:"signer" json:"signer,omitempty"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Documents that may be submitted to satisfy various informational requests.
type V2CoreAccountCreateIdentityBusinessDetailsDocumentsParams struct {
	// One or more documents that support the bank account ownership verification requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
	BankAccountOwnershipVerification *V2CoreAccountCreateIdentityBusinessDetailsDocumentsBankAccountOwnershipVerificationParams `form:"bank_account_ownership_verification" json:"bank_account_ownership_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's license to operate.
	CompanyLicense *V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyLicenseParams `form:"company_license" json:"company_license,omitempty"`
	// One or more documents showing the company's Memorandum of Association.
	CompanyMemorandumOfAssociation *V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyMemorandumOfAssociationParams `form:"company_memorandum_of_association" json:"company_memorandum_of_association,omitempty"`
	// Certain countries only: One or more documents showing the ministerial decree legalizing the company's establishment.
	CompanyMinisterialDecree *V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyMinisterialDecreeParams `form:"company_ministerial_decree" json:"company_ministerial_decree,omitempty"`
	// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
	CompanyRegistrationVerification *V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyRegistrationVerificationParams `form:"company_registration_verification" json:"company_registration_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's tax ID.
	CompanyTaxIDVerification *V2CoreAccountCreateIdentityBusinessDetailsDocumentsCompanyTaxIDVerificationParams `form:"company_tax_id_verification" json:"company_tax_id_verification,omitempty"`
	// A document verifying the business.
	PrimaryVerification *V2CoreAccountCreateIdentityBusinessDetailsDocumentsPrimaryVerificationParams `form:"primary_verification" json:"primary_verification,omitempty"`
	// One or more documents that demonstrate proof of address.
	ProofOfAddress *V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfAddressParams `form:"proof_of_address" json:"proof_of_address,omitempty"`
	// One or more documents that demonstrate proof of business presence.
	ProofOfBusinessPresence *V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfBusinessPresenceParams `form:"proof_of_business_presence" json:"proof_of_business_presence,omitempty"`
	// One or more documents showing the company's proof of registration with the national business registry.
	ProofOfRegistration *V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfRegistrationParams `form:"proof_of_registration" json:"proof_of_registration,omitempty"`
	// One or more documents that demonstrate proof of ultimate beneficial ownership.
	ProofOfUltimateBeneficialOwnership *V2CoreAccountCreateIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipParams `form:"proof_of_ultimate_beneficial_ownership" json:"proof_of_ultimate_beneficial_ownership,omitempty"`
}

// The ID numbers of a business entity.
type V2CoreAccountCreateIdentityBusinessDetailsIDNumberParams struct {
	// The registrar of the ID number (Only valid for DE ID number types).
	Registrar *string `form:"registrar" json:"registrar,omitempty"`
	// Open Enum. The ID number type of a business entity.
	Type *string `form:"type" json:"type"`
	// The value of the ID number.
	Value *string `form:"value" json:"value"`
}

// An estimate of the monthly revenue of the business.
type V2CoreAccountCreateIdentityBusinessDetailsMonthlyEstimatedRevenueParams struct {
	// The amount, as a non-negative integer `value` in the smallest currency unit and its `currency`.
	Amount *Amount `form:"amount" json:"amount,omitempty"`
}

// When the business was incorporated or registered.
type V2CoreAccountCreateIdentityBusinessDetailsRegistrationDateParams struct {
	// The day of registration, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of registration, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of registration.
	Year *int64 `form:"year" json:"year"`
}

// Kana Address.
type V2CoreAccountCreateIdentityBusinessDetailsScriptAddressesKanaParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Kanji Address.
type V2CoreAccountCreateIdentityBusinessDetailsScriptAddressesKanjiParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The business registration address of the business entity in non latin script.
type V2CoreAccountCreateIdentityBusinessDetailsScriptAddressesParams struct {
	// Kana Address.
	Kana *V2CoreAccountCreateIdentityBusinessDetailsScriptAddressesKanaParams `form:"kana" json:"kana,omitempty"`
	// Kanji Address.
	Kanji *V2CoreAccountCreateIdentityBusinessDetailsScriptAddressesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Chinese name. The registered name can't exceed 32 characters.
type V2CoreAccountCreateIdentityBusinessDetailsScriptNamesChineseParams struct {
	// Registered name of the business.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
}

// Kana name.
type V2CoreAccountCreateIdentityBusinessDetailsScriptNamesKanaParams struct {
	// Registered name of the business.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
}

// Kanji name.
type V2CoreAccountCreateIdentityBusinessDetailsScriptNamesKanjiParams struct {
	// Registered name of the business.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
}

// The business legal name in non latin script.
type V2CoreAccountCreateIdentityBusinessDetailsScriptNamesParams struct {
	// Chinese name. The registered name can't exceed 32 characters.
	Chinese *V2CoreAccountCreateIdentityBusinessDetailsScriptNamesChineseParams `form:"chinese" json:"chinese,omitempty"`
	// Kana name.
	Kana *V2CoreAccountCreateIdentityBusinessDetailsScriptNamesKanaParams `form:"kana" json:"kana,omitempty"`
	// Kanji name.
	Kanji *V2CoreAccountCreateIdentityBusinessDetailsScriptNamesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Information about the company or business.
type V2CoreAccountCreateIdentityBusinessDetailsParams struct {
	// Additional addresses associated with the business.
	AdditionalAddresses []*V2CoreAccountCreateIdentityBusinessDetailsAdditionalAddressParams `form:"additional_addresses" json:"additional_addresses,omitempty"`
	// The business registration address of the business entity.
	Address *V2CoreAccountCreateIdentityBusinessDetailsAddressParams `form:"address" json:"address,omitempty"`
	// The business gross annual revenue for its preceding fiscal year.
	AnnualRevenue *V2CoreAccountCreateIdentityBusinessDetailsAnnualRevenueParams `form:"annual_revenue" json:"annual_revenue,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *V2CoreAccountCreateIdentityBusinessDetailsDocumentsParams `form:"documents" json:"documents,omitempty"`
	// Estimated maximum number of workers currently engaged by the business (including employees, contractors, and vendors).
	EstimatedWorkerCount *int64 `form:"estimated_worker_count" json:"estimated_worker_count,omitempty"`
	// The ID numbers of a business entity.
	IDNumbers []*V2CoreAccountCreateIdentityBusinessDetailsIDNumberParams `form:"id_numbers" json:"id_numbers,omitempty"`
	// An estimate of the monthly revenue of the business.
	MonthlyEstimatedRevenue *V2CoreAccountCreateIdentityBusinessDetailsMonthlyEstimatedRevenueParams `form:"monthly_estimated_revenue" json:"monthly_estimated_revenue,omitempty"`
	// The phone number of the Business Entity.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// The business legal name.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
	// When the business was incorporated or registered.
	RegistrationDate *V2CoreAccountCreateIdentityBusinessDetailsRegistrationDateParams `form:"registration_date" json:"registration_date,omitempty"`
	// The business registration address of the business entity in non latin script.
	ScriptAddresses *V2CoreAccountCreateIdentityBusinessDetailsScriptAddressesParams `form:"script_addresses" json:"script_addresses,omitempty"`
	// The business legal name in non latin script.
	ScriptNames *V2CoreAccountCreateIdentityBusinessDetailsScriptNamesParams `form:"script_names" json:"script_names,omitempty"`
	// The category identifying the legal structure of the business.
	Structure *string `form:"structure" json:"structure,omitempty"`
}

// Additional addresses associated with the individual.
type V2CoreAccountCreateIdentityIndividualAdditionalAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Purpose of additional address.
	Purpose *string `form:"purpose" json:"purpose"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Additional names (e.g. aliases) associated with the individual.
type V2CoreAccountCreateIdentityIndividualAdditionalNameParams struct {
	// The person's full name.
	FullName *string `form:"full_name" json:"full_name,omitempty"`
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The purpose or type of the additional name.
	Purpose *string `form:"purpose" json:"purpose"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// The individual's residential address.
type V2CoreAccountCreateIdentityIndividualAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The individual's date of birth.
type V2CoreAccountCreateIdentityIndividualDateOfBirthParams struct {
	// The day of birth.
	Day *int64 `form:"day" json:"day"`
	// The month of birth.
	Month *int64 `form:"month" json:"month"`
	// The year of birth.
	Year *int64 `form:"year" json:"year"`
}

// One or more documents that demonstrate proof that this person is authorized to represent the company.
type V2CoreAccountCreateIdentityIndividualDocumentsCompanyAuthorizationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents showing the person's passport page with photo and personal data.
type V2CoreAccountCreateIdentityIndividualDocumentsPassportParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
type V2CoreAccountCreateIdentityIndividualDocumentsPrimaryVerificationFrontBackParams struct {
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the back of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the front of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front"`
}

// An identifying document showing the person's name, either a passport or local ID card.
type V2CoreAccountCreateIdentityIndividualDocumentsPrimaryVerificationParams struct {
	// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
	FrontBack *V2CoreAccountCreateIdentityIndividualDocumentsPrimaryVerificationFrontBackParams `form:"front_back" json:"front_back"`
	// The format of the verification document. Currently supports `front_back` only.
	Type *string `form:"type" json:"type"`
}

// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
type V2CoreAccountCreateIdentityIndividualDocumentsSecondaryVerificationFrontBackParams struct {
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the back of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the front of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front"`
}

// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
type V2CoreAccountCreateIdentityIndividualDocumentsSecondaryVerificationParams struct {
	// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
	FrontBack *V2CoreAccountCreateIdentityIndividualDocumentsSecondaryVerificationFrontBackParams `form:"front_back" json:"front_back"`
	// The format of the verification document. Currently supports `front_back` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents showing the person's visa required for living in the country where they are residing.
type V2CoreAccountCreateIdentityIndividualDocumentsVisaParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Documents that may be submitted to satisfy various informational requests.
type V2CoreAccountCreateIdentityIndividualDocumentsParams struct {
	// One or more documents that demonstrate proof that this person is authorized to represent the company.
	CompanyAuthorization *V2CoreAccountCreateIdentityIndividualDocumentsCompanyAuthorizationParams `form:"company_authorization" json:"company_authorization,omitempty"`
	// One or more documents showing the person's passport page with photo and personal data.
	Passport *V2CoreAccountCreateIdentityIndividualDocumentsPassportParams `form:"passport" json:"passport,omitempty"`
	// An identifying document showing the person's name, either a passport or local ID card.
	PrimaryVerification *V2CoreAccountCreateIdentityIndividualDocumentsPrimaryVerificationParams `form:"primary_verification" json:"primary_verification,omitempty"`
	// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
	SecondaryVerification *V2CoreAccountCreateIdentityIndividualDocumentsSecondaryVerificationParams `form:"secondary_verification" json:"secondary_verification,omitempty"`
	// One or more documents showing the person's visa required for living in the country where they are residing.
	Visa *V2CoreAccountCreateIdentityIndividualDocumentsVisaParams `form:"visa" json:"visa,omitempty"`
}

// The identification numbers (e.g., SSN) associated with the individual.
type V2CoreAccountCreateIdentityIndividualIDNumberParams struct {
	// The ID number type of an individual.
	Type *string `form:"type" json:"type"`
	// The value of the ID number.
	Value *string `form:"value" json:"value"`
}

// The relationship that this individual has with the account's identity.
type V2CoreAccountCreateIdentityIndividualRelationshipParams struct {
	// Whether the person is a director of the account's identity. Directors are typically members of the governing board of the company, or responsible for ensuring the company meets its regulatory obligations.
	Director *bool `form:"director" json:"director,omitempty"`
	// Whether the person has significant responsibility to control, manage, or direct the organization.
	Executive *bool `form:"executive" json:"executive,omitempty"`
	// Whether the person is an owner of the account's identity.
	Owner *bool `form:"owner" json:"owner,omitempty"`
	// The percent owned by the person of the account's legal entity.
	PercentOwnership *decimal.Decimal `form:"percent_ownership" json:"percent_ownership,omitempty"`
	// The person's title (e.g., CEO, Support Engineer).
	Title *string `form:"title" json:"title,omitempty"`
}

// Kana Address.
type V2CoreAccountCreateIdentityIndividualScriptAddressesKanaParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Kanji Address.
type V2CoreAccountCreateIdentityIndividualScriptAddressesKanjiParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The script addresses (e.g., non-Latin characters) associated with the individual.
type V2CoreAccountCreateIdentityIndividualScriptAddressesParams struct {
	// Kana Address.
	Kana *V2CoreAccountCreateIdentityIndividualScriptAddressesKanaParams `form:"kana" json:"kana,omitempty"`
	// Kanji Address.
	Kanji *V2CoreAccountCreateIdentityIndividualScriptAddressesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Persons name in Chinese script. The surname and given name combined can't exceed 32 characters.
type V2CoreAccountCreateIdentityIndividualScriptNamesChineseParams struct {
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// Persons name in kana script.
type V2CoreAccountCreateIdentityIndividualScriptNamesKanaParams struct {
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// Persons name in kanji script.
type V2CoreAccountCreateIdentityIndividualScriptNamesKanjiParams struct {
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// The individuals primary name in non latin script.
type V2CoreAccountCreateIdentityIndividualScriptNamesParams struct {
	// Persons name in Chinese script. The surname and given name combined can't exceed 32 characters.
	Chinese *V2CoreAccountCreateIdentityIndividualScriptNamesChineseParams `form:"chinese" json:"chinese,omitempty"`
	// Persons name in kana script.
	Kana *V2CoreAccountCreateIdentityIndividualScriptNamesKanaParams `form:"kana" json:"kana,omitempty"`
	// Persons name in kanji script.
	Kanji *V2CoreAccountCreateIdentityIndividualScriptNamesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Information about the person represented by the account.
type V2CoreAccountCreateIdentityIndividualParams struct {
	// Additional addresses associated with the individual.
	AdditionalAddresses []*V2CoreAccountCreateIdentityIndividualAdditionalAddressParams `form:"additional_addresses" json:"additional_addresses,omitempty"`
	// Additional names (e.g. aliases) associated with the individual.
	AdditionalNames []*V2CoreAccountCreateIdentityIndividualAdditionalNameParams `form:"additional_names" json:"additional_names,omitempty"`
	// The individual's residential address.
	Address *V2CoreAccountCreateIdentityIndividualAddressParams `form:"address" json:"address,omitempty"`
	// The individual's date of birth.
	DateOfBirth *V2CoreAccountCreateIdentityIndividualDateOfBirthParams `form:"date_of_birth" json:"date_of_birth,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *V2CoreAccountCreateIdentityIndividualDocumentsParams `form:"documents" json:"documents,omitempty"`
	// The individual's email address. Use `contact_email` as the primary contact email for this Account.
	Email *string `form:"email" json:"email,omitempty"`
	// The individual's first name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The identification numbers (e.g., SSN) associated with the individual.
	IDNumbers []*V2CoreAccountCreateIdentityIndividualIDNumberParams `form:"id_numbers" json:"id_numbers,omitempty"`
	// The individual's gender (International regulations require either "male" or "female").
	LegalGender *string `form:"legal_gender" json:"legal_gender,omitempty"`
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The countries where the individual is a national. Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Nationalities []*string `form:"nationalities" json:"nationalities,omitempty"`
	// The individual's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// The individual's political exposure.
	PoliticalExposure *string `form:"political_exposure" json:"political_exposure,omitempty"`
	// The relationship that this individual has with the account's identity.
	Relationship *V2CoreAccountCreateIdentityIndividualRelationshipParams `form:"relationship" json:"relationship,omitempty"`
	// The script addresses (e.g., non-Latin characters) associated with the individual.
	ScriptAddresses *V2CoreAccountCreateIdentityIndividualScriptAddressesParams `form:"script_addresses" json:"script_addresses,omitempty"`
	// The individuals primary name in non latin script.
	ScriptNames *V2CoreAccountCreateIdentityIndividualScriptNamesParams `form:"script_names" json:"script_names,omitempty"`
	// The individual's last name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2CoreAccountCreateIdentityIndividualParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Information about the company, individual, and business represented by the Account.
type V2CoreAccountCreateIdentityParams struct {
	// Attestations from the identity's key people, e.g. owners, executives, directors, representatives.
	Attestations *V2CoreAccountCreateIdentityAttestationsParams `form:"attestations" json:"attestations,omitempty"`
	// Information about the company or business.
	BusinessDetails *V2CoreAccountCreateIdentityBusinessDetailsParams `form:"business_details" json:"business_details,omitempty"`
	// The country in which the account holder resides, or in which the business is legally established. This should be an [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country code.
	Country *string `form:"country" json:"country,omitempty"`
	// The entity type represented by the Account. Ensure this field is accurate before adding configurations that rely on identity information, as it determines which identity fields apply and how the Account is validated.
	EntityType *string `form:"entity_type" json:"entity_type,omitempty"`
	// Information about the person represented by the account.
	Individual *V2CoreAccountCreateIdentityIndividualParams `form:"individual" json:"individual,omitempty"`
}

// Create an Account that represents a company, individual, or other entity that your business interacts with. Accounts contain identifying information about the entity, and configurations that store the features an account has access to. An account can be configured as any or all of the following configurations: Customer, Merchant and/or Recipient.
type V2CoreAccountCreateParams struct {
	Params `form:"*"`
	// The account token generated by the account token API.
	AccountToken *string `form:"account_token" json:"account_token,omitempty"`
	// An Account Configuration which allows the Account to take on a key persona across Stripe products.
	Configuration *V2CoreAccountCreateConfigurationParams `form:"configuration" json:"configuration,omitempty"`
	// The primary contact email address for the Account.
	ContactEmail *string `form:"contact_email" json:"contact_email,omitempty"`
	// The default contact phone for the Account.
	ContactPhone *string `form:"contact_phone" json:"contact_phone,omitempty"`
	// Specifies the account's Stripe-hosted Dashboard access. Available values depend on the configurations enabled for the account. Learn more about [configuring Dashboard access](https://docs.stripe.com/connect/accounts-v2/connected-account-configuration#set-dashboard-access).
	Dashboard *string `form:"dashboard" json:"dashboard,omitempty"`
	// Default values to be used on Account Configurations.
	Defaults *V2CoreAccountCreateDefaultsParams `form:"defaults" json:"defaults,omitempty"`
	// A descriptive name for the Account. This name will be surfaced in the Stripe Dashboard and on any invoices sent to the Account.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
	// Information about the company, individual, and business represented by the Account.
	Identity *V2CoreAccountCreateIdentityParams `form:"identity" json:"identity,omitempty"`
	// Additional fields to include in the response.
	Include []*string `form:"include" json:"include,omitempty"`
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2CoreAccountCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves the details of an Account.
type V2CoreAccountRetrieveParams struct {
	Params `form:"*"`
	// Additional fields to include in the response.
	Include []*string `form:"include" json:"include,omitempty"`
}

// Automatic indirect tax settings to be used when automatic tax calculation is enabled on the customer's invoices, subscriptions, checkout sessions, or payment links. Surfaces if automatic tax calculation is possible given the current customer location information.
type V2CoreAccountUpdateConfigurationCustomerAutomaticIndirectTaxParams struct {
	// The customer account's tax exemption status: `none`, `exempt`, or `reverse`. When `reverse`, invoice and receipt PDFs include "Reverse charge".
	Exempt *string `form:"exempt" json:"exempt,omitempty"`
	// A recent IP address of the customer used for tax reporting and tax location inference.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// Data source used to identify the customer account's tax location. Defaults to `identity_address`. Used for automatic indirect tax calculation.
	LocationSource *string `form:"location_source" json:"location_source,omitempty"`
	// A per-request flag that indicates when Stripe should validate the customer tax location - defaults to `auto`.
	ValidateLocation *string `form:"validate_location" json:"validate_location,omitempty"`
}

// The list of up to 4 default custom fields to be displayed on invoices for this customer.
type V2CoreAccountUpdateConfigurationCustomerBillingInvoiceCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters. When updating, pass an empty string to remove previously-defined values.
	Value *string `form:"value" json:"value"`
}

// Default invoice PDF rendering options.
type V2CoreAccountUpdateConfigurationCustomerBillingInvoiceRenderingParams struct {
	// Indicates whether displayed line item prices and amounts on invoice PDFs include inclusive tax amounts. Must be either `include_inclusive_tax` or `exclude_tax`.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// ID of the invoice rendering template to use for future invoices.
	Template *string `form:"template" json:"template,omitempty"`
}

// Default invoice settings for the customer account.
type V2CoreAccountUpdateConfigurationCustomerBillingInvoiceParams struct {
	// The list of up to 4 default custom fields to be displayed on invoices for this customer.
	CustomFields []*V2CoreAccountUpdateConfigurationCustomerBillingInvoiceCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// Default invoice footer.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Sequence number to use on the customer account's next invoice. Defaults to 1.
	NextSequence *int64 `form:"next_sequence" json:"next_sequence,omitempty"`
	// Prefix used to generate unique invoice numbers. Must be 3-12 uppercase letters or numbers.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
	// Default invoice PDF rendering options.
	Rendering *V2CoreAccountUpdateConfigurationCustomerBillingInvoiceRenderingParams `form:"rendering" json:"rendering,omitempty"`
}

// Billing settings - default settings used for this customer in Billing flows such as Invoices and Subscriptions.
type V2CoreAccountUpdateConfigurationCustomerBillingParams struct {
	// The ID of a `PaymentMethod` attached to this Account's `customer` configuration, used as the default payment method for invoices and subscriptions.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// Default invoice settings for the customer account.
	Invoice *V2CoreAccountUpdateConfigurationCustomerBillingInvoiceParams `form:"invoice" json:"invoice,omitempty"`
}

// Generates requirements for enabling automatic indirect tax calculation on this customer's invoices or subscriptions. Recommended to request this capability if planning to enable automatic tax calculation on this customer's invoices or subscriptions.
type V2CoreAccountUpdateConfigurationCustomerCapabilitiesAutomaticIndirectTaxParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities that have been requested on the Customer Configuration.
type V2CoreAccountUpdateConfigurationCustomerCapabilitiesParams struct {
	// Generates requirements for enabling automatic indirect tax calculation on this customer's invoices or subscriptions. Recommended to request this capability if planning to enable automatic tax calculation on this customer's invoices or subscriptions.
	AutomaticIndirectTax *V2CoreAccountUpdateConfigurationCustomerCapabilitiesAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
}

// The customer's shipping information. Appears on invoices emailed to this customer.
type V2CoreAccountUpdateConfigurationCustomerShippingParams struct {
	// Customer shipping address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Customer name.
	Name *string `form:"name" json:"name,omitempty"`
	// Customer phone (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// The Customer Configuration allows the Account to be charged.
type V2CoreAccountUpdateConfigurationCustomerParams struct {
	// Represents the state of the configuration, and can be updated to deactivate or re-apply a configuration.
	Applied *bool `form:"applied" json:"applied,omitempty"`
	// Automatic indirect tax settings to be used when automatic tax calculation is enabled on the customer's invoices, subscriptions, checkout sessions, or payment links. Surfaces if automatic tax calculation is possible given the current customer location information.
	AutomaticIndirectTax *V2CoreAccountUpdateConfigurationCustomerAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
	// Billing settings - default settings used for this customer in Billing flows such as Invoices and Subscriptions.
	Billing *V2CoreAccountUpdateConfigurationCustomerBillingParams `form:"billing" json:"billing,omitempty"`
	// Capabilities that have been requested on the Customer Configuration.
	Capabilities *V2CoreAccountUpdateConfigurationCustomerCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
	// The customer's shipping information. Appears on invoices emailed to this customer.
	Shipping *V2CoreAccountUpdateConfigurationCustomerShippingParams `form:"shipping" json:"shipping,omitempty"`
	// ID of the test clock to attach to the customer. Can only be set on testmode Accounts, and when the Customer Configuration is first set on an Account.
	TestClock *string `form:"test_clock" json:"test_clock,omitempty"`
}

// Settings for Bacs Direct Debit payments.
type V2CoreAccountUpdateConfigurationMerchantBACSDebitPaymentsParams struct {
	// Display name for Bacs Direct Debit payments.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
}

// Settings used to apply the merchant's branding to email receipts, invoices, Checkout, and other products.
type V2CoreAccountUpdateConfigurationMerchantBrandingParams struct {
	// ID of a [file upload](https://docs.stripe.com/api/files/create): An icon for the merchant. Must be square and at least 128px x 128px.
	Icon *string `form:"icon" json:"icon,omitempty"`
	// ID of a [file upload](https://docs.stripe.com/api/files/create): A logo for the merchant that will be used in Checkout instead of the icon and without the merchant's name next to it if provided. Must be at least 128px x 128px.
	Logo *string `form:"logo" json:"logo,omitempty"`
	// A CSS hex color value representing the primary branding color for the merchant.
	PrimaryColor *string `form:"primary_color" json:"primary_color,omitempty"`
	// A CSS hex color value representing the secondary branding color for the merchant.
	SecondaryColor *string `form:"secondary_color" json:"secondary_color,omitempty"`
}

// Allow the merchant to process ACH debit payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesACHDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process ACSS debit payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesACSSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Affirm payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesAffirmPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Afterpay/Clearpay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesAfterpayClearpayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Alma payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesAlmaPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Amazon Pay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesAmazonPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Australian BECS Direct Debit payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesAUBECSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to be a "tax-only" merchant, enabling a reduced set of KYC requirements strictly focused on enabling Stripe Tax.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesAutomaticIndirectTaxParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process BACS Direct Debit payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesBACSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Bancontact payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesBancontactPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Billie payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesBilliePaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process BLIK payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesBLIKPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process recurring BLIK payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesBLIKRecurringPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Boleto payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesBoletoPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to collect card payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesCardPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Cartes Bancaires payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesCartesBancairesPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Cash App payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesCashAppPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process EPS payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesEPSPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process FPX payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesFPXPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process UK bank transfer payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesGBBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process GrabPay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesGrabpayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process iDEAL payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesIDEALPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process JCB card payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesJCBPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Japanese bank transfer payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesJPBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Kakao Pay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesKakaoPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Klarna payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesKlarnaPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Konbini convenience store payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesKonbiniPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Korean card payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesKrCardPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Link payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesLinkPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process MB WAY payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesMbWayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process MobilePay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesMobilepayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Multibanco payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesMultibancoPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Mexican bank transfer payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesMXBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Naver Pay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesNaverPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process New Zealand BECS Direct Debit payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesNzBankAccountBECSDebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process OXXO payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesOXXOPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Przelewy24 (P24) payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesP24PaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Pay by Bank payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesPayByBankPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process PAYCO payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesPaycoPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process PayNow payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesPayNowPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process PayPay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesPaypayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Pix payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesPixPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process PromptPay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesPromptPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Revolut Pay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesRevolutPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Samsung Pay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesSamsungPayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Satispay payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesSatispayPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process SEPA bank transfer payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesSEPABankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process SEPA Direct Debit payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesSEPADebitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process SeQura payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesSequraPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Sunbit payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesSunbitPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Swish payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesSwishPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process TWINT payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesTWINTPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process US bank transfer payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesUSBankTransferPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Wero payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesWeroPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Allow the merchant to process Zip payments.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesZipPaymentsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities to request on the Merchant Configuration.
type V2CoreAccountUpdateConfigurationMerchantCapabilitiesParams struct {
	// Allow the merchant to process ACH debit payments.
	ACHDebitPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesACHDebitPaymentsParams `form:"ach_debit_payments" json:"ach_debit_payments,omitempty"`
	// Allow the merchant to process ACSS debit payments.
	ACSSDebitPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesACSSDebitPaymentsParams `form:"acss_debit_payments" json:"acss_debit_payments,omitempty"`
	// Allow the merchant to process Affirm payments.
	AffirmPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesAffirmPaymentsParams `form:"affirm_payments" json:"affirm_payments,omitempty"`
	// Allow the merchant to process Afterpay/Clearpay payments.
	AfterpayClearpayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesAfterpayClearpayPaymentsParams `form:"afterpay_clearpay_payments" json:"afterpay_clearpay_payments,omitempty"`
	// Allow the merchant to process Alma payments.
	AlmaPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesAlmaPaymentsParams `form:"alma_payments" json:"alma_payments,omitempty"`
	// Allow the merchant to process Amazon Pay payments.
	AmazonPayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesAmazonPayPaymentsParams `form:"amazon_pay_payments" json:"amazon_pay_payments,omitempty"`
	// Allow the merchant to process Australian BECS Direct Debit payments.
	AUBECSDebitPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesAUBECSDebitPaymentsParams `form:"au_becs_debit_payments" json:"au_becs_debit_payments,omitempty"`
	// Allow the merchant to be a "tax-only" merchant, enabling a reduced set of KYC requirements strictly focused on enabling Stripe Tax.
	AutomaticIndirectTax *V2CoreAccountUpdateConfigurationMerchantCapabilitiesAutomaticIndirectTaxParams `form:"automatic_indirect_tax" json:"automatic_indirect_tax,omitempty"`
	// Allow the merchant to process BACS Direct Debit payments.
	BACSDebitPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// Allow the merchant to process Bancontact payments.
	BancontactPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesBancontactPaymentsParams `form:"bancontact_payments" json:"bancontact_payments,omitempty"`
	// Allow the merchant to process Billie payments.
	BilliePayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesBilliePaymentsParams `form:"billie_payments" json:"billie_payments,omitempty"`
	// Allow the merchant to process BLIK payments.
	BLIKPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesBLIKPaymentsParams `form:"blik_payments" json:"blik_payments,omitempty"`
	// Allow the merchant to process recurring BLIK payments.
	BLIKRecurringPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesBLIKRecurringPaymentsParams `form:"blik_recurring_payments" json:"blik_recurring_payments,omitempty"`
	// Allow the merchant to process Boleto payments.
	BoletoPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesBoletoPaymentsParams `form:"boleto_payments" json:"boleto_payments,omitempty"`
	// Allow the merchant to collect card payments.
	CardPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// Allow the merchant to process Cartes Bancaires payments.
	CartesBancairesPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesCartesBancairesPaymentsParams `form:"cartes_bancaires_payments" json:"cartes_bancaires_payments,omitempty"`
	// Allow the merchant to process Cash App payments.
	CashAppPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesCashAppPaymentsParams `form:"cashapp_payments" json:"cashapp_payments,omitempty"`
	// Allow the merchant to process EPS payments.
	EPSPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesEPSPaymentsParams `form:"eps_payments" json:"eps_payments,omitempty"`
	// Allow the merchant to process FPX payments.
	FPXPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesFPXPaymentsParams `form:"fpx_payments" json:"fpx_payments,omitempty"`
	// Allow the merchant to process UK bank transfer payments.
	GBBankTransferPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesGBBankTransferPaymentsParams `form:"gb_bank_transfer_payments" json:"gb_bank_transfer_payments,omitempty"`
	// Allow the merchant to process GrabPay payments.
	GrabpayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesGrabpayPaymentsParams `form:"grabpay_payments" json:"grabpay_payments,omitempty"`
	// Allow the merchant to process iDEAL payments.
	IDEALPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesIDEALPaymentsParams `form:"ideal_payments" json:"ideal_payments,omitempty"`
	// Allow the merchant to process JCB card payments.
	JCBPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesJCBPaymentsParams `form:"jcb_payments" json:"jcb_payments,omitempty"`
	// Allow the merchant to process Japanese bank transfer payments.
	JPBankTransferPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesJPBankTransferPaymentsParams `form:"jp_bank_transfer_payments" json:"jp_bank_transfer_payments,omitempty"`
	// Allow the merchant to process Kakao Pay payments.
	KakaoPayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesKakaoPayPaymentsParams `form:"kakao_pay_payments" json:"kakao_pay_payments,omitempty"`
	// Allow the merchant to process Klarna payments.
	KlarnaPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesKlarnaPaymentsParams `form:"klarna_payments" json:"klarna_payments,omitempty"`
	// Allow the merchant to process Konbini convenience store payments.
	KonbiniPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesKonbiniPaymentsParams `form:"konbini_payments" json:"konbini_payments,omitempty"`
	// Allow the merchant to process Korean card payments.
	KrCardPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesKrCardPaymentsParams `form:"kr_card_payments" json:"kr_card_payments,omitempty"`
	// Allow the merchant to process Link payments.
	LinkPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesLinkPaymentsParams `form:"link_payments" json:"link_payments,omitempty"`
	// Allow the merchant to process MB WAY payments.
	MbWayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesMbWayPaymentsParams `form:"mb_way_payments" json:"mb_way_payments,omitempty"`
	// Allow the merchant to process MobilePay payments.
	MobilepayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesMobilepayPaymentsParams `form:"mobilepay_payments" json:"mobilepay_payments,omitempty"`
	// Allow the merchant to process Multibanco payments.
	MultibancoPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesMultibancoPaymentsParams `form:"multibanco_payments" json:"multibanco_payments,omitempty"`
	// Allow the merchant to process Mexican bank transfer payments.
	MXBankTransferPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesMXBankTransferPaymentsParams `form:"mx_bank_transfer_payments" json:"mx_bank_transfer_payments,omitempty"`
	// Allow the merchant to process Naver Pay payments.
	NaverPayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesNaverPayPaymentsParams `form:"naver_pay_payments" json:"naver_pay_payments,omitempty"`
	// Allow the merchant to process New Zealand BECS Direct Debit payments.
	NzBankAccountBECSDebitPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesNzBankAccountBECSDebitPaymentsParams `form:"nz_bank_account_becs_debit_payments" json:"nz_bank_account_becs_debit_payments,omitempty"`
	// Allow the merchant to process OXXO payments.
	OXXOPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesOXXOPaymentsParams `form:"oxxo_payments" json:"oxxo_payments,omitempty"`
	// Allow the merchant to process Przelewy24 (P24) payments.
	P24Payments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesP24PaymentsParams `form:"p24_payments" json:"p24_payments,omitempty"`
	// Allow the merchant to process Pay by Bank payments.
	PayByBankPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesPayByBankPaymentsParams `form:"pay_by_bank_payments" json:"pay_by_bank_payments,omitempty"`
	// Allow the merchant to process PAYCO payments.
	PaycoPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesPaycoPaymentsParams `form:"payco_payments" json:"payco_payments,omitempty"`
	// Allow the merchant to process PayNow payments.
	PayNowPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesPayNowPaymentsParams `form:"paynow_payments" json:"paynow_payments,omitempty"`
	// Allow the merchant to process PayPay payments.
	PaypayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// Allow the merchant to process Pix payments.
	PixPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesPixPaymentsParams `form:"pix_payments" json:"pix_payments,omitempty"`
	// Allow the merchant to process PromptPay payments.
	PromptPayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesPromptPayPaymentsParams `form:"promptpay_payments" json:"promptpay_payments,omitempty"`
	// Allow the merchant to process Revolut Pay payments.
	RevolutPayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesRevolutPayPaymentsParams `form:"revolut_pay_payments" json:"revolut_pay_payments,omitempty"`
	// Allow the merchant to process Samsung Pay payments.
	SamsungPayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesSamsungPayPaymentsParams `form:"samsung_pay_payments" json:"samsung_pay_payments,omitempty"`
	// Allow the merchant to process Satispay payments.
	SatispayPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesSatispayPaymentsParams `form:"satispay_payments" json:"satispay_payments,omitempty"`
	// Allow the merchant to process SEPA bank transfer payments.
	SEPABankTransferPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesSEPABankTransferPaymentsParams `form:"sepa_bank_transfer_payments" json:"sepa_bank_transfer_payments,omitempty"`
	// Allow the merchant to process SEPA Direct Debit payments.
	SEPADebitPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// Allow the merchant to process SeQura payments.
	SequraPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesSequraPaymentsParams `form:"sequra_payments" json:"sequra_payments,omitempty"`
	// Allow the merchant to process Sunbit payments.
	SunbitPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesSunbitPaymentsParams `form:"sunbit_payments" json:"sunbit_payments,omitempty"`
	// Allow the merchant to process Swish payments.
	SwishPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesSwishPaymentsParams `form:"swish_payments" json:"swish_payments,omitempty"`
	// Allow the merchant to process TWINT payments.
	TWINTPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesTWINTPaymentsParams `form:"twint_payments" json:"twint_payments,omitempty"`
	// Allow the merchant to process US bank transfer payments.
	USBankTransferPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesUSBankTransferPaymentsParams `form:"us_bank_transfer_payments" json:"us_bank_transfer_payments,omitempty"`
	// Allow the merchant to process Wero payments.
	WeroPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesWeroPaymentsParams `form:"wero_payments" json:"wero_payments,omitempty"`
	// Allow the merchant to process Zip payments.
	ZipPayments *V2CoreAccountUpdateConfigurationMerchantCapabilitiesZipPaymentsParams `form:"zip_payments" json:"zip_payments,omitempty"`
}

// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
type V2CoreAccountUpdateConfigurationMerchantCardPaymentsDeclineOnParams struct {
	// Whether Stripe automatically declines charges with an incorrect ZIP or postal code. This setting only applies when a ZIP or postal code is provided and they fail bank verification.
	AVSFailure *bool `form:"avs_failure" json:"avs_failure,omitempty"`
	// Whether Stripe automatically declines charges with an incorrect CVC. This setting only applies when a CVC is provided and it fails bank verification.
	CVCFailure *bool `form:"cvc_failure" json:"cvc_failure,omitempty"`
}

// Card payments settings.
type V2CoreAccountUpdateConfigurationMerchantCardPaymentsParams struct {
	// Automatically declines certain charge types regardless of whether the card issuer accepted or declined the charge.
	DeclineOn *V2CoreAccountUpdateConfigurationMerchantCardPaymentsDeclineOnParams `form:"decline_on" json:"decline_on,omitempty"`
}

// Support hours for Konbini payments.
type V2CoreAccountUpdateConfigurationMerchantKonbiniPaymentsSupportHoursParams struct {
	// Support hours end time (JST time of day) for in `HH:MM` format.
	EndTime *string `form:"end_time" json:"end_time,omitempty"`
	// Support hours start time (JST time of day) for in `HH:MM` format.
	StartTime *string `form:"start_time" json:"start_time,omitempty"`
}

// Support for Konbini payments.
type V2CoreAccountUpdateConfigurationMerchantKonbiniPaymentsSupportParams struct {
	// Support email address for Konbini payments.
	Email *string `form:"email" json:"email,omitempty"`
	// Support hours for Konbini payments.
	Hours *V2CoreAccountUpdateConfigurationMerchantKonbiniPaymentsSupportHoursParams `form:"hours" json:"hours,omitempty"`
	// Support phone number for Konbini payments.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Settings specific to Konbini payments on the account.
type V2CoreAccountUpdateConfigurationMerchantKonbiniPaymentsParams struct {
	// Information provided to support the onboarding process for Konbini payments.
	AdditionalMaterial *string `form:"additional_material" json:"additional_material,omitempty"`
	// Support for Konbini payments.
	Support *V2CoreAccountUpdateConfigurationMerchantKonbiniPaymentsSupportParams `form:"support" json:"support,omitempty"`
}

// Additional information about the business's website when it's accessible.
type V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsSiteAccessibleParams struct{}

// Additional information about the business's website when it's in development.
type V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsSiteInDevelopmentParams struct {
	// The password needed to access the business's website.
	Password *string `form:"password" json:"password,omitempty"`
	// The username needed to access the business's website.
	Username *string `form:"username" json:"username,omitempty"`
}

// Additional information about the business's website when it has restricted access.
type V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsSiteRestrictedParams struct {
	// The file explaining the payment flow for the business.
	PaymentFlowFile *string `form:"payment_flow_file" json:"payment_flow_file,omitempty"`
}

// The business's website for PayPay payments.
type V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsSiteParams struct {
	// Additional information about the business's website when it's accessible.
	Accessible *V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsSiteAccessibleParams `form:"accessible" json:"accessible,omitempty"`
	// Additional information about the business's website when it's in development.
	InDevelopment *V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsSiteInDevelopmentParams `form:"in_development" json:"in_development,omitempty"`
	// Additional information about the business's website when it has restricted access.
	Restricted *V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsSiteRestrictedParams `form:"restricted" json:"restricted,omitempty"`
	// The status of the business's website.
	Type *string `form:"type" json:"type,omitempty"`
}

// Settings for PayPay payments.
type V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsParams struct {
	// Additional files supporting PayPay payments configuration.
	AdditionalFiles []*string `form:"additional_files" json:"additional_files,omitempty"`
	// The type of goods sold by the merchant for PayPay payments.
	GoodsType *string `form:"goods_type" json:"goods_type,omitempty"`
	// The business's website for PayPay payments.
	Site *V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsSiteParams `form:"site" json:"site,omitempty"`
	// URL to the Specified Commercial Transactions Act page for PayPay payments.
	SpecifiedCommercialTransactionsActURL *string `form:"specified_commercial_transactions_act_url" json:"specified_commercial_transactions_act_url,omitempty"`
}

// The Kana variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
type V2CoreAccountUpdateConfigurationMerchantScriptStatementDescriptorKanaParams struct {
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a statement_descriptor_prefix, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the statement_descriptor text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Descriptor *string `form:"descriptor" json:"descriptor,omitempty"`
	// Default text that appears on statements for card charges outside of Japan, prefixing any dynamic statement_descriptor_suffix specified on the charge. To maximize space for the dynamic part of the descriptor, keep this text short. If you don't specify this value, statement_descriptor is used as the prefix. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
}

// The Kanji variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
type V2CoreAccountUpdateConfigurationMerchantScriptStatementDescriptorKanjiParams struct {
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a statement_descriptor_prefix, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the statement_descriptor text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Descriptor *string `form:"descriptor" json:"descriptor,omitempty"`
	// Default text that appears on statements for card charges outside of Japan, prefixing any dynamic statement_descriptor_suffix specified on the charge. To maximize space for the dynamic part of the descriptor, keep this text short. If you don't specify this value, statement_descriptor is used as the prefix. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
}

// Settings for the default text that appears on statements for language variations.
type V2CoreAccountUpdateConfigurationMerchantScriptStatementDescriptorParams struct {
	// The Kana variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	Kana *V2CoreAccountUpdateConfigurationMerchantScriptStatementDescriptorKanaParams `form:"kana" json:"kana,omitempty"`
	// The Kanji variation of statement_descriptor used for charges in Japan. Japanese statement descriptors have [special requirements](https://docs.stripe.com/get-started/account/statement-descriptors#set-japanese-statement-descriptors).
	Kanji *V2CoreAccountUpdateConfigurationMerchantScriptStatementDescriptorKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Settings for SEPA Direct Debit payments.
type V2CoreAccountUpdateConfigurationMerchantSEPADebitPaymentsParams struct {
	// Creditor ID for SEPA Direct Debit payments.
	CreditorID *string `form:"creditor_id" json:"creditor_id,omitempty"`
}

// Settings for Smart Disputes auto_respond.
type V2CoreAccountUpdateConfigurationMerchantSmartDisputesAutoRespondParams struct {
	// The preference for automatic dispute responses.
	Preference *string `form:"preference" json:"preference,omitempty"`
}

// Settings for Smart Disputes automatic response feature.
type V2CoreAccountUpdateConfigurationMerchantSmartDisputesParams struct {
	// Settings for Smart Disputes auto_respond.
	AutoRespond *V2CoreAccountUpdateConfigurationMerchantSmartDisputesAutoRespondParams `form:"auto_respond" json:"auto_respond,omitempty"`
}

// Settings for the default statement descriptor text.
type V2CoreAccountUpdateConfigurationMerchantStatementDescriptorParams struct {
	// The default text that appears on statements for non-card charges outside of Japan. For card charges, if you don't set a statement_descriptor_prefix, this text is also used as the statement descriptor prefix. In that case, if concatenating the statement descriptor suffix causes the combined statement descriptor to exceed 22 characters, we truncate the statement_descriptor text to limit the full descriptor to 22 characters. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Descriptor *string `form:"descriptor" json:"descriptor,omitempty"`
	// Default text that appears on statements for card charges outside of Japan, prefixing any dynamic statement_descriptor_suffix specified on the charge. To maximize space for the dynamic part of the descriptor, keep this text short. If you don't specify this value, statement_descriptor is used as the prefix. For more information about statement descriptors and their requirements, see the Merchant Configuration settings documentation.
	Prefix *string `form:"prefix" json:"prefix,omitempty"`
}

// A publicly available mailing address for sending support issues to.
type V2CoreAccountUpdateConfigurationMerchantSupportAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Publicly available contact information for sending support issues to.
type V2CoreAccountUpdateConfigurationMerchantSupportParams struct {
	// A publicly available mailing address for sending support issues to.
	Address *V2CoreAccountUpdateConfigurationMerchantSupportAddressParams `form:"address" json:"address,omitempty"`
	// A publicly available email address for sending support issues to.
	Email *string `form:"email" json:"email,omitempty"`
	// A publicly available phone number to call with support issues.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// A publicly available website for handling support issues.
	URL *string `form:"url" json:"url,omitempty"`
}

// Enables the Account to act as a connected account and collect payments facilitated by a Connect platform. You must onboard your platform to Connect before you can add this configuration to your connected accounts. Utilize this configuration when the Account will be the Merchant of Record, like with Direct charges or Destination Charges with on_behalf_of set.
type V2CoreAccountUpdateConfigurationMerchantParams struct {
	// Represents the state of the configuration, and can be updated to deactivate or re-apply a configuration.
	Applied *bool `form:"applied" json:"applied,omitempty"`
	// Settings for Bacs Direct Debit payments.
	BACSDebitPayments *V2CoreAccountUpdateConfigurationMerchantBACSDebitPaymentsParams `form:"bacs_debit_payments" json:"bacs_debit_payments,omitempty"`
	// Settings used to apply the merchant's branding to email receipts, invoices, Checkout, and other products.
	Branding *V2CoreAccountUpdateConfigurationMerchantBrandingParams `form:"branding" json:"branding,omitempty"`
	// Capabilities to request on the Merchant Configuration.
	Capabilities *V2CoreAccountUpdateConfigurationMerchantCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
	// Card payments settings.
	CardPayments *V2CoreAccountUpdateConfigurationMerchantCardPaymentsParams `form:"card_payments" json:"card_payments,omitempty"`
	// Settings specific to Konbini payments on the account.
	KonbiniPayments *V2CoreAccountUpdateConfigurationMerchantKonbiniPaymentsParams `form:"konbini_payments" json:"konbini_payments,omitempty"`
	// The Merchant Category Code (MCC) for the merchant. MCCs classify businesses based on the goods or services they provide.
	MCC *string `form:"mcc" json:"mcc,omitempty"`
	// Settings for PayPay payments.
	PaypayPayments *V2CoreAccountUpdateConfigurationMerchantPaypayPaymentsParams `form:"paypay_payments" json:"paypay_payments,omitempty"`
	// Settings for the default text that appears on statements for language variations.
	ScriptStatementDescriptor *V2CoreAccountUpdateConfigurationMerchantScriptStatementDescriptorParams `form:"script_statement_descriptor" json:"script_statement_descriptor,omitempty"`
	// Settings for SEPA Direct Debit payments.
	SEPADebitPayments *V2CoreAccountUpdateConfigurationMerchantSEPADebitPaymentsParams `form:"sepa_debit_payments" json:"sepa_debit_payments,omitempty"`
	// Settings for Smart Disputes automatic response feature.
	SmartDisputes *V2CoreAccountUpdateConfigurationMerchantSmartDisputesParams `form:"smart_disputes" json:"smart_disputes,omitempty"`
	// Settings for the default statement descriptor text.
	StatementDescriptor *V2CoreAccountUpdateConfigurationMerchantStatementDescriptorParams `form:"statement_descriptor" json:"statement_descriptor,omitempty"`
	// Publicly available contact information for sending support issues to.
	Support *V2CoreAccountUpdateConfigurationMerchantSupportParams `form:"support" json:"support,omitempty"`
}

// Can receive business storage-type funds on Stripe in AUD.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundAUDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in CAD.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundCADParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in DKK.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundDKKParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in EUR.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundEURParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in GBP.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundGBPParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe in USD.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundUSDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive business storage-type funds on Stripe.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundParams struct {
	// Can receive business storage-type funds on Stripe in AUD.
	AUD *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundAUDParams `form:"aud" json:"aud,omitempty"`
	// Can receive business storage-type funds on Stripe in CAD.
	CAD *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundCADParams `form:"cad" json:"cad,omitempty"`
	// Can receive business storage-type funds on Stripe in DKK.
	DKK *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundDKKParams `form:"dkk" json:"dkk,omitempty"`
	// Can receive business storage-type funds on Stripe in EUR.
	EUR *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundEURParams `form:"eur" json:"eur,omitempty"`
	// Can receive business storage-type funds on Stripe in GBP.
	GBP *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundGBPParams `form:"gbp" json:"gbp,omitempty"`
	// Can receive business storage-type funds on Stripe in USD.
	USD *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundUSDParams `form:"usd" json:"usd,omitempty"`
}

// Can send business storage-type funds on Stripe in AUD.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundAUDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in CAD.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundCADParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in DKK.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundDKKParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in EUR.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundEURParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in GBP.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundGBPParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe in USD.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundUSDParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send business storage-type funds on Stripe.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundParams struct {
	// Can send business storage-type funds on Stripe in AUD.
	AUD *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundAUDParams `form:"aud" json:"aud,omitempty"`
	// Can send business storage-type funds on Stripe in CAD.
	CAD *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundCADParams `form:"cad" json:"cad,omitempty"`
	// Can send business storage-type funds on Stripe in DKK.
	DKK *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundDKKParams `form:"dkk" json:"dkk,omitempty"`
	// Can send business storage-type funds on Stripe in EUR.
	EUR *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundEURParams `form:"eur" json:"eur,omitempty"`
	// Can send business storage-type funds on Stripe in GBP.
	GBP *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundGBPParams `form:"gbp" json:"gbp,omitempty"`
	// Can send business storage-type funds on Stripe in USD.
	USD *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundUSDParams `form:"usd" json:"usd,omitempty"`
}

// Can send or receive business storage-type funds on Stripe.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageParams struct {
	// Can receive business storage-type funds on Stripe.
	Inbound *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageInboundParams `form:"inbound" json:"inbound,omitempty"`
	// Can send business storage-type funds on Stripe.
	Outbound *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundParams `form:"outbound" json:"outbound,omitempty"`
}

// Can pull funds from an external bank account owned by yourself to a FinancialAccount.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesInboundTransfersBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can pull funds from an external source, owned by yourself, to a FinancialAccount.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesInboundTransfersParams struct {
	// Can pull funds from an external bank account owned by yourself to a FinancialAccount.
	BankAccounts *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesInboundTransfersBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
}

// Can send funds from a FinancialAccount to a bank account owned by someone else.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundPaymentsBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to a debit card owned by someone else.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundPaymentsCardsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to another FinancialAccount owned by someone else.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundPaymentsFinancialAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to a destination owned by someone else.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundPaymentsParams struct {
	// Can send funds from a FinancialAccount to a bank account owned by someone else.
	BankAccounts *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundPaymentsBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
	// Can send funds from a FinancialAccount to a debit card owned by someone else.
	Cards *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundPaymentsCardsParams `form:"cards" json:"cards,omitempty"`
	// Can send funds from a FinancialAccount to another FinancialAccount owned by someone else.
	FinancialAccounts *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundPaymentsFinancialAccountsParams `form:"financial_accounts" json:"financial_accounts,omitempty"`
}

// Can send funds from a FinancialAccount to a bank account owned by yourself.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundTransfersBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to another FinancialAccount owned by yourself.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundTransfersFinancialAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can send funds from a FinancialAccount to a destination owned by yourself.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundTransfersParams struct {
	// Can send funds from a FinancialAccount to a bank account owned by yourself.
	BankAccounts *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundTransfersBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
	// Can send funds from a FinancialAccount to another FinancialAccount owned by yourself.
	FinancialAccounts *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundTransfersFinancialAccountsParams `form:"financial_accounts" json:"financial_accounts,omitempty"`
}

// Can receive funds on a bank-account-like financial address (VBAN) to credit a FinancialAccount.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesReceivedCreditsBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive funds on a financial address to credit a FinancialAccount.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesReceivedCreditsParams struct {
	// Can receive funds on a bank-account-like financial address (VBAN) to credit a FinancialAccount.
	BankAccounts *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesReceivedCreditsBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
}

// Can receive debits to a FinancialAccount from a bank account.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesReceivedDebitsBankAccountsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Can receive debits to a FinancialAccount.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesReceivedDebitsParams struct {
	// Can receive debits to a FinancialAccount from a bank account.
	BankAccounts *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesReceivedDebitsBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
}

// Capabilities to request on the Money Manager Configuration.
type V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesParams struct {
	// Can send or receive business storage-type funds on Stripe.
	BusinessStorage *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesBusinessStorageParams `form:"business_storage" json:"business_storage,omitempty"`
	// Can pull funds from an external source, owned by yourself, to a FinancialAccount.
	InboundTransfers *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesInboundTransfersParams `form:"inbound_transfers" json:"inbound_transfers,omitempty"`
	// Can send funds from a FinancialAccount to a destination owned by someone else.
	OutboundPayments *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundPaymentsParams `form:"outbound_payments" json:"outbound_payments,omitempty"`
	// Can send funds from a FinancialAccount to a destination owned by yourself.
	OutboundTransfers *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesOutboundTransfersParams `form:"outbound_transfers" json:"outbound_transfers,omitempty"`
	// Can receive funds on a financial address to credit a FinancialAccount.
	ReceivedCredits *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesReceivedCreditsParams `form:"received_credits" json:"received_credits,omitempty"`
	// Can receive debits to a FinancialAccount.
	ReceivedDebits *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesReceivedDebitsParams `form:"received_debits" json:"received_debits,omitempty"`
}

// The Money Manager Configuration allows the Account to store and move funds using FinancialAccounts.
type V2CoreAccountUpdateConfigurationMoneyManagerParams struct {
	// Represents the state of the configuration, and can be updated to deactivate or re-apply a configuration.
	Applied *bool `form:"applied" json:"applied,omitempty"`
	// Capabilities to request on the Money Manager Configuration.
	Capabilities *V2CoreAccountUpdateConfigurationMoneyManagerCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over ACH rails.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsACHParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over Fedwire or CHIPS.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsFedwireParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over FPS rails.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsFPSParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over local networks.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsLocalParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over RTP rails.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsRTPParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA rails.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsSEPAParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA instant (real time) rails.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsSEPAInstantParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive OutboundPayments to linked bank accounts over SWIFT.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsSwiftParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities that enable OutboundPayments to a bank account linked to this Account.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsParams struct {
	// Enables this Account to receive OutboundPayments to linked bank accounts over ACH rails.
	ACH *V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsACHParams `form:"ach" json:"ach,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over Fedwire or CHIPS.
	Fedwire *V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsFedwireParams `form:"fedwire" json:"fedwire,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over FPS rails.
	FPS *V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsFPSParams `form:"fps" json:"fps,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over local networks.
	Local *V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsLocalParams `form:"local" json:"local,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over RTP rails.
	RTP *V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsRTPParams `form:"rtp" json:"rtp,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA rails.
	SEPA *V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsSEPAParams `form:"sepa" json:"sepa,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over SEPA instant (real time) rails.
	SEPAInstant *V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsSEPAInstantParams `form:"sepa_instant" json:"sepa_instant,omitempty"`
	// Enables this Account to receive OutboundPayments to linked bank accounts over SWIFT.
	Swift *V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsSwiftParams `form:"swift" json:"swift,omitempty"`
}

// Capability that enable OutboundPayments to a debit card linked to this Account.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesCardsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities that enable OutboundPayments to a crypto wallet linked to this Account.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesCryptoWalletsParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Enables this Account to receive /v1/transfers into their Stripe Balance (/v1/balance). Use this capability if the Account will not be the Merchant of Record, like with Separate Charges & Transfers, or Destination Charges without on_behalf_of set.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesStripeBalanceStripeTransfersParams struct {
	// To request a new Capability for an account, pass true. There can be a delay before the requested Capability becomes active.
	Requested *bool `form:"requested" json:"requested,omitempty"`
}

// Capabilities that enable the recipient to manage their Stripe Balance (/v1/balance).
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesStripeBalanceParams struct {
	// Enables this Account to receive /v1/transfers into their Stripe Balance (/v1/balance). Use this capability if the Account will not be the Merchant of Record, like with Separate Charges & Transfers, or Destination Charges without on_behalf_of set.
	StripeTransfers *V2CoreAccountUpdateConfigurationRecipientCapabilitiesStripeBalanceStripeTransfersParams `form:"stripe_transfers" json:"stripe_transfers,omitempty"`
}

// Capabilities to request on the Recipient Configuration.
type V2CoreAccountUpdateConfigurationRecipientCapabilitiesParams struct {
	// Capabilities that enable OutboundPayments to a bank account linked to this Account.
	BankAccounts *V2CoreAccountUpdateConfigurationRecipientCapabilitiesBankAccountsParams `form:"bank_accounts" json:"bank_accounts,omitempty"`
	// Capability that enable OutboundPayments to a debit card linked to this Account.
	Cards *V2CoreAccountUpdateConfigurationRecipientCapabilitiesCardsParams `form:"cards" json:"cards,omitempty"`
	// Capabilities that enable OutboundPayments to a crypto wallet linked to this Account.
	CryptoWallets *V2CoreAccountUpdateConfigurationRecipientCapabilitiesCryptoWalletsParams `form:"crypto_wallets" json:"crypto_wallets,omitempty"`
	// Capabilities that enable the recipient to manage their Stripe Balance (/v1/balance).
	StripeBalance *V2CoreAccountUpdateConfigurationRecipientCapabilitiesStripeBalanceParams `form:"stripe_balance" json:"stripe_balance,omitempty"`
}

// The Recipient Configuration allows the Account to receive funds from you.
type V2CoreAccountUpdateConfigurationRecipientParams struct {
	// Represents the state of the configuration, and can be updated to deactivate or re-apply a configuration.
	Applied *bool `form:"applied" json:"applied,omitempty"`
	// Capabilities to request on the Recipient Configuration.
	Capabilities *V2CoreAccountUpdateConfigurationRecipientCapabilitiesParams `form:"capabilities" json:"capabilities,omitempty"`
}

// An Account Configuration which allows the Account to take on a key persona across Stripe products.
type V2CoreAccountUpdateConfigurationParams struct {
	// The Customer Configuration allows the Account to be charged.
	Customer *V2CoreAccountUpdateConfigurationCustomerParams `form:"customer" json:"customer,omitempty"`
	// Enables the Account to act as a connected account and collect payments facilitated by a Connect platform. You must onboard your platform to Connect before you can add this configuration to your connected accounts. Utilize this configuration when the Account will be the Merchant of Record, like with Direct charges or Destination Charges with on_behalf_of set.
	Merchant *V2CoreAccountUpdateConfigurationMerchantParams `form:"merchant" json:"merchant,omitempty"`
	// The Money Manager Configuration allows the Account to store and move funds using FinancialAccounts.
	MoneyManager *V2CoreAccountUpdateConfigurationMoneyManagerParams `form:"money_manager" json:"money_manager,omitempty"`
	// The Recipient Configuration allows the Account to receive funds from you.
	Recipient *V2CoreAccountUpdateConfigurationRecipientParams `form:"recipient" json:"recipient,omitempty"`
}

// Account profile information.
type V2CoreAccountUpdateDefaultsProfileParams struct {
	// The business's publicly-available website.
	BusinessURL *string `form:"business_url" json:"business_url,omitempty"`
	// The name which is used by the business.
	DoingBusinessAs *string `form:"doing_business_as" json:"doing_business_as,omitempty"`
	// Internal-only description of the product sold or service provided by the business. It's used by Stripe for risk and underwriting purposes.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
}

// Default responsibilities held by either Stripe or the platform.
type V2CoreAccountUpdateDefaultsResponsibilitiesParams struct {
	// Controls who pays Stripe fees for direct charges and other pricing-control-eligible Stripe products. For new integrations, setting `losses_collector=application` requires `fees_collector=application`; legacy Custom and Express accounts can also use `application_custom` or `application_express`. For destination charges and separate charges and transfers, Stripe bills the platform regardless of this setting. Learn more about [fee behavior on connected accounts](https://docs.stripe.com/connect/direct-charges-fee-payer-behavior), including application fees and pricing considerations. Set this value when adding an applicable configuration to the account. You can't change it after it's set.
	FeesCollector *string `form:"fees_collector" json:"fees_collector"`
	// Controls who is responsible for payment-related negative balances on this account. The platform remains liable for negative balances on its own account. To use Stripe negative balance liability, your integration must meet [Managed Risk requirements](https://docs.stripe.com/connect/risk-management/managed-risk). Set this value when adding an applicable configuration to the account. You can't change it after it's set.
	LossesCollector *string `form:"losses_collector" json:"losses_collector"`
}

// Default values to be used on Account Configurations.
type V2CoreAccountUpdateDefaultsParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The Account's preferred locales (languages), ordered by preference.
	Locales []*string `form:"locales" json:"locales,omitempty"`
	// Default payout methods per currency. Keys are three-letter [ISO currency codes](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Values are v2 Payout Method IDs.
	PayoutMethods map[string]string `form:"payout_methods" json:"payout_methods,omitempty"`
	// Account profile information.
	Profile *V2CoreAccountUpdateDefaultsProfileParams `form:"profile" json:"profile,omitempty"`
	// Default responsibilities held by either Stripe or the platform.
	Responsibilities *V2CoreAccountUpdateDefaultsResponsibilitiesParams `form:"responsibilities" json:"responsibilities,omitempty"`
	// The Account's local timezone. A list of possible time zone values is maintained at the [IANA Time Zone Database](https://www.iana.org/time-zones).
	Timezone *string `form:"timezone" json:"timezone,omitempty"`
}

// This hash is used to attest that the directors information provided to Stripe is both current and correct.
type V2CoreAccountUpdateIdentityAttestationsDirectorshipDeclarationParams struct {
	// The time marking when the director attestation was made. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the director attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the director attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
type V2CoreAccountUpdateIdentityAttestationsOwnershipDeclarationParams struct {
	// The time marking when the beneficial owner attestation was made. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the beneficial owner attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the beneficial owner attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Attestation that all Persons with a specific Relationship value have been provided.
type V2CoreAccountUpdateIdentityAttestationsPersonsProvidedParams struct {
	// Whether the company's directors have been provided. Set this Boolean to true after creating all the company's directors with the [Persons API](https://docs.stripe.com/api/v2/core/persons/create).
	Directors *bool `form:"directors" json:"directors,omitempty"`
	// Whether the company's executives have been provided. Set this Boolean to true after creating all the company's executives with the [Persons API](https://docs.stripe.com/api/v2/core/persons/create).
	Executives *bool `form:"executives" json:"executives,omitempty"`
	// Whether the company's owners have been provided. Set this Boolean to true after creating all the company's owners with the [Persons API](https://docs.stripe.com/api/v2/core/persons/create).
	Owners *bool `form:"owners" json:"owners,omitempty"`
	// Reason for why the company is exempt from providing ownership information.
	OwnershipExemptionReason *string `form:"ownership_exemption_reason" json:"ownership_exemption_reason,omitempty"`
}

// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
type V2CoreAccountUpdateIdentityAttestationsRepresentativeDeclarationParams struct {
	// The time marking when the representative attestation was made. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the representative attestation was made.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the representative attestation was made.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Details on the Account's acceptance of the Stripe Services Agreement.
type V2CoreAccountUpdateIdentityAttestationsTermsOfServiceAccountParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Details on the Account's acceptance of Crypto-specific terms of service.
type V2CoreAccountUpdateIdentityAttestationsTermsOfServiceCryptoMoneyManagerParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Details on the Account's acceptance of ZeroHash recipient-specific terms of service.
type V2CoreAccountUpdateIdentityAttestationsTermsOfServiceCryptoTransfersZerohashRecipientParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Details on the Account's acceptance of Treasury-specific terms of service.
type V2CoreAccountUpdateIdentityAttestationsTermsOfServiceMoneyManagerParams struct {
	// The time when the Account's representative accepted the terms of service. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Date *time.Time `form:"date" json:"date,omitempty"`
	// The IP address from which the Account's representative accepted the terms of service.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the Account's representative accepted the terms of service.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Attestations of accepted terms of service agreements.
type V2CoreAccountUpdateIdentityAttestationsTermsOfServiceParams struct {
	// Details on the Account's acceptance of the Stripe Services Agreement.
	Account *V2CoreAccountUpdateIdentityAttestationsTermsOfServiceAccountParams `form:"account" json:"account,omitempty"`
	// Details on the Account's acceptance of Crypto-specific terms of service.
	CryptoMoneyManager *V2CoreAccountUpdateIdentityAttestationsTermsOfServiceCryptoMoneyManagerParams `form:"crypto_money_manager" json:"crypto_money_manager,omitempty"`
	// Details on the Account's acceptance of ZeroHash recipient-specific terms of service.
	CryptoTransfersZerohashRecipient *V2CoreAccountUpdateIdentityAttestationsTermsOfServiceCryptoTransfersZerohashRecipientParams `form:"crypto_transfers_zerohash_recipient" json:"crypto_transfers_zerohash_recipient,omitempty"`
	// Details on the Account's acceptance of Treasury-specific terms of service.
	MoneyManager *V2CoreAccountUpdateIdentityAttestationsTermsOfServiceMoneyManagerParams `form:"money_manager" json:"money_manager,omitempty"`
}

// Attestations from the identity's key people, e.g. owners, executives, directors, representatives.
type V2CoreAccountUpdateIdentityAttestationsParams struct {
	// This hash is used to attest that the directors information provided to Stripe is both current and correct.
	DirectorshipDeclaration *V2CoreAccountUpdateIdentityAttestationsDirectorshipDeclarationParams `form:"directorship_declaration" json:"directorship_declaration,omitempty"`
	// This hash is used to attest that the beneficial owner information provided to Stripe is both current and correct.
	OwnershipDeclaration *V2CoreAccountUpdateIdentityAttestationsOwnershipDeclarationParams `form:"ownership_declaration" json:"ownership_declaration,omitempty"`
	// Attestation that all Persons with a specific Relationship value have been provided.
	PersonsProvided *V2CoreAccountUpdateIdentityAttestationsPersonsProvidedParams `form:"persons_provided" json:"persons_provided,omitempty"`
	// This hash is used to attest that the representative is authorized to act as the representative of their legal entity.
	RepresentativeDeclaration *V2CoreAccountUpdateIdentityAttestationsRepresentativeDeclarationParams `form:"representative_declaration" json:"representative_declaration,omitempty"`
	// Attestations of accepted terms of service agreements.
	TermsOfService *V2CoreAccountUpdateIdentityAttestationsTermsOfServiceParams `form:"terms_of_service" json:"terms_of_service,omitempty"`
}

// Additional addresses associated with the business.
type V2CoreAccountUpdateIdentityBusinessDetailsAdditionalAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Purpose of additional address.
	Purpose *string `form:"purpose" json:"purpose"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The business registration address of the business entity.
type V2CoreAccountUpdateIdentityBusinessDetailsAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The business gross annual revenue for its preceding fiscal year.
type V2CoreAccountUpdateIdentityBusinessDetailsAnnualRevenueParams struct {
	// The amount, as a non-negative integer `value` in the smallest currency unit and its `currency`.
	Amount *Amount `form:"amount" json:"amount,omitempty"`
	// The close-out date of the preceding fiscal year in ISO 8601 format. E.g. 2023-12-31 for the 31st of December, 2023.
	FiscalYearEnd *string `form:"fiscal_year_end" json:"fiscal_year_end,omitempty"`
}

// One or more documents that support the bank account ownership verification requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsBankAccountOwnershipVerificationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of a company's license to operate.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyLicenseParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents showing the company's Memorandum of Association.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyMemorandumOfAssociationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Certain countries only: One or more documents showing the ministerial decree legalizing the company's establishment.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyMinisterialDecreeParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyRegistrationVerificationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of a company's tax ID.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyTaxIDVerificationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsPrimaryVerificationFrontBackParams struct {
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the back of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the front of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// A document verifying the business.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsPrimaryVerificationParams struct {
	// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
	FrontBack *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsPrimaryVerificationFrontBackParams `form:"front_back" json:"front_back"`
	// The format of the verification document. Currently supports `front_back` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of address.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfAddressParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents that demonstrate proof of business presence.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfBusinessPresenceParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Person that is signing the document.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfRegistrationSignerParams struct {
	// Person signing the document.
	Person *string `form:"person" json:"person"`
}

// One or more documents showing the company's proof of registration with the national business registry.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfRegistrationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// Person that is signing the document.
	Signer *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfRegistrationSignerParams `form:"signer" json:"signer,omitempty"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Person that is signing the document.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipSignerParams struct {
	// Person signing the document.
	Person *string `form:"person" json:"person"`
}

// One or more documents that demonstrate proof of ultimate beneficial ownership.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// Person that is signing the document.
	Signer *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipSignerParams `form:"signer" json:"signer,omitempty"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Documents that may be submitted to satisfy various informational requests.
type V2CoreAccountUpdateIdentityBusinessDetailsDocumentsParams struct {
	// One or more documents that support the bank account ownership verification requirement. Must be a document associated with the account's primary active bank account that displays the last 4 digits of the account number, either a statement or a check.
	BankAccountOwnershipVerification *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsBankAccountOwnershipVerificationParams `form:"bank_account_ownership_verification" json:"bank_account_ownership_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's license to operate.
	CompanyLicense *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyLicenseParams `form:"company_license" json:"company_license,omitempty"`
	// One or more documents showing the company's Memorandum of Association.
	CompanyMemorandumOfAssociation *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyMemorandumOfAssociationParams `form:"company_memorandum_of_association" json:"company_memorandum_of_association,omitempty"`
	// Certain countries only: One or more documents showing the ministerial decree legalizing the company's establishment.
	CompanyMinisterialDecree *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyMinisterialDecreeParams `form:"company_ministerial_decree" json:"company_ministerial_decree,omitempty"`
	// One or more documents that demonstrate proof of a company's registration with the appropriate local authorities.
	CompanyRegistrationVerification *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyRegistrationVerificationParams `form:"company_registration_verification" json:"company_registration_verification,omitempty"`
	// One or more documents that demonstrate proof of a company's tax ID.
	CompanyTaxIDVerification *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsCompanyTaxIDVerificationParams `form:"company_tax_id_verification" json:"company_tax_id_verification,omitempty"`
	// A document verifying the business.
	PrimaryVerification *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsPrimaryVerificationParams `form:"primary_verification" json:"primary_verification,omitempty"`
	// One or more documents that demonstrate proof of address.
	ProofOfAddress *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfAddressParams `form:"proof_of_address" json:"proof_of_address,omitempty"`
	// One or more documents that demonstrate proof of business presence.
	ProofOfBusinessPresence *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfBusinessPresenceParams `form:"proof_of_business_presence" json:"proof_of_business_presence,omitempty"`
	// One or more documents showing the company's proof of registration with the national business registry.
	ProofOfRegistration *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfRegistrationParams `form:"proof_of_registration" json:"proof_of_registration,omitempty"`
	// One or more documents that demonstrate proof of ultimate beneficial ownership.
	ProofOfUltimateBeneficialOwnership *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipParams `form:"proof_of_ultimate_beneficial_ownership" json:"proof_of_ultimate_beneficial_ownership,omitempty"`
}

// The ID numbers of a business entity.
type V2CoreAccountUpdateIdentityBusinessDetailsIDNumberParams struct {
	// The registrar of the ID number (Only valid for DE ID number types).
	Registrar *string `form:"registrar" json:"registrar,omitempty"`
	// Open Enum. The ID number type of a business entity.
	Type *string `form:"type" json:"type"`
	// The value of the ID number.
	Value *string `form:"value" json:"value"`
}

// An estimate of the monthly revenue of the business.
type V2CoreAccountUpdateIdentityBusinessDetailsMonthlyEstimatedRevenueParams struct {
	// The amount, as a non-negative integer `value` in the smallest currency unit and its `currency`.
	Amount *Amount `form:"amount" json:"amount,omitempty"`
}

// When the business was incorporated or registered.
type V2CoreAccountUpdateIdentityBusinessDetailsRegistrationDateParams struct {
	// The day of registration, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of registration, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of registration.
	Year *int64 `form:"year" json:"year"`
}

// Kana Address.
type V2CoreAccountUpdateIdentityBusinessDetailsScriptAddressesKanaParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Kanji Address.
type V2CoreAccountUpdateIdentityBusinessDetailsScriptAddressesKanjiParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The business registration address of the business entity in non latin script.
type V2CoreAccountUpdateIdentityBusinessDetailsScriptAddressesParams struct {
	// Kana Address.
	Kana *V2CoreAccountUpdateIdentityBusinessDetailsScriptAddressesKanaParams `form:"kana" json:"kana,omitempty"`
	// Kanji Address.
	Kanji *V2CoreAccountUpdateIdentityBusinessDetailsScriptAddressesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Chinese name. The registered name can't exceed 32 characters.
type V2CoreAccountUpdateIdentityBusinessDetailsScriptNamesChineseParams struct {
	// Registered name of the business.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
}

// Kana name.
type V2CoreAccountUpdateIdentityBusinessDetailsScriptNamesKanaParams struct {
	// Registered name of the business.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
}

// Kanji name.
type V2CoreAccountUpdateIdentityBusinessDetailsScriptNamesKanjiParams struct {
	// Registered name of the business.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
}

// The business legal name in non latin script.
type V2CoreAccountUpdateIdentityBusinessDetailsScriptNamesParams struct {
	// Chinese name. The registered name can't exceed 32 characters.
	Chinese *V2CoreAccountUpdateIdentityBusinessDetailsScriptNamesChineseParams `form:"chinese" json:"chinese,omitempty"`
	// Kana name.
	Kana *V2CoreAccountUpdateIdentityBusinessDetailsScriptNamesKanaParams `form:"kana" json:"kana,omitempty"`
	// Kanji name.
	Kanji *V2CoreAccountUpdateIdentityBusinessDetailsScriptNamesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Information about the company or business.
type V2CoreAccountUpdateIdentityBusinessDetailsParams struct {
	// Additional addresses associated with the business.
	AdditionalAddresses []*V2CoreAccountUpdateIdentityBusinessDetailsAdditionalAddressParams `form:"additional_addresses" json:"additional_addresses,omitempty"`
	// The business registration address of the business entity.
	Address *V2CoreAccountUpdateIdentityBusinessDetailsAddressParams `form:"address" json:"address,omitempty"`
	// The business gross annual revenue for its preceding fiscal year.
	AnnualRevenue *V2CoreAccountUpdateIdentityBusinessDetailsAnnualRevenueParams `form:"annual_revenue" json:"annual_revenue,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *V2CoreAccountUpdateIdentityBusinessDetailsDocumentsParams `form:"documents" json:"documents,omitempty"`
	// Estimated maximum number of workers currently engaged by the business (including employees, contractors, and vendors).
	EstimatedWorkerCount *int64 `form:"estimated_worker_count" json:"estimated_worker_count,omitempty"`
	// The ID numbers of a business entity.
	IDNumbers []*V2CoreAccountUpdateIdentityBusinessDetailsIDNumberParams `form:"id_numbers" json:"id_numbers,omitempty"`
	// An estimate of the monthly revenue of the business.
	MonthlyEstimatedRevenue *V2CoreAccountUpdateIdentityBusinessDetailsMonthlyEstimatedRevenueParams `form:"monthly_estimated_revenue" json:"monthly_estimated_revenue,omitempty"`
	// The phone number of the Business Entity.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// The business legal name.
	RegisteredName *string `form:"registered_name" json:"registered_name,omitempty"`
	// When the business was incorporated or registered.
	RegistrationDate *V2CoreAccountUpdateIdentityBusinessDetailsRegistrationDateParams `form:"registration_date" json:"registration_date,omitempty"`
	// The business registration address of the business entity in non latin script.
	ScriptAddresses *V2CoreAccountUpdateIdentityBusinessDetailsScriptAddressesParams `form:"script_addresses" json:"script_addresses,omitempty"`
	// The business legal name in non latin script.
	ScriptNames *V2CoreAccountUpdateIdentityBusinessDetailsScriptNamesParams `form:"script_names" json:"script_names,omitempty"`
	// The category identifying the legal structure of the business.
	Structure *string `form:"structure" json:"structure,omitempty"`
}

// Additional addresses associated with the individual.
type V2CoreAccountUpdateIdentityIndividualAdditionalAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Purpose of additional address.
	Purpose *string `form:"purpose" json:"purpose"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Additional names (e.g. aliases) associated with the individual.
type V2CoreAccountUpdateIdentityIndividualAdditionalNameParams struct {
	// The person's full name.
	FullName *string `form:"full_name" json:"full_name,omitempty"`
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The purpose or type of the additional name.
	Purpose *string `form:"purpose" json:"purpose"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// The individual's residential address.
type V2CoreAccountUpdateIdentityIndividualAddressParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The individual's date of birth.
type V2CoreAccountUpdateIdentityIndividualDateOfBirthParams struct {
	// The day of the birth.
	Day *int64 `form:"day" json:"day"`
	// The month of birth.
	Month *int64 `form:"month" json:"month"`
	// The year of birth.
	Year *int64 `form:"year" json:"year"`
}

// One or more documents that demonstrate proof that this person is authorized to represent the company.
type V2CoreAccountUpdateIdentityIndividualDocumentsCompanyAuthorizationParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents showing the person's passport page with photo and personal data.
type V2CoreAccountUpdateIdentityIndividualDocumentsPassportParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
type V2CoreAccountUpdateIdentityIndividualDocumentsPrimaryVerificationFrontBackParams struct {
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the back of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the front of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// An identifying document showing the person's name, either a passport or local ID card.
type V2CoreAccountUpdateIdentityIndividualDocumentsPrimaryVerificationParams struct {
	// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
	FrontBack *V2CoreAccountUpdateIdentityIndividualDocumentsPrimaryVerificationFrontBackParams `form:"front_back" json:"front_back"`
	// The format of the verification document. Currently supports `front_back` only.
	Type *string `form:"type" json:"type"`
}

// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
type V2CoreAccountUpdateIdentityIndividualDocumentsSecondaryVerificationFrontBackParams struct {
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the back of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// A [file upload](https://docs.stripe.com/api/files/create) token representing the front of the verification document. The purpose of the uploaded file should be 'identity_document'. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
type V2CoreAccountUpdateIdentityIndividualDocumentsSecondaryVerificationParams struct {
	// The [file upload](https://docs.stripe.com/api/files/create) tokens referring to each side of the document.
	FrontBack *V2CoreAccountUpdateIdentityIndividualDocumentsSecondaryVerificationFrontBackParams `form:"front_back" json:"front_back"`
	// The format of the verification document. Currently supports `front_back` only.
	Type *string `form:"type" json:"type"`
}

// One or more documents showing the person's visa required for living in the country where they are residing.
type V2CoreAccountUpdateIdentityIndividualDocumentsVisaParams struct {
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api/files/create) with a purpose value of `account_requirement`.
	Files []*string `form:"files" json:"files"`
	// The format of the document. Currently supports `files` only.
	Type *string `form:"type" json:"type"`
}

// Documents that may be submitted to satisfy various informational requests.
type V2CoreAccountUpdateIdentityIndividualDocumentsParams struct {
	// One or more documents that demonstrate proof that this person is authorized to represent the company.
	CompanyAuthorization *V2CoreAccountUpdateIdentityIndividualDocumentsCompanyAuthorizationParams `form:"company_authorization" json:"company_authorization,omitempty"`
	// One or more documents showing the person's passport page with photo and personal data.
	Passport *V2CoreAccountUpdateIdentityIndividualDocumentsPassportParams `form:"passport" json:"passport,omitempty"`
	// An identifying document showing the person's name, either a passport or local ID card.
	PrimaryVerification *V2CoreAccountUpdateIdentityIndividualDocumentsPrimaryVerificationParams `form:"primary_verification" json:"primary_verification,omitempty"`
	// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
	SecondaryVerification *V2CoreAccountUpdateIdentityIndividualDocumentsSecondaryVerificationParams `form:"secondary_verification" json:"secondary_verification,omitempty"`
	// One or more documents showing the person's visa required for living in the country where they are residing.
	Visa *V2CoreAccountUpdateIdentityIndividualDocumentsVisaParams `form:"visa" json:"visa,omitempty"`
}

// The identification numbers (e.g., SSN) associated with the individual.
type V2CoreAccountUpdateIdentityIndividualIDNumberParams struct {
	// The ID number type of an individual.
	Type *string `form:"type" json:"type"`
	// The value of the ID number.
	Value *string `form:"value" json:"value"`
}

// The relationship that this individual has with the account's identity.
type V2CoreAccountUpdateIdentityIndividualRelationshipParams struct {
	// Whether the person is a director of the account's identity. Directors are typically members of the governing board of the company, or responsible for ensuring the company meets its regulatory obligations.
	Director *bool `form:"director" json:"director,omitempty"`
	// Whether the person has significant responsibility to control, manage, or direct the organization.
	Executive *bool `form:"executive" json:"executive,omitempty"`
	// Whether the person is an owner of the account's identity.
	Owner *bool `form:"owner" json:"owner,omitempty"`
	// The percent owned by the person of the account's legal entity.
	PercentOwnership *decimal.Decimal `form:"percent_ownership" json:"percent_ownership,omitempty"`
	// The person's title (e.g., CEO, Support Engineer).
	Title *string `form:"title" json:"title,omitempty"`
}

// Kana Address.
type V2CoreAccountUpdateIdentityIndividualScriptAddressesKanaParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// Kanji Address.
type V2CoreAccountUpdateIdentityIndividualScriptAddressesKanjiParams struct {
	// City, district, suburb, town, or village.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Address line 1 (e.g., street, PO Box, or company name).
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Address line 2 (e.g., apartment, suite, unit, or building).
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// ZIP or postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// State, county, province, or region.
	State *string `form:"state" json:"state,omitempty"`
	// Town or district.
	Town *string `form:"town" json:"town,omitempty"`
}

// The script addresses (e.g., non-Latin characters) associated with the individual.
type V2CoreAccountUpdateIdentityIndividualScriptAddressesParams struct {
	// Kana Address.
	Kana *V2CoreAccountUpdateIdentityIndividualScriptAddressesKanaParams `form:"kana" json:"kana,omitempty"`
	// Kanji Address.
	Kanji *V2CoreAccountUpdateIdentityIndividualScriptAddressesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Persons name in Chinese script. The surname and given name combined can't exceed 32 characters.
type V2CoreAccountUpdateIdentityIndividualScriptNamesChineseParams struct {
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// Persons name in kana script.
type V2CoreAccountUpdateIdentityIndividualScriptNamesKanaParams struct {
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// Persons name in kanji script.
type V2CoreAccountUpdateIdentityIndividualScriptNamesKanjiParams struct {
	// The person's first or given name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The person's last or family name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// The individuals primary name in non latin script.
type V2CoreAccountUpdateIdentityIndividualScriptNamesParams struct {
	// Persons name in Chinese script. The surname and given name combined can't exceed 32 characters.
	Chinese *V2CoreAccountUpdateIdentityIndividualScriptNamesChineseParams `form:"chinese" json:"chinese,omitempty"`
	// Persons name in kana script.
	Kana *V2CoreAccountUpdateIdentityIndividualScriptNamesKanaParams `form:"kana" json:"kana,omitempty"`
	// Persons name in kanji script.
	Kanji *V2CoreAccountUpdateIdentityIndividualScriptNamesKanjiParams `form:"kanji" json:"kanji,omitempty"`
}

// Information about the individual represented by the Account. This property is `null` unless `entity_type` is set to `individual`.
type V2CoreAccountUpdateIdentityIndividualParams struct {
	// Additional addresses associated with the individual.
	AdditionalAddresses []*V2CoreAccountUpdateIdentityIndividualAdditionalAddressParams `form:"additional_addresses" json:"additional_addresses,omitempty"`
	// Additional names (e.g. aliases) associated with the individual.
	AdditionalNames []*V2CoreAccountUpdateIdentityIndividualAdditionalNameParams `form:"additional_names" json:"additional_names,omitempty"`
	// The individual's residential address.
	Address *V2CoreAccountUpdateIdentityIndividualAddressParams `form:"address" json:"address,omitempty"`
	// The individual's date of birth.
	DateOfBirth *V2CoreAccountUpdateIdentityIndividualDateOfBirthParams `form:"date_of_birth" json:"date_of_birth,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *V2CoreAccountUpdateIdentityIndividualDocumentsParams `form:"documents" json:"documents,omitempty"`
	// The individual's email address. Use `contact_email` as the primary contact email for this Account.
	Email *string `form:"email" json:"email,omitempty"`
	// The individual's first name.
	GivenName *string `form:"given_name" json:"given_name,omitempty"`
	// The identification numbers (e.g., SSN) associated with the individual.
	IDNumbers []*V2CoreAccountUpdateIdentityIndividualIDNumberParams `form:"id_numbers" json:"id_numbers,omitempty"`
	// The individual's gender (International regulations require either "male" or "female").
	LegalGender *string `form:"legal_gender" json:"legal_gender,omitempty"`
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]*string `form:"metadata" json:"metadata,omitempty"`
	// The countries where the individual is a national. Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Nationalities []*string `form:"nationalities" json:"nationalities,omitempty"`
	// The individual's phone number. You can include a country calling code prefixed with `+`,
	// for example `+12025550123`, or omit it, for example `2025550123`. Spaces, hyphens, periods,
	// and parentheses are optional and accepted. Numbers beginning with `+` are checked against
	// the numbering rules for their country calling code, including valid prefixes and number lengths.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// The individual's political exposure.
	PoliticalExposure *string `form:"political_exposure" json:"political_exposure,omitempty"`
	// The relationship that this individual has with the account's identity.
	Relationship *V2CoreAccountUpdateIdentityIndividualRelationshipParams `form:"relationship" json:"relationship,omitempty"`
	// The script addresses (e.g., non-Latin characters) associated with the individual.
	ScriptAddresses *V2CoreAccountUpdateIdentityIndividualScriptAddressesParams `form:"script_addresses" json:"script_addresses,omitempty"`
	// The individuals primary name in non latin script.
	ScriptNames *V2CoreAccountUpdateIdentityIndividualScriptNamesParams `form:"script_names" json:"script_names,omitempty"`
	// The individual's last name.
	Surname *string `form:"surname" json:"surname,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2CoreAccountUpdateIdentityIndividualParams) AddMetadata(key string, value *string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]*string)
	}

	p.Metadata[key] = value
}

// Information about the company, individual, and business represented by the Account.
type V2CoreAccountUpdateIdentityParams struct {
	// Attestations from the identity's key people, e.g. owners, executives, directors, representatives.
	Attestations *V2CoreAccountUpdateIdentityAttestationsParams `form:"attestations" json:"attestations,omitempty"`
	// Information about the company or business.
	BusinessDetails *V2CoreAccountUpdateIdentityBusinessDetailsParams `form:"business_details" json:"business_details,omitempty"`
	// The country in which the account holder resides, or in which the business is legally established. This should be an [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country code.
	Country *string `form:"country" json:"country,omitempty"`
	// The entity type represented by the Account. Ensure this field is accurate before adding configurations that rely on identity information, as it determines which identity fields apply and how the Account is validated.
	EntityType *string `form:"entity_type" json:"entity_type,omitempty"`
	// Information about the individual represented by the Account. This property is `null` unless `entity_type` is set to `individual`.
	Individual *V2CoreAccountUpdateIdentityIndividualParams `form:"individual" json:"individual,omitempty"`
}

// Updates the details of an Account.
type V2CoreAccountUpdateParams struct {
	Params `form:"*"`
	// The account token generated by the account token API.
	AccountToken *string `form:"account_token" json:"account_token,omitempty"`
	// An Account Configuration which allows the Account to take on a key persona across Stripe products.
	Configuration *V2CoreAccountUpdateConfigurationParams `form:"configuration" json:"configuration,omitempty"`
	// The primary contact email address for the Account.
	ContactEmail *string `form:"contact_email" json:"contact_email,omitempty"`
	// The default contact phone for the Account.
	ContactPhone *string `form:"contact_phone" json:"contact_phone,omitempty"`
	// Specifies the account's Stripe-hosted Dashboard access. Available values depend on the configurations enabled for the account. Learn more about [configuring Dashboard access](https://docs.stripe.com/connect/accounts-v2/connected-account-configuration#set-dashboard-access).
	Dashboard *string `form:"dashboard" json:"dashboard,omitempty"`
	// Default values to be used on Account Configurations.
	Defaults *V2CoreAccountUpdateDefaultsParams `form:"defaults" json:"defaults,omitempty"`
	// A descriptive name for the Account. This name will be surfaced in the Stripe Dashboard and on any invoices sent to the Account.
	DisplayName *string `form:"display_name" json:"display_name,omitempty"`
	// Information about the company, individual, and business represented by the Account.
	Identity *V2CoreAccountUpdateIdentityParams `form:"identity" json:"identity,omitempty"`
	// Additional fields to include in the response.
	Include []*string `form:"include" json:"include,omitempty"`
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]*string `form:"metadata" json:"metadata,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *V2CoreAccountUpdateParams) AddMetadata(key string, value *string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]*string)
	}

	p.Metadata[key] = value
}
