//
//
// File generated from our OpenAPI spec
//
//

// Package client provides a Stripe client for invoking APIs across all resources
//
// Deprecated: This package is deprecated. All functionality of [API] is now available in [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
package client

import (
	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/account"
	"github.com/stripe/stripe-go/v87/accountlink"
	"github.com/stripe/stripe-go/v87/accountsession"
	"github.com/stripe/stripe-go/v87/applepaydomain"
	"github.com/stripe/stripe-go/v87/applicationfee"
	appsinstall "github.com/stripe/stripe-go/v87/apps/install"
	appssecret "github.com/stripe/stripe-go/v87/apps/secret"
	"github.com/stripe/stripe-go/v87/balance"
	"github.com/stripe/stripe-go/v87/balancesettings"
	"github.com/stripe/stripe-go/v87/balancetransaction"
	"github.com/stripe/stripe-go/v87/bankaccount"
	billingalert "github.com/stripe/stripe-go/v87/billing/alert"
	billingcreditbalancesummary "github.com/stripe/stripe-go/v87/billing/creditbalancesummary"
	billingcreditbalancetransaction "github.com/stripe/stripe-go/v87/billing/creditbalancetransaction"
	billingcreditgrant "github.com/stripe/stripe-go/v87/billing/creditgrant"
	billingfeedbackoption "github.com/stripe/stripe-go/v87/billing/feedbackoption"
	billingmeter "github.com/stripe/stripe-go/v87/billing/meter"
	billingmeterevent "github.com/stripe/stripe-go/v87/billing/meterevent"
	billingmetereventadjustment "github.com/stripe/stripe-go/v87/billing/metereventadjustment"
	billingmetereventsummary "github.com/stripe/stripe-go/v87/billing/metereventsummary"
	billingportalconfiguration "github.com/stripe/stripe-go/v87/billingportal/configuration"
	billingportalsession "github.com/stripe/stripe-go/v87/billingportal/session"
	"github.com/stripe/stripe-go/v87/capability"
	"github.com/stripe/stripe-go/v87/card"
	"github.com/stripe/stripe-go/v87/cashbalance"
	"github.com/stripe/stripe-go/v87/charge"
	checkoutsession "github.com/stripe/stripe-go/v87/checkout/session"
	climateorder "github.com/stripe/stripe-go/v87/climate/order"
	climateproduct "github.com/stripe/stripe-go/v87/climate/product"
	climatesupplier "github.com/stripe/stripe-go/v87/climate/supplier"
	"github.com/stripe/stripe-go/v87/confirmationtoken"
	"github.com/stripe/stripe-go/v87/countryspec"
	"github.com/stripe/stripe-go/v87/coupon"
	"github.com/stripe/stripe-go/v87/creditnote"
	"github.com/stripe/stripe-go/v87/customer"
	"github.com/stripe/stripe-go/v87/customerbalancetransaction"
	"github.com/stripe/stripe-go/v87/customercashbalancetransaction"
	"github.com/stripe/stripe-go/v87/customersession"
	"github.com/stripe/stripe-go/v87/dispute"
	entitlementsactiveentitlement "github.com/stripe/stripe-go/v87/entitlements/activeentitlement"
	entitlementsfeature "github.com/stripe/stripe-go/v87/entitlements/feature"
	"github.com/stripe/stripe-go/v87/ephemeralkey"
	"github.com/stripe/stripe-go/v87/event"
	"github.com/stripe/stripe-go/v87/feerefund"
	"github.com/stripe/stripe-go/v87/file"
	"github.com/stripe/stripe-go/v87/filelink"
	financialconnectionsaccount "github.com/stripe/stripe-go/v87/financialconnections/account"
	financialconnectionssession "github.com/stripe/stripe-go/v87/financialconnections/session"
	financialconnectionstransaction "github.com/stripe/stripe-go/v87/financialconnections/transaction"
	forwardingrequest "github.com/stripe/stripe-go/v87/forwarding/request"
	identityverificationreport "github.com/stripe/stripe-go/v87/identity/verificationreport"
	identityverificationsession "github.com/stripe/stripe-go/v87/identity/verificationsession"
	"github.com/stripe/stripe-go/v87/invoice"
	"github.com/stripe/stripe-go/v87/invoiceitem"
	"github.com/stripe/stripe-go/v87/invoicelineitem"
	"github.com/stripe/stripe-go/v87/invoicepayment"
	"github.com/stripe/stripe-go/v87/invoicerenderingtemplate"
	issuingauthorization "github.com/stripe/stripe-go/v87/issuing/authorization"
	issuingcard "github.com/stripe/stripe-go/v87/issuing/card"
	issuingcardholder "github.com/stripe/stripe-go/v87/issuing/cardholder"
	issuingdispute "github.com/stripe/stripe-go/v87/issuing/dispute"
	issuingpersonalizationdesign "github.com/stripe/stripe-go/v87/issuing/personalizationdesign"
	issuingphysicalbundle "github.com/stripe/stripe-go/v87/issuing/physicalbundle"
	issuingtoken "github.com/stripe/stripe-go/v87/issuing/token"
	issuingtransaction "github.com/stripe/stripe-go/v87/issuing/transaction"
	"github.com/stripe/stripe-go/v87/loginlink"
	"github.com/stripe/stripe-go/v87/mandate"
	"github.com/stripe/stripe-go/v87/oauth"
	"github.com/stripe/stripe-go/v87/paymentattemptrecord"
	"github.com/stripe/stripe-go/v87/paymentintent"
	"github.com/stripe/stripe-go/v87/paymentintentamountdetailslineitem"
	"github.com/stripe/stripe-go/v87/paymentlink"
	"github.com/stripe/stripe-go/v87/paymentmethod"
	"github.com/stripe/stripe-go/v87/paymentmethodconfiguration"
	"github.com/stripe/stripe-go/v87/paymentmethoddomain"
	"github.com/stripe/stripe-go/v87/paymentrecord"
	"github.com/stripe/stripe-go/v87/paymentsource"
	"github.com/stripe/stripe-go/v87/payout"
	"github.com/stripe/stripe-go/v87/person"
	"github.com/stripe/stripe-go/v87/plan"
	"github.com/stripe/stripe-go/v87/price"
	"github.com/stripe/stripe-go/v87/product"
	productcatalogtrialoffer "github.com/stripe/stripe-go/v87/productcatalog/trialoffer"
	"github.com/stripe/stripe-go/v87/productfeature"
	"github.com/stripe/stripe-go/v87/promotioncode"
	"github.com/stripe/stripe-go/v87/quote"
	radarearlyfraudwarning "github.com/stripe/stripe-go/v87/radar/earlyfraudwarning"
	radarpaymentevaluation "github.com/stripe/stripe-go/v87/radar/paymentevaluation"
	radarvaluelist "github.com/stripe/stripe-go/v87/radar/valuelist"
	radarvaluelistitem "github.com/stripe/stripe-go/v87/radar/valuelistitem"
	"github.com/stripe/stripe-go/v87/refund"
	reportingreportrun "github.com/stripe/stripe-go/v87/reporting/reportrun"
	reportingreporttype "github.com/stripe/stripe-go/v87/reporting/reporttype"
	"github.com/stripe/stripe-go/v87/review"
	"github.com/stripe/stripe-go/v87/setupattempt"
	"github.com/stripe/stripe-go/v87/setupintent"
	"github.com/stripe/stripe-go/v87/shippingrate"
	sigmascheduledqueryrun "github.com/stripe/stripe-go/v87/sigma/scheduledqueryrun"
	"github.com/stripe/stripe-go/v87/source"
	"github.com/stripe/stripe-go/v87/sourcetransaction"
	"github.com/stripe/stripe-go/v87/subscription"
	"github.com/stripe/stripe-go/v87/subscriptionitem"
	"github.com/stripe/stripe-go/v87/subscriptionschedule"
	taxassociation "github.com/stripe/stripe-go/v87/tax/association"
	taxcalculation "github.com/stripe/stripe-go/v87/tax/calculation"
	taxlocation "github.com/stripe/stripe-go/v87/tax/location"
	taxregistration "github.com/stripe/stripe-go/v87/tax/registration"
	taxsettings "github.com/stripe/stripe-go/v87/tax/settings"
	taxtransaction "github.com/stripe/stripe-go/v87/tax/transaction"
	"github.com/stripe/stripe-go/v87/taxcode"
	"github.com/stripe/stripe-go/v87/taxid"
	"github.com/stripe/stripe-go/v87/taxrate"
	terminalconfiguration "github.com/stripe/stripe-go/v87/terminal/configuration"
	terminalconnectiontoken "github.com/stripe/stripe-go/v87/terminal/connectiontoken"
	terminallocation "github.com/stripe/stripe-go/v87/terminal/location"
	terminalonboardinglink "github.com/stripe/stripe-go/v87/terminal/onboardinglink"
	terminalreader "github.com/stripe/stripe-go/v87/terminal/reader"
	testhelpersconfirmationtoken "github.com/stripe/stripe-go/v87/testhelpers/confirmationtoken"
	testhelperscustomer "github.com/stripe/stripe-go/v87/testhelpers/customer"
	testhelpersissuingauthorization "github.com/stripe/stripe-go/v87/testhelpers/issuing/authorization"
	testhelpersissuingcard "github.com/stripe/stripe-go/v87/testhelpers/issuing/card"
	testhelpersissuingpersonalizationdesign "github.com/stripe/stripe-go/v87/testhelpers/issuing/personalizationdesign"
	testhelpersissuingtransaction "github.com/stripe/stripe-go/v87/testhelpers/issuing/transaction"
	testhelpersrefund "github.com/stripe/stripe-go/v87/testhelpers/refund"
	testhelpersterminalreader "github.com/stripe/stripe-go/v87/testhelpers/terminal/reader"
	testhelperstestclock "github.com/stripe/stripe-go/v87/testhelpers/testclock"
	testhelperstreasuryinboundtransfer "github.com/stripe/stripe-go/v87/testhelpers/treasury/inboundtransfer"
	testhelperstreasuryoutboundpayment "github.com/stripe/stripe-go/v87/testhelpers/treasury/outboundpayment"
	testhelperstreasuryoutboundtransfer "github.com/stripe/stripe-go/v87/testhelpers/treasury/outboundtransfer"
	testhelperstreasuryreceivedcredit "github.com/stripe/stripe-go/v87/testhelpers/treasury/receivedcredit"
	testhelperstreasuryreceiveddebit "github.com/stripe/stripe-go/v87/testhelpers/treasury/receiveddebit"
	threedsecureauthentication "github.com/stripe/stripe-go/v87/threedsecure/authentication"
	"github.com/stripe/stripe-go/v87/token"
	"github.com/stripe/stripe-go/v87/topup"
	"github.com/stripe/stripe-go/v87/transfer"
	"github.com/stripe/stripe-go/v87/transferreversal"
	treasurycreditreversal "github.com/stripe/stripe-go/v87/treasury/creditreversal"
	treasurydebitreversal "github.com/stripe/stripe-go/v87/treasury/debitreversal"
	treasuryfinancialaccount "github.com/stripe/stripe-go/v87/treasury/financialaccount"
	treasuryinboundtransfer "github.com/stripe/stripe-go/v87/treasury/inboundtransfer"
	treasuryoutboundpayment "github.com/stripe/stripe-go/v87/treasury/outboundpayment"
	treasuryoutboundtransfer "github.com/stripe/stripe-go/v87/treasury/outboundtransfer"
	treasuryreceivedcredit "github.com/stripe/stripe-go/v87/treasury/receivedcredit"
	treasuryreceiveddebit "github.com/stripe/stripe-go/v87/treasury/receiveddebit"
	treasurytransaction "github.com/stripe/stripe-go/v87/treasury/transaction"
	treasurytransactionentry "github.com/stripe/stripe-go/v87/treasury/transactionentry"
	v2billingmeterevent "github.com/stripe/stripe-go/v87/v2/billing/meterevent"
	v2billingmetereventadjustment "github.com/stripe/stripe-go/v87/v2/billing/metereventadjustment"
	v2billingmetereventsession "github.com/stripe/stripe-go/v87/v2/billing/metereventsession"
	v2billingmetereventstream "github.com/stripe/stripe-go/v87/v2/billing/metereventstream"
	v2coreaccount "github.com/stripe/stripe-go/v87/v2/core/account"
	v2coreaccountlink "github.com/stripe/stripe-go/v87/v2/core/accountlink"
	v2coreaccountsperson "github.com/stripe/stripe-go/v87/v2/core/accounts/person"
	v2coreaccountspersontoken "github.com/stripe/stripe-go/v87/v2/core/accounts/persontoken"
	v2coreaccounttoken "github.com/stripe/stripe-go/v87/v2/core/accounttoken"
	v2coreclaimablesandbox "github.com/stripe/stripe-go/v87/v2/core/claimablesandbox"
	v2coreevent "github.com/stripe/stripe-go/v87/v2/core/event"
	v2coreeventdestination "github.com/stripe/stripe-go/v87/v2/core/eventdestination"
	v2corevaultgbbankaccount "github.com/stripe/stripe-go/v87/v2/core/vault/gbbankaccount"
	v2corevaultusbankaccount "github.com/stripe/stripe-go/v87/v2/core/vault/usbankaccount"
	v2moneymanagementadjustment "github.com/stripe/stripe-go/v87/v2/moneymanagement/adjustment"
	v2moneymanagementfinancialaccount "github.com/stripe/stripe-go/v87/v2/moneymanagement/financialaccount"
	v2moneymanagementfinancialaddress "github.com/stripe/stripe-go/v87/v2/moneymanagement/financialaddress"
	v2moneymanagementinboundtransfer "github.com/stripe/stripe-go/v87/v2/moneymanagement/inboundtransfer"
	v2moneymanagementoutboundpayment "github.com/stripe/stripe-go/v87/v2/moneymanagement/outboundpayment"
	v2moneymanagementoutboundsetupintent "github.com/stripe/stripe-go/v87/v2/moneymanagement/outboundsetupintent"
	v2moneymanagementpayoutintent "github.com/stripe/stripe-go/v87/v2/moneymanagement/payoutintent"
	v2moneymanagementpayoutmethod "github.com/stripe/stripe-go/v87/v2/moneymanagement/payoutmethod"
	v2moneymanagementpayoutmethodsbankaccountspec "github.com/stripe/stripe-go/v87/v2/moneymanagement/payoutmethodsbankaccountspec"
	v2moneymanagementreceivedcredit "github.com/stripe/stripe-go/v87/v2/moneymanagement/receivedcredit"
	v2moneymanagementrecipientverification "github.com/stripe/stripe-go/v87/v2/moneymanagement/recipientverification"
	v2moneymanagementtesthelpersfinancialaddress "github.com/stripe/stripe-go/v87/v2/moneymanagement/testhelpers/financialaddress"
	v2moneymanagementtransaction "github.com/stripe/stripe-go/v87/v2/moneymanagement/transaction"
	v2moneymanagementtransactionentry "github.com/stripe/stripe-go/v87/v2/moneymanagement/transactionentry"
	v2testhelpersmoneymanagement "github.com/stripe/stripe-go/v87/v2/testhelpers/moneymanagement"
	"github.com/stripe/stripe-go/v87/webhookendpoint"
)

