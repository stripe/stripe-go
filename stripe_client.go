package stripe

import (
	"bytes"
	"fmt"
)

// Client is the Stripe client. It contains all the different services available.
type Client struct {
	// stripeClientStruct: The beginning of the section generated from our OpenAPI spec

	// OAuth is the service used to invoke /oauth APIs
	OAuth *oauthService
	// V1AccountLinks is the service used to invoke /v1/account_links APIs.
	V1AccountLinks *v1AccountLinkService
	// V1AccountNotices is the service used to invoke /v1/account_notices APIs.
	V1AccountNotices *v1AccountNoticeService
	// V1Accounts is the service used to invoke /v1/accounts APIs.
	V1Accounts *v1AccountService
	// V1AccountSessions is the service used to invoke /v1/account_sessions APIs.
	V1AccountSessions *v1AccountSessionService
	// V1AccountSignals is the service used to invoke /v1/accounts/{account_id}/signals APIs.
	V1AccountSignals *v1AccountSignalsService
	// V1ApplePayDomains is the service used to invoke /v1/apple_pay/domains APIs.
	V1ApplePayDomains *v1ApplePayDomainService
	// V1ApplicationFees is the service used to invoke /v1/application_fees APIs.
	V1ApplicationFees *v1ApplicationFeeService
	// V1AppsInstalls is the service used to invoke /v1/apps/installs APIs.
	V1AppsInstalls *v1AppsInstallService
	// V1AppsSecrets is the service used to invoke /v1/apps/secrets APIs.
	V1AppsSecrets *v1AppsSecretService
	// V1Balance is the service used to invoke /v1/balance APIs.
	V1Balance *v1BalanceService
	// V1BalanceSettings is the service used to invoke /v1/balance_settings APIs.
	V1BalanceSettings *v1BalanceSettingsService
	// V1BalanceTransactions is the service used to invoke /v1/balance_transactions APIs.
	V1BalanceTransactions *v1BalanceTransactionService
	// V1BalanceTransfers is the service used to invoke /v1/balance_transfers APIs.
	V1BalanceTransfers *v1BalanceTransferService
	// V1BankAccounts is the service used to invoke /v1/accounts/{account}/external_accounts APIs.
	V1BankAccounts *v1BankAccountService
	// V1BillingAlertNotifications is the service used to invoke /v1/billing/alerts/{id}/notifications APIs.
	V1BillingAlertNotifications *v1BillingAlertNotificationService
	// V1BillingAlerts is the service used to invoke /v1/billing/alerts APIs.
	V1BillingAlerts *v1BillingAlertService
	// V1BillingAnalyticsMeterUsage is the service used to invoke /v1/billing/analytics/meter_usage APIs.
	V1BillingAnalyticsMeterUsage *v1BillingAnalyticsMeterUsageService
	// V1BillingCreditBalanceSummary is the service used to invoke /v1/billing/credit_balance_summary APIs.
	V1BillingCreditBalanceSummary *v1BillingCreditBalanceSummaryService
	// V1BillingCreditBalanceTransactions is the service used to invoke /v1/billing/credit_balance_transactions APIs.
	V1BillingCreditBalanceTransactions *v1BillingCreditBalanceTransactionService
	// V1BillingCreditGrants is the service used to invoke /v1/billing/credit_grants APIs.
	V1BillingCreditGrants *v1BillingCreditGrantService
	// V1BillingFeedbackOptions is the service used to invoke /v1/billing/feedback_options APIs.
	V1BillingFeedbackOptions *v1BillingFeedbackOptionService
	// V1BillingMeterEventAdjustments is the service used to invoke /v1/billing/meter_event_adjustments APIs.
	V1BillingMeterEventAdjustments *v1BillingMeterEventAdjustmentService
	// V1BillingMeterEvents is the service used to invoke /v1/billing/meter_events APIs.
	V1BillingMeterEvents *v1BillingMeterEventService
	// V1BillingMeterEventSummaries is the service used to invoke /v1/billing/meters/{id}/event_summaries APIs.
	V1BillingMeterEventSummaries *v1BillingMeterEventSummaryService
	// V1BillingMeters is the service used to invoke /v1/billing/meters APIs.
	V1BillingMeters *v1BillingMeterService
	// V1BillingPortalConfigurations is the service used to invoke /v1/billing_portal/configurations APIs.
	V1BillingPortalConfigurations *v1BillingPortalConfigurationService
	// V1BillingPortalSessions is the service used to invoke /v1/billing_portal/sessions APIs.
	V1BillingPortalSessions *v1BillingPortalSessionService
	// V1Capabilities is the service used to invoke /v1/accounts/{account}/capabilities APIs.
	V1Capabilities *v1CapabilityService
	// V1CapitalFinancingOffers is the service used to invoke /v1/capital/financing_offers APIs.
	V1CapitalFinancingOffers *v1CapitalFinancingOfferService
	// V1CapitalFinancingSummary is the service used to invoke /v1/capital/financing_summary APIs.
	V1CapitalFinancingSummary *v1CapitalFinancingSummaryService
	// V1CapitalFinancingTransactions is the service used to invoke /v1/capital/financing_transactions APIs.
	V1CapitalFinancingTransactions *v1CapitalFinancingTransactionService
	// V1Cards is the service used to invoke /v1/accounts/{account}/external_accounts APIs.
	V1Cards *v1CardService
	// V1CashBalances is the service used to invoke /v1/customers/{customer}/cash_balance APIs.
	V1CashBalances *v1CashBalanceService
	// V1Charges is the service used to invoke /v1/charges APIs.
	V1Charges *v1ChargeService
	// V1CheckoutSessions is the service used to invoke /v1/checkout/sessions APIs.
	V1CheckoutSessions *v1CheckoutSessionService
	// V1ClimateOrders is the service used to invoke /v1/climate/orders APIs.
	V1ClimateOrders *v1ClimateOrderService
	// V1ClimateProducts is the service used to invoke /v1/climate/products APIs.
	V1ClimateProducts *v1ClimateProductService
	// V1ClimateSuppliers is the service used to invoke /v1/climate/suppliers APIs.
	V1ClimateSuppliers *v1ClimateSupplierService
	// V1ConfirmationTokens is the service used to invoke /v1/confirmation_tokens APIs.
	V1ConfirmationTokens *v1ConfirmationTokenService
	// V1CountrySpecs is the service used to invoke /v1/country_specs APIs.
	V1CountrySpecs *v1CountrySpecService
	// V1Coupons is the service used to invoke /v1/coupons APIs.
	V1Coupons *v1CouponService
	// V1CreditNotes is the service used to invoke /v1/credit_notes APIs.
	V1CreditNotes *v1CreditNoteService
	// V1CryptoCustomerConsumerWallets is the service used to invoke /v1/crypto/customers/{id}/crypto_consumer_wallets APIs.
	V1CryptoCustomerConsumerWallets *v1CryptoCustomerConsumerWalletService
	// V1CryptoCustomerPaymentTokens is the service used to invoke /v1/crypto/customers/{id}/payment_tokens APIs.
	V1CryptoCustomerPaymentTokens *v1CryptoCustomerPaymentTokenService
	// V1CryptoCustomers is the service used to invoke /v1/crypto/customers APIs.
	V1CryptoCustomers *v1CryptoCustomerService
	// V1CryptoDepositAddresses is the service used to invoke /v1/crypto/deposit_addresses APIs.
	V1CryptoDepositAddresses *v1CryptoDepositAddressService
	// V1CryptoOnrampSessions is the service used to invoke /v1/crypto/onramp_sessions APIs.
	V1CryptoOnrampSessions *v1CryptoOnrampSessionService
	// V1CryptoOnrampTransactionLimits is the service used to invoke /v1/crypto/onramp_transaction_limits APIs.
	V1CryptoOnrampTransactionLimits *v1CryptoOnrampTransactionLimitsService
	// V1CustomerBalanceTransactions is the service used to invoke /v1/customers/{customer}/balance_transactions APIs.
	V1CustomerBalanceTransactions *v1CustomerBalanceTransactionService
	// V1CustomerCashBalanceTransactions is the service used to invoke /v1/customers/{customer}/cash_balance_transactions APIs.
	V1CustomerCashBalanceTransactions *v1CustomerCashBalanceTransactionService
	// V1Customers is the service used to invoke /v1/customers APIs.
	V1Customers *v1CustomerService
	// V1CustomerSessions is the service used to invoke /v1/customer_sessions APIs.
	V1CustomerSessions *v1CustomerSessionService
	// V1CustomerTaxExemptions is the service used to invoke /v1/customers/{customer}/tax_exemptions APIs.
	V1CustomerTaxExemptions *v1CustomerTaxExemptionService
	// V1DelegatedCheckoutOrders is the service used to invoke /v1/delegated_checkout/orders APIs.
	V1DelegatedCheckoutOrders *v1DelegatedCheckoutOrderService
	// V1DelegatedCheckoutRequestedSessions is the service used to invoke /v1/delegated_checkout/requested_sessions APIs.
	V1DelegatedCheckoutRequestedSessions *v1DelegatedCheckoutRequestedSessionService
	// V1Disputes is the service used to invoke /v1/disputes APIs.
	V1Disputes *v1DisputeService
	// V1EntitlementsActiveEntitlements is the service used to invoke /v1/entitlements/active_entitlements APIs.
	V1EntitlementsActiveEntitlements *v1EntitlementsActiveEntitlementService
	// V1EntitlementsFeatures is the service used to invoke /v1/entitlements/features APIs.
	V1EntitlementsFeatures *v1EntitlementsFeatureService
	// V1EphemeralKeys is the service used to invoke /v1/ephemeral_keys APIs.
	V1EphemeralKeys *v1EphemeralKeyService
	// V1Events is the service used to invoke /v1/events APIs.
	V1Events *v1EventService
	// V1ExternalAccounts is the service used to invoke /v1/external_accounts APIs.
	V1ExternalAccounts *v1ExternalAccountService
	// V1FeeRefunds is the service used to invoke /v1/application_fees/{id}/refunds APIs.
	V1FeeRefunds *v1FeeRefundService
	// V1FileLinks is the service used to invoke /v1/file_links APIs.
	V1FileLinks *v1FileLinkService
	// V1Files is the service used to invoke /v1/files APIs.
	V1Files *v1FileService
	// V1FinancialConnectionsAccountInferredBalances is the service used to invoke /v1/financial_connections/accounts/{account}/inferred_balances APIs.
	V1FinancialConnectionsAccountInferredBalances *v1FinancialConnectionsAccountInferredBalanceService
	// V1FinancialConnectionsAccounts is the service used to invoke /v1/financial_connections/accounts APIs.
	V1FinancialConnectionsAccounts *v1FinancialConnectionsAccountService
	// V1FinancialConnectionsAuthorizations is the service used to invoke /v1/financial_connections/authorizations APIs.
	V1FinancialConnectionsAuthorizations *v1FinancialConnectionsAuthorizationService
	// V1FinancialConnectionsConsents is the service used to invoke /v1/financial_connections/consents APIs.
	V1FinancialConnectionsConsents *v1FinancialConnectionsConsentService
	// V1FinancialConnectionsInstitutions is the service used to invoke /v1/financial_connections/institutions APIs.
	V1FinancialConnectionsInstitutions *v1FinancialConnectionsInstitutionService
	// V1FinancialConnectionsSessions is the service used to invoke /v1/financial_connections/sessions APIs.
	V1FinancialConnectionsSessions *v1FinancialConnectionsSessionService
	// V1FinancialConnectionsTransactions is the service used to invoke /v1/financial_connections/transactions APIs.
	V1FinancialConnectionsTransactions *v1FinancialConnectionsTransactionService
	// V1ForwardingRequests is the service used to invoke /v1/forwarding/requests APIs.
	V1ForwardingRequests *v1ForwardingRequestService
	// V1FxQuotes is the service used to invoke /v1/fx_quotes APIs.
	V1FxQuotes *v1FxQuoteService
	// V1GiftCardOperations is the service used to invoke /v1/gift_card_operations APIs.
	V1GiftCardOperations *v1GiftCardOperationService
	// V1GiftCards is the service used to invoke /v1/gift_cards APIs.
	V1GiftCards *v1GiftCardService
	// V1IdentityBlocklistEntries is the service used to invoke /v1/identity/blocklist_entries APIs.
	V1IdentityBlocklistEntries *v1IdentityBlocklistEntryService
	// V1IdentityVerificationReports is the service used to invoke /v1/identity/verification_reports APIs.
	V1IdentityVerificationReports *v1IdentityVerificationReportService
	// V1IdentityVerificationSessions is the service used to invoke /v1/identity/verification_sessions APIs.
	V1IdentityVerificationSessions *v1IdentityVerificationSessionService
	// V1InvoiceItems is the service used to invoke /v1/invoiceitems APIs.
	V1InvoiceItems *v1InvoiceItemService
	// V1InvoiceLineItems is the service used to invoke /v1/invoices/{invoice}/lines APIs.
	V1InvoiceLineItems *v1InvoiceLineItemService
	// V1InvoicePayments is the service used to invoke /v1/invoice_payments APIs.
	V1InvoicePayments *v1InvoicePaymentService
	// V1InvoiceRenderingTemplates is the service used to invoke /v1/invoice_rendering_templates APIs.
	V1InvoiceRenderingTemplates *v1InvoiceRenderingTemplateService
	// V1Invoices is the service used to invoke /v1/invoices APIs.
	V1Invoices *v1InvoiceService
	// V1IssuingAuthorizations is the service used to invoke /v1/issuing/authorizations APIs.
	V1IssuingAuthorizations *v1IssuingAuthorizationService
	// V1IssuingCardholders is the service used to invoke /v1/issuing/cardholders APIs.
	V1IssuingCardholders *v1IssuingCardholderService
	// V1IssuingCards is the service used to invoke /v1/issuing/cards APIs.
	V1IssuingCards *v1IssuingCardService
	// V1IssuingCreditUnderwritingRecords is the service used to invoke /v1/issuing/credit_underwriting_records APIs.
	V1IssuingCreditUnderwritingRecords *v1IssuingCreditUnderwritingRecordService
	// V1IssuingDisputes is the service used to invoke /v1/issuing/disputes APIs.
	V1IssuingDisputes *v1IssuingDisputeService
	// V1IssuingDisputeSettlementDetails is the service used to invoke /v1/issuing/dispute_settlement_details APIs.
	V1IssuingDisputeSettlementDetails *v1IssuingDisputeSettlementDetailService
	// V1IssuingFraudLiabilityDebits is the service used to invoke /v1/issuing/fraud_liability_debits APIs.
	V1IssuingFraudLiabilityDebits *v1IssuingFraudLiabilityDebitService
	// V1IssuingPersonalizationDesigns is the service used to invoke /v1/issuing/personalization_designs APIs.
	V1IssuingPersonalizationDesigns *v1IssuingPersonalizationDesignService
	// V1IssuingPhysicalBundles is the service used to invoke /v1/issuing/physical_bundles APIs.
	V1IssuingPhysicalBundles *v1IssuingPhysicalBundleService
	// V1IssuingPrograms is the service used to invoke /v1/issuing/programs APIs.
	V1IssuingPrograms *v1IssuingProgramService
	// V1IssuingTokens is the service used to invoke /v1/issuing/tokens APIs.
	V1IssuingTokens *v1IssuingTokenService
	// V1IssuingTransactions is the service used to invoke /v1/issuing/transactions APIs.
	V1IssuingTransactions *v1IssuingTransactionService
	// V1LoginLinks is the service used to invoke /v1/accounts/{account}/login_links APIs.
	V1LoginLinks *v1LoginLinkService
	// V1Mandates is the service used to invoke /v1/mandates APIs.
	V1Mandates *v1MandateService
	// V1Margins is the service used to invoke /v1/billing/margins APIs.
	V1Margins *v1MarginService
	// V1OrchestrationPaymentAttempts is the service used to invoke /v1/orchestration/payment_attempts APIs.
	V1OrchestrationPaymentAttempts *v1OrchestrationPaymentAttemptService
	// V1Orders is the service used to invoke /v1/orders APIs.
	V1Orders *v1OrderService
	// V1PaymentAttemptRecords is the service used to invoke /v1/payment_attempt_records APIs.
	V1PaymentAttemptRecords *v1PaymentAttemptRecordService
	// V1PaymentIntentAmountDetailsLineItems is the service used to invoke /v1/payment_intents/{intent}/amount_details_line_items APIs.
	V1PaymentIntentAmountDetailsLineItems *v1PaymentIntentAmountDetailsLineItemService
	// V1PaymentIntents is the service used to invoke /v1/payment_intents APIs.
	V1PaymentIntents *v1PaymentIntentService
	// V1PaymentLinks is the service used to invoke /v1/payment_links APIs.
	V1PaymentLinks *v1PaymentLinkService
	// V1PaymentLocationCapabilities is the service used to invoke /v1/payment_location_capabilities APIs.
	V1PaymentLocationCapabilities *v1PaymentLocationCapabilityService
	// V1PaymentLocations is the service used to invoke /v1/payment_locations APIs.
	V1PaymentLocations *v1PaymentLocationService
	// V1PaymentMethodConfigurations is the service used to invoke /v1/payment_method_configurations APIs.
	V1PaymentMethodConfigurations *v1PaymentMethodConfigurationService
	// V1PaymentMethodDomains is the service used to invoke /v1/payment_method_domains APIs.
	V1PaymentMethodDomains *v1PaymentMethodDomainService
	// V1PaymentMethods is the service used to invoke /v1/payment_methods APIs.
	V1PaymentMethods *v1PaymentMethodService
	// V1PaymentPlans is the service used to invoke /v1/payment_plans APIs.
	V1PaymentPlans *v1PaymentPlanService
	// V1PaymentRecords is the service used to invoke /v1/payment_records APIs.
	V1PaymentRecords *v1PaymentRecordService
	// V1PaymentSources is the service used to invoke /v1/customers/{customer}/sources APIs.
	V1PaymentSources *v1PaymentSourceService
	// V1Payouts is the service used to invoke /v1/payouts APIs.
	V1Payouts *v1PayoutService
	// V1Persons is the service used to invoke /v1/accounts/{account}/persons APIs.
	V1Persons *v1PersonService
	// V1Plans is the service used to invoke /v1/plans APIs.
	V1Plans *v1PlanService
	// V1Prices is the service used to invoke /v1/prices APIs.
	V1Prices *v1PriceService
	// V1PricingExperiments is the service used to invoke /v1/pricing_experiments APIs.
	V1PricingExperiments *v1PricingExperimentService
	// V1PrivacyRedactionJobs is the service used to invoke /v1/privacy/redaction_jobs APIs.
	V1PrivacyRedactionJobs *v1PrivacyRedactionJobService
	// V1PrivacyRedactionJobValidationErrors is the service used to invoke /v1/privacy/redaction_jobs/{job}/validation_errors APIs.
	V1PrivacyRedactionJobValidationErrors *v1PrivacyRedactionJobValidationErrorService
	// V1ProductCatalogTrialOffers is the service used to invoke /v1/product_catalog/trial_offers APIs.
	V1ProductCatalogTrialOffers *v1ProductCatalogTrialOfferService
	// V1ProductFeatures is the service used to invoke /v1/products/{product}/features APIs.
	V1ProductFeatures *v1ProductFeatureService
	// V1Products is the service used to invoke /v1/products APIs.
	V1Products *v1ProductService
	// V1PromotionCodes is the service used to invoke /v1/promotion_codes APIs.
	V1PromotionCodes *v1PromotionCodeService
	// V1QuotePreviewInvoices is the service used to invoke /v1/quotes/{quote}/preview_invoices APIs.
	V1QuotePreviewInvoices *v1QuotePreviewInvoiceService
	// V1QuotePreviewSubscriptionSchedules is the service used to invoke /v1/quotes/{quote}/preview_subscription_schedules APIs.
	V1QuotePreviewSubscriptionSchedules *v1QuotePreviewSubscriptionScheduleService
	// V1Quotes is the service used to invoke /v1/quotes APIs.
	V1Quotes *v1QuoteService
	// V1RadarAccountEvaluations is the service used to invoke /v1/radar/account_evaluations APIs.
	V1RadarAccountEvaluations *v1RadarAccountEvaluationService
	// V1RadarBillingEvaluations is the service used to invoke /v1/radar/billing_evaluations APIs.
	V1RadarBillingEvaluations *v1RadarBillingEvaluationService
	// V1RadarCustomerEvaluations is the service used to invoke /v1/radar/customer_evaluations APIs.
	V1RadarCustomerEvaluations *v1RadarCustomerEvaluationService
	// V1RadarEarlyFraudWarnings is the service used to invoke /v1/radar/early_fraud_warnings APIs.
	V1RadarEarlyFraudWarnings *v1RadarEarlyFraudWarningService
	// V1RadarIssuingAuthorizationEvaluations is the service used to invoke /v1/radar/issuing_authorization_evaluations APIs.
	V1RadarIssuingAuthorizationEvaluations *v1RadarIssuingAuthorizationEvaluationService
	// V1RadarPaymentEvaluations is the service used to invoke /v1/radar/payment_evaluations APIs.
	V1RadarPaymentEvaluations *v1RadarPaymentEvaluationService
	// V1RadarValueListItems is the service used to invoke /v1/radar/value_list_items APIs.
	V1RadarValueListItems *v1RadarValueListItemService
	// V1RadarValueLists is the service used to invoke /v1/radar/value_lists APIs.
	V1RadarValueLists *v1RadarValueListService
	// V1Refunds is the service used to invoke /v1/refunds APIs.
	V1Refunds *v1RefundService
	// V1ReportingReportRuns is the service used to invoke /v1/reporting/report_runs APIs.
	V1ReportingReportRuns *v1ReportingReportRunService
	// V1ReportingReportTypes is the service used to invoke /v1/reporting/report_types APIs.
	V1ReportingReportTypes *v1ReportingReportTypeService
	// V1ReserveHolds is the service used to invoke /v1/reserve/holds APIs.
	V1ReserveHolds *v1ReserveHoldService
	// V1ReservePlans is the service used to invoke /v1/reserve/plans APIs.
	V1ReservePlans *v1ReservePlanService
	// V1ReserveReleases is the service used to invoke /v1/reserve/releases APIs.
	V1ReserveReleases *v1ReserveReleaseService
	// V1Reviews is the service used to invoke /v1/reviews APIs.
	V1Reviews *v1ReviewService
	// V1RiskForms is the service used to invoke /v1/risk/forms APIs.
	V1RiskForms *v1RiskFormService
	// V1SetupAttempts is the service used to invoke /v1/setup_attempts APIs.
	V1SetupAttempts *v1SetupAttemptService
	// V1SetupIntents is the service used to invoke /v1/setup_intents APIs.
	V1SetupIntents *v1SetupIntentService
	// V1SharedPaymentGrantedTokens is the service used to invoke /v1/shared_payment/granted_tokens APIs.
	V1SharedPaymentGrantedTokens *v1SharedPaymentGrantedTokenService
	// V1SharedPaymentIssuedTokens is the service used to invoke /v1/shared_payment/issued_tokens APIs.
	V1SharedPaymentIssuedTokens *v1SharedPaymentIssuedTokenService
	// V1ShippingRates is the service used to invoke /v1/shipping_rates APIs.
	V1ShippingRates *v1ShippingRateService
	// V1SigmaScheduledQueryRuns is the service used to invoke /v1/sigma/scheduled_query_runs APIs.
	V1SigmaScheduledQueryRuns *v1SigmaScheduledQueryRunService
	// V1Sources is the service used to invoke /v1/sources APIs.
	V1Sources *v1SourceService
	// V1SourceTransactions is the service used to invoke /v1/sources/{source}/source_transactions APIs.
	V1SourceTransactions *v1SourceTransactionService
	// V1SubscriptionItems is the service used to invoke /v1/subscription_items APIs.
	V1SubscriptionItems *v1SubscriptionItemService
	// V1Subscriptions is the service used to invoke /v1/subscriptions APIs.
	V1Subscriptions *v1SubscriptionService
	// V1SubscriptionSchedules is the service used to invoke /v1/subscription_schedules APIs.
	V1SubscriptionSchedules *v1SubscriptionScheduleService
	// V1TaxAssociations is the service used to invoke association related APIs.
	V1TaxAssociations *v1TaxAssociationService
	// V1TaxCalculations is the service used to invoke /v1/tax/calculations APIs.
	V1TaxCalculations *v1TaxCalculationService
	// V1TaxCertificates is the service used to invoke /v1/tax/certificates APIs.
	V1TaxCertificates *v1TaxCertificateService
	// V1TaxCodes is the service used to invoke /v1/tax_codes APIs.
	V1TaxCodes *v1TaxCodeService
	// V1TaxForms is the service used to invoke /v1/tax/forms APIs.
	V1TaxForms *v1TaxFormService
	// V1TaxFunds is the service used to invoke /v1/tax_funds APIs.
	V1TaxFunds *v1TaxFundService
	// V1TaxIDs is the service used to invoke /v1/tax_ids APIs.
	V1TaxIDs *v1TaxIDService
	// V1TaxLocations is the service used to invoke /v1/tax/locations APIs.
	V1TaxLocations *v1TaxLocationService
	// V1TaxRates is the service used to invoke /v1/tax_rates APIs.
	V1TaxRates *v1TaxRateService
	// V1TaxRegistrations is the service used to invoke /v1/tax/registrations APIs.
	V1TaxRegistrations *v1TaxRegistrationService
	// V1TaxSettings is the service used to invoke /v1/tax/settings APIs.
	V1TaxSettings *v1TaxSettingsService
	// V1TaxTransactions is the service used to invoke /v1/tax/transactions APIs.
	V1TaxTransactions *v1TaxTransactionService
	// V1TerminalConfigurations is the service used to invoke /v1/terminal/configurations APIs.
	V1TerminalConfigurations *v1TerminalConfigurationService
	// V1TerminalConnectionTokens is the service used to invoke /v1/terminal/connection_tokens APIs.
	V1TerminalConnectionTokens *v1TerminalConnectionTokenService
	// V1TerminalDeployPlans is the service used to invoke /v1/terminal/deploy_plans APIs.
	V1TerminalDeployPlans *v1TerminalDeployPlanService
	// V1TerminalDeviceAssets is the service used to invoke /v1/terminal/device_assets APIs.
	V1TerminalDeviceAssets *v1TerminalDeviceAssetService
	// V1TerminalDeviceAssetVersions is the service used to invoke /v1/terminal/device_asset_versions APIs.
	V1TerminalDeviceAssetVersions *v1TerminalDeviceAssetVersionService
	// V1TerminalDeviceDeployGroups is the service used to invoke /v1/terminal/device_deploy_groups APIs.
	V1TerminalDeviceDeployGroups *v1TerminalDeviceDeployGroupService
	// V1TerminalLocations is the service used to invoke /v1/terminal/locations APIs.
	V1TerminalLocations *v1TerminalLocationService
	// V1TerminalOnboardingLinks is the service used to invoke /v1/terminal/onboarding_links APIs.
	V1TerminalOnboardingLinks *v1TerminalOnboardingLinkService
	// V1TerminalReaderCollectedData is the service used to invoke /v1/terminal/reader_collected_data APIs.
	V1TerminalReaderCollectedData *v1TerminalReaderCollectedDataService
	// V1TerminalReaders is the service used to invoke /v1/terminal/readers APIs.
	V1TerminalReaders *v1TerminalReaderService
	// V1TestHelpersCapitalFinancingOffers is the service used to invoke /v1/capital/financing_offers APIs.
	V1TestHelpersCapitalFinancingOffers *v1TestHelpersCapitalFinancingOfferService
	// V1TestHelpersConfirmationTokens is the service used to invoke /v1/confirmation_tokens APIs.
	V1TestHelpersConfirmationTokens *v1TestHelpersConfirmationTokenService
	// V1TestHelpersCustomers is the service used to invoke /v1/customers APIs.
	V1TestHelpersCustomers *v1TestHelpersCustomerService
	// V1TestHelpersIssuingAuthorizations is the service used to invoke /v1/issuing/authorizations APIs.
	V1TestHelpersIssuingAuthorizations *v1TestHelpersIssuingAuthorizationService
	// V1TestHelpersIssuingCards is the service used to invoke /v1/issuing/cards APIs.
	V1TestHelpersIssuingCards *v1TestHelpersIssuingCardService
	// V1TestHelpersIssuingDisputes is the service used to invoke /v1/issuing/disputes APIs.
	V1TestHelpersIssuingDisputes *v1TestHelpersIssuingDisputeService
	// V1TestHelpersIssuingPersonalizationDesigns is the service used to invoke /v1/issuing/personalization_designs APIs.
	V1TestHelpersIssuingPersonalizationDesigns *v1TestHelpersIssuingPersonalizationDesignService
	// V1TestHelpersIssuingTransactions is the service used to invoke /v1/issuing/transactions APIs.
	V1TestHelpersIssuingTransactions *v1TestHelpersIssuingTransactionService
	// V1TestHelpersPaymentIntents is the service used to invoke /v1/payment_intents APIs.
	V1TestHelpersPaymentIntents *v1TestHelpersPaymentIntentService
	// V1TestHelpersRefunds is the service used to invoke /v1/refunds APIs.
	V1TestHelpersRefunds *v1TestHelpersRefundService
	// V1TestHelpersSharedPaymentGrantedTokens is the service used to invoke /v1/shared_payment/granted_tokens APIs.
	V1TestHelpersSharedPaymentGrantedTokens *v1TestHelpersSharedPaymentGrantedTokenService
	// V1TestHelpersTerminalReaders is the service used to invoke /v1/terminal/readers APIs.
	V1TestHelpersTerminalReaders *v1TestHelpersTerminalReaderService
	// V1TestHelpersTestClocks is the service used to invoke /v1/test_helpers/test_clocks APIs.
	V1TestHelpersTestClocks *v1TestHelpersTestClockService
	// V1TestHelpersTreasuryInboundTransfers is the service used to invoke /v1/treasury/inbound_transfers APIs.
	V1TestHelpersTreasuryInboundTransfers *v1TestHelpersTreasuryInboundTransferService
	// V1TestHelpersTreasuryOutboundPayments is the service used to invoke /v1/treasury/outbound_payments APIs.
	V1TestHelpersTreasuryOutboundPayments *v1TestHelpersTreasuryOutboundPaymentService
	// V1TestHelpersTreasuryOutboundTransfers is the service used to invoke /v1/treasury/outbound_transfers APIs.
	V1TestHelpersTreasuryOutboundTransfers *v1TestHelpersTreasuryOutboundTransferService
	// V1TestHelpersTreasuryReceivedCredits is the service used to invoke /v1/treasury/received_credits APIs.
	V1TestHelpersTreasuryReceivedCredits *v1TestHelpersTreasuryReceivedCreditService
	// V1TestHelpersTreasuryReceivedDebits is the service used to invoke /v1/treasury/received_debits APIs.
	V1TestHelpersTreasuryReceivedDebits *v1TestHelpersTreasuryReceivedDebitService
	// V1ThreeDSecureAuthentications is the service used to invoke /v1/three_d_secure/authentications APIs.
	V1ThreeDSecureAuthentications *v1ThreeDSecureAuthenticationService
	// V1Tokens is the service used to invoke /v1/tokens APIs.
	V1Tokens *v1TokenService
	// V1Topups is the service used to invoke /v1/topups APIs.
	V1Topups *v1TopupService
	// V1TransferReversals is the service used to invoke /v1/transfers/{id}/reversals APIs.
	V1TransferReversals *v1TransferReversalService
	// V1Transfers is the service used to invoke /v1/transfers APIs.
	V1Transfers *v1TransferService
	// V1TreasuryCreditReversals is the service used to invoke /v1/treasury/credit_reversals APIs.
	V1TreasuryCreditReversals *v1TreasuryCreditReversalService
	// V1TreasuryDebitReversals is the service used to invoke /v1/treasury/debit_reversals APIs.
	V1TreasuryDebitReversals *v1TreasuryDebitReversalService
	// V1TreasuryFinancialAccounts is the service used to invoke /v1/treasury/financial_accounts APIs.
	V1TreasuryFinancialAccounts *v1TreasuryFinancialAccountService
	// V1TreasuryInboundTransfers is the service used to invoke /v1/treasury/inbound_transfers APIs.
	V1TreasuryInboundTransfers *v1TreasuryInboundTransferService
	// V1TreasuryOutboundPayments is the service used to invoke /v1/treasury/outbound_payments APIs.
	V1TreasuryOutboundPayments *v1TreasuryOutboundPaymentService
	// V1TreasuryOutboundTransfers is the service used to invoke /v1/treasury/outbound_transfers APIs.
	V1TreasuryOutboundTransfers *v1TreasuryOutboundTransferService
	// V1TreasuryReceivedCredits is the service used to invoke /v1/treasury/received_credits APIs.
	V1TreasuryReceivedCredits *v1TreasuryReceivedCreditService
	// V1TreasuryReceivedDebits is the service used to invoke /v1/treasury/received_debits APIs.
	V1TreasuryReceivedDebits *v1TreasuryReceivedDebitService
	// V1TreasuryTransactionEntries is the service used to invoke /v1/treasury/transaction_entries APIs.
	V1TreasuryTransactionEntries *v1TreasuryTransactionEntryService
	// V1TreasuryTransactions is the service used to invoke /v1/treasury/transactions APIs.
	V1TreasuryTransactions *v1TreasuryTransactionService
	// V1WebhookEndpoints is the service used to invoke /v1/webhook_endpoints APIs.
	V1WebhookEndpoints *v1WebhookEndpointService
	// V2BillingBillSettings is the service used to invoke /v2/billing/bill_settings APIs.
	V2BillingBillSettings *v2BillingBillSettingService
	// V2BillingBillSettingsVersions is the service used to invoke /v2/billing/bill_settings/{bill_setting_id}/versions APIs.
	V2BillingBillSettingsVersions *v2BillingBillSettingsVersionService
	// V2BillingCollectionSettings is the service used to invoke /v2/billing/collection_settings APIs.
	V2BillingCollectionSettings *v2BillingCollectionSettingService
	// V2BillingCollectionSettingsVersions is the service used to invoke /v2/billing/collection_settings/{collection_setting_id}/versions APIs.
	V2BillingCollectionSettingsVersions *v2BillingCollectionSettingsVersionService
	// V2BillingContracts is the service used to invoke /v2/billing/contracts APIs.
	V2BillingContracts *v2BillingContractService
	// V2BillingContractsTerms is the service used to invoke term related APIs.
	V2BillingContractsTerms *v2BillingContractsTermService
	// V2BillingContractsTermsQuantityChanges is the service used to invoke quantitychange related APIs.
	V2BillingContractsTermsQuantityChanges *v2BillingContractsTermsQuantityChangeService
	// V2BillingCustomPricingUnits is the service used to invoke /v2/billing/custom_pricing_units APIs.
	V2BillingCustomPricingUnits *v2BillingCustomPricingUnitService
	// V2BillingGroups is the service used to invoke /v2/billing/groups APIs.
	V2BillingGroups *v2BillingGroupService
	// V2BillingGroupsInvoices is the service used to invoke /v2/billing/groups/{id}/invoices APIs.
	V2BillingGroupsInvoices *v2BillingGroupsInvoiceService
	// V2BillingGroupsSpendModifierRules is the service used to invoke /v2/billing/groups/{group_id}/spend_modifier_rules APIs.
	V2BillingGroupsSpendModifierRules *v2BillingGroupsSpendModifierRuleService
	// V2BillingIntents is the service used to invoke /v2/billing/intents APIs.
	V2BillingIntents *v2BillingIntentService
	// V2BillingIntentsActions is the service used to invoke /v2/billing/intents/{intent_id}/actions APIs.
	V2BillingIntentsActions *v2BillingIntentsActionService
	// V2BillingLicensedItems is the service used to invoke /v2/billing/licensed_items APIs.
	V2BillingLicensedItems *v2BillingLicensedItemService
	// V2BillingLicenseFees is the service used to invoke /v2/billing/license_fees APIs.
	V2BillingLicenseFees *v2BillingLicenseFeeService
	// V2BillingLicenseFeesVersions is the service used to invoke /v2/billing/license_fees/{license_fee_id}/versions APIs.
	V2BillingLicenseFeesVersions *v2BillingLicenseFeesVersionService
	// V2BillingMeteredItems is the service used to invoke /v2/billing/metered_items APIs.
	V2BillingMeteredItems *v2BillingMeteredItemService
	// V2BillingMeterEventAdjustments is the service used to invoke /v2/billing/meter_event_adjustments APIs.
	V2BillingMeterEventAdjustments *v2BillingMeterEventAdjustmentService
	// V2BillingMeterEvents is the service used to invoke /v2/billing/meter_events APIs.
	V2BillingMeterEvents *v2BillingMeterEventService
	// V2BillingMeterEventSessions is the service used to invoke /v2/billing/meter_event_session APIs.
	V2BillingMeterEventSessions *v2BillingMeterEventSessionService
	// V2BillingMeterEventStreams is the service used to invoke /v2/billing/meter_event_stream APIs.
	V2BillingMeterEventStreams *v2BillingMeterEventStreamService
	// V2BillingOneTimeItems is the service used to invoke /v2/billing/one_time_items APIs.
	V2BillingOneTimeItems *v2BillingOneTimeItemService
	// V2BillingPricingPlans is the service used to invoke /v2/billing/pricing_plans APIs.
	V2BillingPricingPlans *v2BillingPricingPlanService
	// V2BillingPricingPlansComponents is the service used to invoke /v2/billing/pricing_plans/{pricing_plan_id}/components APIs.
	V2BillingPricingPlansComponents *v2BillingPricingPlansComponentService
	// V2BillingPricingPlanSubscriptions is the service used to invoke /v2/billing/pricing_plan_subscriptions APIs.
	V2BillingPricingPlanSubscriptions *v2BillingPricingPlanSubscriptionService
	// V2BillingPricingPlansVersions is the service used to invoke /v2/billing/pricing_plans/{pricing_plan_id}/versions APIs.
	V2BillingPricingPlansVersions *v2BillingPricingPlansVersionService
	// V2BillingProfiles is the service used to invoke /v2/billing/profiles APIs.
	V2BillingProfiles *v2BillingProfileService
	// V2BillingRateCards is the service used to invoke /v2/billing/rate_cards APIs.
	V2BillingRateCards *v2BillingRateCardService
	// V2BillingRateCardsCustomPricingUnitOverageRates is the service used to invoke /v2/billing/rate_cards/{rate_card_id}/custom_pricing_unit_overage_rates APIs.
	V2BillingRateCardsCustomPricingUnitOverageRates *v2BillingRateCardsCustomPricingUnitOverageRateService
	// V2BillingRateCardsRates is the service used to invoke /v2/billing/rate_cards/{rate_card_id}/rates APIs.
	V2BillingRateCardsRates *v2BillingRateCardsRateService
	// V2BillingRateCardSubscriptions is the service used to invoke /v2/billing/rate_card_subscriptions APIs.
	V2BillingRateCardSubscriptions *v2BillingRateCardSubscriptionService
	// V2BillingRateCardsVersions is the service used to invoke /v2/billing/rate_cards/{rate_card_id}/versions APIs.
	V2BillingRateCardsVersions *v2BillingRateCardsVersionService
	// V2BillingServiceActions is the service used to invoke /v2/billing/service_actions APIs.
	V2BillingServiceActions *v2BillingServiceActionService
	// V2CommerceProductCatalogImports is the service used to invoke /v2/commerce/product_catalog/imports APIs.
	V2CommerceProductCatalogImports *v2CommerceProductCatalogImportService
	// V2CoreAccountEvaluations is the service used to invoke /v2/core/account_evaluations APIs.
	V2CoreAccountEvaluations *v2CoreAccountEvaluationService
	// V2CoreAccountLinks is the service used to invoke /v2/core/account_links APIs.
	V2CoreAccountLinks *v2CoreAccountLinkService
	// V2CoreAccounts is the service used to invoke /v2/core/accounts APIs.
	V2CoreAccounts *v2CoreAccountService
	// V2CoreAccountSessions is the service used to invoke /v2/core/account_sessions APIs.
	V2CoreAccountSessions *v2CoreAccountSessionService
	// V2CoreAccountsMerges is the service used to invoke /v2/core/accounts/{account_id}/merges APIs.
	V2CoreAccountsMerges *v2CoreAccountsMergeService
	// V2CoreAccountsPersons is the service used to invoke /v2/core/accounts/{account_id}/persons APIs.
	V2CoreAccountsPersons *v2CoreAccountsPersonService
	// V2CoreAccountsPersonTokens is the service used to invoke /v2/core/accounts/{account_id}/person_tokens APIs.
	V2CoreAccountsPersonTokens *v2CoreAccountsPersonTokenService
	// V2CoreAccountTokens is the service used to invoke /v2/core/account_tokens APIs.
	V2CoreAccountTokens *v2CoreAccountTokenService
	// V2CoreApprovalRequests is the service used to invoke /v2/core/approval_requests APIs.
	V2CoreApprovalRequests *v2CoreApprovalRequestService
	// V2CoreBatchJobs is the service used to invoke /v2/core/batch_jobs APIs.
	V2CoreBatchJobs *v2CoreBatchJobService
	// V2CoreClaimableSandboxes is the service used to invoke /v2/core/claimable_sandboxes APIs.
	V2CoreClaimableSandboxes *v2CoreClaimableSandboxService
	// V2CoreConnectionSessions is the service used to invoke /v2/core/connection_sessions APIs.
	V2CoreConnectionSessions *v2CoreConnectionSessionService
	// V2CoreEventDestinations is the service used to invoke /v2/core/event_destinations APIs.
	V2CoreEventDestinations *v2CoreEventDestinationService
	// V2CoreEvents is the service used to invoke /v2/core/events APIs.
	V2CoreEvents *v2CoreEventService
	// V2CoreFeeBatches is the service used to invoke /v2/core/fee_batches APIs.
	V2CoreFeeBatches *v2CoreFeeBatchService
	// V2CoreFeeEntries is the service used to invoke /v2/core/fee_entries APIs.
	V2CoreFeeEntries *v2CoreFeeEntryService
	// V2CoreHealthAlerts is the service used to invoke /v2/core/health/alerts APIs.
	V2CoreHealthAlerts *v2CoreHealthAlertService
	// V2CoreHealthAlertsHistories is the service used to invoke /v2/core/health/alerts/{id}/history APIs.
	V2CoreHealthAlertsHistories *v2CoreHealthAlertsHistoryService
	// V2CoreVaultGBBankAccounts is the service used to invoke /v2/core/vault/gb_bank_accounts APIs.
	V2CoreVaultGBBankAccounts *v2CoreVaultGBBankAccountService
	// V2CoreVaultNetworkTokens is the service used to invoke /v2/core/vault/network_tokens APIs.
	V2CoreVaultNetworkTokens *v2CoreVaultNetworkTokenService
	// V2CoreVaultOutboundRoutes is the service used to invoke /v2/core/vault/outbound_routes APIs.
	V2CoreVaultOutboundRoutes *v2CoreVaultOutboundRouteService
	// V2CoreVaultUSBankAccounts is the service used to invoke /v2/core/vault/us_bank_accounts APIs.
	V2CoreVaultUSBankAccounts *v2CoreVaultUSBankAccountService
	// V2DataAnalyticsMetricQueries is the service used to invoke /v2/data/analytics/metric_query APIs.
	V2DataAnalyticsMetricQueries *v2DataAnalyticsMetricQueryService
	// V2DataOperations is the service used to invoke operation related APIs.
	V2DataOperations *v2DataOperationService
	// V2DataQueryRuns is the service used to invoke /v2/data/query_runs APIs.
	V2DataQueryRuns *v2DataQueryRunService
	// V2DataReportingQueryRuns is the service used to invoke /v2/data/reporting/query_runs APIs.
	V2DataReportingQueryRuns *v2DataReportingQueryRunService
	// V2DataReportRuns is the service used to invoke /v2/data/report_runs APIs.
	V2DataReportRuns *v2DataReportRunService
	// V2DataReports is the service used to invoke /v2/data/reports APIs.
	V2DataReports *v2DataReportService
	// V2DataSchemas is the service used to invoke /v2/data/schemas APIs.
	V2DataSchemas *v2DataSchemaService
	// V2ExtendExtensions is the service used to invoke /v2/extend/extensions APIs.
	V2ExtendExtensions *v2ExtendExtensionService
	// V2ExtendExtensionsVersions is the service used to invoke /v2/extend/extensions/{extension_id}/versions APIs.
	V2ExtendExtensionsVersions *v2ExtendExtensionsVersionService
	// V2ExtendObjectDefinitions is the service used to invoke /v2/extend/object_definitions APIs.
	V2ExtendObjectDefinitions *v2ExtendObjectDefinitionService
	// V2ExtendObjectDefinitionsVersions is the service used to invoke /v2/extend/object_definitions/{object_definition_id}/versions APIs.
	V2ExtendObjectDefinitionsVersions *v2ExtendObjectDefinitionsVersionService
	// V2ExtendWorkflowRuns is the service used to invoke /v2/extend/workflow_runs APIs.
	V2ExtendWorkflowRuns *v2ExtendWorkflowRunService
	// V2ExtendWorkflows is the service used to invoke /v2/extend/workflows APIs.
	V2ExtendWorkflows *v2ExtendWorkflowService
	// V2IamActivityLogs is the service used to invoke /v2/iam/activity_logs APIs.
	V2IamActivityLogs *v2IamActivityLogService
	// V2IamAPIKeys is the service used to invoke /v2/iam/api_keys APIs.
	V2IamAPIKeys *v2IamAPIKeyService
	// V2MoneyManagementAdjustments is the service used to invoke /v2/money_management/adjustments APIs.
	V2MoneyManagementAdjustments *v2MoneyManagementAdjustmentService
	// V2MoneyManagementCurrencyConversions is the service used to invoke /v2/money_management/currency_conversions APIs.
	V2MoneyManagementCurrencyConversions *v2MoneyManagementCurrencyConversionService
	// V2MoneyManagementDebitDisputes is the service used to invoke /v2/money_management/debit_disputes APIs.
	V2MoneyManagementDebitDisputes *v2MoneyManagementDebitDisputeService
	// V2MoneyManagementDisputeAdjustments is the service used to invoke /v2/money_management/dispute_adjustments APIs.
	V2MoneyManagementDisputeAdjustments *v2MoneyManagementDisputeAdjustmentService
	// V2MoneyManagementDisputes is the service used to invoke /v2/money_management/disputes APIs.
	V2MoneyManagementDisputes *v2MoneyManagementDisputeService
	// V2MoneyManagementEarnedCredits is the service used to invoke /v2/money_management/earned_credits APIs.
	V2MoneyManagementEarnedCredits *v2MoneyManagementEarnedCreditService
	// V2MoneyManagementFinancialAccounts is the service used to invoke /v2/money_management/financial_accounts APIs.
	V2MoneyManagementFinancialAccounts *v2MoneyManagementFinancialAccountService
	// V2MoneyManagementFinancialAccountsStatements is the service used to invoke /v2/money_management/financial_accounts/{financial_account_id}/statements APIs.
	V2MoneyManagementFinancialAccountsStatements *v2MoneyManagementFinancialAccountsStatementService
	// V2MoneyManagementFinancialAccountsWalletExports is the service used to invoke walletexport related APIs.
	V2MoneyManagementFinancialAccountsWalletExports *v2MoneyManagementFinancialAccountsWalletExportService
	// V2MoneyManagementFinancialAddresses is the service used to invoke /v2/money_management/financial_addresses APIs.
	V2MoneyManagementFinancialAddresses *v2MoneyManagementFinancialAddressService
	// V2MoneyManagementFundingIntents is the service used to invoke /v2/money_management/funding_intents APIs.
	V2MoneyManagementFundingIntents *v2MoneyManagementFundingIntentService
	// V2MoneyManagementFundingSessions is the service used to invoke /v2/money_management/funding_sessions APIs.
	V2MoneyManagementFundingSessions *v2MoneyManagementFundingSessionService
	// V2MoneyManagementInboundFundings is the service used to invoke /v2/money_management/inbound_fundings APIs.
	V2MoneyManagementInboundFundings *v2MoneyManagementInboundFundingService
	// V2MoneyManagementInboundTransferMandates is the service used to invoke /v2/money_management/inbound_transfer_mandates APIs.
	V2MoneyManagementInboundTransferMandates *v2MoneyManagementInboundTransferMandateService
	// V2MoneyManagementInboundTransfers is the service used to invoke /v2/money_management/inbound_transfers APIs.
	V2MoneyManagementInboundTransfers *v2MoneyManagementInboundTransferService
	// V2MoneyManagementOutboundPaymentQuotes is the service used to invoke /v2/money_management/outbound_payment_quotes APIs.
	V2MoneyManagementOutboundPaymentQuotes *v2MoneyManagementOutboundPaymentQuoteService
	// V2MoneyManagementOutboundPayments is the service used to invoke /v2/money_management/outbound_payments APIs.
	V2MoneyManagementOutboundPayments *v2MoneyManagementOutboundPaymentService
	// V2MoneyManagementOutboundSetupIntents is the service used to invoke /v2/money_management/outbound_setup_intents APIs.
	V2MoneyManagementOutboundSetupIntents *v2MoneyManagementOutboundSetupIntentService
	// V2MoneyManagementOutboundTransfers is the service used to invoke /v2/money_management/outbound_transfers APIs.
	V2MoneyManagementOutboundTransfers *v2MoneyManagementOutboundTransferService
	// V2MoneyManagementPayoutIntents is the service used to invoke /v2/money_management/payout_intents APIs.
	V2MoneyManagementPayoutIntents *v2MoneyManagementPayoutIntentService
	// V2MoneyManagementPayoutMethods is the service used to invoke /v2/money_management/payout_methods APIs.
	V2MoneyManagementPayoutMethods *v2MoneyManagementPayoutMethodService
	// V2MoneyManagementPayoutMethodsBankAccountSpecs is the service used to invoke payoutmethodsbankaccountspec related APIs.
	V2MoneyManagementPayoutMethodsBankAccountSpecs *v2MoneyManagementPayoutMethodsBankAccountSpecService
	// V2MoneyManagementReceivedCredits is the service used to invoke /v2/money_management/received_credits APIs.
	V2MoneyManagementReceivedCredits *v2MoneyManagementReceivedCreditService
	// V2MoneyManagementReceivedDebitMandates is the service used to invoke /v2/money_management/received_debit_mandates APIs.
	V2MoneyManagementReceivedDebitMandates *v2MoneyManagementReceivedDebitMandateService
	// V2MoneyManagementReceivedDebits is the service used to invoke /v2/money_management/received_debits APIs.
	V2MoneyManagementReceivedDebits *v2MoneyManagementReceivedDebitService
	// V2MoneyManagementRecipientVerifications is the service used to invoke /v2/money_management/recipient_verifications APIs.
	V2MoneyManagementRecipientVerifications *v2MoneyManagementRecipientVerificationService
	// V2MoneyManagementRewardProgramEnrollments is the service used to invoke /v2/money_management/reward_program_enrollments APIs.
	V2MoneyManagementRewardProgramEnrollments *v2MoneyManagementRewardProgramEnrollmentService
	// V2MoneyManagementRewardPrograms is the service used to invoke /v2/money_management/reward_programs APIs.
	V2MoneyManagementRewardPrograms *v2MoneyManagementRewardProgramService
	// V2MoneyManagementRewardProgramsRules is the service used to invoke /v2/money_management/reward_programs/{reward_program_id}/rules APIs.
	V2MoneyManagementRewardProgramsRules *v2MoneyManagementRewardProgramsRuleService
	// V2MoneyManagementSpendingMandates is the service used to invoke /v2/money_management/spending_mandates APIs.
	V2MoneyManagementSpendingMandates *v2MoneyManagementSpendingMandateService
	// V2MoneyManagementTestHelpers is the service used to invoke testhelper related APIs.
	V2MoneyManagementTestHelpers *v2MoneyManagementTestHelperService
	// V2MoneyManagementTestHelpersFinancialAddresses is the service used to invoke financialaddress related APIs.
	V2MoneyManagementTestHelpersFinancialAddresses *v2MoneyManagementTestHelpersFinancialAddressService
	// V2MoneyManagementTransactionEntries is the service used to invoke /v2/money_management/transaction_entries APIs.
	V2MoneyManagementTransactionEntries *v2MoneyManagementTransactionEntryService
	// V2MoneyManagementTransactions is the service used to invoke /v2/money_management/transactions APIs.
	V2MoneyManagementTransactions *v2MoneyManagementTransactionService
	// V2NetworkBusinessProfiles is the service used to invoke businessprofile related APIs.
	V2NetworkBusinessProfiles *v2NetworkBusinessProfileService
	// V2OrchestratedCommerceAgreements is the service used to invoke /v2/orchestrated_commerce/agreements APIs.
	V2OrchestratedCommerceAgreements *v2OrchestratedCommerceAgreementService
	// V2PaymentsOffSessionPayments is the service used to invoke /v2/payments/off_session_payments APIs.
	V2PaymentsOffSessionPayments *v2PaymentsOffSessionPaymentService
	// V2PaymentsSettlementAllocationIntents is the service used to invoke /v2/payments/settlement_allocation_intents APIs.
	V2PaymentsSettlementAllocationIntents *v2PaymentsSettlementAllocationIntentService
	// V2PaymentsSettlementAllocationIntentsSplits is the service used to invoke /v2/payments/settlement_allocation_intents/{settlement_allocation_intent_id}/splits APIs.
	V2PaymentsSettlementAllocationIntentsSplits *v2PaymentsSettlementAllocationIntentsSplitService
	// V2ProvisioningCatalogProviders is the service used to invoke /v2/provisioning/catalog/providers APIs.
	V2ProvisioningCatalogProviders *v2ProvisioningCatalogProviderService
	// V2ProvisioningCatalogServices is the service used to invoke /v2/provisioning/catalog/services APIs.
	V2ProvisioningCatalogServices *v2ProvisioningCatalogServiceService
	// V2ProvisioningEligibilities is the service used to invoke eligibility related APIs.
	V2ProvisioningEligibilities *v2ProvisioningEligibilityService
	// V2ProvisioningPaymentMethodRequests is the service used to invoke /v2/provisioning/payment_method_requests APIs.
	V2ProvisioningPaymentMethodRequests *v2ProvisioningPaymentMethodRequestService
	// V2ProvisioningPaymentProfiles is the service used to invoke paymentprofile related APIs.
	V2ProvisioningPaymentProfiles *v2ProvisioningPaymentProfileService
	// V2ProvisioningProjects is the service used to invoke /v2/provisioning/projects APIs.
	V2ProvisioningProjects *v2ProvisioningProjectService
	// V2ProvisioningProviderConnectionRequests is the service used to invoke /v2/provisioning/provider_connection_requests APIs.
	V2ProvisioningProviderConnectionRequests *v2ProvisioningProviderConnectionRequestService
	// V2ProvisioningProviderConnections is the service used to invoke /v2/provisioning/provider_connections APIs.
	V2ProvisioningProviderConnections *v2ProvisioningProviderConnectionService
	// V2ProvisioningResources is the service used to invoke /v2/provisioning/resources APIs.
	V2ProvisioningResources *v2ProvisioningResourceService
	// V2ReportingReportRuns is the service used to invoke /v2/reporting/report_runs APIs.
	V2ReportingReportRuns *v2ReportingReportRunService
	// V2ReportingReports is the service used to invoke report related APIs.
	V2ReportingReports *v2ReportingReportService
	// V2RiskEvaluationOutcomes is the service used to invoke /v2/risk/evaluation_outcomes APIs.
	V2RiskEvaluationOutcomes *v2RiskEvaluationOutcomeService
	// V2RiskForms is the service used to invoke form related APIs.
	V2RiskForms *v2RiskFormService
	// V2SignalsAccountActivities is the service used to invoke /v2/signals/account_activities APIs.
	V2SignalsAccountActivities *v2SignalsAccountActivityService
	// V2SignalsAccountEvaluations is the service used to invoke /v2/signals/account_evaluations APIs.
	V2SignalsAccountEvaluations *v2SignalsAccountEvaluationService
	// V2SignalsAccountSignals is the service used to invoke /v2/signals/account_signals APIs.
	V2SignalsAccountSignals *v2SignalsAccountSignalService
	// V2SignalsPaymentRetryEvaluations is the service used to invoke /v2/signals/payment_retry_evaluations APIs.
	V2SignalsPaymentRetryEvaluations *v2SignalsPaymentRetryEvaluationService
	// V2SignalsPaymentRetrySignals is the service used to invoke paymentretrysignal related APIs.
	V2SignalsPaymentRetrySignals *v2SignalsPaymentRetrySignalService
	// V2TaxIntegrationConfigurations is the service used to invoke integrationconfiguration related APIs.
	V2TaxIntegrationConfigurations *v2TaxIntegrationConfigurationService
	// V2TaxManualRules is the service used to invoke /v2/tax/manual_rules APIs.
	V2TaxManualRules *v2TaxManualRuleService
	// V2TaxOperations is the service used to invoke operation related APIs.
	V2TaxOperations *v2TaxOperationService
	// V2TestHelpersMoneyManagementInboundTransfers is the service used to invoke inboundtransfer related APIs.
	V2TestHelpersMoneyManagementInboundTransfers *v2TestHelpersMoneyManagementInboundTransferService
	// V2TestHelpersMoneyManagements is the service used to invoke moneymanagement related APIs.
	V2TestHelpersMoneyManagements *v2TestHelpersMoneyManagementService
	// stripeClientStruct: The end of the section generated from our OpenAPI spec

	backends *Backends
	// A pointer so that output fmt produces without calling Format (e.g. %p on a
	// Client value, or a notification reached through an unexported field)
	// prints an address instead of the key.
	key *string
}

// NewClient creates a new Stripe [Client] with the given API key.
func NewClient(key string, opts ...ClientOption) *Client {
	usage := []string{"stripe_client_new"}
	client := &Client{}
	cfg := clientConfig{key: key, usage: usage}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(&cfg)
	}
	initClient(client, cfg)
	return client
}

func initClient(client *Client, cfg clientConfig) {
	if cfg.backends == nil {
		cfg.backends = &Backends{
			API:         &UsageBackend{B: GetBackend(APIBackend), Usage: cfg.usage},
			Connect:     &UsageBackend{B: GetBackend(ConnectBackend), Usage: cfg.usage},
			Uploads:     &UsageBackend{B: GetBackend(UploadsBackend), Usage: cfg.usage},
			MeterEvents: &UsageBackend{B: GetBackend(MeterEventsBackend), Usage: cfg.usage},
			config:      &BackendConfig{},
		}
	}
	backends := cfg.backends
	key := cfg.key
	client.backends = backends
	client.key = &key

	// stripeClientInit: The beginning of the section generated from our OpenAPI spec
	client.OAuth = &oauthService{B: backends.Connect, Key: key}
	client.V1AccountLinks = &v1AccountLinkService{B: backends.API, Key: key}
	client.V1AccountNotices = &v1AccountNoticeService{B: backends.API, Key: key}
	client.V1Accounts = &v1AccountService{B: backends.API, Key: key}
	client.V1AccountSessions = &v1AccountSessionService{B: backends.API, Key: key}
	client.V1AccountSignals = &v1AccountSignalsService{B: backends.API, Key: key}
	client.V1ApplePayDomains = &v1ApplePayDomainService{B: backends.API, Key: key}
	client.V1ApplicationFees = &v1ApplicationFeeService{B: backends.API, Key: key}
	client.V1AppsInstalls = &v1AppsInstallService{B: backends.API, Key: key}
	client.V1AppsSecrets = &v1AppsSecretService{B: backends.API, Key: key}
	client.V1Balance = &v1BalanceService{B: backends.API, Key: key}
	client.V1BalanceSettings = &v1BalanceSettingsService{B: backends.API, Key: key}
	client.V1BalanceTransactions = &v1BalanceTransactionService{B: backends.API, Key: key}
	client.V1BalanceTransfers = &v1BalanceTransferService{B: backends.API, Key: key}
	client.V1BankAccounts = &v1BankAccountService{B: backends.API, Key: key}
	client.V1BillingAlertNotifications = &v1BillingAlertNotificationService{B: backends.API, Key: key}
	client.V1BillingAlerts = &v1BillingAlertService{B: backends.API, Key: key}
	client.V1BillingAnalyticsMeterUsage = &v1BillingAnalyticsMeterUsageService{B: backends.API, Key: key}
	client.V1BillingCreditBalanceSummary = &v1BillingCreditBalanceSummaryService{B: backends.API, Key: key}
	client.V1BillingCreditBalanceTransactions = &v1BillingCreditBalanceTransactionService{B: backends.API, Key: key}
	client.V1BillingCreditGrants = &v1BillingCreditGrantService{B: backends.API, Key: key}
	client.V1BillingFeedbackOptions = &v1BillingFeedbackOptionService{B: backends.API, Key: key}
	client.V1BillingMeterEventAdjustments = &v1BillingMeterEventAdjustmentService{B: backends.API, Key: key}
	client.V1BillingMeterEvents = &v1BillingMeterEventService{B: backends.API, Key: key}
	client.V1BillingMeterEventSummaries = &v1BillingMeterEventSummaryService{B: backends.API, Key: key}
	client.V1BillingMeters = &v1BillingMeterService{B: backends.API, Key: key}
	client.V1BillingPortalConfigurations = &v1BillingPortalConfigurationService{B: backends.API, Key: key}
	client.V1BillingPortalSessions = &v1BillingPortalSessionService{B: backends.API, Key: key}
	client.V1Capabilities = &v1CapabilityService{B: backends.API, Key: key}
	client.V1CapitalFinancingOffers = &v1CapitalFinancingOfferService{B: backends.API, Key: key}
	client.V1CapitalFinancingSummary = &v1CapitalFinancingSummaryService{B: backends.API, Key: key}
	client.V1CapitalFinancingTransactions = &v1CapitalFinancingTransactionService{B: backends.API, Key: key}
	client.V1Cards = &v1CardService{B: backends.API, Key: key}
	client.V1CashBalances = &v1CashBalanceService{B: backends.API, Key: key}
	client.V1Charges = &v1ChargeService{B: backends.API, Key: key}
	client.V1CheckoutSessions = &v1CheckoutSessionService{B: backends.API, Key: key}
	client.V1ClimateOrders = &v1ClimateOrderService{B: backends.API, Key: key}
	client.V1ClimateProducts = &v1ClimateProductService{B: backends.API, Key: key}
	client.V1ClimateSuppliers = &v1ClimateSupplierService{B: backends.API, Key: key}
	client.V1ConfirmationTokens = &v1ConfirmationTokenService{B: backends.API, Key: key}
	client.V1CountrySpecs = &v1CountrySpecService{B: backends.API, Key: key}
	client.V1Coupons = &v1CouponService{B: backends.API, Key: key}
	client.V1CreditNotes = &v1CreditNoteService{B: backends.API, Key: key}
	client.V1CryptoCustomerConsumerWallets = &v1CryptoCustomerConsumerWalletService{B: backends.API, Key: key}
	client.V1CryptoCustomerPaymentTokens = &v1CryptoCustomerPaymentTokenService{B: backends.API, Key: key}
	client.V1CryptoCustomers = &v1CryptoCustomerService{B: backends.API, Key: key}
	client.V1CryptoDepositAddresses = &v1CryptoDepositAddressService{B: backends.API, Key: key}
	client.V1CryptoOnrampSessions = &v1CryptoOnrampSessionService{B: backends.API, Key: key}
	client.V1CryptoOnrampTransactionLimits = &v1CryptoOnrampTransactionLimitsService{B: backends.API, Key: key}
	client.V1CustomerBalanceTransactions = &v1CustomerBalanceTransactionService{B: backends.API, Key: key}
	client.V1CustomerCashBalanceTransactions = &v1CustomerCashBalanceTransactionService{B: backends.API, Key: key}
	client.V1Customers = &v1CustomerService{B: backends.API, Key: key}
	client.V1CustomerSessions = &v1CustomerSessionService{B: backends.API, Key: key}
	client.V1CustomerTaxExemptions = &v1CustomerTaxExemptionService{B: backends.API, Key: key}
	client.V1DelegatedCheckoutOrders = &v1DelegatedCheckoutOrderService{B: backends.API, Key: key}
	client.V1DelegatedCheckoutRequestedSessions = &v1DelegatedCheckoutRequestedSessionService{B: backends.API, Key: key}
	client.V1Disputes = &v1DisputeService{B: backends.API, Key: key}
	client.V1EntitlementsActiveEntitlements = &v1EntitlementsActiveEntitlementService{B: backends.API, Key: key}
	client.V1EntitlementsFeatures = &v1EntitlementsFeatureService{B: backends.API, Key: key}
	client.V1EphemeralKeys = &v1EphemeralKeyService{B: backends.API, Key: key}
	client.V1Events = &v1EventService{B: backends.API, Key: key}
	client.V1ExternalAccounts = &v1ExternalAccountService{B: backends.API, Key: key}
	client.V1FeeRefunds = &v1FeeRefundService{B: backends.API, Key: key}
	client.V1FileLinks = &v1FileLinkService{B: backends.API, Key: key}
	client.V1Files = &v1FileService{B: backends.API, BUploads: backends.Uploads, Key: key}
	client.V1FinancialConnectionsAccountInferredBalances = &v1FinancialConnectionsAccountInferredBalanceService{B: backends.API, Key: key}
	client.V1FinancialConnectionsAccounts = &v1FinancialConnectionsAccountService{B: backends.API, Key: key}
	client.V1FinancialConnectionsAuthorizations = &v1FinancialConnectionsAuthorizationService{B: backends.API, Key: key}
	client.V1FinancialConnectionsConsents = &v1FinancialConnectionsConsentService{B: backends.API, Key: key}
	client.V1FinancialConnectionsInstitutions = &v1FinancialConnectionsInstitutionService{B: backends.API, Key: key}
	client.V1FinancialConnectionsSessions = &v1FinancialConnectionsSessionService{B: backends.API, Key: key}
	client.V1FinancialConnectionsTransactions = &v1FinancialConnectionsTransactionService{B: backends.API, Key: key}
	client.V1ForwardingRequests = &v1ForwardingRequestService{B: backends.API, Key: key}
	client.V1FxQuotes = &v1FxQuoteService{B: backends.API, Key: key}
	client.V1GiftCardOperations = &v1GiftCardOperationService{B: backends.API, Key: key}
	client.V1GiftCards = &v1GiftCardService{B: backends.API, Key: key}
	client.V1IdentityBlocklistEntries = &v1IdentityBlocklistEntryService{B: backends.API, Key: key}
	client.V1IdentityVerificationReports = &v1IdentityVerificationReportService{B: backends.API, Key: key}
	client.V1IdentityVerificationSessions = &v1IdentityVerificationSessionService{B: backends.API, Key: key}
	client.V1InvoiceItems = &v1InvoiceItemService{B: backends.API, Key: key}
	client.V1InvoiceLineItems = &v1InvoiceLineItemService{B: backends.API, Key: key}
	client.V1InvoicePayments = &v1InvoicePaymentService{B: backends.API, Key: key}
	client.V1InvoiceRenderingTemplates = &v1InvoiceRenderingTemplateService{B: backends.API, Key: key}
	client.V1Invoices = &v1InvoiceService{B: backends.API, Key: key}
	client.V1IssuingAuthorizations = &v1IssuingAuthorizationService{B: backends.API, Key: key}
	client.V1IssuingCardholders = &v1IssuingCardholderService{B: backends.API, Key: key}
	client.V1IssuingCards = &v1IssuingCardService{B: backends.API, Key: key}
	client.V1IssuingCreditUnderwritingRecords = &v1IssuingCreditUnderwritingRecordService{B: backends.API, Key: key}
	client.V1IssuingDisputes = &v1IssuingDisputeService{B: backends.API, Key: key}
	client.V1IssuingDisputeSettlementDetails = &v1IssuingDisputeSettlementDetailService{B: backends.API, Key: key}
	client.V1IssuingFraudLiabilityDebits = &v1IssuingFraudLiabilityDebitService{B: backends.API, Key: key}
	client.V1IssuingPersonalizationDesigns = &v1IssuingPersonalizationDesignService{B: backends.API, Key: key}
	client.V1IssuingPhysicalBundles = &v1IssuingPhysicalBundleService{B: backends.API, Key: key}
	client.V1IssuingPrograms = &v1IssuingProgramService{B: backends.API, Key: key}
	client.V1IssuingTokens = &v1IssuingTokenService{B: backends.API, Key: key}
	client.V1IssuingTransactions = &v1IssuingTransactionService{B: backends.API, Key: key}
	client.V1LoginLinks = &v1LoginLinkService{B: backends.API, Key: key}
	client.V1Mandates = &v1MandateService{B: backends.API, Key: key}
	client.V1Margins = &v1MarginService{B: backends.API, Key: key}
	client.V1OrchestrationPaymentAttempts = &v1OrchestrationPaymentAttemptService{B: backends.API, Key: key}
	client.V1Orders = &v1OrderService{B: backends.API, Key: key}
	client.V1PaymentAttemptRecords = &v1PaymentAttemptRecordService{B: backends.API, Key: key}
	client.V1PaymentIntentAmountDetailsLineItems = &v1PaymentIntentAmountDetailsLineItemService{B: backends.API, Key: key}
	client.V1PaymentIntents = &v1PaymentIntentService{B: backends.API, Key: key}
	client.V1PaymentLinks = &v1PaymentLinkService{B: backends.API, Key: key}
	client.V1PaymentLocationCapabilities = &v1PaymentLocationCapabilityService{B: backends.API, Key: key}
	client.V1PaymentLocations = &v1PaymentLocationService{B: backends.API, Key: key}
	client.V1PaymentMethodConfigurations = &v1PaymentMethodConfigurationService{B: backends.API, Key: key}
	client.V1PaymentMethodDomains = &v1PaymentMethodDomainService{B: backends.API, Key: key}
	client.V1PaymentMethods = &v1PaymentMethodService{B: backends.API, Key: key}
	client.V1PaymentPlans = &v1PaymentPlanService{B: backends.API, Key: key}
	client.V1PaymentRecords = &v1PaymentRecordService{B: backends.API, Key: key}
	client.V1PaymentSources = &v1PaymentSourceService{B: backends.API, Key: key}
	client.V1Payouts = &v1PayoutService{B: backends.API, Key: key}
	client.V1Persons = &v1PersonService{B: backends.API, Key: key}
	client.V1Plans = &v1PlanService{B: backends.API, Key: key}
	client.V1Prices = &v1PriceService{B: backends.API, Key: key}
	client.V1PricingExperiments = &v1PricingExperimentService{B: backends.API, Key: key}
	client.V1PrivacyRedactionJobs = &v1PrivacyRedactionJobService{B: backends.API, Key: key}
	client.V1PrivacyRedactionJobValidationErrors = &v1PrivacyRedactionJobValidationErrorService{B: backends.API, Key: key}
	client.V1ProductCatalogTrialOffers = &v1ProductCatalogTrialOfferService{B: backends.API, Key: key}
	client.V1ProductFeatures = &v1ProductFeatureService{B: backends.API, Key: key}
	client.V1Products = &v1ProductService{B: backends.API, Key: key}
	client.V1PromotionCodes = &v1PromotionCodeService{B: backends.API, Key: key}
	client.V1QuotePreviewInvoices = &v1QuotePreviewInvoiceService{B: backends.API, Key: key}
	client.V1QuotePreviewSubscriptionSchedules = &v1QuotePreviewSubscriptionScheduleService{B: backends.API, Key: key}
	client.V1Quotes = &v1QuoteService{B: backends.API, BUploads: backends.Uploads, Key: key}
	client.V1RadarAccountEvaluations = &v1RadarAccountEvaluationService{B: backends.API, Key: key}
	client.V1RadarBillingEvaluations = &v1RadarBillingEvaluationService{B: backends.API, Key: key}
	client.V1RadarCustomerEvaluations = &v1RadarCustomerEvaluationService{B: backends.API, Key: key}
	client.V1RadarEarlyFraudWarnings = &v1RadarEarlyFraudWarningService{B: backends.API, Key: key}
	client.V1RadarIssuingAuthorizationEvaluations = &v1RadarIssuingAuthorizationEvaluationService{B: backends.API, Key: key}
	client.V1RadarPaymentEvaluations = &v1RadarPaymentEvaluationService{B: backends.API, Key: key}
	client.V1RadarValueListItems = &v1RadarValueListItemService{B: backends.API, Key: key}
	client.V1RadarValueLists = &v1RadarValueListService{B: backends.API, Key: key}
	client.V1Refunds = &v1RefundService{B: backends.API, Key: key}
	client.V1ReportingReportRuns = &v1ReportingReportRunService{B: backends.API, Key: key}
	client.V1ReportingReportTypes = &v1ReportingReportTypeService{B: backends.API, Key: key}
	client.V1ReserveHolds = &v1ReserveHoldService{B: backends.API, Key: key}
	client.V1ReservePlans = &v1ReservePlanService{B: backends.API, Key: key}
	client.V1ReserveReleases = &v1ReserveReleaseService{B: backends.API, Key: key}
	client.V1Reviews = &v1ReviewService{B: backends.API, Key: key}
	client.V1RiskForms = &v1RiskFormService{B: backends.API, Key: key}
	client.V1SetupAttempts = &v1SetupAttemptService{B: backends.API, Key: key}
	client.V1SetupIntents = &v1SetupIntentService{B: backends.API, Key: key}
	client.V1SharedPaymentGrantedTokens = &v1SharedPaymentGrantedTokenService{B: backends.API, Key: key}
	client.V1SharedPaymentIssuedTokens = &v1SharedPaymentIssuedTokenService{B: backends.API, Key: key}
	client.V1ShippingRates = &v1ShippingRateService{B: backends.API, Key: key}
	client.V1SigmaScheduledQueryRuns = &v1SigmaScheduledQueryRunService{B: backends.API, Key: key}
	client.V1Sources = &v1SourceService{B: backends.API, Key: key}
	client.V1SourceTransactions = &v1SourceTransactionService{B: backends.API, Key: key}
	client.V1SubscriptionItems = &v1SubscriptionItemService{B: backends.API, Key: key}
	client.V1Subscriptions = &v1SubscriptionService{B: backends.API, Key: key}
	client.V1SubscriptionSchedules = &v1SubscriptionScheduleService{B: backends.API, Key: key}
	client.V1TaxAssociations = &v1TaxAssociationService{B: backends.API, Key: key}
	client.V1TaxCalculations = &v1TaxCalculationService{B: backends.API, Key: key}
	client.V1TaxCertificates = &v1TaxCertificateService{B: backends.API, Key: key}
	client.V1TaxCodes = &v1TaxCodeService{B: backends.API, Key: key}
	client.V1TaxForms = &v1TaxFormService{B: backends.API, BUploads: backends.Uploads, Key: key}
	client.V1TaxFunds = &v1TaxFundService{B: backends.API, Key: key}
	client.V1TaxIDs = &v1TaxIDService{B: backends.API, Key: key}
	client.V1TaxLocations = &v1TaxLocationService{B: backends.API, Key: key}
	client.V1TaxRates = &v1TaxRateService{B: backends.API, Key: key}
	client.V1TaxRegistrations = &v1TaxRegistrationService{B: backends.API, Key: key}
	client.V1TaxSettings = &v1TaxSettingsService{B: backends.API, Key: key}
	client.V1TaxTransactions = &v1TaxTransactionService{B: backends.API, Key: key}
	client.V1TerminalConfigurations = &v1TerminalConfigurationService{B: backends.API, Key: key}
	client.V1TerminalConnectionTokens = &v1TerminalConnectionTokenService{B: backends.API, Key: key}
	client.V1TerminalDeployPlans = &v1TerminalDeployPlanService{B: backends.API, Key: key}
	client.V1TerminalDeviceAssets = &v1TerminalDeviceAssetService{B: backends.API, Key: key}
	client.V1TerminalDeviceAssetVersions = &v1TerminalDeviceAssetVersionService{B: backends.API, Key: key}
	client.V1TerminalDeviceDeployGroups = &v1TerminalDeviceDeployGroupService{B: backends.API, Key: key}
	client.V1TerminalLocations = &v1TerminalLocationService{B: backends.API, Key: key}
	client.V1TerminalOnboardingLinks = &v1TerminalOnboardingLinkService{B: backends.API, Key: key}
	client.V1TerminalReaderCollectedData = &v1TerminalReaderCollectedDataService{B: backends.API, Key: key}
	client.V1TerminalReaders = &v1TerminalReaderService{B: backends.API, Key: key}
	client.V1TestHelpersCapitalFinancingOffers = &v1TestHelpersCapitalFinancingOfferService{B: backends.API, Key: key}
	client.V1TestHelpersConfirmationTokens = &v1TestHelpersConfirmationTokenService{B: backends.API, Key: key}
	client.V1TestHelpersCustomers = &v1TestHelpersCustomerService{B: backends.API, Key: key}
	client.V1TestHelpersIssuingAuthorizations = &v1TestHelpersIssuingAuthorizationService{B: backends.API, Key: key}
	client.V1TestHelpersIssuingCards = &v1TestHelpersIssuingCardService{B: backends.API, Key: key}
	client.V1TestHelpersIssuingDisputes = &v1TestHelpersIssuingDisputeService{B: backends.API, Key: key}
	client.V1TestHelpersIssuingPersonalizationDesigns = &v1TestHelpersIssuingPersonalizationDesignService{B: backends.API, Key: key}
	client.V1TestHelpersIssuingTransactions = &v1TestHelpersIssuingTransactionService{B: backends.API, Key: key}
	client.V1TestHelpersPaymentIntents = &v1TestHelpersPaymentIntentService{B: backends.API, Key: key}
	client.V1TestHelpersRefunds = &v1TestHelpersRefundService{B: backends.API, Key: key}
	client.V1TestHelpersSharedPaymentGrantedTokens = &v1TestHelpersSharedPaymentGrantedTokenService{B: backends.API, Key: key}
	client.V1TestHelpersTerminalReaders = &v1TestHelpersTerminalReaderService{B: backends.API, Key: key}
	client.V1TestHelpersTestClocks = &v1TestHelpersTestClockService{B: backends.API, Key: key}
	client.V1TestHelpersTreasuryInboundTransfers = &v1TestHelpersTreasuryInboundTransferService{B: backends.API, Key: key}
	client.V1TestHelpersTreasuryOutboundPayments = &v1TestHelpersTreasuryOutboundPaymentService{B: backends.API, Key: key}
	client.V1TestHelpersTreasuryOutboundTransfers = &v1TestHelpersTreasuryOutboundTransferService{B: backends.API, Key: key}
	client.V1TestHelpersTreasuryReceivedCredits = &v1TestHelpersTreasuryReceivedCreditService{B: backends.API, Key: key}
	client.V1TestHelpersTreasuryReceivedDebits = &v1TestHelpersTreasuryReceivedDebitService{B: backends.API, Key: key}
	client.V1ThreeDSecureAuthentications = &v1ThreeDSecureAuthenticationService{B: backends.API, Key: key}
	client.V1Tokens = &v1TokenService{B: backends.API, Key: key}
	client.V1Topups = &v1TopupService{B: backends.API, Key: key}
	client.V1TransferReversals = &v1TransferReversalService{B: backends.API, Key: key}
	client.V1Transfers = &v1TransferService{B: backends.API, Key: key}
	client.V1TreasuryCreditReversals = &v1TreasuryCreditReversalService{B: backends.API, Key: key}
	client.V1TreasuryDebitReversals = &v1TreasuryDebitReversalService{B: backends.API, Key: key}
	client.V1TreasuryFinancialAccounts = &v1TreasuryFinancialAccountService{B: backends.API, Key: key}
	client.V1TreasuryInboundTransfers = &v1TreasuryInboundTransferService{B: backends.API, Key: key}
	client.V1TreasuryOutboundPayments = &v1TreasuryOutboundPaymentService{B: backends.API, Key: key}
	client.V1TreasuryOutboundTransfers = &v1TreasuryOutboundTransferService{B: backends.API, Key: key}
	client.V1TreasuryReceivedCredits = &v1TreasuryReceivedCreditService{B: backends.API, Key: key}
	client.V1TreasuryReceivedDebits = &v1TreasuryReceivedDebitService{B: backends.API, Key: key}
	client.V1TreasuryTransactionEntries = &v1TreasuryTransactionEntryService{B: backends.API, Key: key}
	client.V1TreasuryTransactions = &v1TreasuryTransactionService{B: backends.API, Key: key}
	client.V1WebhookEndpoints = &v1WebhookEndpointService{B: backends.API, Key: key}
	client.V2BillingBillSettings = &v2BillingBillSettingService{B: backends.API, Key: key}
	client.V2BillingBillSettingsVersions = &v2BillingBillSettingsVersionService{B: backends.API, Key: key}
	client.V2BillingCollectionSettings = &v2BillingCollectionSettingService{B: backends.API, Key: key}
	client.V2BillingCollectionSettingsVersions = &v2BillingCollectionSettingsVersionService{B: backends.API, Key: key}
	client.V2BillingContracts = &v2BillingContractService{B: backends.API, Key: key}
	client.V2BillingContractsTerms = &v2BillingContractsTermService{B: backends.API, Key: key}
	client.V2BillingContractsTermsQuantityChanges = &v2BillingContractsTermsQuantityChangeService{B: backends.API, Key: key}
	client.V2BillingCustomPricingUnits = &v2BillingCustomPricingUnitService{B: backends.API, Key: key}
	client.V2BillingGroups = &v2BillingGroupService{B: backends.API, Key: key}
	client.V2BillingGroupsInvoices = &v2BillingGroupsInvoiceService{B: backends.API, Key: key}
	client.V2BillingGroupsSpendModifierRules = &v2BillingGroupsSpendModifierRuleService{B: backends.API, Key: key}
	client.V2BillingIntents = &v2BillingIntentService{B: backends.API, Key: key}
	client.V2BillingIntentsActions = &v2BillingIntentsActionService{B: backends.API, Key: key}
	client.V2BillingLicensedItems = &v2BillingLicensedItemService{B: backends.API, Key: key}
	client.V2BillingLicenseFees = &v2BillingLicenseFeeService{B: backends.API, Key: key}
	client.V2BillingLicenseFeesVersions = &v2BillingLicenseFeesVersionService{B: backends.API, Key: key}
	client.V2BillingMeteredItems = &v2BillingMeteredItemService{B: backends.API, Key: key}
	client.V2BillingMeterEventAdjustments = &v2BillingMeterEventAdjustmentService{B: backends.API, Key: key}
	client.V2BillingMeterEvents = &v2BillingMeterEventService{B: backends.API, Key: key}
	client.V2BillingMeterEventSessions = &v2BillingMeterEventSessionService{B: backends.API, Key: key}
	client.V2BillingMeterEventStreams = &v2BillingMeterEventStreamService{BMeterEvents: backends.MeterEvents, Key: key}
	client.V2BillingOneTimeItems = &v2BillingOneTimeItemService{B: backends.API, Key: key}
	client.V2BillingPricingPlans = &v2BillingPricingPlanService{B: backends.API, Key: key}
	client.V2BillingPricingPlansComponents = &v2BillingPricingPlansComponentService{B: backends.API, Key: key}
	client.V2BillingPricingPlanSubscriptions = &v2BillingPricingPlanSubscriptionService{B: backends.API, Key: key}
	client.V2BillingPricingPlansVersions = &v2BillingPricingPlansVersionService{B: backends.API, Key: key}
	client.V2BillingProfiles = &v2BillingProfileService{B: backends.API, Key: key}
	client.V2BillingRateCards = &v2BillingRateCardService{B: backends.API, Key: key}
	client.V2BillingRateCardsCustomPricingUnitOverageRates = &v2BillingRateCardsCustomPricingUnitOverageRateService{B: backends.API, Key: key}
	client.V2BillingRateCardsRates = &v2BillingRateCardsRateService{B: backends.API, Key: key}
	client.V2BillingRateCardSubscriptions = &v2BillingRateCardSubscriptionService{B: backends.API, Key: key}
	client.V2BillingRateCardsVersions = &v2BillingRateCardsVersionService{B: backends.API, Key: key}
	client.V2BillingServiceActions = &v2BillingServiceActionService{B: backends.API, Key: key}
	client.V2CommerceProductCatalogImports = &v2CommerceProductCatalogImportService{B: backends.API, Key: key}
	client.V2CoreAccountEvaluations = &v2CoreAccountEvaluationService{B: backends.API, Key: key}
	client.V2CoreAccountLinks = &v2CoreAccountLinkService{B: backends.API, Key: key}
	client.V2CoreAccounts = &v2CoreAccountService{B: backends.API, Key: key}
	client.V2CoreAccountSessions = &v2CoreAccountSessionService{B: backends.API, Key: key}
	client.V2CoreAccountsMerges = &v2CoreAccountsMergeService{B: backends.API, Key: key}
	client.V2CoreAccountsPersons = &v2CoreAccountsPersonService{B: backends.API, Key: key}
	client.V2CoreAccountsPersonTokens = &v2CoreAccountsPersonTokenService{B: backends.API, Key: key}
	client.V2CoreAccountTokens = &v2CoreAccountTokenService{B: backends.API, Key: key}
	client.V2CoreApprovalRequests = &v2CoreApprovalRequestService{B: backends.API, Key: key}
	client.V2CoreBatchJobs = &v2CoreBatchJobService{B: backends.API, Key: key}
	client.V2CoreClaimableSandboxes = &v2CoreClaimableSandboxService{B: backends.API, Key: key}
	client.V2CoreConnectionSessions = &v2CoreConnectionSessionService{B: backends.API, Key: key}
	client.V2CoreEventDestinations = &v2CoreEventDestinationService{B: backends.API, Key: key}
	client.V2CoreEvents = &v2CoreEventService{B: backends.API, Key: key}
	client.V2CoreFeeBatches = &v2CoreFeeBatchService{B: backends.API, Key: key}
	client.V2CoreFeeEntries = &v2CoreFeeEntryService{B: backends.API, Key: key}
	client.V2CoreHealthAlerts = &v2CoreHealthAlertService{B: backends.API, Key: key}
	client.V2CoreHealthAlertsHistories = &v2CoreHealthAlertsHistoryService{B: backends.API, Key: key}
	client.V2CoreVaultGBBankAccounts = &v2CoreVaultGBBankAccountService{B: backends.API, Key: key}
	client.V2CoreVaultNetworkTokens = &v2CoreVaultNetworkTokenService{B: backends.API, Key: key}
	client.V2CoreVaultOutboundRoutes = &v2CoreVaultOutboundRouteService{B: backends.API, Key: key}
	client.V2CoreVaultUSBankAccounts = &v2CoreVaultUSBankAccountService{B: backends.API, Key: key}
	client.V2DataAnalyticsMetricQueries = &v2DataAnalyticsMetricQueryService{B: backends.API, Key: key}
	client.V2DataOperations = &v2DataOperationService{B: backends.API, Key: key}
	client.V2DataQueryRuns = &v2DataQueryRunService{B: backends.API, Key: key}
	client.V2DataReportingQueryRuns = &v2DataReportingQueryRunService{B: backends.API, Key: key}
	client.V2DataReportRuns = &v2DataReportRunService{B: backends.API, Key: key}
	client.V2DataReports = &v2DataReportService{B: backends.API, Key: key}
	client.V2DataSchemas = &v2DataSchemaService{B: backends.API, Key: key}
	client.V2ExtendExtensions = &v2ExtendExtensionService{B: backends.API, Key: key}
	client.V2ExtendExtensionsVersions = &v2ExtendExtensionsVersionService{B: backends.API, Key: key}
	client.V2ExtendObjectDefinitions = &v2ExtendObjectDefinitionService{B: backends.API, Key: key}
	client.V2ExtendObjectDefinitionsVersions = &v2ExtendObjectDefinitionsVersionService{B: backends.API, Key: key}
	client.V2ExtendWorkflowRuns = &v2ExtendWorkflowRunService{B: backends.API, Key: key}
	client.V2ExtendWorkflows = &v2ExtendWorkflowService{B: backends.API, Key: key}
	client.V2IamActivityLogs = &v2IamActivityLogService{B: backends.API, Key: key}
	client.V2IamAPIKeys = &v2IamAPIKeyService{B: backends.API, Key: key}
	client.V2MoneyManagementAdjustments = &v2MoneyManagementAdjustmentService{B: backends.API, Key: key}
	client.V2MoneyManagementCurrencyConversions = &v2MoneyManagementCurrencyConversionService{B: backends.API, Key: key}
	client.V2MoneyManagementDebitDisputes = &v2MoneyManagementDebitDisputeService{B: backends.API, Key: key}
	client.V2MoneyManagementDisputeAdjustments = &v2MoneyManagementDisputeAdjustmentService{B: backends.API, Key: key}
	client.V2MoneyManagementDisputes = &v2MoneyManagementDisputeService{B: backends.API, Key: key}
	client.V2MoneyManagementEarnedCredits = &v2MoneyManagementEarnedCreditService{B: backends.API, Key: key}
	client.V2MoneyManagementFinancialAccounts = &v2MoneyManagementFinancialAccountService{B: backends.API, Key: key}
	client.V2MoneyManagementFinancialAccountsStatements = &v2MoneyManagementFinancialAccountsStatementService{B: backends.API, Key: key}
	client.V2MoneyManagementFinancialAccountsWalletExports = &v2MoneyManagementFinancialAccountsWalletExportService{B: backends.API, Key: key}
	client.V2MoneyManagementFinancialAddresses = &v2MoneyManagementFinancialAddressService{B: backends.API, Key: key}
	client.V2MoneyManagementFundingIntents = &v2MoneyManagementFundingIntentService{B: backends.API, Key: key}
	client.V2MoneyManagementFundingSessions = &v2MoneyManagementFundingSessionService{B: backends.API, Key: key}
	client.V2MoneyManagementInboundFundings = &v2MoneyManagementInboundFundingService{B: backends.API, Key: key}
	client.V2MoneyManagementInboundTransferMandates = &v2MoneyManagementInboundTransferMandateService{B: backends.API, Key: key}
	client.V2MoneyManagementInboundTransfers = &v2MoneyManagementInboundTransferService{B: backends.API, Key: key}
	client.V2MoneyManagementOutboundPaymentQuotes = &v2MoneyManagementOutboundPaymentQuoteService{B: backends.API, Key: key}
	client.V2MoneyManagementOutboundPayments = &v2MoneyManagementOutboundPaymentService{B: backends.API, Key: key}
	client.V2MoneyManagementOutboundSetupIntents = &v2MoneyManagementOutboundSetupIntentService{B: backends.API, Key: key}
	client.V2MoneyManagementOutboundTransfers = &v2MoneyManagementOutboundTransferService{B: backends.API, Key: key}
	client.V2MoneyManagementPayoutIntents = &v2MoneyManagementPayoutIntentService{B: backends.API, Key: key}
	client.V2MoneyManagementPayoutMethods = &v2MoneyManagementPayoutMethodService{B: backends.API, Key: key}
	client.V2MoneyManagementPayoutMethodsBankAccountSpecs = &v2MoneyManagementPayoutMethodsBankAccountSpecService{B: backends.API, Key: key}
	client.V2MoneyManagementReceivedCredits = &v2MoneyManagementReceivedCreditService{B: backends.API, Key: key}
	client.V2MoneyManagementReceivedDebitMandates = &v2MoneyManagementReceivedDebitMandateService{B: backends.API, Key: key}
	client.V2MoneyManagementReceivedDebits = &v2MoneyManagementReceivedDebitService{B: backends.API, Key: key}
	client.V2MoneyManagementRecipientVerifications = &v2MoneyManagementRecipientVerificationService{B: backends.API, Key: key}
	client.V2MoneyManagementRewardProgramEnrollments = &v2MoneyManagementRewardProgramEnrollmentService{B: backends.API, Key: key}
	client.V2MoneyManagementRewardPrograms = &v2MoneyManagementRewardProgramService{B: backends.API, Key: key}
	client.V2MoneyManagementRewardProgramsRules = &v2MoneyManagementRewardProgramsRuleService{B: backends.API, Key: key}
	client.V2MoneyManagementSpendingMandates = &v2MoneyManagementSpendingMandateService{B: backends.API, Key: key}
	client.V2MoneyManagementTestHelpers = &v2MoneyManagementTestHelperService{B: backends.API, Key: key}
	client.V2MoneyManagementTestHelpersFinancialAddresses = &v2MoneyManagementTestHelpersFinancialAddressService{B: backends.API, Key: key}
	client.V2MoneyManagementTransactionEntries = &v2MoneyManagementTransactionEntryService{B: backends.API, Key: key}
	client.V2MoneyManagementTransactions = &v2MoneyManagementTransactionService{B: backends.API, Key: key}
	client.V2NetworkBusinessProfiles = &v2NetworkBusinessProfileService{B: backends.API, Key: key}
	client.V2OrchestratedCommerceAgreements = &v2OrchestratedCommerceAgreementService{B: backends.API, Key: key}
	client.V2PaymentsOffSessionPayments = &v2PaymentsOffSessionPaymentService{B: backends.API, Key: key}
	client.V2PaymentsSettlementAllocationIntents = &v2PaymentsSettlementAllocationIntentService{B: backends.API, Key: key}
	client.V2PaymentsSettlementAllocationIntentsSplits = &v2PaymentsSettlementAllocationIntentsSplitService{B: backends.API, Key: key}
	client.V2ProvisioningCatalogProviders = &v2ProvisioningCatalogProviderService{B: backends.API, Key: key}
	client.V2ProvisioningCatalogServices = &v2ProvisioningCatalogServiceService{B: backends.API, Key: key}
	client.V2ProvisioningEligibilities = &v2ProvisioningEligibilityService{B: backends.API, Key: key}
	client.V2ProvisioningPaymentMethodRequests = &v2ProvisioningPaymentMethodRequestService{B: backends.API, Key: key}
	client.V2ProvisioningPaymentProfiles = &v2ProvisioningPaymentProfileService{B: backends.API, Key: key}
	client.V2ProvisioningProjects = &v2ProvisioningProjectService{B: backends.API, Key: key}
	client.V2ProvisioningProviderConnectionRequests = &v2ProvisioningProviderConnectionRequestService{B: backends.API, Key: key}
	client.V2ProvisioningProviderConnections = &v2ProvisioningProviderConnectionService{B: backends.API, Key: key}
	client.V2ProvisioningResources = &v2ProvisioningResourceService{B: backends.API, Key: key}
	client.V2ReportingReportRuns = &v2ReportingReportRunService{B: backends.API, Key: key}
	client.V2ReportingReports = &v2ReportingReportService{B: backends.API, Key: key}
	client.V2RiskEvaluationOutcomes = &v2RiskEvaluationOutcomeService{B: backends.API, Key: key}
	client.V2RiskForms = &v2RiskFormService{B: backends.API, Key: key}
	client.V2SignalsAccountActivities = &v2SignalsAccountActivityService{B: backends.API, Key: key}
	client.V2SignalsAccountEvaluations = &v2SignalsAccountEvaluationService{B: backends.API, Key: key}
	client.V2SignalsAccountSignals = &v2SignalsAccountSignalService{B: backends.API, Key: key}
	client.V2SignalsPaymentRetryEvaluations = &v2SignalsPaymentRetryEvaluationService{B: backends.API, Key: key}
	client.V2SignalsPaymentRetrySignals = &v2SignalsPaymentRetrySignalService{B: backends.API, Key: key}
	client.V2TaxIntegrationConfigurations = &v2TaxIntegrationConfigurationService{B: backends.API, Key: key}
	client.V2TaxManualRules = &v2TaxManualRuleService{B: backends.API, Key: key}
	client.V2TaxOperations = &v2TaxOperationService{B: backends.API, Key: key}
	client.V2TestHelpersMoneyManagementInboundTransfers = &v2TestHelpersMoneyManagementInboundTransferService{B: backends.API, Key: key}
	client.V2TestHelpersMoneyManagements = &v2TestHelpersMoneyManagementService{B: backends.API, Key: key}
	// stripeClientInit: The end of the section generated from our OpenAPI spec
}