// API is the Stripe client. It contains all the different resources available.
//
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type API struct {
	// AccountLinks is the client used to invoke /v1/account_links APIs.
	AccountLinks *accountlink.Client
	// Accounts is the client used to invoke /v1/accounts APIs.
	Accounts *account.Client
	// AccountSessions is the client used to invoke /v1/account_sessions APIs.
	AccountSessions *accountsession.Client
	// ApplePayDomains is the client used to invoke /v1/apple_pay/domains APIs.
	ApplePayDomains *applepaydomain.Client
	// ApplicationFees is the client used to invoke /v1/application_fees APIs.
	ApplicationFees *applicationfee.Client
	// AppsInstalls is the client used to invoke /v1/apps/installs APIs.
	AppsInstalls *appsinstall.Client
	// AppsSecrets is the client used to invoke /v1/apps/secrets APIs.
	AppsSecrets *appssecret.Client
	// Balance is the client used to invoke /v1/balance APIs.
	Balance *balance.Client
	// BalanceSettings is the client used to invoke /v1/balance_settings APIs.
	BalanceSettings *balancesettings.Client
	// BalanceTransactions is the client used to invoke /v1/balance_transactions APIs.
	BalanceTransactions *balancetransaction.Client
	// BankAccounts is the client used to invoke /v1/accounts/{account}/external_accounts APIs.
	BankAccounts *bankaccount.Client
	// BillingAlerts is the client used to invoke /v1/billing/alerts APIs.
	BillingAlerts *billingalert.Client
	// BillingCreditBalanceSummary is the client used to invoke /v1/billing/credit_balance_summary APIs.
	BillingCreditBalanceSummary *billingcreditbalancesummary.Client
	// BillingCreditBalanceTransactions is the client used to invoke /v1/billing/credit_balance_transactions APIs.
	BillingCreditBalanceTransactions *billingcreditbalancetransaction.Client
	// BillingCreditGrants is the client used to invoke /v1/billing/credit_grants APIs.
	BillingCreditGrants *billingcreditgrant.Client
	// BillingFeedbackOptions is the client used to invoke /v1/billing/feedback_options APIs.
	BillingFeedbackOptions *billingfeedbackoption.Client
	// BillingMeterEventAdjustments is the client used to invoke /v1/billing/meter_event_adjustments APIs.
	BillingMeterEventAdjustments *billingmetereventadjustment.Client
	// BillingMeterEvents is the client used to invoke /v1/billing/meter_events APIs.
	BillingMeterEvents *billingmeterevent.Client
	// BillingMeterEventSummaries is the client used to invoke /v1/billing/meters/{id}/event_summaries APIs.
	BillingMeterEventSummaries *billingmetereventsummary.Client
	// BillingMeters is the client used to invoke /v1/billing/meters APIs.
	BillingMeters *billingmeter.Client
	// BillingPortalConfigurations is the client used to invoke /v1/billing_portal/configurations APIs.
	BillingPortalConfigurations *billingportalconfiguration.Client
	// BillingPortalSessions is the client used to invoke /v1/billing_portal/sessions APIs.
	BillingPortalSessions *billingportalsession.Client
	// Capabilities is the client used to invoke /v1/accounts/{account}/capabilities APIs.
	Capabilities *capability.Client
	// Cards is the client used to invoke /v1/accounts/{account}/external_accounts APIs.
	Cards *card.Client
	// CashBalances is the client used to invoke /v1/customers/{customer}/cash_balance APIs.
	CashBalances *cashbalance.Client
	// Charges is the client used to invoke /v1/charges APIs.
	Charges *charge.Client
	// CheckoutSessions is the client used to invoke /v1/checkout/sessions APIs.
	CheckoutSessions *checkoutsession.Client
	// ClimateOrders is the client used to invoke /v1/climate/orders APIs.
	ClimateOrders *climateorder.Client
	// ClimateProducts is the client used to invoke /v1/climate/products APIs.
	ClimateProducts *climateproduct.Client
	// ClimateSuppliers is the client used to invoke /v1/climate/suppliers APIs.
	ClimateSuppliers *climatesupplier.Client
	// ConfirmationTokens is the client used to invoke /v1/confirmation_tokens APIs.
	ConfirmationTokens *confirmationtoken.Client
	// CountrySpecs is the client used to invoke /v1/country_specs APIs.
	CountrySpecs *countryspec.Client
	// Coupons is the client used to invoke /v1/coupons APIs.
	Coupons *coupon.Client
	// CreditNotes is the client used to invoke /v1/credit_notes APIs.
	CreditNotes *creditnote.Client
	// CustomerBalanceTransactions is the client used to invoke /v1/customers/{customer}/balance_transactions APIs.
	CustomerBalanceTransactions *customerbalancetransaction.Client
	// CustomerCashBalanceTransactions is the client used to invoke /v1/customers/{customer}/cash_balance_transactions APIs.
	CustomerCashBalanceTransactions *customercashbalancetransaction.Client
	// Customers is the client used to invoke /v1/customers APIs.
	Customers *customer.Client
	// CustomerSessions is the client used to invoke /v1/customer_sessions APIs.
	CustomerSessions *customersession.Client
	// Disputes is the client used to invoke /v1/disputes APIs.
	Disputes *dispute.Client
	// EntitlementsActiveEntitlements is the client used to invoke /v1/entitlements/active_entitlements APIs.
	EntitlementsActiveEntitlements *entitlementsactiveentitlement.Client
	// EntitlementsFeatures is the client used to invoke /v1/entitlements/features APIs.
	EntitlementsFeatures *entitlementsfeature.Client
	// EphemeralKeys is the client used to invoke /v1/ephemeral_keys APIs.
	EphemeralKeys *ephemeralkey.Client
	// Events is the client used to invoke /v1/events APIs.
	Events *event.Client
	// FeeRefunds is the client used to invoke /v1/application_fees/{id}/refunds APIs.
	FeeRefunds *feerefund.Client
	// FileLinks is the client used to invoke /v1/file_links APIs.
	FileLinks *filelink.Client
	// Files is the client used to invoke /v1/files APIs.
	Files *file.Client
	// FinancialConnectionsAccounts is the client used to invoke /v1/financial_connections/accounts APIs.
	FinancialConnectionsAccounts *financialconnectionsaccount.Client
	// FinancialConnectionsSessions is the client used to invoke /v1/financial_connections/sessions APIs.
	FinancialConnectionsSessions *financialconnectionssession.Client
	// FinancialConnectionsTransactions is the client used to invoke /v1/financial_connections/transactions APIs.
	FinancialConnectionsTransactions *financialconnectionstransaction.Client
	// ForwardingRequests is the client used to invoke /v1/forwarding/requests APIs.
	ForwardingRequests *forwardingrequest.Client
	// IdentityVerificationReports is the client used to invoke /v1/identity/verification_reports APIs.
	IdentityVerificationReports *identityverificationreport.Client
	// IdentityVerificationSessions is the client used to invoke /v1/identity/verification_sessions APIs.
	IdentityVerificationSessions *identityverificationsession.Client
	// InvoiceItems is the client used to invoke /v1/invoiceitems APIs.
	InvoiceItems *invoiceitem.Client
	// InvoiceLineItems is the client used to invoke /v1/invoices/{invoice}/lines APIs.
	InvoiceLineItems *invoicelineitem.Client
	// InvoicePayments is the client used to invoke /v1/invoice_payments APIs.
	InvoicePayments *invoicepayment.Client
	// InvoiceRenderingTemplates is the client used to invoke /v1/invoice_rendering_templates APIs.
	InvoiceRenderingTemplates *invoicerenderingtemplate.Client
	// Invoices is the client used to invoke /v1/invoices APIs.
	Invoices *invoice.Client
	// IssuingAuthorizations is the client used to invoke /v1/issuing/authorizations APIs.
	IssuingAuthorizations *issuingauthorization.Client
	// IssuingCardholders is the client used to invoke /v1/issuing/cardholders APIs.
	IssuingCardholders *issuingcardholder.Client
	// IssuingCards is the client used to invoke /v1/issuing/cards APIs.
	IssuingCards *issuingcard.Client
	// IssuingDisputes is the client used to invoke /v1/issuing/disputes APIs.
	IssuingDisputes *issuingdispute.Client
	// IssuingPersonalizationDesigns is the client used to invoke /v1/issuing/personalization_designs APIs.
	IssuingPersonalizationDesigns *issuingpersonalizationdesign.Client
	// IssuingPhysicalBundles is the client used to invoke /v1/issuing/physical_bundles APIs.
	IssuingPhysicalBundles *issuingphysicalbundle.Client
	// IssuingTokens is the client used to invoke /v1/issuing/tokens APIs.
	IssuingTokens *issuingtoken.Client
	// IssuingTransactions is the client used to invoke /v1/issuing/transactions APIs.
	IssuingTransactions *issuingtransaction.Client
	// LoginLinks is the client used to invoke /v1/accounts/{account}/login_links APIs.
	LoginLinks *loginlink.Client
	// Mandates is the client used to invoke /v1/mandates APIs.
	Mandates *mandate.Client
	// OAuth is the client used to invoke /oauth APIs
	OAuth *oauth.Client
	// PaymentAttemptRecords is the client used to invoke /v1/payment_attempt_records APIs.
	PaymentAttemptRecords *paymentattemptrecord.Client
	// PaymentIntentAmountDetailsLineItems is the client used to invoke /v1/payment_intents/{intent}/amount_details_line_items APIs.
	PaymentIntentAmountDetailsLineItems *paymentintentamountdetailslineitem.Client
	// PaymentIntents is the client used to invoke /v1/payment_intents APIs.
	PaymentIntents *paymentintent.Client
	// PaymentLinks is the client used to invoke /v1/payment_links APIs.
	PaymentLinks *paymentlink.Client
	// PaymentMethodConfigurations is the client used to invoke /v1/payment_method_configurations APIs.
	PaymentMethodConfigurations *paymentmethodconfiguration.Client
	// PaymentMethodDomains is the client used to invoke /v1/payment_method_domains APIs.
	PaymentMethodDomains *paymentmethoddomain.Client
	// PaymentMethods is the client used to invoke /v1/payment_methods APIs.
	PaymentMethods *paymentmethod.Client
	// PaymentRecords is the client used to invoke /v1/payment_records APIs.
	PaymentRecords *paymentrecord.Client
	// PaymentSources is the client used to invoke /v1/customers/{customer}/sources APIs.
	PaymentSources *paymentsource.Client
	// Payouts is the client used to invoke /v1/payouts APIs.
	Payouts *payout.Client
	// Persons is the client used to invoke /v1/accounts/{account}/persons APIs.
	Persons *person.Client
	// Plans is the client used to invoke /v1/plans APIs.
	Plans *plan.Client
	// Prices is the client used to invoke /v1/prices APIs.
	Prices *price.Client
	// ProductCatalogTrialOffers is the client used to invoke /v1/product_catalog/trial_offers APIs.
	ProductCatalogTrialOffers *productcatalogtrialoffer.Client
	// ProductFeatures is the client used to invoke /v1/products/{product}/features APIs.
	ProductFeatures *productfeature.Client
	// Products is the client used to invoke /v1/products APIs.
	Products *product.Client
	// PromotionCodes is the client used to invoke /v1/promotion_codes APIs.
	PromotionCodes *promotioncode.Client
	// Quotes is the client used to invoke /v1/quotes APIs.
	Quotes *quote.Client
	// RadarEarlyFraudWarnings is the client used to invoke /v1/radar/early_fraud_warnings APIs.
	RadarEarlyFraudWarnings *radarearlyfraudwarning.Client
	// RadarPaymentEvaluations is the client used to invoke /v1/radar/payment_evaluations APIs.
	RadarPaymentEvaluations *radarpaymentevaluation.Client
	// RadarValueListItems is the client used to invoke /v1/radar/value_list_items APIs.
	RadarValueListItems *radarvaluelistitem.Client
	// RadarValueLists is the client used to invoke /v1/radar/value_lists APIs.
	RadarValueLists *radarvaluelist.Client
	// Refunds is the client used to invoke /v1/refunds APIs.
	Refunds *refund.Client
	// ReportingReportRuns is the client used to invoke /v1/reporting/report_runs APIs.
	ReportingReportRuns *reportingreportrun.Client
	// ReportingReportTypes is the client used to invoke /v1/reporting/report_types APIs.
	ReportingReportTypes *reportingreporttype.Client
	// Reviews is the client used to invoke /v1/reviews APIs.
	Reviews *review.Client
	// SetupAttempts is the client used to invoke /v1/setup_attempts APIs.
	SetupAttempts *setupattempt.Client
	// SetupIntents is the client used to invoke /v1/setup_intents APIs.
	SetupIntents *setupintent.Client
	// ShippingRates is the client used to invoke /v1/shipping_rates APIs.
	ShippingRates *shippingrate.Client
	// SigmaScheduledQueryRuns is the client used to invoke /v1/sigma/scheduled_query_runs APIs.
	SigmaScheduledQueryRuns *sigmascheduledqueryrun.Client
	// Sources is the client used to invoke /v1/sources APIs.
	Sources *source.Client
	// SourceTransactions is the client used to invoke /v1/sources/{source}/source_transactions APIs.
	SourceTransactions *sourcetransaction.Client
	// SubscriptionItems is the client used to invoke /v1/subscription_items APIs.
	SubscriptionItems *subscriptionitem.Client
	// Subscriptions is the client used to invoke /v1/subscriptions APIs.
	Subscriptions *subscription.Client
	// SubscriptionSchedules is the client used to invoke /v1/subscription_schedules APIs.
	SubscriptionSchedules *subscriptionschedule.Client
	// TaxAssociations is the client used to invoke association related APIs.
	TaxAssociations *taxassociation.Client
	// TaxCalculations is the client used to invoke /v1/tax/calculations APIs.
	TaxCalculations *taxcalculation.Client
	// TaxCodes is the client used to invoke /v1/tax_codes APIs.
	TaxCodes *taxcode.Client
	// TaxIDs is the client used to invoke /v1/tax_ids APIs.
	TaxIDs *taxid.Client
	// TaxLocations is the client used to invoke /v1/tax/locations APIs.
	TaxLocations *taxlocation.Client
	// TaxRates is the client used to invoke /v1/tax_rates APIs.
	TaxRates *taxrate.Client
	// TaxRegistrations is the client used to invoke /v1/tax/registrations APIs.
	TaxRegistrations *taxregistration.Client
	// TaxSettings is the client used to invoke /v1/tax/settings APIs.
	TaxSettings *taxsettings.Client
	// TaxTransactions is the client used to invoke /v1/tax/transactions APIs.
	TaxTransactions *taxtransaction.Client
	// TerminalConfigurations is the client used to invoke /v1/terminal/configurations APIs.
	TerminalConfigurations *terminalconfiguration.Client
	// TerminalConnectionTokens is the client used to invoke /v1/terminal/connection_tokens APIs.
	TerminalConnectionTokens *terminalconnectiontoken.Client
	// TerminalLocations is the client used to invoke /v1/terminal/locations APIs.
	TerminalLocations *terminallocation.Client
	// TerminalOnboardingLinks is the client used to invoke /v1/terminal/onboarding_links APIs.
	TerminalOnboardingLinks *terminalonboardinglink.Client
	// TerminalReaders is the client used to invoke /v1/terminal/readers APIs.
	TerminalReaders *terminalreader.Client
	// TestHelpersConfirmationTokens is the client used to invoke /v1/confirmation_tokens APIs.
	TestHelpersConfirmationTokens *testhelpersconfirmationtoken.Client
	// TestHelpersCustomers is the client used to invoke /v1/customers APIs.
	TestHelpersCustomers *testhelperscustomer.Client
	// TestHelpersIssuingAuthorizations is the client used to invoke /v1/issuing/authorizations APIs.
	TestHelpersIssuingAuthorizations *testhelpersissuingauthorization.Client
	// TestHelpersIssuingCards is the client used to invoke /v1/issuing/cards APIs.
	TestHelpersIssuingCards *testhelpersissuingcard.Client
	// TestHelpersIssuingPersonalizationDesigns is the client used to invoke /v1/issuing/personalization_designs APIs.
	TestHelpersIssuingPersonalizationDesigns *testhelpersissuingpersonalizationdesign.Client
	// TestHelpersIssuingTransactions is the client used to invoke /v1/issuing/transactions APIs.
	TestHelpersIssuingTransactions *testhelpersissuingtransaction.Client
	// TestHelpersRefunds is the client used to invoke /v1/refunds APIs.
	TestHelpersRefunds *testhelpersrefund.Client
	// TestHelpersTerminalReaders is the client used to invoke /v1/terminal/readers APIs.
	TestHelpersTerminalReaders *testhelpersterminalreader.Client
	// TestHelpersTestClocks is the client used to invoke /v1/test_helpers/test_clocks APIs.
	TestHelpersTestClocks *testhelperstestclock.Client
	// TestHelpersTreasuryInboundTransfers is the client used to invoke /v1/treasury/inbound_transfers APIs.
	TestHelpersTreasuryInboundTransfers *testhelperstreasuryinboundtransfer.Client
	// TestHelpersTreasuryOutboundPayments is the client used to invoke /v1/treasury/outbound_payments APIs.
	TestHelpersTreasuryOutboundPayments *testhelperstreasuryoutboundpayment.Client
	// TestHelpersTreasuryOutboundTransfers is the client used to invoke /v1/treasury/outbound_transfers APIs.
	TestHelpersTreasuryOutboundTransfers *testhelperstreasuryoutboundtransfer.Client
	// TestHelpersTreasuryReceivedCredits is the client used to invoke /v1/treasury/received_credits APIs.
	TestHelpersTreasuryReceivedCredits *testhelperstreasuryreceivedcredit.Client
	// TestHelpersTreasuryReceivedDebits is the client used to invoke /v1/treasury/received_debits APIs.
	TestHelpersTreasuryReceivedDebits *testhelperstreasuryreceiveddebit.Client
	// ThreeDSecureAuthentications is the client used to invoke /v1/three_d_secure/authentications APIs.
	ThreeDSecureAuthentications *threedsecureauthentication.Client
	// Tokens is the client used to invoke /v1/tokens APIs.
	Tokens *token.Client
	// Topups is the client used to invoke /v1/topups APIs.
	Topups *topup.Client
	// TransferReversals is the client used to invoke /v1/transfers/{id}/reversals APIs.
	TransferReversals *transferreversal.Client
	// Transfers is the client used to invoke /v1/transfers APIs.
	Transfers *transfer.Client
	// TreasuryCreditReversals is the client used to invoke /v1/treasury/credit_reversals APIs.
	TreasuryCreditReversals *treasurycreditreversal.Client
	// TreasuryDebitReversals is the client used to invoke /v1/treasury/debit_reversals APIs.
	TreasuryDebitReversals *treasurydebitreversal.Client
	// TreasuryFinancialAccounts is the client used to invoke /v1/treasury/financial_accounts APIs.
	TreasuryFinancialAccounts *treasuryfinancialaccount.Client
	// TreasuryInboundTransfers is the client used to invoke /v1/treasury/inbound_transfers APIs.
	TreasuryInboundTransfers *treasuryinboundtransfer.Client
	// TreasuryOutboundPayments is the client used to invoke /v1/treasury/outbound_payments APIs.
	TreasuryOutboundPayments *treasuryoutboundpayment.Client
	// TreasuryOutboundTransfers is the client used to invoke /v1/treasury/outbound_transfers APIs.
	TreasuryOutboundTransfers *treasuryoutboundtransfer.Client
	// TreasuryReceivedCredits is the client used to invoke /v1/treasury/received_credits APIs.
	TreasuryReceivedCredits *treasuryreceivedcredit.Client
	// TreasuryReceivedDebits is the client used to invoke /v1/treasury/received_debits APIs.
	TreasuryReceivedDebits *treasuryreceiveddebit.Client
	// TreasuryTransactionEntries is the client used to invoke /v1/treasury/transaction_entries APIs.
	TreasuryTransactionEntries *treasurytransactionentry.Client
	// TreasuryTransactions is the client used to invoke /v1/treasury/transactions APIs.
	TreasuryTransactions *treasurytransaction.Client
	// V2BillingMeterEventAdjustments is the client used to invoke /v2/billing/meter_event_adjustments APIs.
	V2BillingMeterEventAdjustments *v2billingmetereventadjustment.Client
	// V2BillingMeterEvents is the client used to invoke /v2/billing/meter_events APIs.
	V2BillingMeterEvents *v2billingmeterevent.Client
	// V2BillingMeterEventSessions is the client used to invoke /v2/billing/meter_event_session APIs.
	V2BillingMeterEventSessions *v2billingmetereventsession.Client
	// V2BillingMeterEventStreams is the client used to invoke /v2/billing/meter_event_stream APIs.
	V2BillingMeterEventStreams *v2billingmetereventstream.Client
	// V2CoreAccountLinks is the client used to invoke /v2/core/account_links APIs.
	V2CoreAccountLinks *v2coreaccountlink.Client
	// V2CoreAccounts is the client used to invoke /v2/core/accounts APIs.
	V2CoreAccounts *v2coreaccount.Client
	// V2CoreAccountsPersons is the client used to invoke /v2/core/accounts/{account_id}/persons APIs.
	V2CoreAccountsPersons *v2coreaccountsperson.Client
	// V2CoreAccountsPersonTokens is the client used to invoke /v2/core/accounts/{account_id}/person_tokens APIs.
	V2CoreAccountsPersonTokens *v2coreaccountspersontoken.Client
	// V2CoreAccountTokens is the client used to invoke /v2/core/account_tokens APIs.
	V2CoreAccountTokens *v2coreaccounttoken.Client
	// V2CoreClaimableSandboxes is the client used to invoke /v2/core/claimable_sandboxes APIs.
	V2CoreClaimableSandboxes *v2coreclaimablesandbox.Client
	// V2CoreEventDestinations is the client used to invoke /v2/core/event_destinations APIs.
	V2CoreEventDestinations *v2coreeventdestination.Client
	// V2CoreEvents is the client used to invoke /v2/core/events APIs.
	V2CoreEvents *v2coreevent.Client
	// V2CoreVaultGBBankAccounts is the client used to invoke /v2/core/vault/gb_bank_accounts APIs.
	V2CoreVaultGBBankAccounts *v2corevaultgbbankaccount.Client
	// V2CoreVaultUSBankAccounts is the client used to invoke /v2/core/vault/us_bank_accounts APIs.
	V2CoreVaultUSBankAccounts *v2corevaultusbankaccount.Client
	// V2MoneyManagementAdjustments is the client used to invoke /v2/money_management/adjustments APIs.
	V2MoneyManagementAdjustments *v2moneymanagementadjustment.Client
	// V2MoneyManagementFinancialAccounts is the client used to invoke /v2/money_management/financial_accounts APIs.
	V2MoneyManagementFinancialAccounts *v2moneymanagementfinancialaccount.Client
	// V2MoneyManagementFinancialAddresses is the client used to invoke /v2/money_management/financial_addresses APIs.
	V2MoneyManagementFinancialAddresses *v2moneymanagementfinancialaddress.Client
	// V2MoneyManagementInboundTransfers is the client used to invoke /v2/money_management/inbound_transfers APIs.
	V2MoneyManagementInboundTransfers *v2moneymanagementinboundtransfer.Client
	// V2MoneyManagementOutboundPayments is the client used to invoke /v2/money_management/outbound_payments APIs.
	V2MoneyManagementOutboundPayments *v2moneymanagementoutboundpayment.Client
	// V2MoneyManagementOutboundSetupIntents is the client used to invoke /v2/money_management/outbound_setup_intents APIs.
	V2MoneyManagementOutboundSetupIntents *v2moneymanagementoutboundsetupintent.Client
	// V2MoneyManagementPayoutIntents is the client used to invoke /v2/money_management/payout_intents APIs.
	V2MoneyManagementPayoutIntents *v2moneymanagementpayoutintent.Client
	// V2MoneyManagementPayoutMethods is the client used to invoke /v2/money_management/payout_methods APIs.
	V2MoneyManagementPayoutMethods *v2moneymanagementpayoutmethod.Client
	// V2MoneyManagementPayoutMethodsBankAccountSpecs is the client used to invoke payoutmethodsbankaccountspec related APIs.
	V2MoneyManagementPayoutMethodsBankAccountSpecs *v2moneymanagementpayoutmethodsbankaccountspec.Client
	// V2MoneyManagementReceivedCredits is the client used to invoke /v2/money_management/received_credits APIs.
	V2MoneyManagementReceivedCredits *v2moneymanagementreceivedcredit.Client
	// V2MoneyManagementRecipientVerifications is the client used to invoke /v2/money_management/recipient_verifications APIs.
	V2MoneyManagementRecipientVerifications *v2moneymanagementrecipientverification.Client
	// V2MoneyManagementTestHelpersFinancialAddresses is the client used to invoke financialaddress related APIs.
	V2MoneyManagementTestHelpersFinancialAddresses *v2moneymanagementtesthelpersfinancialaddress.Client
	// V2MoneyManagementTransactionEntries is the client used to invoke /v2/money_management/transaction_entries APIs.
	V2MoneyManagementTransactionEntries *v2moneymanagementtransactionentry.Client
	// V2MoneyManagementTransactions is the client used to invoke /v2/money_management/transactions APIs.
	V2MoneyManagementTransactions *v2moneymanagementtransaction.Client
	// V2TestHelpersMoneyManagements is the client used to invoke moneymanagement related APIs.
	V2TestHelpersMoneyManagements *v2testhelpersmoneymanagement.Client
	// WebhookEndpoints is the client used to invoke /v1/webhook_endpoints APIs.
	WebhookEndpoints *webhookendpoint.Client
}