type clientConfig struct {
	backends *Backends
	usage    []string
	key      string
}

// ClientOption allows for functional options to be passed to the NewClient constructor.
type ClientOption func(*clientConfig)

// WithBackends allows for setting a custom [*Backends] struct when creating a new client.
// This is useful for testing or when you want to use a different backend constructed
// from [NewBackendsWithConfig].
func WithBackends(backends *Backends) ClientOption {
	return func(c *clientConfig) {
		c.backends = backends
	}
}

// Format implements [fmt.Formatter] so that printing a Client with fmt or
// slog's TextHandler doesn't write out its API key. It has a value receiver so
// that it also covers Client values, not just pointers.
func (c Client) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.Client{...}")
}

// ConstructEvent constructs a [snapshot event] from an incoming webhook after
// verifying its authenticity. To work with a webhook that has already been
// verified (i.e. one from a cloud provider, an asynchronous queue, or during
// testing), see [Client.ConstructEventWithoutVerification]. Returns an error
// if the body or Stripe-Signature header provided are unreadable, if the
// signature doesn't match, or if the timestamp for the signature is older than
// WebhookDefaultTolerance.
//
// This will return an error if the event API version does not match the
// APIVersion constant.
//
// [snapshot event]: https://docs.stripe.com/event-destinations#snapshot-payload
func (c *Client) ConstructEvent(payload []byte, header string, secret string, opts ...WebhookOption) (Event, error) {
	return ConstructEvent(payload, header, secret, opts...)
}

// ConstructEventWithoutVerification constructs a [snapshot event] from an
// incoming webhook without first verifying its authenticity. Should be used
// after calling [ValidatePayload] or with input from a trusted source (such as
// [AWS EventBridge], or [Azure Event Grid] payload). Or, to verify & construct
// in a single call, use [ConstructEvent] instead.
//
// [snapshot event]: https://docs.stripe.com/event-destinations#snapshot-payload
// [AWS EventBridge]: https://docs.stripe.com/event-destinations/eventbridge
// [Azure Event Grid]: https://docs.stripe.com/event-destinations/eventgrid
func (c *Client) ConstructEventWithoutVerification(payload []byte, opts ...WebhookOption) (Event, error) {
	return ConstructEventWithoutVerification(payload, opts...)
}

// ParseEventNotification constructs a [thin event notification] from an
// incoming webhook after verifying its authenticity. To work with a webhook
// that has already been verified (i.e. one from a cloud provider, an
// asynchronous queue, or during testing), see
// [Client.ParseEventNotificationWithoutVerification].
//
// It returns a union of all possible event notification types that implement EventNotificationContainer.
//
// [thin event notification]: https://docs.stripe.com/event-destinations#thin-payload
func (c *Client) ParseEventNotification(payload []byte, header string, secret string, opts ...WebhookOption) (EventNotificationContainer, error) {
	// Verify and parse a private copy, so both steps see the same bytes even if
	// the caller's slice changes during the call.
	payload = bytes.Clone(payload)
	if err := ValidatePayload(payload, header, secret, opts...); err != nil {
		return nil, err
	}

	return EventNotificationFromJSON(payload, *c)
}

// ParseEventNotificationWithoutVerification constructs a [thin event
// notification] from an incoming webhook without first verifying its
// authenticity. Should be used after calling [ValidatePayload] or with input
// from a trusted source (such as [AWS EventBridge], or [Azure Event Grid]
// payload). Or, to verify & parse in a single call, use
// [Client.ParseEventNotification] instead.
//
// [thin event notification]: https://docs.stripe.com/event-destinations#thin-payload
// [AWS EventBridge]: https://docs.stripe.com/event-destinations/eventbridge
// [Azure Event Grid]: https://docs.stripe.com/event-destinations/eventgrid
func (c *Client) ParseEventNotificationWithoutVerification(payload []byte) (EventNotificationContainer, error) {
	innerBytes, err := maybeExtractFromCloudProviderEnvelope(payload)
	if err != nil {
		return nil, err
	}

	return EventNotificationFromJSON(innerBytes, *c)
}