// Deprecated: Use [stripe.NewClient] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (a *API) Init(key string, backends *stripe.Backends) {
	usage := []string{"stripe_client"}
	if backends == nil {
		backends = &stripe.Backends{
			API:         &stripe.UsageBackend{B: stripe.GetBackend(stripe.APIBackend), Usage: usage},
			Connect:     &stripe.UsageBackend{B: stripe.GetBackend(stripe.ConnectBackend), Usage: usage},
			Uploads:     &stripe.UsageBackend{B: stripe.GetBackend(stripe.UploadsBackend), Usage: usage},
			MeterEvents: &stripe.UsageBackend{B: stripe.GetBackend(stripe.MeterEventsBackend), Usage: usage},
		}
	}

	a.AccountLinks = accountlink.NewClient(key, backends.API)
	a.Accounts = account.NewClient(key, backends.API)
	a.AccountSessions = accountsession.NewClient(key, backends.API)
	a.ApplePayDomains = applepaydomain.NewClient(key, backends.API)
	a.ApplicationFees = applicationfee.NewClient(key, backends.API)
	a.AppsInstalls = appsinstall.NewClient(key, backends.API)
	a.AppsSecrets = appssecret.NewClient(key, backends.API)
	a.Balance = balance.NewClient(key, backends.API)
	a.BalanceSettings = balancesettings.NewClient(key, backends.API)
	a.BalanceTransactions = balancetransaction.NewClient(key, backends.API)
	a.BankAccounts = bankaccount.NewClient(key, backends.API)
	a.BillingAlerts = billingalert.NewClient(key, backends.API)
	a.BillingCreditBalanceSummary = billingcreditbalancesummary.NewClient(
		key, backends.API)
	a.BillingCreditBalanceTransactions = billingcreditbalancetransaction.NewClient(
		key, backends.API)
	a.BillingCreditGrants = billingcreditgrant.NewClient(key, backends.API)
	a.BillingFeedbackOptions = billingfeedbackoption.NewClient(key, backends.API)
	a.BillingMeterEventAdjustments = billingmetereventadjustment.NewClient(
		key, backends.API)
	a.BillingMeterEvents = billingmeterevent.NewClient(key, backends.API)
	a.BillingMeterEventSummaries = billingmetereventsummary.NewClient(
		key, backends.API)
	a.BillingMeters = billingmeter.NewClient(key, backends.API)
	a.BillingPortalConfigurations = billingportalconfiguration.NewClient(
		key, backends.API)
	a.BillingPortalSessions = billingportalsession.NewClient(key, backends.API)
	a.Capabilities = capability.NewClient(key, backends.API)
	a.Cards = card.NewClient(key, backends.API)
	a.CashBalances = cashbalance.NewClient(key, backends.API)
	a.Charges = charge.NewClient(key, backends.API)
	a.CheckoutSessions = checkoutsession.NewClient(key, backends.API)
	a.ClimateOrders = climateorder.NewClient(key, backends.API)
	a.ClimateProducts = climateproduct.NewClient(key, backends.API)
	a.ClimateSuppliers = climatesupplier.NewClient(key, backends.API)
	a.ConfirmationTokens = confirmationtoken.NewClient(key, backends.API)
	a.CountrySpecs = countryspec.NewClient(key, backends.API)
	a.Coupons = coupon.NewClient(key, backends.API)
	a.CreditNotes = creditnote.NewClient(key, backends.API)
	a.CustomerBalanceTransactions = customerbalancetransaction.NewClient(
		key, backends.API)
	a.CustomerCashBalanceTransactions = customercashbalancetransaction.NewClient(
		key, backends.API)
	a.Customers = customer.NewClient(key, backends.API)
	a.CustomerSessions = customersession.NewClient(key, backends.API)
	a.Disputes = dispute.NewClient(key, backends.API)
	a.EntitlementsActiveEntitlements = entitlementsactiveentitlement.NewClient(
		key, backends.API)
	a.EntitlementsFeatures = entitlementsfeature.NewClient(key, backends.API)
	a.EphemeralKeys = ephemeralkey.NewClient(key, backends.API)
	a.Events = event.NewClient(key, backends.API)
	a.FeeRefunds = feerefund.NewClient(key, backends.API)
	a.FileLinks = filelink.NewClient(key, backends.API)
	a.Files = file.NewClient(key, backends.API, backends.Uploads)
	a.FinancialConnectionsAccounts = financialconnectionsaccount.NewClient(
		key, backends.API)
	a.FinancialConnectionsSessions = financialconnectionssession.NewClient(
		key, backends.API)
	a.FinancialConnectionsTransactions = financialconnectionstransaction.NewClient(
		key, backends.API)
	a.ForwardingRequests = forwardingrequest.NewClient(key, backends.API)
	a.IdentityVerificationReports = identityverificationreport.NewClient(
		key, backends.API)
	a.IdentityVerificationSessions = identityverificationsession.NewClient(
		key, backends.API)
	a.InvoiceItems = invoiceitem.NewClient(key, backends.API)
	a.InvoiceLineItems = invoicelineitem.NewClient(key, backends.API)
	a.InvoicePayments = invoicepayment.NewClient(key, backends.API)
	a.InvoiceRenderingTemplates = invoicerenderingtemplate.NewClient(
		key, backends.API)
	a.Invoices = invoice.NewClient(key, backends.API)
	a.IssuingAuthorizations = issuingauthorization.NewClient(key, backends.API)
	a.IssuingCardholders = issuingcardholder.NewClient(key, backends.API)
	a.IssuingCards = issuingcard.NewClient(key, backends.API)
	a.IssuingDisputes = issuingdispute.NewClient(key, backends.API)
	a.IssuingPersonalizationDesigns = issuingpersonalizationdesign.NewClient(
		key, backends.API)
	a.IssuingPhysicalBundles = issuingphysicalbundle.NewClient(key, backends.API)
	a.IssuingTokens = issuingtoken.NewClient(key, backends.API)
	a.IssuingTransactions = issuingtransaction.NewClient(key, backends.API)
	a.LoginLinks = loginlink.NewClient(key, backends.API)
	a.Mandates = mandate.NewClient(key, backends.API)
	a.OAuth = oauth.NewClient(key, backends.Connect)
	a.PaymentAttemptRecords = paymentattemptrecord.NewClient(key, backends.API)
	a.PaymentIntentAmountDetailsLineItems = paymentintentamountdetailslineitem.NewClient(
		key, backends.API)
	a.PaymentIntents = paymentintent.NewClient(key, backends.API)
	a.PaymentLinks = paymentlink.NewClient(key, backends.API)
	a.PaymentMethodConfigurations = paymentmethodconfiguration.NewClient(
		key, backends.API)
	a.PaymentMethodDomains = paymentmethoddomain.NewClient(key, backends.API)
	a.PaymentMethods = paymentmethod.NewClient(key, backends.API)
	a.PaymentRecords = paymentrecord.NewClient(key, backends.API)
	a.PaymentSources = paymentsource.NewClient(key, backends.API)
	a.Payouts = payout.NewClient(key, backends.API)
	a.Persons = person.NewClient(key, backends.API)
	a.Plans = plan.NewClient(key, backends.API)
	a.Prices = price.NewClient(key, backends.API)
	a.ProductCatalogTrialOffers = productcatalogtrialoffer.NewClient(
		key, backends.API)
	a.ProductFeatures = productfeature.NewClient(key, backends.API)
	a.Products = product.NewClient(key, backends.API)
	a.PromotionCodes = promotioncode.NewClient(key, backends.API)
	a.Quotes = quote.NewClient(key, backends.API, backends.Uploads)
	a.RadarEarlyFraudWarnings = radarearlyfraudwarning.NewClient(
		key, backends.API)
	a.RadarPaymentEvaluations = radarpaymentevaluation.NewClient(
		key, backends.API)
	a.RadarValueListItems = radarvaluelistitem.NewClient(key, backends.API)
	a.RadarValueLists = radarvaluelist.NewClient(key, backends.API)
	a.Refunds = refund.NewClient(key, backends.API)
	a.ReportingReportRuns = reportingreportrun.NewClient(key, backends.API)
	a.ReportingReportTypes = reportingreporttype.NewClient(key, backends.API)
	a.Reviews = review.NewClient(key, backends.API)
	a.SetupAttempts = setupattempt.NewClient(key, backends.API)
	a.SetupIntents = setupintent.NewClient(key, backends.API)
	a.ShippingRates = shippingrate.NewClient(key, backends.API)
	a.SigmaScheduledQueryRuns = sigmascheduledqueryrun.NewClient(
		key, backends.API)
	a.Sources = source.NewClient(key, backends.API)
	a.SourceTransactions = sourcetransaction.NewClient(key, backends.API)
	a.SubscriptionItems = subscriptionitem.NewClient(key, backends.API)
	a.Subscriptions = subscription.NewClient(key, backends.API)
	a.SubscriptionSchedules = subscriptionschedule.NewClient(key, backends.API)
	a.TaxAssociations = taxassociation.NewClient(key, backends.API)
	a.TaxCalculations = taxcalculation.NewClient(key, backends.API)
	a.TaxCodes = taxcode.NewClient(key, backends.API)
	a.TaxIDs = taxid.NewClient(key, backends.API)
	a.TaxLocations = taxlocation.NewClient(key, backends.API)
	a.TaxRates = taxrate.NewClient(key, backends.API)
	a.TaxRegistrations = taxregistration.NewClient(key, backends.API)
	a.TaxSettings = taxsettings.NewClient(key, backends.API)
	a.TaxTransactions = taxtransaction.NewClient(key, backends.API)
	a.TerminalConfigurations = terminalconfiguration.NewClient(key, backends.API)
	a.TerminalConnectionTokens = terminalconnectiontoken.NewClient(
		key, backends.API)
	a.TerminalLocations = terminallocation.NewClient(key, backends.API)
	a.TerminalOnboardingLinks = terminalonboardinglink.NewClient(
		key, backends.API)
	a.TerminalReaders = terminalreader.NewClient(key, backends.API)
	a.TestHelpersConfirmationTokens = testhelpersconfirmationtoken.NewClient(
		key, backends.API)
	a.TestHelpersCustomers = testhelperscustomer.NewClient(key, backends.API)
	a.TestHelpersIssuingAuthorizations = testhelpersissuingauthorization.NewClient(
		key, backends.API)
	a.TestHelpersIssuingCards = testhelpersissuingcard.NewClient(
		key, backends.API)
	a.TestHelpersIssuingPersonalizationDesigns = testhelpersissuingpersonalizationdesign.NewClient(
		key, backends.API)
	a.TestHelpersIssuingTransactions = testhelpersissuingtransaction.NewClient(
		key, backends.API)
	a.TestHelpersRefunds = testhelpersrefund.NewClient(key, backends.API)
	a.TestHelpersTerminalReaders = testhelpersterminalreader.NewClient(
		key, backends.API)
	a.TestHelpersTestClocks = testhelperstestclock.NewClient(key, backends.API)
	a.TestHelpersTreasuryInboundTransfers = testhelperstreasuryinboundtransfer.NewClient(
		key, backends.API)
	a.TestHelpersTreasuryOutboundPayments = testhelperstreasuryoutboundpayment.NewClient(
		key, backends.API)
	a.TestHelpersTreasuryOutboundTransfers = testhelperstreasuryoutboundtransfer.NewClient(
		key, backends.API)
	a.TestHelpersTreasuryReceivedCredits = testhelperstreasuryreceivedcredit.NewClient(
		key, backends.API)
	a.TestHelpersTreasuryReceivedDebits = testhelperstreasuryreceiveddebit.NewClient(
		key, backends.API)
	a.ThreeDSecureAuthentications = threedsecureauthentication.NewClient(
		key, backends.API)
	a.Tokens = token.NewClient(key, backends.API)
	a.Topups = topup.NewClient(key, backends.API)
	a.TransferReversals = transferreversal.NewClient(key, backends.API)
	a.Transfers = transfer.NewClient(key, backends.API)
	a.TreasuryCreditReversals = treasurycreditreversal.NewClient(
		key, backends.API)
	a.TreasuryDebitReversals = treasurydebitreversal.NewClient(key, backends.API)
	a.TreasuryFinancialAccounts = treasuryfinancialaccount.NewClient(
		key, backends.API)
	a.TreasuryInboundTransfers = treasuryinboundtransfer.NewClient(
		key, backends.API)
	a.TreasuryOutboundPayments = treasuryoutboundpayment.NewClient(
		key, backends.API)
	a.TreasuryOutboundTransfers = treasuryoutboundtransfer.NewClient(
		key, backends.API)
	a.TreasuryReceivedCredits = treasuryreceivedcredit.NewClient(
		key, backends.API)
	a.TreasuryReceivedDebits = treasuryreceiveddebit.NewClient(key, backends.API)
	a.TreasuryTransactionEntries = treasurytransactionentry.NewClient(
		key, backends.API)
	a.TreasuryTransactions = treasurytransaction.NewClient(key, backends.API)
	a.V2BillingMeterEventAdjustments = v2billingmetereventadjustment.NewClient(
		key, backends.API)
	a.V2BillingMeterEvents = v2billingmeterevent.NewClient(key, backends.API)
	a.V2BillingMeterEventSessions = v2billingmetereventsession.NewClient(
		key, backends.API)
	a.V2BillingMeterEventStreams = v2billingmetereventstream.NewClient(
		key, backends.MeterEvents)
	a.V2CoreAccountLinks = v2coreaccountlink.NewClient(key, backends.API)
	a.V2CoreAccounts = v2coreaccount.NewClient(key, backends.API)
	a.V2CoreAccountsPersons = v2coreaccountsperson.NewClient(key, backends.API)
	a.V2CoreAccountsPersonTokens = v2coreaccountspersontoken.NewClient(
		key, backends.API)
	a.V2CoreAccountTokens = v2coreaccounttoken.NewClient(key, backends.API)
	a.V2CoreClaimableSandboxes = v2coreclaimablesandbox.NewClient(
		key, backends.API)
	a.V2CoreEventDestinations = v2coreeventdestination.NewClient(
		key, backends.API)
	a.V2CoreEvents = v2coreevent.NewClient(key, backends.API)
	a.V2CoreVaultGBBankAccounts = v2corevaultgbbankaccount.NewClient(
		key, backends.API)
	a.V2CoreVaultUSBankAccounts = v2corevaultusbankaccount.NewClient(
		key, backends.API)
	a.V2MoneyManagementAdjustments = v2moneymanagementadjustment.NewClient(
		key, backends.API)
	a.V2MoneyManagementFinancialAccounts = v2moneymanagementfinancialaccount.NewClient(
		key, backends.API)
	a.V2MoneyManagementFinancialAddresses = v2moneymanagementfinancialaddress.NewClient(
		key, backends.API)
	a.V2MoneyManagementInboundTransfers = v2moneymanagementinboundtransfer.NewClient(
		key, backends.API)
	a.V2MoneyManagementOutboundPayments = v2moneymanagementoutboundpayment.NewClient(
		key, backends.API)
	a.V2MoneyManagementOutboundSetupIntents = v2moneymanagementoutboundsetupintent.NewClient(
		key, backends.API)
	a.V2MoneyManagementPayoutIntents = v2moneymanagementpayoutintent.NewClient(
		key, backends.API)
	a.V2MoneyManagementPayoutMethods = v2moneymanagementpayoutmethod.NewClient(
		key, backends.API)
	a.V2MoneyManagementPayoutMethodsBankAccountSpecs = v2moneymanagementpayoutmethodsbankaccountspec.NewClient(
		key, backends.API)
	a.V2MoneyManagementReceivedCredits = v2moneymanagementreceivedcredit.NewClient(
		key, backends.API)
	a.V2MoneyManagementRecipientVerifications = v2moneymanagementrecipientverification.NewClient(
		key, backends.API)
	a.V2MoneyManagementTestHelpersFinancialAddresses = v2moneymanagementtesthelpersfinancialaddress.NewClient(
		key, backends.API)
	a.V2MoneyManagementTransactionEntries = v2moneymanagementtransactionentry.NewClient(
		key, backends.API)
	a.V2MoneyManagementTransactions = v2moneymanagementtransaction.NewClient(
		key, backends.API)
	a.V2TestHelpersMoneyManagements = v2testhelpersmoneymanagement.NewClient(
		key, backends.API)
	a.WebhookEndpoints = webhookendpoint.NewClient(key, backends.API)
}

// New creates a new Stripe client with the appropriate secret key
// as well as providing the ability to override the backends as needed.
//
// Deprecated: Use [stripe.NewClient] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func New(key string, backends *stripe.Backends) *API {
	api := API{}
	api.Init(key, backends)
	return &api
}
