<!--
THIS IS A GENERATED FILE. Any changes you make to it directly will be blown away.
Instead, edit a corresponding `.change.md` file and run `hark build`.
-->

# Changelog

## <a id="87-3-0"></a>87.3.0 - 2026-12-17
This release changes the pinned API version to `2026-12-16.endive`.

* Keep API keys out of the printed output of clients and event notifications <!-- .hark/changes/2026-11-16_zacchua_redact-client-format.change.md -->
  - Printing a `Client` or a v2 event notification with `fmt` (any verb, including `%v`, `%+v`, `%#v`, and `%s`), `log`, or `slog`'s `TextHandler` no longer writes the client's API key.
  - `Client` now implements `fmt.Formatter` and prints as `stripe.Client{...}`.
  - Every v2 event notification type now implements `fmt.Formatter` and prints its fields as before, except that its internal client is omitted.
  - A struct that embeds `stripe.Client`, `*stripe.Client`, or an event notification type inherits that type's `Format` method, so printing the struct uses it too.
* Reject request paths with a "." or ".." segment, such as an ID of ".", before sending the request <!-- .hark/changes/2026-11-20_zacchua_reject-dot-segments.change.md -->
* `ConstructEvent`, `Client.ConstructEvent`, `Client.ParseEventNotification`, and the `webhook` package's `ConstructEvent*` functions now verify and parse a private copy of the payload <!-- .hark/changes/2026-11-24_jar_webhook-payload-snapshot.change.md -->
* Keep request headers on every page of a V2 list <!-- .hark/changes/2026-11-25_jar_preserve-v2-list-page-headers.change.md -->
* `FetchEvent` and `FetchRelatedObject` on an event notification without a `Context` no longer send the client's default `StripeContext` <!-- .hark/changes/2026-11-30_jar_event-fetch-null-context.change.md -->

  `EventNotificationHandler` callbacks now receive a client scoped to the event's context even when the handler's client was not built with `NewBackendsWithConfig`, such as one with mocked backends, instead of returning an error.
* Keep webhook signing secrets out of formatted event notification handlers <!-- .hark/changes/2026-12-03_jar_redact-event-notification-handler.change.md -->

  Formatting an `EventNotificationHandler` with `fmt`, `log`, or `slog`’s text handler now displays `stripe.EventNotificationHandler{...}`. A struct that embeds the handler inherits its formatter.
* Add HTTPStatus, Error, RequestStartMS, RetryCount, and RequestMetricID to telemetry calls <!-- .hark/changes/2026-12-07_markisaackogan_update-telemtry-sending.change.md -->
  - The client telemetry header (`X-Stripe-Client-Telemetry`, on by default) now reports more about each request: the HTTP status, an error category (`timeout`, `connection_error`, `invalid_response` or `api_error`), the request start time, the retry count and a unique metric ID.
  - Metrics are now also recorded for requests that fail or get no response, and for responses with no `Request-Id` header. Previously these were skipped.
  - Telemetry is still sent on the next request, and still only when `EnableTelemetry` is true. Set `EnableTelemetry: false` on a `BackendConfig`, or set the global `stripe.EnableTelemetry = false`, to turn it off. There are no changes to the public API.
* [#2515](https://github.com/stripe/stripe-go/pull/2515) Update generated code <!-- .hark/changes/2026-12-17_stripe-openapi_8bbc8193.change.md -->
  * Add support for new resources `TerminalDeployPlan`, `TerminalDeviceAssetVersion`, `TerminalDeviceAsset`, `TerminalDeviceDeployGroup`, `V2SignalsAccountActivity`, `V2SignalsAccountEvaluation`, and `V2SignalsAccountSignal`
  * Add support for `Activate`, `Advance`, `Get`, `List`, `New`, and `Pause` methods on resource `TerminalDeployPlan`
  * Add support for `Archive`, `Get`, `List`, `New`, `Unarchive`, and `Update` methods on resource `TerminalDeviceAssetVersion`
  * Add support for `Archive`, `Get`, `List`, `New`, and `Unarchive` methods on resource `TerminalDeviceAsset`
  * Add support for `Del`, `Get`, `List`, `New`, and `Update` methods on resource `TerminalDeviceDeployGroup`
  * Add support for `Get` and `List` methods on resource `V2SignalsAccountSignal`
  * Add support for `Get` and `New` methods on resource `V2SignalsAccountEvaluation`
  * Add support for `Del`, `Get`, and `New` methods on resource `V2SignalsAccountActivity`
  * Add support for `Reject` and `Unreject` methods on resource `V2CoreAccount`
  * Add support for new values `gb_bank_transfer`, `mx_bank_transfer`, and `us_bank_transfer` on enum `FundingInstructionsBankTransfer.Type`
  * Add support for `CollectionThreshold` on `ReservePlan`
  * Add support for `VippsPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `ProofOfRegistration` on `AccountDocumentsParams`
  * Add support for `SettlementCurrencies` on `BalanceSettingsPaymentsParams` and `BalanceSettingsPayments`
  * Add support for `DefaultSettlementCurrency` on `BalanceSettingsPayments`
  * Add support for `BrowserBinding` on `BillingPortalConfigurationFeaturesParams` and `BillingPortalConfigurationFeatures`
  * Add support for `Wero` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentAttemptRecordPaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `PaymentRecordPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for new values `ar` and `he` on enum `CheckoutSession.Locale`
  * Add support for `Token` on `ConfirmationTokenPaymentMethodDataUsBankAccountParams`, `PaymentIntentConfirmPaymentMethodDataUsBankAccountParams`, `PaymentIntentPaymentMethodDataUsBankAccountParams`, `PaymentMethodUsBankAccountParams`, `SetupIntentConfirmPaymentMethodDataUsBankAccountParams`, `SetupIntentPaymentMethodDataUsBankAccountParams`, and `TreasuryOutboundPaymentDestinationPaymentMethodDataUsBankAccountParams`
  * Add support for new value `wero` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Add support for `AppealMethod` on `DisputeEvidenceDetails`
  * Add support for `DisputeID` on `DisputePaymentMethodDetailsKlarna`
  * Add support for new values `terminal.device_asset_version.app_review_approved`, `terminal.device_asset_version.app_review_rejected`, `terminal.reader.deployment_deferred`, `terminal.reader.deployment_failed`, and `terminal.reader.deployment_succeeded` on enum `Event.Type`
  * Add support for new value `australia_post` on enum `IssuingCardShipping.Carrier`
  * Add support for `FundingSourceGroup` on `PaymentAttemptRecordPaymentMethodDetailsCardWalletLink` and `PaymentRecordPaymentMethodDetailsCardWalletLink`
  * Add support for `FundingSources` on `PaymentAttemptRecordPaymentMethodDetailsLink` and `PaymentRecordPaymentMethodDetailsLink`
  * Add support for `IsFreeTrial` on `PaymentIntentConfirmRadarOptionsParams` and `PaymentIntentRadarOptionsParams`
  * Add support for new value `wero` on enums `PaymentIntent.ExcludedPaymentMethodTypes` and `SetupIntent.ExcludedPaymentMethodTypes`
  * Add support for new value `wero` on enum `PaymentLink.PaymentMethodTypes`
  * Add support for `RequestedSignals` on `RadarPaymentEvaluationParams`
  * Add support for `AdditionalDetails` on `RadarPaymentEvaluation`
  * Add support for `Bot` and `CardTesting` on `RadarPaymentEvaluationSignals`
  * Add support for `RadarOptions` on `SetupIntentConfirmParams` and `SetupIntentParams`
  * Add support for `CollectionDetails` on `Subscription`
  * Add support for `DeviceDeployGroups` on `TerminalLocationParams` and `TerminalLocation`
  * Add support for `DeviceDeployGroup` on `TerminalLocationListParams`, `TerminalReaderListParams`, and `TerminalReader`
  * Add support for `DeviceDeployGroupDetails` on `TerminalLocation`
  * Add support for `DeploymentDetails` on `TerminalReaderListParams` and `TerminalReader`
  * Add support for `LastReportedAt` and `Software` on `TerminalReader`
  * Add support for `Rejection` on `V2CoreAccount`
  * Add support for `WeroPayments` on `V2CoreAccountConfigurationMerchantCapabilitiesParams` and `V2CoreAccountConfigurationMerchantCapabilities`
  * Add support for `SEPAInstant` on `V2CoreAccountConfigurationRecipientCapabilitiesBankAccountsParams` and `V2CoreAccountConfigurationRecipientCapabilitiesBankAccounts`
  * Add support for `ApplicationController` on `V2CoreAccountDefaultsResponsibilities`
  * Add support for new values `bank_accounts.sepa_instant` and `wero_payments` on enums `V2CoreAccountFutureRequirementsEntryImpactRestrictsCapability.Capability` and `V2CoreAccountRequirementsEntryImpactRestrictsCapability.Capability`
  * Add support for new value `rs_jmbg` on enums `V2CoreAccountIdentityIndividualIdNumber.Type` and `V2CoreAccountPersonIdNumber.Type`
  * Add support for `Metadata` on `V2MoneyManagementInboundTransferParams` and `V2MoneyManagementInboundTransfer`
  * Add support for new value `sepa_instant` on enums `V2MoneyManagementOutboundPaymentToPayoutMethodOptionsBankAccount.PreferredNetworks` and `V2MoneyManagementPayoutIntentToPayoutMethodOptionsBankAccount.PreferredNetworks`
  * Add support for new value `sepa_instant` on enum `V2MoneyManagementPayoutIntentEstimatedFeeNetworkFeeDetails.Network`
  * Add support for `FailureMessage` on `V2MoneyManagementPayoutIntentNextActionHandleFailure`
  * Add support for new value `transaction_limit_exceeded` on enum `V2MoneyManagementPayoutIntentNextActionHandleFailure.FailureReason`
  * Add support for `Card` on `V2MoneyManagementOutboundSetupIntentPayoutMethodDataParams`
  * Add support for `Status` on `V2CoreEventDestinationParams`
  * Add support for new values `momo_payments` and `wero_payments` on enum `EventsV2CoreAccountIncludingConfigurationMerchantCapabilityStatusUpdatedEvent.UpdatedCapability`
  * Add support for new value `bank_accounts.sepa_instant` on enum `EventsV2CoreAccountIncludingConfigurationRecipientCapabilityStatusUpdatedEvent.UpdatedCapability`
  * Add support for snapshot events `EventTypeTerminalDeviceAssetVersionAppReviewApproved` and `EventTypeTerminalDeviceAssetVersionAppReviewRejected` with resource `TerminalDeviceAssetVersion`
  * Add support for snapshot events `EventTypeTerminalReaderDeploymentDeferred`, `EventTypeTerminalReaderDeploymentFailed`, and `EventTypeTerminalReaderDeploymentSucceeded` with resource `TerminalReader`
  * Add support for event notifications `V1AccountBusinessTypeChangedEvent`, `V1AccountDetailsSubmittedEvent`, `V1AccountRequirementsChangedEvent`, and `V1AccountTosAcceptanceChangedEvent` with related object `Account`
  * Add support for event notifications `V1AccountExternalAccountDefaultForCurrencyChangedEvent`, `V1AccountExternalAccountErroredEvent`, `V1AccountExternalAccountPayoutMethodAddedEvent`, `V1AccountExternalAccountPayoutMethodRemovedEvent`, `V1AccountExternalAccountTokenizedAccountNumberDeactivatedEvent`, `V1AccountExternalAccountVerificationFailedEvent`, `V1CustomerSourceErroredEvent`, `V1CustomerSourceExpirationChangedEvent`, `V1CustomerSourceTokenizedAccountNumberDeactivatedEvent`, `V1CustomerSourceValidatedEvent`, `V1CustomerSourceVerificationFailedEvent`, `V1CustomerSourceVerifiedEvent`, `V1PaymentAttemptRecordEntryAnomalousGuaranteedEvent`, `V1PaymentAttemptRecordEntryAuthenticatedEvent`, `V1PaymentAttemptRecordEntryAuthorizedEvent`, `V1PaymentAttemptRecordEntryCanceledEvent`, `V1PaymentAttemptRecordEntryCaptureInitiatedEvent`, `V1PaymentAttemptRecordEntryCaptureSettledEvent`, `V1PaymentAttemptRecordEntryFailedEvent`, `V1PaymentAttemptRecordEntryGuaranteedEvent`, `V1PaymentAttemptRecordEntryInitiatedEvent`, `V1PaymentAttemptRecordEntryRefundFailedEvent`, `V1PaymentAttemptRecordEntryRefundInitiatedEvent`, `V1PaymentAttemptRecordEntryRefundedEvent`, `V1ReserveHoldReleaseScheduleChangedEvent`, `V1ReservePlanPercentChangedEvent`, `V1SourceMandateNotificationPendingEvent`, `V1SourceMandateNotificationSubmittedEvent`, `V1SourceTransactionFailedEvent`, `V1SourceTransactionPendingEvent`, and `V1SourceTransactionSucceededEvent`
  * Add support for event notifications `V1BillingCreditGrantExpiresAtChangedEvent` and `V1BillingCreditGrantVoidedEvent` with related object `BillingCreditGrant`
  * Add support for event notifications `V1BillingPortalConfigurationDeactivatedEvent`, `V1BillingPortalConfigurationFeaturesChangedEvent`, and `V1BillingPortalConfigurationReactivatedEvent` with related object `BillingPortalConfiguration`
  * Add support for event notifications `V1CapabilityActiveEvent`, `V1CapabilityInactiveEvent`, `V1CapabilityRequirementsChangedEvent`, and `V1CapabilityUnrequestedEvent` with related object `Capability`
  * Add support for event notifications `V1ChargeBalanceTransactionCreatedEvent`, `V1ChargeDisputedEvent`, `V1ChargeFraudDetailsUpdatedEvent`, `V1ChargeReauthorizationFailedEvent`, and `V1ChargeReauthorizationSucceededEvent` with related object `Charge`
  * Add support for event notifications `V1ChargeDisputeAppealNeedsResponseEvent`, `V1ChargeDisputeAppealUnderReviewEvent`, `V1ChargeDisputeEnhancedEligibilityChangedEvent`, `V1ChargeDisputeEvidenceDueByChangedEvent`, `V1ChargeDisputeLostEvent`, `V1ChargeDisputeNeedsResponseEvent`, `V1ChargeDisputePreventedEvent`, `V1ChargeDisputeSmartDisputesAvailableEvent`, `V1ChargeDisputeSmartDisputesRequiresEvidenceEvent`, `V1ChargeDisputeSmartDisputesUnavailableEvent`, `V1ChargeDisputeUnderReviewEvent`, `V1ChargeDisputeWarningClosedEvent`, `V1ChargeDisputeWarningNeedsResponseEvent`, `V1ChargeDisputeWarningUnderReviewEvent`, and `V1ChargeDisputeWonEvent` with related object `Dispute`
  * Add support for event notification `V1CheckoutSessionCreatedEvent` with related object `CheckoutSession`
  * Add support for event notifications `V1CustomerAddressChangedEvent`, `V1CustomerDefaultSourceChangedEvent`, `V1CustomerDelinquentEvent`, `V1CustomerInvoiceSettingsChangedEvent`, `V1CustomerNoLongerDelinquentEvent`, `V1CustomerNoLongerTaxExemptEvent`, `V1CustomerTaxExemptEvent`, and `V1CustomerTaxExemptReverseEvent` with related object `Customer`
  * Add support for event notification `V1CustomerSubscriptionTrialEndChangedEvent` with related object `Subscription`
  * Add support for event notifications `V1CustomerTaxIdUnavailableEvent`, `V1CustomerTaxIdUnverifiedEvent`, and `V1CustomerTaxIdVerifiedEvent` with related object `TaxID`
  * Add support for event notifications `V1IssuingAuthorizationClosedEvent`, `V1IssuingAuthorizationExpiredEvent`, and `V1IssuingAuthorizationReversedEvent` with related object `IssuingAuthorization`
  * Add support for event notifications `V1IssuingCardActivatedEvent`, `V1IssuingCardCanceledEvent`, `V1IssuingCardCardDeliveredEvent`, `V1IssuingCardCardDeliveryFailedEvent`, `V1IssuingCardCardReturnedEvent`, `V1IssuingCardCardShippedEvent`, `V1IssuingCardDeactivatedEvent`, `V1IssuingCardOfflinePinActiveEvent`, `V1IssuingCardOfflinePinBlockedEvent`, `V1IssuingCardOfflinePinUpdatingEvent`, `V1IssuingCardOnlinePinActiveEvent`, `V1IssuingCardOnlinePinBlockedEvent`, and `V1IssuingCardReplacedEvent` with related object `IssuingCard`
  * Add support for event notifications `V1IssuingCardholderActivatedEvent`, `V1IssuingCardholderBillingAddressChangedEvent`, `V1IssuingCardholderBlockedEvent`, `V1IssuingCardholderDeactivatedEvent`, `V1IssuingCardholderRequirementsChangedEvent`, and `V1IssuingCardholderSpendingControlsChangedEvent` with related object `IssuingCardholder`
  * Add support for event notifications `V1IssuingDisputeExpiredEvent`, `V1IssuingDisputeLostEvent`, and `V1IssuingDisputeWonEvent` with related object `IssuingDispute`
  * Add support for event notification `V1IssuingPersonalizationDesignCreatedEvent` with related object `IssuingPersonalizationDesign`
  * Add support for event notifications `V1IssuingTokenActivatedEvent`, `V1IssuingTokenDeletedEvent`, `V1IssuingTokenMigratedEvent`, and `V1IssuingTokenSuspendedEvent` with related object `IssuingToken`
  * Add support for event notification `V1IssuingTransactionDisputeLinkedEvent` with related object `IssuingTransaction`
  * Add support for event notifications `V1MandateActiveEvent`, `V1MandateInactiveEvent`, and `V1MandatePendingEvent` with related object `Mandate`
  * Add support for event notifications `V1PaymentIntentRequiresCaptureEvent` and `V1PaymentIntentRequiresReauthorizationEvent` with related object `PaymentIntent`
  * Add support for event notifications `V1PaymentLinkActivatedEvent` and `V1PaymentLinkDeactivatedEvent` with related object `PaymentLink`
  * Add support for event notifications `V1PaymentMethodAllowRedisplayChangedEvent` and `V1PaymentMethodCreatedEvent` with related object `PaymentMethod`
  * Add support for event notification `V1PayoutInTransitEvent` with related object `Payout`
  * Add support for event notifications `V1PersonAddressChangedEvent`, `V1PersonIdNumberChangedEvent`, `V1PersonRelationshipChangedEvent`, and `V1PersonRequirementsChangedEvent` with related object `Person`
  * Add support for event notification `V1RadarEarlyFraudWarningActionableChangedEvent` with related object `RadarEarlyFraudWarning`
  * Add support for event notifications `V1RefundCanceledEvent`, `V1RefundPendingEvent`, `V1RefundRequiresActionEvent`, and `V1RefundSucceededEvent` with related object `Refund`
  * Add support for event notification `V1ReportingReportTypeDataAvailableEvent` with related object `ReportingReportType`
  * Add support for event notification `V1ReviewApprovedEvent` with related object `Review`
  * Add support for event notifications `V1SetupIntentProcessingEvent`, `V1SetupIntentRequiresConfirmationEvent`, and `V1SetupIntentRequiresPaymentMethodEvent` with related object `SetupIntent`
  * Add support for event notifications `V1SourceConsumedEvent`, `V1SourceMandateRevokedEvent`, and `V1SourcePendingEvent` with related object `Source`
  * Add support for event notification `V1SubscriptionSchedulePhaseStartedEvent` with related object `SubscriptionSchedule`
  * Add support for event notifications `V1TaxSettingsActiveEvent` and `V1TaxSettingsPendingEvent` with related object `TaxSettings`
  * Add support for event notifications `V1TaxRateActivatedEvent` and `V1TaxRateDeactivatedEvent` with related object `TaxRate`
  * Add support for event notifications `V1TreasuryReceivedDebitFailedEvent` and `V1TreasuryReceivedDebitSucceededEvent` with related object `TreasuryReceivedDebit`
  * Add support for event notifications `V2CoreAccountConnectedEvent` and `V2CoreAccountDisconnectedEvent` with related object `V2CoreAccount`
  * Add support for event notification `V2SignalsAccountEvaluationCompleteEvent` with related object `V2SignalsAccountEvaluation`
  * Add support for event notifications `V2SignalsAccountSignalFraudulentMerchantReadyEvent` and `V2SignalsAccountSignalFraudulentWebsiteReadyEvent` with related object `V2SignalsAccountSignal`
  * Add support for error code `billing_cycle_anchor_invalid_timestamp` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, `StripeError`, and `TerminalReaderActionApiError`

## <a id="87-2-0"></a>87.2.0 - 2026-11-18
This release changes the pinned API version to `2026-11-18.endive`.

* Improve webhook signature verification error messages <!-- .hark/changes/2026-10-12_orrc_webhook-signature-diagnostics.change.md -->
  - When diagnostic metadata is present in the `Stripe-Signature` header, error messages help identify an incorrect signing secret or altered request body.
* Upgrade decimal dependency to v1.5.0 <!-- .hark/changes/2026-11-03_jar_upgrade-decimal.change.md -->
  - Decimal values with excessively large positive or negative exponents now return decoding errors.
* Honor each client's `EnableTelemetry` setting <!-- .hark/changes/2026-11-05_unknown_fix-telemetry-header-isolation.change.md -->
  - Separate the `X-Stripe-Client-User-Agent` cache so that clients with different telemetry settings coexist in the same process.
* Send an `Idempotency-Key` on write requests made without params <!-- .hark/changes/2026-11-17_zacchua_idempotency-key-nil-params.change.md -->
  - `RawRequest` and the deprecated resource packages (e.g. `account.New(nil)`) now generate an `Idempotency-Key` for `POST`, `PUT`, `PATCH`, and `DELETE` requests when params is `nil`, and reuse it on retries. Previously these requests were sent and retried without a key.
* [#2496](https://github.com/stripe/stripe-go/pull/2496) Update generated code <!-- .hark/changes/2026-11-19_stripe-openapi_ef9c1239.change.md -->
  * Add support for new resource `V2CoreClaimableSandbox`
  * Add support for `Get`, `New`, and `RenewOnboardingLink` methods on resource `V2CoreClaimableSandbox`
  * Add support for `FundingSources` on `ChargePaymentMethodDetailsCardWalletLink` and `ChargePaymentMethodDetailsLink`
  * Add support for new value `tron` on enums `ChargePaymentMethodDetailsCrypto.Network`, `PaymentAttemptRecordPaymentMethodDetailsCrypto.Network`, and `PaymentRecordPaymentMethodDetailsCrypto.Network`
  * Add support for `Fingerprint` on `ChargePaymentMethodDetailsPaypay`, `PaymentAttemptRecordPaymentMethodDetailsPaypay`, and `PaymentRecordPaymentMethodDetailsPaypay`
  * Add support for `AddressCollectionPrecision` on `CheckoutSessionAutomaticTaxParams` and `CheckoutSessionAutomaticTax`
  * Add support for `CarRentalData` and `LodgingData` on `PaymentIntentCapturePaymentDetailsParams`, `PaymentIntentConfirmPaymentDetailsParams`, `PaymentIntentPaymentDetailsParams`, and `PaymentIntentPaymentDetails`
  * Change type of `PaymentLinkPaymentIntentDataParams.CaptureMethod` from `enum('automatic'|'automatic_async'|'manual')` to `emptyable(enum('automatic'|'automatic_async'|'manual'))`
  * Add support for `CaptureMethod` on `PaymentLinkPaymentIntentDataParams`
  * Add support for `LossMessage` on `ProductMarketingFeatureParams`, `ProductMarketingFeature`, and `ProductMarketingFeaturesParams`
  * Add support for `Application` on `Refund`
  * Add support for `Bizum` and `Upi` on `RefundDestinationDetails`
  * Add support for `TaxInvoiceMonth` on `ReportingReportRunParametersParams` and `ReportingReportRunParameters`
  * Add support for `Igic` on `TaxRegistrationCountryOptionsEsParams` and `TaxRegistrationCountryOptionsEs`
  * Add support for new value `igic` on enum `TaxRegistrationCountryOptionsEs.Type`
  * Add support for new values `stripe_s700_devkit`, `stripe_s710_devkit`, `stripe_t600_devkit`, `verifone_ux700_devkit`, and `verifone_v660p_devkit` on enum `TerminalReader.DeviceType`
  * Add support for `NetworkDetails` on `TestHelpersTreasuryInboundTransferFailFailureDetailsParams`, `TreasuryInboundTransferFailureDetails`, `TreasuryOutboundPaymentReturnedDetails`, and `TreasuryOutboundTransferReturnedDetails`
  * Add support for `FailureDetails` on `TestHelpersTreasuryInboundTransferReturnInboundTransferParams`
  * Add support for `AccountDashboard` on `V2CoreAccountLinkUseCaseParams` and `V2CoreAccountLinkUseCase`
  * Add support for new value `account_dashboard` on enum `V2CoreAccountLinkUseCase.Type`
  * Add support for `PaypayPayments` on `V2CoreAccountConfigurationMerchantCapabilitiesParams`, `V2CoreAccountConfigurationMerchantCapabilities`, `V2CoreAccountConfigurationMerchantParams`, and `V2CoreAccountConfigurationMerchant`
  * Add support for `BilliePayments`, `MbWayPayments`, `NzBankAccountBECSDebitPayments`, and `PixPayments` on `V2CoreAccountConfigurationMerchantCapabilitiesParams` and `V2CoreAccountConfigurationMerchantCapabilities`
  * Add support for `AdditionalMaterial` on `V2CoreAccountConfigurationMerchantKonbiniPaymentsParams` and `V2CoreAccountConfigurationMerchantKonbiniPayments`
  * Add support for new values `billie_payments`, `mb_way_payments`, `nz_bank_account_becs_debit_payments`, `paypay_payments`, and `pix_payments` on enums `V2CoreAccountFutureRequirementsEntryImpactRestrictsCapability.Capability` and `V2CoreAccountRequirementsEntryImpactRestrictsCapability.Capability`
  * Add support for new values `billie_payments`, `mb_way_payments`, `nz_bank_account_becs_debit_payments`, `paypay_payments`, and `pix_payments` on enum `EventsV2CoreAccountIncludingConfigurationMerchantCapabilityStatusUpdatedEvent.UpdatedCapability`
  * Add support for event notifications `V2CoreClaimableSandboxClaimedEvent`, `V2CoreClaimableSandboxCreatedEvent`, `V2CoreClaimableSandboxExpiredEvent`, `V2CoreClaimableSandboxExpiringEvent`, and `V2CoreClaimableSandboxUpdatedEvent` with related object `V2CoreClaimableSandbox`
  * Add support for error code `inactive_api_operation_confirmation_required` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, `StripeError`, and `TerminalReaderActionApiError`
  * Add support for error codes `claimable_sandbox_creation_rate_limit_exceeded` and `claimable_sandbox_testing_creation_rate_limit_exceeded` on `RateLimitError`

## <a id="87-1-0"></a>87.1.0 - 2026-10-29
This release changes the pinned API version to `2026-10-28.endive`.

* [#2457](https://github.com/stripe/stripe-go/pull/2457) Return an error for invalid empty V1 list pages <!-- .hark/changes/2026-09-30_zacchua_prevent-empty-v1-pagination.change.md -->
* [#2465](https://github.com/stripe/stripe-go/pull/2465) Reject ASCII-whitespace-only webhook secrets <!-- .hark/changes/2026-10-02_zacchua_reject-blank-webhook-secrets.change.md -->
  - Reject webhook signing secrets made entirely of ASCII whitespace instead of using them as HMAC keys.
* Retry API error responses according to response headers and status codes ([#2466](https://github.com/stripe/stripe-go/issues/2466)) <!-- .hark/changes/2026-10-05_jar_retry-api-errors.change.md -->
* [#2464](https://github.com/stripe/stripe-go/pull/2464) Add API v2 Search support <!-- .hark/changes/2026-10-08_jar_v2-search-support.change.md -->

  Adds `V2SearchList[T]` and support for auto pagination of search results.
* Preserve event context in full-event related-object fetches <!-- .hark/changes/2026-10-27_zacchua_preserve-event-context.change.md -->
* [#2479](https://github.com/stripe/stripe-go/pull/2479) Update generated code <!-- .hark/changes/2026-10-29_stripe-openapi_128f1e61.change.md -->
  * Add support for new resources `V2CoreVaultGBBankAccount`, `V2CoreVaultUSBankAccount`, `V2MoneyManagementAdjustment`, `V2MoneyManagementFinancialAccount`, `V2MoneyManagementFinancialAddressCreditSimulation`, `V2MoneyManagementFinancialAddress`, `V2MoneyManagementInboundTransfer`, `V2MoneyManagementOutboundPayment`, `V2MoneyManagementOutboundSetupIntent`, `V2MoneyManagementPayoutIntent`, `V2MoneyManagementPayoutMethod`, `V2MoneyManagementPayoutMethodsBankAccountSpec`, `V2MoneyManagementReceivedCredit`, `V2MoneyManagementRecipientVerification`, `V2MoneyManagementTransactionEntry`, and `V2MoneyManagementTransaction`
  * Add support for `Acknowledge`, `Get`, `New`, and `RecipientVerifications` methods on resource `V2MoneyManagementRecipientVerification`
  * Add support for `Get` and `List` methods on resources `V2MoneyManagementAdjustment`, `V2MoneyManagementReceivedCredit`, and `V2MoneyManagementTransactionEntry`
  * Add support for `Get`, `List`, `RefreshRegulatoryReceipt`, and `Update` methods on resource `V2MoneyManagementTransaction`
  * Add support for `Credit` method on resource `V2MoneyManagementFinancialAddressCreditSimulation`
  * Add support for `Get` method on resource `V2MoneyManagementPayoutMethodsBankAccountSpec`
  * Add support for `Archive`, `Get`, `List`, and `Unarchive` methods on resource `V2MoneyManagementPayoutMethod`
  * Add support for `Cancel`, `Confirm`, `Get`, `List`, `New`, `RefreshFxQuote`, `RefreshRecipientVerification`, and `Update` methods on resource `V2MoneyManagementPayoutIntent`
  * Add support for `Cancel`, `Get`, `List`, `New`, and `Update` methods on resource `V2MoneyManagementOutboundSetupIntent`
  * Add support for `Cancel`, `Get`, `List`, and `New` methods on resource `V2MoneyManagementOutboundPayment`
  * Add support for `Get`, `List`, and `New` methods on resources `V2MoneyManagementFinancialAddress` and `V2MoneyManagementInboundTransfer`
  * Add support for `Get`, `List`, and `Update` methods on resource `V2MoneyManagementFinancialAccount`
  * Add support for `Archive`, `ConfirmMicrodeposits`, `Get`, `List`, `New`, `SendMicrodeposits`, `Unarchive`, and `Update` methods on resource `V2CoreVaultUSBankAccount`
  * Add support for `Archive`, `Get`, `List`, `New`, and `Unarchive` methods on resource `V2CoreVaultGBBankAccount`
  * Add support for new values `get_fund` and `nhil` on enums `TaxCalculationLineItemTaxBreakdownTaxRateDetails.TaxType`, `TaxCalculationShippingCostTaxBreakdownTaxRateDetails.TaxType`, `TaxCalculationTaxBreakdownTaxRateDetails.TaxType`, and `TaxTransactionShippingCostTaxBreakdownTaxRateDetails.TaxType`
  * Add support for `ReportingChart`, `TerminalHardwareOrders`, and `TerminalHardwareShop` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `WeroPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `PhysicalAddress` on `AccountCompanyParams`, `AccountCompany`, and `TokenAccountCompanyParams`
  * Add support for `ProofOfBusinessPresence` on `AccountDocumentsParams`
  * Add support for `SubscriptionPause` on `BillingPortalConfigurationFeaturesParams`, `BillingPortalConfigurationFeatures`, `BillingPortalSessionFlowDataParams`, and `BillingPortalSessionFlow`
  * Add support for `AfterExpiration` on `BillingPortalSessionParams` and `BillingPortalSession`
  * Add support for new value `subscription_pause` on enum `BillingPortalSessionFlow.Type`
  * Add support for `SetupCredentialUsage` on `ChargePaymentMethodDetailsCard`, `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCard`, `SetupIntentConfirmPaymentMethodOptionsCardParams`, `SetupIntentPaymentMethodOptionsCardParams`, and `SetupIntentPaymentMethodOptionsCard`
  * Add support for `StoredCredentialUsage` on `ChargePaymentMethodDetailsCard`, `PaymentAttemptRecordPaymentMethodDetailsCard`, `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCard`, and `PaymentRecordPaymentMethodDetailsCard`
  * Add support for new value `ousd` on enums `ChargePaymentMethodDetailsCrypto.TokenCurrency`, `PaymentAttemptRecordPaymentMethodDetailsCrypto.TokenCurrency`, and `PaymentRecordPaymentMethodDetailsCrypto.TokenCurrency`
  * Add support for `AccountTaxIDs`, `CustomFields`, `Description`, and `Footer` on `CheckoutSessionSubscriptionDataInvoiceSettingsParams`, `PaymentLinkSubscriptionDataInvoiceSettingsParams`, and `PaymentLinkSubscriptionDataInvoiceSettings`
  * Add support for `PaymentIntentData` on `CheckoutSessionParams`
  * Add support for new values `au_acn`, `au_wpn`, `bw_vat`, `ci_vat`, `cz_dic`, `fr_siren`, `fr_siret`, `fr_spi`, `gh_tin`, `is_kt`, `md_cf`, `mu_vat`, `mz_nuit`, `nz_bn`, `pt_nif`, `sm_coe`, `tt_bir`, and `tt_vat` on enums `CheckoutSessionCustomerDetailsTaxIds.Type`, `TaxCalculationCustomerDetailsTaxId.Type`, `TaxId.Type`, and `TaxTransactionCustomerDetailsTaxId.Type`
  * Add support for new value `hi-IN` on enum `CheckoutSession.Locale`
  * Add support for new values `fednow` and `rtp` on enum `CustomerCashBalanceTransactionFundedBankTransferUsBankTransfer.Network`
  * Add support for `IntendedSubmissionMethod` on `DisputeParams` and `Dispute`
  * Add support for `Appeal` on `DisputeEvidenceParams` and `DisputeEvidence`
  * Add support for `SubmissionMethod` on `DisputeEvidenceDetails`
  * Add support for new values `appeal_needs_response` and `appeal_under_review` on enum `Dispute.Status`
  * Add support for new values `three_d_secure.authentication.canceled`, `three_d_secure.authentication.challenge_started`, `three_d_secure.authentication.errored`, `three_d_secure.authentication.failed`, `three_d_secure.authentication.requires_challenge`, `three_d_secure.authentication.requires_submission`, and `three_d_secure.authentication.succeeded` on enum `Event.Type`
  * Add support for `PauseSchedules` on `InvoiceCreatePreviewScheduleDetailsParams`
  * Add support for new value `sequra` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `FinancialAccount` on `IssuingCardParams`
  * Add support for `DeliveredAt` and `ShippedAt` on `IssuingCardShipping`
  * Add support for new value `scalapay` on enum `PaymentLink.PaymentMethodTypes`
  * Add support for `ReferenceStatus` and `Reference` on `RefundDestinationDetailsAfterpayClearpay`, `RefundDestinationDetailsKlarna`, and `RefundDestinationDetailsPaypal`
  * Add support for `Bw`, `Ci`, `Gh`, and `Mu` on `TaxRegistrationCountryOptionsParams` and `TaxRegistrationCountryOptions`
  * Add support for `UtilityUsersTax` on `TaxRegistrationCountryOptionsUsParams` and `TaxRegistrationCountryOptionsUs`
  * Add support for new values `digital_excise_tax` and `utility_users_tax` on enum `TaxRegistrationCountryOptionsUs.Type`
  * Add support for new values `admissions_tax`, `attendance_tax`, `entertainment_tax`, `get_fund`, `gross_receipts_tax`, `hospitality_tax`, `luxury_tax`, `nhil`, `resort_tax`, and `tourism_tax` on enum `TaxRate.TaxType`
  * Add support for `ReaderSecurity` and `StripeT600` on `TerminalConfigurationParams` and `TerminalConfiguration`
  * Add support for new values `simulated_stripe_t600` and `stripe_t600` on enum `TerminalReader.DeviceType`
  * Add support for `BankAccounts` and `Cards` on `V2CoreAccountConfigurationRecipientCapabilitiesParams` and `V2CoreAccountConfigurationRecipientCapabilities`
  * Add support for `PayoutMethods` on `V2CoreAccountDefaultsParams` and `V2CoreAccountDefaults`
  * Add support for `Alternatives` on `V2CoreAccountFutureRequirements` and `V2CoreAccountRequirements`
  * Add support for new values `bank_accounts.ach`, `bank_accounts.fedwire`, `bank_accounts.fps`, `bank_accounts.rtp`, `bank_accounts.sepa`, and `bank_accounts.swift` on enums `V2CoreAccountFutureRequirementsEntryImpactRestrictsCapability.Capability` and `V2CoreAccountRequirementsEntryImpactRestrictsCapability.Capability`
  * Add support for `Customer` and `Subscription` on `EventsV1InvoiceUpcomingEvent`
  * Add support for new values `bank_accounts.ach`, `bank_accounts.fedwire`, `bank_accounts.fps`, `bank_accounts.rtp`, `bank_accounts.sepa`, and `bank_accounts.swift` on enum `EventsV2CoreAccountIncludingConfigurationRecipientCapabilityStatusUpdatedEvent.UpdatedCapability`
  * Add support for snapshot events `EventTypeThreeDSecureAuthenticationCanceled`, `EventTypeThreeDSecureAuthenticationChallengeStarted`, `EventTypeThreeDSecureAuthenticationErrored`, `EventTypeThreeDSecureAuthenticationFailed`, `EventTypeThreeDSecureAuthenticationRequiresChallenge`, `EventTypeThreeDSecureAuthenticationRequiresSubmission`, and `EventTypeThreeDSecureAuthenticationSucceeded` with resource `ThreeDSecureAuthentication`
  * Add support for event notifications `V1CustomerDiscountSourceChangedEvent`, `V1EntitlementsActiveEntitlementSummaryEntitlementAddedEvent`, and `V1EntitlementsActiveEntitlementSummaryEntitlementRemovedEvent`
  * Add support for event notifications `V1CustomerSubscriptionActiveEvent`, `V1CustomerSubscriptionCancelAtChangedEvent`, `V1CustomerSubscriptionDefaultPaymentMethodChangedEvent`, `V1CustomerSubscriptionIncompleteEvent`, `V1CustomerSubscriptionIncompleteExpiredEvent`, `V1CustomerSubscriptionItemAddedEvent`, `V1CustomerSubscriptionItemPriceChangedEvent`, `V1CustomerSubscriptionItemQuantityChangedEvent`, `V1CustomerSubscriptionItemRemovedEvent`, `V1CustomerSubscriptionItemTaxRatesChangedEvent`, `V1CustomerSubscriptionPastDueEvent`, `V1CustomerSubscriptionTrialingEvent`, and `V1CustomerSubscriptionUnpaidEvent` with related object `Subscription`
  * Add support for event notifications `V1FinancialConnectionsAccountBalanceRefreshFailedEvent`, `V1FinancialConnectionsAccountBalanceRefreshSucceededEvent`, `V1FinancialConnectionsAccountInferredBalancesRefreshFailedEvent`, `V1FinancialConnectionsAccountInferredBalancesRefreshSucceededEvent`, `V1FinancialConnectionsAccountOwnershipRefreshFailedEvent`, `V1FinancialConnectionsAccountOwnershipRefreshSucceededEvent`, `V1FinancialConnectionsAccountRiskIntelligenceRefreshFailedEvent`, `V1FinancialConnectionsAccountRiskIntelligenceRefreshSucceededEvent`, `V1FinancialConnectionsAccountTransactionsRefreshFailedEvent`, and `V1FinancialConnectionsAccountTransactionsRefreshSucceededEvent` with related object `FinancialConnectionsAccount`
  * Add support for event notifications `V1InvoiceDiscountAddedEvent`, `V1InvoiceDiscountRemovedEvent`, `V1InvoiceLineItemAddedEvent`, `V1InvoiceLineItemPricingChangedEvent`, `V1InvoiceLineItemQuantityChangedEvent`, and `V1InvoiceLineItemRemovedEvent` with related object `Invoice`
  * Add support for event notifications `V1InvoicePaymentCanceledEvent` and `V1InvoicePaymentOpenEvent` with related object `InvoicePayment`
  * Add support for event notifications `V1InvoiceitemAmountChangedEvent`, `V1InvoiceitemDiscountAddedEvent`, and `V1InvoiceitemDiscountRemovedEvent` with related object `InvoiceItem`
  * Add support for event notifications `V1PriceActivatedEvent`, `V1PriceDeactivatedEvent`, `V1PriceLookupKeyChangedEvent`, and `V1PriceTaxBehaviorChangedEvent` with related object `Price`
  * Add support for event notifications `V1ProductActivatedEvent`, `V1ProductDeactivatedEvent`, `V1ProductDefaultPriceChangedEvent`, and `V1ProductTaxCodeChangedEvent` with related object `Product`
  * Add support for event notification `V1PromotionCodeFullyRedeemedEvent` with related object `PromotionCode`
  * Add support for event notifications `V1SubscriptionSchedulePhaseAddedEvent`, `V1SubscriptionSchedulePhaseDefaultTaxRatesChangedEvent`, `V1SubscriptionSchedulePhaseEndDateChangedEvent`, `V1SubscriptionSchedulePhaseRemovedEvent`, and `V1SubscriptionSchedulePhaseTrialEndChangedEvent` with related object `SubscriptionSchedule`
  * Add support for event notification `V2MoneyManagementAdjustmentCreatedEvent` with related object `V2MoneyManagementAdjustment`
  * Add support for event notifications `V2MoneyManagementFinancialAccountCreatedEvent` and `V2MoneyManagementFinancialAccountUpdatedEvent` with related object `V2MoneyManagementFinancialAccount`
  * Add support for event notifications `V2MoneyManagementFinancialAddressActivatedEvent` and `V2MoneyManagementFinancialAddressFailedEvent` with related object `V2MoneyManagementFinancialAddress`
  * Add support for event notifications `V2MoneyManagementInboundTransferAvailableEvent`, `V2MoneyManagementInboundTransferBankDebitFailedEvent`, `V2MoneyManagementInboundTransferBankDebitProcessingEvent`, `V2MoneyManagementInboundTransferBankDebitQueuedEvent`, `V2MoneyManagementInboundTransferBankDebitReturnedEvent`, and `V2MoneyManagementInboundTransferBankDebitSucceededEvent` with related object `V2MoneyManagementInboundTransfer`
  * Add support for event notifications `V2MoneyManagementOutboundPaymentCanceledEvent`, `V2MoneyManagementOutboundPaymentCreatedEvent`, `V2MoneyManagementOutboundPaymentFailedEvent`, `V2MoneyManagementOutboundPaymentPostedEvent`, `V2MoneyManagementOutboundPaymentReturnedEvent`, `V2MoneyManagementOutboundPaymentUnderReviewEvent`, and `V2MoneyManagementOutboundPaymentUpdatedEvent` with related object `V2MoneyManagementOutboundPayment`
  * Add support for event notifications `V2MoneyManagementPayoutIntentCanceledEvent`, `V2MoneyManagementPayoutIntentCreatedEvent`, `V2MoneyManagementPayoutIntentPendingEvent`, `V2MoneyManagementPayoutIntentPostedEvent`, `V2MoneyManagementPayoutIntentProcessingEvent`, `V2MoneyManagementPayoutIntentRequiresActionEvent`, and `V2MoneyManagementPayoutIntentUpdatedEvent` with related object `V2MoneyManagementPayoutIntent`
  * Add support for event notifications `V2MoneyManagementPayoutMethodCreatedEvent` and `V2MoneyManagementPayoutMethodUpdatedEvent` with related object `V2MoneyManagementPayoutMethod`
  * Add support for event notifications `V2MoneyManagementReceivedCreditAvailableEvent`, `V2MoneyManagementReceivedCreditFailedEvent`, `V2MoneyManagementReceivedCreditReturnedEvent`, and `V2MoneyManagementReceivedCreditSucceededEvent` with related object `V2MoneyManagementReceivedCredit`
  * Add support for event notifications `V2MoneyManagementRecipientVerificationCreatedEvent` and `V2MoneyManagementRecipientVerificationUpdatedEvent` with related object `V2MoneyManagementRecipientVerification`
  * Add support for event notifications `V2MoneyManagementTransactionCreatedEvent` and `V2MoneyManagementTransactionUpdatedEvent` with related object `V2MoneyManagementTransaction`
  * Add support for error types `AlreadyCanceledError`, `BlockedByStripeError`, `CannotProceedError`, `CapabilityNotEnabledError`, `ControlledByAlternateResourceError`, `FeatureNotEnabledError`, `FinancialAccountNotOpenError`, `FxQuoteNeedsRefreshError`, `InsufficientFundsError`, `InvalidPaymentMethodError`, `InvalidPayoutMethodError`, `InvalidVaultedCredentialError`, `NotCancelableError`, `QuotaExceededError`, `RecipientNotNotifiableError`, `VerificationAttemptFailedError`, `VerificationExpiredError`, and `VerificationNotInitiatedError`
  * Add support for error codes `smart_disputes_not_available`, `subscription_update_trial_after_billing_cycle_anchor`, `three_d_secure_authentication_not_supported`, and `three_d_secure_authentication_upstream_error` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, `StripeError`, and `TerminalReaderActionApiError`

## <a id="87-0-0"></a>87.0.0 - 2026-09-30
This release changes the pinned API version to `2026-09-30.endive`.

This release contains breaking changes (prefixed with ⚠️ below). See the [v87 migration guide](https://github.com/stripe/stripe-go/wiki/Migration-guide-for-v87) for detailed upgrade instructions.

* [#2431](https://github.com/stripe/stripe-go/pull/2431) Support `EventNotification`s with singleton related objects <!-- .hark/changes/2026-09-11_xavdid_support-eventnotifica-singleton.change.md -->
* ⚠️ Use exact decimal types for decimal API fields <!-- .hark/changes/2026-09-15_jar_exact-decimal-types.change.md -->
  * Change decimal API fields from `float64`/`*float64` to `decimal.Decimal`/`*decimal.Decimal`.
  * Add `github.com/shopspring/decimal` as a public dependency.
* [#2436](https://github.com/stripe/stripe-go/pull/2436) Allow suppressing Stripe notices <!-- .hark/changes/2026-09-15_zacchua_add-stripe-suppress-notices.change.md -->

  Set the `STRIPE_SUPPRESS_NOTICES` environment variable to `true` to suppress Stripe notices in test and sandbox environments when not running under a detected AI agent. Notices remain enabled by default and continue to be shown to AI agents.
* ⚠️ Drop support for Go 1.22 and 1.23 <!-- .hark/changes/2026-09-25_unknown_drop-support-go.change.md -->

  Dropped support for Go 1.22 and 1.23. Go 1.24 is now the minimum supported Go version.
* ⚠️ [#2435](https://github.com/stripe/stripe-go/pull/2435) Update generated code <!-- .hark/changes/2026-09-30_stripe-openapi_a460c9c6.change.md -->
  * Add support for new resources `AppsInstall`, `ProductCatalogTrialOffer`, `TaxLocation`, and `ThreeDSecureAuthentication`
  * Add support for `Get`, `List`, `New`, `Uninstall`, and `Update` methods on resource `AppsInstall`
  * Add support for `Get`, `List`, `New`, and `Update` methods on resource `ProductCatalogTrialOffer`
  * Add support for `Get`, `List`, and `New` methods on resource `TaxLocation`
  * Add support for `Cancel`, `Get`, `List`, `New`, and `Submit` methods on resource `ThreeDSecureAuthentication`
  * Add support for `Pause` method on resource `Subscription`
  * Add support for new values `invalid_address_cmra_address` and `invalid_address_registered_agent_address` on enums `BankAccountFutureRequirementsErrors.Code` and `BankAccountRequirementsErrors.Code`
  * Add support for `PerformanceLocation` on `TaxCalculationLineItemParams` and `TaxCalculationLineItem`
  * Add support for new value `performance` on enums `TaxCalculationLineItemTaxBreakdown.Sourcing`, `TaxCalculationShippingCostTaxBreakdown.Sourcing`, and `TaxTransactionShippingCostTaxBreakdown.Sourcing`
  * Add support for new values `admissions_tax`, `attendance_tax`, `digital_excise_tax`, `entertainment_tax`, `gross_receipts_tax`, `hospitality_tax`, `luxury_tax`, `recycling_fee`, `resort_tax`, `tourism_tax`, and `utility_users_tax` on enums `TaxCalculationLineItemTaxBreakdownTaxRateDetails.TaxType`, `TaxCalculationShippingCostTaxBreakdownTaxRateDetails.TaxType`, `TaxCalculationTaxBreakdownTaxRateDetails.TaxType`, and `TaxTransactionShippingCostTaxBreakdownTaxRateDetails.TaxType`
  * Add support for `Destination` on `ReserveHold`, `ReservePlan`, and `ReserveRelease`
  * Add support for `ManualRelease` on `ReservePlan`
  * Add support for new value `other` on enum `ReservePlan.Status`
  * Add support for new values `manual_release` and `other` on enum `ReservePlan.Type`
  * ⚠️ Add support for new value `hold_expired` on enum `ReserveRelease.Reason`
  * ⚠️ Remove support for value `bulk_hold_expiry` from enum `ReserveRelease.Reason`
  * Add support for `SpecifiedCommercialTransactionsActURL` on `AccountBusinessProfileParams` and `AccountBusinessProfile`
  * Add support for `BLIKRecurringPayments` and `SequraPayments` on `AccountCapabilitiesParams`, `AccountCapabilities`, `V2CoreAccountConfigurationMerchantCapabilitiesParams`, and `V2CoreAccountConfigurationMerchantCapabilities`
  * Add support for `PaypayPayments` on `AccountCapabilitiesParams`, `AccountCapabilities`, `AccountSettingsParams`, and `AccountSettings`
  * Add support for `SEPADebitPayments` on `AccountSettingsParams` and `V2CoreAccountConfigurationMerchantParams`
  * Add support for new values `issuing_dispute_provisional_credit_reversal` and `issuing_dispute_provisional_credit` on enum `BalanceTransaction.Type`
  * Add support for `Paypay` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentAttemptRecordPaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `PaymentRecordPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `Sequra` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentAttemptRecordPaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `PaymentRecordPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `ElectronicCommerceIndicator` on `ChargePaymentMethodDetailsCard`
  * ⚠️ Change type of `ChargePaymentMethodDetailsCard.Mandate` from `string` to `expandable($Mandate)`
  * Add support for `AllowedPaymentMethodTypes` on `CheckoutSessionParams` and `CheckoutSession`
  * ⚠️ Remove support for `PaymentMethodTypes` on `CheckoutSessionParams`, `PaymentIntentConfirmParams`, `PaymentIntentParams`, and `SetupIntentParams`
  * Add support for `TaxDetails` on `CheckoutSessionLineItemPriceDataProductDataParams`, `InvoiceAddLinesLinePriceDataProductDataParams`, `InvoiceLineItemPriceDataProductDataParams`, `InvoiceUpdateLinesLinePriceDataProductDataParams`, `PaymentLinkLineItemPriceDataProductDataParams`, `PlanProductParams`, `PriceProductDataParams`, `ProductParams`, and `Product`
  * Add support for `BLIK` on `CheckoutSessionPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptions`, `MandatePaymentMethodDetails`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptions`, `SubscriptionPaymentSettingsPaymentMethodOptionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptions`
  * Change type of `CheckoutSessionPaymentMethodOptionsBancontactParams.SetupFutureUsage`, `PaymentIntentConfirmPaymentMethodOptionsBlikParams.SetupFutureUsage`, and `PaymentIntentPaymentMethodOptionsBlikParams.SetupFutureUsage` from `literal('none')` to `enum('none'|'off_session')`
  * ⚠️ Change type of `CheckoutSessionPaymentMethodOptionsBancontact.SetupFutureUsage` and `PaymentIntentPaymentMethodOptionsBlik.SetupFutureUsage` from `literal('none')` to `enum('none'|'off_session')`
  * Add support for new values `paypay` and `sequra` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Add support for new values `apps.install.created`, `apps.install.deleted`, and `apps.install.updated` on enum `Event.Type`
  * Add support for new values `expired` and `pending` on enum `FinancialConnectionsAccountAccountNumbers.Status`
  * Add support for `Country` on `FinancialConnectionsSessionFiltersParams`
  * ⚠️ Remove support for `Countries` on `FinancialConnectionsSessionFiltersParams` and `FinancialConnectionsSessionFilters`
  * Add support for `InvoicingRules` on `InvoiceItemParams` and `InvoiceItem`
  * Add support for `CompanyDetails` on `InvoicePaymentSettingsPaymentMethodOptionsBillieParams`, `InvoicePaymentSettingsPaymentMethodOptionsBillie`, `PaymentIntentConfirmPaymentMethodOptionsBillieParams`, `PaymentIntentPaymentMethodOptionsBillieParams`, `PaymentIntentPaymentMethodOptionsBillie`, `SubscriptionPaymentSettingsPaymentMethodOptionsBillieParams`, and `SubscriptionPaymentSettingsPaymentMethodOptionsBillie`
  * Add support for `Reference` on `InvoicePaymentSettingsPaymentMethodOptionsBillieParams`, `InvoicePaymentSettingsPaymentMethodOptionsBillie`, `PaymentIntentConfirmPaymentMethodOptionsBillieParams`, `PaymentIntentPaymentMethodOptionsBillieParams`, and `PaymentIntentPaymentMethodOptionsBillie`
  * Add support for `Pause` on `InvoiceCreatePreviewSubscriptionDetailsParams`
  * ⚠️ Change type of `InvoiceCreatePreviewSubscriptionDetailsParams.BillingCycleAnchor` from `enum('now'|'unchanged') | DateTime` to `billing_cycle_anchor_param`
  * Add support for `CurrentTrial` on `InvoiceCreatePreviewSubscriptionDetailsItemParams`, `SubscriptionItemParams`, and `SubscriptionItem`
  * Add support for `StatusDetails` on `Invoice` and `Subscription`
  * Add support for new value `blik` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `India` on `MandatePaymentMethodDetailsCard`
  * Add support for `Momo` on `PaymentAttemptRecordPaymentMethodDetails` and `PaymentRecordPaymentMethodDetails`
  * Add support for new values `2.3.0` and `2.3.1` on enums `PaymentAttemptRecordPaymentMethodDetailsCardThreeDSecure.Version` and `PaymentRecordPaymentMethodDetailsCardThreeDSecure.Version`
  * Add support for `Link` on `PaymentAttemptRecordPaymentMethodDetailsCardWallet` and `PaymentRecordPaymentMethodDetailsCardWallet`
  * Add support for `FundingSourceGroup` on `PaymentAttemptRecordPaymentMethodDetailsLink` and `PaymentRecordPaymentMethodDetailsLink`
  * Add support for `MandateOptions` on `PaymentIntentConfirmPaymentMethodOptionsBlikParams`, `PaymentIntentPaymentMethodOptionsBlikParams`, and `PaymentIntentPaymentMethodOptionsBlik`
  * Add support for `PaymentRecord` on `PaymentIntent`
  * Add support for new values `card_present` and `interac_present` on enums `PaymentIntent.AllowedPaymentMethodTypes` and `SetupIntent.AllowedPaymentMethodTypes`
  * Add support for new values `paypay` and `sequra` on enums `PaymentIntent.ExcludedPaymentMethodTypes` and `SetupIntent.ExcludedPaymentMethodTypes`
  * Add support for `ExpiresAt` on `PaymentIntentNextActionSwishHandleRedirectOrDisplayQrCodeQrCode`
  * Add support for new values `paypay` and `sequra` on enum `PaymentLink.PaymentMethodTypes`
  * ⚠️ Remove support for `Payto` on `PaymentMethodParams`
  * Add support for `Canceled` on `PaymentRecordReportPaymentAttemptParams` and `PaymentRecordReportPaymentParams`
  * Add support for new value `rerouted` on enum `RadarPaymentEvaluationOutcome.Type`
  * Add support for `EarlyFraudWarning` and `FraudulentDispute` on `RadarPaymentEvaluationSignals`
  * Add support for `PauseSchedules` on `SubscriptionScheduleParams` and `SubscriptionSchedule`
  * ⚠️ Change type of `SubscriptionParams.BillingCycleAnchor` and `SubscriptionResumeParams.BillingCycleAnchor` from `enum('now'|'unchanged')` to `billing_cycle_anchor_param`
  * Add support for `BillingCycleAnchor` on `SubscriptionTrialSettingsEndBehaviorParams` and `SubscriptionTrialSettingsEndBehavior`
  * Add support for `PaymentBehavior` on `SubscriptionResumeParams`
  * Add support for `CancelAtPeriodEnd` on `SubscriptionPendingUpdate`
  * ⚠️ Remove support for `Igic` on `TaxRegistrationCountryOptionsAtParams`, `TaxRegistrationCountryOptionsAt`, `TaxRegistrationCountryOptionsBeParams`, `TaxRegistrationCountryOptionsBe`, `TaxRegistrationCountryOptionsBgParams`, `TaxRegistrationCountryOptionsBg`, `TaxRegistrationCountryOptionsCyParams`, `TaxRegistrationCountryOptionsCy`, `TaxRegistrationCountryOptionsCzParams`, `TaxRegistrationCountryOptionsCz`, `TaxRegistrationCountryOptionsDeParams`, `TaxRegistrationCountryOptionsDe`, `TaxRegistrationCountryOptionsDkParams`, `TaxRegistrationCountryOptionsDk`, `TaxRegistrationCountryOptionsEeParams`, `TaxRegistrationCountryOptionsEe`, `TaxRegistrationCountryOptionsEsParams`, `TaxRegistrationCountryOptionsEs`, `TaxRegistrationCountryOptionsFiParams`, `TaxRegistrationCountryOptionsFi`, `TaxRegistrationCountryOptionsFrParams`, `TaxRegistrationCountryOptionsFr`, `TaxRegistrationCountryOptionsGrParams`, `TaxRegistrationCountryOptionsGr`, `TaxRegistrationCountryOptionsHrParams`, `TaxRegistrationCountryOptionsHr`, `TaxRegistrationCountryOptionsHuParams`, `TaxRegistrationCountryOptionsHu`, `TaxRegistrationCountryOptionsIeParams`, `TaxRegistrationCountryOptionsIe`, `TaxRegistrationCountryOptionsItParams`, `TaxRegistrationCountryOptionsIt`, `TaxRegistrationCountryOptionsLtParams`, `TaxRegistrationCountryOptionsLt`, `TaxRegistrationCountryOptionsLuParams`, `TaxRegistrationCountryOptionsLu`, `TaxRegistrationCountryOptionsLvParams`, `TaxRegistrationCountryOptionsLv`, `TaxRegistrationCountryOptionsMtParams`, `TaxRegistrationCountryOptionsMt`, `TaxRegistrationCountryOptionsNlParams`, `TaxRegistrationCountryOptionsNl`, `TaxRegistrationCountryOptionsPlParams`, `TaxRegistrationCountryOptionsPl`, `TaxRegistrationCountryOptionsPtParams`, `TaxRegistrationCountryOptionsPt`, `TaxRegistrationCountryOptionsRoParams`, `TaxRegistrationCountryOptionsRo`, `TaxRegistrationCountryOptionsSeParams`, `TaxRegistrationCountryOptionsSe`, `TaxRegistrationCountryOptionsSiParams`, `TaxRegistrationCountryOptionsSi`, `TaxRegistrationCountryOptionsSkParams`, and `TaxRegistrationCountryOptionsSk`
  * Add support for `AdmissionsTax`, `AttendanceTax`, `EntertainmentTax`, `GrossReceiptsTax`, `HospitalityTax`, `LuxuryTax`, `ResortTax`, and `TourismTax` on `TaxRegistrationCountryOptionsUsParams` and `TaxRegistrationCountryOptionsUs`
  * Add support for new values `admissions_tax`, `attendance_tax`, `entertainment_tax`, `gross_receipts_tax`, `hospitality_tax`, `luxury_tax`, `resort_tax`, and `tourism_tax` on enum `TaxRegistrationCountryOptionsUs.Type`
  * Add support for `Requirements` on `TaxCode`
  * Add support for new values `digital_excise_tax` and `utility_users_tax` on enum `TaxRate.TaxType`
  * Add support for new value `rtp` on enum `TreasuryFinancialAccountFinancialAddress.SupportedNetworks`
  * Add support for new value `rtp` on enum `TreasuryReceivedCredit.Network`
  * ⚠️ Remove support for `Configurations` on `V2CoreAccountLinkUseCaseAccountOnboardingParams`, `V2CoreAccountLinkUseCaseAccountOnboarding`, `V2CoreAccountLinkUseCaseAccountUpdateParams`, and `V2CoreAccountLinkUseCaseAccountUpdate`
  * Add support for new value `rejected` on enums `V2CoreAccountConfigurationCustomerCapabilitiesAutomaticIndirectTax.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesAchDebitPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesAcssDebitPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesAffirmPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesAfterpayClearpayPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesAlmaPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesAmazonPayPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesAuBecsDebitPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesBacsDebitPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesBancontactPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesBlikPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesBoletoPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesCardPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesCartesBancairesPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesCashappPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesEpsPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesFpxPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesGbBankTransferPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesGrabpayPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesIdealPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesJcbPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesJpBankTransferPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesKakaoPayPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesKlarnaPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesKonbiniPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesKrCardPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesLinkPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesMobilepayPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesMultibancoPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesMxBankTransferPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesNaverPayPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesOxxoPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesP24Payments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesPayByBankPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesPaycoPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesPaynowPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesPromptpayPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesRevolutPayPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesSamsungPayPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesSepaBankTransferPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesSepaDebitPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesStripeBalancePayouts.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesSunbitPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesSwishPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesTwintPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesUsBankTransferPayments.Status`, `V2CoreAccountConfigurationMerchantCapabilitiesZipPayments.Status`, `V2CoreAccountConfigurationRecipientCapabilitiesStripeBalancePayouts.Status`, and `V2CoreAccountConfigurationRecipientCapabilitiesStripeBalanceStripeTransfers.Status`
  * Add support for new values `rejected_fraud`, `rejected_incomplete_verification`, `rejected_listed`, `rejected_other`, `rejected_platform_fraud`, `rejected_platform_other`, `rejected_platform_terms_of_service`, and `rejected_terms_of_service` on enums `V2CoreAccountConfigurationCustomerCapabilitiesAutomaticIndirectTaxStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesAchDebitPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesAcssDebitPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesAffirmPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesAfterpayClearpayPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesAlmaPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesAmazonPayPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesAuBecsDebitPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesBacsDebitPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesBancontactPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesBlikPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesBoletoPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesCardPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesCartesBancairesPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesCashappPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesEpsPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesFpxPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesGbBankTransferPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesGrabpayPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesIdealPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesJcbPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesJpBankTransferPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesKakaoPayPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesKlarnaPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesKonbiniPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesKrCardPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesLinkPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesMobilepayPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesMultibancoPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesMxBankTransferPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesNaverPayPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesOxxoPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesP24PaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesPayByBankPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesPaycoPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesPaynowPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesPromptpayPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesRevolutPayPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesSamsungPayPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesSepaBankTransferPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesSepaDebitPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesStripeBalancePayoutsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesSunbitPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesSwishPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesTwintPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesUsBankTransferPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationMerchantCapabilitiesZipPaymentsStatusDetail.Code`, `V2CoreAccountConfigurationRecipientCapabilitiesStripeBalancePayoutsStatusDetail.Code`, and `V2CoreAccountConfigurationRecipientCapabilitiesStripeBalanceStripeTransfersStatusDetail.Code`
  * Add support for `SatispayPayments` on `V2CoreAccountConfigurationMerchantCapabilitiesParams` and `V2CoreAccountConfigurationMerchantCapabilities`
  * Add support for new values `invalid_address_cmra_address` and `invalid_address_registered_agent_address` on enums `V2CoreAccountFutureRequirementsEntryError.Code` and `V2CoreAccountRequirementsEntryError.Code`
  * Add support for new values `blik_recurring_payments` and `satispay_payments` on enums `V2CoreAccountFutureRequirementsEntryImpactRestrictsCapability.Capability` and `V2CoreAccountRequirementsEntryImpactRestrictsCapability.Capability`
  * Add support for `SnapshotEvent` on `V2CoreEvent`
  * Add support for new values `blik_recurring_payments`, `satispay_payments`, and `sequra_payments` on enum `EventsV2CoreAccountIncludingConfigurationMerchantCapabilityStatusUpdatedEvent.UpdatedCapability`
  * Add support for snapshot events `EventTypeAppsInstallCreated`, `EventTypeAppsInstallDeleted`, and `EventTypeAppsInstallUpdated` with resource `AppsInstall`
  * Add support for event notifications `V1AccountApplicationAuthorizedEvent`, `V1AccountApplicationDeauthorizedEvent`, `V1AccountExternalAccountCreatedEvent`, `V1AccountExternalAccountDeletedEvent`, `V1AccountExternalAccountUpdatedEvent`, `V1BillingPortalSessionCreatedEvent`, and `V1EntitlementsActiveEntitlementSummaryUpdatedEvent`
  * Add support for event notification `V1AccountUpdatedEvent` with related object `Account`
  * Add support for event notifications `V1ApplicationFeeCreatedEvent` and `V1ApplicationFeeRefundedEvent` with related object `ApplicationFee`
  * Add support for event notification `V1ApplicationFeeRefundUpdatedEvent` with related object `FeeRefund`
  * Add support for event notification `V1BalanceAvailableEvent` with related object `Balance`
  * Add support for event notification `V1BalanceSettingsUpdatedEvent` with related object `BalanceSettings`
  * Add support for event notification `V1BillingAlertTriggeredEvent` with related object `BillingAlert`
  * Add support for event notification `V1BillingCreditBalanceTransactionCreatedEvent` with related object `BillingCreditBalanceTransaction`
  * Add support for event notifications `V1BillingCreditGrantCreatedEvent` and `V1BillingCreditGrantUpdatedEvent` with related object `BillingCreditGrant`
  * Add support for event notifications `V1BillingMeterCreatedEvent`, `V1BillingMeterDeactivatedEvent`, `V1BillingMeterReactivatedEvent`, and `V1BillingMeterUpdatedEvent` with related object `BillingMeter`
  * Add support for event notifications `V1BillingPortalConfigurationCreatedEvent` and `V1BillingPortalConfigurationUpdatedEvent` with related object `BillingPortalConfiguration`
  * Add support for event notification `V1CapabilityUpdatedEvent` with related object `Capability`
  * Add support for event notification `V1CashBalanceFundsAvailableEvent` with related object `CashBalance`
  * Add support for event notifications `V1ChargeCapturedEvent`, `V1ChargeExpiredEvent`, `V1ChargeFailedEvent`, `V1ChargePendingEvent`, `V1ChargeRefundedEvent`, `V1ChargeSucceededEvent`, and `V1ChargeUpdatedEvent` with related object `Charge`
  * Add support for event notifications `V1ChargeDisputeClosedEvent`, `V1ChargeDisputeCreatedEvent`, `V1ChargeDisputeFundsReinstatedEvent`, `V1ChargeDisputeFundsWithdrawnEvent`, and `V1ChargeDisputeUpdatedEvent` with related object `Dispute`
  * Add support for event notifications `V1ChargeRefundUpdatedEvent`, `V1RefundCreatedEvent`, `V1RefundFailedEvent`, and `V1RefundUpdatedEvent` with related object `Refund`
  * Add support for event notifications `V1CheckoutSessionAsyncPaymentFailedEvent`, `V1CheckoutSessionAsyncPaymentSucceededEvent`, `V1CheckoutSessionCompletedEvent`, and `V1CheckoutSessionExpiredEvent` with related object `CheckoutSession`
  * Add support for event notifications `V1ClimateOrderCanceledEvent`, `V1ClimateOrderCreatedEvent`, `V1ClimateOrderDelayedEvent`, `V1ClimateOrderDeliveredEvent`, and `V1ClimateOrderProductSubstitutedEvent` with related object `ClimateOrder`
  * Add support for event notifications `V1ClimateProductCreatedEvent` and `V1ClimateProductPricingUpdatedEvent` with related object `ClimateProduct`
  * Add support for event notifications `V1CouponCreatedEvent`, `V1CouponDeletedEvent`, and `V1CouponUpdatedEvent` with related object `Coupon`
  * Add support for event notifications `V1CreditNoteCreatedEvent`, `V1CreditNoteUpdatedEvent`, and `V1CreditNoteVoidedEvent` with related object `CreditNote`
  * Add support for event notifications `V1CustomerCreatedEvent`, `V1CustomerDeletedEvent`, and `V1CustomerUpdatedEvent` with related object `Customer`
  * Add support for event notifications `V1CustomerDiscountCreatedEvent`, `V1CustomerDiscountDeletedEvent`, and `V1CustomerDiscountUpdatedEvent` with related object `Discount`
  * Add support for event notifications `V1CustomerSubscriptionCreatedEvent`, `V1CustomerSubscriptionDeletedEvent`, `V1CustomerSubscriptionPausedEvent`, `V1CustomerSubscriptionPendingUpdateAppliedEvent`, `V1CustomerSubscriptionPendingUpdateExpiredEvent`, `V1CustomerSubscriptionResumedEvent`, `V1CustomerSubscriptionTrialWillEndEvent`, and `V1CustomerSubscriptionUpdatedEvent` with related object `Subscription`
  * Add support for event notifications `V1CustomerTaxIdCreatedEvent`, `V1CustomerTaxIdDeletedEvent`, and `V1CustomerTaxIdUpdatedEvent` with related object `TaxID`
  * Add support for event notification `V1CustomerCashBalanceTransactionCreatedEvent` with related object `CustomerCashBalanceTransaction`
  * Add support for event notification `V1FileCreatedEvent` with related object `File`
  * Add support for event notifications `V1FinancialConnectionsAccountAccountNumbersUpdatedEvent`, `V1FinancialConnectionsAccountCreatedEvent`, `V1FinancialConnectionsAccountDeactivatedEvent`, `V1FinancialConnectionsAccountDisconnectedEvent`, `V1FinancialConnectionsAccountExpectedDeactivationDateUpdatedEvent`, `V1FinancialConnectionsAccountReactivatedEvent`, `V1FinancialConnectionsAccountRefreshedBalanceEvent`, `V1FinancialConnectionsAccountRefreshedOwnershipEvent`, `V1FinancialConnectionsAccountRefreshedTransactionsEvent`, `V1FinancialConnectionsAccountSupportedPaymentMethodTypesUpdatedEvent`, `V1FinancialConnectionsAccountUpcomingAccountNumberExpiryEvent`, and `V1FinancialConnectionsAccountUpcomingDeactivationEvent` with related object `FinancialConnectionsAccount`
  * Add support for event notifications `V1IdentityVerificationSessionCanceledEvent`, `V1IdentityVerificationSessionCreatedEvent`, `V1IdentityVerificationSessionProcessingEvent`, `V1IdentityVerificationSessionRedactedEvent`, `V1IdentityVerificationSessionRequiresInputEvent`, and `V1IdentityVerificationSessionVerifiedEvent` with related object `IdentityVerificationSession`
  * Add support for event notifications `V1InvoiceCreatedEvent`, `V1InvoiceDeletedEvent`, `V1InvoiceFinalizationFailedEvent`, `V1InvoiceFinalizedEvent`, `V1InvoiceMarkedUncollectibleEvent`, `V1InvoiceOverdueEvent`, `V1InvoiceOverpaidEvent`, `V1InvoicePaidEvent`, `V1InvoicePaymentActionRequiredEvent`, `V1InvoicePaymentAttemptRequiredEvent`, `V1InvoicePaymentFailedEvent`, `V1InvoicePaymentSucceededEvent`, `V1InvoiceSentEvent`, `V1InvoiceUpcomingEvent`, `V1InvoiceUpdatedEvent`, `V1InvoiceVoidedEvent`, and `V1InvoiceWillBeDueEvent` with related object `Invoice`
  * Add support for event notification `V1InvoicePaymentPaidEvent` with related object `InvoicePayment`
  * Add support for event notifications `V1InvoiceitemCreatedEvent` and `V1InvoiceitemDeletedEvent` with related object `InvoiceItem`
  * Add support for event notifications `V1IssuingAuthorizationCreatedEvent`, `V1IssuingAuthorizationRequestEvent`, and `V1IssuingAuthorizationUpdatedEvent` with related object `IssuingAuthorization`
  * Add support for event notifications `V1IssuingCardCreatedEvent` and `V1IssuingCardUpdatedEvent` with related object `IssuingCard`
  * Add support for event notifications `V1IssuingCardholderCreatedEvent` and `V1IssuingCardholderUpdatedEvent` with related object `IssuingCardholder`
  * Add support for event notifications `V1IssuingDisputeClosedEvent`, `V1IssuingDisputeCreatedEvent`, `V1IssuingDisputeFundsReinstatedEvent`, `V1IssuingDisputeFundsRescindedEvent`, `V1IssuingDisputeSubmittedEvent`, and `V1IssuingDisputeUpdatedEvent` with related object `IssuingDispute`
  * Add support for event notifications `V1IssuingPersonalizationDesignActivatedEvent`, `V1IssuingPersonalizationDesignDeactivatedEvent`, `V1IssuingPersonalizationDesignRejectedEvent`, and `V1IssuingPersonalizationDesignUpdatedEvent` with related object `IssuingPersonalizationDesign`
  * Add support for event notifications `V1IssuingTokenCreatedEvent` and `V1IssuingTokenUpdatedEvent` with related object `IssuingToken`
  * Add support for event notifications `V1IssuingTransactionCreatedEvent`, `V1IssuingTransactionPurchaseDetailsReceiptUpdatedEvent`, and `V1IssuingTransactionUpdatedEvent` with related object `IssuingTransaction`
  * Add support for event notification `V1MandateUpdatedEvent` with related object `Mandate`
  * Add support for event notifications `V1PaymentIntentAmountCapturableUpdatedEvent`, `V1PaymentIntentCanceledEvent`, `V1PaymentIntentCreatedEvent`, `V1PaymentIntentPartiallyFundedEvent`, `V1PaymentIntentPaymentFailedEvent`, `V1PaymentIntentProcessingEvent`, `V1PaymentIntentRequiresActionEvent`, and `V1PaymentIntentSucceededEvent` with related object `PaymentIntent`
  * Add support for event notifications `V1PaymentLinkCreatedEvent` and `V1PaymentLinkUpdatedEvent` with related object `PaymentLink`
  * Add support for event notifications `V1PaymentMethodAttachedEvent`, `V1PaymentMethodAutomaticallyUpdatedEvent`, `V1PaymentMethodDetachedEvent`, and `V1PaymentMethodUpdatedEvent` with related object `PaymentMethod`
  * Add support for event notifications `V1PayoutCanceledEvent`, `V1PayoutCreatedEvent`, `V1PayoutFailedEvent`, `V1PayoutPaidEvent`, `V1PayoutReconciliationCompletedEvent`, and `V1PayoutUpdatedEvent` with related object `Payout`
  * Add support for event notifications `V1PersonCreatedEvent`, `V1PersonDeletedEvent`, and `V1PersonUpdatedEvent` with related object `Person`
  * Add support for event notifications `V1PlanCreatedEvent`, `V1PlanDeletedEvent`, and `V1PlanUpdatedEvent` with related object `Plan`
  * Add support for event notifications `V1PriceCreatedEvent`, `V1PriceDeletedEvent`, and `V1PriceUpdatedEvent` with related object `Price`
  * Add support for event notifications `V1ProductCreatedEvent`, `V1ProductDeletedEvent`, and `V1ProductUpdatedEvent` with related object `Product`
  * Add support for event notifications `V1PromotionCodeCreatedEvent` and `V1PromotionCodeUpdatedEvent` with related object `PromotionCode`
  * Add support for event notifications `V1QuoteAcceptedEvent`, `V1QuoteCanceledEvent`, `V1QuoteCreatedEvent`, and `V1QuoteFinalizedEvent` with related object `Quote`
  * Add support for event notifications `V1RadarEarlyFraudWarningCreatedEvent` and `V1RadarEarlyFraudWarningUpdatedEvent` with related object `RadarEarlyFraudWarning`
  * Add support for event notifications `V1ReviewClosedEvent` and `V1ReviewOpenedEvent` with related object `Review`
  * Add support for event notifications `V1SetupIntentCanceledEvent`, `V1SetupIntentCreatedEvent`, `V1SetupIntentRequiresActionEvent`, `V1SetupIntentSetupFailedEvent`, and `V1SetupIntentSucceededEvent` with related object `SetupIntent`
  * Add support for event notification `V1SigmaScheduledQueryRunCreatedEvent` with related object `SigmaScheduledQueryRun`
  * Add support for event notifications `V1SourceCanceledEvent`, `V1SourceChargeableEvent`, `V1SourceFailedEvent`, and `V1SourceRefundAttributesRequiredEvent` with related object `Source`
  * Add support for event notifications `V1SubscriptionScheduleAbortedEvent`, `V1SubscriptionScheduleCanceledEvent`, `V1SubscriptionScheduleCompletedEvent`, `V1SubscriptionScheduleCreatedEvent`, `V1SubscriptionScheduleExpiringEvent`, `V1SubscriptionScheduleReleasedEvent`, and `V1SubscriptionScheduleUpdatedEvent` with related object `SubscriptionSchedule`
  * Add support for event notification `V1TaxSettingsUpdatedEvent` with related object `TaxSettings`
  * Add support for event notifications `V1TaxRateCreatedEvent` and `V1TaxRateUpdatedEvent` with related object `TaxRate`
  * Add support for event notifications `V1TerminalReaderActionFailedEvent`, `V1TerminalReaderActionSucceededEvent`, and `V1TerminalReaderActionUpdatedEvent` with related object `TerminalReader`
  * Add support for event notifications `V1TestHelpersTestClockAdvancingEvent`, `V1TestHelpersTestClockCreatedEvent`, `V1TestHelpersTestClockDeletedEvent`, `V1TestHelpersTestClockInternalFailureEvent`, and `V1TestHelpersTestClockReadyEvent` with related object `TestHelpersTestClock`
  * Add support for event notifications `V1TopupCanceledEvent`, `V1TopupCreatedEvent`, `V1TopupFailedEvent`, `V1TopupReversedEvent`, and `V1TopupSucceededEvent` with related object `Topup`
  * Add support for event notifications `V1TransferCreatedEvent`, `V1TransferReversedEvent`, and `V1TransferUpdatedEvent` with related object `Transfer`
  * Add support for error codes `dispute_evidence_page_limit_exceeded`, `financial_connections_consent_locale_invalid`, `financial_connections_consent_locale_unsupported`, and `payment_evaluation_on_api_version_not_supported` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, `StripeError`, and `TerminalReaderActionApiError`
* [#2458](https://github.com/stripe/stripe-go/pull/2458) Update generated code <!-- .hark/changes/2026-09-30_stripe-openapi_b6a6300a.change.md -->
  * Release specs are identical.

## <a id="86-4-2"></a>86.4.2 - 2026-09-09
* [#2429](https://github.com/stripe/stripe-go/pull/2429) Validate that webhook secrets are non-empty <!-- .hark/changes/2026-09-09_xavdid_validate-webhook-secrets.change.md -->

## <a id="86-4-1"></a>86.4.1 - 2026-09-01
* [#2424](https://github.com/stripe/stripe-go/pull/2424) Harden API requestor code against malicious URLs <!-- .hark/changes/2026-08-31_xavdid_harden-api-requestor.change.md -->

## <a id="86-4-0"></a>86.4.0 - 2026-08-26
This release changes the pinned API version to `2026-08-26.dahlia`.

* [#2410](https://github.com/stripe/stripe-go/pull/2410) Add new `EventNotificationHandler` class for better thin event management <!-- .hark/changes/2026-08-19_xavdid_add-new-eventnotific.change.md -->
  - We've been putting a lot of time into rethinking the event handling experience in the SDKs. This new class is the culmination [of that effort](https://stripe.dev/blog/event-notification-handlers-thin-events).
  - They're designed for a tight coupling with both `StripeClient` and the fully-typed nature of [thin events](https://docs.stripe.com/event-destinations#thin-events). This delivers painless event destination upgrades, in-editor checks for common mistakes, and better code modularity.
  - Now that we've released [thin event notifications for v1 objects](https://docs.stripe.com/changelog#2026-08-26.dahlia), these new handlers are our recommended path for all integrations using thin event notifications.
  - See more detailed docs here: https://docs.stripe.com/webhooks/event-notification-handlers
* ⚠️ [#2417](https://github.com/stripe/stripe-go/pull/2417) Update generated code <!-- .hark/changes/2026-08-26_xavdid_update-generated-code.change.md -->
  * Add support for new resource `BillingFeedbackOption`
  * Add support for `Deactivate`, `Get`, `List`, `New`, and `Update` methods on resource `BillingFeedbackOption`
  * Add support for `PaymentMethodSettings` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `FeedbackOptions` on `BillingPortalConfigurationFeaturesSubscriptionCancelCancellationReasonParams` and `BillingPortalConfigurationFeaturesSubscriptionCancelCancellationReason`
  * Add support for `CustomerUpdate` on `BillingPortalSessionFlow`
  * Add support for new value `customer_update` on enum `BillingPortalSessionFlow.Type`
  * Add support for `FundingSourceGroup` on `ChargePaymentMethodDetailsCardWalletLink` and `ChargePaymentMethodDetailsLink`
  * Add support for `FundingTypesBlocked` on `CheckoutSessionPaymentMethodOptionsCardRestrictionsParams` and `CheckoutSessionPaymentMethodOptionsCardRestrictions`
  * Add support for `Metadata` on `ConfirmationToken`
  * Add support for `ActiveEntitlements` and `CustomerPortal` on `CustomerSessionComponentsParams` and `CustomerSessionComponents`
  * Add support for `Country` on `FinancialConnectionsSessionFilters`
  * Add support for `FrozenFields` on `InvoiceItem`
  * Add support for `Billie` on `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptions`, `SubscriptionPaymentSettingsPaymentMethodOptionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptions`
  * Add support for new value `billie` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * ⚠️ Remove support for `Cryptogram` on `PaymentAttemptRecordPaymentMethodDetailsCardThreeDSecure` and `PaymentRecordPaymentMethodDetailsCardThreeDSecure`
  * Add support for new value `touch_n_go` on enums `PaymentIntent.AllowedPaymentMethodTypes` and `SetupIntent.AllowedPaymentMethodTypes`
  * Add support for `ApplicationFeeAmount`, `ApplicationFeePercent`, `OnBehalfOf`, and `TransferData` on `PaymentLinkParams`
  * Add support for `FeedbackOption` on `SubscriptionCancelCancellationDetailsParams`, `SubscriptionCancellationDetailsParams`, and `SubscriptionCancellationDetails`
  * Add support for `Igic` on `TaxRegistrationCountryOptionsAtParams`, `TaxRegistrationCountryOptionsAt`, `TaxRegistrationCountryOptionsBeParams`, `TaxRegistrationCountryOptionsBe`, `TaxRegistrationCountryOptionsBgParams`, `TaxRegistrationCountryOptionsBg`, `TaxRegistrationCountryOptionsCyParams`, `TaxRegistrationCountryOptionsCy`, `TaxRegistrationCountryOptionsCzParams`, `TaxRegistrationCountryOptionsCz`, `TaxRegistrationCountryOptionsDeParams`, `TaxRegistrationCountryOptionsDe`, `TaxRegistrationCountryOptionsDkParams`, `TaxRegistrationCountryOptionsDk`, `TaxRegistrationCountryOptionsEeParams`, `TaxRegistrationCountryOptionsEe`, `TaxRegistrationCountryOptionsEsParams`, `TaxRegistrationCountryOptionsEs`, `TaxRegistrationCountryOptionsFiParams`, `TaxRegistrationCountryOptionsFi`, `TaxRegistrationCountryOptionsFrParams`, `TaxRegistrationCountryOptionsFr`, `TaxRegistrationCountryOptionsGrParams`, `TaxRegistrationCountryOptionsGr`, `TaxRegistrationCountryOptionsHrParams`, `TaxRegistrationCountryOptionsHr`, `TaxRegistrationCountryOptionsHuParams`, `TaxRegistrationCountryOptionsHu`, `TaxRegistrationCountryOptionsIeParams`, `TaxRegistrationCountryOptionsIe`, `TaxRegistrationCountryOptionsItParams`, `TaxRegistrationCountryOptionsIt`, `TaxRegistrationCountryOptionsLtParams`, `TaxRegistrationCountryOptionsLt`, `TaxRegistrationCountryOptionsLuParams`, `TaxRegistrationCountryOptionsLu`, `TaxRegistrationCountryOptionsLvParams`, `TaxRegistrationCountryOptionsLv`, `TaxRegistrationCountryOptionsMtParams`, `TaxRegistrationCountryOptionsMt`, `TaxRegistrationCountryOptionsNlParams`, `TaxRegistrationCountryOptionsNl`, `TaxRegistrationCountryOptionsPlParams`, `TaxRegistrationCountryOptionsPl`, `TaxRegistrationCountryOptionsPtParams`, `TaxRegistrationCountryOptionsPt`, `TaxRegistrationCountryOptionsRoParams`, `TaxRegistrationCountryOptionsRo`, `TaxRegistrationCountryOptionsSeParams`, `TaxRegistrationCountryOptionsSe`, `TaxRegistrationCountryOptionsSiParams`, `TaxRegistrationCountryOptionsSi`, `TaxRegistrationCountryOptionsSkParams`, and `TaxRegistrationCountryOptionsSk`
  * Add support for error codes `authentication_failure`, `capability_not_active`, `expired_payment_method`, `incorrect_postal_code`, `invalid_canceled_subscription_fields`, and `payment_method_restricted` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, `StripeError`, and `TerminalReaderActionApiError`

## <a id="86-3-0"></a>86.3.0 - 2026-08-10
* [#2399](https://github.com/stripe/stripe-go/pull/2399) add/adjust event parsing helpers <!-- .hark/changes/2026-08-07_xavdid_add-adjust-event.change.md -->
  - Added methods that return their respective `Event`/`EventNotification` structs without verifying authenticity. Use them when you've previously verified an event (e.g. you verified, put the event in a queue, and are now processing). Supports events from [AWS EventBridge](https://docs.stripe.com/event-destinations/eventbridge) and [Azure Event Grid](https://docs.stripe.com/event-destinations/eventgrid) natively.
    - `stripe.ConstructEventWithoutVerification(payload, opts ...WebhookOption)`
    - `Client.ConstructEventWithoutVerification(payload, opts ...WebhookOption)`
    - `Client.ParseEventNotificationWithoutVerification(payload)`

## <a id="86-2-0"></a>86.2.0 - 2026-07-29
This release changes the pinned API version to `2026-07-29.dahlia`.

* [#2400](https://github.com/stripe/stripe-go/pull/2400) Update generated code <!-- .hark/changes/2026-07-29_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `FinancialConnectionsAuthorization`
  * Add support for `Unreject` method on resource `Account`
  * Add support for `List` method on resource `PaymentRecord`
  * Add support for new values `mass_transit_parking_tax` and `parking_tax` on enums `TaxCalculationLineItemTaxBreakdownTaxRateDetails.TaxType`, `TaxCalculationShippingCostTaxBreakdownTaxRateDetails.TaxType`, `TaxCalculationTaxBreakdownTaxRateDetails.TaxType`, `TaxRate.TaxType`, and `TaxTransactionShippingCostTaxBreakdownTaxRateDetails.TaxType`
  * Add support for new value `chaps` on enums `FundingInstructionsBankTransferFinancialAddress.SupportedNetworks` and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddress.SupportedNetworks`
  * Add support for `SmartDisputesManagement` on `AccountSessionComponentsDisputesListFeaturesParams`, `AccountSessionComponentsDisputesListFeatures`, `AccountSessionComponentsPaymentDetailsFeaturesParams`, `AccountSessionComponentsPaymentDetailsFeatures`, `AccountSessionComponentsPaymentDisputesFeaturesParams`, `AccountSessionComponentsPaymentDisputesFeatures`, `AccountSessionComponentsPaymentsFeaturesParams`, and `AccountSessionComponentsPaymentsFeatures`
  * Add support for `AdministrativeAddress` and `PrincipalPlaceOfBusiness` on `AccountCompanyParams`, `AccountCompany`, and `TokenAccountCompanyParams`
  * Add support for `SEPADebitPayments` on `AccountSettingsParams`
  * Remove support for `ProofOfRegistration` on `AccountDocumentsParams`.  This field was limited-use and is being deprecated.
  * Add support for `PayoutsAction` on `AccountRejectParams`
  * Add support for new value `data_share_only` on enums `ChargePaymentMethodDetailsCardThreeDSecure.Result`, `PaymentAttemptRecordPaymentMethodDetailsCardThreeDSecure.Result`, `PaymentRecordPaymentMethodDetailsCardThreeDSecure.Result`, and `SetupAttemptPaymentMethodDetailsCardThreeDSecure.Result`
  * Remove support for `DynamicTaxRates` on `CheckoutSessionLineItemParams`.  This field is limited-use and is being deprecated.
  * Add support for `SetupFutureUsage` on `CheckoutSessionPaymentMethodOptionsPaycoParams`, `CheckoutSessionPaymentMethodOptionsPayco`, `CheckoutSessionPaymentMethodOptionsSamsungPayParams`, `CheckoutSessionPaymentMethodOptionsSamsungPay`, `PaymentIntentConfirmPaymentMethodOptionsPaycoParams`, `PaymentIntentConfirmPaymentMethodOptionsSamsungPayParams`, `PaymentIntentPaymentMethodOptionsPaycoParams`, `PaymentIntentPaymentMethodOptionsPayco`, `PaymentIntentPaymentMethodOptionsSamsungPayParams`, `PaymentIntentPaymentMethodOptionsSamsungPay`, and `PaymentLinkPaymentIntentDataParams`
  * Add support for new value `ic_nif` on enums `CheckoutSessionCustomerDetailsTaxIds.Type`, `TaxCalculationCustomerDetailsTaxId.Type`, `TaxId.Type`, and `TaxTransactionCustomerDetailsTaxId.Type`
  * Add support for new values `bnp_paribas`, `citibank`, and `mbsb_bank` on enums `ConfirmationTokenPaymentMethodPreviewFpx.Bank`, `PaymentAttemptRecordPaymentMethodDetailsFpx.Bank`, and `PaymentRecordPaymentMethodDetailsFpx.Bank`
  * Add support for `Network` on `DisputePaymentMethodDetailsCard`
  * Add support for new values `financial_connections.account.expected_deactivation_date_updated`, `financial_connections.account.supported_payment_method_types_updated`, `financial_connections.account.upcoming_deactivation`, `financial_connections.authorization.expected_deactivation_date_updated`, and `financial_connections.authorization.upcoming_deactivation` on enum `Event.Type`
  * Add support for `Limits` and `ManualEntry` on `FinancialConnectionsSessionParams` and `FinancialConnectionsSession`
  * Add support for `RequirePaymentMethodSupport` on `FinancialConnectionsSessionFiltersParams` and `FinancialConnectionsSessionFilters`
  * Add support for `BankAccountToken` on `FinancialConnectionsSession`
  * Add support for `Metadata` on `InvoiceCreatePreviewSubscriptionDetailsParams`
  * Add support for new values `alipay` and `mb_way` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for new value `stripe_internal_error` on enum `IssuingAuthorizationRequestHistory.Reason`
  * Add support for `BusinessName` on `IssuingCardShippingParams` and `IssuingCardShipping`
  * Add support for new value `correos` on enum `IssuingCardShipping.Carrier`
  * Add support for `AllowedPaymentMethodTypes` on `PaymentIntentConfirmParams`, `PaymentIntentParams`, `PaymentIntent`, `SetupIntentConfirmParams`, `SetupIntentParams`, and `SetupIntent`
  * Add support for `Referrer` on `PaymentIntentConfirmRadarOptionsParams` and `PaymentIntentRadarOptionsParams`
  * Add support for `ConsentCollection` and `ShippingOptions` on `PaymentLinkParams`
  * Add support for `CustomFields`, `Description`, and `Footer` on `QuoteInvoiceSettingsParams`, `QuoteInvoiceSettings`, `SubscriptionScheduleDefaultSettingsInvoiceSettingsParams`, `SubscriptionScheduleDefaultSettingsInvoiceSettings`, `SubscriptionSchedulePhaseInvoiceSettingsParams`, and `SubscriptionSchedulePhaseInvoiceSettings`
  * Add support for `CustomerAccount` and `Customer` on `Refund`
  * Add support for `PaymentMethod` on `Refund` and `Topup`
  * Add support for `Trial` on `SubscriptionSchedulePhase`
  * Add support for `MassTransitParkingTax` and `ParkingTax` on `TaxRegistrationCountryOptionsUsParams` and `TaxRegistrationCountryOptionsUs`
  * Add support for new values `mass_transit_parking_tax` and `parking_tax` on enum `TaxRegistrationCountryOptionsUs.Type`
  * Add support for `InitiatedBy` and `PaymentMethodOptions` on `Topup`
  * Add support for `AdditionalAddresses` on `V2CoreAccountIdentityBusinessDetailsParams`, `V2CoreAccountIdentityBusinessDetails`, and `V2CoreAccountTokenIdentityBusinessDetailsParams`
  * Add support for snapshot events `EventTypeFinancialConnectionsAccountExpectedDeactivationDateUpdated`, `EventTypeFinancialConnectionsAccountSupportedPaymentMethodTypesUpdated`, and `EventTypeFinancialConnectionsAccountUpcomingDeactivation` with resource `FinancialConnectionsAccount`
  * Add support for snapshot events `EventTypeFinancialConnectionsAuthorizationExpectedDeactivationDateUpdated` and `EventTypeFinancialConnectionsAuthorizationUpcomingDeactivation` with resource `FinancialConnectionsAuthorization`

## <a id="86-1-1"></a>86.1.1 - 2026-07-15
* [#2385](https://github.com/stripe/stripe-go/pull/2385) Make Error fields generated <!-- .hark/changes/2026-07-10_xavdid_make-error-fields.change.md -->
* [#2389](https://github.com/stripe/stripe-go/pull/2389) Replace source hash with Telemetry UUID <!-- .hark/changes/2026-07-16_xavdid_replace-source-hash.change.md -->

## <a id="86-1-0"></a>86.1.0 - 2026-06-24
This release changes the pinned API version to `2026-06-24.dahlia`.

* ⚠️ [#2362](https://github.com/stripe/stripe-go/pull/2362) Update generated code <!-- .hark/changes/2026-06-24_stripe-openapi_update-generated-code.change.md -->
  * Add support for `ReleaseDetails` on `ReserveHold`
  * Add support for new value `tax_fund` on enum `BalanceTransaction.Type`
  * Add support for `BuyerID` on `ChargePaymentMethodDetailsBizum`, `ConfirmationTokenPaymentMethodPreviewBizum`, `ConfirmationTokenPaymentMethodPreviewBlik`, `PaymentAttemptRecordPaymentMethodDetailsBizum`, `PaymentMethodBizum`, `PaymentMethodBlik`, and `PaymentRecordPaymentMethodDetailsBizum`
  * Add support for `TransactionLinkID` on `ChargePaymentMethodDetailsCard`
  * Add support for new value `sui` on enums `ChargePaymentMethodDetailsCrypto.Network`, `PaymentAttemptRecordPaymentMethodDetailsCrypto.Network`, and `PaymentRecordPaymentMethodDetailsCrypto.Network`
  * Add support for new value `usdsui` on enums `ChargePaymentMethodDetailsCrypto.TokenCurrency`, `PaymentAttemptRecordPaymentMethodDetailsCrypto.TokenCurrency`, and `PaymentRecordPaymentMethodDetailsCrypto.TokenCurrency`
  * Add support for `Fingerprint` on `ChargePaymentMethodDetailsPix`, `ConfirmationTokenPaymentMethodPreviewPix`, `PaymentMethodPix`, and `SetupAttemptPaymentMethodDetailsPix`
  * Add support for `Sunbit` on `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptionsParams`, and `PaymentIntentPaymentMethodOptions`
  * Add support for `BillingCycleAnchorConfig` on `CheckoutSessionSubscriptionDataParams`
  * Add support for `WeChatPay` on `CheckoutSessionPaymentMethodOptions`
  * Add support for `MastercardCompliance` on `DisputeEvidenceDetailsEnhancedEligibility`, `DisputeEvidenceEnhancedEvidenceParams`, and `DisputeEvidenceEnhancedEvidence`
  * Add support for new value `mastercard_compliance` on enum `Dispute.EnhancedEligibilityTypes`
  * Add support for `StatusDetails` on `FinancialConnectionsAccount`
  * Add support for new value `validated` on enum `IdentityVerificationSessionRedaction.Status`
  * Add support for new value `satispay` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * ⚠️ Remove support for `StoredCredentialUsage` on `PaymentAttemptRecordPaymentMethodDetailsCard` and `PaymentRecordPaymentMethodDetailsCard`
  * Add support for `SetupFutureUsage` on `PaymentIntentConfirmPaymentMethodOptionsSatispayParams`, `PaymentIntentPaymentMethodOptionsSatispayParams`, and `PaymentIntentPaymentMethodOptionsSatispay`
  * Add support for `Satispay` on `SetupAttemptPaymentMethodDetails`
  * Add support for `CustomFields`, `Description`, and `Footer` on `SubscriptionInvoiceSettingsParams` and `SubscriptionInvoiceSettings`
  * Add support for `PaymentMethodOptions` and `PaymentMethod` on `TopupParams`
  * Add support for `Mode` on `V2CommerceProductCatalogImport`
  * Add support for new value `promotion` on enum `V2CommerceProductCatalogImport.FeedType`
  * Add support for `SunbitPayments` on `V2CoreAccountConfigurationMerchantCapabilitiesParams` and `V2CoreAccountConfigurationMerchantCapabilities`
  * Add support for `CryptoMoneyManager` and `MoneyManager` on `V2CoreAccountIdentityAttestationsTermsOfServiceParams`
  * ⚠️ Remove support for `CryptoStorer` and `Storer` on `V2CoreAccountIdentityAttestationsTermsOfServiceParams`
  * Add support for new value `sunbit_payments` on enum `EventsV2CoreAccountIncludingConfigurationMerchantCapabilityStatusUpdatedEvent.UpdatedCapability`
  * Add support for error codes `anomalous_money_movement_request`, `failed_tax_calculation`, `financial_account_balance_does_not_support_currency`, `financial_account_capability_not_enabled`, and `financial_account_capability_restricted` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, `StripeError`, and `TerminalReaderActionApiError`

## <a id="86-0-0"></a>86.0.0 - 2026-06-05
This release **doesn't** change the pinned API version; it still uses `2026-05-27.dahlia`.

We're doing an out-of-band-major to update a field type that changed. If you're not using `tax_details`, this is a no-op release when compared with the last one. If you _are_ using `tax_details` its type has changed slightly and you'll have to update your code when upgrading.

* [#2367](https://github.com/stripe/stripe-go/pull/2367) Remove `Limit`, `StartingAfter`, and `EndingBefore` fields for `List` methods that do not accept those fields <!-- .hark/changes/2026-06-02_mbroshi_remove-limit-startingafte.change.md -->
  - Fixes a bug where `Limit`, `StartingAfter`, and `EndingBefore` were embedded in `CapabilityListParams` and `ReportingReportTypeListParams` even though they are not valid parameters and would have always resulted in a 400 from the Stripe API if set. If you were including them before in either of those 2 structs, you can safely remove them.
* [#2370](https://github.com/stripe/stripe-go/pull/2370) Add "source" field to user-agent header <!-- .hark/changes/2026-06-04_xavdid_add-source-field.change.md -->
* ⚠️ [#2375](https://github.com/stripe/stripe-go/pull/2375) Make `tax_rate.tax_details` expandable <!-- .hark/changes/2026-06-05_xavdid_make-taxrate-taxdetails.change.md -->

## <a id="85-2-0"></a>85.2.0 - 2026-05-27
This release changes the pinned API version to `2026-05-27.dahlia`.

* [#2357](https://github.com/stripe/stripe-go/pull/2357) Emit warning when `stripe-notify` header is present in response <!-- .hark/changes/2026-05-22_xavdid_emit-warning-stripe.change.md -->
* ⚠️ [#2359](https://github.com/stripe/stripe-go/pull/2359) Update generated code <!-- .hark/changes/2026-05-27_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `V2CommerceProductCatalogImport`
  * Add support for `Get` and `New` methods on resource `V2CommerceProductCatalogImport`
  * Add support for `BizumPayments` and `ScalapayPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `AutomaticTransferRulesByCurrency` on `BalanceSettingsPaymentsPayoutsParams` and `BalanceSettingsPaymentsPayouts`
  * Add support for `StartOfDay` on `BalanceSettingsPaymentsSettlementTimingParams` and `BalanceSettingsPaymentsSettlementTiming`
  * Add support for `Description` on `ChargeTransferDataParams`, `PaymentIntentTransferDataParams`, and `PaymentIntentTransferData`
  * Add support for `Bizum` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentAttemptRecordPaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `PaymentRecordPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodDataParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
  * Add support for `Scalapay` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentAttemptRecordPaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `PaymentRecordPaymentMethodDetails`, `RefundDestinationDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `Mandate` on `ChargePaymentMethodDetailsTwint`, `PaymentAttemptRecordPaymentMethodDetailsTwint`, and `PaymentRecordPaymentMethodDetailsTwint`
  * Change type of `CheckoutSessionPaymentMethodOptionsTwintParams.SetupFutureUsage`, `PaymentIntentConfirmPaymentMethodOptionsTwintParams.SetupFutureUsage`, and `PaymentIntentPaymentMethodOptionsTwintParams.SetupFutureUsage` from `literal('none')` to `enum('none'|'off_session')`
  * ⚠️ Change type of `CheckoutSessionPaymentMethodOptionsTwint.SetupFutureUsage` and `PaymentIntentPaymentMethodOptionsTwint.SetupFutureUsage` from `literal('none')` to `enum('none'|'off_session')`
  * Add support for new values `bizum` and `scalapay` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Add support for `CreditedItems` on `InvoiceItemProrationDetails`
  * Add support for `Discountable` on `InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParams`, `SubscriptionAddInvoiceItemParams`, `SubscriptionSchedulePhaseAddInvoiceItemParams`, and `SubscriptionSchedulePhaseAddInvoiceItem`
  * Add support for `BillingSchedules` on `InvoiceCreatePreviewSubscriptionDetailsParams`, `SubscriptionParams`, and `Subscription`
  * Add support for `AmountPaidOffStripe` on `Invoice`
  * Add support for new value `twint` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `TWINT` on `MandatePaymentMethodDetails` and `SetupAttemptPaymentMethodDetails`
  * Add support for `Metadata` on `PaymentIntentTransferDataParams`, `PaymentIntentTransferData`, and `SubscriptionPendingUpdate`
  * Add support for `PaymentData` on `PaymentIntentTransferDataParams` and `PaymentIntentTransferData`
  * Add support for new values `bizum` and `scalapay` on enums `PaymentIntent.ExcludedPaymentMethodTypes` and `SetupIntent.ExcludedPaymentMethodTypes`
  * Add support for `BLIKAuthorize` on `PaymentIntentNextAction` and `SetupIntentNextAction`
  * Add support for `PaymentMethodOptions` on `PaymentLinkParams` and `PaymentLink`
  * Add support for new value `bizum` on enum `PaymentLink.PaymentMethodTypes`
  * Add support for `Active` on `PaymentMethodConfigurationListParams`
  * Add support for `BilledUntil` on `SubscriptionItem`
  * Add support for `Discount` and `Discounts` on `SubscriptionPendingUpdate`
  * Add support for `VerifoneM425`, `VerifoneP630`, `VerifoneUx700`, and `VerifoneV660p` on `TerminalConfigurationParams` and `TerminalConfiguration`
  * Add support for `APIError` and `PrintContent` on `TerminalReaderAction`
  * Add support for new value `print_content` on enum `TerminalReaderAction.Type`
  * Add support for new values `simulated_verifone_m425`, `simulated_verifone_p630`, `simulated_verifone_ux700`, `simulated_verifone_v660p`, `verifone_m425`, `verifone_p630`, `verifone_ux700`, and `verifone_v660p` on enum `TerminalReader.DeviceType`
  * Add support for `Customer` on `TestHelpersTestClockParams`
  * Add support for `Signer` on `V2CoreAccountIdentityBusinessDetailsDocumentsProofOfRegistrationParams`, `V2CoreAccountIdentityBusinessDetailsDocumentsProofOfRegistration`, `V2CoreAccountIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipParams`, `V2CoreAccountIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnership`, `V2CoreAccountTokenIdentityBusinessDetailsDocumentsProofOfRegistrationParams`, and `V2CoreAccountTokenIdentityBusinessDetailsDocumentsProofOfUltimateBeneficialOwnershipParams`
  * Add support for `AzureEventGrid` on `V2CoreEventDestinationParams` and `V2CoreEventDestination`
  * Add support for new value `no_azure_partner_topic_exists` on enum `V2CoreEventDestinationStatusDetailsDisabled.Reason`
  * Add support for new value `azure_event_grid` on enum `V2CoreEventDestination.Type`
  * Add support for new value `meter_event_value_too_many_digits` on enums `EventsV1BillingMeterErrorReportTriggeredEventReasonErrorType.Code` and `EventsV1BillingMeterNoMeterFoundEventReasonErrorType.Code`
  * Add support for event notifications `V2CommerceProductCatalogImportsFailedEvent`, `V2CommerceProductCatalogImportsProcessingEvent`, `V2CommerceProductCatalogImportsSucceededEvent`, and `V2CommerceProductCatalogImportsSucceededWithErrorsEvent` with related object `V2CommerceProductCatalogImport`
  * Add support for error codes `payment_method_microdeposit_processing_error` and `siret_invalid` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`

## <a id="85-1-0"></a>85.1.0 - 2026-04-23
This release changes the pinned API version to `2026-04-22.dahlia`.

* ⚠️ [#2341](https://github.com/stripe/stripe-go/pull/2341) Update generated code <!-- .hark/changes/2026-04-23_stripe-openapi_update-generated-code.change.md -->
  * Add support for `BalanceReport` and `PayoutReconciliationReport` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `AppDistribution` and `SunbitPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for new values `fee_credit_funding`, `inbound_transfer_reversal`, and `inbound_transfer` on enum `BalanceTransaction.Type`
  * Add support for `Sunbit` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentAttemptRecordPaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `PaymentRecordPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for new values `phantom_cash` and `usdt` on enums `ChargePaymentMethodDetailsCrypto.TokenCurrency`, `PaymentAttemptRecordPaymentMethodDetailsCrypto.TokenCurrency`, and `PaymentRecordPaymentMethodDetailsCrypto.TokenCurrency`
  * Add support for `Location` and `Reader` on `ChargePaymentMethodDetailsKlarna`, `PaymentAttemptRecordPaymentMethodDetailsKlarna`, and `PaymentRecordPaymentMethodDetailsKlarna`
  * Add support for `Mandate` on `ChargePaymentMethodDetailsPix`, `PaymentAttemptRecordPaymentMethodDetailsPix`, and `PaymentRecordPaymentMethodDetailsPix`
  * Add support for `ManagedPayments` on `CheckoutSessionParams`, `CheckoutSession`, `PaymentIntent`, `PaymentLinkParams`, `PaymentLink`, `SetupIntent`, and `Subscription`
  * Add support for `MandateOptions` on `CheckoutSessionPaymentMethodOptionsPixParams`, `CheckoutSessionPaymentMethodOptionsPix`, `PaymentIntentConfirmPaymentMethodOptionsPixParams`, `PaymentIntentPaymentMethodOptionsPixParams`, and `PaymentIntentPaymentMethodOptionsPix`
  * Change type of `CheckoutSessionPaymentMethodOptionsPixParams.SetupFutureUsage`, `PaymentIntentConfirmPaymentMethodOptionsPixParams.SetupFutureUsage`, and `PaymentIntentPaymentMethodOptionsPixParams.SetupFutureUsage` from `literal('none')` to `enum('none'|'off_session')`
  * Add support for new values `fo_vat`, `gi_tin`, `it_cf`, and `py_ruc` on enums `CheckoutSessionCustomerDetailsTaxIds.Type`, `TaxCalculationCustomerDetailsTaxId.Type`, `TaxId.Type`, and `TaxTransactionCustomerDetailsTaxId.Type`
  * ⚠️ Change type of `CheckoutSessionPaymentMethodOptionsPix.SetupFutureUsage` and `PaymentIntentPaymentMethodOptionsPix.SetupFutureUsage` from `literal('none')` to `enum('none'|'off_session')`
  * Add support for new value `sunbit` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Add support for `Pix` on `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptions`, `MandatePaymentMethodDetails`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptions`, `SubscriptionPaymentSettingsPaymentMethodOptionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptions`
  * Add support for `Upi` on `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptions`, `SubscriptionPaymentSettingsPaymentMethodOptionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptions`
  * Add support for new values `pix` and `upi` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `CardPresence` on `IssuingAuthorization`
  * Add support for `AllowedCardPresences` and `BlockedCardPresences` on `IssuingCardSpendingControlsParams`, `IssuingCardSpendingControls`, `IssuingCardholderSpendingControlsParams`, and `IssuingCardholderSpendingControls`
  * Add support for new value `fulfillment_error` on enum `IssuingCard.CancellationReason`
  * Add support for new value `fulfillment_error` on enum `IssuingCard.ReplacementReason`
  * Add support for `Amount` and `Currency` on `MandateMultiUse`
  * Add support for `AmountToConfirm` on `PaymentIntentConfirmParams`
  * Add support for new value `sunbit` on enums `PaymentIntent.ExcludedPaymentMethodTypes` and `SetupIntent.ExcludedPaymentMethodTypes`
  * Add support for `KlarnaDisplayQRCode` on `PaymentIntentNextAction`
  * Add support for new value `sunbit` on enum `PaymentLink.PaymentMethodTypes`
  * Add support for new values `low`, `not_assessed`, and `unknown` on enum `RadarPaymentEvaluationSignalsFraudulentPayment.RiskLevel`
  * Add support for new value `account` on enum `RadarValueList.ItemType`
  * Add support for `MOTO` on `SetupAttemptPaymentMethodDetailsCard`
  * Add support for `PixDisplayQRCode` on `SetupIntentNextAction`
  * Add support for error codes `action_blocked` and `approval_required` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`

## <a id="85-0-1"></a>85.0.1 - 2026-04-07
* [#2338](https://github.com/stripe/stripe-go/pull/2338) Add test coverage for 2D slice form encoding <!-- .hark/changes/2026-04-01_jar_add-test-coverage.change.md -->
* [#2342](https://github.com/stripe/stripe-go/pull/2342) Add SetupIntent next action type constant for UPI <!-- .hark/changes/2026-04-07_mbroshi_add-setupintent-next.change.md -->
  - Added `SetupIntentNextActionTypeUpiHandleRedirectOrDisplayQRCode` constant for the `upi_handle_redirect_or_display_qr_code` next action type.

## <a id="85-0-0"></a>85.0.0 - 2026-03-25
This release changes the pinned API version to `2026-03-25.dahlia`.

This release contains breaking changes (prefixed with ⚠️ below). There's also a [detailed migration guide](https://github.com/stripe/stripe-go/wiki/Migration-guide-for-v85) to simplify your upgrade process.

Please review details for the breaking changes and alternatives in the [Stripe API changelog](https://docs.stripe.com/changelog/dahlia) before upgrading.

* ⚠️ [#2260](https://github.com/stripe/stripe-go/pull/2260) Fix typo in V2RawError struct field name <!-- .hark/changes/2026-03-16_mbroshi_fix-typo-v2rawerror.change.md -->
  - Fixes misspelling in `V2RawError.UserMesage` -->  `V2RawError.UserMessage`
* ⚠️ [#2179](https://github.com/stripe/stripe-go/pull/2179) [Breaking] Update `List` and `Search` methods with `stripe.Client` to return a `struct` <!-- .hark/changes/2026-03-18_mbroshi_breaking-update-list.change.md -->
  - `List` and `Search` methods using `stripe.Client` now return a `struct` instead of `Seq2`. This is a backwards incompatible change, and you will need to add an additional call to `.All(ctx)` in your `for` loop. E.g.

  ```diff
  -for c, err := range sc.V1Customers.List(ctx, nil) {
  +for c, err := range sc.V1Customers.List(ctx, nil).All(ctx) {
  	// handle err
  	// do something
  }
  ```
  - For manual pagination use cases, you can access the API call's `error` by calling `list.Err()`, a page's data using `list.Data()`, and its metadata by calling `list.Meta()`.
* ⚠️ [#2301](https://github.com/stripe/stripe-go/pull/2301) Make unmarshalJSONVerbose unexported and context-aware <!-- .hark/changes/2026-03-18_mbroshi_make-unmarshaljso-unexported.change.md -->
  - Unexported `BackendImplementation.UnmarshalJSONVerbose` (now `unmarshalJSONVerbose`) and added a `context.Context` parameter for proper context propagation in error logging.
* ⚠️ [#2309](https://github.com/stripe/stripe-go/pull/2309) Drop support for Go < 1.22 <!-- .hark/changes/2026-03-18_xavdid_drop-support-go.change.md -->
* ⚠️ [#2310](https://github.com/stripe/stripe-go/pull/2310) Regenerate with decimal_string enabled for v2 APIs <!-- .hark/changes/2026-03-20_jar_regenerate-decimalstrin-enabled.change.md -->
  - V2 API decimal fields changed type from `string` to `float64` with `json:",string"` and `form:",high_precision"` struct tags. Code that passes these fields as `string` will need to use `float64` instead. Affected fields:
    - **V2CoreAccountIdentityIndividualRelationship**: `PercentOwnership`
    - **V2CoreAccountPersonRelationship**: `PercentOwnership`
    - Params: `V2CoreAccountIdentityIndividualRelationshipParams`, `V2CoreAccountCreateIdentityIndividualRelationshipParams`, `V2CoreAccountUpdateIdentityIndividualRelationshipParams`, `V2CoreAccountTokenIdentityIndividualRelationshipParams`, `V2CoreAccountTokenCreateIdentityIndividualRelationshipParams`, `V2CoreAccountsPersonRelationshipParams`, `V2CoreAccountsPersonCreateRelationshipParams`, `V2CoreAccountsPersonUpdateRelationshipParams`, `V2CoreAccountsPersonTokenRelationshipParams`, `V2CoreAccountsPersonTokenCreateRelationshipParams`
* [#2322](https://github.com/stripe/stripe-go/pull/2322) Add `UnsetFields` for clearing field values in v1 and v2 API requests <!-- .hark/changes/2026-03-24_jar_add-unsetfields-clearing.change.md -->
  - Added `UnsetFields` field and `AddUnsetField` method to `Params` for explicitly clearing field values in API requests. For v2 JSON requests, listed fields are sent as `"field": null`. For v1 form requests, listed fields are sent as `field=` (empty string).
  - Nested params structs with emptyable fields carry their own `UnsetFields` slice, enabling clearing of nested fields (e.g. `params.CancellationDetails.AddUnsetField(...)`).
  - Generated `UnsetField` string enum types provide type-safe constants for each clearable field (e.g. `SubscriptionUpdateParamsUnsetFieldDescription`).
* ⚠️ [#2324](https://github.com/stripe/stripe-go/pull/2324) Fix MinimumBalanceByCurrency map value type to support clearing <!-- .hark/changes/2026-03-24_jar_fix-minimumbalan-map.change.md -->
  * `MinimumBalanceByCurrency` changed from `map[string]int64` to `map[string]*int64` on `BalanceSettingsPaymentsPayoutsParams` and `BalanceSettingsUpdatePaymentsPayoutsParams`. This field now supports clearing a value in the map by assigning null to the map key.
* [#2263](https://github.com/stripe/stripe-go/pull/2263) Add helpers in preparation for BatchJobs public preview support <!-- .hark/changes/2026-03-24_mbroshi_add-helpers-preparation.change.md -->
* ⚠️ [#2320](https://github.com/stripe/stripe-go/pull/2320) Throw an error when using the wrong webhook parsing method <!-- .hark/changes/2026-03-24_xavdid_throw-error-using.change.md -->

### ⚠️ Breaking changes due to changes in the Stripe API
* ⚠️ Generated changes from [#2333](https://github.com/stripe/stripe-go/pull/2333), [#2326](https://github.com/stripe/stripe-go/pull/2326), [#2323](https://github.com/stripe/stripe-go/pull/2323), [#2286](https://github.com/stripe/stripe-go/pull/2286) <!-- .hark/changes/2026-03-25_unknown_generated-changes-2333.change.md -->
  * Add support for `UpiPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `Upi` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `MandatePaymentMethodDetails`, `PaymentAttemptRecordPaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `PaymentRecordPaymentMethodDetails`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodDataParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
  * Add support for new value `tempo` on enums `ChargePaymentMethodDetailsCrypto.Network`, `PaymentAttemptRecordPaymentMethodDetailsCrypto.Network`, and `PaymentRecordPaymentMethodDetailsCrypto.Network`
  * Add support for `IntegrationIdentifier` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `Crypto` on `CheckoutSessionPaymentMethodOptionsParams`
  * Add support for `PendingInvoiceItemInterval` on `CheckoutSessionSubscriptionDataParams`
  * Add support for new values `elements`, `embedded_page`, `form`, and `hosted_page` on enum `CheckoutSession.UIMode`
  * Add support for new value `marine_carbon_removal` on enum `ClimateSupplier.RemovalPathway`
  * Add support for new value `upi` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Add support for `Metadata` on `CreditNoteLineItem`, `CreditNoteLineParams`, `CreditNotePreviewLineParams`, and `CreditNotePreviewLinesLineParams`
  * Add support for `QuantityDecimal` on `InvoiceAddLinesLineParams`, `InvoiceCreatePreviewInvoiceItemParams`, `InvoiceItemParams`, `InvoiceItem`, `InvoiceLineItemParams`, `InvoiceLineItem`, and `InvoiceUpdateLinesLineParams`
  * ⚠️ Add support for `Level` on `IssuingAuthorizationRiskAssessmentCardTestingRiskParams` and `IssuingAuthorizationRiskAssessmentMerchantDisputeRiskParams`
  * ⚠️ Remove support for `RiskLevel` on `IssuingAuthorizationRiskAssessmentCardTestingRiskParams` and `IssuingAuthorizationRiskAssessmentMerchantDisputeRiskParams`
  * Add support for `LifecycleControls` on `IssuingCardParams` and `IssuingCard`
  * Add support for `Cryptogram`, `ElectronicCommerceIndicator`, `ExemptionIndicatorApplied`, and `ExemptionIndicator` on `PaymentAttemptRecordPaymentMethodDetailsCardThreeDSecure` and `PaymentRecordPaymentMethodDetailsCardThreeDSecure`
  * Add support for new value `upi` on enums `PaymentIntent.ExcludedPaymentMethodTypes` and `SetupIntent.ExcludedPaymentMethodTypes`
  * Add support for `UpiHandleRedirectOrDisplayQRCode` on `PaymentIntentNextAction` and `SetupIntentNextAction`
  * Add support for new value `upi` on enum `PaymentLink.PaymentMethodTypes`
  * Add support for `RecommendedAction` and `Signals` on `RadarPaymentEvaluation`
  * ⚠️ Remove support for `Insights` on `RadarPaymentEvaluation`
  * Add support for new value `crypto_fingerprint` on enum `RadarValueList.ItemType`
  * Add support for new value `canceled_by_retention_policy` on enum `SubscriptionCancellationDetails.Reason`
  * ⚠️ Change type of `V2CoreEventDestination.EventsFrom` from `enum('other_accounts'|'self')` to `string`
  * Add support for error code `service_period_coupon_with_metered_tiered_item_unsupported` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`

## <a id="84-4-1"></a>84.4.1 - 2026-03-06
* [#2285](https://github.com/stripe/stripe-go/pull/2285) Add agent information to UserAgent <!-- .hark/changes/2026-03-03_xavdid_add-agent-information.change.md -->
* [#2288](https://github.com/stripe/stripe-go/pull/2288) Add Stripe-Request-Trigger header <!-- .hark/changes/2026-03-05_xavdid_add-stripe-request.change.md -->

## <a id="84-4-0"></a>84.4.0 - 2026-02-25
This release changes the pinned API version to `2026-02-25.clover`.

* [#2277](https://github.com/stripe/stripe-go/pull/2277) Update generated code <!-- .hark/changes/2026-02-23_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resources `ReserveHold`, `ReservePlan`, and `ReserveRelease`
  * Add support for `Location` and `Reader` on `ChargePaymentMethodDetailsCardPresent`, `ChargePaymentMethodDetailsInteracPresent`, `ConfirmationTokenPaymentMethodPreviewCardGeneratedFromPaymentMethodDetailsCardPresent`, `PaymentAttemptRecordPaymentMethodDetailsCardPresent`, `PaymentAttemptRecordPaymentMethodDetailsInteracPresent`, `PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresent`, `PaymentRecordPaymentMethodDetailsCardPresent`, and `PaymentRecordPaymentMethodDetailsInteracPresent`
  * Add support for new value `lk_vat` on enums `CheckoutSessionCustomerDetailsTaxIds.Type`, `TaxCalculationCustomerDetailsTaxId.Type`, `TaxId.Type`, and `TaxTransactionCustomerDetailsTaxId.Type`
  * Add support for new values `reserve.hold.created`, `reserve.hold.updated`, `reserve.plan.created`, `reserve.plan.disabled`, `reserve.plan.expired`, `reserve.plan.updated`, and `reserve.release.created` on enum `Event.Type`
  * Add support for new values `terminal_wifi_certificate` and `terminal_wifi_private_key` on enum `File.Purpose`
  * Add support for new value `pay_by_bank` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `DisplayName` and `ServiceUserNumber` on `MandatePaymentMethodDetailsBacsDebit`
  * Add support for `TransactionPurpose` on `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountParams`, and `PaymentIntentPaymentMethodOptionsUsBankAccount`
  * Add support for `OptionalItems` on `PaymentLinkParams`
  * Remove support for unused `CardIssuerDecline` on `RadarPaymentEvaluationInsights`
  * Add support for `PaymentBehavior` on `SubscriptionItemParams`
  * Add support for `Lk` on `TaxRegistrationCountryOptionsParams` and `TaxRegistrationCountryOptions`
  * Add support for `Cellular` and `StripeS710` on `TerminalConfigurationParams` and `TerminalConfiguration`
  * Add support for new values `simulated_stripe_s710` and `stripe_s710` on enum `TerminalReader.DeviceType`
  * Add support for snapshot events `EventTypeReserveHoldCreated` and `EventTypeReserveHoldUpdated` with resource `ReserveHold`
  * Add support for snapshot events `EventTypeReservePlanCreated`, `EventTypeReservePlanDisabled`, `EventTypeReservePlanExpired`, and `EventTypeReservePlanUpdated` with resource `ReservePlan`
  * Add support for snapshot event `EventTypeReserveReleaseCreated` with resource `ReserveRelease`
  * Add support for error codes `storer_capability_missing` and `storer_capability_not_active` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`

## <a id="84-3-0"></a>84.3.0 - 2026-01-28
This release changes the pinned API version to `2026-01-28.clover`.

* [#2178](https://github.com/stripe/stripe-go/pull/2178) Add context-aware logging interface and update logger usage <!-- .hark/changes/2026-01-16_mbroshi_add-context-aware.change.md -->
* [#2258](https://github.com/stripe/stripe-go/pull/2258) Update generated code <!-- .hark/changes/2026-01-28_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `RadarPaymentEvaluation`
  * Add support for `New` method on resource `RadarPaymentEvaluation`
  * Add support for `AdjustableQuantity` on `LineItem`
  * Add support for new value `risk_reserved` on enum `BalanceTransaction.BalanceType`
  * Add support for new values `reserve_hold` and `reserve_release` on enum `BalanceTransaction.Type`
  * Add support for new value `pl_nip` on enums `CheckoutSessionCustomerDetailsTaxIds.Type`, `TaxCalculationCustomerDetailsTaxId.Type`, `TaxId.Type`, and `TaxTransactionCustomerDetailsTaxId.Type`
  * Add support for new value `adyen` on enums `ConfirmationTokenPaymentMethodPreviewIdeal.Bank`, `PaymentAttemptRecordPaymentMethodDetailsIdeal.Bank`, and `PaymentRecordPaymentMethodDetailsIdeal.Bank`
  * Add support for new value `ADYBNL2A` on enums `ConfirmationTokenPaymentMethodPreviewIdeal.BIC`, `PaymentAttemptRecordPaymentMethodDetailsIdeal.BIC`, and `PaymentRecordPaymentMethodDetailsIdeal.BIC`
  * Add support for `EnforceArithmeticValidation` on `PaymentIntentAmountDetailsParams`, `PaymentIntentCaptureAmountDetailsParams`, `PaymentIntentConfirmAmountDetailsParams`, and `PaymentIntentIncrementAuthorizationAmountDetailsParams`
  * Add support for `Error` on `PaymentIntentAmountDetails`
  * Remove support for `Bgn` on `TerminalConfigurationTippingParams` and `TerminalConfigurationTipping`
  * Add support for `Topup` on `TreasuryReceivedDebitLinkedFlows`
  * Add support for `ContactPhone` on `V2CoreAccountParams`, `V2CoreAccountTokenParams`, and `V2CoreAccount`
  * Add support for `RegistrationDate` on `V2CoreAccountIdentityBusinessDetailsParams`, `V2CoreAccountIdentityBusinessDetails`, and `V2CoreAccountTokenIdentityBusinessDetailsParams`
  * Add support for new value `gb_vat` on enum `V2CoreAccountIdentityBusinessDetailsIdNumber.Type`
  * Add support for error code `request_blocked` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`

## <a id="84-2-0"></a>84.2.0 - 2026-01-16
* [#2240](https://github.com/stripe/stripe-go/pull/2240) Add HTTP response code to V2 Error <!-- .hark/changes/2025-12-18_mbroshi_add-http-response.change.md -->
  - Adds `HTTPStatusCode` and `RequestID` fields to `V2RawError`
* [#2111](https://github.com/stripe/stripe-go/pull/2111) Bump gopkg.in/yaml.v3 from 3.0.0 to 3.0.1 <!-- .hark/changes/2026-01-06_mbroshi_bump-gopkg-yaml.change.md -->
* [#2254](https://github.com/stripe/stripe-go/pull/2254) Remove golang.org/x/net/http2 dependency <!-- .hark/changes/2026-01-13_mbroshi_remove-golang-org.change.md -->
  - Removes the dependency on `golang.org/x/net/http2`
* [#2255](https://github.com/stripe/stripe-go/pull/2255) Update generated code <!-- .hark/changes/2026-01-15_stripe-openapi_update-generated-code.change.md -->
  * Add support for event notifications `V2CoreAccountClosedEvent`, `V2CoreAccountCreatedEvent`, `V2CoreAccountIncludingConfigurationCustomerCapabilityStatusUpdatedEvent`, `V2CoreAccountIncludingConfigurationCustomerUpdatedEvent`, `V2CoreAccountIncludingConfigurationMerchantCapabilityStatusUpdatedEvent`, `V2CoreAccountIncludingConfigurationMerchantUpdatedEvent`, `V2CoreAccountIncludingConfigurationRecipientCapabilityStatusUpdatedEvent`, `V2CoreAccountIncludingConfigurationRecipientUpdatedEvent`, `V2CoreAccountIncludingDefaultsUpdatedEvent`, `V2CoreAccountIncludingFutureRequirementsUpdatedEvent`, `V2CoreAccountIncludingIdentityUpdatedEvent`, `V2CoreAccountIncludingRequirementsUpdatedEvent`, and `V2CoreAccountUpdatedEvent` with related object `V2CoreAccount`
  * Add support for event notification `V2CoreAccountLinkReturnedEvent`
  * Add support for event notifications `V2CoreAccountPersonCreatedEvent`, `V2CoreAccountPersonDeletedEvent`, and `V2CoreAccountPersonUpdatedEvent` with related object `V2CoreAccountPerson`

## <a id="84-1-0"></a>84.1.0 - 2025-12-16
This release changes the pinned API version to `2025-12-15.clover`.

* [#2235](https://github.com/stripe/stripe-go/pull/2235) Update generated code <!-- .hark/changes/2025-12-15_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resources `V2CoreAccountLink`, `V2CoreAccountPersonToken`, `V2CoreAccountPerson`, `V2CoreAccountToken`, and `V2CoreAccount`
  * Add support for `Get` and `New` methods on resources `V2CoreAccountPersonToken` and `V2CoreAccountToken`
  * Add support for `New` method on resource `V2CoreAccountLink`
  * Add support for `Close`, `Get`, `List`, `New`, and `Update` methods on resource `V2CoreAccount`
  * Add support for `Del`, `Get`, `List`, `New`, and `Update` methods on resource `V2CoreAccountPerson`
  * Add support for `CustomerAccount` on `BillingCreditBalanceSummaryParams`, `BillingCreditBalanceSummary`, `BillingCreditBalanceTransactionListParams`, `BillingCreditGrantListParams`, `BillingCreditGrantParams`, `BillingCreditGrant`, `BillingPortalSessionParams`, `BillingPortalSession`, `CashBalance`, `CheckoutSessionListParams`, `CheckoutSessionParams`, `CheckoutSession`, `ConfirmationTokenPaymentMethodPreview`, `CreditNoteListParams`, `CreditNote`, `CustomerBalanceTransaction`, `CustomerCashBalanceTransaction`, `CustomerSessionParams`, `CustomerSession`, `Customer`, `Discount`, `FinancialConnectionsAccountAccountHolder`, `FinancialConnectionsAccountListAccountHolderParams`, `FinancialConnectionsSessionAccountHolderParams`, `FinancialConnectionsSessionAccountHolder`, `InvoiceCreatePreviewParams`, `InvoiceItemListParams`, `InvoiceItemParams`, `InvoiceItem`, `InvoiceListParams`, `InvoiceParams`, `Invoice`, `PaymentIntentListParams`, `PaymentIntentParams`, `PaymentIntent`, `PaymentMethodAttachParams`, `PaymentMethodListParams`, `PaymentMethod`, `PromotionCodeListParams`, `PromotionCodeParams`, `PromotionCode`, `QuoteListParams`, `QuoteParams`, `Quote`, `SetupAttempt`, `SetupIntentListParams`, `SetupIntentParams`, `SetupIntent`, `SubscriptionListParams`, `SubscriptionParams`, `SubscriptionScheduleListParams`, `SubscriptionScheduleParams`, `SubscriptionSchedule`, `Subscription`, `TaxIdListOwnerParams`, `TaxIdOwnerParams`, `TaxIdOwner`, and `TaxId`
  * Add support for `Metadata` on `CheckoutSessionLineItemParams` and `LineItem`
  * Add support for `PaytoPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `Signer` on `AccountDocumentsProofOfRegistrationParams` and `AccountDocumentsProofOfUltimateBeneficialOwnershipParams`
  * Add support for `BillingCycleAnchor` on `BillingPortalConfigurationFeaturesSubscriptionUpdateParams` and `BillingPortalConfigurationFeaturesSubscriptionUpdate`
  * Add support for `Payto` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptions`, `MandatePaymentMethodDetails`, `PaymentAttemptRecordPaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `PaymentRecordPaymentMethodDetails`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodDataParams`, `SetupIntentPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptions`, `SubscriptionPaymentSettingsPaymentMethodOptionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptions`
  * Add support for `ExpectedDebitDate` on `ChargePaymentMethodDetailsAcssDebit`, `ChargePaymentMethodDetailsAuBecsDebit`, `ChargePaymentMethodDetailsBacsDebit`, `ChargePaymentMethodDetailsNzBankAccount`, `ChargePaymentMethodDetailsSepaDebit`, `ChargePaymentMethodDetailsUsBankAccount`, `PaymentAttemptRecordPaymentMethodDetailsAcssDebit`, `PaymentAttemptRecordPaymentMethodDetailsAuBecsDebit`, `PaymentAttemptRecordPaymentMethodDetailsBacsDebit`, `PaymentAttemptRecordPaymentMethodDetailsNzBankAccount`, `PaymentAttemptRecordPaymentMethodDetailsSepaDebit`, `PaymentAttemptRecordPaymentMethodDetailsUsBankAccount`, `PaymentRecordPaymentMethodDetailsAcssDebit`, `PaymentRecordPaymentMethodDetailsAuBecsDebit`, `PaymentRecordPaymentMethodDetailsBacsDebit`, `PaymentRecordPaymentMethodDetailsNzBankAccount`, `PaymentRecordPaymentMethodDetailsSepaDebit`, and `PaymentRecordPaymentMethodDetailsUsBankAccount`
  * Add support for `LineItems` on `CheckoutSessionParams`
  * Add support for new value `mollie` on enums `ConfirmationTokenPaymentMethodPreviewIdeal.Bank`, `PaymentAttemptRecordPaymentMethodDetailsIdeal.Bank`, and `PaymentRecordPaymentMethodDetailsIdeal.Bank`
  * Add support for new value `MLLENL2A` on enums `ConfirmationTokenPaymentMethodPreviewIdeal.BIC`, `PaymentAttemptRecordPaymentMethodDetailsIdeal.BIC`, and `PaymentRecordPaymentMethodDetailsIdeal.BIC`
  * Add support for new value `payto` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Add support for `Invoice` on `CustomerCustomerBalanceTransactionListParams`
  * Add support for `RelatedCustomerAccount` on `IdentityVerificationSessionListParams`, `IdentityVerificationSessionParams`, and `IdentityVerificationSession`
  * Add support for new value `payto` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `Subtotal` on `InvoiceLineItem`
  * Add support for `AuthorizationCode`, `Description`, `IIN`, `Installments`, `Issuer`, `NetworkAdviceCode`, `NetworkDeclineCode`, and `StoredCredentialUsage` on `PaymentAttemptRecordPaymentMethodDetailsCard` and `PaymentRecordPaymentMethodDetailsCard`
  * Add support for new value `payto` on enums `PaymentIntent.ExcludedPaymentMethodTypes` and `SetupIntent.ExcludedPaymentMethodTypes`
  * Add support for new value `payto` on enum `PaymentLink.PaymentMethodTypes`
  * Add support for `AllowRedisplay` on `PaymentMethodListParams`
  * Add support for `ReportedBy` on `PaymentRecord`
  * Add support for `Changes` on `V2CoreEvent`
  * Add support for error code `account_token_required_for_v2_account` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`

## <a id="84-0-0"></a>84.0.0 - 2025-11-18
This release changes the pinned API version to `2025-11-17.clover`.

* [#2210](https://github.com/stripe/stripe-go/pull/2210) Update v2 array parameter serialization to use indexed format <!-- .hark/changes/2025-11-17_mbroshi_update-v2-array.change.md -->
  - `Retrieve` and `List` calls for `/v2` endpoints now use indexed format (e.g., `?include[0]=foo&include[1]=bar`) instead of repeated parameter format (e.g., `?include=foo&include=bar`) when communicating with the Stripe API. This may break any unit tests that expect the latter behavior when setting up a mock server. Instead, they should now expect the former.
* [#2206](https://github.com/stripe/stripe-go/pull/2206) Update generated code <!-- .hark/changes/2025-11-15_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resources `TaxAssociation` and `TerminalOnboardingLink`
  * Add support for `Find` method on resource `TaxAssociation`
  * Add support for `New` method on resource `TerminalOnboardingLink`
  * Add support for `PaymentMethodConfiguration` on `BillingPortalConfigurationFeaturesPaymentMethodUpdate`
  * Add support for `TransactionID` on `ChargePaymentMethodDetailsIdeal`, `PaymentAttemptRecordPaymentMethodDetailsIdeal`, and `PaymentRecordPaymentMethodDetailsIdeal`
  * Add support for new value `finom` on enums `ConfirmationTokenPaymentMethodPreviewIdeal.Bank`, `PaymentAttemptRecordPaymentMethodDetailsIdeal.Bank`, and `PaymentRecordPaymentMethodDetailsIdeal.Bank`
  * Add support for new value `FNOMNL22` on enums `ConfirmationTokenPaymentMethodPreviewIdeal.BIC`, `PaymentAttemptRecordPaymentMethodDetailsIdeal.BIC`, and `PaymentRecordPaymentMethodDetailsIdeal.BIC`
  * Add support for new value `tokenized_account_number_deactivated` on enums `ConfirmationTokenPaymentMethodPreviewUsBankAccountStatusDetailsBlocked.Reason` and `PaymentMethodUsBankAccountStatusDetailsBlocked.Reason`
  * Add support for `Created` on `CustomerCustomerBalanceTransactionListParams` and `InvoicePaymentListParams`
  * Add support for new values `financial_connections.account.account_numbers_updated` and `financial_connections.account.upcoming_account_number_expiry` on enum `Event.Type`
  * Add support for `AccountNumbers` on `FinancialConnectionsAccount`
  * Add support for `FraudRisk` on `IssuingAuthorizationRiskAssessmentParams`
  * Add support for `LatestFraudWarning` on `IssuingCard`
  * Add support for `Hooks` on `PaymentIntentCaptureParams`, `PaymentIntentConfirmParams`, `PaymentIntentIncrementAuthorizationParams`, `PaymentIntentParams`, and `PaymentIntent`
  * Add support for `MbWay` and `TWINT` on `RefundDestinationDetails`
  * Add support for snapshot events `EventTypeFinancialConnectionsAccountAccountNumbersUpdated` and `EventTypeFinancialConnectionsAccountUpcomingAccountNumberExpiry` with resource `FinancialConnectionsAccount`
* ⚠️ [#2216](https://github.com/stripe/stripe-go/pull/2216) Update generated code <!-- .hark/changes/2025-11-17_stripe-openapi_update-generated-code.change.md -->
  * ⚠️ Change the type of `V2CoreEventDestinationParams.Metadata` and `V2CoreEventDestinationUpdateParams.Metadata` to `map[string]*string` from `map[string]string`. This supports the ability to remove a key from a `Metadata` map by setting its value to `nil`.
  * ⚠️ A corresponding change was made to the `V2CoreEventDestinationParams.AddMetadata` method to set its second argument to `*string` from `string`.
* ⚠️ [#2215](https://github.com/stripe/stripe-go/pull/2215) Update generated code <!-- .hark/changes/2025-11-17_stripe-openapi_update-generated-code2.change.md -->
  * ⚠️ Remove support for `GTE`, `Gt`, `LT`, and `Lte` on `V2CoreEventListParams` in favor of `Created`.

## <a id="83-2-1"></a>83.2.1 - 2025-11-13
* [#2212](https://github.com/stripe/stripe-go/pull/2212) Fix segfault in `BackendImplementation.handleResponseBufferingErrors` <!-- .hark/changes/2025-11-13_mbroshi_fix-segfault-backendimple.change.md -->
  * Fixes [#2111](https://github.com/stripe/stripe-go/issues/2211) where a network issue during a RawRequest was causing a segfault.

## <a id="83-2-0"></a>83.2.0 - 2025-11-05
* [#2203](https://github.com/stripe/stripe-go/pull/2203) Update generated code <!-- .hark/changes/2025-11-05_stripe-openapi_update-generated-code.change.md -->
  * Add support for `CaptureMethod` on `PaymentIntentConfirmPaymentMethodOptionsCardPresentParams`, `PaymentIntentPaymentMethodOptionsCardPresentParams`, and `PaymentIntentPaymentMethodOptionsCardPresent`

## <a id="83-1-1"></a>83.1.1 - 2025-11-04
* [#2202](https://github.com/stripe/stripe-go/pull/2202) Add support for value `payment_record` to enum `InvoicePaymentPayment.Type` <!-- .hark/changes/2025-11-04_stripe-openapi_add-support-value.change.md -->

## <a id="83-1-0"></a>83.1.0 - 2025-10-29
This release changes the pinned API version to `2025-10-29.clover`.

* [#2147](https://github.com/stripe/stripe-go/pull/2147) Update generated code <!-- .hark/changes/2025-10-27_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resources `PaymentAttemptRecord`, `PaymentIntentAmountDetailsLineItem`, and `PaymentRecord`
  * Add support for `Get` and `List` methods on resource `PaymentAttemptRecord`
  * Add support for `Get`, `ReportPaymentAttemptCanceled`, `ReportPaymentAttemptFailed`, `ReportPaymentAttemptGuaranteed`, `ReportPaymentAttemptInformational`, `ReportPaymentAttempt`, `ReportPayment`, and `ReportRefund` methods on resource `PaymentRecord`
  * Add support for `List` method on resource `PaymentIntentAmountDetailsLineItem`
  * Add support for `RepresentativeDeclaration` on `AccountCompanyParams`, `AccountCompany`, and `TokenAccountCompanyParams`
  * Add support for `PaymentMethodConfiguration` on `BillingPortalConfigurationFeaturesPaymentMethodUpdateParams`
  * Add support for new value `solana` on enum `ChargePaymentMethodDetailsCrypto.Network`
  * Add support for `TWINT` on `CheckoutSessionPaymentMethodOptionsParams` and `CheckoutSessionPaymentMethodOptions`
  * Add support for new value `custom` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Add support for `PaymentRecordRefund` and `Type` on `CreditNotePreviewLinesRefundParams`, `CreditNotePreviewRefundParams`, `CreditNoteRefundParams`, and `CreditNoteRefund`
  * Add support for `CustomerSheet` and `MobilePaymentElement` on `CustomerSessionComponentsParams` and `CustomerSessionComponents`
  * Add support for `Provider` on `CustomerTax`
  * Add support for new values `balance_settings.updated` and `invoice.payment_attempt_required` on enum `Event.Type`
  * Add support for new value `platform_terms_of_service` on enum `File.Purpose`
  * Add support for `PaymentRecord` on `InvoiceAttachPaymentParams`, `InvoicePaymentListPaymentParams`, and `InvoicePaymentPayment`
  * Change type of `InvoicePaymentListPaymentParams.Type` from `literal('payment_intent')` to `enum('payment_intent'|'payment_record')`
  * Add support for new value `custom` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `AmountDetails` on `PaymentIntentCaptureParams`, `PaymentIntentConfirmParams`, `PaymentIntentIncrementAuthorizationParams`, and `PaymentIntentParams`
  * Add support for `PaymentDetails` on `PaymentIntentCaptureParams`, `PaymentIntentConfirmParams`, `PaymentIntentIncrementAuthorizationParams`, `PaymentIntentParams`, and `PaymentIntent`
  * Add support for `DiscountAmount`, `LineItems`, `Shipping`, and `Tax` on `PaymentIntentAmountDetails`
  * Add support for `NameCollection` on `PaymentLinkParams` and `PaymentLink`
  * Add support for new value `mb_way` on enum `PaymentLink.PaymentMethodTypes`
  * Add support for `Crypto` on `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, and `RefundDestinationDetails`
  * Add support for `MbWay` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`
  * Add support for `Custom` on `PaymentMethodParams` and `PaymentMethod`
  * Add support for `ExcludedPaymentMethodTypes` on `SetupIntentParams` and `SetupIntent`
  * Add support for `Tw` on `TaxRegistrationCountryOptionsParams` and `TaxRegistrationCountryOptions`
  * Add support for `Gip` on `TerminalConfigurationTippingParams` and `TerminalConfigurationTipping`
  * Add support for `LastSeenAt` on `TerminalReader`
  * Add support for `GTE`, `Gt`, `LT`, `Lte`, and `Types` on `V2CoreEventListParams`
  * Add support for snapshot event `EventTypeBalanceSettingsUpdated` with resource `BalanceSettings`
  * Add support for snapshot event `EventTypeInvoicePaymentAttemptRequired` with resource `Invoice`
  * Add support for error code `payment_intent_rate_limit_exceeded` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`
* [#2193](https://github.com/stripe/stripe-go/pull/2193) Update generated code <!-- .hark/changes/2025-10-28_stripe-openapi_update-generated-code.change.md -->
  * Improve docs for PaymentIntent related endpoints

## <a id="83-0-2"></a>83.0.2 - 2025-10-21
* [#2183](https://github.com/stripe/stripe-go/pull/2183) Fix URL serialization for array query parameters that affected V2 GET APIs <!-- .hark/changes/2025-10-20_prathmesh_fix-url-serializatio.change.md -->

## <a id="83-0-1"></a>83.0.1 - 2025-10-08
* [#2148](https://github.com/stripe/stripe-go/pull/2148) Update CHANGELOG.md to point to right API version <!-- .hark/changes/2025-10-01_ramya_update-changelog-md.change.md -->
* [#2151](https://github.com/stripe/stripe-go/pull/2151) Update param in deprecation docs link <!-- .hark/changes/2025-10-01_xavdid_update-param-deprecation.change.md -->
* [#2158](https://github.com/stripe/stripe-go/pull/2158) add `StripeContext` field to `ListParams` and `SearchParams` <!-- .hark/changes/2025-10-06_xavdid_add-stripecontex-field.change.md -->
  - Fixes an issue where it wasn't possible to add `StripeContext` to list and search calls.
* [#2157](https://github.com/stripe/stripe-go/pull/2157) Improve event notification example <!-- .hark/changes/2025-10-06_xavdid_improve-event-notification.change.md -->
* [#2161](https://github.com/stripe/stripe-go/pull/2161) Return clearer error when calling `ConstructEvent` on an event notification <!-- .hark/changes/2025-10-07_mbroshi_return-clearer-error.change.md -->

## <a id="83-0-0"></a>83.0.0 - 2025-09-30
This release changes the pinned API version to `2025-09-30.clover`.

This release contains breaking changes (prefixed with ⚠️ below)

* ⚠️ [#2114](https://github.com/stripe/stripe-go/pull/2114) Build SDK w/ V2 OpenAPI spec <!-- .hark/changes/2025-09-08_xavdid_build-sdk-w.change.md -->
  - ⚠️ The delete methods for v2 APIs (the ones in the `V2` prefix) now return a `V2DeletedObject` which has the id of the object that has been deleted and a string representing the type of the object that has been deleted.
  - ⚠️ Nullable properties on objects returned by v2 APIs now have the `omitempty` annotation
* [#2117](https://github.com/stripe/stripe-go/pull/2117) Add LastResponse to resources returned in List and Search APIs <!-- .hark/changes/2025-09-12_mbroshi_add-lastresponse-resources.change.md -->
  - Add a `LastResponse` to each resource returned from either a `List` or `Search` API call using `stripe.Client`. The `RawJSON` is the JSON corresponding to just that item. This is useful for accessing fields not exposed in the SDK.
  ```
  for cust, err := range sc.V1Customers.List(context.TODO(), &stripe.CustomerListParams{}) {
      if err != nil {
          return err
      }
      customerJSON := cust.LastResponse.RawJSON
      log.Printf("Customer JSON: %s", customerJSON) // {"id":"cus_123",...}
  }
  ```
* ⚠️ [#2129](https://github.com/stripe/stripe-go/pull/2129) Add `context.Context` param to `V2CoreEventDestinations.Ping` <!-- .hark/changes/2025-09-25_mbroshi_add-context-context.change.md -->
  *  ⚠️ Adds a `context.Context` parameter to the `V2CoreEventDestinations.Ping` method on `stripe.Client`
* ⚠️ [#2121](https://github.com/stripe/stripe-go/pull/2121) Add strongly typed EventNotifications <!-- .hark/changes/2025-09-25_xavdid_add-strongly-typed.change.md -->

  We've overhauled how V2 Events are handled in the SDK! This approach should provide a lot more information at authoring and compile time, leading to more robust integrations. As part of this process, there are a number of changes to be aware of.
  - ⚠️ Rename function `Client.ParseThinEvent` to `Client.ParseEventNotification` and remove the `ThinEvent` struct.
      - This function now returns a `EventNotificationContainer` (which is an interface that all `EventNotification`s adhere to) instead of `ThinEvent`. When applicable, these event notifications will have the `RelatedObject` field and a function `FetchRelatedObject()`. They also have a `FetchEvent()` method to retrieve their corresponding event.
      - If you parse an event the SDK doesn't have types for (e.g. it's newer than the SDK you're using), you'll get an instance of `UnknownEventNotification` instead of a more specific type. It has both the `RelatedObject` field and the function `FetchRelatedObject()` (but they may be `nil`)
  - ⚠️ Removed `API.parseThinEvent`. Use `Client.ParseEventNotification` instead (referring to the [migration guide](https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client) if necessary).
* ⚠️ [#2134](https://github.com/stripe/stripe-go/pull/2134) Remove extraneous parameters from `CardUpdateParams` and `BankAccountUpdateParams` <!-- .hark/changes/2025-09-26_mbroshi_remove-extraneous-parameters.change.md -->
  - ⚠️ Removes `address_city`, `address_country`, `address_line1`, `address_line2`, `address_state`, `address_zip`, `exp_month`, `exp_year`, and `name` from `BankAccountUpdateParams`. These were not valid fields, so always received a 400 from the server if set.
  - ⚠️ Removes `account_holder_name`, `account_holder_type`, `cvc`, `number`, and `owner` from `CardAccountParams`. These were not valid fields, so always received a 400 from the server if set.
* ⚠️ [#2133](https://github.com/stripe/stripe-go/pull/2133) Add `stripe.Context` object <!-- .hark/changes/2025-09-26_xavdid_add-stripe-context.change.md -->
  - This is a new struct that helps with accessing parent and child contexts.
  - Previously, you could set the stripe context only as a string via `SetStripeContext()`. You can now set it using the new struct as well via `SetStripeContextFrom()`.
  - ⚠️ Change `EventNotification` (formerly known as `ThinEvent`)'s `context` property from `string` to `stripe.Context`
* ⚠️ [#2138](https://github.com/stripe/stripe-go/pull/2138) Move `V2.Event` API resources to `V2.Core.Events` <!-- .hark/changes/2025-09-29_xavdid_move-v2-event.change.md -->
  - ⚠️ Rename all types starting with `V2Event` to start with `V2CoreEvent`. For example
     - `V2EventNotification` -> `V2CoreEventNotification`
     - `V2EventReason` -> `V2CoreEventReason`
     - `V2Event` -> `V2CoreEvent`
     - `V2RawEvent` -> `V2CoreRawEvent`
     - `V2EventDestination` -> V`2CoreEventDestination`
* ⚠️ [#2143](https://github.com/stripe/stripe-go/pull/2143) Change RelatedObject to V2CoreEventRelatedObject <!-- .hark/changes/2025-09-30_mbroshi_change-relatedobjec-v2coreeventr.change.md -->
  - ⚠️ Changes the name of the `stripe.RelatedObject` struct to `stripe.V2CoreEventRelatedObject`.
* ⚠️ [#2142](https://github.com/stripe/stripe-go/pull/2142) Drop support for Go < 1.20 & clarify policy <!-- .hark/changes/2025-09-30_xavdid_drop-support-go.change.md -->
  - Read our new [language version support policy](https://docs.stripe.com/sdks/versioning?lang=go#stripe-sdk-language-version-support-policy)
     - ⚠️ In this release, we drop support for Go versions 1.18 and 1.19
     - Go 1.20 and 1.21 support is deprecated will be removed in the next scheduled major release (March 2026)
* ⚠️ [#2119](https://github.com/stripe/stripe-go/pull/2119) , [#2115](https://github.com/stripe/stripe-go/pull/2115), [#2130](https://github.com/stripe/stripe-go/pull/2130), [#2140](https://github.com/stripe/stripe-go/pull/2140) Update generated code based on incoming API changes in the `2025-09-30.clover` API version. <!-- .hark/changes/2025-09-17_xavdid_2115-2130-2140.change.md -->
  * ⚠️ Remove support for `BalanceReport` and `PayoutReconciliationReport` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * ⚠️ Remove support for `Coupon` on `Discount`, `PromotionCodeParams`, and `PromotionCode`. Use `Discount.Source.Coupon`, `PromotionCodeParams.Promotion.Coupon` and `PromotionCode.Promotion.Coupon` instead.
  * ⚠️ Remove support for values `saturday` and `sunday` from enum `AccountSettingsPayoutsSchedule.WeeklyPayoutDays`
  * ⚠️ Remove support for `Iterations` on `InvoiceCreatePreviewScheduleDetailsPhaseParams` and `SubscriptionSchedulePhaseParams`
  * ⚠️ Remove support for `Link` and `PayByBank` on `PaymentMethodParams`
  * Add support for new value `prevented` on enum `Dispute.Status`
  * Add support for new resource `BalanceSettings`
  * Add support for `Get` and `Update` methods on resource `BalanceSettings`
  * Add support for new values `external_request` and `unsupported_business_type` on enums `BankAccountFutureRequirementsErrors.Code` and `BankAccountRequirementsErrors.Code`
  * Add support for `Source` on `Discount`
  * Add support for `MbWayPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `TrialUpdateBehavior` on `BillingPortalConfigurationFeaturesSubscriptionUpdateParams` and `BillingPortalConfigurationFeaturesSubscriptionUpdate`
  * Add support for `MbWay` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `BrandingSettings` and `NameCollection` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `ExcludedPaymentMethodTypes` on `CheckoutSessionParams`, `CheckoutSession`, `PaymentIntentConfirmParams`, and `PaymentIntentParams`
  * Add support for `UnitLabel` on `CheckoutSessionLineItemPriceDataProductDataParams`, `InvoiceAddLinesLinePriceDataProductDataParams`, `InvoiceLineItemPriceDataProductDataParams`, `InvoiceUpdateLinesLinePriceDataProductDataParams`, and `PaymentLinkLineItemPriceDataProductDataParams`
  * Add support for `Alma`, `Billie`, and `Satispay` on `CheckoutSessionPaymentMethodOptionsParams` and `CheckoutSessionPaymentMethodOptions`
  * Add support for `DemoPay` on `CheckoutSessionPaymentMethodOptionsParams`
  * Add support for `CaptureMethod` on `CheckoutSessionPaymentMethodOptionsAffirmParams`, `CheckoutSessionPaymentMethodOptionsAffirm`, `CheckoutSessionPaymentMethodOptionsAfterpayClearpayParams`, `CheckoutSessionPaymentMethodOptionsAfterpayClearpay`, `CheckoutSessionPaymentMethodOptionsAmazonPayParams`, `CheckoutSessionPaymentMethodOptionsAmazonPay`, `CheckoutSessionPaymentMethodOptionsCardParams`, `CheckoutSessionPaymentMethodOptionsCard`, `CheckoutSessionPaymentMethodOptionsCashappParams`, `CheckoutSessionPaymentMethodOptionsCashapp`, `CheckoutSessionPaymentMethodOptionsKlarnaParams`, `CheckoutSessionPaymentMethodOptionsKlarna`, `CheckoutSessionPaymentMethodOptionsLinkParams`, `CheckoutSessionPaymentMethodOptionsLink`, `CheckoutSessionPaymentMethodOptionsMobilepayParams`, `CheckoutSessionPaymentMethodOptionsMobilepay`, `CheckoutSessionPaymentMethodOptionsRevolutPayParams`, and `CheckoutSessionPaymentMethodOptionsRevolutPay`
  * Add support for `Flexible` on `CheckoutSessionSubscriptionDataBillingModeParams`, `InvoiceCreatePreviewScheduleDetailsBillingModeParams`, `InvoiceCreatePreviewSubscriptionDetailsBillingModeParams`, `QuoteSubscriptionDataBillingModeParams`, `QuoteSubscriptionDataBillingMode`, `SubscriptionBillingModeParams`, `SubscriptionBillingMode`, `SubscriptionMigrateBillingModeParams`, `SubscriptionScheduleBillingModeParams`, and `SubscriptionScheduleBillingMode`
  * Add support for `BusinessName` and `IndividualName` on `CheckoutSessionCollectedInformation`, `CheckoutSessionCustomerDetails`, `CustomerParams`, and `Customer`
  * Add support for new value `mb_way` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Add support for `ChargebackLossReasonCode` on `DisputePaymentMethodDetailsKlarna`
  * Add support for `NetAmount` and `ProrationDetails` on `InvoiceItem`
  * Add support for `FraudDisputabilityLikelihood` and `RiskAssessment` on `IssuingAuthorizationParams`
  * Add support for `SecondLine` on `IssuingCard`
  * Add support for new value `mb_way` on enum `PaymentIntent.ExcludedPaymentMethodTypes`
  * Add support for `FRMealVoucherConecs` on `PaymentMethodConfigurationParams`
  * Add support for `Promotion` on `PromotionCodeParams` and `PromotionCode`
  * Add support for new values `acknowledged` and `payment_never_settled` on enum `Review.ClosedReason`
  * Add support for `Provider` on `TaxSettingsDefaults`
  * Add support for `BBPOSWisePad3` on `TerminalConfigurationParams` and `TerminalConfiguration`
  * Add support for `AddressKana`, `AddressKanji`, `DisplayNameKana`, `DisplayNameKanji`, and `Phone` on `TerminalLocationParams` and `TerminalLocation`
  * Add support for error codes `financial_connections_account_pending_account_numbers` and `financial_connections_account_unavailable_account_numbers` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`

## <a id="82-5-1"></a>82.5.1 - 2025-09-17
* [#2117](https://github.com/stripe/stripe-go/pull/2117) Add LastResponse to resources returned in List and Search APIs <!-- .hark/changes/2025-09-12_mbroshi_add-lastresponse-resources2.change.md -->

  Add a `LastResponse` to each resource returned from either a `List` or `Search` API call using `stripe.Client`. The `RawJSON` is the JSON corresponding to just that item. This is useful for accessing fields not exposed in the SDK.

  ```go
  for cust, err := range sc.V1Customers.List(context.TODO(), &stripe.CustomerListParams{}) {
      if err != nil {
          return err
      }
      customerJSON := cust.LastResponse.RawJSON
      log.Printf("Customer JSON: %s", customerJSON) // {"id":"cus_123",...}
  }
  ```
* [#2119](https://github.com/stripe/stripe-go/pull/2119) Add prevented to the dispute.status enum. <!-- .hark/changes/2025-09-17_xavdid_add-prevented-dispute.change.md -->
  * It's supported in the 2025-08-27.basil of the API, but was mistakenly excluded from this SDK. That issue is now resolved.

## <a id="82-5-0"></a>82.5.0 - 2025-08-27
This release changes the pinned API version to `2025-08-27.basil`.

* [#2107](https://github.com/stripe/stripe-go/pull/2107) Add support for `Expand` on `BankAccountListParams` and `CardListParams` <!-- .hark/changes/2025-08-20_xavdid_add-support-expand.change.md -->
* [#2108](https://github.com/stripe/stripe-go/pull/2108) Add section on private preview SDKs in readme <!-- .hark/changes/2025-08-27_ramya_add-section-private.change.md -->
* [#2101](https://github.com/stripe/stripe-go/pull/2101) Update generated code. <!-- .hark/changes/2025-08-27_stripe-openapi_update-generated-code.change.md -->
  * Add support for `BalanceReport`, `PayoutDetails`, and `PayoutReconciliationReport` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `Name` on `BillingPortalConfigurationParams` and `BillingPortalConfiguration`
  * Add support for `Installments` on `ChargePaymentMethodDetailsAlma`
  * Add support for `TransactionID` on `ChargePaymentMethodDetailsAlma`, `ChargePaymentMethodDetailsAmazonPay`, `ChargePaymentMethodDetailsBillie`, `ChargePaymentMethodDetailsKakaoPay`, `ChargePaymentMethodDetailsKrCard`, `ChargePaymentMethodDetailsNaverPay`, `ChargePaymentMethodDetailsPayco`, `ChargePaymentMethodDetailsRevolutPay`, `ChargePaymentMethodDetailsSamsungPay`, and `ChargePaymentMethodDetailsSatispay`
  * Add support for `Location` and `Reader` on `ChargePaymentMethodDetailsPaynow`
  * Add support for `AmountIncludesIof` on `CheckoutSessionPaymentMethodOptionsPixParams`, `CheckoutSessionPaymentMethodOptionsPix`, `PaymentIntentConfirmPaymentMethodOptionsPixParams`, `PaymentIntentPaymentMethodOptionsPixParams`, and `PaymentIntentPaymentMethodOptionsPix`
  * Add support for new values `block` and `resolution` on enum `DisputePaymentMethodDetailsCard.CaseType`
  * Add support for new value `terminal_android_apk` on enum `File.Purpose`
  * Add support for `Metadata` and `Period` on `InvoiceCreatePreviewScheduleDetailsPhaseAddInvoiceItemParams`, `SubscriptionAddInvoiceItemParams`, `SubscriptionSchedulePhaseAddInvoiceItemParams`, and `SubscriptionSchedulePhaseAddInvoiceItem`
  * Add support for `ExpMonth` and `ExpYear` on `IssuingCardParams`
  * Add support for `ExcludedPaymentMethodTypes` on `PaymentIntentParams` and `PaymentIntent`
  * Add support for `PayoutMethod` on `PayoutParams` and `Payout`
  * Add support for `Mxn` on `TerminalConfigurationTippingParams` and `TerminalConfigurationTipping`
  * Add support for `Card` on `TestHelpersTerminalReaderPresentPaymentMethodParams`
  * Add support for error codes `customer_session_expired` and `india_recurring_payment_mandate_canceled` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`

## <a id="82-4-1"></a>82.4.1 - 2025-08-11
* [#2098](https://github.com/stripe/stripe-go/pull/2098) Bug fixes for `V1BankAccounts` and `V1Cards` services <!-- .hark/changes/2025-08-03_mbroshi_bug-fixes-v1bankaccoun.change.md -->
  * Fixes bugs in `Create` and `List` methods in `V1BankAccounts` and `V1Cards` services in the `stripe.Client` pattern, which were previously returning errors on any valid inputs.
* [#2102](https://github.com/stripe/stripe-go/pull/2102) Add missing parameters to Card and BankAccount services <!-- .hark/changes/2025-08-06_mbroshi_add-missing-parameters.change.md -->
  * Fixes bugs in `V1Cards` and `V1BankAccounts` services: ensures the new `stripe.Client` pattern supports all parameters previously available in `client.API` for those two services.

## <a id="82-4-0"></a>82.4.0 - 2025-07-30
This release changes the pinned API version to `2025-07-30.basil`.

* [#2086](https://github.com/stripe/stripe-go/pull/2086) update changelog example to feature APIs that are not part of a preview <!-- .hark/changes/2025-07-14_xavdid_update-changelog-example.change.md -->
* [#2088](https://github.com/stripe/stripe-go/pull/2088) Update generated code <!-- .hark/changes/2025-07-30_stripe-openapi_update-generated-code.change.md -->
  * Add support for `InstantPayoutsPromotion` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `AdjustableQuantity` on `BillingPortalConfigurationFeaturesSubscriptionUpdateProductsParams` and `BillingPortalConfigurationFeaturesSubscriptionUpdateProducts`
  * Remove support for value `disabled` from enum `Capability.Status`
  * Add support for `TransactionID` on `ChargePaymentMethodDetailsCashapp`
  * Add support for `OriginContext` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `Template` on `CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParams`, `CheckoutSessionInvoiceCreationInvoiceDataRenderingOptions`, `PaymentLinkInvoiceCreationInvoiceDataRenderingOptionsParams`, and `PaymentLinkInvoiceCreationInvoiceDataRenderingOptions`
  * Add support for `SetupFutureUsage` on `CheckoutSessionPaymentMethodOptionsPixParams` and `CheckoutSessionPaymentMethodOptionsPix`
  * Add support for `Duration` on `InvoiceCreatePreviewScheduleDetailsPhaseParams` and `SubscriptionSchedulePhaseParams`
  * Change type of `InvoiceCreatePreviewSubscriptionDetailsParams.CancelAt` and `SubscriptionParams.CancelAt` from `DateTime` to `DateTime | enum('max_period_end'|'min_period_end')`
  * Add support for `PriceData` on `PaymentLinkLineItemParams`
  * Add support for `Standard` on `TaxRegistrationCountryOptionsAeParams`, `TaxRegistrationCountryOptionsAe`, `TaxRegistrationCountryOptionsAlParams`, `TaxRegistrationCountryOptionsAoParams`, `TaxRegistrationCountryOptionsAuParams`, `TaxRegistrationCountryOptionsAu`, `TaxRegistrationCountryOptionsAwParams`, `TaxRegistrationCountryOptionsBaParams`, `TaxRegistrationCountryOptionsBbParams`, `TaxRegistrationCountryOptionsBdParams`, `TaxRegistrationCountryOptionsBfParams`, `TaxRegistrationCountryOptionsBhParams`, `TaxRegistrationCountryOptionsBsParams`, `TaxRegistrationCountryOptionsCdParams`, `TaxRegistrationCountryOptionsChParams`, `TaxRegistrationCountryOptionsCh`, `TaxRegistrationCountryOptionsEtParams`, `TaxRegistrationCountryOptionsGbParams`, `TaxRegistrationCountryOptionsGb`, `TaxRegistrationCountryOptionsGnParams`, `TaxRegistrationCountryOptionsIsParams`, `TaxRegistrationCountryOptionsJpParams`, `TaxRegistrationCountryOptionsJp`, `TaxRegistrationCountryOptionsMeParams`, `TaxRegistrationCountryOptionsMkParams`, `TaxRegistrationCountryOptionsMrParams`, `TaxRegistrationCountryOptionsNoParams`, `TaxRegistrationCountryOptionsNo`, `TaxRegistrationCountryOptionsNzParams`, `TaxRegistrationCountryOptionsNz`, `TaxRegistrationCountryOptionsOmParams`, `TaxRegistrationCountryOptionsRsParams`, `TaxRegistrationCountryOptionsSgParams`, `TaxRegistrationCountryOptionsSg`, `TaxRegistrationCountryOptionsSrParams`, `TaxRegistrationCountryOptionsUyParams`, `TaxRegistrationCountryOptionsZaParams`, and `TaxRegistrationCountryOptionsZwParams`
  * Add support for new value `inbound_goods` on enums `TaxRegistrationCountryOptionsAtStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsBeStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsBgStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsCyStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsCzStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsDeStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsDkStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsEeStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsEsStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsFiStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsFrStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsGrStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsHrStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsHuStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsIeStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsItStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsLtStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsLuStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsLvStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsMtStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsNlStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsPlStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsPtStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsRoStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsSeStandard.PlaceOfSupplyScheme`, `TaxRegistrationCountryOptionsSiStandard.PlaceOfSupplyScheme`, and `TaxRegistrationCountryOptionsSkStandard.PlaceOfSupplyScheme`
  * Add support for `Aed`, `Bgn`, `Huf`, and `Ron` on `TerminalConfigurationTippingParams` and `TerminalConfigurationTipping`

## <a id="82-3-0"></a>82.3.0 - 2025-07-01
This release changes the pinned API version to `2025-06-30.basil`.

* [#2076](https://github.com/stripe/stripe-go/pull/2076) Switch to use generated API versions and add major/monthly version constants <!-- .hark/changes/2025-06-12_helenye_switch-use-generated.change.md -->
  * Export constants for the major and monthly API versions
    * e.g. `2025-05-28.basil` has major version `basil` and monthly version `2025-05-28`
* [#2082](https://github.com/stripe/stripe-go/pull/2082) Add form information to amount. Fixes a bug on v2 endpoints that uses the amount type <!-- .hark/changes/2025-06-30_helenye_add-form-information.change.md -->
* [#2078](https://github.com/stripe/stripe-go/pull/2078) Update generated code <!-- .hark/changes/2025-07-01_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Migrate` method on resource `Subscription`
  * Add support for `CollectPaymentMethod` and `ConfirmPaymentIntent` methods on resource `TerminalReader`
  * Add support for `CryptoPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `ProofOfAddress` on `AccountDocumentsParams`
  * Add support for `MonthlyPayoutDays` and `WeeklyPayoutDays` on `AccountSettingsPayoutsScheduleParams` and `AccountSettingsPayoutsSchedule`
  * Add support for `Crypto` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `Subscriptions` on `CheckoutSessionPaymentMethodOptionsKlarnaParams`, `PaymentIntentConfirmPaymentMethodOptionsKlarnaParams`, and `PaymentIntentPaymentMethodOptionsKlarnaParams`
  * Add support for `BillingMode` on `CheckoutSessionSubscriptionDataParams`, `InvoiceCreatePreviewScheduleDetailsParams`, `InvoiceCreatePreviewSubscriptionDetailsParams`, `QuoteSubscriptionDataParams`, `QuoteSubscriptionData`, `SubscriptionParams`, `SubscriptionScheduleParams`, `SubscriptionSchedule`, and `Subscription`
  * Change type of `ConfirmationTokenPaymentMethodOptionsCardInstallmentsPlan.Type`, `ConfirmationTokenPaymentMethodOptionsCardInstallmentsPlanParams.Type`, `InvoicePaymentSettingsPaymentMethodOptionsCardInstallmentsPlanParams.Type`, `PaymentIntentConfirmPaymentMethodOptionsCardInstallmentsPlanParams.Type`, `PaymentIntentPaymentMethodOptionsCardInstallmentsPlan.Type`, and `PaymentIntentPaymentMethodOptionsCardInstallmentsPlanParams.Type` from `literal('fixed_count')` to `enum('bonus'|'fixed_count'|'revolving')`
  * Add support for new value `buut` on enum `ConfirmationTokenPaymentMethodPreviewIdeal.Bank`
  * Add support for new value `BUUTNL2A` on enum `ConfirmationTokenPaymentMethodPreviewIdeal.BIC`
  * Add support for new value `crypto` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Change type of `Dispute.EnhancedEligibilityTypes` from `literal('visa_compelling_evidence_3')` to `enum('visa_compelling_evidence_3'|'visa_compliance')`
  * Add support for new value `compliance` on enum `DisputePaymentMethodDetailsCard.CaseType`
  * Add support for new value `terminal.reader.action_updated` on enum `Event.Type`
  * Add support for `RelatedPerson` on `IdentityVerificationSessionParams` and `IdentityVerificationSession`
  * Add support for `Matching` on `IdentityVerificationSessionOptions`
  * Add support for new value `crypto` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `Klarna` on `MandatePaymentMethodDetails`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
  * Add support for `OnDemand` on `PaymentIntentConfirmPaymentMethodOptionsKlarnaParams` and `PaymentIntentPaymentMethodOptionsKlarnaParams`
  * Change type of `PaymentIntentConfirmPaymentMethodOptionsKlarnaParams.SetupFutureUsage`, `PaymentIntentPaymentMethodOptionsKlarna.SetupFutureUsage`, and `PaymentIntentPaymentMethodOptionsKlarnaParams.SetupFutureUsage` from `literal('none')` to `enum('none'|'off_session'|'on_session')`
  * Add support for `Ua` on `TaxRegistrationCountryOptionsParams` and `TaxRegistrationCountryOptions`
  * Change type of `TerminalLocationParams.DisplayName` from `string` to `emptyable(string)`
  * Add support for `CollectPaymentMethod` and `ConfirmPaymentIntent` on `TerminalReaderAction`
  * Add support for new values `collect_payment_method` and `confirm_payment_intent` on enum `TerminalReaderAction.Type`
  * Add support for `Status` on `TreasuryFinancialAccountListParams`
  * Add support for snapshot event `EventTypeTerminalReaderActionUpdated` with resource `TerminalReader`

## <a id="82-2-1"></a>82.2.1 - 2025-06-04
* [#2068](https://github.com/stripe/stripe-go/pull/2068) Deduplicate telemetry strings <!-- .hark/changes/2025-05-30_mbroshi_deduplicate-telemetry-strings.change.md -->
  * Fixes a bug where telemetry strings could have duplicate values
* [#2070](https://github.com/stripe/stripe-go/pull/2070) Fix failing telemetry test <!-- .hark/changes/2025-05-30_mbroshi_fix-failing-telemetry.change.md -->
* [#2073](https://github.com/stripe/stripe-go/pull/2073) Update `DisputeReason` to include value `noncompliant` <!-- .hark/changes/2025-06-04_helenye_update-disputereaso-include.change.md -->
  * Adds `noncompliant` to `DisputeReason` enum

## <a id="82-2-0"></a>82.2.0 - 2025-05-29
This release changes the pinned API version to `2025-05-28.basil`.

* [#2062](https://github.com/stripe/stripe-go/pull/2062) Adds CONTRIBUTING.md <!-- .hark/changes/2025-05-02_jar_adds-contributing-md.change.md -->
* [#2063](https://github.com/stripe/stripe-go/pull/2063) Update generated code <!-- .hark/changes/2025-05-27_stripe-openapi_update-generated-code.change.md -->
  * Add support for `AttachPayment` method on resource `Invoice`
  * Add support for `CollectInputs` method on resource `TerminalReader`
  * Add support for `SucceedInputCollection` and `TimeoutInputCollection` test helper methods on resource `TerminalReader`
  * Add support for `PixPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `DisputesList` and `PaymentDisputes` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `RefundAndDisputePrefunding` on `Balance`
  * Add support for `BalanceType` on `BalanceTransaction`
  * Add support for `Location` and `Reader` on `ChargePaymentMethodDetailsAffirm` and `ChargePaymentMethodDetailsWechatPay`
  * Add support for `PaymentMethodRemove` on `CheckoutSessionSavedPaymentMethodOptionsParams`
  * Add support for `SetupFutureUsage` on `CheckoutSessionPaymentMethodOptionsNaverPay`
  * Add support for `PostPaymentAmount` and `PrePaymentAmount` on `CreditNote`
  * Add support for new value `mixed` on enum `CreditNote.Type`
  * Add support for new value `invoice_payment.paid` on enum `Event.Type`
  * Add support for `Sex`, `UnparsedPlaceOfBirth`, and `UnparsedSex` on `IdentityVerificationReportDocument` and `IdentityVerificationSessionVerifiedOutputs`
  * Add support for `BillingThresholds` on `InvoiceCreatePreviewScheduleDetailsPhaseItemParams`, `InvoiceCreatePreviewScheduleDetailsPhaseParams`, `InvoiceCreatePreviewSubscriptionDetailsItemParams`, `SubscriptionItemParams`, `SubscriptionItem`, `SubscriptionParams`, `SubscriptionScheduleDefaultSettingsParams`, `SubscriptionScheduleDefaultSettings`, `SubscriptionSchedulePhaseItemParams`, `SubscriptionSchedulePhaseItem`, `SubscriptionSchedulePhaseParams`, `SubscriptionSchedulePhase`, and `Subscription`
  * Add support for `Satispay` on `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptionsParams`, and `PaymentIntentPaymentMethodOptions`
  * Add support for `CaptureMethod` on `PaymentIntentPaymentMethodOptionsBillie`
  * Add support for `KakaoPay`, `KrCard`, `NaverPay`, `Payco`, and `SamsungPay` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`
  * Add support for `NetworkDeclineCode` on `RefundDestinationDetailsPaypal`
  * Add support for `Metadata` on `TaxCalculationLineItemParams` and `TaxCalculationLineItem`
  * Add support for `ReturnURL` on `TerminalReaderActionProcessPaymentIntentProcessConfig` and `TerminalReaderProcessPaymentIntentProcessConfigParams`
  * Add support for `CollectInputs` on `TerminalReaderAction`
  * Add support for new value `collect_inputs` on enum `TerminalReaderAction.Type`
  * Add support for new value `simulated_stripe_s700` on enum `TerminalReader.DeviceType`
  * Add support for snapshot event `EventTypeInvoicePaymentPaid` with resource `InvoicePayment`
  * Add support for error code `forwarding_api_upstream_error` on `Error`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`

## <a id="82-1-0"></a>82.1.0 - 2025-04-30
This release changes the pinned API version to `2025-04-30.basil`.

### 🎉 Introducing new Stripe Client
Starting with v82.1, the new `stripe.Client` type is replacing `client.API` to provide a more ergonomic, consistent, and less error-prone experience. You create the former using `stripe.NewClient(stripeKey)`. It’s almost a drop-in replacement, except for the differences listed below.

1. Service method names now align with Stripe API docs. The `stripe.Client` uses `Create`, `Retrieve`, `Update`, and `Delete` (instead of `New`, `Get`, `Update`, and `Del`).
2. The first argument of each service method is a `context.Context`.
3. Parameter objects are now method-specific. For example, `CustomerCreateParams` and `CustomerDeleteParams` instead of simply `CustomerParams`. This allows us to put the right fields in the right methods at compile time.
4. Services are all version-namespaced for symmetry. E.g. `stripeClient.V1BillingMeterEvents` and `stripeClient.V2BillingMeterEvents`.
5. `List` methods return an `iter.Seq2`, so they can be ranged over without explicit calls to `Next`, `Current`, and `Err`.

  ### 🎉 Native support in Go for V2 APIs
```go
params := &stripe.V2CoreEventListParams{ObjectID: stripe.String("mtr_123")}
for event, err := range sc.V2CoreEvents.List(context.TODO(), params) {
  // handle err
  // process event object
}
```

More details can be found at https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client

* [#2018](https://github.com/stripe/stripe-go/pull/2018) Backport beta fixes <!-- .hark/changes/2025-04-08_xavdid_backport-beta-fixes.change.md -->
* [#1916](https://github.com/stripe/stripe-go/pull/1916) perf: do not computing signature when timestamp is not valid <!-- .hark/changes/2025-04-14_mbroshi_perf-do-computing.change.md -->
* [#1860](https://github.com/stripe/stripe-go/pull/1860) fix: typo in error <!-- .hark/changes/2025-04-15_mbroshi_fix-typo-error.change.md -->
* [#2022](https://github.com/stripe/stripe-go/pull/2022) Improved handling for enums in params <!-- .hark/changes/2025-04-18_mbroshi_improved-handling-enums.change.md -->
  * You can now pass `string` enums into `stripe.String`. For example, `stripe.String(stripe.CurrencyUSD)` instead of `stripe.String(string(stripe.CurrencyUSD))`
* All V2 APIs are now supported natively through the `stripe.Client` <!-- .hark/changes/2025-04-30_unknown_all-v2-apis.change.md -->
* [#2029](https://github.com/stripe/stripe-go/pull/2029) Update generated code <!-- .hark/changes/2025-04-24_stripe-openapi_update-generated-code.change.md -->
  * Add support for `MinorityOwnedBusinessDesignation` on `AccountBusinessProfileParams` and `AccountBusinessProfile`
  * Add support for `RegistrationDate` on `AccountCompanyParams`, `AccountCompany`, and `TokenAccountCompanyParams`
  * Add support for `USCfpbData` on `AccountParams`, `PersonParams`, `Person`, and `TokenPersonParams`
  * Add support for new value `tax_id_prohibited` on enums `InvoiceLastFinalizationError.Code`, `PaymentIntentLastPaymentError.Code`, `SetupAttemptSetupError.Code`, `SetupIntentLastSetupError.Code`, and `StripeError.Code`
  * Add support for new value `verification_legal_entity_structure_mismatch` on enums `BankAccountFutureRequirementsErrors.Code` and `BankAccountRequirementsErrors.Code`
  * Add support for `TaxID` on `ChargeBillingDetails`, `ConfirmationTokenPaymentMethodDataBillingDetailsParams`, `ConfirmationTokenPaymentMethodPreviewBillingDetails`, `PaymentIntentConfirmPaymentMethodDataBillingDetailsParams`, `PaymentIntentPaymentMethodDataBillingDetailsParams`, `PaymentMethodBillingDetailsParams`, `PaymentMethodBillingDetails`, `SetupIntentConfirmPaymentMethodDataBillingDetailsParams`, `SetupIntentPaymentMethodDataBillingDetailsParams`, `TestHelpersConfirmationTokenPaymentMethodDataBillingDetailsParams`, and `TreasuryOutboundPaymentDestinationPaymentMethodDataBillingDetailsParams`
  * Add support for `WalletOptions` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `Provider` on `CheckoutSessionAutomaticTax`, `InvoiceAutomaticTax`, and `QuoteAutomaticTax`
  * Add support for new values `aw_tin`, `az_tin`, `bd_bin`, `bf_ifu`, `bj_ifu`, `cm_niu`, `cv_nif`, `et_tin`, `kg_tin`, and `la_tin` on enums `CheckoutSessionCustomerDetailsTaxIds.Type`, `TaxCalculationCustomerDetailsTaxId.Type`, `TaxId.Type`, and `TaxTransactionCustomerDetailsTaxId.Type`
  * Add support for `PaymentMethodOptions` on `ConfirmationTokenParams` and `TestHelpersConfirmationTokenParams`
  * Add support for `Installments` on `ConfirmationTokenPaymentMethodOptionsCard`
  * Add support for `Context` on `Event`
  * Add support for new value `affirm` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `Billie` on `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptionsParams`, and `PaymentIntentPaymentMethodOptions`
  * Add support for `Pix` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`
  * Add support for `Klarna` on `PaymentMethodDomain`
  * Add support for `PendingReason` on `Refund`
  * Add support for `Aw`, `Az`, `Bd`, `Bf`, `Bj`, `Cm`, `Cv`, `ET`, `In`, `Kg`, `La`, and `Ph` on `TaxRegistrationCountryOptionsParams` and `TaxRegistrationCountryOptions`

## <a id="82-0-0"></a>82.0.0 - 2025-04-01
This release changes the pinned API version to `2025-03-31.basil`.

* [#1992](https://github.com/stripe/stripe-go/pull/1992) Support for APIs in the new API version 2025-03-31.basil <!-- .hark/changes/2025-03-31_stripe-openapi_support-apis-new.change.md -->

  This release changes the pinned API version to `2025-03-31.basil`.

  ### ⚠️ Breaking changes due to changes in the Stripe API

  Please review details for the breaking changes and alternatives in the [Stripe API changelog](https://docs.stripe.com/changelog/basil) before upgrading.

  * Remove support for resources `UsageRecordSummary` and `UsageRecord`
  * Remove support for `New` method on resource `UsageRecord`
  * Remove support for `List` method on resource `UsageRecordSummary`
  * Remove support for `UpcomingLines` and `Upcoming` methods on resource `Invoice`
  * Remove support for `UsageRecordSummaries` method on resource `SubscriptionItem`
  * Remove support for `Invoice` on `Charge` and `PaymentIntent`
  * Remove support for `ShippingDetails` on `CheckoutSession`
  * Remove support for `Carrier`, `Phone`, and `TrackingNumber` on `CheckoutSessionCollectedInformationShippingDetails`
  * Remove support for `Refund` on `CreditNoteParams`, `CreditNotePreviewLinesParams`, `CreditNotePreviewParams`, and `CreditNote`
  * Remove support for `TaxAmounts` on `CreditNoteLineItem`, `CreditNote`, and `InvoiceLineItem`
  * Remove support for `AmountExcludingTax` and `UnitAmountExcludingTax` on `CreditNoteLineItem` and `InvoiceLineItem`
  * Remove support for `Coupon` on `CustomerParams`, `InvoiceCreatePreviewParams`, `InvoiceCreatePreviewScheduleDetailsPhasesParams`, `SubscriptionParams`, `SubscriptionSchedulePhasesParams`, and `SubscriptionSchedulePhases`
  * Remove support for `PromotionCode` on `CustomerParams` and `SubscriptionParams`
  * Remove support for `Price` on `InvoiceAddLinesLinesParams`, `InvoiceItemParams`, `InvoiceItem`, `InvoiceLineItemParams`, `InvoiceLineItem`, and `InvoiceUpdateLinesLinesParams`
  * Remove support for `BillingThresholds` on `InvoiceCreatePreviewScheduleDetailsPhasesItemsParams`, `InvoiceCreatePreviewScheduleDetailsPhasesParams`, `InvoiceCreatePreviewSubscriptionDetailsItemsParams`, `SubscriptionItemParams`, `SubscriptionItem`, `SubscriptionItemsParams`, `SubscriptionParams`, `SubscriptionScheduleDefaultSettingsParams`, `SubscriptionScheduleDefaultSettings`, `SubscriptionSchedulePhasesItemsParams`, `SubscriptionSchedulePhasesItems`, `SubscriptionSchedulePhasesParams`, `SubscriptionSchedulePhases`, and `Subscription`
  * Remove support for `ApplicationFeeAmount`, `Charge`, `PaidOutOfBand`, `Paid`, `PaymentIntent`, `Quote`, `Subscription`, `SubscriptionDetails`, `SubscriptionProrationDate`, `Tax`, `TotalTaxAmounts`, and `TransferData` on `Invoice`
  * Remove support for `Discount` on `Invoice` and `Subscription`
  * Remove support for `InvoiceItem`, `ProrationDetails`, `Proration`, `TaxRates`, and `Type` on `InvoiceLineItem`
  * Remove support for `Plan` and `SubscriptionItem` on `InvoiceItem` and `InvoiceLineItem`
  * Remove support for `UnitAmount` on `InvoiceItemParams` and `InvoiceItem`
  * Remove support for `Subscription` and `UnitAmountDecimal` on `InvoiceItem`
  * Remove support for `NaverPay` on `PaymentMethodParams`
  * Remove support for `AggregateUsage` on `PlanParams`, `Plan`, `PriceRecurringParams`, and `PriceRecurring`
  * Remove support for `CurrentPeriodEnd` and `CurrentPeriodStart` on `Subscription`

  ### ⚠️ Other Breaking changes in the SDK

  * [#1999](https://github.com/stripe/stripe-go/pull/1999) Upgrade to go 1.18
      * Go version 1.18 or later is now required to address security vulnerabilities in Go <= 1.17. In particular, HTTP/2 is enabled now by default for all users (it was disabled for Go <= 1.14).
  * [#1998](https://github.com/stripe/stripe-go/pull/1998) Breaking changes to support V2
      * Renamed the `stripe.Amount` type in the `stripe.Balance` object to `stripe.BalanceAmount`
      * Changed the signature of the `CallRaw` method in the `stripe.Backend` interface to accept a `[]byte` instead of `*form.Values` in its fourth argument. Call sites can safely replace a `*form.Values` argument `v` with `[]byte(v.Encode())` (`Encode` is `nil`-safe).

  ### Additions to Stripe API

  * Add support for new resource `InvoicePayment`
  * Add support for `Get` and `List` methods on resource `InvoicePayment`
  * Add support for `BilliePayments`, `NzBankAccountBECSDebitPayments`, and `SatispayPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `HostedPaymentMethodSave` on `AccountSettingsInvoicesParams` and `AccountSettingsInvoices`
  * Add support for `Invoices` on `AccountSettingsParams`
  * Add support for new values `forwarding_api_retryable_upstream_error` and `setup_intent_mobile_wallet_unsupported` on enums `InvoiceLastFinalizationError.Code`, `PaymentIntentLastPaymentError.Code`, `SetupAttemptSetupError.Code`, `SetupIntentLastSetupError.Code`, and `StripeError.Code`
  * Add support for new values `stripe_balance_payment_debit_reversal` and `stripe_balance_payment_debit` on enum `BalanceTransaction.Type`
  * Add support for new values `information_missing`, `invalid_signator`, `verification_failed_authorizer_authority`, and `verification_rejected_ownership_exemption_reason` on enums `BankAccountFutureRequirementsErrors.Code` and `BankAccountRequirementsErrors.Code`
  * Add support for new value `last` on enum `BillingMeterDefaultAggregation.Formula`
  * Add support for `PresentmentDetails` on `Charge`, `CheckoutSession`, `PaymentIntent`, and `Refund`
  * Add support for `Billie` and `Satispay` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `NzBankAccount` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `MandatePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `OptionalItems` on `CheckoutSessionParams`, `CheckoutSession`, `PaymentLinkParams`, and `PaymentLink`
  * Add support for `Permissions` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `ShippingOptions` on `CheckoutSessionParams`
  * Add support for new value `custom` on enum `CheckoutSession.UIMode`
  * Add support for `BuyerID` on `ConfirmationTokenPaymentMethodPreviewNaverPay` and `PaymentMethodNaverPay`
  * Add support for new values `billie`, `nz_bank_account`, and `satispay` on enums `ConfirmationTokenPaymentMethodPreview.Type` and `PaymentMethod.Type`
  * Add support for `Refunds` on `CreditNoteParams`, `CreditNotePreviewLinesParams`, `CreditNotePreviewParams`, and `CreditNote`
  * Add support for `TotalTaxes` on `CreditNote` and `Invoice`
  * Add support for `Taxes` on `CreditNoteLineItem` and `InvoiceLineItem`
  * Add support for `TaxabilityReason` on `InvoiceAddLinesLinesTaxAmountsParams`, `InvoiceLineItemTaxAmountsParams`, and `InvoiceUpdateLinesLinesTaxAmountsParams`
  * Add support for `JurisdictionLevel` on `InvoiceAddLinesLinesTaxAmountsTaxRateDataParams`, `InvoiceLineItemTaxAmountsTaxRateDataParams`, and `InvoiceUpdateLinesLinesTaxAmountsTaxRateDataParams`
  * Add support for `AmountOverpaid`, `ConfirmationSecret`, and `Payments` on `Invoice`
  * Add support for `Parent` on `InvoiceItem`, `InvoiceLineItem`, and `Invoice`
  * Add support for new values `klarna` and `nz_bank_account` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `SubscriptionPaymentSettings.PaymentMethodTypes`
  * Add support for `CheckoutSession` on `CustomerBalanceTransaction`
  * Add support for new values `checkout_session_subscription_payment_canceled` and `checkout_session_subscription_payment` on enum `CustomerBalanceTransaction.Type`
  * Add support for new value `invoice.overpaid` on enum `Event.Type`
  * Add support for `Pricing` on `InvoiceAddLinesLinesParams`, `InvoiceItemParams`, `InvoiceItem`, `InvoiceLineItemParams`, `InvoiceLineItem`, and `InvoiceUpdateLinesLinesParams`
  * Add support for `Wifi` on `TerminalConfigurationParams` and `TerminalConfiguration`
  * Add support for `NzBankTransfer` on `RefundDestinationDetails`
  * Add support for new value `canceled` on enum `Review.ClosedReason`
  * Add support for `CurrentPeriodEnd` and `CurrentPeriodStart` on `SubscriptionItem`
  * Add support for `NaverPay` on `MandatePaymentMethodDetails` and `SetupAttemptPaymentMethodDetails`
  * Add support for `SetupFutureUsage` on `PaymentIntentConfirmPaymentMethodOptionsNaverPayParams`, `PaymentIntentPaymentMethodOptionsNaverPayParams`, and `PaymentIntentPaymentMethodOptionsNaverPay`
  * Add support for new value `expired` on enum `PaymentIntent.CancellationReason`
  * Add support for `DefaultValue` on `PaymentLinkCustomFieldsDropdownParams`, `PaymentLinkCustomFieldsDropdown`, `PaymentLinkCustomFieldsNumericParams`, `PaymentLinkCustomFieldsNumeric`, `PaymentLinkCustomFieldsTextParams`, and `PaymentLinkCustomFieldsText`
  * Add support for new values `billie` and `satispay` on enum `PaymentLink.PaymentMethodTypes`

## <a id="81-4-0"></a>81.4.0 - 2025-02-24
This release changes the pinned API version to `2025-02-24.acacia`.

* [#1983](https://github.com/stripe/stripe-go/pull/1983) Add GetParams methods to root params objects <!-- .hark/changes/2025-02-05_mbroshi_add-getparams-methods.change.md -->
  * Adds `nil`-safe `GetParams` methods to all top-level Params structs
* [#1984](https://github.com/stripe/stripe-go/pull/1984) Revert "Add GetParams methods to root params objects" <!-- .hark/changes/2025-02-06_mbroshi_revert-add-getparams.change.md -->
* [#1982](https://github.com/stripe/stripe-go/pull/1982) Add usage data for stripe client usage <!-- .hark/changes/2025-02-07_mbroshi_add-usage-data.change.md -->
  * Add telemetry for usage of the Stripe Client
* [#1985](https://github.com/stripe/stripe-go/pull/1985) Add Stripe Client to example tests <!-- .hark/changes/2025-02-08_mbroshi_add-stripe-client.change.md -->
* [#1988](https://github.com/stripe/stripe-go/pull/1988) add codeowners file <!-- .hark/changes/2025-02-13_xavdid_add-codeowners-file.change.md -->
* [#1986](https://github.com/stripe/stripe-go/pull/1986) Update generated code <!-- .hark/changes/2025-02-24_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Prices` on `BillingCreditBalanceSummaryFilterApplicabilityScopeParams`, `BillingCreditGrantApplicabilityConfigScopeParams`, and `BillingCreditGrantApplicabilityConfigScope`
  * Add support for `Priority` on `BillingCreditGrantParams` and `BillingCreditGrant`
  * Add support for `TargetDate` on `CheckoutSessionPaymentMethodOptionsAcssDebitParams`, `CheckoutSessionPaymentMethodOptionsAcssDebit`, `CheckoutSessionPaymentMethodOptionsAuBecsDebitParams`, `CheckoutSessionPaymentMethodOptionsAuBecsDebit`, `CheckoutSessionPaymentMethodOptionsBacsDebitParams`, `CheckoutSessionPaymentMethodOptionsBacsDebit`, `CheckoutSessionPaymentMethodOptionsSepaDebitParams`, `CheckoutSessionPaymentMethodOptionsSepaDebit`, `CheckoutSessionPaymentMethodOptionsUsBankAccountParams`, `CheckoutSessionPaymentMethodOptionsUsBankAccount`, `PaymentIntentConfirmPaymentMethodOptionsAcssDebitParams`, `PaymentIntentConfirmPaymentMethodOptionsAuBecsDebitParams`, `PaymentIntentConfirmPaymentMethodOptionsBacsDebitParams`, `PaymentIntentConfirmPaymentMethodOptionsSepaDebitParams`, `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsAcssDebitParams`, `PaymentIntentPaymentMethodOptionsAcssDebit`, `PaymentIntentPaymentMethodOptionsAuBecsDebitParams`, `PaymentIntentPaymentMethodOptionsAuBecsDebit`, `PaymentIntentPaymentMethodOptionsBacsDebitParams`, `PaymentIntentPaymentMethodOptionsBacsDebit`, `PaymentIntentPaymentMethodOptionsSepaDebitParams`, `PaymentIntentPaymentMethodOptionsSepaDebit`, `PaymentIntentPaymentMethodOptionsUsBankAccountParams`, and `PaymentIntentPaymentMethodOptionsUsBankAccount`
  * Add support for `Restrictions` on `CheckoutSessionPaymentMethodOptionsCardParams` and `CheckoutSessionPaymentMethodOptionsCard`
  * Add support for `CollectedInformation` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `Metadata` on `ProductDefaultPriceDataParams`

## <a id="81-3-1"></a>81.3.1 - 2025-02-03
* ⚠️ [#1980](https://github.com/stripe/stripe-go/pull/1980) Update generated code <!-- .hark/changes/2025-02-03_stripe-openapi_update-generated-code.change.md -->
  * ⚠️  Fix acronym `JPY` in TerminalConfiguration that were not correctly capitalized

## <a id="81-3-0"></a>81.3.0 - 2025-01-27
This release changes the pinned API version to `2025-01-27.acacia`.

* [#1962](https://github.com/stripe/stripe-go/pull/1962) Added pull request template <!-- .hark/changes/2024-12-19_jar_added-pull-request.change.md -->
* [#1967](https://github.com/stripe/stripe-go/pull/1967) Added CONTRIBUTING.md file <!-- .hark/changes/2025-01-16_jar_added-contributing-md.change.md -->
* [#1964](https://github.com/stripe/stripe-go/pull/1964) add justfile, update readme, remove coveralls <!-- .hark/changes/2025-01-16_xavdid_add-justfile-update.change.md -->
* [#1970](https://github.com/stripe/stripe-go/pull/1970) fix justfile ordering bug <!-- .hark/changes/2025-01-16_xavdid_fix-justfile-ordering.change.md -->
* [#1969](https://github.com/stripe/stripe-go/pull/1969) pin CI and fix formatting <!-- .hark/changes/2025-01-16_xavdid_pin-ci-fix.change.md -->
* [#1965](https://github.com/stripe/stripe-go/pull/1965) Update generated code <!-- .hark/changes/2025-01-27_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Close` method on resource `Treasury.FinancialAccount`
  * Add support for `PayByBankPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `DirectorshipDeclaration` and `OwnershipExemptionReason` on `AccountCompanyParams`, `AccountCompany`, and `TokenAccountCompanyParams`
  * Add support for `ProofOfUltimateBeneficialOwnership` on `AccountDocumentsParams`
  * Add support for `FinancialAccount` on `AccountSessionComponentsParams`, `AccountSessionComponents`, and `TreasuryOutboundTransferDestinationPaymentMethodDetails`
  * Add support for `FinancialAccountTransactions`, `IssuingCard`, and `IssuingCardsList` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `AdviceCode` on `ChargeOutcome`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`
  * Add support for `PayByBank` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `Country` on `ChargePaymentMethodDetailsPaypal`, `ConfirmationTokenPaymentMethodPreviewPaypal`, and `PaymentMethodPaypal`
  * Add support for `Discounts` on `CheckoutSession`
  * Add support for new value `SD` on enums `CheckoutSessionShippingAddressCollectionAllowedCountries` and `PaymentLinkShippingAddressCollectionAllowedCountries`
  * Add support for new value `pay_by_bank` on enums `ConfirmationTokenPaymentMethodPreviewType` and `PaymentMethodType`
  * Add support for `PhoneNumberCollection` on `PaymentLinkParams`
  * Add support for new value `pay_by_bank` on enum `PaymentLinkPaymentMethodTypes`
  * Add support for `Jpy` on `TerminalConfigurationTippingParams` and `TerminalConfigurationTipping`
  * Add support for `Nickname` on `TreasuryFinancialAccountParams` and `TreasuryFinancialAccount`
  * Add support for `ForwardingSettings` on `TreasuryFinancialAccountParams`
  * Add support for `IsDefault` on `TreasuryFinancialAccount`
  * Add support for `DestinationPaymentMethodData` on `TreasuryOutboundTransferParams`
  * Change type of `TreasuryOutboundTransferDestinationPaymentMethodDetailsType` from `literal('us_bank_account')` to `enum('financial_account'|'us_bank_account')`
  * Add support for `OutboundTransfer` on `TreasuryReceivedCreditLinkedFlowsSourceFlowDetails`
  * Add support for new value `outbound_transfer` on enum `TreasuryReceivedCreditLinkedFlowsSourceFlowDetailsType`

## <a id="81-2-0"></a>81.2.0 - 2024-12-18
This release changes the pinned API version to `2024-12-18.acacia`.

* [#1957](https://github.com/stripe/stripe-go/pull/1957) Update generated code <!-- .hark/changes/2024-12-18_stripe-openapi_update-generated-code.change.md -->
  * Add support for `NetworkAdviceCode` and `NetworkDeclineCode` on `ChargeOutcome`, `InvoiceLastFinalizationError`, `PaymentIntentLastPaymentError`, `SetupAttemptSetupError`, `SetupIntentLastSetupError`, and `StripeError`
  * Add support for new values `payout_minimum_balance_hold` and `payout_minimum_balance_release` on enum `BalanceTransactionType`
  * Add support for `CreditsApplicationInvoiceVoided` on `BillingCreditBalanceTransactionCredit`
  * Change type of `BillingCreditBalanceTransactionCreditType` from `literal('credits_granted')` to `enum('credits_application_invoice_voided'|'credits_granted')`
  * Add support for `AllowRedisplay` on `Card` and `Source`
  * Add support for `RegulatedStatus` on `Card`, `ChargePaymentMethodDetailsCard`, `ConfirmationTokenPaymentMethodPreviewCard`, and `PaymentMethodCard`
  * Add support for `Funding` on `ChargePaymentMethodDetailsAmazonPay` and `ChargePaymentMethodDetailsRevolutPay`
  * Add support for `NetworkTransactionID` on `ChargePaymentMethodDetailsCard`
  * Add support for `ReferencePrefix` on `CheckoutSessionPaymentMethodOptionsBacsDebitMandateOptionsParams`, `CheckoutSessionPaymentMethodOptionsBacsDebitMandateOptions`, `CheckoutSessionPaymentMethodOptionsSepaDebitMandateOptionsParams`, `CheckoutSessionPaymentMethodOptionsSepaDebitMandateOptions`, `PaymentIntentConfirmPaymentMethodOptionsBacsDebitMandateOptionsParams`, `PaymentIntentConfirmPaymentMethodOptionsSepaDebitMandateOptionsParams`, `PaymentIntentPaymentMethodOptionsBacsDebitMandateOptionsParams`, `PaymentIntentPaymentMethodOptionsBacsDebitMandateOptions`, `PaymentIntentPaymentMethodOptionsSepaDebitMandateOptionsParams`, `PaymentIntentPaymentMethodOptionsSepaDebitMandateOptions`, `SetupIntentConfirmPaymentMethodOptionsBacsDebitMandateOptionsParams`, `SetupIntentConfirmPaymentMethodOptionsSepaDebitMandateOptionsParams`, `SetupIntentPaymentMethodOptionsBacsDebitMandateOptionsParams`, `SetupIntentPaymentMethodOptionsBacsDebitMandateOptions`, `SetupIntentPaymentMethodOptionsSepaDebitMandateOptionsParams`, and `SetupIntentPaymentMethodOptionsSepaDebitMandateOptions`
  * Add support for new values `al_tin`, `am_tin`, `ao_tin`, `ba_tin`, `bb_tin`, `bs_tin`, `cd_nif`, `gn_nif`, `kh_tin`, `me_pib`, `mk_vat`, `mr_nif`, `np_pan`, `sn_ninea`, `sr_fin`, `tj_tin`, `ug_tin`, `zm_tin`, and `zw_tin` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, `TaxIdType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Add support for `VisaCompliance` on `DisputeEvidenceDetailsEnhancedEligibility`, `DisputeEvidenceEnhancedEvidenceParams`, and `DisputeEvidenceEnhancedEvidence`
  * Add support for new value `request_signature` on enum `ForwardingRequestReplacements`
  * Add support for `AccountHolderAddress` and `BankAddress` on `FundingInstructionsBankTransferFinancialAddressesIban`, `FundingInstructionsBankTransferFinancialAddressesSortCode`, `FundingInstructionsBankTransferFinancialAddressesSpei`, `FundingInstructionsBankTransferFinancialAddressesZengin`, `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesIban`, `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesSortCode`, `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesSpei`, and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesZengin`
  * Add support for `AccountHolderName` on `FundingInstructionsBankTransferFinancialAddressesSpei` and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesSpei`
  * Add support for `DisabledReason` on `InvoiceAutomaticTax`, `SubscriptionAutomaticTax`, `SubscriptionScheduleDefaultSettingsAutomaticTax`, and `SubscriptionSchedulePhasesAutomaticTax`
  * Add support for `TaxID` on `IssuingAuthorizationMerchantData` and `IssuingTransactionMerchantData`
  * Add support for `TrialPeriodDays` on `PaymentLinkSubscriptionDataParams`
  * Add support for `Al`, `Am`, `Ao`, `Ba`, `Bb`, `Bs`, `Cd`, `Gn`, `Kh`, `Me`, `Mk`, `Mr`, `Np`, `Pe`, `Sn`, `Sr`, `Tj`, `Ug`, `Uy`, `Zm`, and `Zw` on `TaxRegistrationCountryOptionsParams` and `TaxRegistrationCountryOptions`

## <a id="81-1-1"></a>81.1.1 - 2024-12-05
* [#1955](https://github.com/stripe/stripe-go/pull/1955) Temporarily add payment_method parameter to BankAccountParams <!-- .hark/changes/2024-12-05_helenye_temporarily-add-paymentmetho.change.md -->

## <a id="81-1-0"></a>81.1.0 - 2024-11-20
This release changes the pinned API version to `2024-11-20.acacia`.

* [#1951](https://github.com/stripe/stripe-go/pull/1951) Update generated code <!-- .hark/changes/2024-11-20_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Respond` test helper method on resource `Issuing.Authorization`
  * Add support for `Authorizer` on `AccountPersonsRelationshipParams` and `TokenPersonRelationshipParams`
  * Change type of `AccountFutureRequirementsDisabledReason` and `AccountRequirementsDisabledReason` from `string` to `enum`
  * Add support for `AdaptivePricing` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `MandateOptions` on `CheckoutSessionPaymentMethodOptionsBacsDebitParams`, `CheckoutSessionPaymentMethodOptionsBacsDebit`, `CheckoutSessionPaymentMethodOptionsSepaDebitParams`, and `CheckoutSessionPaymentMethodOptionsSepaDebit`
  * Add support for `RequestExtendedAuthorization`, `RequestIncrementalAuthorization`, `RequestMulticapture`, and `RequestOvercapture` on `CheckoutSessionPaymentMethodOptionsCardParams` and `CheckoutSessionPaymentMethodOptionsCard`
  * Add support for `CaptureMethod` on `CheckoutSessionPaymentMethodOptionsKakaoPayParams`, `CheckoutSessionPaymentMethodOptionsKrCardParams`, `CheckoutSessionPaymentMethodOptionsNaverPayParams`, `CheckoutSessionPaymentMethodOptionsPaycoParams`, and `CheckoutSessionPaymentMethodOptionsSamsungPayParams`
  * Add support for new value `li_vat` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, `TaxIdType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Add support for new value `subscribe` on enums `CheckoutSessionSubmitType` and `PaymentLinkSubmitType`
  * Add support for new value `financial_account_statement` on enum `FilePurpose`
  * Add support for `AccountHolderAddress`, `AccountHolderName`, `AccountType`, and `BankAddress` on `FundingInstructionsBankTransferFinancialAddressesAba`, `FundingInstructionsBankTransferFinancialAddressesSwift`, `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesAba`, and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesSwift`
  * Add support for `MerchantAmount` and `MerchantCurrency` on `IssuingAuthorizationParams`
  * Add support for `FraudChallenges` and `VerifiedByFraudChallenge` on `IssuingAuthorization`
  * Add support for new value `link` on enums `PaymentIntentPaymentMethodOptionsCardNetwork`, `SetupIntentPaymentMethodOptionsCardNetwork`, and `SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork`
  * Add support for `SubmitType` on `PaymentLinkParams`
  * Add support for `TraceID` on `Payout`
  * Add support for `NetworkDeclineCode` on `RefundDestinationDetailsBlik` and `RefundDestinationDetailsSwish`
  * Add support for new value `service_tax` on enums `TaxCalculationLineItemTaxBreakdownTaxRateDetailsTaxType`, `TaxCalculationShippingCostTaxBreakdownTaxRateDetailsTaxType`, `TaxCalculationTaxBreakdownTaxRateDetailsTaxType`, `TaxRateTaxType`, and `TaxTransactionShippingCostTaxBreakdownTaxRateDetailsTaxType`

## <a id="81-0-0"></a>81.0.0 - 2024-10-29
This release changes the pinned API version to `2024-10-28.acacia`.

Historically, when upgrading webhooks to a new API version, you also had to upgrade your SDK version. Your webhook's API version needed to match the API version pinned by the SDK you were using to ensure successful deserialization of events. With the `2024-09-30.acacia` release, Stripe follows a [new API release process](https://stripe.com/blog/introducing-stripes-new-api-release-process). As a result, you can safely upgrade your webhook endpoints to any API version within a biannual release (like `acacia`) without upgrading the SDK.

However, [a bug](https://github.com/stripe/stripe-go/pull/1940) in the `80.x.y` SDK releases meant that webhook version upgrades from the SDK's pinned `2024-09-30.acacia` version to the new `2024-10-28.acacia` version would fail. Therefore, we are shipping SDK support for `2024-10-28.acacia` as a major version to enforce the idea that an SDK upgrade is also required. Future API versions in the `acacia` line will be released as minor versions.

* [#1931](https://github.com/stripe/stripe-go/pull/1931) Update generated code <!-- .hark/changes/2024-10-29_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `V2.EventDestinations`
  * Add support for `New`, `Retrieve`, `Update`, `List`, `Delete`, `Disable`, `Enable` and `Ping` methods on resource `V2.EventDestinations`
  * Add support for `SubmitCard` test helper method on resource `Issuing.Card`
  * Add support for `Groups` on `AccountParams` and `Account`
  * Add support for `AlmaPayments`, `KakaoPayPayments`, `KrCardPayments`, `NaverPayPayments`, `PaycoPayments`, and `SamsungPayPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `DisableStripeUserAuthentication` on `AccountSessionComponentsAccountManagementFeaturesParams`, `AccountSessionComponentsAccountManagementFeatures`, `AccountSessionComponentsAccountOnboardingFeaturesParams`, `AccountSessionComponentsAccountOnboardingFeatures`, `AccountSessionComponentsBalancesFeaturesParams`, `AccountSessionComponentsBalancesFeatures`, `AccountSessionComponentsNotificationBannerFeaturesParams`, `AccountSessionComponentsNotificationBannerFeatures`, `AccountSessionComponentsPayoutsFeaturesParams`, and `AccountSessionComponentsPayoutsFeatures`
  * Add support for `ScheduleAtPeriodEnd` on `BillingPortalConfigurationFeaturesSubscriptionUpdateParams` and `BillingPortalConfigurationFeaturesSubscriptionUpdate`
  * Add support for `Alma` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `RefundDestinationDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `KakaoPay` and `KrCard` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `MandatePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `NaverPay` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `Payco` and `SamsungPay` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for new values `by_tin`, `ma_vat`, `md_vat`, `tz_vat`, `uz_tin`, and `uz_vat` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, `TaxIdType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Add support for new values `alma`, `kakao_pay`, `kr_card`, `naver_pay`, `payco`, and `samsung_pay` on enums `ConfirmationTokenPaymentMethodPreviewType` and `PaymentMethodType`
  * Add support for `EnhancedEvidence` on `DisputeEvidenceParams` and `DisputeEvidence`
  * Add support for `EnhancedEligibilityTypes` on `Dispute`
  * Add support for `EnhancedEligibility` on `DisputeEvidenceDetails`
  * Add support for new values `issuing_transaction.purchase_details_receipt_updated` and `refund.failed` on enum `EventType`
  * Add support for `Metadata` on `ForwardingRequestParams` and `ForwardingRequest`
  * Add support for `AutomaticallyFinalizesAt` on `InvoiceParams`
  * Add support for new values `jp_credit_transfer`, `kakao_pay`, `kr_card`, `naver_pay`, and `payco` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for new value `alma` on enum `PaymentLinkPaymentMethodTypes`
  * Add support for `AmazonPay` on `PaymentMethodDomain`
  * Change type of `RefundNextActionDisplayDetails` from `nullable(RefundNextActionDisplayDetails)` to `RefundNextActionDisplayDetails`
  * Add support for new value `retail_delivery_fee` on enums `TaxCalculationLineItemTaxBreakdownTaxRateDetailsTaxType`, `TaxCalculationShippingCostTaxBreakdownTaxRateDetailsTaxType`, `TaxCalculationTaxBreakdownTaxRateDetailsTaxType`, `TaxRateTaxType`, and `TaxTransactionShippingCostTaxBreakdownTaxRateDetailsTaxType`
  * Add support for `FlatAmount` and `RateType` on `TaxCalculationTaxBreakdownTaxRateDetails` and `TaxRate`
  * Add support for `By`, `Cr`, `Ec`, `Ma`, `Md`, `RU`, `Rs`, `Tz`, and `Uz` on `TaxRegistrationCountryOptionsParams` and `TaxRegistrationCountryOptions`
  * Add support for new value `state_retail_delivery_fee` on enum `TaxRegistrationCountryOptionsUsType`
  * Add support for `Pln` on `TerminalConfigurationTippingParams` and `TerminalConfigurationTipping`

## <a id="80-2-1"></a>80.2.1 - 2024-10-29
* [#1940](https://github.com/stripe/stripe-go/pull/1940) Update webhook API version validation <!-- .hark/changes/2024-10-24_jar_update-webhook-api.change.md -->
  - Update webhook event processing to accept events from any API version within the supported major release

## <a id="80-2-0"></a>80.2.0 - 2024-10-09
* [#1929](https://github.com/stripe/stripe-go/pull/1929) , [#1933](https://github.com/stripe/stripe-go/pull/1933) Remove rawrequests Post, Get, and Delete in favor of rawrequests.Client <!-- .hark/changes/2024-10-08_jar_1933-remove-rawrequests.change.md -->
  * The individual `rawrequests` functions for Post, Get, and Delete methods are removed in favor of the client model which allows local configuration of backend and api key, which enables more flexible calls to new/preview/unsupported APIs.

## <a id="80-1-0"></a>80.1.0 - 2024-10-03
* [#1928](https://github.com/stripe/stripe-go/pull/1928) Update generated code <!-- .hark/changes/2024-10-03_stripe-openapi_update-generated-code.change.md -->
  * Remove the support for resource `Margin` that was accidentally made public in the last release

## <a id="80-0-0"></a>80.0.0 - 2024-10-01
This release changes the pinned API version to `2024-09-30.acacia`.

* [#1926](https://github.com/stripe/stripe-go/pull/1926) Support for APIs in the new API version 2024-09-30.acacia <!-- .hark/changes/2024-10-01_ramya_support-apis-new.change.md -->

  This release changes the pinned API version to `2024-09-30.acacia`. Please read the [API Changelog](https://docs.stripe.com/changelog/acacia#2024-09-30.acacia) and carefully review the API changes before upgrading.

  ### ⚠️ Breaking changes

  * Rename `usage_threshold_config` to `usage_threshold` on `BillingAlertParams` and `BillingAlert`
  * Remove support for `filter` on `BillingAlertParams` and `BillingAlert`. Use the filters on the `usage_threshold` instead
  * Remove support for `CustomerConsentCollected` on `TerminalReaderProcessSetupIntentParams`


  ### Additions
  * Add support for `CustomUnitAmount` on `ProductDefaultPriceDataParams`
  * Add support for `AllowRedisplay` on `TerminalReaderProcessPaymentIntentProcessConfigParams` and `TerminalReaderProcessSetupIntentParams`
  * Add support for new value `international_transaction` on enum `TreasuryReceivedCreditFailureCode`
  * Add method [RawRequest()](https://github.com/stripe/stripe-go/tree/master?tab=readme-ov-file#custom-requests) that takes a HTTP method type, url and relevant parameters to make requests to the Stripe API that are not yet supported in the SDK.

## <a id="79-12-0"></a>79.12.0 - 2024-09-18
* [#1919](https://github.com/stripe/stripe-go/pull/1919) Update generated code <!-- .hark/changes/2024-09-18_stripe-openapi_update-generated-code.change.md -->
  * Add support for new value `international_transaction` on enum `TreasuryReceivedDebitFailureCode`
* [#1918](https://github.com/stripe/stripe-go/pull/1918) Update generated code <!-- .hark/changes/2024-09-18_stripe-openapi_update-generated-code2.change.md -->
  * Add support for new value `verification_supportability` on enums `AccountFutureRequirementsErrorsCode`, `AccountRequirementsErrorsCode`, `BankAccountFutureRequirementsErrorsCode`, and `BankAccountRequirementsErrorsCode`
  * Add support for new value `terminal_reader_invalid_location_for_activation` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `PayerDetails` on `ChargePaymentMethodDetailsKlarna`
  * Add support for `AmazonPay` on `DisputePaymentMethodDetails`
  * Add support for new value `amazon_pay` on enum `DisputePaymentMethodDetailsType`
  * Add support for `AutomaticallyFinalizesAt` on `Invoice`
  * Add support for `StateSalesTax` on `TaxRegistrationCountryOptionsUsParams` and `TaxRegistrationCountryOptionsUs`

## <a id="79-11-0"></a>79.11.0 - 2024-09-12
* [#1912](https://github.com/stripe/stripe-go/pull/1912) Update generated code <!-- .hark/changes/2024-09-12_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `InvoiceRenderingTemplate`
  * Add support for `Archive`, `Get`, `List`, and `Unarchive` methods on resource `InvoiceRenderingTemplate`
  * Add support for `Required` on `CheckoutSessionTaxIdCollectionParams`, `CheckoutSessionTaxIdCollection`, `PaymentLinkTaxIdCollectionParams`, and `PaymentLinkTaxIdCollection`
  * Add support for `Template` on `CustomerInvoiceSettingsRenderingOptionsParams`, `CustomerInvoiceSettingsRenderingOptions`, `InvoiceRenderingParams`, and `InvoiceRendering`
  * Add support for `TemplateVersion` on `InvoiceRenderingParams` and `InvoiceRendering`
  * Add support for new value `submitted` on enum `IssuingCardShippingStatus`

## <a id="79-10-0"></a>79.10.0 - 2024-09-05
* [#1906](https://github.com/stripe/stripe-go/pull/1906) Update generated code <!-- .hark/changes/2024-09-05_stripe-openapi_update-generated-code.change.md -->
  * Add support for `SubscriptionItem` and `Subscription` on `BillingAlertFilterParams`

## <a id="79-9-0"></a>79.9.0 - 2024-08-29
* [#1910](https://github.com/stripe/stripe-go/pull/1910) Generate SDK for OpenAPI spec version 1230 <!-- .hark/changes/2024-08-29_ramya_generate-sdk-openapi.change.md -->
  * Add support for new value `hr_oib` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, `TaxIdType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Add support for new value `issuing_regulatory_reporting` on enum `FilePurpose`
  * Add support for `StatusDetails` on `TestHelpersTestClock`

## <a id="79-8-0"></a>79.8.0 - 2024-08-15
* [#1903](https://github.com/stripe/stripe-go/pull/1903) Use pinned version of staticcheck <!-- .hark/changes/2024-08-15_helenye_use-pinned-version.change.md -->
* [#1904](https://github.com/stripe/stripe-go/pull/1904) Update generated code <!-- .hark/changes/2024-08-15_stripe-openapi_update-generated-code.change.md -->
  * Add support for `AuthorizationCode` on `ChargePaymentMethodDetailsCard`
  * Add support for `Wallet` on `ChargePaymentMethodDetailsCardPresent`, `ConfirmationTokenPaymentMethodPreviewCardGeneratedFromPaymentMethodDetailsCardPresent`, `ConfirmationTokenPaymentMethodPreviewCardPresent`, `PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresent`, and `PaymentMethodCardPresent`
  * Add support for `MandateOptions` on `PaymentIntentConfirmPaymentMethodOptionsBacsDebitParams`, `PaymentIntentPaymentMethodOptionsBacsDebitParams`, and `PaymentIntentPaymentMethodOptionsBacsDebit`
  * Add support for `BACSDebit` on `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
  * Add support for `Chips` on `TreasuryOutboundPaymentTrackingDetailsUsDomesticWireParams`, `TreasuryOutboundPaymentTrackingDetailsUsDomesticWire`, `TreasuryOutboundTransferTrackingDetailsUsDomesticWireParams`, and `TreasuryOutboundTransferTrackingDetailsUsDomesticWire`

## <a id="79-7-0"></a>79.7.0 - 2024-08-08
* [#1899](https://github.com/stripe/stripe-go/pull/1899) Update generated code <!-- .hark/changes/2024-08-08_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Activate`, `Archive`, `Deactivate`, `Get`, `List`, and `New` methods on resource `Billing.Alert`
  * Add support for `Get` method on resource `Tax.Calculation`
  * Add support for new value `invalid_mandate_reference_prefix_format` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `Type` on `ChargePaymentMethodDetailsCardPresentOffline`, `ConfirmationTokenPaymentMethodPreviewCardGeneratedFromPaymentMethodDetailsCardPresentOffline`, `PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresentOffline`, and `SetupAttemptPaymentMethodDetailsCardPresentOffline`
  * Add support for `Offline` on `ConfirmationTokenPaymentMethodPreviewCardPresent` and `PaymentMethodCardPresent`
  * Add support for `RelatedCustomer` on `IdentityVerificationSessionListParams`, `IdentityVerificationSessionParams`, and `IdentityVerificationSession`
  * Add support for new value `girocard` on enums `PaymentIntentPaymentMethodOptionsCardNetwork`, `SetupIntentPaymentMethodOptionsCardNetwork`, and `SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork`
  * Add support for new value `financial_addresses.aba.forwarding` on enums `TreasuryFinancialAccountActiveFeatures`, `TreasuryFinancialAccountPendingFeatures`, and `TreasuryFinancialAccountRestrictedFeatures`

## <a id="79-6-0"></a>79.6.0 - 2024-08-01
* [#1895](https://github.com/stripe/stripe-go/pull/1895) Fixed config override with GetBackendWithConfig <!-- .hark/changes/2024-07-30_helenye_fixed-config-override.change.md -->
* ⚠️ [#1897](https://github.com/stripe/stripe-go/pull/1897) Update generated code <!-- .hark/changes/2024-08-01_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resources `Billing.AlertTriggered` and `Billing.Alert`
  * Add support for new value `charge_exceeds_transaction_limit` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * ⚠️ Remove support for `AuthorizationCode` on `ChargePaymentMethodDetailsCard`. This was accidentally released last week.
  * Add support for new value `billing.alert.triggered` on enum `EventType`

## <a id="79-5-0"></a>79.5.0 - 2024-07-25
* [#1896](https://github.com/stripe/stripe-go/pull/1896) Update generated code <!-- .hark/changes/2024-07-25_stripe-openapi_update-generated-code.change.md -->
  * Add support for `TaxRegistrations` and `TaxSettings` on `AccountSessionComponentsParams` and `AccountSessionComponents`
* [#1892](https://github.com/stripe/stripe-go/pull/1892) Update generated code <!-- .hark/changes/2024-07-25_stripe-openapi_update-generated-code2.change.md -->
  * Add support for `Update` method on resource `Checkout.Session`
  * Add support for `TransactionID` on `ChargePaymentMethodDetailsAffirm`
  * Add support for `BuyerID` on `ChargePaymentMethodDetailsBlik`
  * Add support for `AuthorizationCode` on `ChargePaymentMethodDetailsCard`
  * Add support for `BrandProduct` on `ChargePaymentMethodDetailsCardPresent`, `ConfirmationTokenPaymentMethodPreviewCardGeneratedFromPaymentMethodDetailsCardPresent`, `ConfirmationTokenPaymentMethodPreviewCardPresent`, `PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresent`, and `PaymentMethodCardPresent`
  * Add support for `NetworkTransactionID` on `ChargePaymentMethodDetailsCardPresent`, `ChargePaymentMethodDetailsInteracPresent`, `ConfirmationTokenPaymentMethodPreviewCardGeneratedFromPaymentMethodDetailsCardPresent`, and `PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresent`
  * Add support for `CaseType` on `DisputePaymentMethodDetailsCard`
  * Add support for new values `invoice.overdue` and `invoice.will_be_due` on enum `EventType`
  * Add support for `TWINT` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`

## <a id="79-4-0"></a>79.4.0 - 2024-07-18
* [#1888](https://github.com/stripe/stripe-go/pull/1888) Update changelog <!-- .hark/changes/2024-07-11_prathmesh_update-changelog.change.md -->
* [#1890](https://github.com/stripe/stripe-go/pull/1890) Update generated code <!-- .hark/changes/2024-07-18_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Customer` on `ConfirmationTokenPaymentMethodPreview`
  * Add support for new value `issuing_dispute.funds_rescinded` on enum `EventType`
  * Add support for new value `multibanco` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for new value `stripe_s700` on enum `TerminalReaderDeviceType`

## <a id="79-3-0"></a>79.3.0 - 2024-07-11
* ⚠️ [#1886](https://github.com/stripe/stripe-go/pull/1886) Update generated code <!-- .hark/changes/2024-07-11_stripe-openapi_update-generated-code.change.md -->
  * ⚠️ Remove support for values `billing_policy_remote_function_response_invalid`, `billing_policy_remote_function_timeout`, `billing_policy_remote_function_unexpected_status_code`, and `billing_policy_remote_function_unreachable` from enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`.
  * ⚠️ Remove support for value `payment_intent_fx_quote_invalid` from enum `StripeErrorCode`. The was mistakenly released last week.
  * Add support for `PaymentMethodOptions` on `ConfirmationToken`
  * Add support for `PaymentElement` on `CustomerSessionComponentsParams` and `CustomerSessionComponents`
  * Add support for `AddressValidation` on `IssuingCardShippingParams` and `IssuingCardShipping`
  * Add support for `Shipping` on `IssuingCardParams`

## <a id="79-2-0"></a>79.2.0 - 2024-07-05
* [#1881](https://github.com/stripe/stripe-go/pull/1881) Update generated code <!-- .hark/changes/2024-07-05_stripe-openapi_update-generated-code.change.md -->
  * Add support for `AddLines`, `RemoveLines`, and `UpdateLines` methods on resource `Invoice`
  * Add support for new value `payment_intent_fx_quote_invalid` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `PostedAt` on `TaxTransactionCreateFromCalculationParams` and `TaxTransaction`

## <a id="79-1-0"></a>79.1.0 - 2024-06-27
* [#1880](https://github.com/stripe/stripe-go/pull/1880) Add object param to list method for BankAccount/Card <!-- .hark/changes/2024-06-26_ramya_add-object-param.change.md -->
  * Add support to `object` in `BankAccountListParams` and `CardListParams`
* [#1879](https://github.com/stripe/stripe-go/pull/1879) Update generated code <!-- .hark/changes/2024-06-27_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Filters` on `CheckoutSessionPaymentMethodOptionsUsBankAccountFinancialConnections`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnections`, `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountFinancialConnections`, `SetupIntentConfirmPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `SetupIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `SetupIntentPaymentMethodOptionsUsBankAccountFinancialConnections`, `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnections`
  * Add support for `EmailType` on `CreditNoteParams`, `CreditNotePreviewLinesParams`, and `CreditNotePreviewParams`
  * Add support for `AccountSubcategories` on `FinancialConnectionsSessionFiltersParams` and `FinancialConnectionsSessionFilters`
  * Add support for new values `multibanco`, `twint`, and `zip` on enum `PaymentLinkPaymentMethodTypes`
  * Add support for `RebootWindow` on `TerminalConfigurationParams` and `TerminalConfiguration`

## <a id="79-0-0"></a>79.0.0 - 2024-06-24
This release changes the pinned API version to `2024-06-20`.

* [#1878](https://github.com/stripe/stripe-go/pull/1878) Update generated code <!-- .hark/changes/2024-06-24_stripe-openapi_update-generated-code.change.md -->

  This release changes the pinned API version to 2024-06-20. Please read the [API Changelog](https://docs.stripe.com/changelog/2024-06-20) and carefully review the API changes before upgrading.

  ### ⚠️ Breaking changes

    * Remove the unused resource `PlatformTaxFee`
    * Rename `VolumeDecimal` to `QuantityDecimal` on `IssuingTransactionPurchaseDetailsFuel`, `TestHelpersIssuingAuthorizationCapturePurchaseDetailsFuelParams`, `TestHelpersIssuingTransactionCreateForceCapturePurchaseDetailsFuelParams`, and `TestHelpersIssuingTransactionCreateUnlinkedRefundPurchaseDetailsFuelParams`

  ## Additions

  * Add support for `FinalizeAmount` test helper method on resource `Issuing.Authorization`
  * Add support for new value `ch_uid` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, `TaxIdType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Add support for `Fleet` on `IssuingAuthorizationParams`, `IssuingAuthorization`, `IssuingTransactionPurchaseDetails`, `TestHelpersIssuingAuthorizationCapturePurchaseDetailsParams`, `TestHelpersIssuingTransactionCreateForceCapturePurchaseDetailsParams`, and `TestHelpersIssuingTransactionCreateUnlinkedRefundPurchaseDetailsParams`
  * Add support for `Fuel` on `IssuingAuthorizationParams` and `IssuingAuthorization`
  * Add support for `IndustryProductCode` and `QuantityDecimal` on `IssuingTransactionPurchaseDetailsFuel`, `TestHelpersIssuingAuthorizationCapturePurchaseDetailsFuelParams`, `TestHelpersIssuingTransactionCreateForceCapturePurchaseDetailsFuelParams`, and `TestHelpersIssuingTransactionCreateUnlinkedRefundPurchaseDetailsFuelParams`
  * Add support for new values `card_canceled`, `card_expired`, `cardholder_blocked`, `insecure_authorization_method`, and `pin_blocked` on enum `IssuingAuthorizationRequestHistoryReason`

## <a id="78-12-0"></a>78.12.0 - 2024-06-17
* [#1876](https://github.com/stripe/stripe-go/pull/1876) Update generated code <!-- .hark/changes/2024-06-17_stripe-openapi_update-generated-code.change.md -->
  * Add support for `TaxIDCollection` on `PaymentLinkParams`
  * Add support for new value `mobilepay` on enum `PaymentLinkPaymentMethodTypes`

## <a id="78-11-0"></a>78.11.0 - 2024-06-13
* [#1871](https://github.com/stripe/stripe-go/pull/1871) Update generated code <!-- .hark/changes/2024-06-13_stripe-openapi_update-generated-code.change.md -->
  * Add support for `MultibancoPayments` and `TWINTPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `TWINT` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `Multibanco` on `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `RefundDestinationDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for new value `de_stn` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, `TaxIdType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Add support for new values `multibanco` and `twint` on enums `ConfirmationTokenPaymentMethodPreviewType` and `PaymentMethodType`
  * Add support for `MultibancoDisplayDetails` on `PaymentIntentNextAction`
  * Add support for `InvoiceSettings` on `Subscription`

## <a id="78-10-0"></a>78.10.0 - 2024-06-06
* [#1870](https://github.com/stripe/stripe-go/pull/1870) Update generated code <!-- .hark/changes/2024-06-06_stripe-openapi_update-generated-code.change.md -->
  * Add support for `GBBankTransferPayments`, `JPBankTransferPayments`, `MXBankTransferPayments`, `SEPABankTransferPayments`, and `USBankTransferPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for new value `swish` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`

## <a id="78-9-0"></a>78.9.0 - 2024-05-30
* [#1868](https://github.com/stripe/stripe-go/pull/1868) Update generated code <!-- .hark/changes/2024-05-30_stripe-openapi_update-generated-code.change.md -->
  * Add support for new value `verification_requires_additional_proof_of_registration` on enums `AccountFutureRequirementsErrorsCode`, `AccountRequirementsErrorsCode`, `BankAccountFutureRequirementsErrorsCode`, and `BankAccountRequirementsErrorsCode`
  * Add support for `DefaultValue` on `CheckoutSessionCustomFieldsDropdownParams`, `CheckoutSessionCustomFieldsDropdown`, `CheckoutSessionCustomFieldsNumericParams`, `CheckoutSessionCustomFieldsNumeric`, `CheckoutSessionCustomFieldsTextParams`, and `CheckoutSessionCustomFieldsText`
  * Add support for `GeneratedFrom` on `ConfirmationTokenPaymentMethodPreviewCard` and `PaymentMethodCard`
  * Add support for new values `issuing_personalization_design.activated`, `issuing_personalization_design.deactivated`, `issuing_personalization_design.rejected`, and `issuing_personalization_design.updated` on enum `EventType`

## <a id="78-8-0"></a>78.8.0 - 2024-05-23
* [#1864](https://github.com/stripe/stripe-go/pull/1864) Update generated code <!-- .hark/changes/2024-05-23_stripe-openapi_update-generated-code.change.md -->
  * Add support for `ExternalAccountCollection` on `AccountSessionComponentsBalancesFeaturesParams`, `AccountSessionComponentsBalancesFeatures`, `AccountSessionComponentsPayoutsFeaturesParams`, and `AccountSessionComponentsPayoutsFeatures`
  * Add support for new value `terminal_reader_invalid_location_for_payment` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `PaymentMethodRemove` on `CheckoutSessionSavedPaymentMethodOptions`

## <a id="78-7-0"></a>78.7.0 - 2024-05-16
* [#1862](https://github.com/stripe/stripe-go/pull/1862) Update generated code <!-- .hark/changes/2024-05-16_stripe-openapi_update-generated-code.change.md -->
  * Add support for `FeeSource` on `ApplicationFee`
  * Add support for `NetAvailable` on `BalanceInstantAvailable`
  * Add support for `PreferredLocales` on `ChargePaymentMethodDetailsCardPresent`, `ConfirmationTokenPaymentMethodPreviewCardPresent`, and `PaymentMethodCardPresent`
  * Add support for `Klarna` on `DisputePaymentMethodDetails`
  * Add support for new value `klarna` on enum `DisputePaymentMethodDetailsType`
  * Add support for `Archived` and `LookupKey` on `EntitlementsFeatureListParams`
  * Add support for `NoValidAuthorization` on `IssuingDisputeEvidenceParams` and `IssuingDisputeEvidence`
  * Add support for `LossReason` on `IssuingDispute`
  * Add support for new value `no_valid_authorization` on enum `IssuingDisputeEvidenceReason`
  * Add support for `Routing` on `PaymentIntentConfirmPaymentMethodOptionsCardPresentParams`, `PaymentIntentPaymentMethodOptionsCardPresentParams`, and `PaymentIntentPaymentMethodOptionsCardPresent`
  * Add support for `ApplicationFeeAmount` and `ApplicationFee` on `Payout`
  * Add support for `StripeS700` on `TerminalConfigurationParams` and `TerminalConfiguration`

## <a id="78-6-0"></a>78.6.0 - 2024-05-09
* [#1859](https://github.com/stripe/stripe-go/pull/1859) Update method descriptions to reflect OpenAPI <!-- .hark/changes/2024-05-06_helenye_update-method-descriptions.change.md -->
* [#1858](https://github.com/stripe/stripe-go/pull/1858) Update generated code <!-- .hark/changes/2024-05-09_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Update` test helper method on resources `Treasury.OutboundPayment` and `Treasury.OutboundTransfer`
  * Add support for `AllowRedisplay` on `ConfirmationTokenPaymentMethodPreview` and `PaymentMethod`
  * Add support for new values `treasury.outbound_payment.tracking_details_updated` and `treasury.outbound_transfer.tracking_details_updated` on enum `EventType`
  * Add support for `PreviewMode` on `InvoiceCreatePreviewParams`, `InvoiceUpcomingLinesParams`, and `InvoiceUpcomingParams`
  * Add support for `TrackingDetails` on `TreasuryOutboundPayment` and `TreasuryOutboundTransfer`

## <a id="78-5-0"></a>78.5.0 - 2024-05-02
* [#1856](https://github.com/stripe/stripe-go/pull/1856) Deprecate Go methods and Params <!-- .hark/changes/2024-05-02_prathmesh_deprecate-go-methods.change.md -->
  - Mark as deprecated the `Approve` and `Decline` methods on `issuing/authorization/client.go`.  Instead, [respond directly to the webhook request to approve an authorization](https://stripe.com/docs/issuing/controls/real-time-authorizations#authorization-handling).
  - Mark as deprecated the `persistent_token` property on `ConfirmationTokenPaymentMethodPreviewLink.persistent_token`, `PaymentIntentPaymentMethodOptionsLink`, `PaymentIntentPaymentMethodOptionsLinkParams`, `PaymentMethodLink`, `SetupIntentPaymentMethodOptionsCard`, `SetupIntentPaymentMethodOptionsLinkParams`. This is a legacy parameter that no longer has any function.
* [#1853](https://github.com/stripe/stripe-go/pull/1853) Update generated code <!-- .hark/changes/2024-05-02_stripe-openapi_update-generated-code.change.md -->
  * Add support for new value `shipping_address_invalid` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `Paypal` on `DisputePaymentMethodDetails`
  * Change type of `DisputePaymentMethodDetailsType` from `literal('card')` to `enum('card'|'paypal')`
  * Change type of `EntitlementsFeatureMetadataParams` from `map(string: string)` to `emptyable(map(string: string))`
  * Add support for `PaymentMethodTypes` on `PaymentIntentConfirmParams`
  * Add support for `ShipFromDetails` on `TaxCalculationParams`, `TaxCalculation`, and `TaxTransaction`
  * Add support for `Bh`, `Eg`, `Ge`, `Ke`, `Kz`, `Ng`, and `Om` on `TaxRegistrationCountryOptionsParams` and `TaxRegistrationCountryOptions`

## <a id="78-4-0"></a>78.4.0 - 2024-04-25
* [#1852](https://github.com/stripe/stripe-go/pull/1852) Update generated code <!-- .hark/changes/2024-04-25_stripe-openapi_update-generated-code.change.md -->
  * Add support for `SetupFutureUsage` on `CheckoutSessionPaymentMethodOptionsAmazonPay`, `CheckoutSessionPaymentMethodOptionsRevolutPay`, `PaymentIntentPaymentMethodOptionsAmazonPay`, and `PaymentIntentPaymentMethodOptionsRevolutPay`
  * Change type of `EntitlementsActiveEntitlementFeature` from `string` to `*EntitlementsFeature`
  * Remove support for inadvertently released identity verification features `Email` and `Phone` on `IdentityVerificationSessionOptionsParams`
  * Add support for new values `amazon_pay` and `revolut_pay` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for `AmazonPay` and `RevolutPay` on `MandatePaymentMethodDetails` and `SetupAttemptPaymentMethodDetails`
  * Add support for `EndingBefore`, `Limit`, and `StartingAfter` on `PaymentMethodConfigurationListParams`
  * Add support for `Mobilepay` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`

## <a id="78-3-0"></a>78.3.0 - 2024-04-18
* [#1849](https://github.com/stripe/stripe-go/pull/1849) Update generated code <!-- .hark/changes/2024-04-18_stripe-openapi_update-generated-code.change.md -->
  * Add support for `CreatePreview` method on resource `Invoice`
  * Add support for `PaymentMethodData` on `CheckoutSessionParams`
  * Add support for `SavedPaymentMethodOptions` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `Mobilepay` on `CheckoutSessionPaymentMethodOptionsParams` and `CheckoutSessionPaymentMethodOptions`
  * Add support for `AllowRedisplay` on `ConfirmationTokenPaymentMethodDataParams`, `CustomerListPaymentMethodsParams`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentMethodParams`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `ScheduleDetails` and `SubscriptionDetails` on `InvoiceUpcomingLinesParams` and `InvoiceUpcomingParams`

## <a id="78-2-0"></a>78.2.0 - 2024-04-16
* [#1847](https://github.com/stripe/stripe-go/pull/1847) Update generated code <!-- .hark/changes/2024-04-16_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `Entitlements.ActiveEntitlementSummary`
  * Add support for `Balances` and `PayoutsList` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for new value `entitlements.active_entitlement_summary.updated` on enum `EventType`
  * Remove support for `Config` on `ForwardingRequestParams` and `ForwardingRequest`. This field is no longer used by the Forwarding Request API.
  * Add support for `CaptureMethod` on `PaymentIntentConfirmPaymentMethodOptionsRevolutPayParams`, `PaymentIntentPaymentMethodOptionsRevolutPayParams`, and `PaymentIntentPaymentMethodOptionsRevolutPay`
  * Add support for `Swish` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`

## <a id="78-1-0"></a>78.1.0 - 2024-04-11
* [#1846](https://github.com/stripe/stripe-go/pull/1846) Update generated code <!-- .hark/changes/2024-04-11_stripe-openapi_update-generated-code.change.md -->
  * Add support for `AccountManagement` and `NotificationBanner` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `ExternalAccountCollection` on `AccountSessionComponentsAccountOnboardingFeaturesParams` and `AccountSessionComponentsAccountOnboardingFeatures`
  * Add support for new values `billing_policy_remote_function_response_invalid`, `billing_policy_remote_function_timeout`, `billing_policy_remote_function_unexpected_status_code`, and `billing_policy_remote_function_unreachable` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Change type of `BillingMeterEventAdjustmentCancel` from `BillingMeterResourceBillingMeterEventAdjustmentCancel` to `nullable(BillingMeterResourceBillingMeterEventAdjustmentCancel)`
  * Add support for `AmazonPay` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `RefundDestinationDetails`, `SetupIntentConfirmPaymentMethodDataParams`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodDataParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
  * Add support for new values `bh_vat`, `kz_bin`, `ng_tin`, and `om_vat` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, `TaxIdType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Add support for new value `ownership` on enums `CheckoutSessionPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `PaymentIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `SetupIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, and `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`
  * Add support for new value `amazon_pay` on enums `ConfirmationTokenPaymentMethodPreviewType` and `PaymentMethodType`
  * Add support for `NextRefreshAvailableAt` on `FinancialConnectionsAccountOwnershipRefresh`
  * Add support for new value `ownership` on enums `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPermissions` and `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPermissions`

## <a id="78-0-0"></a>78.0.0 - 2024-04-10
This release changes the pinned API version to `2024-04-10`.

* [#1841](https://github.com/stripe/stripe-go/pull/1841) Update generated code <!-- .hark/changes/2024-04-10_ramya_update-generated-code.change.md -->
  * This release changes the pinned API version to `2024-04-10`. Please read the [API Changelog](https://docs.stripe.com/changelog/2024-04-10) and carefully review the API changes before upgrading.

  ### ⚠️ Breaking changes

   * When no `x-stripe-should-retry` header is set in the response, the library now retries all requests with `status >= 500`, not just non-POST methods.
   * Change the type on the status of TerminalReader object from string to enum with values of `TerminalReaderStatusOffline` and `TerminalReaderStatusOnline`
   * Rename `Features` to `MarketingFeatures` on `ProductCreateOptions`, `ProductUpdateOptions`, and `Product`.

  #### ⚠️ Removal of enum values, properties and events that are no longer part of the publicly documented Stripe API
  * Remove `SubscriptionPause` from `BillingPortalConfigurationFeatures ` and `BillingPortalConfigurationFeaturesParams ` as the feature to pause subscription on the portal has been deprecated.
  * Remove deprecated values for the `BalanceTransactionType` enum by removing the below constants
      * `BalanceTransactionTypeObligationInbound`
      * `BalanceTransactionTypeObligationPayout`
      * `BalanceTransactionTypeObligationPayoutFailure`
      * `BalanceTransactionTypeObligationReversalOutbound`
   * Remove deprecated value for the `ClimateSupplierRemovalPathway` enum by removing the constant `ClimateSupplierRemovalPathwayVarious`
   * Remove deprecated events types
      * `EventTypeInvoiceItemUpdated`
      * `EventTypeOrderCreated`
      * `EventTypeRecipientCreated`
      * `EventTypeRecipientDeleted`
      * `EventTypeRecipientUpdated`
      * `EventTypeSKUCreated`
      * `EventTypeSKUDeleted`
   * Remove the field `RequestIncrementalAuthorization` on the `PaymentIntentPaymentMethodOptionsCardPresentParams` struct - this was shipped by mistake
   * Remove support for `id_bank_transfer`, `multibanco, netbanking`, `pay_by_bank`, and `upi` on `PaymentMethodConfiguration`.
   * Remove deprecated value for the `SetupIntentPaymentMethodOptionsCardRequestThreeDSecure` enum by removing the constant `SetupIntentPaymentMethodOptionsCardRequestThreeDSecureChallengeOnly`
   * Remove deprecated value for the `TaxRateTaxType` enum by removing the constant `TaxRateTaxTypeServiceTax`
   * Remove `PaymentIntentPaymentMethodData*Params` in favor of reusing existing `PaymentMethodData*Params` for all the payment method types.
      * Remove  `PaymentIntentPaymentMethodDataBLIKParams` in favor of `PaymentMethodDataBLIKParams`
      * Remove  `PaymentIntentPaymentMethodDataCashAppParams` in favor of `PaymentMethodDataCashAppParams`
      * Remove  `PaymentIntentPaymentMethodDataCustomerBalanceParams` in favor of `PaymentMethodDataCustomerBalanceParams`
      * Remove  `PaymentIntentPaymentMethodDataKonbiniParams` in favor of `PaymentMethodDataKonbiniParams`
      * Remove  `PaymentIntentPaymentMethodDataLinkParams` in favor of `PaymentMethodDataLinkParams`
      * Remove  `PaymentIntentPaymentMethodDataPayNowParams` in favor of `PaymentMethodDataPayNowParams`
      * Remove  `PaymentIntentPaymentMethodDataPaypalParams` in favor of `PaymentMethodDataPaypalParams`
      * Remove  `PaymentIntentPaymentMethodDataPixParams` in favor of `PaymentMethodDataPixParams`
      * Remove  `PaymentIntentPaymentMethodDataPromptPayParams` in favor of `PaymentMethodDataPromptPayParams`
      * Remove  `PaymentIntentPaymentMethodDataRevolutPayParams` in favor of `PaymentMethodDataRevolutPayParams`
      * Remove  `PaymentIntentPaymentMethodDataUSBankAccounParams` in favor of `PaymentMethodDataUSBankAccounParams`
      * Remove  `PaymentIntentPaymentMethodDataZipParams` in favor of `PaymentMethodDataZipParams`
   * Remove the legacy field `InvoiceRenderingOptionsParams` in `Invoice`, `InvoiceParams`. Use `InvoiceRenderingParams` instead.

## <a id="76-25-0"></a>76.25.0 - 2024-04-09
* [#1844](https://github.com/stripe/stripe-go/pull/1844) Update generated code <!-- .hark/changes/2024-04-09_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resources `Entitlements.ActiveEntitlement` and `Entitlements.Feature`
  * Add support for `Get` and `List` methods on resource `ActiveEntitlement`
  * Add support for `Get`, `List`, `New`, and `Update` methods on resource `Feature`
  * Add support for `Controller` on `AccountParams`
  * Add support for `Fees`, `Losses`, `RequirementCollection`, and `StripeDashboard` on `AccountController`
  * Add support for new value `none` on enum `AccountType`
  * Add support for `EventName` on `BillingMeterEventAdjustmentParams` and `BillingMeterEventAdjustment`
  * Add support for `Cancel` and `Type` on `BillingMeterEventAdjustment`

## <a id="76-24-0"></a>76.24.0 - 2024-04-04
* [#1838](https://github.com/stripe/stripe-go/pull/1838) Update generated code <!-- .hark/changes/2024-04-04_stripe-openapi_update-generated-code.change.md -->
  * Change type of `CheckoutSessionPaymentMethodOptionsSwishReferenceParams` from `emptyable(string)` to `string`
  * Add support for `SubscriptionItem` on `Discount`
  * Add support for `Email` and `Phone` on `IdentityVerificationReport`, `IdentityVerificationSessionOptionsParams`, `IdentityVerificationSessionOptions`, and `IdentityVerificationSessionVerifiedOutputs`
  * Add support for `VerificationFlow` on `IdentityVerificationReport`, `IdentityVerificationSessionParams`, and `IdentityVerificationSession`
  * Add support for new value `verification_flow` on enums `IdentityVerificationReportType` and `IdentityVerificationSessionType`
  * Add support for `ProvidedDetails` on `IdentityVerificationSessionParams` and `IdentityVerificationSession`
  * Add support for new values `email_unverified_other`, `email_verification_declined`, `phone_unverified_other`, and `phone_verification_declined` on enum `IdentityVerificationSessionLastErrorCode`
  * Add support for `PromotionCode` on `InvoiceDiscountsParams`, `InvoiceItemDiscountsParams`, and `QuoteDiscountsParams`
  * Add support for `Discounts` on `InvoiceUpcomingLinesSubscriptionItemsParams`, `InvoiceUpcomingSubscriptionItemsParams`, `QuoteLineItemsParams`, `SubscriptionAddInvoiceItemsParams`, `SubscriptionItemParams`, `SubscriptionItem`, `SubscriptionItemsParams`, `SubscriptionParams`, `SubscriptionSchedulePhasesAddInvoiceItemsParams`, `SubscriptionSchedulePhasesAddInvoiceItems`, `SubscriptionSchedulePhasesItemsParams`, `SubscriptionSchedulePhasesItems`, `SubscriptionSchedulePhasesParams`, `SubscriptionSchedulePhases`, and `Subscription`
  * Add support for `AllowedMerchantCountries` and `BlockedMerchantCountries` on `IssuingCardSpendingControlsParams`, `IssuingCardSpendingControls`, `IssuingCardholderSpendingControlsParams`, and `IssuingCardholderSpendingControls`
  * Add support for `Zip` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`
  * Add support for `Offline` on `SetupAttemptPaymentMethodDetailsCardPresent`
  * Add support for `CardPresent` on `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
  * Add support for new value `mobile_phone_reader` on enum `TerminalReaderDeviceType`

## <a id="76-23-0"></a>76.23.0 - 2024-03-28
* [#1830](https://github.com/stripe/stripe-go/pull/1830) Update generated code <!-- .hark/changes/2024-03-28_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resources `Billing.MeterEventAdjustment`, `Billing.MeterEvent`, and `Billing.Meter`
  * Add support for `Deactivate`, `Get`, `List`, `New`, `Reactivate`, and `Update` methods on resource `Meter`
  * Add support for `New` method on resources `MeterEventAdjustment` and `MeterEvent`
  * Add support for `AmazonPayPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for new value `verification_failed_representative_authority` on enums `AccountFutureRequirementsErrorsCode`, `AccountRequirementsErrorsCode`, `BankAccountFutureRequirementsErrorsCode`, and `BankAccountRequirementsErrorsCode`
  * Add support for `DestinationOnBehalfOfChargeManagement` on `AccountSessionComponentsPaymentDetailsFeaturesParams`, `AccountSessionComponentsPaymentDetailsFeatures`, `AccountSessionComponentsPaymentsFeaturesParams`, and `AccountSessionComponentsPaymentsFeatures`
  * Add support for `Mandate` on `ChargePaymentMethodDetailsUsBankAccount`, `TreasuryInboundTransferOriginPaymentMethodDetailsUsBankAccount`, `TreasuryOutboundPaymentDestinationPaymentMethodDetailsUsBankAccount`, and `TreasuryOutboundTransferDestinationPaymentMethodDetailsUsBankAccount`
  * Add support for `SecondLine` on `IssuingCardParams`
  * Add support for `Meter` on `PlanParams`, `Plan`, `PriceListRecurringParams`, `PriceRecurringParams`, and `PriceRecurring`

## <a id="76-22-0"></a>76.22.0 - 2024-03-21
* [#1828](https://github.com/stripe/stripe-go/pull/1828) Update generated code <!-- .hark/changes/2024-03-21_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resources `ConfirmationToken` and `Forwarding.Request`
  * Add support for `Get` method on resource `ConfirmationToken`
  * Add support for `Get`, `List`, and `New` methods on resource `Request`
  * Add support for `MobilepayPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for new values `forwarding_api_inactive`, `forwarding_api_invalid_parameter`, `forwarding_api_upstream_connection_error`, and `forwarding_api_upstream_connection_timeout` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `Mobilepay` on `ChargePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `PaymentReference` on `ChargePaymentMethodDetailsUsBankAccount`
  * Add support for `ConfirmationToken` on `PaymentIntentConfirmParams`, `PaymentIntentParams`, `SetupIntentConfirmParams`, and `SetupIntentParams`
  * Add support for new value `mobilepay` on enum `PaymentMethodType`
  * Add support for `Name` on `TerminalConfigurationParams` and `TerminalConfiguration`
  * Add support for `Payout` on `TreasuryReceivedDebitLinkedFlows`

## <a id="76-21-0"></a>76.21.0 - 2024-03-14
* [#1824](https://github.com/stripe/stripe-go/pull/1824) Update generated code <!-- .hark/changes/2024-03-14_ramya_update-generated-code.change.md -->
  * Add support for new resources `Issuing.PersonalizationDesign` and `Issuing.PhysicalBundle`
  * Add support for `Get`, `List`, `New`, and `Update` methods on resource `PersonalizationDesign`
  * Add support for `Get` and `List` methods on resource `PhysicalBundle`
  * Add support for `PersonalizationDesign` on `IssuingCardListParams`, `IssuingCardParams`, and `IssuingCard`
  * Change type of `SubscriptionApplicationFeePercentParams` from `number` to `emptyStringable(number)`
  * Add support for `SEPADebit` on `SubscriptionPaymentSettingsPaymentMethodOptionsParams` and `SubscriptionPaymentSettingsPaymentMethodOptions`

## <a id="76-20-0"></a>76.20.0 - 2024-03-07
* [#1823](https://github.com/stripe/stripe-go/pull/1823) Update generated code <!-- .hark/changes/2024-03-07_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Documents` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `RequestThreeDSecure` on `CheckoutSessionPaymentMethodOptionsCardParams` and `CheckoutSessionPaymentMethodOptionsCard`
  * Add support for `Created` on `CreditNoteListParams`
  * Add support for `SEPADebit` on `InvoicePaymentSettingsPaymentMethodOptionsParams` and `InvoicePaymentSettingsPaymentMethodOptions`

## <a id="76-19-0"></a>76.19.0 - 2024-02-29
* [#1820](https://github.com/stripe/stripe-go/pull/1820) Update README to use AddBetaVersion <!-- .hark/changes/2024-02-27_helenye_update-readme-use.change.md -->
* [#1817](https://github.com/stripe/stripe-go/pull/1817) Fix typo <!-- .hark/changes/2024-02-27_richardm_fix-typo.change.md -->
* [#1818](https://github.com/stripe/stripe-go/pull/1818) Update generated code <!-- .hark/changes/2024-02-29_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Number` on `InvoiceParams`
  * Add support for `EnableCustomerCancellation` on `TerminalReaderActionProcessPaymentIntentProcessConfig`, `TerminalReaderActionProcessSetupIntentProcessConfig`, `TerminalReaderProcessPaymentIntentProcessConfigParams`, and `TerminalReaderProcessSetupIntentProcessConfigParams`
  * Add support for `RefundPaymentConfig` on `TerminalReaderActionRefundPayment` and `TerminalReaderRefundPaymentParams`

## <a id="76-18-0"></a>76.18.0 - 2024-02-22
* [#1814](https://github.com/stripe/stripe-go/pull/1814) Update generated code <!-- .hark/changes/2024-02-22_stripe-openapi_update-generated-code.change.md -->
  * Add support for `ClientReferenceID` on `IdentityVerificationReportListParams`, `IdentityVerificationReport`, `IdentityVerificationSessionListParams`, `IdentityVerificationSessionParams`, and `IdentityVerificationSession`
  * Remove support for value `service_tax` from enum `TaxRateTaxType`
  * Add support for `Created` on `TreasuryOutboundPaymentListParams`

## <a id="76-17-0"></a>76.17.0 - 2024-02-15
* [#1812](https://github.com/stripe/stripe-go/pull/1812) Update generated code <!-- .hark/changes/2024-02-15_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Networks` on `Card`, `PaymentMethodCardParams`, and `TokenCardParams`
  * Add support for new value `no_voec` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, `TaxIdType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Add support for new value `financial_connections.account.refreshed_ownership` on enum `EventType`
  * Add support for `DisplayBrand` on `PaymentMethodCard`

## <a id="76-16-0"></a>76.16.0 - 2024-02-08
* [#1811](https://github.com/stripe/stripe-go/pull/1811) Update generated code <!-- .hark/changes/2024-02-08_stripe-openapi_update-generated-code.change.md -->
  * Add support for new value `velobank` on enums `ChargePaymentMethodDetailsP24Bank` and `PaymentMethodP24Bank`
  * Add support for `SetupFutureUsage` on `PaymentIntentConfirmPaymentMethodOptionsBlikParams`, `PaymentIntentPaymentMethodOptionsBlikParams`, and `PaymentIntentPaymentMethodOptionsBlik`
  * Add support for `RequireCVCRecollection` on `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardParams`, and `PaymentIntentPaymentMethodOptionsCard`

## <a id="76-15-0"></a>76.15.0 - 2024-02-01
Release specs are identical.

* [#1805](https://github.com/stripe/stripe-go/pull/1805) Update generated code <!-- .hark/changes/2024-02-01_stripe-openapi_update-generated-code.change.md -->
  * Add support for Swish payment method throughout the API.
  * Add support for `Relationship` on `AccountIndividualParams` and `TokenAccountIndividualParams`
  * Add support for `Invoices` on `AccountSettingsParams` and `AccountSettings`
  * Add support for `AccountTaxIDs` on `SubscriptionInvoiceSettingsParams`, `SubscriptionScheduleDefaultSettingsInvoiceSettingsParams`, `SubscriptionScheduleDefaultSettingsInvoiceSettings`, `SubscriptionSchedulePhasesInvoiceSettingsParams`, and `SubscriptionSchedulePhasesInvoiceSettings`
  * Add support for `JurisdictionLevel` on `TaxRate`

## <a id="76-14-0"></a>76.14.0 - 2024-01-25
* [#1800](https://github.com/stripe/stripe-go/pull/1800) Update generated code <!-- .hark/changes/2024-01-18_stripe-openapi_update-generated-code.change.md -->
* [#1798](https://github.com/stripe/stripe-go/pull/1798) Update generated code <!-- .hark/changes/2024-01-18_stripe-openapi_update-generated-code2.change.md -->
  * Add support for new value `nn` on enums `ChargePaymentMethodDetailsIdealBank`, `PaymentMethodIdealBank`, and `SetupAttemptPaymentMethodDetailsIdealBank`
  * Add support for `Issuer` on `InvoiceParams`, `InvoiceUpcomingLinesParams`, `InvoiceUpcomingParams`, and `Invoice`
  * Add support for `Liability` on `InvoiceAutomaticTaxParams`, `InvoiceAutomaticTax`, `InvoiceUpcomingAutomaticTaxParams`, `InvoiceUpcomingLinesAutomaticTaxParams`, `SubscriptionAutomaticTaxParams`, and `SubscriptionAutomaticTax`
  * Add support for `OnBehalfOf` on `InvoiceUpcomingLinesParams` and `InvoiceUpcomingParams`
  * Add support for `PIN` on `IssuingCardParams`
  * Add support for `RevocationReason` on `MandatePaymentMethodDetailsBacsDebit`
  * Add support for `CustomerBalance` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`
  * Add support for `InvoiceSettings` on `SubscriptionParams`
* [#1803](https://github.com/stripe/stripe-go/pull/1803) Update generated code <!-- .hark/changes/2024-01-25_stripe-openapi_update-generated-code.change.md -->
  * Add support for `AnnualRevenue` and `EstimatedWorkerCount` on `AccountBusinessProfileParams` and `AccountBusinessProfile`
  * Add support for new value `registered_charity` on enum `AccountCompanyStructure`
  * Add support for `CollectionOptions` on `AccountLinkParams`
  * Add support for `Liability` on `CheckoutSessionAutomaticTaxParams`, `CheckoutSessionAutomaticTax`, `PaymentLinkAutomaticTaxParams`, `PaymentLinkAutomaticTax`, `QuoteAutomaticTaxParams`, `QuoteAutomaticTax`, `SubscriptionScheduleDefaultSettingsAutomaticTaxParams`, `SubscriptionScheduleDefaultSettingsAutomaticTax`, `SubscriptionSchedulePhasesAutomaticTaxParams`, and `SubscriptionSchedulePhasesAutomaticTax`
  * Add support for `Issuer` on `CheckoutSessionInvoiceCreationInvoiceDataParams`, `CheckoutSessionInvoiceCreationInvoiceData`, `PaymentLinkInvoiceCreationInvoiceDataParams`, `PaymentLinkInvoiceCreationInvoiceData`, `QuoteInvoiceSettingsParams`, `QuoteInvoiceSettings`, `SubscriptionScheduleDefaultSettingsInvoiceSettingsParams`, `SubscriptionScheduleDefaultSettingsInvoiceSettings`, `SubscriptionSchedulePhasesInvoiceSettingsParams`, and `SubscriptionSchedulePhasesInvoiceSettings`
  * Add support for `InvoiceSettings` on `CheckoutSessionSubscriptionDataParams`, `PaymentLinkSubscriptionDataParams`, and `PaymentLinkSubscriptionData`
  * Add support for `PromotionCode` on `InvoiceUpcomingDiscountsParams`, `InvoiceUpcomingInvoiceItemsDiscountsParams`, `InvoiceUpcomingLinesDiscountsParams`, and `InvoiceUpcomingLinesInvoiceItemsDiscountsParams`
  * Add support for new value `challenge` on enums `InvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure` and `SubscriptionPaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure`
  * Add support for `AccountType` on `PaymentMethodUsBankAccountParams`

## <a id="76-13-0"></a>76.13.0 - 2024-01-18
* [#1796](https://github.com/stripe/stripe-go/pull/1796) Update generated code <!-- .hark/changes/2024-01-12_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `CustomerSession`
  * Add support for `New` method on resource `CustomerSession`
  * Remove support for values `obligation_inbound`, `obligation_payout_failure`, `obligation_payout`, and `obligation_reversal_outbound` from enum `BalanceTransactionType`
  * Remove support for `Expand` on `BankAccountParams` and `CardParams`
  * Add support for `AccountType`, `DefaultForCurrency`, and `Documents` on `BankAccountParams` and `CardParams`
  * Remove support for `Owner` on `BankAccountParams` and `CardParams`
  * Change type of `BankAccountAccountHolderTypeParams` and `CardAccountHolderTypeParams` from `enum('company'|'individual')` to `emptyStringable(enum('company'|'individual'))`
  * Add support for new values `eps` and `p24` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for `BillingCycleAnchorConfig` on `SubscriptionParams` and `Subscription`
* [#1800](https://github.com/stripe/stripe-go/pull/1800) Update generated code <!-- .hark/changes/2024-01-18_stripe-openapi_update-generated-code3.change.md -->
* [#1798](https://github.com/stripe/stripe-go/pull/1798) Update generated code <!-- .hark/changes/2024-01-18_stripe-openapi_update-generated-code4.change.md -->
  * Add support for new value `nn` on enums `ChargePaymentMethodDetailsIdealBank`, `PaymentMethodIdealBank`, and `SetupAttemptPaymentMethodDetailsIdealBank`
  * Add support for `Issuer` on `InvoiceParams`, `InvoiceUpcomingLinesParams`, `InvoiceUpcomingParams`, and `Invoice`
  * Add support for `Liability` on `InvoiceAutomaticTaxParams`, `InvoiceAutomaticTax`, `InvoiceUpcomingAutomaticTaxParams`, `InvoiceUpcomingLinesAutomaticTaxParams`, `SubscriptionAutomaticTaxParams`, and `SubscriptionAutomaticTax`
  * Add support for `OnBehalfOf` on `InvoiceUpcomingLinesParams` and `InvoiceUpcomingParams`
  * Add support for `PIN` on `IssuingCardParams`
  * Add support for `RevocationReason` on `MandatePaymentMethodDetailsBacsDebit`
  * Add support for `CustomerBalance` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`
  * Add support for `InvoiceSettings` on `SubscriptionParams`

## <a id="76-12-0"></a>76.12.0 - 2024-01-12
* [#1796](https://github.com/stripe/stripe-go/pull/1796) Update generated code <!-- .hark/changes/2024-01-12_stripe-openapi_update-generated-code2.change.md -->
  * Add support for new resource `CustomerSession`
  * Add support for `New` method on resource `CustomerSession`
  * Remove support for values `obligation_inbound`, `obligation_payout_failure`, `obligation_payout`, and `obligation_reversal_outbound` from enum `BalanceTransactionType`
  * Remove support for `Expand` on `BankAccountParams` and `CardParams`
  * Add support for `AccountType`, `DefaultForCurrency`, and `Documents` on `BankAccountParams` and `CardParams`
  * Remove support for `Owner` on `BankAccountParams` and `CardParams`
  * Change type of `BankAccountAccountHolderTypeParams` and `CardAccountHolderTypeParams` from `enum('company'|'individual')` to `emptyStringable(enum('company'|'individual'))`
  * Add support for new values `eps` and `p24` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for `BillingCycleAnchorConfig` on `SubscriptionParams` and `Subscription`

## <a id="76-11-0"></a>76.11.0 - 2024-01-04
* [#1788](https://github.com/stripe/stripe-go/pull/1788) Use gofmt to format and lint <!-- .hark/changes/2023-12-19_pakrym_use-gofmt-format.change.md -->
* [#1789](https://github.com/stripe/stripe-go/pull/1789) Update generated code <!-- .hark/changes/2023-12-21_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `FinancialConnections.Transaction`
  * Add support for `Get` and `List` methods on resource `Transaction`
  * Add support for `Subscribe` and `Unsubscribe` methods on resource `FinancialConnections.Account`
  * Add support for `Features` on `AccountSessionComponentsPayoutsParams`
  * Add support for `EditPayoutSchedule`, `InstantPayouts`, and `StandardPayouts` on `AccountSessionComponentsPayoutsFeatures`
  * Change type of `CheckoutSessionPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `CheckoutSessionPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `SetupIntentConfirmPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `SetupIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `SetupIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, and `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch` from `literal('balances')` to `enum('balances'|'transactions')`
  * Add support for new value `financial_connections.account.refreshed_transactions` on enum `EventType`
  * Add support for `Subscriptions` and `TransactionRefresh` on `FinancialConnectionsAccount`
  * Add support for `NextRefreshAvailableAt` on `FinancialConnectionsAccountBalanceRefresh`
  * Add support for new value `transactions` on enum `FinancialConnectionsSessionPrefetch`
  * Add support for new value `unknown` on enum `IssuingAuthorizationVerificationDataAuthenticationExemptionType`
  * Add support for new value `challenge` on enums `PaymentIntentPaymentMethodOptionsCardRequestThreeDSecure` and `SetupIntentPaymentMethodOptionsCardRequestThreeDSecure`
  * Add support for `RevolutPay` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`
  * Change type of `QuoteInvoiceSettings` from `nullable(InvoiceSettingQuoteSetting)` to `InvoiceSettingQuoteSetting`
  * Add support for `DestinationDetails` on `Refund`
* [#1790](https://github.com/stripe/stripe-go/pull/1790) Update generated code <!-- .hark/changes/2023-12-22_stripe-openapi_update-generated-code.change.md -->
  * Add support for `CollectionMethod` on `MandatePaymentMethodDetailsUsBankAccount`
  * Add support for `MandateOptions` on `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsUsBankAccount`, `SetupIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `SetupIntentPaymentMethodOptionsUsBankAccountParams`, and `SetupIntentPaymentMethodOptionsUsBankAccount`
* [#1792](https://github.com/stripe/stripe-go/pull/1792) Update generated code <!-- .hark/changes/2024-01-04_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Get` method on resource `Tax.Registration`
  * Change type of `SubscriptionScheduleDefaultSettingsInvoiceSettings` from `nullable(InvoiceSettingSubscriptionScheduleSetting)` to `InvoiceSettingSubscriptionScheduleSetting`

## <a id="76-10-0"></a>76.10.0 - 2023-12-22
* [#1788](https://github.com/stripe/stripe-go/pull/1788) Use gofmt to format and lint <!-- .hark/changes/2023-12-19_pakrym_use-gofmt-format2.change.md -->
* [#1789](https://github.com/stripe/stripe-go/pull/1789) Update generated code <!-- .hark/changes/2023-12-21_stripe-openapi_update-generated-code2.change.md -->
  * Add support for new resource `FinancialConnections.Transaction`
  * Add support for `Get` and `List` methods on resource `Transaction`
  * Add support for `Subscribe` and `Unsubscribe` methods on resource `FinancialConnections.Account`
  * Add support for `Features` on `AccountSessionComponentsPayoutsParams`
  * Add support for `EditPayoutSchedule`, `InstantPayouts`, and `StandardPayouts` on `AccountSessionComponentsPayoutsFeatures`
  * Change type of `CheckoutSessionPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `CheckoutSessionPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `SetupIntentConfirmPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `SetupIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, `SetupIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch`, `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetchParams`, and `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsPrefetch` from `literal('balances')` to `enum('balances'|'transactions')`
  * Add support for new value `financial_connections.account.refreshed_transactions` on enum `EventType`
  * Add support for `Subscriptions` and `TransactionRefresh` on `FinancialConnectionsAccount`
  * Add support for `NextRefreshAvailableAt` on `FinancialConnectionsAccountBalanceRefresh`
  * Add support for new value `transactions` on enum `FinancialConnectionsSessionPrefetch`
  * Add support for new value `unknown` on enum `IssuingAuthorizationVerificationDataAuthenticationExemptionType`
  * Add support for new value `challenge` on enums `PaymentIntentPaymentMethodOptionsCardRequestThreeDSecure` and `SetupIntentPaymentMethodOptionsCardRequestThreeDSecure`
  * Add support for `RevolutPay` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`
  * Change type of `QuoteInvoiceSettings` from `nullable(InvoiceSettingQuoteSetting)` to `InvoiceSettingQuoteSetting`
  * Add support for `DestinationDetails` on `Refund`
* [#1790](https://github.com/stripe/stripe-go/pull/1790) Update generated code <!-- .hark/changes/2023-12-22_stripe-openapi_update-generated-code2.change.md -->
  * Add support for `CollectionMethod` on `MandatePaymentMethodDetailsUsBankAccount`
  * Add support for `MandateOptions` on `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsUsBankAccount`, `SetupIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `SetupIntentPaymentMethodOptionsUsBankAccountParams`, and `SetupIntentPaymentMethodOptionsUsBankAccount`

## <a id="76-9-0"></a>76.9.0 - 2023-12-14
* [#1780](https://github.com/stripe/stripe-go/pull/1780) Usage telemetry infrastructure <!-- .hark/changes/2023-12-13_richardm_usage-telemetry-infrastructu.change.md -->
* [#1781](https://github.com/stripe/stripe-go/pull/1781) Update generated code <!-- .hark/changes/2023-12-14_stripe-openapi_update-generated-code.change.md -->
  * Add support for `PaymentMethodReuseAgreement` on `CheckoutSessionConsentCollectionParams`, `CheckoutSessionConsentCollection`, `PaymentLinkConsentCollectionParams`, and `PaymentLinkConsentCollection`
  * Add support for `AfterSubmit` on `CheckoutSessionCustomTextParams`, `CheckoutSessionCustomText`, `PaymentLinkCustomTextParams`, and `PaymentLinkCustomText`
  * Add support for `Created` on `RadarEarlyFraudWarningListParams`

## <a id="76-8-0"></a>76.8.0 - 2023-12-07
* [#1777](https://github.com/stripe/stripe-go/pull/1777) Add back PlanParams.ProductID <!-- .hark/changes/2023-12-01_anniel_add-back-planparams.change.md -->
  * Add back `PlanParams.ProductID`, which was mistakenly removed starting in v73.0.0. `ProductID` allows creation of a plan for an existing product by serializing `product` as a string .
* [#1775](https://github.com/stripe/stripe-go/pull/1775) Update generated code <!-- .hark/changes/2023-12-07_stripe-openapi_update-generated-code.change.md -->
  * Add support for `PaymentDetails`, `Payments`, and `Payouts` on `AccountSessionComponentsParams` and `AccountSessionComponents`
  * Add support for `Features` on `AccountSessionComponentsAccountOnboardingParams` and `AccountSessionComponentsAccountOnboarding`
  * Add support for new values `customer_tax_location_invalid` and `financial_connections_no_successful_transaction_refresh` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for new values `payment_network_reserve_hold` and `payment_network_reserve_release` on enum `BalanceTransactionType`
  * Remove support for value `various` from enum `ClimateSupplierRemovalPathway`
  * Remove support for values `challenge_only` and `challenge` from enum `PaymentIntentPaymentMethodOptionsCardRequestThreeDSecure`
  * Add support for `InactiveMessage` and `Restrictions` on `PaymentLinkParams` and `PaymentLink`
  * Add support for `TransferGroup` on `PaymentLinkPaymentIntentDataParams` and `PaymentLinkPaymentIntentData`
  * Add support for `TrialSettings` on `PaymentLinkSubscriptionDataParams` and `PaymentLinkSubscriptionData`

## <a id="76-7-0"></a>76.7.0 - 2023-11-30
* [#1772](https://github.com/stripe/stripe-go/pull/1772) Update generated code <!-- .hark/changes/2023-11-30_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resources `Climate.Order`, `Climate.Product`, and `Climate.Supplier`
  * Add support for `Cancel`, `Get`, `List`, `New`, and `Update` methods on resource `Order`
  * Add support for `Get` and `List` methods on resources `Product` and `Supplier`
  * Add support for new value `financial_connections_account_inactive` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for new values `climate_order_purchase` and `climate_order_refund` on enum `BalanceTransactionType`
  * Add support for `Created` on `CheckoutSessionListParams`
  * Add support for `ValidateLocation` on `CustomerTaxParams`
  * Add support for new values `climate.order.canceled`, `climate.order.created`, `climate.order.delayed`, `climate.order.delivered`, `climate.order.product_substituted`, `climate.product.created`, and `climate.product.pricing_updated` on enum `EventType`
  * Add support for new value `challenge` on enums `PaymentIntentPaymentMethodOptionsCardRequestThreeDSecure` and `SetupIntentPaymentMethodOptionsCardRequestThreeDSecure`

## <a id="76-6-0"></a>76.6.0 - 2023-11-21
* [#1769](https://github.com/stripe/stripe-go/pull/1769) Update generated code <!-- .hark/changes/2023-11-21_stripe-openapi_update-generated-code.change.md -->
  * Add support for `ElectronicCommerceIndicator` on `ChargePaymentMethodDetailsCardThreeDSecure` and `SetupAttemptPaymentMethodDetailsCardThreeDSecure`
  * Add support for `ExemptionIndicatorApplied` and `ExemptionIndicator` on `ChargePaymentMethodDetailsCardThreeDSecure`
  * Add support for `TransactionID` on `ChargePaymentMethodDetailsCardThreeDSecure`, `IssuingAuthorizationNetworkData`, `IssuingTransactionNetworkData`, and `SetupAttemptPaymentMethodDetailsCardThreeDSecure`
  * Add support for `Offline` on `ChargePaymentMethodDetailsCardPresent`
  * Add support for `SystemTraceAuditNumber` on `IssuingAuthorizationNetworkData`
  * Add support for `NetworkRiskScore` on `IssuingAuthorizationPendingRequest` and `IssuingAuthorizationRequestHistory`
  * Add support for `RequestedAt` on `IssuingAuthorizationRequestHistory`
  * Add support for `AuthorizationCode` on `IssuingTransactionNetworkData`
  * Add support for `ThreeDSecure` on `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardParams`, `SetupIntentConfirmPaymentMethodOptionsCardParams`, and `SetupIntentPaymentMethodOptionsCardParams`

## <a id="76-5-0"></a>76.5.0 - 2023-11-16
* [#1764](https://github.com/stripe/stripe-go/pull/1764) Fix TestDo_RetryOnTimeout flakiness <!-- .hark/changes/2023-11-10_pakrym_fix-testdoretryo-flakiness.change.md -->
* [#1768](https://github.com/stripe/stripe-go/pull/1768) Update generated code <!-- .hark/changes/2023-11-16_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Status` on `CheckoutSessionListParams`
* [#1767](https://github.com/stripe/stripe-go/pull/1767) Update generated code <!-- .hark/changes/2023-11-16_stripe-openapi_update-generated-code2.change.md -->
  * Add support for `BACSDebitPayments` on `AccountSettingsParams`
  * Add support for `ServiceUserNumber` on `AccountSettingsBacsDebitPayments`
  * Add support for `CaptureBefore` on `ChargePaymentMethodDetailsCard`
  * Add support for `Paypal` on `CheckoutSessionPaymentMethodOptions`
  * Add support for `TaxAmounts` on `CreditNoteLinesParams`, `CreditNotePreviewLinesLinesParams`, and `CreditNotePreviewLinesParams`
  * Add support for `NetworkData` on `IssuingTransaction`

## <a id="76-4-0"></a>76.4.0 - 2023-11-09
* [#1762](https://github.com/stripe/stripe-go/pull/1762) Update generated code <!-- .hark/changes/2023-11-09_stripe-openapi_update-generated-code.change.md -->
  * Add support for new value `terminal_reader_hardware_fault` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `Metadata` on `QuoteSubscriptionDataParams` and `QuoteSubscriptionData`

## <a id="76-3-0"></a>76.3.0 - 2023-11-02
* [#1760](https://github.com/stripe/stripe-go/pull/1760) Update generated code <!-- .hark/changes/2023-11-02_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `Tax.Registration`
  * Add support for `List`, `New`, and `Update` methods on resource `Registration`
  * Add support for `RevolutPay` throughout the API
  * Add support for new value `token_card_network_invalid` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for new value `payment_unreconciled` on enum `BalanceTransactionType`
  * Add support for `ABA` and `Swift` on `FundingInstructionsBankTransferFinancialAddresses` and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddresses`
  * Add support for new values `ach`, `domestic_wire_us`, and `swift` on enums `FundingInstructionsBankTransferFinancialAddressesSupportedNetworks` and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesSupportedNetworks`
  * Add support for new values `aba` and `swift` on enums `FundingInstructionsBankTransferFinancialAddressesType` and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesType`
  * Add support for `URL` on `IssuingAuthorizationMerchantDataParams`, `IssuingAuthorizationMerchantData`, `IssuingTransactionMerchantData`, `TestHelpersIssuingTransactionCreateForceCaptureMerchantDataParams`, and `TestHelpersIssuingTransactionCreateUnlinkedRefundMerchantDataParams`
  * Add support for `AuthenticationExemption` and `ThreeDSecure` on `IssuingAuthorizationVerificationDataParams` and `IssuingAuthorizationVerificationData`
  * Add support for `Description` on `PaymentLinkPaymentIntentDataParams` and `PaymentLinkPaymentIntentData`

## <a id="76-2-0"></a>76.2.0 - 2023-10-26
* [#1759](https://github.com/stripe/stripe-go/pull/1759) Update generated code <!-- .hark/changes/2023-10-26_stripe-openapi_update-generated-code.change.md -->
  * Add support for new value `balance_invalid_parameter` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`

## <a id="76-1-0"></a>76.1.0 - 2023-10-17
* [#1756](https://github.com/stripe/stripe-go/pull/1756) Update generated code <!-- .hark/changes/2023-10-17_stripe-openapi_update-generated-code.change.md -->
  * Add support for new value `invalid_dob_age_under_minimum` on enums `AccountFutureRequirementsErrorsCode`, `AccountRequirementsErrorsCode`, `BankAccountFutureRequirementsErrorsCode`, and `BankAccountRequirementsErrorsCode`

## <a id="76-0-0"></a>76.0.0 - 2023-10-16
This release changes the pinned API version to `2023-10-16`.

* Please read the [API Changelog](https://docs.stripe.com/changelog/2023-10-16) and carefully review the API changes before upgrading `stripe-go`. <!-- .hark/changes/2023-10-16_unknown_please-read-api.change.md -->
* [#1753](https://github.com/stripe/stripe-go/pull/1753) Update generated code <!-- .hark/changes/2023-10-16_stripe-openapi_update-generated-code.change.md -->
  * Add support for `LegalGuardian` on `AccountPersonsRelationshipParams` and `TokenPersonRelationshipParams`
  * Add support for new values `invalid_address_highway_contract_box`, `invalid_address_private_mailbox`, `invalid_business_profile_name_denylisted`, `invalid_business_profile_name`, `invalid_company_name_denylisted`, `invalid_dob_age_over_maximum`, `invalid_product_description_length`, `invalid_product_description_url_match`, `invalid_statement_descriptor_business_mismatch`, `invalid_statement_descriptor_denylisted`, `invalid_statement_descriptor_length`, `invalid_statement_descriptor_prefix_denylisted`, `invalid_statement_descriptor_prefix_mismatch`, `invalid_tax_id_format`, `invalid_tax_id`, `invalid_url_denylisted`, `invalid_url_format`, `invalid_url_length`, `invalid_url_web_presence_detected`, `invalid_url_website_business_information_mismatch`, `invalid_url_website_empty`, `invalid_url_website_inaccessible_geoblocked`, `invalid_url_website_inaccessible_password_protected`, `invalid_url_website_inaccessible`, `invalid_url_website_incomplete_cancellation_policy`, `invalid_url_website_incomplete_customer_service_details`, `invalid_url_website_incomplete_legal_restrictions`, `invalid_url_website_incomplete_refund_policy`, `invalid_url_website_incomplete_return_policy`, `invalid_url_website_incomplete_terms_and_conditions`, `invalid_url_website_incomplete_under_construction`, `invalid_url_website_incomplete`, and `invalid_url_website_other` on enums `AccountFutureRequirementsErrorsCode`, `AccountRequirementsErrorsCode`, `BankAccountFutureRequirementsErrorsCode`, and `BankAccountRequirementsErrorsCode`
  * Add support for `AdditionalTOSAcceptances` on `TokenPersonParams`

## <a id="75-11-0"></a>75.11.0 - 2023-10-16
* [#1748](https://github.com/stripe/stripe-go/pull/1748) add NewBackendsWithConfig helper <!-- .hark/changes/2023-10-13_pakrym_add-newbackendsw-helper.change.md -->
* [#1751](https://github.com/stripe/stripe-go/pull/1751) Update generated code <!-- .hark/changes/2023-10-16_stripe-openapi_update-generated-code2.change.md -->
  * Add support for new values `issuing_token.created` and `issuing_token.updated` on enum `EventType`

## <a id="75-10-0"></a>75.10.0 - 2023-10-11
* [#1746](https://github.com/stripe/stripe-go/pull/1746) Update generated code <!-- .hark/changes/2023-10-11_pakrym_update-generated-code.change.md -->
  * Add support for `RedirectOnCompletion`, `ReturnURL`, and `UIMode` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `ClientSecret` on `CheckoutSession`
  * Change type of `CheckoutSessionCustomFieldsDropdown` from `nullable(PaymentPagesCheckoutSessionCustomFieldsDropdown)` to `PaymentPagesCheckoutSessionCustomFieldsDropdown`
  * Change type of `CheckoutSessionCustomFieldsNumeric` and `CheckoutSessionCustomFieldsText` from `nullable(PaymentPagesCheckoutSessionCustomFieldsNumeric)` to `PaymentPagesCheckoutSessionCustomFieldsNumeric`
  * Add support for `PostalCode` on `IssuingAuthorizationVerificationData`
  * Change type of `PaymentLinkCustomFieldsDropdown` from `nullable(PaymentLinksResourceCustomFieldsDropdown)` to `PaymentLinksResourceCustomFieldsDropdown`
  * Change type of `PaymentLinkCustomFieldsNumeric` and `PaymentLinkCustomFieldsText` from `nullable(PaymentLinksResourceCustomFieldsNumeric)` to `PaymentLinksResourceCustomFieldsNumeric`
  * Add support for `Offline` on `TerminalConfigurationParams` and `TerminalConfiguration`

## <a id="75-9-0"></a>75.9.0 - 2023-10-05
* [#1743](https://github.com/stripe/stripe-go/pull/1743) Update generated code <!-- .hark/changes/2023-10-05_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `Issuing.Token`
  * Add support for `Get`, `List`, and `Update` methods on resource `Token`
  * Add support for `AmountAuthorized`, `ExtendedAuthorization`, `IncrementalAuthorization`, `Multicapture`, and `Overcapture` on `ChargePaymentMethodDetailsCard`
  * Add support for `Token` on `IssuingAuthorization` and `IssuingTransaction`
  * Add support for `AuthorizationCode` on `IssuingAuthorizationRequestHistory`
  * Add support for `RequestExtendedAuthorization`, `RequestMulticapture`, and `RequestOvercapture` on `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardParams`, and `PaymentIntentPaymentMethodOptionsCard`
  * Add support for `RequestIncrementalAuthorization` on `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentConfirmPaymentMethodOptionsCardPresentParams`, `PaymentIntentPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardPresentParams`, and `PaymentIntentPaymentMethodOptionsCard`
  * Add support for `FinalCapture` on `PaymentIntentCaptureParams`
  * Add support for `Metadata` on `PaymentLinkPaymentIntentDataParams`, `PaymentLinkPaymentIntentData`, `PaymentLinkSubscriptionDataParams`, and `PaymentLinkSubscriptionData`
  * Add support for `StatementDescriptorSuffix` and `StatementDescriptor` on `PaymentLinkPaymentIntentDataParams` and `PaymentLinkPaymentIntentData`
  * Add support for `PaymentIntentData` and `SubscriptionData` on `PaymentLinkParams`

## <a id="75-8-0"></a>75.8.0 - 2023-09-28
* [#1741](https://github.com/stripe/stripe-go/pull/1741) Update generated code <!-- .hark/changes/2023-09-28_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Rendering` on `InvoiceParams` and `Invoice`

## <a id="75-7-0"></a>75.7.0 - 2023-09-21
* [#1738](https://github.com/stripe/stripe-go/pull/1738) Update generated code <!-- .hark/changes/2023-09-21_stripe-openapi_update-generated-code.change.md -->
  * Add support for `TermsOfServiceAcceptance` on `CheckoutSessionCustomTextParams`, `CheckoutSessionCustomText`, `PaymentLinkCustomTextParams`, and `PaymentLinkCustomText`

## <a id="75-6-0"></a>75.6.0 - 2023-09-14
* [#1729](https://github.com/stripe/stripe-go/pull/1729) Update generated code <!-- .hark/changes/2023-09-14_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Capture`, `Expire`, `Increment`, `New`, and `Reverse` test helper methods on resource `Issuing.Authorization`
  * Add support for `CreateForceCapture`, `CreateUnlinkedRefund`, and `Refund` test helper methods on resource `Issuing.Transaction`
  * Add support for new value `stripe_tax_inactive` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `Nonce` on `EphemeralKeyParams`
  * Add support for `CashbackAmount` on `IssuingAuthorizationAmountDetails`, `IssuingAuthorizationPendingRequestAmountDetails`, `IssuingAuthorizationRequestHistoryAmountDetails`, and `IssuingTransactionAmountDetails`
  * Add support for `SerialNumber` on `TerminalReaderListParams`
* [#1736](https://github.com/stripe/stripe-go/pull/1736) Update generated code <!-- .hark/changes/2023-09-15_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `PaymentMethodConfiguration`
  * Add support for `Get`, `List`, `New`, and `Update` methods on resource `PaymentMethodConfiguration`
  * Add support for `PaymentMethodConfiguration` on `CheckoutSessionParams`, `PaymentIntentParams`, and `SetupIntentParams`
  * Add support for `PaymentMethodConfigurationDetails` on `CheckoutSession`, `PaymentIntent`, and `SetupIntent`

## <a id="75-5-0"></a>75.5.0 - 2023-09-13
* [#1731](https://github.com/stripe/stripe-go/pull/1731) Delay calculation of Stripe-User-Agent <!-- .hark/changes/2023-09-07_pakrym_delay-calculation-stripe.change.md -->
* [#1735](https://github.com/stripe/stripe-go/pull/1735) Bugfix: point files.New back to files.stripe.com <!-- .hark/changes/2023-09-13_richardm_bugfix-point-files.change.md -->

## <a id="75-4-0"></a>75.4.0 - 2023-09-07
* [#1724](https://github.com/stripe/stripe-go/pull/1724) Update generated code <!-- .hark/changes/2023-09-07_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `PaymentMethodDomain`
  * Add support for `Get`, `List`, `New`, `Update`, and `Validate` methods on resource `PaymentMethodDomain`
  * Add support for new value `n26` on enums `ChargePaymentMethodDetailsIdealBank`, `PaymentMethodIdealBank`, and `SetupAttemptPaymentMethodDetailsIdealBank`
  * Add support for new value `NTSBDEB1` on enums `ChargePaymentMethodDetailsIdealBic`, `PaymentMethodIdealBic`, and `SetupAttemptPaymentMethodDetailsIdealBic`
  * Add support for new values `treasury.credit_reversal.created`, `treasury.credit_reversal.posted`, `treasury.debit_reversal.completed`, `treasury.debit_reversal.created`, `treasury.debit_reversal.initial_credit_granted`, `treasury.financial_account.closed`, `treasury.financial_account.created`, `treasury.financial_account.features_status_updated`, `treasury.inbound_transfer.canceled`, `treasury.inbound_transfer.created`, `treasury.inbound_transfer.failed`, `treasury.inbound_transfer.succeeded`, `treasury.outbound_payment.canceled`, `treasury.outbound_payment.created`, `treasury.outbound_payment.expected_arrival_date_updated`, `treasury.outbound_payment.failed`, `treasury.outbound_payment.posted`, `treasury.outbound_payment.returned`, `treasury.outbound_transfer.canceled`, `treasury.outbound_transfer.created`, `treasury.outbound_transfer.expected_arrival_date_updated`, `treasury.outbound_transfer.failed`, `treasury.outbound_transfer.posted`, `treasury.outbound_transfer.returned`, `treasury.received_credit.created`, `treasury.received_credit.failed`, `treasury.received_credit.succeeded`, and `treasury.received_debit.created` on enum `EventType`
  * Remove support for value `invoiceitem.updated` from enum `EventType`
  * Add support for `Features` on `ProductParams` and `Product`

## <a id="75-3-0"></a>75.3.0 - 2023-08-31
* [#1722](https://github.com/stripe/stripe-go/pull/1722) Update generated code <!-- .hark/changes/2023-08-31_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `AccountSession`
  * Add support for `New` method on resource `AccountSession`
  * Add support for new values `obligation_inbound`, `obligation_outbound`, `obligation_payout_failure`, `obligation_payout`, `obligation_reversal_inbound`, and `obligation_reversal_outbound` on enum `BalanceTransactionType`
  * Change type of `EventType` from `string` to `enum`
  * Add support for `Application` on `PaymentLink`

## <a id="75-2-0"></a>75.2.0 - 2023-08-24
* [#1716](https://github.com/stripe/stripe-go/pull/1716) Replace version placeholder with an actual version during format <!-- .hark/changes/2023-08-17_pakrym_replace-version-placeholder.change.md -->
* [#1717](https://github.com/stripe/stripe-go/pull/1717) Replace import placeholder before running formatting <!-- .hark/changes/2023-08-18_pakrym_replace-import-placeholder.change.md -->
* [#1718](https://github.com/stripe/stripe-go/pull/1718) Update generated code <!-- .hark/changes/2023-08-24_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Retention` on `BillingPortalSessionFlowDataSubscriptionCancelParams` and `BillingPortalSessionFlowSubscriptionCancel`
  * Add support for `Prefetch` on `CheckoutSessionPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `CheckoutSessionPaymentMethodOptionsUsBankAccountFinancialConnections`, `FinancialConnectionsSessionParams`, `FinancialConnectionsSession`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnections`, `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountFinancialConnections`, `SetupIntentConfirmPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `SetupIntentPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, `SetupIntentPaymentMethodOptionsUsBankAccountFinancialConnections`, `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnectionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountFinancialConnections`
  * Add support for `PaymentMethodDetails` on `Dispute`
  * Add support for `BalanceTransaction ` on `CustomerCashBalanceTransaction.AdjustedForOverdraft`

## <a id="75-1-0"></a>75.1.0 - 2023-08-17
* [#1712](https://github.com/stripe/stripe-go/pull/1712) Fix link title to go migration guide <!-- .hark/changes/2023-08-16_pakrym_fix-link-title.change.md -->
* [#1713](https://github.com/stripe/stripe-go/pull/1713) Update generated code <!-- .hark/changes/2023-08-17_stripe-openapi_update-generated-code.change.md -->
  * Add support for `FlatAmount` on `TaxTransactionCreateReversalParams`

## <a id="75-0-0"></a>75.0.0 - 2023-08-16
This release changes the pinned API version to `2023-08-16`.

* ⚠️ [#1699](https://github.com/stripe/stripe-go/pull/1699) Update generated code <!-- .hark/changes/2023-08-16_pakrym_update-generated-code.change.md -->
  * Add `Metadata` and `Expand` to individual `Params` classes.
  * `Expand`, `AddExpand`, `Metadata` and `AddMetadata` on embedded `Params` struct were deprecated.
    Before:

    ```go
    params := &stripe.AccountParams{
              Params: stripe.Params{
  	            Expand: []*string{stripe.String("business_profile")},
  	            Metadata: map[string]string{
  		            "order_id": "6735",
  	            },
              },
    }
    ```

    After:
    ```go
    params := &stripe.AccountParams{
              Expand: []*string{stripe.String("business_profile")},
              Metadata: map[string]string{
                       "order_id": "6735",
              },
    }
    ```
    You don't have to change your calls to `AddMetadata` and `AddExpand`
    Before/After:
    ```go
    params.AddMetadata("order_id", "6735")
    params.AddExpand("business_profile")
    ```
  - ⚠️ Removed deprecated `excluded_territory`, `jurisdiction_unsupported`, `vat_exempt` taxability reasons:
    - `CheckoutSessionShippingCostTaxTaxabilityReasonExcludedTerritory`
    - `CheckoutSessionShippingCostTaxTaxabilityReasonJurisdictionUnsupported`
    - `CheckoutSessionShippingCostTaxTaxabilityReasonVATExempt`
    - `CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonExcludedTerritory`
    - `CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonJurisdictionUnsupported`
    - `CheckoutSessionTotalDetailsBreakdownTaxTaxabilityReasonVATExempt`
    - `CreditNoteShippingCostTaxTaxabilityReasonExcludedTerritory`
    - `CreditNoteShippingCostTaxTaxabilityReasonJurisdictionUnsupported`
    - `CreditNoteShippingCostTaxTaxabilityReasonVATExempt`
    - `InvoiceShippingCostTaxTaxabilityReasonExcludedTerritory`
    - `InvoiceShippingCostTaxTaxabilityReasonJurisdictionUnsupported`
    - `InvoiceShippingCostTaxTaxabilityReasonVATExempt`
    - `LineItemTaxTaxabilityReasonExcludedTerritory`
    - `LineItemTaxTaxabilityReasonJurisdictionUnsupported`
    - `LineItemTaxTaxabilityReasonVATExempt`
    - `QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonExcludedTerritory`
    - `QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonJurisdictionUnsupported`
    - `QuoteComputedRecurringTotalDetailsBreakdownTaxTaxabilityReasonVATExempt`
    - `QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonExcludedTerritory`
    - `QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonJurisdictionUnsupported`
    - `QuoteComputedUpfrontTotalDetailsBreakdownTaxTaxabilityReasonVATExempt`
    - `QuoteTotalDetailsBreakdownTaxTaxabilityReasonExcludedTerritory`
    - `QuoteTotalDetailsBreakdownTaxTaxabilityReasonJurisdictionUnsupported`
    - `QuoteTotalDetailsBreakdownTaxTaxabilityReasonVATExempt`
  - ⚠️ Removed deprecated error code constant `ErrorCodeCardDeclinedRateLimitExceeded`, prefer `ErrorCodeCardDeclineRateLimitExceeded`.
  - ⚠️ Removed deprecated error code constant `ErrorCodeInvalidSwipeData`.
  - ⚠️ Removed deprecated error code constant `ErrorCodeInvoicePamentIntentRequiresAction` prefer `ErrorCodeInvoicePaymentIntentRequiresAction`.
  - ⚠️ Removed deprecated error code constant `ErrorCodeSepaUnsupportedAccount`, prefer `ErrorCodeSEPAUnsupportedAccount`.
  - ⚠️ Removed deprecated error code constant `ErrorCodeSkuInactive`, prefer `ErrorCodeSKUInactive`.
  - ⚠️ Removed deprecated error code constant `ErrorCodeinstantPayoutsLimitExceeded`, prefer `ErrorCodeInstantPayoutsLimitExceeded`.
* More information is available in the [stripe-go v75 migration guide](https://github.com/stripe/stripe-go/wiki/Migration-guide-for-v75) <!-- .hark/changes/2023-08-16_unknown_more-information-available.change.md -->
* Please read the [API Changelog](https://docs.stripe.com/changelog/2023-08-16) and carefully review the API changes before upgrading `stripe-go`. <!-- .hark/changes/2023-08-16_unknown_please-read-api.change.md -->
* ⚠️ [#1705](https://github.com/stripe/stripe-go/pull/1705) Update generated code <!-- .hark/changes/2023-08-16_stripe-openapi_update-generated-code.change.md -->
  * ⚠️Add support for new values `verification_directors_mismatch`, `verification_document_directors_mismatch`, `verification_extraneous_directors`, and `verification_missing_directors` on enums `AccountFutureRequirementsErrorsCode`, `AccountRequirementsErrorsCode`, `BankAccountFutureRequirementsErrorsCode`, and `BankAccountRequirementsErrorsCode`
  * Remove support for `AvailableOn` on `BalanceTransactionListParams`
    * Use of this parameter is discouraged. You may use [`.AddExtra`](https://github.com/stripe/stripe-go#parameters) if sending the parameter is still required.
  * ⚠️Remove support for `Destination` on `Charge`
    * Please use `TransferData` or `OnBehalfOf` instead.
  * ⚠️Remove support for `AlternateStatementDescriptors` and `Dispute` on `Charge`
    * Use of these parameters is discouraged.
  * ⚠️Remove support for `ShippingRates` on `CheckoutSessionParams`
    * Please use `ShippingParams` instead.
  * ⚠️Remove support for `Coupon` and `TrialFromPlan` on `CheckoutSessionSubscriptionDataParams`
    * Please [migrate to the Prices API](https://stripe.com/docs/billing/migration/migrating-prices), or use [`.AddExtra`](https://github.com/stripe/stripe-go#parameters) if sending the parameter is still required.
  * ⚠️Remove support for value `charge_refunded` from enum `DisputeStatus`
  * ⚠️Remove support for `BLIK` on `MandatePaymentMethodDetails`, `PaymentMethodParams`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
      * These fields were mistakenly released.
  * ⚠️Remove support for `ACSSDebit`, `AUBECSDebit`, `Affirm`, `BACSDebit`, `CashApp`, `SEPADebit`, and `Zip` on `PaymentMethodParams`
      * These fields were empty hashes.
  * ⚠️Remove support for `Country` on `PaymentMethodLink`
      * This field was not fully operational.
  * ⚠️Remove support for `Recurring` on `PriceParams`
      * This property should be set on create only.
  * ⚠️Remove support for `Attributes`, `Caption`, and `DeactivateOn` on `ProductParams` and `Product`
    * These fields are not fully operational.

## <a id="74-30-0"></a>74.30.0 - 2023-08-10
* [#1702](https://github.com/stripe/stripe-go/pull/1702) Update generated code <!-- .hark/changes/2023-08-10_stripe-openapi_update-generated-code.change.md -->
  * Add support for new values `incorporated_partnership` and `unincorporated_partnership` on enum `AccountCompanyStructure`
  * Add support for new value `payment_reversal` on enum `BalanceTransactionType`

## <a id="74-29-0"></a>74.29.0 - 2023-08-03
* [#1700](https://github.com/stripe/stripe-go/pull/1700) Update generated code <!-- .hark/changes/2023-08-03_stripe-openapi_update-generated-code.change.md -->
  * Add support for `PreferredSettlementSpeed` on `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountParams`, and `PaymentIntentPaymentMethodOptionsUsBankAccount`
* [#1696](https://github.com/stripe/stripe-go/pull/1696) Update generated code <!-- .hark/changes/2023-08-03_stripe-openapi_update-generated-code2.change.md -->
  * Add support for new values `sepa_debit_fingerprint` and `us_bank_account_fingerprint` on enum `RadarValueListItemType`

## <a id="74-28-0"></a>74.28.0 - 2023-07-28
* [#1693](https://github.com/stripe/stripe-go/pull/1693) Update generated code <!-- .hark/changes/2023-07-28_stripe-openapi_update-generated-code.change.md -->
  * Add support for `MonthlyEstimatedRevenue` on `AccountBusinessProfileParams` and `AccountBusinessProfile`
  * Add support for `SubscriptionDetails` on `Invoice`

## <a id="74-27-0"></a>74.27.0 - 2023-07-20
* [#1688](https://github.com/stripe/stripe-go/pull/1688) Update generated code <!-- .hark/changes/2023-07-13_stripe-openapi_update-generated-code.change.md -->
  * Add support for new resource `Tax.Settings`
  * Add support for `Get` and `Update` methods on resource `Settings`
  * Add support for new value `invalid_tax_location` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `OrderID` on `ChargePaymentMethodDetailsAfterpayClearpay`
  * Add support for `AllowRedirects` on `PaymentIntentAutomaticPaymentMethodsParams`, `PaymentIntentAutomaticPaymentMethods`, `SetupIntentAutomaticPaymentMethodsParams`, and `SetupIntentAutomaticPaymentMethods`
  * Add support for new values `amusement_tax` and `communications_tax` on enums `TaxCalculationLineItemTaxBreakdownTaxRateDetailsTaxType`, `TaxCalculationShippingCostTaxBreakdownTaxRateDetailsTaxType`, `TaxCalculationTaxBreakdownTaxRateDetailsTaxType`, and `TaxTransactionShippingCostTaxBreakdownTaxRateDetailsTaxType`
  * Add support for `Product` on `TaxTransactionLineItem`
* [#1691](https://github.com/stripe/stripe-go/pull/1691) Update generated code <!-- .hark/changes/2023-07-20_stripe-openapi_update-generated-code.change.md -->
  * Add support for new value `ro_tin` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Remove support for values `excluded_territory`, `jurisdiction_unsupported`, and `vat_exempt` from enums `CheckoutSessionShippingCostTaxesTaxabilityReason`, `CheckoutSessionTotalDetailsBreakdownTaxesTaxabilityReason`, `CreditNoteShippingCostTaxesTaxabilityReason`, `InvoiceShippingCostTaxesTaxabilityReason`, `LineItemTaxesTaxabilityReason`, `QuoteComputedRecurringTotalDetailsBreakdownTaxesTaxabilityReason`, `QuoteComputedUpfrontTotalDetailsBreakdownTaxesTaxabilityReason`, and `QuoteTotalDetailsBreakdownTaxesTaxabilityReason`
  * Add support for `UseStripeSDK` on `SetupIntentConfirmParams` and `SetupIntentParams`
  * Add support for new value `service_tax` on enum `TaxRateTaxType`

## <a id="74-26-0"></a>74.26.0 - 2023-07-13
* [#1688](https://github.com/stripe/stripe-go/pull/1688) Update generated code <!-- .hark/changes/2023-07-13_stripe-openapi_update-generated-code2.change.md -->
  * Add support for new resource `Tax.Settings`
  * Add support for `Get` and `Update` methods on resource `Settings`
  * Add support for new value `invalid_tax_location` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for `OrderID` on `ChargePaymentMethodDetailsAfterpayClearpay`
  * Add support for `AllowRedirects` on `PaymentIntentAutomaticPaymentMethodsParams`, `PaymentIntentAutomaticPaymentMethods`, `SetupIntentAutomaticPaymentMethodsParams`, and `SetupIntentAutomaticPaymentMethods`
  * Add support for new values `amusement_tax` and `communications_tax` on enums `TaxCalculationLineItemTaxBreakdownTaxRateDetailsTaxType`, `TaxCalculationShippingCostTaxBreakdownTaxRateDetailsTaxType`, `TaxCalculationTaxBreakdownTaxRateDetailsTaxType`, and `TaxTransactionShippingCostTaxBreakdownTaxRateDetailsTaxType`
  * Add support for `Product` on `TaxTransactionLineItem`

## <a id="74-25-0"></a>74.25.0 - 2023-07-06
* [#1684](https://github.com/stripe/stripe-go/pull/1684) Update generated code <!-- .hark/changes/2023-07-06_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Numeric` and `Text` on `PaymentLinkCustomFields`
  * Add support for `AutomaticTax` on `SubscriptionListParams`

## <a id="74-24-0"></a>74.24.0 - 2023-06-29
* [#1682](https://github.com/stripe/stripe-go/pull/1682) Update generated code <!-- .hark/changes/2023-06-29_stripe-openapi_update-generated-code.change.md -->
  * Add support for new value `application_fees_not_allowed` on enums `InvoiceLastFinalizationErrorCode`, `PaymentIntentLastPaymentErrorCode`, `SetupAttemptSetupErrorCode`, `SetupIntentLastSetupErrorCode`, and `StripeErrorCode`
  * Add support for new values `ad_nrt`, `ar_cuit`, `bo_tin`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `pe_ruc`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, and `vn_tin` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `TaxCalculationCustomerDetailsTaxIdsType`, and `TaxTransactionCustomerDetailsTaxIdsType`
  * Add support for `EffectiveAt` on `CreditNoteParams`, `CreditNotePreviewLinesParams`, `CreditNotePreviewParams`, `CreditNote`, `InvoiceParams`, and `Invoice`

## <a id="74-23-0"></a>74.23.0 - 2023-06-22
* [#1680](https://github.com/stripe/stripe-go/pull/1680) Deserialization test <!-- .hark/changes/2023-06-21_richardm_deserializat-test.change.md -->
* [#1678](https://github.com/stripe/stripe-go/pull/1678) Update generated code <!-- .hark/changes/2023-06-22_stripe-openapi_update-generated-code.change.md -->
  * Add support for `OnBehalfOf` on `Mandate`

## <a id="74-22-0"></a>74.22.0 - 2023-06-08
* [#1668](https://github.com/stripe/stripe-go/pull/1668) Remove v71 migration guide, moved to wiki <!-- .hark/changes/2023-06-05_anniel_remove-v71-migration.change.md -->
* [#1670](https://github.com/stripe/stripe-go/pull/1670) Update generated code <!-- .hark/changes/2023-06-08_stripe-openapi_update-generated-code.change.md -->
  * Add support for `TaxabilityReason` on `TaxCalculationTaxBreakdown`

## <a id="74-21-0"></a>74.21.0 - 2023-06-01
* [#1661](https://github.com/stripe/stripe-go/pull/1661) Generate error codes <!-- .hark/changes/2023-05-23_pakrym_generate-error-codes.change.md -->
* [#1660](https://github.com/stripe/stripe-go/pull/1660) Update generated code <!-- .hark/changes/2023-05-23_stripe-openapi_update-generated-code.change.md -->
* [#1662](https://github.com/stripe/stripe-go/pull/1662) Update generated code <!-- .hark/changes/2023-05-25_stripe-openapi_update-generated-code.change.md -->
  * Add support for `ZipPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `Zip` on `ChargePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for new value `zip` on enum `PaymentMethodType`
* [#1664](https://github.com/stripe/stripe-go/pull/1664) Update generated code <!-- .hark/changes/2023-06-01_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Numeric` and `Text` on `CheckoutSessionCustomFieldsParams` and `PaymentLinkCustomFieldsParams`
  * Add support for `MaximumLength` and `MinimumLength` on `CheckoutSessionCustomFieldsNumeric` and `CheckoutSessionCustomFieldsText`
  * Add support for new values `aba` and `swift` on enums `CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypes` and `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypes`
  * Add support for new value `us_bank_transfer` on enums `CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferType`, `PaymentIntentNextActionDisplayBankTransferInstructionsType`, and `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransferType`
  * Add support for `PreferredLocales` on `IssuingCardholderParams` and `IssuingCardholder`
  * Add support for `Description`, `IIN`, and `Issuer` on `PaymentMethodCardPresent` and `PaymentMethodInteracPresent`
  * Add support for `PayerEmail` on `PaymentMethodPaypal`

## <a id="74-20-0"></a>74.20.0 - 2023-05-25
* [#1661](https://github.com/stripe/stripe-go/pull/1661) Generate error codes <!-- .hark/changes/2023-05-23_pakrym_generate-error-codes2.change.md -->
* [#1660](https://github.com/stripe/stripe-go/pull/1660) Update generated code <!-- .hark/changes/2023-05-23_stripe-openapi_update-generated-code2.change.md -->
* [#1662](https://github.com/stripe/stripe-go/pull/1662) Update generated code <!-- .hark/changes/2023-05-25_stripe-openapi_update-generated-code2.change.md -->
  * Add support for `ZipPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `Zip` on `ChargePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for new value `zip` on enum `PaymentMethodType`

## <a id="74-19-0"></a>74.19.0 - 2023-05-19
* [#1657](https://github.com/stripe/stripe-go/pull/1657) Update generated code <!-- .hark/changes/2023-05-19_stripe-openapi_update-generated-code.change.md -->
  * Add support for `SubscriptionUpdateConfirm` and `SubscriptionUpdate` on `BillingPortalSessionFlowDataParams` and `BillingPortalSessionFlow`
  * Add support for new values `subscription_update_confirm` and `subscription_update` on enum `BillingPortalSessionFlowType`
  * Add support for `Link` on `ChargePaymentMethodDetailsCardWallet` and `PaymentMethodCardWallet`
  * Add support for `BuyerID` and `Cashtag` on `ChargePaymentMethodDetailsCashapp` and `PaymentMethodCashapp`
  * Add support for new values `amusement_tax` and `communications_tax` on enum `TaxRateTaxType`

## <a id="74-18-0"></a>74.18.0 - 2023-05-11
* [#1656](https://github.com/stripe/stripe-go/pull/1656) Update generated code <!-- .hark/changes/2023-05-11_anniel_update-generated-code.change.md -->

  Release specs are identical.
* [#1653](https://github.com/stripe/stripe-go/pull/1653) Update generated code <!-- .hark/changes/2023-05-11_anniel_update-generated-code2.change.md -->
  * Add support for `Paypal` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `MandatePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodDataParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
  * Add support for `NetworkToken` on `ChargePaymentMethodDetailsCard`
  * Add support for `TaxabilityReason` and `TaxableAmount` on `CheckoutSessionShippingCostTaxes`, `CheckoutSessionTotalDetailsBreakdownTaxes`, `CreditNoteShippingCostTaxes`, `CreditNoteTaxAmounts`, `InvoiceShippingCostTaxes`, `InvoiceTotalTaxAmounts`, `LineItemTaxes`, `QuoteComputedRecurringTotalDetailsBreakdownTaxes`, `QuoteComputedUpfrontTotalDetailsBreakdownTaxes`, and `QuoteTotalDetailsBreakdownTaxes`
  * Add support for new value `paypal` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for new value `eftpos_au` on enums `PaymentIntentPaymentMethodOptionsCardNetwork`, `SetupIntentPaymentMethodOptionsCardNetwork`, and `SubscriptionPaymentSettingsPaymentMethodOptionsCardNetwork`
  * Add support for new value `paypal` on enum `PaymentLinkPaymentMethodTypes`
  * Add support for `Brand`, `CardholderName`, `Country`, `ExpMonth`, `ExpYear`, `Fingerprint`, `Funding`, `Last4`, `Networks`, and `ReadMethod` on `PaymentMethodCardPresent` and `PaymentMethodInteracPresent`
  * Add support for `PreferredLocales` on `PaymentMethodInteracPresent`
  * Add support for new value `paypal` on enum `PaymentMethodType`
  * Add support for `EffectivePercentage` on `TaxRate`
  * Add support for `GBBankTransfer` and `JPBankTransfer` on `CustomerCashBalanceTransactionFundedBankTransfer `

## <a id="74-17-0"></a>74.17.0 - 2023-05-04
* [#1652](https://github.com/stripe/stripe-go/pull/1652) Update generated code <!-- .hark/changes/2023-05-04_stripe-openapi_update-generated-code.change.md -->
  * Add support for `Link` on `CheckoutSessionPaymentMethodOptionsParams` and `CheckoutSessionPaymentMethodOptions`
  * Add support for `Brand`, `Country`, `Description`, `ExpMonth`, `ExpYear`, `Fingerprint`, `Funding`, `IIN`, `Issuer`, `Last4`, `Network`, and `Wallet` on `SetupAttemptPaymentMethodDetailsCard`

## <a id="74-16-0"></a>74.16.0 - 2023-04-27
* [#1640](https://github.com/stripe/stripe-go/pull/1640) Update generated code <!-- .hark/changes/2023-04-13_stripe-openapi_update-generated-code.change.md -->
  * Release specs are identical.
* [#1643](https://github.com/stripe/stripe-go/pull/1643) Update generated code <!-- .hark/changes/2023-04-20_stripe-openapi_update-generated-code.change.md -->
* [#1644](https://github.com/stripe/stripe-go/pull/1644) Update generated code <!-- .hark/changes/2023-04-27_stripe-openapi_update-generated-code.change.md -->
  * Add support for `BillingCycleAnchor` and `ProrationBehavior` on `CheckoutSessionSubscriptionDataParams`
  * Add support for `TerminalID` on `IssuingAuthorizationMerchantData` and `IssuingTransactionMerchantData`
  * Add support for `Metadata` on `PaymentIntentCaptureParams`
  * Add support for `Checks` on `SetupAttemptPaymentMethodDetailsCard`
  * Add support for `TaxBreakdown` on `TaxCalculationShippingCost` and `TaxTransactionShippingCost`

## <a id="74-15-0"></a>74.15.0 - 2023-04-06
* [#1638](https://github.com/stripe/stripe-go/pull/1638) Update generated code <!-- .hark/changes/2023-04-06_richardm_update-generated-code.change.md -->
  * Add support for new value `link` on enum `PaymentMethodCardWalletType`
  * Add support for `Country` on `PaymentMethodLink`
  * Add support for `StatusDetails` on `PaymentMethodUsBankAccount`

## <a id="74-14-0"></a>74.14.0 - 2023-03-30
* [#1633](https://github.com/stripe/stripe-go/pull/1633) Trigger workflow for tags <!-- .hark/changes/2023-03-24_pakrym_trigger-workflow-tags.change.md -->
* [#1632](https://github.com/stripe/stripe-go/pull/1632) Update generated code (new) <!-- .hark/changes/2023-03-23_pakrym_update-generated-code.change.md -->

  Release specs are identical.
* [#1631](https://github.com/stripe/stripe-go/pull/1631) Update generated code (new) <!-- .hark/changes/2023-03-23_pakrym_update-generated-code2.change.md -->

  Release specs are identical.
* [#1635](https://github.com/stripe/stripe-go/pull/1635) Update generated code <!-- .hark/changes/2023-03-30_anniel_update-generated-code.change.md -->
  * Remove support for `New` method on resource `Tax.Transaction`
    * This is not a breaking change, as this method was deprecated before the Tax Transactions API was released in favor of the `CreateFromCalculation` method.
  * Add support for `ExportLicenseID` and `ExportPurposeCode` on `AccountCompanyParams`, `AccountCompany`, and `TokenAccountCompanyParams`
  * Remove support for value `deleted` from enum `InvoiceStatus`
    * This is not a breaking change, as the value was never returned or accepted as input.
  * Add support for `AmountTip` on `TestHelpersTerminalReaderPresentPaymentMethodParams`

## <a id="74-13-0"></a>74.13.0 - 2023-03-23
* [#1624](https://github.com/stripe/stripe-go/pull/1624) Update generated code <!-- .hark/changes/2023-03-23_pakrym_update-generated-code3.change.md -->
  * Add support for new resources `Tax.CalculationLineItem`, `Tax.Calculation`, `Tax.TransactionLineItem`, and `Tax.Transaction`
  * Add support for `ListLineItems` and `New` methods on resource `Calculation`
  * Add support for `CreateFromCalculation`, `CreateReversal`, `Get`, `ListLineItems`, and `New` methods on resource `Transaction`
  * Add support for `CurrencyConversion` on `CheckoutSession`
  * Add support for new value `link` on enum `PaymentLinkPaymentMethodTypes`
  * Add support for `AutomaticPaymentMethods` on `SetupIntentParams` and `SetupIntent`

## <a id="74-12-0"></a>74.12.0 - 2023-03-16
* [#1618](https://github.com/stripe/stripe-go/pull/1618) Install goimports before trying to run it <!-- .hark/changes/2023-03-15_pakrym_install-goimports-before.change.md -->
* [#1619](https://github.com/stripe/stripe-go/pull/1619) Update generated code (new) <!-- .hark/changes/2023-03-15_stripe-openapi_update-generated-code.change.md -->
  * Add support for `CashappPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `Cashapp` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `MandatePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for new value `cashapp` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for `PreferredLocale` on `PaymentIntentConfirmPaymentMethodOptionsAffirmParams`, `PaymentIntentPaymentMethodOptionsAffirmParams`, and `PaymentIntentPaymentMethodOptionsAffirm`
  * Add support for `CashappHandleRedirectOrDisplayQRCode` on `PaymentIntentNextAction` and `SetupIntentNextAction`
  * Add support for new value `cashapp` on enum `PaymentLinkPaymentMethodTypes`
  * Add support for new value `cashapp` on enum `PaymentMethodType`
* [#1622](https://github.com/stripe/stripe-go/pull/1622) API Updates <!-- .hark/changes/2023-03-17_richardm_api-updates.change.md -->
  * Add support for `CashAppPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `FutureRequirements` and `Requirements` on `BankAccount`
  * Add support for `CashApp` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `MandatePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `Country` on `ChargePaymentMethodDetailsLink`
  * Add support for new value `cashapp` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for `PreferredLocale` on `PaymentIntentConfirmPaymentMethodOptionsAffirmParams`, `PaymentIntentPaymentMethodOptionsAffirmParams`, and `PaymentIntentPaymentMethodOptionsAffirm`
  * Add support for new value `automatic_async` on enums `PaymentIntentCaptureMethod` and `PaymentLinkPaymentIntentDataCaptureMethod`
  * Add support for `CashAppHandleRedirectOrDisplayQRCode` on `PaymentIntentNextAction` and `SetupIntentNextAction`
  * Add support for new value `cashapp` on enum `PaymentLinkPaymentMethodTypes`
  * Add support for new value `cashapp` on enum `PaymentMethodType`

## <a id="74-11-0"></a>74.11.0 - 2023-03-09
* [#1616](https://github.com/stripe/stripe-go/pull/1616) API Updates <!-- .hark/changes/2023-03-09_anniel_api-updates.change.md -->
  * Add support for `CardIssuing` on `IssuingCardholderIndividualParams`
  * Add support for new value `requirements.past_due` on enum `IssuingCardholderRequirementsDisabledReason`
  * Add support for `CancellationDetails` on `SubscriptionCancelParams`, `SubscriptionParams`, and `Subscription`

## <a id="74-10-0"></a>74.10.0 - 2023-03-02
* [#1611](https://github.com/stripe/stripe-go/pull/1611) Run goimports on generated test suite <!-- .hark/changes/2023-02-24_pakrym_run-goimports-generated.change.md -->
* [#1613](https://github.com/stripe/stripe-go/pull/1613) Update golang.org/x/net <!-- .hark/changes/2023-03-01_pakrym_update-golang-org.change.md -->
* [#1614](https://github.com/stripe/stripe-go/pull/1614) API Updates <!-- .hark/changes/2023-03-02_pakrym_api-updates.change.md -->
  * Add support for `ReconciliationStatus` on `Payout`
  * Add support for new value `lease_tax` on enum `TaxRateTaxType`

## <a id="74-9-0"></a>74.9.0 - 2023-02-23
* [#1609](https://github.com/stripe/stripe-go/pull/1609) API Updates <!-- .hark/changes/2023-02-23_richardm_api-updates.change.md -->
  * Add support for new value `yoursafe` on enums `ChargePaymentMethodDetailsIdealBank`, `PaymentMethodIdealBank`, and `SetupAttemptPaymentMethodDetailsIdealBank`
  * Add support for new value `BITSNL2A` on enums `ChargePaymentMethodDetailsIdealBic`, `PaymentMethodIdealBic`, and `SetupAttemptPaymentMethodDetailsIdealBic`
  * Add support for new value `igst` on enum `TaxRateTaxType`

## <a id="74-8-0"></a>74.8.0 - 2023-02-16
* [#1603](https://github.com/stripe/stripe-go/pull/1603) Add an example of client mocking <!-- .hark/changes/2023-02-08_pakrym_add-example-client.change.md -->
* [#1604](https://github.com/stripe/stripe-go/pull/1604) Run lint on go 1.19 <!-- .hark/changes/2023-02-08_pakrym_run-lint-go.change.md -->
* [#1607](https://github.com/stripe/stripe-go/pull/1607) fix: deterministic encoding <!-- .hark/changes/2023-02-13_pakrym_fix-deterministi-encoding.change.md -->
* [#1605](https://github.com/stripe/stripe-go/pull/1605) API Updates <!-- .hark/changes/2023-02-16_anniel_api-updates.change.md -->
  * Add support for `RefundPayment` method on resource `Terminal.Reader`
  * Add support for new value `name` on enum `BillingPortalConfigurationFeaturesCustomerUpdateAllowedUpdates`
  * Add support for `CustomFields` on `CheckoutSessionParams`, `CheckoutSession`, `PaymentLinkParams`, and `PaymentLink`
  * Add support for `InteracPresent` on `TestHelpersTerminalReaderPresentPaymentMethodParams`
  * Change type of `TestHelpersTerminalReaderPresentPaymentMethodTypeParams` from `literal('card_present')` to `enum('card_present'|'interac_present')`
  * Add support for `RefundPayment` on `TerminalReaderAction`
  * Add support for new value `refund_payment` on enum `TerminalReaderActionType`

## <a id="74-7-0"></a>74.7.0 - 2023-02-02
* [#1562](https://github.com/stripe/stripe-go/pull/1562) add missing verify with micro-deposits next action <!-- .hark/changes/2023-01-20_pakrym_add-missing-verify.change.md -->
* [#1600](https://github.com/stripe/stripe-go/pull/1600) API Updates <!-- .hark/changes/2023-02-02_richardm_api-updates.change.md -->
  * Add support for `Resume` method on resource `Subscription`
  * Add support for `PaymentLink` on `CheckoutSessionListParams`
  * Add support for `TrialSettings` on `CheckoutSessionSubscriptionDataParams`, `SubscriptionParams`, and `Subscription`
  * Add support for new value `BE` on enums `CheckoutSessionPaymentMethodOptionsCustomerBalanceBankTransferEuBankTransferCountry`, `InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEuBankTransferCountry`, `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransferEuBankTransferCountry`, and `SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEuBankTransferCountry`
  * Add support for `ShippingCost` on `CreditNoteParams`, `CreditNotePreviewLinesParams`, `CreditNotePreviewParams`, `CreditNote`, `InvoiceParams`, and `Invoice`
  * Add support for `AmountShipping` on `CreditNote` and `Invoice`
  * Add support for `ShippingDetails` on `InvoiceParams` and `Invoice`
  * Add support for `SubscriptionResumeAt` on `InvoiceUpcomingLinesParams` and `InvoiceUpcomingParams`
  * Add support for `InvoiceCreation` on `PaymentLinkParams` and `PaymentLink`
  * Add support for new value `paused` on enum `SubscriptionStatus`
  * Add support for new value `funding_reversed` on enum `CustomerCashBalanceTransactionType`

## <a id="74-6-0"></a>74.6.0 - 2023-01-19
* [#1595](https://github.com/stripe/stripe-go/pull/1595) API Updates <!-- .hark/changes/2023-01-19_pakrym_api-updates.change.md -->
  * Add support for `VerificationSession` on `EphemeralKeyParams`
  * Add missing enum values to `RefundStatus`, `PersonVerificationDetailsCode`, `PersonVerificationDocumentDetailsCode`, `AccountCompanyVerificationDocumentDetailsCode` .

## <a id="74-5-0"></a>74.5.0 - 2023-01-05
* [#1588](https://github.com/stripe/stripe-go/pull/1588) API Updates <!-- .hark/changes/2023-01-05_anniel_api-updates.change.md -->
  * Add support for `CardIssuing` on `IssuingCardholderIndividual`

## <a id="74-4-0"></a>74.4.0 - 2022-12-22
* [#1586](https://github.com/stripe/stripe-go/pull/1586) API Updates <!-- .hark/changes/2022-12-22_richardm_api-updates.change.md -->
  * Add support for `UsingMerchantDefault` on `CashBalanceSettings`
  * Change type of `CheckoutSessionCancelUrl` from `string` to `nullable(string)`

## <a id="74-3-0"></a>74.3.0 - 2022-12-15
* [#1581](https://github.com/stripe/stripe-go/pull/1581) API Updates <!-- .hark/changes/2022-12-08_pakrym_api-updates.change.md -->
* [#1584](https://github.com/stripe/stripe-go/pull/1584) API Updates <!-- .hark/changes/2022-12-15_anniel_api-updates.change.md -->
  * Add support for new value `invoice_overpaid` on enum `CustomerBalanceTransactionType`

## <a id="74-2-0"></a>74.2.0 - 2022-12-06
* [#1575](https://github.com/stripe/stripe-go/pull/1575) Add version to go reference path <!-- .hark/changes/2022-11-22_anniel_add-version-go.change.md -->
* [#1579](https://github.com/stripe/stripe-go/pull/1579) API Updates <!-- .hark/changes/2022-12-06_richardm_api-updates.change.md -->
  * Add support for `FlowData` on `BillingPortalSessionParams`
  * Add support for `Flow` on `BillingPortalSession`
* [#1578](https://github.com/stripe/stripe-go/pull/1578) API Updates <!-- .hark/changes/2022-12-06_richardm_api-updates2.change.md -->
  * Add support for `IndiaInternationalPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `InvoiceCreation` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `Invoice` on `CheckoutSession`
  * Add support for `Metadata` on `SubscriptionSchedulePhasesItemsParams` and `SubscriptionSchedulePhasesItems`

## <a id="74-1-0"></a>74.1.0 - 2022-11-17
* [#1574](https://github.com/stripe/stripe-go/pull/1574) API Updates <!-- .hark/changes/2022-11-17_pakrym_api-updates.change.md -->
  * Add support for `CustomText` on `CheckoutSessionParams`, `CheckoutSession`, `PaymentLinkParams`, and `PaymentLink`
  * Add support for `HostedInstructionsURL` on `PaymentIntentNextActionPaynowDisplayQrCode` and `PaymentIntentNextActionWechatPayDisplayQrCode`

## <a id="74-0-0"></a>74.0.0 - 2022-11-16
This release changes the pinned API version to `2022-11-15`.

Breaking changes that arose during code generation of the library that we postponed for the next major version. For changes to the Stripe products, read more at https://docs.stripe.com/changelog/2022-11-15.

"⚠️" symbol highlights breaking changes.

⚠️ Removed

* [#1554](https://github.com/stripe/stripe-go/pull/1554) Dropped support for Go versions less than 1.15 <!-- .hark/changes/2022-10-12_anniel_dropped-support-go.change.md -->
* [#1555](https://github.com/stripe/stripe-go/pull/1555) Removed deprecated `CheckoutSessionSubscriptionDataParams.Items` field. <!-- .hark/changes/2022-10-12_anniel_removed-deprecated-checkoutsess.change.md -->
* [#1555](https://github.com/stripe/stripe-go/pull/1555) Removed `lineitem.Product` property that was released by mistake. <!-- .hark/changes/2022-10-12_anniel_removed-lineitem-product.change.md -->
* [#1557](https://github.com/stripe/stripe-go/pull/1557) Removed deprecated `sku` resource <!-- .hark/changes/2022-10-17_anniel_removed-deprecated-sku.change.md -->
* [#1566](https://github.com/stripe/stripe-go/pull/1566) Removed deprecated `EphemeralKey.AssociatedObjects` field. <!-- .hark/changes/2022-11-04_pakrym_removed-deprecated-ephemeralkey.change.md -->
* Remove support for `TOSShownAndAccepted` on `CheckoutSessionPaymentMethodOptionsPaynowParams`. The property was mistakenly released and never worked ([#1571](https://github.com/stripe/stripe-go/pull/1571)). <!-- .hark/changes/2022-11-16_unknown_remove-support-tosshownanda.change.md -->
* Removed `Charges` field on `PaymentIntent` and replace it with `LatestCharge`. (https://github.com/stripe/stripe-go/pull/1570) <!-- .hark/changes/2022-11-16_unknown_removed-charges-field.change.md -->
* Removed deprecated `Amount`, `Currency`, `Description`, `Images`, `Name` properties from `CheckoutSessionLineItemParams` (https://github.com/stripe/stripe-go/pull/1570) <!-- .hark/changes/2022-11-16_unknown_removed-deprecated-amount.change.md -->

## <a id="73-16-0"></a>73.16.0 - 2022-11-08
* [#1568](https://github.com/stripe/stripe-go/pull/1568) API Updates <!-- .hark/changes/2022-11-07_pakrym_api-updates.change.md -->
  * Add support for `ReasonMessage` on `IssuingAuthorizationRequestHistory`
  * Add support for new value `webhook_error` on enum `IssuingAuthorizationRequestHistoryReason`

## <a id="73-15-0"></a>73.15.0 - 2022-11-03
* [#1563](https://github.com/stripe/stripe-go/pull/1563) API Updates <!-- .hark/changes/2022-11-02_kamil_api-updates.change.md -->
  * Add support for `OnBehalfOf` on `CheckoutSessionSubscriptionDataParams`, `SubscriptionParams`, `SubscriptionScheduleDefaultSettingsParams`, `SubscriptionScheduleDefaultSettings`, `SubscriptionSchedulePhasesParams`, `SubscriptionSchedulePhases`, and `Subscription`
  * Add support for new values `eg_tin`, `ph_tin`, and `tr_tin` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `OrderTaxDetailsTaxIdsType`, and `TaxIdType`
  * Add support for `TaxBehavior` and `TaxCode` on `InvoiceItemParams`, `InvoiceUpcomingInvoiceItemsParams`, and `InvoiceUpcomingLinesInvoiceItemsParams`

## <a id="73-14-0"></a>73.14.0 - 2022-10-20
* [#1560](https://github.com/stripe/stripe-go/pull/1560) API Updates <!-- .hark/changes/2022-10-20_richardm_api-updates.change.md -->
  * Add support for new values `jp_trn` and `ke_pin` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, `OrderTaxDetailsTaxIdsType`, and `TaxIdType`
  * Add support for `Tipping` on `TerminalReaderActionProcessPaymentIntentProcessConfig` and `TerminalReaderProcessPaymentIntentProcessConfigParams`

## <a id="73-13-0"></a>73.13.0 - 2022-10-13
* [#1553](https://github.com/stripe/stripe-go/pull/1553) Add RequestLogURL on Error <!-- .hark/changes/2022-10-10_richardm_add-requestlogur-error.change.md -->
* [#1558](https://github.com/stripe/stripe-go/pull/1558) API Updates <!-- .hark/changes/2022-10-13_richardm_api-updates.change.md -->
  * Add support for `NetworkData` on `IssuingAuthorization`

## <a id="73-12-0"></a>73.12.0 - 2022-10-06
* [#1551](https://github.com/stripe/stripe-go/pull/1551) API Updates <!-- .hark/changes/2022-10-06_kamil_api-updates.change.md -->
  * Add support for new value `invalid_dob_age_under_18` on enums `AccountFutureRequirementsErrorsCode`, `AccountRequirementsErrorsCode`, `CapabilityFutureRequirementsErrorsCode`, `CapabilityRequirementsErrorsCode`, `PersonFutureRequirementsErrorsCode`, and `PersonRequirementsErrorsCode`
  * Add support for new value `bank_of_china` on enums `ChargePaymentMethodDetailsFpxBank` and `PaymentMethodFpxBank`
  * Add support for `Klarna` on `SetupAttemptPaymentMethodDetails`

## <a id="73-11-0"></a>73.11.0 - 2022-09-29
* [#1549](https://github.com/stripe/stripe-go/pull/1549) API Updates <!-- .hark/changes/2022-09-29_yejia_api-updates.change.md -->
  * Change type of `ChargePaymentMethodDetailsCardPresentIncrementalAuthorizationSupported` and `ChargePaymentMethodDetailsCardPresentOvercaptureSupported` from `nullable(boolean)` to `boolean`
  * Add support for `Created` on `CheckoutSession`
  * Add support for `SetupFutureUsage` on `PaymentIntentConfirmPaymentMethodOptionsPixParams`, `PaymentIntentPaymentMethodOptionsPixParams`, and `PaymentIntentPaymentMethodOptionsPix`
  * Deprecate `CheckoutSessionSubscriptionDataTransferDataParams.items` and `CheckoutSessionSubscriptionDataItemParams` (use the `line_items` param instead). This will be removed in the next major version.

## <a id="73-10-0"></a>73.10.0 - 2022-09-22
* ⚠️ [#1547](https://github.com/stripe/stripe-go/pull/1547) API Updates <!-- .hark/changes/2022-09-22_pakrym_api-updates.change.md -->
  * Add support for `TermsOfService` on `CheckoutSessionConsentCollectionParams`, `CheckoutSessionConsentCollection`, `CheckoutSessionConsent`, `PaymentLinkConsentCollectionParams`, and `PaymentLinkConsentCollection`
  * ⚠️ Remove support for `Plan` on `CheckoutSessionPaymentMethodOptionsCardInstallmentsParams`. The property was mistakenly released and never worked.
  * Add support for `StatementDescriptor` on `PaymentIntentIncrementAuthorizationParams`

## <a id="73-9-0"></a>73.9.0 - 2022-09-15
* [#1545](https://github.com/stripe/stripe-go/pull/1545) Export UnsignedPayload/SignedPayload fields <!-- .hark/changes/2022-09-12_yejia_export-unsignedpayl-signedpayloa.change.md -->
* [#1546](https://github.com/stripe/stripe-go/pull/1546) API Updates <!-- .hark/changes/2022-09-15_kamil_api-updates.change.md -->
  * Add support for `Pix` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `FromInvoice` on `InvoiceParams` and `Invoice`
  * Add support for `LatestRevision` on `Invoice`
  * Add support for `Amount` on `IssuingDisputeParams`
  * Add support for `PixDisplayQRCode` on `PaymentIntentNextAction`
  * Add support for new value `pix` on enum `PaymentLinkPaymentMethodTypes`
  * Add support for new value `pix` on enum `PaymentMethodType`
  * Add support for `Created` on `TreasuryCreditReversal` and `TreasuryDebitReversal`

## <a id="73-8-0"></a>73.8.0 - 2022-09-09
* [#1543](https://github.com/stripe/stripe-go/pull/1543) API Updates <!-- .hark/changes/2022-09-09_yejia_api-updates.change.md -->
  * Add support for `RequireSignature` on `IssuingCardShippingParams` and `IssuingCardShipping`

## <a id="73-7-0"></a>73.7.0 - 2022-09-06
* [#1542](https://github.com/stripe/stripe-go/pull/1542) API Updates <!-- .hark/changes/2022-09-06_yejia_api-updates.change.md -->
  * Add support for new value `terminal_reader_splashscreen` on enum `FilePurpose`

## <a id="73-6-0"></a>73.6.0 - 2022-08-31
* [#1541](https://github.com/stripe/stripe-go/pull/1541) API Updates <!-- .hark/changes/2022-08-31_pakrym_api-updates.change.md -->
  * Add support for `Description` on `PaymentLinkSubscriptionDataParams` and `PaymentLinkSubscriptionData`

## <a id="73-5-0"></a>73.5.0 - 2022-08-26
* [#1533](https://github.com/stripe/stripe-go/pull/1533) Update README.md to clarify that API version can only be change in beta <!-- .hark/changes/2022-08-24_pakrym_update-readme-md.change.md -->
* [#1536](https://github.com/stripe/stripe-go/pull/1536) Add test coverage using coveralls <!-- .hark/changes/2022-08-25_anniel_add-test-coverage.change.md -->
* [#1537](https://github.com/stripe/stripe-go/pull/1537) API Updates <!-- .hark/changes/2022-08-26_dcr_api-updates.change.md -->
  * Add support for `LoginPage` on `BillingPortalConfigurationParams` and `BillingPortalConfiguration`
  * Add support for new value `deutsche_bank_ag` on enums `ChargePaymentMethodDetailsEpsBank` and `PaymentMethodEpsBank`
  * Add support for `Customs` and `PhoneNumber` on `IssuingCardShippingParams` and `IssuingCardShipping`
  * Add support for `Description` on `QuoteSubscriptionDataParams`, `QuoteSubscriptionData`, `SubscriptionScheduleDefaultSettingsParams`, `SubscriptionScheduleDefaultSettings`, `SubscriptionSchedulePhasesParams`, and `SubscriptionSchedulePhases`

## <a id="73-4-0"></a>73.4.0 - 2022-08-23
* [#1530](https://github.com/stripe/stripe-go/pull/1530) Add beta readme.md section <!-- .hark/changes/2022-08-23_pakrym_add-beta-readme.change.md -->
* [#1532](https://github.com/stripe/stripe-go/pull/1532) API Updates <!-- .hark/changes/2022-08-23_dcr_api-updates.change.md -->
  * Change type of `TreasuryOutboundTransferDestinationPaymentMethod` from `string` to `nullable(string)`
  * Change return type of `FundCashBalance` method on `Customer` from `Customer` to `CustomerCashBalanceTransaction`
    * This is technically a breaking change, but this return type was actually incorrect and so the result of this method did not deserialize correctly.
  * Change return type of `RetrieveFeatures` and `UpdateFeatures` methods on `TreasuryFinancialAccount` from `TreasuryFinancialAccount` to `TreasuryFinancialAccountFeatures`
    * This is technically a breaking change, but this return type was actually incorrect and so the result of this method did not deserialize correctly.

## <a id="73-3-0"></a>73.3.0 - 2022-08-19
* [#1526](https://github.com/stripe/stripe-go/pull/1526) Add a support section to the readme <!-- .hark/changes/2022-08-17_ramya_add-support-section.change.md -->
* [#1528](https://github.com/stripe/stripe-go/pull/1528) API Updates <!-- .hark/changes/2022-08-19_kamil_api-updates.change.md -->
  * Add support for new resource `CustomerCashBalanceTransaction`
  * Remove support for value `paypal` from enum `OrderPaymentSettingsPaymentMethodTypes`
  * Add support for `Currency` on `PaymentLink`
  * Add support for `Network` on `SetupIntentConfirmPaymentMethodOptionsCardParams`, `SetupIntentPaymentMethodOptionsCardParams`, `SubscriptionPaymentSettingsPaymentMethodOptionsCardParams`, and `SubscriptionPaymentSettingsPaymentMethodOptionsCard`
  * Change type of `TopupSource` from `$Source` to `nullable($Source)`

## <a id="73-2-0"></a>73.2.0 - 2022-08-11
* [#1524](https://github.com/stripe/stripe-go/pull/1524) API Updates <!-- .hark/changes/2022-08-11_anniel_api-updates.change.md -->
  * Add support for `PaymentMethodCollection` on `CheckoutSessionParams`, `CheckoutSession`, `PaymentLinkParams`, and `PaymentLink`

## <a id="73-1-0"></a>73.1.0 - 2022-08-09
* [#1402](https://github.com/stripe/stripe-go/pull/1402) Update testify version <!-- .hark/changes/2022-08-05_yejia_update-testify-version.change.md -->
* [#1520](https://github.com/stripe/stripe-go/pull/1520) Add GenerateTestSignedPayload to test webhook signing <!-- .hark/changes/2022-08-08_yejia_add-generatetest-test.change.md -->
* [#1282](https://github.com/stripe/stripe-go/pull/1282) Miscellaneous fixes to README.md <!-- .hark/changes/2022-08-08_yejia_miscellaneou-fixes-readme.change.md -->
* [#1519](https://github.com/stripe/stripe-go/pull/1519) API Updates <!-- .hark/changes/2022-08-05_pakrym_api-updates.change.md -->
  * Add support for `ExpiresAt` on `AppsSecretParams` and `AppsSecret`
* [#1522](https://github.com/stripe/stripe-go/pull/1522) API Updates <!-- .hark/changes/2022-08-09_yejia_api-updates.change.md -->
  * Add support for `ProcessConfig` on `TerminalReaderActionProcessPaymentIntent`

## <a id="73-0-1"></a>73.0.1 - 2022-08-03
* [#1517](https://github.com/stripe/stripe-go/pull/1517) Export ConstructEventOptions fields <!-- .hark/changes/2022-08-03_pakrym_export-constructeve-fields.change.md -->

## <a id="73-0-0"></a>73.0.0 - 2022-08-02
This release changes the pinned API version to `2022-08-01`.

This release includes breaking changes resulting from:

"⚠️" symbol highlights breaking changes.

* Cleaning up the SDK to remove deprecated/unused APIs and rename classes/methods/properties to sync with product APIs. Read more detailed description at https://github.com/stripe/stripe-go/wiki/Migration-guide-for-v73. <!-- .hark/changes/2022-08-02_unknown_cleaning-up-sdk.change.md -->
* Moving to use the new API version "2022-08-01". To learn more about these changes to Stripe products, see https://docs.stripe.com/changelog/2022-08-01 <!-- .hark/changes/2022-08-02_unknown_moving-use-new.change.md -->
* [#1512](https://github.com/stripe/stripe-go/pull/1512) Next major release changes <!-- .hark/changes/2022-08-01_yejia_next-major-release.change.md -->
* [#1513](https://github.com/stripe/stripe-go/pull/1513) API Updates <!-- .hark/changes/2022-08-02_pakrym_api-updates.change.md -->

### Added
* Add `CheckoutSessionShippingCostTax` and `CheckoutSessionShippingCost` classes <!-- .hark/changes/2022-08-02_unknown_add-checkoutsess-checkoutsess.change.md -->
* Add `CheckoutSessionSetupIntentDataParams.Metadata`. <!-- .hark/changes/2022-08-02_unknown_add-checkoutsess-metadata.change.md -->
* Add dedicated structs for different payment sources and transfers. <!-- .hark/changes/2022-08-02_unknown_add-dedicated-structs.change.md -->
* Add Invoice `UpcomingLines` method. <!-- .hark/changes/2022-08-02_unknown_add-invoice-upcomingline.change.md -->
* Add `IssuingCardCancellationReasonDesignRejected` constant to `IssuingCardCancellationReason`. <!-- .hark/changes/2022-08-02_unknown_add-issuingcardc-constant.change.md -->
* Add `SetupAttemptPaymentMethodDetailsCardThreeDSecureResultExempted` constant in `SetupAttemptPaymentMethodDetailsCardThreeDSecureResult`. <!-- .hark/changes/2022-08-02_unknown_add-setupattempt-constant.change.md -->
* Add `ShippingCost` and `ShippingDetails` properties to `CheckoutSession` resource. <!-- .hark/changes/2022-08-02_unknown_add-shippingcost-shippingdeta.change.md -->
* Add `SKUPackageDimensionsParams` and `SKUPackageDimensions`. <!-- .hark/changes/2022-08-02_unknown_add-skupackagedi-skupackagedi.change.md -->
* Add `Subscription.DeleteDiscount` methods. <!-- .hark/changes/2022-08-02_unknown_add-subscription-deletediscou.change.md -->
* Add `SubscriptionSchedulePhaseBillingCycleAnchor`, `SubscriptionSchedulePhaseBillingCycleAnchorAutomatic`, and `SubscriptionSchedulePhaseBillingCycleAnchorPhaseStart` <!-- .hark/changes/2022-08-02_unknown_add-subscription-subscription.change.md -->
* Add `SubscriptionSchedulePhaseInvoiceSettings` and `SubscriptionSchedulePhaseInvoiceSettingsParams ` <!-- .hark/changes/2022-08-02_unknown_add-subscription-subscription2.change.md -->
* Add `SubscriptionItemUsageRecordSummariesParams` <!-- .hark/changes/2022-08-02_unknown_add-subscription.change.md -->
* Add support for new value `invalid_tos_acceptance` on enums `AccountFutureRequirementsErrorsCode`, `AccountRequirementsErrorsCode`, `CapabilityFutureRequirementsErrorsCode`, `CapabilityRequirementsErrorsCode`, `PersonFutureRequirementsErrorsCode`, and `PersonRequirementsErrorsCode` <!-- .hark/changes/2022-08-02_unknown_add-support-new.change.md -->
* Add support for `ShippingCost` and `ShippingDetails` on `CheckoutSession` <!-- .hark/changes/2022-08-02_unknown_add-support-shippingcost.change.md -->
* Add `UsageRecordSummary` `UsageRecordSummaries`, and `UsageRecordSummaryList` methods in `SubscriptionItem` <!-- .hark/changes/2022-08-02_unknown_add-usagerecords-usagerecords.change.md -->
* Add `Validate` field to `Customer` resource. <!-- .hark/changes/2022-08-02_unknown_add-validate-field.change.md -->
* Add `Validate` field to `PaymentSourceParams`. <!-- .hark/changes/2022-08-02_unknown_add-validate-field2.change.md -->
* `TerminalLocation` `UnmarshalJSON` - make `TerminalLocation` expandable <!-- .hark/changes/2022-08-02_unknown_terminalloca-unmarshaljso-make.change.md -->

### ⚠️ Changed
* ⚠️ Add separate parameter struct for CreditNote `ListPreviewLines` (renamed to `PreviewLines`) method (`[CreditNoteLineItemListPreviewParams -> CreditNotePreviewParams].Lines` `CreditNoteLineParams` -> `CreditNotePreviewLineParams`) <!-- .hark/changes/2022-08-02_unknown_add-separate-parameter.change.md -->
* ⚠️ Add separate parameter struct for Invoice `GetNext` (renamed to `Upcoming`) method (`InvoiceUpcomingParams`, and nested params `InvoiceUpcomingLinesInvoiceItemPriceDataParams`, `InvoiceUpcomingLinesInvoiceItemDiscountParams`, `InvoiceUpcomingLinesDiscountParams`, `InvoiceUpcomingLinesInvoiceItemPeriodParams`). `Upcoming`-only fields `Coupon`, `CustomerDetails`, `InvoiceItems`, `Subscription`, `SubscriptionBillingCycleAnchor`, `Schedule`, `SubscriptionBillingCycleAnchor`, `SubscriptionBillingCycleAnchorNow`, `SubscriptionBillingCycleAnchorUnchanged`, `SubscriptionCancelAt`, `SubscriptionCancelAtPeriodEnd`, `SubscriptionCancelNow`, `SubscriptionDefaultTaxRates`, `SubscriptionItems`, `SubscriptionProrationBehavior`, `SubscriptionProrationDate`, `SubscriptionStartDate`, `SubscriptionTrialEnd`, `SubscriptionTrialEndNow`, and `SubscriptionTrialFromPlan` are removed from `InvoiceParams`. <!-- .hark/changes/2022-08-02_unknown_add-separate-parameter2.change.md -->
* ⚠️ Add separate structs for `BillingDetails` and `BillingDetailsParams`: `PaymentMethodBillingDetails`, `PaymentMethodBillingDetailsParams` <!-- .hark/changes/2022-08-02_unknown_add-separate-structs.change.md -->
* ⚠️ Add separate structs for `PaymentMethodCardNetwork`: `PaymentMethodCardNetworksAvailable`, `PaymentMethodCardNetworksPreferred` <!-- .hark/changes/2022-08-02_unknown_add-separate-structs2.change.md -->
* ⚠️ For BankAccount and Card client methods, check that exactly one of `params.Account` and `params.Customer` is set (previously they could both be set, but only one would be used, and it was different between BankAccount and Card) <!-- .hark/changes/2022-08-02_unknown_bankaccount-card-client.change.md -->
* ⚠️ Change resource names on `client#API` to be plural to be consistent with the library's naming conventions: <!-- .hark/changes/2022-08-02_unknown_change-resource-names.change.md -->
* ⚠️ Change types of various fields in `Account`, `ApplicationFee`, `BalanceTransaction`, `BillingPortalConfiguration`, `Card`, `Charge`, `Customer`, `Discount`, `Invoice`, `Issuing Card`,  `Issuing Dispute `, `Mandate `, `PaymentIntent`, `PaymentMethod`, `Payout`, `Plan `, `Plan `, `Refund`, `SetupIntent`, `Source`, `Source`, `Subscription`, `SubscriptionItem`, `SubscriptionSchedule`, `Terminal ConnectionToken`, `Terminal Location`, `Terminal Reader `, `Topup`, and `Transfer` (see Migration guide). <!-- .hark/changes/2022-08-02_unknown_change-types-various.change.md -->
* Fix `BalanceTransactionSource` `UnmarshalJSON` for when `BalanceTransactionSource.Type == "transfer_reversal"` (previously, we were checking if `Type == "reversal"`, which was always false) <!-- .hark/changes/2022-08-02_unknown_fix-balancetrans-unmarshaljso.change.md -->
* ⚠️ Move `BalanceTransaction` iterator from `balance.go` to `balancetransaction.go` <!-- .hark/changes/2022-08-02_unknown_move-balancetrans-iterator.change.md -->
* ⚠️ Move `Del` from `discount/client.go` to `customer/client.go` and rename to `DeleteDiscount` <!-- .hark/changes/2022-08-02_unknown_move-del-discount.change.md -->
* ⚠️ Move `DelSub` from `discount/client.go` to `subscription/client.go` and rename to `DeleteDiscount` <!-- .hark/changes/2022-08-02_unknown_move-delsub-discount.change.md -->
* Rename files to be consistent with the library's naming conventions. <!-- .hark/changes/2022-08-02_unknown_rename-files-consistent.change.md -->
  - `fee.go` to `applicationfee.go`
  - `fee/client.go` to `applicationfee/client.go`
  - `sub.go` to `subscription.go`
  - `sub/client.go` to `subscription/client.go`
  - `subitem.go` to `subscriptionitem.go`
  - `subitem/client.go` to `subscriptionitem/client.go`
  - `subschedule.go` to `subscriptionschedule.go`
  - `subschedule/client.go` to `subscriptionschedule/client.go`
  - `reversal.go` to `transferreversal.go`
  - `reversal/client.go` to `transferreversal/client.go`
* ⚠️ Rename structs, fields, enums, and methods to be consistent with the library's naming conventions and with the other Stripe SDKs. <!-- .hark/changes/2022-08-02_unknown_rename-structs-fields.change.md -->
  - `Ach` to `ACH`
  - `Acss` to `ACSS`
  - `Bic` to `BIC`
  - `Eps` to `EPS`
  - `FEDEX` to `FedEx`
  - `Iban` to `IBAN`
  - `Ideal` to `IDEAL`
  - `Sepa` to `SEPA`
  - `Wechat` to `WeChat`
  - `ExternalAccount` to `AccountExternalAccount`
  - `InvoiceLine` to `InvoiceLineItem`
  - `Person` structs/enums to use `Person` prefix
  - and others (see Migration guide)
* ⚠️ Replace `CardVerification` with field-specific enums (with the same values) <!-- .hark/changes/2022-08-02_unknown_replace-cardverifica-field.change.md -->
* ⚠️ Replace `FeeRefundParams.ApplicationFee` with `FeeRefundParams.Fee` and `FeeRefundParams.ID` <!-- .hark/changes/2022-08-02_unknown_replace-feerefundpar-applicationf.change.md -->
* ⚠️ Update `ErrorType`and `ErrorCode` values. <!-- .hark/changes/2022-08-02_unknown_update-errortypeand-errorcode.change.md -->
* ⚠️ Update the Webhook `ConstructEvent,` `ConstructEventIgnoringTolerance` and `ConstructEventWithTolerance` functions to return an error when the webhook event's API version does not match the stripe-go library API version. <!-- .hark/changes/2022-08-02_unknown_update-webhook-constructeve.change.md -->

### Deprecated
* The `SKU` resource has been deprecated. This will be replaced by https://stripe.com/docs/api/orders_v2. <!-- .hark/changes/2022-08-02_unknown_sku-resource-deprecated.change.md -->

### ⚠️ Removed
* ⚠️ Remove `AccountCapability` enum definition. This was not referenced in the library. <!-- .hark/changes/2022-08-02_unknown_remove-accountcapab-enum.change.md -->
* ⚠️ Remove `AccountCompany.RegistrationNumber` (Note: `RegistrationNumber` is still available on `AccountCompanyParams`, but is not returned in the response) <!-- .hark/changes/2022-08-02_unknown_remove-accountcompa-registration.change.md -->
* ⚠️ Remove `AccountParams.RequestedCapabilities` (use Capabilities instead: https://stripe.com/docs/connect/account-capabilities) <!-- .hark/changes/2022-08-02_unknown_remove-accountparam-requestedcap.change.md -->
* ⚠️ Remove `AccountRejectReason` (was only referenced in `account/client_test.go`, actual `AccountRejectParams.Reason` is `*string`) <!-- .hark/changes/2022-08-02_unknown_remove-accountrejec-only.change.md -->
* ⚠️ Remove `AccountSettingsParams.Dashboard` and `AccountSettingsDashboardParams` (Note: `Dashboard` are still available on `AccountSettings`, but it's not available as parameters for any of the methods) <!-- .hark/changes/2022-08-02_unknown_remove-accountsetti-dashboard.change.md -->
* ⚠️ Remove `BalanceTransactionStatus`. It was meant to be an enum, but none of the enum values were defined, so it was just an alias for string. <!-- .hark/changes/2022-08-02_unknown_remove-balancetrans-meant.change.md -->
* ⚠️ Remove `CardParams.AccountType`. `AccountType` does not exist on any client method for Card. It does on BankAccount, which is similar. <!-- .hark/changes/2022-08-02_unknown_remove-cardparams-accounttype.change.md -->
* ⚠️ Remove `CheckoutSessionLineItemPriceDataRecurringParams.AggregateUsage`, `CheckoutSessionLineItemPriceDataRecurringParams.TrialPeriodDays`, and `CheckoutSessionLineItemPriceDataRecurringParams.UsageType` <!-- .hark/changes/2022-08-02_unknown_remove-checkoutsess-aggregateusa.change.md -->
* ⚠️ Remove `CheckoutSessionTotalDetailsBreakdownTax.Deleted` <!-- .hark/changes/2022-08-02_unknown_remove-checkoutsess-deleted.change.md -->
* ⚠️ Remove `CheckoutSessionPaymentIntentDataParams.Params`, `CheckoutSessionSetupIntentDataParams.Params`, `CheckoutSessionSubscriptionDataParams.Params`. `Params` should only be embedded in root method struct, and has extraneous fields not applicable to child/sub structs. <!-- .hark/changes/2022-08-02_unknown_remove-checkoutsess-params.change.md -->
* ⚠️ Remove `CheckoutSessionTotalDetailsBreakdownTax.TaxRate`. Use `CheckoutSessionTotalDetailsBreakdownTax.Rate` <!-- .hark/changes/2022-08-02_unknown_remove-checkoutsess-taxrate.change.md -->
* ⚠️ Remove `CustomerParams.Token` <!-- .hark/changes/2022-08-02_unknown_remove-customerpara-token.change.md -->
* ⚠️ Remove `DefaultCurrency` property from `Customer` resource. Please use `Currency` property instead. <!-- .hark/changes/2022-08-02_unknown_remove-defaultcurre-property.change.md -->
* ⚠️ Remove `Del` method on `TaxRate` <!-- .hark/changes/2022-08-02_unknown_remove-del-method.change.md -->
* ⚠️ Remove `Discount` `APIResource` embed <!-- .hark/changes/2022-08-02_unknown_remove-discount-apiresource.change.md -->
* ⚠️ Remove `DiscountParams` <!-- .hark/changes/2022-08-02_unknown_remove-discountpara.change.md -->
* ⚠️ Remove `FilePurposeFoundersStockDocument` (`"founders_stock_document"` option for `File.Purpose`) <!-- .hark/changes/2022-08-02_unknown_remove-filepurposef-foundersstoc.change.md -->
* ⚠️ Remove `id` param from CheckoutSessions `ListLineItems`. Use `CheckoutSessionListLineItemsParams.Session` instead. <!-- .hark/changes/2022-08-02_unknown_remove-id-param.change.md -->
* ⚠️ Remove `InvoiceListLinesParams.Customer` and `InvoiceListLinesParams.Subscription` (these are not available for Invoice `ListLines`, but are available for `List`) <!-- .hark/changes/2022-08-02_unknown_remove-invoicelistl-customer.change.md -->
* ⚠️ Remove `InvoiceParams.Paid`. Use `invoice.status` to check for status. `invoice.status` is a read-only field. <!-- .hark/changes/2022-08-02_unknown_remove-invoiceparam-paid.change.md -->
* ⚠️ Remove `InvoiceParams.SubscriptionPlan` and `InvoiceParams.SubscriptionQuantity` (note: these would have been on `InvoiceUpcomingParams`) <!-- .hark/changes/2022-08-02_unknown_remove-invoiceparam-subscription.change.md -->
* ⚠️ Remove `IssuingAuthorizationRequestHistoryViolatedAuthorizationControlEntity` and `IssuingAuthorizationRequestHistoryViolatedAuthorizationControlName` (unused enums) <!-- .hark/changes/2022-08-02_unknown_remove-issuingautho-issuingautho.change.md -->
* ⚠️ Remove `IssuingCardSpendingControlsParams.SpendingLimitsCurrency`. `issuing_card` has `currency`, and `issuing_card.spending_controls.spending_limits.amount` will use that currency <!-- .hark/changes/2022-08-02_unknown_remove-issuingcards-spendinglimi.change.md -->
* ⚠️ Remove `IssuingDisputeEvidenceServiceNotAsDescribed.ProductDescription`, `IssuingDisputeEvidenceServiceNotAsDescribed.ProductType`, `IssuingDisputeEvidenceServiceNotAsDescribedParams.ProductDescription`, `IssuingDisputeEvidenceServiceNotAsDescribedParams.ProductType`, and `IssuingDisputeEvidenceServiceNotAsDescribedProductType`. `issuing_dispute.evidence.service_not_as_described` does not have `product_description` or `product_type`. `issuing_dispute.evidence.canceled` does. <!-- .hark/changes/2022-08-02_unknown_remove-issuingdispu-productdescr.change.md -->
* ⚠️ Remove the legacy Orders API <!-- .hark/changes/2022-08-02_unknown_remove-legacy-orders.change.md -->
* ⚠️ Remove `LineItem.Deleted` <!-- .hark/changes/2022-08-02_unknown_remove-lineitem-deleted.change.md -->
* ⚠️ Remove `LineItemTax.TaxRate`. Use `LineItemTax.Rate` instead. <!-- .hark/changes/2022-08-02_unknown_remove-lineitemtax-taxrate.change.md -->
* ⚠️ Remove `LoginLink.RedirectURL` <!-- .hark/changes/2022-08-02_unknown_remove-loginlink-redirecturl.change.md -->
* ⚠️ Remove `Name` from `RadarValueListItem` <!-- .hark/changes/2022-08-02_unknown_remove-name-radarvalueli.change.md -->
* ⚠️ Remove `PaymentIntentConfirmParams.PaymentMethodTypes` <!-- .hark/changes/2022-08-02_unknown_remove-paymentinten-paymentmetho.change.md -->
* ⚠️ Remove `PaymentIntentOffSession` (unused enum) <!-- .hark/changes/2022-08-02_unknown_remove-paymentinten-unused.change.md -->
* ⚠️ Remove `PaymentMethodFPX.TransactionID` <!-- .hark/changes/2022-08-02_unknown_remove-paymentmetho-transactioni.change.md -->
* ⚠️ Remove `Payout.BankAccount` and `Payout.Card` (These fields were never populated, use `PayoutDestination.BankAccount` and `PayoutDestination.Card` instead) <!-- .hark/changes/2022-08-02_unknown_remove-payout-bankaccount.change.md -->
* ⚠️ Remove `PlanParams.ProductID`. Use `PlanParams.Product.ID` instead. <!-- .hark/changes/2022-08-02_unknown_remove-planparams-productid.change.md -->
* ⚠️ Remove `ReviewReasonType` type from `Review` resource. Use `ReviewReason` instead <!-- .hark/changes/2022-08-02_unknown_remove-reviewreason-type.change.md -->
* ⚠️ Remove `SetupIntentCancellationReasonFailedInvoice` and `SetupIntentCancellationReasonFraudulent` values from `SetupIntentCancellationReason` <!-- .hark/changes/2022-08-02_unknown_remove-setupintentc-setupintentc.change.md -->
* ⚠️ Remove `Shipping` and `ShippingRate` properties from `CheckoutSession` resource. Please use `ShippingCost` and `ShippingDetails` properties instead. <!-- .hark/changes/2022-08-02_unknown_remove-shipping-shippingrate.change.md -->
* ⚠️ Remove `SigmaScheduledQueryRun.Query`. The field was invalid <!-- .hark/changes/2022-08-02_unknown_remove-sigmaschedul-query.change.md -->
* ⚠️ Remove `SKUParams.Description` and `SKU.Description` <!-- .hark/changes/2022-08-02_unknown_remove-skuparams-description.change.md -->
* ⚠️ Remove `Source.TypeData` and SourceParams and replace with payment method-specific fields (AUBECSDebit, Bancontact, Card, CardPresent, EPS, Giropay, IDEAL, Klarna, Multibanco, P24, SEPACreditTransfer, SEPADebit, Sofort, ThreeDSecure, Wechat) and `Source.AppendTo` method <!-- .hark/changes/2022-08-02_unknown_remove-source-typedata.change.md -->
* ⚠️ Remove `SourceMandateAcceptanceStatus`, `SourceMandateAcceptanceStatusAccepted`, `SourceMandateAcceptanceStatusRefused`, `SourceMandateNotificationMethod`, `SourceMandateNotificationMethodEmail`, `SourceMandateNotificationMethodManual`, and `SourceMandateNotificationMethodNone` <!-- .hark/changes/2022-08-02_unknown_remove-sourcemandat-sourcemandat.change.md -->
* ⚠️ Remove `SourceTransaction.CustomerData`. The field was deprecated <!-- .hark/changes/2022-08-02_unknown_remove-sourcetransa-customerdata.change.md -->
* ⚠️ Remove `SourceTransaction.TypeData` and `SourceTransaction.UnmarshalJSON`. Use payment specific fields - Remove `ACHCreditTransfer`, `CHFCreditTransfer`, `GBPCreditTransfer`, `PaperCheck`, and `SEPACreditTransfer` <!-- .hark/changes/2022-08-02_unknown_remove-sourcetransa-typedata.change.md -->
* ⚠️ Remove `SubscriptionParams.Card`, `SubscriptionParams.Plan`, and `SubscriptionParams.Quantity` <!-- .hark/changes/2022-08-02_unknown_remove-subscription-card.change.md -->
* ⚠️ Remove `SubscriptionItemParams.ID`. The field was deprecated <!-- .hark/changes/2022-08-02_unknown_remove-subscription-id.change.md -->
* ⚠️ Remove `Subscription.Plan` and `Subscription.Quantity` <!-- .hark/changes/2022-08-02_unknown_remove-subscription-plan.change.md -->
* ⚠️ Remove `SubscriptionPaymentBehavior`, `SubscriptionPaymentBehaviorAllowIncomplete`, `SubscriptionPaymentBehaviorErrorIfIncomplete`, and `SubscriptionPaymentBehaviorPendingIfIncomplete` <!-- .hark/changes/2022-08-02_unknown_remove-subscription-subscription.change.md -->
* ⚠️ Remove `SubscriptionProrationBehavior`, `SubscriptionProrationBehaviorAlwaysInvoice`, `SubscriptionProrationBehaviorCreateProrations`, and `SubscriptionProrationBehaviorNone` <!-- .hark/changes/2022-08-02_unknown_remove-subscription-subscription2.change.md -->
* ⚠️ Remove `SubscriptionSchedulePhaseAddInvoiceItemPriceDataRecurringParams` and `SubscriptionSchedulePhaseAddInvoiceItemPriceDataParams` <!-- .hark/changes/2022-08-02_unknown_remove-subscription-subscription3.change.md -->
* ⚠️ Remove `SubscriptionStatusAll` <!-- .hark/changes/2022-08-02_unknown_remove-subscription.change.md -->
* ⚠️ Remove `TerminalReaderList.Location` and `TerminalReaderList.Status` (Not available for the list, but is available for individual `TerminalReader`s in `TerminalReaderList.Data`) <!-- .hark/changes/2022-08-02_unknown_remove-terminalread-location.change.md -->
* ⚠️ Remove `TerminalReaderGetParams`. Use `TerminalReaderParams` instead. <!-- .hark/changes/2022-08-02_unknown_remove-terminalread-use.change.md -->
* ⚠️ Remove `Token.Email` and `TokenParams.Email` <!-- .hark/changes/2022-08-02_unknown_remove-token-email.change.md -->
* ⚠️ Remove `TopupParams.SetSource` <!-- .hark/changes/2022-08-02_unknown_remove-topupparams-setsource.change.md -->
* ⚠️ Remove `UnmarshalJSON` for resources that are not expandable: `BillingPortalSession`, `Capability`, `CheckoutSession`, `FileLink`, `InvoiceItem`, `LineItem`, `Person`, `WebhookEndpoint` <!-- .hark/changes/2022-08-02_unknown_remove-unmarshaljso-resources.change.md -->
* ⚠️ Remove `Updated` and `UpdatedBy` from `RadarValueList` <!-- .hark/changes/2022-08-02_unknown_remove-updated-updatedby.change.md -->
* ⚠️ Remove `WebhookEndpoint.Connected` <!-- .hark/changes/2022-08-02_unknown_remove-webhookendpo-connected.change.md -->
* ⚠️ Remove `WebhookEndpointListParams.Created` and `WebhookEndpointListParams.CreatedRange` (use `StartingAfter` from `ListParams`) <!-- .hark/changes/2022-08-02_unknown_remove-webhookendpo-created.change.md -->

## <a id="72-122-0"></a>72.122.0 - 2022-07-26
* [#1508](https://github.com/stripe/stripe-go/pull/1508) API Updates <!-- .hark/changes/2022-07-26_dcr_api-updates.change.md -->
  * Add support for new value `exempted` on enums `ChargePaymentMethodDetailsCardThreeDSecureResult` and `SetupAttemptPaymentMethodDetailsCardThreeDSecureResult`
  * Add support for `CustomerBalance` on `CheckoutSessionPaymentMethodOptionsParams` and `CheckoutSessionPaymentMethodOptions`

## <a id="72-121-0"></a>72.121.0 - 2022-07-25
* [#1507](https://github.com/stripe/stripe-go/pull/1507) API Updates <!-- .hark/changes/2022-07-25_dcr_api-updates.change.md -->
  * Add support for `Installments` on `CheckoutSessionPaymentMethodOptionsCardParams`, `CheckoutSessionPaymentMethodOptionsCard`, `InvoicePaymentSettingsPaymentMethodOptionsCardParams`, and `InvoicePaymentSettingsPaymentMethodOptionsCard`
  * Add support for `DefaultCurrency` and `InvoiceCreditBalance` on `Customer`
  * Add support for `Currency` on `InvoiceParams`
  * Add support for `DefaultMandate` on `InvoicePaymentSettingsParams` and `InvoicePaymentSettings`
  * Add support for `Mandate` on `InvoicePayParams`

## <a id="72-120-0"></a>72.120.0 - 2022-07-18
* [#1497](https://github.com/stripe/stripe-go/pull/1497) API Updates <!-- .hark/changes/2022-07-18_pakrym_api-updates.change.md -->
  * Add support for `BLIKPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `BLIK` on `ChargePaymentMethodDetails`, `MandatePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodDataParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
  * Change type of `CheckoutSessionConsentCollectionPromotionsParams`, `CheckoutSessionConsentCollectionPromotions`, `PaymentLinkConsentCollectionPromotionsParams`, and `PaymentLinkConsentCollectionPromotions` from `literal('auto')` to `enum('auto'|'none')`
  * Add support for new value `blik` on enum `PaymentLinkPaymentMethodTypes`
  * Add support for new value `blik` on enum `PaymentMethodType`

## <a id="72-119-0"></a>72.119.0 - 2022-07-12
* [#1494](https://github.com/stripe/stripe-go/pull/1494) API Updates <!-- .hark/changes/2022-07-12_yejia_api-updates.change.md -->
  * Add support for `CustomerDetails` on `CheckoutSessionListParams`

## <a id="72-118-0"></a>72.118.0 - 2022-07-07
* [#1491](https://github.com/stripe/stripe-go/pull/1491) API Updates <!-- .hark/changes/2022-07-06_pakrym_api-updates.change.md -->
  * Add support for `Customer` on `CheckoutSessionListParams` and `RefundParams`
  * Add support for `Currency` and `Origin` on `RefundParams`
* [#1492](https://github.com/stripe/stripe-go/pull/1492) API Updates <!-- .hark/changes/2022-07-07_pakrym_api-updates.change.md -->
  * Add support for `Currency` on `CheckoutSessionParams`, `InvoiceUpcomingLinesParams`, `InvoiceUpcomingParams`, `PaymentLinkParams`, `SubscriptionParams`, `SubscriptionSchedulePhasesParams`, `SubscriptionSchedulePhases`, and `Subscription`
  * Add support for `CurrencyOptions` on `CheckoutSessionShippingOptionsShippingRateDataFixedAmountParams`, `CouponParams`, `Coupon`, `OrderShippingCostShippingRateDataFixedAmountParams`, `PriceParams`, `Price`, `ProductDefaultPriceDataParams`, `PromotionCodeRestrictionsParams`, `PromotionCodeRestrictions`, `ShippingRateFixedAmountParams`, and `ShippingRateFixedAmount`
  * Add support for `Restrictions` on `PromotionCodeParams`
  * Add support for `FixedAmount` and `TaxBehavior` on `ShippingRateParams`

## <a id="72-117-0"></a>72.117.0 - 2022-06-29
* [#1483](https://github.com/stripe/stripe-go/pull/1483) Document use of undocumented parameters/properties <!-- .hark/changes/2022-06-27_rmanzer_document-use-undocumented.change.md -->
* [#1487](https://github.com/stripe/stripe-go/pull/1487) API Updates <!-- .hark/changes/2022-06-29_dcr_api-updates.change.md -->
  * Add support for `DeliverCard`, `FailCard`, `ReturnCard`, and `ShipCard` test helper methods on resource `Issuing.Card`
  * Change type of `PaymentLinkPaymentMethodTypesParams` and `PaymentLinkPaymentMethodTypes` from `literal('card')` to `enum`
  * Add support for `HostedRegulatoryReceiptURL` on `TreasuryReceivedCredit` and `TreasuryReceivedDebit`

## <a id="72-116-0"></a>72.116.0 - 2022-06-23
* [#1482](https://github.com/stripe/stripe-go/pull/1482) Use the generated API version <!-- .hark/changes/2022-06-22_pakrym_use-generated-api.change.md -->
* [#1484](https://github.com/stripe/stripe-go/pull/1484) API Updates <!-- .hark/changes/2022-06-23_dcr_api-updates.change.md -->
  * Add support for `CaptureMethod` on `PaymentIntentConfirmParams` and `PaymentIntentParams`
* [#1481](https://github.com/stripe/stripe-go/pull/1481) API Updates <!-- .hark/changes/2022-06-23_dcr_api-updates2.change.md -->
  * Add support for `PromptPayPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `PromptPay` on `ChargePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `SubtotalExcludingTax` on `CreditNote` and `Invoice`
  * Add support for `AmountExcludingTax` and `UnitAmountExcludingTax` on `CreditNoteLineItem` and `InvoiceLineItem`
  * Add support for `RenderingOptions` on `InvoiceParams`
  * Add support for `TotalExcludingTax` on `Invoice`
  * Add support for new value `promptpay` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for `AutomaticPaymentMethods` on `OrderPaymentSettings`
  * Add support for `PromptPayDisplayQRCode` on `PaymentIntentNextAction`
  * Add support for new value `promptpay` on enum `PaymentMethodType`

## <a id="72-115-0"></a>72.115.0 - 2022-06-17
* [#1478](https://github.com/stripe/stripe-go/pull/1478) Fix test assert to allow beta versions <!-- .hark/changes/2022-06-15_pakrym_fix-test-assert.change.md -->
* [#1475](https://github.com/stripe/stripe-go/pull/1475) Trigger workflows on beta branches <!-- .hark/changes/2022-06-15_pakrym_trigger-workflows-beta.change.md -->
* [#1477](https://github.com/stripe/stripe-go/pull/1477) API Updates <!-- .hark/changes/2022-06-17_kamil_api-updates.change.md -->
  * Add support for `FundCashBalance` test helper method on resource `Customer`
  * Add support for `StatementDescriptorPrefixKana` and `StatementDescriptorPrefixKanji` on `AccountSettingsCardPaymentsParams`, `AccountSettingsCardPayments`, and `AccountSettingsPayments`
  * Add support for `StatementDescriptorSuffixKana` and `StatementDescriptorSuffixKanji` on `CheckoutSessionPaymentMethodOptionsCardParams`, `CheckoutSessionPaymentMethodOptionsCard`, `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardParams`, and `PaymentIntentPaymentMethodOptionsCard`
  * Add support for `TotalExcludingTax` on `CreditNote`
  * Change type of `CustomerInvoiceSettingsRenderingOptionsParams` from `rendering_options_param` to `emptyStringable(rendering_options_param)`
  * Add support for `RenderingOptions` on `CustomerInvoiceSettings` and `Invoice`

## <a id="72-114-0"></a>72.114.0 - 2022-06-09
* [#1473](https://github.com/stripe/stripe-go/pull/1473) API Updates <!-- .hark/changes/2022-06-09_pakrym_api-updates.change.md -->
  * Add support for `Treasury` on `AccountSettingsParams` and `AccountSettings`
  * Add support for `RenderingOptions` on `CustomerInvoiceSettingsParams`
  * Add support for `EUBankTransfer` on `CustomerCreateFundingInstructionsBankTransferParams`, `InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams`, `InvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer`, `OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams`, `OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer`, `PaymentIntentConfirmPaymentMethodOptionsCustomerBalanceBankTransferParams`, `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransferParams`, `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransfer`, `SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferParams`, and `SubscriptionPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer`
  * Change type of `CustomerCreateFundingInstructionsBankTransferRequestedAddressTypesParams` from `literal('zengin')` to `enum('iban'|'sort_code'|'spei'|'zengin')`
  * Change type of `CustomerCreateFundingInstructionsBankTransferTypeParams`, `OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferTypeParams`, `OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType`, `PaymentIntentConfirmPaymentMethodOptionsCustomerBalanceBankTransferTypeParams`, `PaymentIntentNextActionDisplayBankTransferInstructionsType`, `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransferTypeParams`, and `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransferType` from `literal('jp_bank_transfer')` to `enum('eu_bank_transfer'|'gb_bank_transfer'|'jp_bank_transfer'|'mx_bank_transfer')`
  * Add support for `Iban`, `SortCode`, and `Spei` on `FundingInstructionsBankTransferFinancialAddresses` and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddresses`
  * Add support for new values `bacs`, `fps`, and `spei` on enums `FundingInstructionsBankTransferFinancialAddressesSupportedNetworks` and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesSupportedNetworks`
  * Add support for new values `sort_code` and `spei` on enums `FundingInstructionsBankTransferFinancialAddressesType` and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesType`
  * Change type of `OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypesParams`, `OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypes`, `PaymentIntentConfirmPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypesParams`, `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypesParams`, and `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransferRequestedAddressTypes` from `literal('zengin')` to `enum`
  * Add support for `CustomUnitAmount` on `PriceParams` and `Price`

## <a id="72-113-0"></a>72.113.0 - 2022-06-08
* [#1469](https://github.com/stripe/stripe-go/pull/1469) Add test for cash balance methods. <!-- .hark/changes/2022-06-08_dcr_add-test-cash.change.md -->
* [#1472](https://github.com/stripe/stripe-go/pull/1472) API Updates <!-- .hark/changes/2022-06-08_pakrym_api-updates.change.md -->
  * Add support for `Affirm`, `Bancontact`, `Card`, `Ideal`, `P24`, and `Sofort` on `CheckoutSessionPaymentMethodOptionsParams` and `CheckoutSessionPaymentMethodOptions`
  * Add support for `AUBECSDebit`, `AfterpayClearpay`, `BACSDebit`, `EPS`, `FPX`, `Giropay`, `Grabpay`, `Klarna`, `PayNow`, and `SepaDebit` on `CheckoutSessionPaymentMethodOptionsParams`
  * Add support for `SetupFutureUsage` on `CheckoutSessionPaymentMethodOptionsAcssDebitParams`, `CheckoutSessionPaymentMethodOptionsAcssDebit`, `CheckoutSessionPaymentMethodOptionsAfterpayClearpay`, `CheckoutSessionPaymentMethodOptionsAlipayParams`, `CheckoutSessionPaymentMethodOptionsAlipay`, `CheckoutSessionPaymentMethodOptionsAuBecsDebit`, `CheckoutSessionPaymentMethodOptionsBacsDebit`, `CheckoutSessionPaymentMethodOptionsBoletoParams`, `CheckoutSessionPaymentMethodOptionsBoleto`, `CheckoutSessionPaymentMethodOptionsEps`, `CheckoutSessionPaymentMethodOptionsFpx`, `CheckoutSessionPaymentMethodOptionsGiropay`, `CheckoutSessionPaymentMethodOptionsGrabpay`, `CheckoutSessionPaymentMethodOptionsKlarna`, `CheckoutSessionPaymentMethodOptionsKonbiniParams`, `CheckoutSessionPaymentMethodOptionsKonbini`, `CheckoutSessionPaymentMethodOptionsOxxoParams`, `CheckoutSessionPaymentMethodOptionsOxxo`, `CheckoutSessionPaymentMethodOptionsPaynow`, `CheckoutSessionPaymentMethodOptionsSepaDebit`, `CheckoutSessionPaymentMethodOptionsUsBankAccountParams`, `CheckoutSessionPaymentMethodOptionsUsBankAccount`, and `CheckoutSessionPaymentMethodOptionsWechatPayParams`
  * Add support for `AttachToSelf` on `SetupAttempt`, `SetupIntentListParams`, and `SetupIntentParams`
  * Add support for `FlowDirections` on `SetupAttempt` and `SetupIntentParams`

## <a id="72-112-0"></a>72.112.0 - 2022-06-01
* [#1471](https://github.com/stripe/stripe-go/pull/1471) API Updates <!-- .hark/changes/2022-06-01_dcr_api-updates.change.md -->
  * Add support for `RadarOptions` on `ChargeParams`, `Charge`, `PaymentIntentConfirmParams`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `AccountHolderName`, `AccountNumber`, `AccountType`, `BankCode`, `BankName`, `BranchCode`, and `BranchName` on `FundingInstructionsBankTransferFinancialAddressesZengin` and `PaymentIntentNextActionDisplayBankTransferInstructionsFinancialAddressesZengin`
  * Change type of `OrderPaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferType` and `PaymentIntentPaymentMethodOptionsCustomerBalanceBankTransferType` from `enum` to `literal('jp_bank_transfer')`
  * Add support for `Network` on `SetupIntentPaymentMethodOptionsCard`
  * Add support for new value `simulated_wisepos_e` on enum `TerminalReaderDeviceType`

## <a id="72-111-0"></a>72.111.0 - 2022-05-26
* [#1466](https://github.com/stripe/stripe-go/pull/1466) API Updates <!-- .hark/changes/2022-05-26_pakrym_api-updates.change.md -->
  * Add support for `AffirmPayments` and `LinkPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `IDNumberSecondary` on `AccountIndividualParams`, `PersonParams`, `TokenAccountIndividualParams`, and `TokenPersonParams`
  * Add support for `HostedInstructionsURL` on `PaymentIntentNextActionDisplayBankTransferInstructions`
  * Add support for `IDNumberSecondaryProvided` on `Person`
  * Add support for `CardIssuing` on `TreasuryFinancialAccountFeaturesParams` and `TreasuryFinancialAccountUpdateFeaturesParams`

## <a id="72-110-0"></a>72.110.0 - 2022-05-23
* [#1465](https://github.com/stripe/stripe-go/pull/1465) API Updates <!-- .hark/changes/2022-05-23_pakrym_api-updates.change.md -->
  * Add support for `Treasury` on `AccountCapabilitiesParams` and `AccountCapabilities`

## <a id="72-109-0"></a>72.109.0 - 2022-05-23
* [#1464](https://github.com/stripe/stripe-go/pull/1464) API Updates <!-- .hark/changes/2022-05-23_pakrym_api-updates2.change.md -->
  * Add support for new resource `Apps.Secret`
  * Add support for `Affirm` on `ChargePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
  * Add support for `Link` on `ChargePaymentMethodDetails`, `MandatePaymentMethodDetails`, `OrderPaymentSettingsPaymentMethodOptionsParams`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`, `SetupAttemptPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, `SetupIntentConfirmPaymentMethodOptionsParams`, `SetupIntentPaymentMethodDataParams`, `SetupIntentPaymentMethodOptionsParams`, and `SetupIntentPaymentMethodOptions`
  * Add support for new value `link` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for new values `affirm` and `link` on enum `PaymentMethodType`

## <a id="72-108-0"></a>72.108.0 - 2022-05-19
* [#1462](https://github.com/stripe/stripe-go/pull/1462) update build status label and remove outdated code coverage label <!-- .hark/changes/2022-05-16_pakrym_update-build-status.change.md -->
* [#1461](https://github.com/stripe/stripe-go/pull/1461) API Updates <!-- .hark/changes/2022-05-17_richardm_api-updates.change.md -->
  * Add support for `Description` on `CheckoutSessionSubscriptionDataParams`, `SubscriptionParams`, and `Subscription`
  * Add support for `ConsentCollection`, `PaymentIntentData`, `ShippingOptions`, `SubmitType`, and `TaxIDCollection` on `PaymentLinkParams` and `PaymentLink`
  * Add support for `CustomerCreation` on `PaymentLinkParams` and `PaymentLink`
  * Add support for `Metadata` on `SubscriptionSchedulePhasesParams` and `SubscriptionSchedulePhases`
* [#1463](https://github.com/stripe/stripe-go/pull/1463) API Updates <!-- .hark/changes/2022-05-19_richardm_api-updates.change.md -->
  * Add support for new resources `Treasury.CreditReversal`, `Treasury.DebitReversal`, `Treasury.FinancialAccountFeatures`, `Treasury.FinancialAccount`, `Treasury.FlowDetails`, `Treasury.InboundTransfer`, `Treasury.OutboundPayment`, `Treasury.OutboundTransfer`, `Treasury.ReceivedCredit`, `Treasury.ReceivedDebit`, `Treasury.TransactionEntry`, and `Treasury.Transaction`
  * Add support for `RetrievePaymentMethod` method on resource `Customer`
  * Add support for `ListOwners` and `List` methods on resource `FinancialConnections.Account`
  * Change type of `BillingPortalSessionReturnUrl` from `string` to `nullable(string)`
  * Add support for `AUBECSDebit`, `AfterpayClearpay`, `BACSDebit`, `EPS`, `FPX`, `Giropay`, `Grabpay`, `Klarna`, `PayNow`, and `SepaDebit` on `CheckoutSessionPaymentMethodOptions`
  * Add support for `Treasury` on `IssuingAuthorization`, `IssuingDisputeParams`, `IssuingDispute`, and `IssuingTransaction`
  * Add support for `FinancialAccount` on `IssuingCardParams` and `IssuingCard`
  * Add support for `ClientSecret` on `Order`
  * Add support for `Networks` on `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountParams`, `PaymentMethodUsBankAccount`, `SetupIntentConfirmPaymentMethodOptionsUsBankAccountParams`, and `SetupIntentPaymentMethodOptionsUsBankAccountParams`
  * Add support for `AttachToSelf` and `FlowDirections` on `SetupIntent`
  * Add support for `SaveDefaultPaymentMethod` on `SubscriptionPaymentSettingsParams` and `SubscriptionPaymentSettings`
  * Add support for `CZK` on `TerminalConfigurationTippingParams` and `TerminalConfigurationTipping`

## <a id="72-107-0"></a>72.107.0 - 2022-05-11
* [#1459](https://github.com/stripe/stripe-go/pull/1459) API Updates <!-- .hark/changes/2022-05-10_richardm_api-updates.change.md -->
  * Add support for `AmountDiscount`, `AmountTax`, and `Product` on `LineItem`

## <a id="72-106-0"></a>72.106.0 - 2022-05-05
* [#1457](https://github.com/stripe/stripe-go/pull/1457) API Updates <!-- .hark/changes/2022-05-05_dcr_api-updates.change.md -->
  * Add support for `DefaultPriceData` on `ProductParams`
  * Add support for `DefaultPrice` on `ProductParams` and `Product`
  * Add support for `InstructionsEmail` on `RefundParams` and `Refund`

## <a id="72-105-0"></a>72.105.0 - 2022-05-05
* [#1454](https://github.com/stripe/stripe-go/pull/1454) API Updates <!-- .hark/changes/2022-05-04_dcr_api-updates.change.md -->
  * Add support for `RegisteredAddress` on `AccountIndividualParams`, `PersonParams`, `Person`, `TokenAccountIndividualParams`, and `TokenPersonParams`
  * Add support for `PaymentMethodData` on `SetupIntentConfirmParams` and `SetupIntentParams`
* [#1455](https://github.com/stripe/stripe-go/pull/1455) API Updates <!-- .hark/changes/2022-05-05_dcr_api-updates2.change.md -->
  * Add support for new resources `FinancialConnections.AccountOwner`, `FinancialConnections.AccountOwnership`, `FinancialConnections.Account`, and `FinancialConnections.Session`
  * Add support for `FinancialConnections` on `CheckoutSessionPaymentMethodOptionsUsBankAccountParams`, `CheckoutSessionPaymentMethodOptionsUsBankAccount`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccountParams`, `InvoicePaymentSettingsPaymentMethodOptionsUsBankAccount`, `PaymentIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsUsBankAccountParams`, `PaymentIntentPaymentMethodOptionsUsBankAccount`, `SetupIntentConfirmPaymentMethodOptionsUsBankAccountParams`, `SetupIntentPaymentMethodOptionsUsBankAccountParams`, `SetupIntentPaymentMethodOptionsUsBankAccount`, `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccountParams`, and `SubscriptionPaymentSettingsPaymentMethodOptionsUsBankAccount`
  * Add support for `FinancialConnectionsAccount` on `PaymentIntentConfirmPaymentMethodDataUsBankAccountParams`, `PaymentIntentPaymentMethodDataUsBankAccountParams`, `PaymentMethodUsBankAccountParams`, `PaymentMethodUsBankAccount`, `SetupIntentConfirmPaymentMethodDataUsBankAccountParams`, and `SetupIntentPaymentMethodDataUsBankAccountParams`

## <a id="72-104-0"></a>72.104.0 - 2022-05-03
* [#1453](https://github.com/stripe/stripe-go/pull/1453) API Updates <!-- .hark/changes/2022-05-03_dcr_api-updates.change.md -->
  * Add support for new resource `CashBalance`
  * Change type of `BillingPortalConfigurationApplication` from `$Application` to `deletable($Application)`
  * Add support for `Alipay` on `CheckoutSessionPaymentMethodOptionsParams` and `CheckoutSessionPaymentMethodOptions`
  * Add support for new value `eu_oss_vat` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, and `TaxIdType`
  * Add support for `CashBalance` on `Customer`
  * Add support for `Application` on `Invoice`, `Quote`, `SubscriptionSchedule`, and `Subscription`

## <a id="72-103-0"></a>72.103.0 - 2022-04-21
* [#1452](https://github.com/stripe/stripe-go/pull/1452) API Updates <!-- .hark/changes/2022-04-21_richardm_api-updates.change.md -->
  * Add support for `Expire` test helper method on resource `Refund`

## <a id="72-102-0"></a>72.102.0 - 2022-04-19
* [#1448](https://github.com/stripe/stripe-go/pull/1448) API Updates <!-- .hark/changes/2022-04-13_richardm_api-updates.change.md -->
  * Add support for `IncrementAuthorization` method on resource `PaymentIntent`
  * Add support for `IncrementalAuthorizationSupported` on `ChargePaymentMethodDetailsCardPresent`
  * Add support for `RequestIncrementalAuthorizationSupport` on `PaymentIntentConfirmPaymentMethodOptionsCardPresentParams`, `PaymentIntentPaymentMethodOptionsCardPresentParams`, and `PaymentIntentPaymentMethodOptionsCardPresent`
* [#1451](https://github.com/stripe/stripe-go/pull/1451) API Updates <!-- .hark/changes/2022-04-19_richardm_api-updates.change.md -->
  * Add support for new resources `FundingInstructions` and `Terminal.Configuration`
  * Add support for `CreateFundingInstructions` method on resource `Customer`
  * Add support for `CustomerBalance` on `ChargePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, and `PaymentMethod`
  * Add support for `CashBalance` on `CustomerParams`
  * Add support for `AmountDetails` on `PaymentIntent`
  * Add support for `DisplayBankTransferInstructions` on `PaymentIntentNextAction`
  * Add support for new value `customer_balance` on enum `PaymentMethodType`
  * Add support for `ConfigurationOverrides` on `TerminalLocationParams` and `TerminalLocation`

## <a id="72-101-0"></a>72.101.0 - 2022-04-08
* [#1446](https://github.com/stripe/stripe-go/pull/1446) API Updates <!-- .hark/changes/2022-04-08_kamil_api-updates.change.md -->
  * Add support for `ApplyCustomerBalance` method on resource `PaymentIntent`

## <a id="72-100-0"></a>72.100.0 - 2022-04-04
* [#1443](https://github.com/stripe/stripe-go/pull/1443) Add support for passing expansions in SearchParams. <!-- .hark/changes/2022-04-04_dcr_add-support-passing-search-expansions.change.md -->

## <a id="72-99-0"></a>72.99.0 - 2022-04-01
* [#1442](https://github.com/stripe/stripe-go/pull/1442) API Updates <!-- .hark/changes/2022-04-01_kamil_api-updates.change.md -->
  * Add support for `BankTransferPayments` on `AccountCapabilitiesParams` and `AccountCapabilities`
  * Add support for `CaptureBefore` on `ChargePaymentMethodDetailsCardPresent`
  * Add support for `Address` and `Name` on `CheckoutSessionCustomerDetails`
  * Add support for `CustomerBalance` on `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptions`, `SubscriptionPaymentSettingsPaymentMethodOptionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptions`
  * Add support for new value `customer_balance` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for `RequestExtendedAuthorization` on `PaymentIntentConfirmPaymentMethodOptionsCardPresentParams`, `PaymentIntentPaymentMethodOptionsCardPresentParams`, and `PaymentIntentPaymentMethodOptionsCardPresent`

## <a id="72-98-0"></a>72.98.0 - 2022-03-30
* [#1440](https://github.com/stripe/stripe-go/pull/1440) API Updates <!-- .hark/changes/2022-03-29_pakrym_api-updates.change.md -->
  * Add support for `CancelAction`, `ProcessPaymentIntent`, `ProcessSetupIntent`, and `SetReaderDisplay` methods on resource `Terminal.Reader`
  * Add support for `Action` on `TerminalReader`

## <a id="72-97-0"></a>72.97.0 - 2022-03-29
* [#1439](https://github.com/stripe/stripe-go/pull/1439) API Updates <!-- .hark/changes/2022-03-28_pakrym_api-updates.change.md -->
  * Add support for Search API
    * Add support for `Search` method on resources `Charge`, `Customer`, `Invoice`, `PaymentIntent`, `Price`, `Product`, and `Subscription`

## <a id="72-96-0"></a>72.96.0 - 2022-03-25
* [#1437](https://github.com/stripe/stripe-go/pull/1437) API Updates <!-- .hark/changes/2022-03-25_yejia_api-updates.change.md -->
  * Add support for PayNow and US Bank Accounts Debits payments
      * **Charge** ([API ref](https://stripe.com/docs/api/charges/object#charge_object-payment_method_details))
          * Add support for `PayNow` and `USBankAccount` on `ChargePaymentMethodDetails`
      * **Mandate** ([API ref](https://stripe.com/docs/api/mandates/object#mandate_object-payment_method_details))
          * Add support for `USBankAccount` on `MandatePaymentMethodDetails`
      * **Payment Intent** ([API ref](https://stripe.com/docs/api/payment_intents/object#payment_intent_object-payment_method_options))
          * Add support for `PayNow` and `USBankAccount` on `PaymentIntentPaymentMethodOptions`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentConfirmPaymentMethodDataParams`, and `PaymentIntentConfirmPaymentMethodOptionsParams`
          * Add support for `PayNowDisplayQRCode` on `PaymentIntentNextAction`
      * **Setup Intent** ([API ref](https://stripe.com/docs/api/setup_intents/object#setup_intent_object-payment_method_options))
          * Add support for `USBankAccount` on `SetupIntentPaymentMethodOptionsParams`, `SetupIntentPaymentMethodOptions`, and `SetupIntentConfirmPaymentMethodOptionsParams`
      * **Setup Attempt** ([API ref](https://stripe.com/docs/api/setup_attempts/object#setup_attempt_object-payment_method_details))
          * Add support for `USBankAccount` on `SetupAttemptPaymentMethodDetails`
      * **Payment Method** ([API ref](https://stripe.com/docs/api/payment_methods/object#payment_method_object-paynow))
          * Add support for `PayNow` and `USBankAccount` on `PaymentMethod` and `PaymentMethodParams`
          * Add support for new values `paynow` and `us_bank_account` on enum `PaymentMethodType`
      * **Checkout Session** ([API ref](https://stripe.com/docs/api/checkout/sessions/create#create_checkout_session-payment_method_types))
          * Add support for `USBankAccount` on `CheckoutSessionPaymentMethodOptionsParams` and `CheckoutSessionPaymentMethodOptions`
      * **Invoice** ([API ref](https://stripe.com/docs/api/invoices/object#invoice_object-payment_settings-payment_method_types))
          * Add support for `USBankAccount` on `InvoicePaymentSettingsPaymentMethodOptions` and `InvoicePaymentSettingsPaymentMethodOptionsParams`
          * Add support for new values `paynow` and `us_bank_account` on enum `InvoicePaymentSettingsPaymentMethodTypes`
      * **Subscription** ([API ref](https://stripe.com/docs/api/subscriptions/object#subscription_object-payment_settings-payment_method_types))
          * Add support for `USBankAccount` on `SubscriptionPaymentSettingsPaymentMethodOptions` and `SubscriptionPaymentSettingsPaymentMethodOptionsParams`
          * Add support for new values `paynow` and `us_bank_account` on enum `SubscriptionPaymentSettingsPaymentMethodTypes`
      * **Account capabilities** ([API ref](https://stripe.com/docs/api/accounts/object#account_object-capabilities))
        * Add support for `PayNowPayments` and `USBankAccountAchPayments` on `AccountCapabilities` and `AccountCapabilitiesParams`
  * Add support for `FailureBalanceTransaction` on `Charge`
  * Add support for `TestClock` on `SubscriptionListParams`
  * Add support for `CaptureMethod` on `PaymentIntentConfirmPaymentMethodOptionsAfterpayClearpayParams`, `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentConfirmPaymentMethodOptionsKlarnaParams`, `PaymentIntentPaymentMethodOptionsAfterpayClearpayParams`, `PaymentIntentPaymentMethodOptionsAfterpayClearpay`, `PaymentIntentPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCard`, `PaymentIntentPaymentMethodOptionsKlarnaParams`, `PaymentIntentPaymentMethodOptionsKlarna`, and `PaymentIntentTypeSpecificPaymentMethodOptionsClient`
  * Add additional support for verify microdeposits on Payment Intent and Setup Intent ([API ref](https://stripe.com/docs/api/payment_intents/verify_microdeposits))
      * Add support for `DescriptorCode` on `PaymentIntentVerifyMicrodepositsParams` and `SetupIntentVerifyMicrodepositsParams`
      * Add support for `MicrodepositType` on `PaymentIntentNextActionVerifyWithMicrodeposits` and `SetupIntentNextActionVerifyWithMicrodeposits`
  * Add case for `ConnectCollectionTransfer` on `BalanceTransactionSource` `UnmarshalJSON` (fixes #1392)
  * Add missing `PayoutFailureCode`s (fixes #1438)

## <a id="72-95-0"></a>72.95.0 - 2022-03-23
* [#1436](https://github.com/stripe/stripe-go/pull/1436) API Updates <!-- .hark/changes/2022-03-23_dcr_api-updates.change.md -->
  * Add support for `Cancel` method on resource `Refund`
  * Add support for new values `bg_uic`, `hu_tin`, and `si_tin` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, and `TaxIdType`
  * Add support for `TestClock` on `QuoteListParams`

## <a id="72-94-0"></a>72.94.0 - 2022-03-18
* [#1324](https://github.com/stripe/stripe-go/pull/1324) Add support for SearchResult objects <!-- .hark/changes/2022-03-16_pakrym_add-support-searchresult.change.md -->
* [#1432](https://github.com/stripe/stripe-go/pull/1432) Add StringSlice example to readme <!-- .hark/changes/2022-03-17_richardm_add-stringslice-example.change.md -->
* [#1433](https://github.com/stripe/stripe-go/pull/1433) API Updates <!-- .hark/changes/2022-03-18_dcr_api-updates.change.md -->
  * Add support for `Status` on `Card`

## <a id="72-93-0"></a>72.93.0 - 2022-03-11
* [#1431](https://github.com/stripe/stripe-go/pull/1431) API Updates <!-- .hark/changes/2022-03-11_kamil_api-updates.change.md -->
  * Add support for `Mandate` on `ChargePaymentMethodDetailsCard`
  * Add support for `MandateOptions` on `SetupIntentPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardParams`, `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCard`, SetupIntentConfirmPaymentMethodOptionsCardParams`, and `SetupIntentPaymentMethodOptionsCard`
  * Add support for `CardAwaitNotification` on `PaymentIntentNextAction`
  * Add support for `CustomerNotification` on `PaymentIntentProcessingCard`

## <a id="72-92-0"></a>72.92.0 - 2022-03-09
* [#1429](https://github.com/stripe/stripe-go/pull/1429) Fix unmarshalling error on schedule create from subscription (ApplicationFeePercent) <!-- .hark/changes/2022-03-09_dcr_fix-unmarshallin-error.change.md -->
* [#1430](https://github.com/stripe/stripe-go/pull/1430) API Updates <!-- .hark/changes/2022-03-09_dcr_api-updates.change.md -->
  * Add support for `TestClock` on `CustomerListParams`

## <a id="72-91-0"></a>72.91.0 - 2022-03-02
* [#1425](https://github.com/stripe/stripe-go/pull/1425) API Updates <!-- .hark/changes/2022-03-02_dcr_api-updates.change.md -->
  * Add support for new resources `InvoiceLineProrationDetails` and `InvoiceLineProrationDetailsCreditedItems`
  * Add support for `ProrationDetails` on `InvoiceLine`

## <a id="72-90-0"></a>72.90.0 - 2022-03-01
* [#1423](https://github.com/stripe/stripe-go/pull/1423) [#1424](https://github.com/stripe/stripe-go/pull/1424) API Updates <!-- .hark/changes/2022-03-01_richardm_1424-api-updates.change.md -->
  * Add support for new resource `TestHelpers.TestClock`
  * Add support for `TestClock` on `CustomerParams`, `Customer`, `Invoice`, `InvoiceItem`, `QuoteParams`, `Quote`, `Subscription`, and `SubscriptionSchedule`
  * Add support for `PendingInvoiceItemsBehavior` on `InvoiceParams`
  * Change type of `ProductUrlParams` from `string` to `emptyStringable(string)`
  * Add support for `NextAction` on `Refund`

## <a id="72-89-0"></a>72.89.0 - 2022-02-25
* [#1420](https://github.com/stripe/stripe-go/pull/1420) Generate enums in samples <!-- .hark/changes/2022-02-24_pakrym_generate-enums-samples.change.md -->
* [#1422](https://github.com/stripe/stripe-go/pull/1422) API Updates <!-- .hark/changes/2022-02-26_richardm_api-updates.change.md -->
  * Add support for `KonbiniPayments` on `AccountCapabilitiesParams`, and `AccountCapabilities`
  `BillingPortalConfigurationBusinessProfileTermsOfServiceUrl` from `string` to `nullable(string)`
  * Add support for `Konbini` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `CheckoutSessionPaymentMethodOptions`, `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptions`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, `PaymentMethod`,  `SubscriptionPaymentSettingsPaymentMethodOptionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptions`
  * Add support for new value `konbini` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`
  * Add support for `KonbiniDisplayDetails` on `PaymentIntentNextAction`
  * Add support for new value `konbini` on enum `PaymentMethodType`

## <a id="72-88-0"></a>72.88.0 - 2022-02-23
* [#1421](https://github.com/stripe/stripe-go/pull/1421) API Updates <!-- .hark/changes/2022-02-23_yejia_api-updates.change.md -->
  * Add support for `SetupFutureUsage` on `PaymentIntentPaymentMethodOptions.*`
  * Add support for new values `bbpos_wisepad3` and `stripe_m2` on enum `TerminalReaderDeviceType`

## <a id="72-87-0"></a>72.87.0 - 2022-02-15
* [#1414](https://github.com/stripe/stripe-go/pull/1414) Add comments for deprecated error types <!-- .hark/changes/2022-02-04_richardm_add-comments-deprecated.change.md -->
* [#1419](https://github.com/stripe/stripe-go/pull/1419) Add tests for verify_microdeposits <!-- .hark/changes/2022-02-15_yejia_add-tests-verifymicrod.change.md -->
* [#1415](https://github.com/stripe/stripe-go/pull/1415) API Updates <!-- .hark/changes/2022-02-09_richardm_api-updates.change.md -->
  * Add support for `PIN` on `IssuingCardParams`
* [#1416](https://github.com/stripe/stripe-go/pull/1416) API Updates <!-- .hark/changes/2022-02-11_yejia_api-updates.change.md -->
  * Add support for `VerifyMicrodeposits` method on resources `PaymentIntent` and `SetupIntent`
  * Add support for new value `grabpay` on enums `InvoicePaymentSettingsPaymentMethodTypes` and `SubscriptionPaymentSettingsPaymentMethodTypes`

## <a id="72-86-0"></a>72.86.0 - 2022-01-25
* [#1384](https://github.com/stripe/stripe-go/pull/1384) godoc is no more <!-- .hark/changes/2022-01-20_richardm_godoc-more.change.md -->
* [#1411](https://github.com/stripe/stripe-go/pull/1411) API Updates <!-- .hark/changes/2022-01-25_yejia_api-updates.change.md -->
  * Add support for `PhoneNumberCollection` on `PaymentLinkParams` and `PaymentLink`
  * Add support for new value `is_vat` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, and `TaxIdType`

## <a id="72-85-0"></a>72.85.0 - 2022-01-20
* [#1408](https://github.com/stripe/stripe-go/pull/1408) API Updates <!-- .hark/changes/2022-01-20_richardm_api-updates.change.md -->
  * Add support for new resource `PaymentLink`
  * Add support for `PaymentLink` on `CheckoutSession`

## <a id="72-84-0"></a>72.84.0 - 2022-01-19
* [#1405](https://github.com/stripe/stripe-go/pull/1405) Generate struct field docstrings <!-- .hark/changes/2022-01-14_yejia_generate-struct-field.change.md -->
* [#1407](https://github.com/stripe/stripe-go/pull/1407) API Updates <!-- .hark/changes/2022-01-19_dcr_api-updates.change.md -->
  * Change type of `ChargeStatus` from `string` to `enum('failed'|'pending'|'succeeded')`
  * Add support for `BACSDebit` and `EPS` on `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, and `PaymentIntentPaymentMethodOptions`
  * Add support for `ImageURLPNG` and `ImageURLSVG` on `PaymentIntentNextActionWechatPayDisplayQRCode`

## <a id="72-83-0"></a>72.83.0 - 2022-01-13
* [#1404](https://github.com/stripe/stripe-go/pull/1404) API Updates <!-- .hark/changes/2022-01-13_dcr_api-updates.change.md -->
  * Add support for `PaidOutOfBand` on `Invoice`

## <a id="72-82-0"></a>72.82.0 - 2022-01-12
* [#1398](https://github.com/stripe/stripe-go/pull/1398) Update docs URLs. <!-- .hark/changes/2021-12-23_dcr_update-docs-urls.change.md -->
* [#1396](https://github.com/stripe/stripe-go/pull/1396) Make bankaccount and card codegen-able <!-- .hark/changes/2021-12-27_yejia_make-bankaccount-card.change.md -->
  * Add support for `address_city`, `address_country`, `address_line1`, `address_line2`, `address_state`, `address_zip`, `exp_month`, `exp_year`, and `name` on `BankAccountParams`
  * Add support for `account_holder_name`, `account_holder_type`, and `owner` on `CardParams`
  * Add support for `account` on `Card`
* [#1400](https://github.com/stripe/stripe-go/pull/1400) Make paymentsource.go and client codegen-able <!-- .hark/changes/2021-12-27_yejia_make-paymentsourc-go.change.md -->
  * Add support for `account_holder_name`, `account_holder_type`, `address_city`, `address_country`, `address_line1`, `address_line2`, `address_state`, `address_zip`, `exp_month`, `exp_year`, `name`, `owner` on `CustomerSourceParams`
  * Add support for `PaymentSourceOwnerParams`
  * Add support for `Object` on `SourceListParams`
* [#1401](https://github.com/stripe/stripe-go/pull/1401) Make source.go and client codegen-able <!-- .hark/changes/2022-01-03_yejia_make-source-go.change.md -->
  * Add support for `object` on `Source` (value is the string "source")
  * Add support for `client_secret` on `SourceObjectParams`
  * Add support for `parent` on `SourceSourceOrderItems`
* [#1403](https://github.com/stripe/stripe-go/pull/1403) API Updates <!-- .hark/changes/2022-01-12_dcr_api-updates.change.md -->
  * Add support for `CustomerCreation` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `FPX` and `Grabpay` on `PaymentIntentPaymentMethodOptionsParams` and `PaymentIntentPaymentMethodOptions`
* [#1399](https://github.com/stripe/stripe-go/pull/1399) API Updates <!-- .hark/changes/2022-01-12_richardm_api-updates.change.md -->
  * Add support for `MandateOptions` on `SubscriptionPaymentSettingsPaymentMethodOptionsCardParams`, `SubscriptionPaymentSettingsPaymentMethodOptionsCardParams`, and `SubscriptionPaymentSettingsPaymentMethodOptionsCard`

## <a id="72-81-0"></a>72.81.0 - 2021-12-22
* [#1393](https://github.com/stripe/stripe-go/pull/1393) API Updates <!-- .hark/changes/2021-12-21_dcr_api-updates.change.md -->
  * Add support for `Processing` on `PaymentIntent`
* [#1397](https://github.com/stripe/stripe-go/pull/1397) API Updates <!-- .hark/changes/2021-12-22_dcr_api-updates.change.md -->
  * Add support for `AUBECSDebit` on `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, and `PaymentIntentPaymentMethodOptions`
  * Change type of `PaymentIntentProcessingType` from `string` to `literal('card')`. This is not considered a breaking change as the field was added in the same release.
* [#1395](https://github.com/stripe/stripe-go/pull/1395) API Updates <!-- .hark/changes/2021-12-22_dcr_api-updates2.change.md -->
  * Add support for `Boleto` on `SetupAttemptPaymentMethodDetails`

## <a id="72-80-0"></a>72.80.0 - 2021-12-15
* [#1391](https://github.com/stripe/stripe-go/pull/1391) API Updates <!-- .hark/changes/2021-12-15_yejia_api-updates.change.md -->
  * Add support for new resource `PaymentIntentTypeSpecificPaymentMethodOptionsClient`
  * Add support for `SetupFutureUsage` on `PaymentIntentPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardParams`, `PaymentIntentConfirmPaymentMethodOptionsCardParams`, and `PaymentIntentPaymentMethodOptionsCard`

## <a id="72-79-0"></a>72.79.0 - 2021-12-09
* [#1382](https://github.com/stripe/stripe-go/pull/1382) Add unwrap capability to Error <!-- .hark/changes/2021-12-09_richardm_add-unwrap-capability.change.md -->
* [#1388](https://github.com/stripe/stripe-go/pull/1388) Codegen: `sourcetransaction.go` and `sourcetransaction/client.go` <!-- .hark/changes/2021-12-09_richardm_codegen-sourcetransa-go.change.md -->
  * Add support for `Object` and `Status` on `SourceTransaction`.
* [#1390](https://github.com/stripe/stripe-go/pull/1390) API Updates <!-- .hark/changes/2021-12-09_yejia_api-updates.change.md -->
  * Add support for `Metadata` on `BillingPortalConfiguration`

## <a id="72-78-0"></a>72.78.0 - 2021-12-09
* [#1383](https://github.com/stripe/stripe-go/pull/1383) [#1379](https://github.com/stripe/stripe-go/pull/1379) [#1385](https://github.com/stripe/stripe-go/pull/1385) [#1386](https://github.com/stripe/stripe-go/pull/1386) Codegen-related updates <!-- .hark/changes/2021-11-30_yejia_1379-1385-1386.change.md -->
  * Add support for `CancellationReason` and `ReceivedAt` on `IssuingDisputeEvidenceServiceNotAsDescribed` and `IssuingDisputeEvidenceServiceNotAsDescribedParams`
  * Add support for `Created` on `IssuingDisputeListParams`
  * Add support for `Object` on `Plan`
  * Add support for `free_zone_establishment`, `free_zone_llc`, `llc`, and `sole_establishment` options for `AccountCompanyStructure`
  * Add support for `AfterpayClearpayPayments` on `AccountCapabilitiesParams`
  * Add support for `Created` and `CreatedRange` on `AccountListParams`
  * Add support for `AfterpayClearpayPayments` and `BoletoPayments` on `AccountCapabilities`
  * Add support for `Capability` and `Capabilities` method on Account client
  * Add support for `none` and `renew` options for `SubscriptionScheduleEndBehavior`
  * Add support for `"now"` string for `EndDate`, `StartDate`, and `TrialEnd` on `SubscriptionSchedulePhaseParams`
  * Add support for `ProrationBehavior` on `SubscriptionSchedulePhase`
  * Add support for `APIVersion` and `Object` on `Event`
  * Add support for `Metadata` on `SubscriptionItemsParams`
  * Add support for `'automatic_pending_invoice_item_invoice'` option for `InvoiceBillingReason`
  * Add support for `'deleted'` option for `InvoiceStatus`
  * Add support for `metadata` on `InvoiceUpcomingCustomerDetailsParams`
  * Add support for `schedule` on `InvoiceParams`
  * Add support for `created` on `Person`
* [#1389](https://github.com/stripe/stripe-go/pull/1389) API Updates <!-- .hark/changes/2021-12-09_dcr_api-updates.change.md -->
  * Add support for new values `ge_vat` and `ua_vat` on enums `CheckoutSessionCustomerDetailsTaxIdsType`, `InvoiceCustomerTaxIdsType`, and `TaxIdType`

## <a id="72-77-0"></a>72.77.0 - 2021-11-19
* [#1381](https://github.com/stripe/stripe-go/pull/1381) Add support for `Wallets` on `IssuingCard` <!-- .hark/changes/2021-11-19_richardm_add-support-wallets.change.md -->
  * Add support for `Wallets` on `IssuingCard`
* [#1380](https://github.com/stripe/stripe-go/pull/1380) API Updates <!-- .hark/changes/2021-11-19_richardm_api-updates.change.md -->
  * Add support for `InteracPresent` on `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, and `PaymentIntentPaymentMethodOptions`
  * Add support for new value `jct` on enum `TaxRateTaxType`

## <a id="72-76-0"></a>72.76.0 - 2021-11-17
* [#1377](https://github.com/stripe/stripe-go/pull/1377) API Updates <!-- .hark/changes/2021-11-17_dcr_api-updates.change.md -->
  * Add support for `AutomaticPaymentMethods` on `PaymentIntentParams` and `PaymentIntent`

## <a id="72-75-0"></a>72.75.0 - 2021-11-16
* [#1375](https://github.com/stripe/stripe-go/pull/1375) API Updates <!-- .hark/changes/2021-11-16_dcr_api-updates.change.md -->
  * Add support for new resource `ShippingRate`
  * Add support for `ShippingOptions` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `ShippingRate` on `CheckoutSession`

## <a id="72-74-0"></a>72.74.0 - 2021-11-11
* [#1373](https://github.com/stripe/stripe-go/pull/1373) [#1370](https://github.com/stripe/stripe-go/pull/1370) [#1369](https://github.com/stripe/stripe-go/pull/1369) Codegen-related updates <!-- .hark/changes/2021-11-11_yejia_1370-1369-codegen.change.md -->
  - Add support for `disabled` on `CapabilityStatus`
* [#1374](https://github.com/stripe/stripe-go/pull/1374) API Updates <!-- .hark/changes/2021-11-11_richardm_api-updates.change.md -->
  * Add support for `Expire` method on resource `Checkout.Session`
  * Add support for `Status` on `CheckoutSession`
* Make more files codegen-able <!-- .hark/changes/2021-11-11_unknown_make-more-files.change.md -->
  - Add support for `acss_debit`, `au_becs_debit`, `bacs_debit`, and `sepa_debit` on `SetupAttemptPaymentMethodDetails`
  - Add support for `setup_intent` on `SetupAttempt`
  - Add support for `duplicate` option for `SetupIntentCancellationReason`
  - Add support for `challenge_only` option for `SetupIntentPaymentMethodOptionsCardRequestThreeDSecure`
  - Add support for `sepa_debit` on `SetupIntentPaymentMethodOptionsParams` and `SetupIntentPaymentMethodOptions`
  - Add support for `client_secret` on `SetupIntentParams`

## <a id="72-73-1"></a>72.73.1 - 2021-11-04
* [#1371](https://github.com/stripe/stripe-go/pull/1371) API Updates <!-- .hark/changes/2021-11-04_dcr_api-updates.change.md -->
  * Remove support for `OwnershipDeclarationShownAndSigned` on `TokenAccountParams`. This API was unused.
  * Add support for `OwnershipDeclarationShownAndSigned` on `TokenAccountCompanyParams`

## <a id="72-73-0"></a>72.73.0 - 2021-11-01
* [#1364](https://github.com/stripe/stripe-go/pull/1364) Update references in test suite to be fully qualified. <!-- .hark/changes/2021-10-22_dcr_update-references-test.change.md -->
* [#1366](https://github.com/stripe/stripe-go/pull/1366) Make File resource and client codegen-able <!-- .hark/changes/2021-11-01_yejia_make-file-resource.change.md -->
  - Add support for `"selfie"` and `"identity_document_downloadable"` as `FilePurpose` options
  - Add support for `title` field on `File`
* [#1365](https://github.com/stripe/stripe-go/pull/1365) Make paymentintent and paymentmethod codegen-able <!-- .hark/changes/2021-10-25_yejia_make-paymentinten-paymentmetho.change.md -->
  * Fix `WechatPay` form name in `PaymentIntentPaymentMethodDataParams`
  * Add support for `"challenge_only"` as `PaymentIntentPaymentMethodOptionsCardRequestThreeDSecure` option
  * Add support for `OffSessionOneOff` and `OffSessionRecurring` on `PaymentIntentConfirmParams`
  * Add support for `BACSDebit`, `Bancontact`, `Giropay`, `InteracPresent`, `Metadata`, and `Sofort` on `PaymentIntentPaymentMethodDataParams`
  * Add support for `CardPresent`, `Ideal`, `P24`, and `SepaDebit` on `PaymentIntentPaymentMethodOptionsParams` and `PaymentIntentPaymentMethodOptions`
  * Add support for `ClientSecret`, `OffSessionOneOff`, and `OffSessionRecurring` on `PaymentIntentParams`
  * Add support for `Object` on `PaymentIntent`
  * Add support for `AmexExpressCheckout`, `ApplePay`, `GooglePay`, `Masterpass`, `SamsungPay`, and `VisaCheckout` on `PaymentMethodCardWallet`
* [#1368](https://github.com/stripe/stripe-go/pull/1368) API Updates <!-- .hark/changes/2021-11-01_dcr_api-updates.change.md -->
  * Add support for `OwnershipDeclaration` on `AccountCompanyParams`, `AccountCompanyParams`, `AccountCompany`, and `TokenAccountCompanyParams`
  * Add support for `ProofOfRegistration` on `AccountDocumentsParams` and `AccountDocumentsParams`
  * Add support for `OwnershipDeclarationShownAndSigned` on `TokenAccountParams`

## <a id="72-72-0"></a>72.72.0 - 2021-10-20
* [#1361](https://github.com/stripe/stripe-go/pull/1361) Bugfix: point client.API#Oauth to the Connect backend. <!-- .hark/changes/2021-10-20_dcr_bugfix-point-client.change.md -->
* [#1358](https://github.com/stripe/stripe-go/pull/1358) API Updates <!-- .hark/changes/2021-10-20_richardm_api-updates.change.md -->
  * Add support for `BuyerID` on `ChargePaymentMethodDetailsAlipay`

## <a id="72-71-0"></a>72.71.0 - 2021-10-15
* [#1356](https://github.com/stripe/stripe-go/pull/1356) Add generated test suite <!-- .hark/changes/2021-10-14_richardm_add-generated-test.change.md -->
* [#1355](https://github.com/stripe/stripe-go/pull/1355) Make order-related files codegen-able <!-- .hark/changes/2021-10-13_yejia_make-order-related.change.md -->
  * Add support for `SelectedShippingMethod` and `Status` on `OrderStatus`
  * Add support for `Carrier` and `TrackingNumber` on `ShippingParams`
  * Add support for `ExternalCouponCode` and `Object` on `Order`
  * Add support for `Object` on `OrderItem` and `OrderReturn`
  * Add support for `Deleted` and `Object` on `SKU`
* [#1357](https://github.com/stripe/stripe-go/pull/1357) API Updates <!-- .hark/changes/2021-10-15_dcr_api-updates.change.md -->
  * Change type of `UsageRecordTimestampParams` from `integer` to `literal('now') | integer`

## <a id="72-70-0"></a>72.70.0 - 2021-10-11
* [#1354](https://github.com/stripe/stripe-go/pull/1354) API Updates <!-- .hark/changes/2021-10-11_richardm_api-updates.change.md -->
  * Add support for `PaymentMethodCategory` and `PreferredLocale` on `ChargePaymentMethodDetailsKlarna`
  * Add support for `Klarna` on `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, and `PaymentMethod`
  * Add support for new value `klarna` on enum `PaymentMethodType`

## <a id="72-69-0"></a>72.69.0 - 2021-10-11
* [#1331](https://github.com/stripe/stripe-go/pull/1331) Add missing decline codes following official documentation. <!-- .hark/changes/2021-10-11_richardm_add-missing-decline.change.md -->
* [#1352](https://github.com/stripe/stripe-go/pull/1352) API Updates <!-- .hark/changes/2021-10-11_dcr_api-updates.change.md -->
  * Add support for `ListPaymentMethods` method on resource `Customer`

## <a id="72-68-0"></a>72.68.0 - 2021-10-07
* [#1350](https://github.com/stripe/stripe-go/pull/1350) [#1349](https://github.com/stripe/stripe-go/pull/1349) [#1347](https://github.com/stripe/stripe-go/pull/1347) [#1346](https://github.com/stripe/stripe-go/pull/1346) Codegen-related changes <!-- .hark/changes/2021-10-07_yejia_1349-1347-1346.change.md -->
  * Add support for `Object` to `Token`
  * Add support for `Object` on `Reversal`
* [#1351](https://github.com/stripe/stripe-go/pull/1351) API Updates <!-- .hark/changes/2021-10-07_richardm_api-updates.change.md -->
  * Add support for `PhoneNumberCollection` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `Phone` on `CheckoutSessionCustomerDetails`
  * Add support for new value `customer_id` on enum `RadarValueListItemType`
  * Add support for new value `bbpos_wisepos_e` on enum `TerminalReaderDeviceType`

## <a id="72-67-0"></a>72.67.0 - 2021-09-29
* [#1345](https://github.com/stripe/stripe-go/pull/1345) API Updates <!-- .hark/changes/2021-09-29_dcr_api-updates.change.md -->
  * Add support for `KlarnaPayments` on `AccountCapabilitiesParams`, `AccountCapabilitiesParams`, and `AccountCapabilities`

## <a id="72-66-0"></a>72.66.0 - 2021-09-28
* [#1344](https://github.com/stripe/stripe-go/pull/1344) API Updates <!-- .hark/changes/2021-09-24_richardm_api-updates.change.md -->
  * Add support for `AmountAuthorized` and `OvercaptureSupported` on `ChargePaymentMethodDetailsCardPresent`

## <a id="72-65-0"></a>72.65.0 - 2021-09-16
* [#1337](https://github.com/stripe/stripe-go/pull/1337) Generated go test suites <!-- .hark/changes/2021-09-03_richardm_generated-go-test.change.md -->
* [#1336](https://github.com/stripe/stripe-go/pull/1336) Adding missing dispute reasons following official documentation (http… <!-- .hark/changes/2021-09-07_richardm_adding-missing-dispute.change.md -->
* [#1339](https://github.com/stripe/stripe-go/pull/1339) API Updates <!-- .hark/changes/2021-09-07_richardm_api-updates.change.md -->
  * Add support for new value `rst` on enum `TaxRateTaxType`
* [#1342](https://github.com/stripe/stripe-go/pull/1342) API Updates <!-- .hark/changes/2021-09-16_dcr_api-updates.change.md -->
  * Add support for `Livemode` on `ReportingReportType`.
  * Add support for `DefaultFor` on `CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptionsParams`, `CheckoutSessionPaymentMethodOptionsACSSDebitMandateOptions`, `MandatePaymentMethodDetailsACSSDebit`, `SetupIntentPaymentMethodOptionsACSSDebitMandateOptionsParams`, and `SetupIntentPaymentMethodOptionsACSSDebitMandateOptions`.
  * Add support for `ACSSDebit` on `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptionsParams`, `InvoicePaymentSettingsPaymentMethodOptions`, `SubscriptionPaymentSettingsPaymentMethodOptionsParams`, `SubscriptionPaymentSettingsPaymentMethodOptionsParams`, and `SubscriptionPaymentSettingsPaymentMethodOptions`.
  * Add support for new value `acss_debit` on enums `InvoicePaymentSettingsPaymentMethodType` and `SubscriptionPaymentSettingsPaymentMethodType`.
  * Add support for `FullNameAliases` on `PersonParams` and `Person`.

## <a id="72-64-1"></a>72.64.1 - 2021-09-03
* [#1335](https://github.com/stripe/stripe-go/pull/1335) Bugfix: prop `form` annotation for `WechatPay` on `PaymentIntentPaymentMethodOptions` <!-- .hark/changes/2021-09-03_richardm_bugfix-prop-form.change.md -->

## <a id="72-64-0"></a>72.64.0 - 2021-09-01
* [#1334](https://github.com/stripe/stripe-go/pull/1334) API Updates <!-- .hark/changes/2021-09-01_richardm_api-updates.change.md -->
  * Add support for `FutureRequirements` on `Account`, `Capability`, and `Person`
  * Add support for `Alternatives` on `AccountRequirements`, `CapabilityRequirements`, and `PersonRequirements`

## <a id="72-63-0"></a>72.63.0 - 2021-09-01
* [#1332](https://github.com/stripe/stripe-go/pull/1332) API Updates <!-- .hark/changes/2021-09-01_richardm_api-updates2.change.md -->
  * Add support for `AfterExpiration`, `ConsentCollection`, and `ExpiresAt` on `CheckoutSessionParams` and `CheckoutSession`
  * Add support for `Consent` and `RecoveredFrom` on `CheckoutSession`

## <a id="72-62-0"></a>72.62.0 - 2021-08-27
* [#1329](https://github.com/stripe/stripe-go/pull/1329) API Updates <!-- .hark/changes/2021-08-27_richardm_api-updates.change.md -->
  * Add support for `CancellationReason` on `BillingPortalConfigurationFeaturesSubscriptionCancelParams`, `BillingPortalConfigurationFeaturesSubscriptionCancelParams`, and `BillingPortalConfigurationFeaturesSubscriptionCancel`

## <a id="72-61-0"></a>72.61.0 - 2021-08-19
* [#1323](https://github.com/stripe/stripe-go/pull/1323) codegen: api.go <!-- .hark/changes/2021-08-19_richardm_codegen-api-go.change.md -->
* [#1328](https://github.com/stripe/stripe-go/pull/1328) API Updates <!-- .hark/changes/2021-08-19_dcr_api-updates.change.md -->
  * Add support for new TaxId type: `au_arn`
  * Add support for `InteracPresent` on `ChargePaymentMethodDetails`
  * Add support for `SepaCreditTransfer` on `ChargePaymentMethodDetails`
  * Codegen related changes:
    * Moved `ShippingDetails` into `address.go`
    * Add support for `Object` and `Order` to `Charge`
    * Renamed `ReviewReasonType` enum to `ReviewReason` but added a type alias to preserve backwards compatibility

## <a id="72-60-0"></a>72.60.0 - 2021-08-11
* [#1317](https://github.com/stripe/stripe-go/pull/1317) codegen: charge, taxrate <!-- .hark/changes/2021-08-03_richardm_codegen-charge-taxrate.change.md -->
  * Add support for `ApplicationFee` on (Charge) `CaptureParams`
  * Add support for `PreferredLanguage` on `ChargePaymentMethodDetailsSofort`
  * Bugfix: correctly deserialize `amount` on `ChargeTransferData`
* [#1325](https://github.com/stripe/stripe-go/pull/1325) API Updates <!-- .hark/changes/2021-08-11_dcr_api-updates.change.md -->
  * Add support for `locale` on ` BillingPortalSessionParams` and ` BillingPortalSession`

## <a id="72-59-0"></a>72.59.0 - 2021-07-28
* [#1322](https://github.com/stripe/stripe-go/pull/1322) API Updates <!-- .hark/changes/2021-07-28_dcr_api-updates.change.md -->
  * Add support for `AccountType` on `BankAccount`, `BankAccountParams`, and `CardParams`.
  * Add support for `CategoryCode` on `IssuingAuthorizationMerchantData`.
  * Add const definition for value `redacted` on enum `ReviewClosedReason`.

## <a id="72-58-0"></a>72.58.0 - 2021-07-22
* [#1315](https://github.com/stripe/stripe-go/pull/1315) Explicit iter property <!-- .hark/changes/2021-07-16_richardm_explicit-iter-property.change.md -->
* [#1320](https://github.com/stripe/stripe-go/pull/1320) Stop using uploads.stripe.com for the files backend. <!-- .hark/changes/2021-07-22_dcr_stop-using-uploads.change.md -->
* [#1318](https://github.com/stripe/stripe-go/pull/1318) API Updates <!-- .hark/changes/2021-07-21_dcr_api-updates.change.md -->
  * Add support for `Wallet` on `IssuingTransaction`
  * Add support for `Ideal` on `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, and `PaymentIntentPaymentMethodOptions`
* [#1319](https://github.com/stripe/stripe-go/pull/1319) API Updates <!-- .hark/changes/2021-07-22_dcr_api-updates.change.md -->
  * Add support for `payment_settings` on `Subscription` and `SubscriptionParams`.

## <a id="72-57-0"></a>72.57.0 - 2021-07-14
* [#1312](https://github.com/stripe/stripe-go/pull/1312) codegen: 14 more files <!-- .hark/changes/2021-07-12_richardm_codegen-14-more.change.md -->
  * Add support for `BillingAddressCollection` to `CheckoutSession`
  * Add support for `NetworkReasonCode` to `DisputeReason`
  * Add support for `Object` to `EphemeralKey`, `ApplicationFee`, and `DisputeReason`
  * Add support for `Description` to `Refund`
  * Add const definition for value `blocked` on enum `IssuingCardholderStatus`
  * Bugfix: add support for `Rate` on `CheckoutSessionTotalDetailsBreakdownTax` -- the existing field `TaxRate` has the wrong json annotation and should be deprecated.
* [#1314](https://github.com/stripe/stripe-go/pull/1314) API Updates <!-- .hark/changes/2021-07-14_dcr_api-updates.change.md -->
  * Add support for `ListComputedUpfrontLineItems` method on resource `Quote`

## <a id="72-56-0"></a>72.56.0 - 2021-07-09
* [#1309](https://github.com/stripe/stripe-go/pull/1309) Fix deserialization of Error on Sigma ScheduledQueryRun (warning: this might be a minor breaking change if you attempted to reference this broken field) <!-- .hark/changes/2021-07-08_richardm_fix-deserializat-error.change.md -->
* [#1310](https://github.com/stripe/stripe-go/pull/1310) [#1283](https://github.com/stripe/stripe-go/pull/1283) API Updates <!-- .hark/changes/2021-07-09_richardm_1283-api-updates.change.md -->
  * Add support for new resource `Quote`
  * Add support for `Quote` on `Invoice`
  * Add support for new value `quote_accept` on enum `InvoiceBillingReason`

## <a id="72-55-0"></a>72.55.0 - 2021-06-30
* [#1306](https://github.com/stripe/stripe-go/pull/1306) API Updates <!-- .hark/changes/2021-06-30_dcr_api-updates.change.md -->
  * Add support for `boleto` on `InvoicePaymentSettingsPaymentMethodType`.

## <a id="72-54-0"></a>72.54.0 - 2021-06-30
* [#1304](https://github.com/stripe/stripe-go/pull/1304) Add support for Wechat Pay <!-- .hark/changes/2021-06-30_richardm_add-support-wechat.change.md -->
  * Add support for `WechatPay` on `ChargePaymentMethodDetails`, `CheckoutSessionPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodParams`, and `PaymentMethod`
  * Add support for new value `wechat_pay` on enums `InvoicePaymentSettingsPaymentMethodType` and `PaymentMethodType`
  * Add support for `WechatPayDisplayQRCode`, `WechatPayRedirectToAndroidApp`, and `WechatPayRedirectToIOSApp` on `PaymentIntentNextAction`

## <a id="72-53-0"></a>72.53.0 - 2021-06-29
* [#1303](https://github.com/stripe/stripe-go/pull/1303) API Updates <!-- .hark/changes/2021-06-29_dcr_api-updates.change.md -->
  * Add support for `Boleto` and `OXXO` on `CheckoutSessionPaymentMethodOptionsParams` and `CheckoutSessionPaymentMethodOptions`
  * Add support for `BoletoPayments` on `AccountCapabilities`

## <a id="72-52-0"></a>72.52.0 - 2021-06-25
* [#1299](https://github.com/stripe/stripe-go/pull/1299) API Updates <!-- .hark/changes/2021-06-18_richardm_api-updates.change.md -->
  * Add support for new TaxId types: `ca_pst_mb`, `ca_pst_bc`, `ca_gst_hst`, and `ca_pst_sk`.
* [#1301](https://github.com/stripe/stripe-go/pull/1301) API Updates <!-- .hark/changes/2021-06-25_richardm_api-updates.change.md -->
  * Add support for `boleto` as a `PaymentMethodType`
  * Add support for `Boleto` on `ChargePaymentMethodDetails`, `PaymentMethod`, `PaymentMethodParams`, `PaymentIntentPaymentMethodOptions`, `PaymentIntentPaymentMethodDataParams`, and `PaymentIntentPaymentMethodOptionsParams`
  * Add support for `BoletoDisplayDetails` on `PaymentIntentNextAction`
  * Add support for `il_vat` on enums `CheckoutSessionCustomerDetailsTaxIDsType` and `TaxIDType`

## <a id="72-51-0"></a>72.51.0 - 2021-06-16
* [#1298](https://github.com/stripe/stripe-go/pull/1298) API Updates <!-- .hark/changes/2021-06-16_richardm_api-updates.change.md -->
  * Add checkout.Session.URL

## <a id="72-50-0"></a>72.50.0 - 2021-06-07
* [#1295](https://github.com/stripe/stripe-go/pull/1295) Add Secret to EphemeralKey as it now should be accessed directly <!-- .hark/changes/2021-06-07_richardm_add-secret-ephemeralkey.change.md -->
* [#1297](https://github.com/stripe/stripe-go/pull/1297) API Updates <!-- .hark/changes/2021-06-07_dcr_api-updates.change.md -->
  * Add support for `TaxIDCollection` to `CheckoutSession` and `CheckoutSessionParams`.

## <a id="72-49-0"></a>72.49.0 - 2021-06-04
* [#1287](https://github.com/stripe/stripe-go/pull/1287) [#1293](https://github.com/stripe/stripe-go/pull/1293) [#1290](https://github.com/stripe/stripe-go/pull/1290) codegen: 4 files <!-- .hark/changes/2021-06-04_richardm_1293-1290-codegen.change.md -->
  * Add missing enum members to `BalanceTransactionType`, `BalanceTransactionSourceType`
  * Add support for `FeeRefund` and `Topup` to `BalanceTransactionSource`
  * Add support for `Object` on `BalanceTransaction` and `Transfer`
  * Removed a redundant form-encoding conversion for `UpTo` in `PriceTierParams.AppendTo` method
* [#1292](https://github.com/stripe/stripe-go/pull/1292) API Updates <!-- .hark/changes/2021-06-04_richardm_api-updates.change.md -->
  * Add support for `Controller` to `Account`

## <a id="72-48-0"></a>72.48.0 - 2021-06-04
* [#1291](https://github.com/stripe/stripe-go/pull/1291) API Updates <!-- .hark/changes/2021-06-04_richardm_api-updates2.change.md -->
  * Add new resource `TaxCode`.
  * Add support for `AutomaticTax` on `CheckoutSession`, `Invoice`, `Subscription`, and `SubscriptionScheduleDefaultSettings`.
  * Add support for `CustomerUpdate` on `CheckoutSessionCustomerUpdateParams`
  * Add support for `Tax` on `Customer` and `CustomerParams`
  * Add support for `CustomerDetails` on `InvoiceParams`
  * Add support for `TaxBehavior` on `Price`, `PriceParams`, `CheckoutSessionLineItemPriceDataParams`,  `PriceParams`, `SubscriptionItemPriceDataParams`, `SubscriptionSchedulePhaseAutomaticTaxParams`,`SubscriptionSchedulePhaseAddInvoiceItemPriceDataParams`, and `InvoiceItemPriceDataParams`
  * Add support for `TaxCode` on `CheckoutSessionLineItemPriceDataProductParams`, `Product`, `ProductParams`, `PlanProductParams` and `PriceProductDataParams`

## <a id="72-47-0"></a>72.47.0 - 2021-05-26
* [#1286](https://github.com/stripe/stripe-go/pull/1286) API Updates <!-- .hark/changes/2021-05-26_dcr_api-updates.change.md -->
  * Added support for `Documents` to `PersonParams`

## <a id="72-46-0"></a>72.46.0 - 2021-05-25
* [#1285](https://github.com/stripe/stripe-go/pull/1285) API Updates <!-- .hark/changes/2021-05-20_richardm_api-updates.change.md -->
  * Add support for Identity VerificationSession and VerificationReport APIs

## <a id="72-45-0"></a>72.45.0 - 2021-05-06
* [#1280](https://github.com/stripe/stripe-go/pull/1280) API Updates <!-- .hark/changes/2021-05-06_richardm_api-updates.change.md -->
  * Added support for `reference` on `Charge.payment_method_details.afterpay_clearpay`
  * Added support for `afterpay_clearpay` on `PaymentIntent.payment_method_options`.
* [#1279](https://github.com/stripe/stripe-go/pull/1279) API Updates <!-- .hark/changes/2021-05-06_richardm_api-updates2.change.md -->
  * Add support for `payment_intent` on `RadarEarlyFraudWarning` and `RadarEarlyFraudWarningListParams`.

## <a id="72-44-0"></a>72.44.0 - 2021-05-05
* [#1278](https://github.com/stripe/stripe-go/pull/1278) API updates <!-- .hark/changes/2021-05-05_richardm_api-updates.change.md -->
  * Add support for `dhl` and `royal_mail` as enum members of `IssuingCardShippingCarrier`.
  * Add support for `single_member_llc` as an enum member of `AccountCompanyStructure`.

## <a id="72-43-0"></a>72.43.0 - 2021-04-19
* [#1277](https://github.com/stripe/stripe-go/pull/1277) , [#1276](https://github.com/stripe/stripe-go/pull/1276) Codegen-related changes <!-- .hark/changes/2021-04-19_richardm_1276-codegen-related.change.md -->
  * Add missing `Object` field to several structs.
  * Set `path` in `usagerecordsummary.List` only once, not once per iteration.

## <a id="72-42-0"></a>72.42.0 - 2021-04-13
* [#1275](https://github.com/stripe/stripe-go/pull/1275) Add support for ACSS debit payment method <!-- .hark/changes/2021-04-12_richardm_add-support-acss.change.md -->
  * Add support for `acss_debit` as value for `PaymentMethodType`.
  * Add support for `ACSSDebit` on `PaymentMethod`, `PaymentMethodParams`, `PaymentIntentPaymentMethodOptions`,  `PaymentIntentPaymentMethodOptionsParams`, `MandatePaymentMethodDetails`, `SetupIntentPaymentMethodOptions`, and `SetupIntentPaymentOptionsParams`.
  * Add support for `ACSSDebitPayments` on `AccountCapabilities`
  * Add support for `PaymentMethodOptions` on `CheckoutSession`
  * Add support for `verify_with_microdeposits` and `use_stripe_sdk` on `PaymentIntentNextAction` and `SetupIntentNextAction`

## <a id="72-41-1"></a>72.41.1 - 2021-04-07
* [#1274](https://github.com/stripe/stripe-go/pull/1274) Fix names of `SubscriptionScheduleStatus` constants (warning: this might be a minor breaking change if you'd been referencing a bad name) <!-- .hark/changes/2021-04-07_brandur_fix-names-subscription.change.md -->

## <a id="72-41-0"></a>72.41.0 - 2021-04-02
* [#1269](https://github.com/stripe/stripe-go/pull/1269) codegen: 13 more files <!-- .hark/changes/2021-04-02_richardm_codegen-13-more.change.md -->
  * Add missing `Object` property to several structs
  * Add support for `ExpiresAtNow` to `FileLinkParams`
  * Add support for `SubscriptionItem` to `InvoiceItem`
  * Add enum definitions for `TerminalReader.DeviceType`
  * Add enum definitions for `Topup.status`
  * Add support for `Amount`, `AmountRange`, and `Status` to `TopupListParams`
  * Added custom `UnmarshalJSON` method for `Topup`
* [#1271](https://github.com/stripe/stripe-go/pull/1271) codegen: add several client.go files <!-- .hark/changes/2021-04-02_richardm_codegen-add-several.change.md -->
* [#1272](https://github.com/stripe/stripe-go/pull/1272) API Updates <!-- .hark/changes/2021-03-31_richardm_api-updates.change.md -->
  * Add support for `TransferData` on `CheckoutSessionSubscriptionDataParams`
* [#1273](https://github.com/stripe/stripe-go/pull/1273) API Updates <!-- .hark/changes/2021-04-02_richardm_api-updates.change.md -->
  * Add support for `SubscriptionPause` on `BillingPortalConfigurationFeatures` and `BillingPortalConfigurationFeaturesParams`

## <a id="72-40-0"></a>72.40.0 - 2021-03-26
* [#1270](https://github.com/stripe/stripe-go/pull/1270) add card_issuing.tos_acceptance to account.go <!-- .hark/changes/2021-03-26_richardm_add-cardissuing-tosacceptanc.change.md -->
  * Add support for `AccountSettingsParams.CardIssuing.TOSAcceptance`
  * Add support for `AccountSettingsCardPayments.CardIssuing.TOSAcceptance`

## <a id="72-39-0"></a>72.39.0 - 2021-03-22
* [#1268](https://github.com/stripe/stripe-go/pull/1268) API Updates <!-- .hark/changes/2021-03-22_richardm_api-updates.change.md -->
  * Add support for `ShippingRates` on `CheckoutSessionParams`
  * Add support for `AmountShipping`on `CheckoutSessionTotalDetails`

## <a id="72-38-0"></a>72.38.0 - 2021-03-16
* [#1250](https://github.com/stripe/stripe-go/pull/1250) Support `SubscriptionTrialEndNow` on the Retrieve Upcoming Invoice API <!-- .hark/changes/2021-03-02_richardm_support-subscription-retrieve.change.md -->
* [#1264](https://github.com/stripe/stripe-go/pull/1264) , [#1261](https://github.com/stripe/stripe-go/pull/1261) Codegen-related changes <!-- .hark/changes/2021-03-16_richardm_1261-codegen-related.change.md -->
  * Introduce missing `Object` and `Deleted` properties to many structs
  * Add two missing members to `CustomerBalanceTransactionType` enum
  * Add `DomainName` to `ApplePayDomainListParams`

## <a id="72-37-0"></a>72.37.0 - 2021-03-01
* [#1257](https://github.com/stripe/stripe-go/pull/1257) Adds ErrorType idempotency_error <!-- .hark/changes/2021-03-02_brandur_adds-errortype-idempotencye.change.md -->

## <a id="72-36-0"></a>72.36.0 - 2021-03-01
* [#1259](https://github.com/stripe/stripe-go/pull/1259) Add configuration API to billingportal_session.go <!-- .hark/changes/2021-03-01_richardm_add-configuratio-api.change.md -->
* [#1253](https://github.com/stripe/stripe-go/pull/1253) Fix `LineItemTax` to deserialize `Rate` properly <!-- .hark/changes/2021-03-01_richardm_fix-lineitemtax-deserialize.change.md -->

## <a id="72-35-0"></a>72.35.0 - 2021-02-24
* [#1254](https://github.com/stripe/stripe-go/pull/1254) Add support for the billing portal configuration API <!-- .hark/changes/2021-02-24_richardm_add-support-billing.change.md -->

## <a id="72-34-0"></a>72.34.0 - 2021-02-18
* [#1249](https://github.com/stripe/stripe-go/pull/1249) Fix edge case panic in ParseID <!-- .hark/changes/2021-02-17_brandur_fix-edge-case.change.md -->
* [#1252](https://github.com/stripe/stripe-go/pull/1252) API Updates <!-- .hark/changes/2021-02-18_richardm_api-updates.change.md -->
  * Add support for `afterpay_clearpay` on `PaymentMethod`, `PaymentMethodParams`, `PaymentIntentPaymentMethodDataParams`, and `ChargePaymentMethodDetails`
  * Add `afterpay_clearpay` as an enum member on `PaymentMethodType`
  * Add support for `adjustable_quantity` on `CheckoutSessionLineItemParams`
  * Add support for `on_behalf_of` on `InvoiceParams` and `Invoice`

## <a id="72-33-0"></a>72.33.0 - 2021-02-09
* [#1247](https://github.com/stripe/stripe-go/pull/1247) Added support for `payment_settings` to `Invoice` <!-- .hark/changes/2021-02-09_richardm_added-support-paymentsetti.change.md -->

## <a id="72-32-0"></a>72.32.0 - 2021-02-03
* [#1243](https://github.com/stripe/stripe-go/pull/1243) Added missing decline code 'invalid_expiry_month' <!-- .hark/changes/2021-01-26_richardm_added-missing-decline.change.md -->
* [#1246](https://github.com/stripe/stripe-go/pull/1246) Add SubscriptionStartDate to InvoiceParams (to use with GetNext) <!-- .hark/changes/2021-02-03_richardm_add-subscription-invoiceparam.change.md -->
* [#1245](https://github.com/stripe/stripe-go/pull/1245) API Updates <!-- .hark/changes/2021-02-03_richardm_api-updates.change.md -->
  * Add `nationality` to `Person` and `PersonParams`
    - (TokenParams includes PersonParams, so this also allows it to be specified on token.Create)
  * Add `gb_vat` as a member of `TaxIDType` and `CheckoutSessionCustomerDetailsTaxIDsType`

## <a id="72-31-0"></a>72.31.0 - 2021-01-25
* [#1228](https://github.com/stripe/stripe-go/pull/1228) Redact client_secret from logs <!-- .hark/changes/2021-01-21_richardm_redact-clientsecret-logs.change.md -->

## <a id="72-30-0"></a>72.30.0 - 2021-01-15
* [#1241](https://github.com/stripe/stripe-go/pull/1241) Multiple API Changes <!-- .hark/changes/2021-01-15_richardm_multiple-api-changes.change.md -->
  * Added support for `dynamic_tax_rates` on `CheckoutSessionParams.line_items`
  * Added support for `customer_details` on `CheckoutSession`
  * Added support for `type` on `IssuingTransactionListParams`
  * Added support for `country` and `state` on `TaxRateParams` and `TaxRate`

## <a id="72-29-0"></a>72.29.0 - 2021-01-11
* [#1236](https://github.com/stripe/stripe-go/pull/1236) Add support for bank on eps/p24 <!-- .hark/changes/2021-01-11_richardm_add-support-bank.change.md -->
* [#1239](https://github.com/stripe/stripe-go/pull/1239) Add support for more verification documents in `Documents` on `Account`. <!-- .hark/changes/2021-01-11_richardm_add-support-more.change.md -->

## <a id="72-28-0"></a>72.28.0 - 2020-12-03
* [#1234](https://github.com/stripe/stripe-go/pull/1234) Add support for `BankAccountOwnershipVerification` in `Documents` on `Account` <!-- .hark/changes/2020-12-04_remi_add-support-bankaccounto.change.md -->

## <a id="72-27-0"></a>72.27.0 - 2020-11-24
* [#1230](https://github.com/stripe/stripe-go/pull/1230) Add support for `AccountTaxIDs` on `Invoice` <!-- .hark/changes/2020-11-24_remi_add-support-accounttaxid.change.md -->

## <a id="72-26-0"></a>72.26.0 - 2020-11-20
* [#1227](https://github.com/stripe/stripe-go/pull/1227) Add support for Account and Person `Token` creation <!-- .hark/changes/2020-11-20_remi_add-support-account.change.md -->

## <a id="72-25-0"></a>72.25.0 - 2020-11-20
* [#1229](https://github.com/stripe/stripe-go/pull/1229) Add support for `GrabpayPayments` as a capability on `Account` <!-- .hark/changes/2020-11-20_remi_add-support-grabpaypayme.change.md -->

## <a id="72-24-0"></a>72.24.0 - 2020-11-18
* [#1225](https://github.com/stripe/stripe-go/pull/1225) Fix bad comments to make the linter happy <!-- .hark/changes/2020-11-16_remi_fix-bad-comments.change.md -->
* [#1224](https://github.com/stripe/stripe-go/pull/1224) Add support for GrabPay as a PaymentMethod <!-- .hark/changes/2020-11-18_ctrudeau_add-support-grabpay.change.md -->

## <a id="72-23-0"></a>72.23.0 - 2020-11-09
* [#1222](https://github.com/stripe/stripe-go/pull/1222) Add `LastFinalizationError` to `Invoice` and `PaymentMethodType` to `Error` <!-- .hark/changes/2020-11-09_remi_add-lastfinaliza-invoice.change.md -->
* [#1223](https://github.com/stripe/stripe-go/pull/1223) Properly deserialize `IssuingDispute` on `BalanceTransaction` <!-- .hark/changes/2020-11-09_remi_properly-deserialize-issuingdispu.change.md -->

## <a id="72-22-0"></a>72.22.0 - 2020-11-04
* [#1221](https://github.com/stripe/stripe-go/pull/1221) Add support for `RegistrationNumber` in `Company` on `Account` <!-- .hark/changes/2020-11-04_remi_add-support-registration.change.md -->

## <a id="72-21-0"></a>72.21.0 - 2020-10-27
* [#1220](https://github.com/stripe/stripe-go/pull/1220) Add `PreferredLocales` on `Charge` for payments made via Interac Present transactions <!-- .hark/changes/2020-10-27_remi_add-preferredloc-charge.change.md -->

## <a id="72-20-0"></a>72.20.0 - 2020-10-26
* [#1218](https://github.com/stripe/stripe-go/pull/1218) Multiple API changes <!-- .hark/changes/2020-10-26_remi_multiple-api-changes.change.md -->
  * Add support for passing `CvcToken` in `PaymentIntentPaymentMethodOptionsCardOptions ` on `PaymentIntent`
  * Add support for creating a CVC Token on `Token`.

## <a id="72-19-0"></a>72.19.0 - 2020-10-23
* [#1217](https://github.com/stripe/stripe-go/pull/1217) Add support for passing `Bank` for P24 on `PaymentIntent` or `PaymentMethod` <!-- .hark/changes/2020-10-23_remi_add-support-passing-p24-bank.change.md -->

## <a id="72-18-0"></a>72.18.0 - 2020-10-22
* [#1214](https://github.com/stripe/stripe-go/pull/1214) Put a `Deprecated` notice on `TotalCount` <!-- .hark/changes/2020-10-21_brandur_put-deprecated-notice.change.md -->
* [#1215](https://github.com/stripe/stripe-go/pull/1215) Add missing constants for existing types on `PaymentMethod` <!-- .hark/changes/2020-10-23_remi_add-missing-constants.change.md -->
* [#1216](https://github.com/stripe/stripe-go/pull/1216) Support passing `TaxRates` when creating invoice items through `Subscription` or `SubscriptionSchedule` <!-- .hark/changes/2020-10-23_remi_support-passing-taxrates.change.md -->

## <a id="72-17-0"></a>72.17.0 - 2020-10-20
* [#1212](https://github.com/stripe/stripe-go/pull/1212) Add `TaxIDTypeJPRN` and `TaxIDTypeRUKPP` on `TaxId` <!-- .hark/changes/2020-10-20_remi_add-taxidtypejpr-taxidtyperuk.change.md -->

## <a id="72-16-0"></a>72.16.0 - 2020-10-14
* [#1210](https://github.com/stripe/stripe-go/pull/1210) Add support for `Discounts` to `CheckoutSessionParams` <!-- .hark/changes/2020-10-14_richardm_add-support-discounts.change.md -->

## <a id="72-15-0"></a>72.15.0 - 2020-10-14
* [#1208](https://github.com/stripe/stripe-go/pull/1208) Add support for the Payout Reverse API <!-- .hark/changes/2020-10-14_remi_add-support-payout.change.md -->

## <a id="72-14-0"></a>72.14.0 - 2020-10-12
* [#1207](https://github.com/stripe/stripe-go/pull/1207) Add support for `Description`, `IIN` and `Issuer` on `Charge` for `CardPresent` and `InteracPresent <!-- .hark/changes/2020-10-13_remi_add-support-description.change.md -->

## <a id="72-13-0"></a>72.13.0 - 2020-10-11
* [#1206](https://github.com/stripe/stripe-go/pull/1206) Add support for `Mandate` in `ChargePaymentMethodDetailsSepaDebit` <!-- .hark/changes/2020-10-12_remi_add-support-mandate.change.md -->

## <a id="72-12-1"></a>72.12.1 - 2020-10-09
* [#1203](https://github.com/stripe/stripe-go/pull/1203) Bugfix: Balance.InstantAvailable should be of type Amount <!-- .hark/changes/2020-10-09_richardm_bugfix-balance-instantavail.change.md -->

## <a id="72-12-0"></a>72.12.0 - 2020-10-08
* [#1199](https://github.com/stripe/stripe-go/pull/1199) Support sepa_debit for bancontact, ideal, sofort <!-- .hark/changes/2020-10-09_richardm_support-sepadebit-bancontact.change.md -->

## <a id="72-11-0"></a>72.11.0 - 2020-10-06
* [#1200](https://github.com/stripe/stripe-go/pull/1200) Handle randomness error when generating idempotency keys <!-- .hark/changes/2020-10-07_brandur_handle-randomness-error.change.md -->

## <a id="72-10-0"></a>72.10.0 - 2020-10-02
* [#1195](https://github.com/stripe/stripe-go/pull/1195) Add support for new payments capabilities on `Account` <!-- .hark/changes/2020-10-02_remi_add-support-new.change.md -->

## <a id="72-9-0"></a>72.9.0 - 2020-09-29
* [#1194](https://github.com/stripe/stripe-go/pull/1194) Add support for the `SetupAttempt` resource and List API <!-- .hark/changes/2020-09-30_remi_add-support-setupattempt.change.md -->

## <a id="72-8-0"></a>72.8.0 - 2020-09-28
* [#1192](https://github.com/stripe/stripe-go/pull/1192) Add support for OXXO Payments capability on `Account` <!-- .hark/changes/2020-09-29_remi_add-support-oxxo-account-capability.change.md -->

## <a id="72-7-0"></a>72.7.0 - 2020-09-24
* [#1183](https://github.com/stripe/stripe-go/pull/1183) Add support for OXXO on `PaymentIntent` and `PaymentMethod` <!-- .hark/changes/2020-09-24_remi_add-support-oxxo-paymentintent-paymentmethod.change.md -->
* [#1190](https://github.com/stripe/stripe-go/pull/1190) Add support for BalanceTransactionTypeContribution` on `BalanceTransaction` <!-- .hark/changes/2020-09-25_remi_add-support-balancetrans.change.md -->

## <a id="72-6-0"></a>72.6.0 - 2020-09-23
* [#1189](https://github.com/stripe/stripe-go/pull/1189) When not retrying a request, log reason at info level <!-- .hark/changes/2020-09-23_brandur_retrying-request-log.change.md -->

## <a id="72-5-0"></a>72.5.0 - 2020-09-23
* [#1188](https://github.com/stripe/stripe-go/pull/1188) Add support for `InstantAvailable` on `Balance` <!-- .hark/changes/2020-09-23_remi_add-support-instantavail.change.md -->
* [#1187](https://github.com/stripe/stripe-go/pull/1187) Don't retry requests on context cancellation + a few other errors <!-- .hark/changes/2020-09-23_remi_don-t-retry.change.md -->

## <a id="72-4-0"></a>72.4.0 - 2020-09-21
* [#1185](https://github.com/stripe/stripe-go/pull/1185) Add support for `AmountCaptured` on `Charge` <!-- .hark/changes/2020-09-21_remi_add-support-amountcaptur.change.md -->
* [#1186](https://github.com/stripe/stripe-go/pull/1186) Add support for `CheckoutSession` on `Discount` <!-- .hark/changes/2020-09-21_remi_add-support-checkoutsess.change.md -->

## <a id="72-3-0"></a>72.3.0 - 2020-09-14
* [#1182](https://github.com/stripe/stripe-go/pull/1182) Add `Metadata` on `WebhookEndpoint` <!-- .hark/changes/2020-09-14_remi_add-metadata-webhookendpo.change.md -->

## <a id="72-2-0"></a>72.2.0 - 2020-09-08
* [#1180](https://github.com/stripe/stripe-go/pull/1180) Add support for Sofort on `PaymentMethod` and `PaymentIntent` <!-- .hark/changes/2020-09-08_remi_add-support-sofort.change.md -->

## <a id="72-1-0"></a>72.1.0 - 2020-09-02
* [#1177](https://github.com/stripe/stripe-go/pull/1177) Add support for `AvailablePayoutMethods` on `BankAccount` <!-- .hark/changes/2020-09-02_remi_add-support-availablepay.change.md -->
* [#1174](https://github.com/stripe/stripe-go/pull/1174) Add support for the Issuing Dispute APIs <!-- .hark/changes/2020-09-02_remi_add-support-issuing.change.md -->
* [#1176](https://github.com/stripe/stripe-go/pull/1176) Add support for `PaymentStatus` on Checkout `Session` <!-- .hark/changes/2020-09-02_remi_add-support-paymentstatu.change.md -->
* [#1178](https://github.com/stripe/stripe-go/pull/1178) Fix the constant names for `BankAccountAvailablePayoutMethod` <!-- .hark/changes/2020-09-02_remi_fix-constant-names.change.md -->

## <a id="72-0-0"></a>72.0.0 - 2020-08-31
This release changes the pinned API version to `2020-08-27`.

* [#1172](https://github.com/stripe/stripe-go/pull/1172) Properly remove ThreeDSecure class entirely <!-- .hark/changes/2020-08-31_remi_properly-remove-threedsecure.change.md -->
* [#1173](https://github.com/stripe/stripe-go/pull/1173) Remove deprecated parameters `SavePaymentMethod` and `Source` on `PaymentIntent` <!-- .hark/changes/2020-08-31_remi_remove-deprecated-parameters.change.md -->
* [#1170](https://github.com/stripe/stripe-go/pull/1170) Multiple API changes <!-- .hark/changes/2020-08-31_remi_multiple-api-changes.change.md -->
  * Move to latest API version `2020-08-27`
  * Remove `Prorate` across Billing APIs in favor of `ProrationBehavior`
  * Remove `TaxPercent` across Billing APIs in favor of `TaxRate`-related parameters and properties
  * Remove `DisplayItems` on Checkout `Session` in favor of `LineItems`
  * Remove `FailureURL` and `SuccessURL` on `AccountLink` in favor of `RefreshURL` and `ReturnURL`
  * Remove `AccountLinkTypeCustomAccountUpdate ` and `AccountLinkTypeCustomAccountVerification ` on `AccountLink` in favor of `AccountLinkTypeAccountOnboarding ` and `AccountLinkTypeAccountUpdate `
  * Remove `Authenticated` and `Succeeded` on `ChargePaymentMethodDetailsCardThreeDSecure`
  * Remove `Plan`, `Quantity`, `TaxPercent` and `TrialEnd` from `Customer` creation or update in favor of the Subscription API
  * Rename `Plans` to `Items` on `SubscriptionSchedule`
* [#1171](https://github.com/stripe/stripe-go/pull/1171) Remove multiple deprecated APIs <!-- .hark/changes/2020-08-31_remi_remove-multiple-deprecated.change.md -->
  * Remove support for the `Recipient` API
  * Remove support for the `RecipientTransfer` API
  * Remove support for the `BitcoinReceiver` API
  * Remove support for the `ThreeDSecure` API which has been replaced by PaymentIntent and PaymentMethod
  * Remove support for the `ExchangeRate` API which has never shipped publicly and is being reworked

## <a id="71-48-0"></a>71.48.0 - 2020-08-24
* [#1153](https://github.com/stripe/stripe-go/pull/1153) Add support for `ServiceAgreement` in `AccountTOSAcceptance` on `Account` <!-- .hark/changes/2020-08-24_remi_add-support-serviceagree.change.md -->

## <a id="71-47-0"></a>71.47.0 - 2020-08-19
* [#1165](https://github.com/stripe/stripe-go/pull/1165) Add support for `ExpiresAt` on `File` <!-- .hark/changes/2020-08-19_remi_add-support-expiresat.change.md -->

## <a id="71-46-0"></a>71.46.0 - 2020-08-17
* [#1163](https://github.com/stripe/stripe-go/pull/1163) Add support for `AmountDetails` on Issuing `Authorization` and `Transaction` <!-- .hark/changes/2020-08-18_remi_add-support-amountdetail.change.md -->

## <a id="71-45-0"></a>71.45.0 - 2020-08-13
* [#1156](https://github.com/stripe/stripe-go/pull/1156) Re-enable HTTP/2 on the default HTTP client for Go 1.15+ <!-- .hark/changes/2020-08-12_brandur_re-enable-http.change.md -->
* [#1160](https://github.com/stripe/stripe-go/pull/1160) Add support for `BankName` on `ChargePaymentMethodDetailsAcssDebit` <!-- .hark/changes/2020-08-13_richardm_add-support-bankname.change.md -->

## <a id="71-44-0"></a>71.44.0 - 2020-08-10
* [#1148](https://github.com/stripe/stripe-go/pull/1148) Make original list object accessible on iterators <!-- .hark/changes/2020-08-10_brandur_make-original-list.change.md -->
  * This change is technically breaking in that an exported type, `stripe.Query`, changes from `type Query func(*Params, *form.Values) ([]interface{}, ListMeta, error)` to `type Query func(*Params, *form.Values) ([]interface{}, ListContainer, error)`. We've opted to ship this as a minor version anyway because although exported, `Query` is meant for internal use in other stripe-go packages and the vast majority of users are unlikely to be referencing it. If you are, please refer to the diff in https://github.com/stripe/stripe-go/pull/1148 for how to update callsites accordingly. If you think there is a major use of `Query` that we've likely overlooked, please open an issue.

## <a id="71-43-0"></a>71.43.0 - 2020-08-07
* [#1154](https://github.com/stripe/stripe-go/pull/1154) Add support for Alipay on `PaymentMethod` and `PaymentIntent` <!-- .hark/changes/2020-08-07_remi_add-support-alipay.change.md -->

## <a id="71-42-0"></a>71.42.0 - 2020-08-05
* [#1150](https://github.com/stripe/stripe-go/pull/1150) Add support for the PromotionCode resource and APIs <!-- .hark/changes/2020-08-05_remi_add-support-promotioncod.change.md -->

## <a id="71-41-0"></a>71.41.0 - 2020-08-04
* [#1152](https://github.com/stripe/stripe-go/pull/1152) Add support for `AccountType` in `ChargePaymentMethodDetailsCardPresentReceipt` <!-- .hark/changes/2020-08-04_remi_add-support-accounttype.change.md -->

## <a id="71-40-0"></a>71.40.0 - 2020-07-29
* [#1136](https://github.com/stripe/stripe-go/pull/1136) Add support for multiple coupons on Billing APIs <!-- .hark/changes/2020-07-29_remi_add-support-multiple.change.md -->
  * Add support for arrays of expandable API resources otherwise returning an array of strings by default
  * Add custom deserialization to `Discount` to support expansion of the object
  * Add support for `Id`, `Invoice` and `InvoiceItem` on `Discount`.
  * Add support for `Discounts` on `Invoice`, `InvoiceItem` and `InvoiceLineItem`
  * Add support for `DiscountAmounts` on `CreditNote`, `CreditNoteLineItem`, `InvoiceLineItem`
  * Add support for `TotalDiscountAmounts` on `Invoice`
  * Add `Object` to `Invoice`, `InvoiceLine`, `Discount` and `Coupon`

## <a id="71-39-0"></a>71.39.0 - 2020-07-27
* [#1142](https://github.com/stripe/stripe-go/pull/1142) Bug fix: Copy the JSON data of ephemeral keys to own buffer <!-- .hark/changes/2020-07-27_brandur_bug-fix-copy.change.md -->

## <a id="71-38-0"></a>71.38.0 - 2020-07-27
* [#1145](https://github.com/stripe/stripe-go/pull/1145) Fix `ApplicationFeePercent` on `SubscriptionSchedule` to support floats <!-- .hark/changes/2020-07-27_remi_fix-applicationf-subscription.change.md -->

## <a id="71-37-0"></a>71.37.0 - 2020-07-25
* [#1144](https://github.com/stripe/stripe-go/pull/1144) Add support for `FPXPayments` as a property on `AccountCapabilities` <!-- .hark/changes/2020-07-25_remi_add-support-fpxpayments.change.md -->

## <a id="71-36-0"></a>71.36.0 - 2020-07-24
* [#1143](https://github.com/stripe/stripe-go/pull/1143) Add support for `FPXPayments` as a `Capability` on `Account` create and update <!-- .hark/changes/2020-07-25_remi_add-support-fpxpayments2.change.md -->

## <a id="71-35-0"></a>71.35.0 - 2020-07-22
* [#1140](https://github.com/stripe/stripe-go/pull/1140) Add support for `CartesBancairesPayments` as a `Capability` <!-- .hark/changes/2020-07-22_remi_add-support-cartesbancai.change.md -->

## <a id="71-34-0"></a>71.34.0 - 2020-07-20
* [#1138](https://github.com/stripe/stripe-go/pull/1138) Add support for `Capabilities` on `Account` create and update <!-- .hark/changes/2020-07-21_remi_add-support-capabilities.change.md -->

## <a id="71-33-0"></a>71.33.0 - 2020-07-19
* [#1137](https://github.com/stripe/stripe-go/pull/1137) Add support for `Title` on Sigma `ScheduledQueryRun` <!-- .hark/changes/2020-07-19_remi_add-support-title.change.md -->

## <a id="71-32-0"></a>71.32.0 - 2020-07-17
* [#1135](https://github.com/stripe/stripe-go/pull/1135) Add support for `PoliticalExposure` on `Person` <!-- .hark/changes/2020-07-18_remi_add-support-politicalexp.change.md -->

## <a id="71-31-0"></a>71.31.0 - 2020-07-16
* [#1133](https://github.com/stripe/stripe-go/pull/1133) Add support for `Deleted` on `LineItem` <!-- .hark/changes/2020-07-17_remi_add-support-deleted.change.md -->
* [#1134](https://github.com/stripe/stripe-go/pull/1134) Add support for new constants for `AccountLinkType` <!-- .hark/changes/2020-07-17_remi_add-support-new.change.md -->

## <a id="71-30-0"></a>71.30.0 - 2020-07-15
* [#1132](https://github.com/stripe/stripe-go/pull/1132) Add support for `AmountTotal`, `AmountSubtotal`, `Currency` and `TotalDetails` on Checkout `Session` <!-- .hark/changes/2020-07-15_remi_add-support-amounttotal.change.md -->

## <a id="71-29-0"></a>71.29.0 - 2020-07-13
* [#1131](https://github.com/stripe/stripe-go/pull/1131) Add `billing_cycle_anchor` to `default_settings` and `phases` for `SubscriptionSchedules` <!-- .hark/changes/2020-07-13_cjavilla_add-billingcycle-defaultsetti.change.md -->

## <a id="71-28-0"></a>71.28.0 - 2020-06-23
* [#1127](https://github.com/stripe/stripe-go/pull/1127) Add `FilePurposeDocumentProviderIdentityDocument` on `File` <!-- .hark/changes/2020-06-23_remi_add-filepurposed-file.change.md -->
* [#1126](https://github.com/stripe/stripe-go/pull/1126) Add support for `Discounts` on `LineItem` <!-- .hark/changes/2020-06-23_remi_add-support-discounts.change.md -->

## <a id="71-27-0"></a>71.27.0 - 2020-06-18
* [#1124](https://github.com/stripe/stripe-go/pull/1124) Add support for `RefreshURL` and `ReturnURL` on `AccountLink` <!-- .hark/changes/2020-06-18_remi_add-support-refreshurl.change.md -->

## <a id="71-26-0"></a>71.26.0 - 2020-06-15
* [#1090](https://github.com/stripe/stripe-go/pull/1090) Add support for `PaymentMethodData` on `PaymentIntent` <!-- .hark/changes/2020-06-15_remi_add-support-paymentmetho.change.md -->

## <a id="71-25-1"></a>71.25.1 - 2020-06-11
* [#1123](https://github.com/stripe/stripe-go/pull/1123) Attach LastResponse after unmarshaling <!-- .hark/changes/2020-06-11_remi_attach-lastresponse-after.change.md -->

## <a id="71-25-0"></a>71.25.0 - 2020-06-11
* [#1121](https://github.com/stripe/stripe-go/pull/1121) Add `Mandate`, `InstitutionNumber` and `TransitNumber` to `ChargePaymentMethodDetailsAcssDebit` <!-- .hark/changes/2020-06-11_remi_add-mandate-institutionn.change.md -->
* [#1122](https://github.com/stripe/stripe-go/pull/1122) Add support for `Transaction` on Issuing `Dispute` <!-- .hark/changes/2020-06-11_remi_add-support-transaction.change.md -->

## <a id="71-24-0"></a>71.24.0 - 2020-06-10
* [#1120](https://github.com/stripe/stripe-go/pull/1120) Add support for Cartes Bancaires payments on `PaymentIntent` and `PaymentMethod` <!-- .hark/changes/2020-06-11_remi_add-support-cartes.change.md -->

## <a id="71-23-0"></a>71.23.0 - 2020-06-09
* [#1119](https://github.com/stripe/stripe-go/pull/1119) Add support for `TaxIDTypeIDNPWP` and `TaxIDTypeMYFRP` on `TaxId` <!-- .hark/changes/2020-06-09_remi_add-support-taxidtypeidn.change.md -->

## <a id="71-22-0"></a>71.22.0 - 2020-06-09
* [#1118](https://github.com/stripe/stripe-go/pull/1118) Add missing information for BACS Debit in `PaymentMethod` <!-- .hark/changes/2020-06-09_remi_add-missing-information.change.md -->

## <a id="71-21-0"></a>71.21.0 - 2020-06-05
* [#1117](https://github.com/stripe/stripe-go/pull/1117) Add `PaymentMethodIdealParams` to `PaymentMethodParams` <!-- .hark/changes/2020-06-05_remi_add-paymentmetho-paymentmetho.change.md -->

## <a id="71-20-0"></a>71.20.0 - 2020-06-04
* [#1116](https://github.com/stripe/stripe-go/pull/1116) Clean up the error deserialization and ensure `DeclineCode` is properly set. <!-- .hark/changes/2020-06-04_remi_clean-up-error.change.md -->

## <a id="71-19-0"></a>71.19.0 - 2020-06-03
* [#1113](https://github.com/stripe/stripe-go/pull/1113) Add support for `TransferGroup` on Checkout `Session` <!-- .hark/changes/2020-06-03_remi_add-support-transfergrou.change.md -->

## <a id="71-18-0"></a>71.18.0 - 2020-06-03
* [#1112](https://github.com/stripe/stripe-go/pull/1112) Add support for BACS Debit as a `Capability` on `Account` <!-- .hark/changes/2020-06-03_remi_add-support-bacs-debit-capability.change.md -->
* [#1111](https://github.com/stripe/stripe-go/pull/1111) Add support for Bancontact, EPS, Giropay and P24 on `PaymentMethod` <!-- .hark/changes/2020-06-03_remi_add-support-bancontact.change.md -->
* [#1110](https://github.com/stripe/stripe-go/pull/1110) Add support for reading SEPA and BACS debit settings on `Account` <!-- .hark/changes/2020-06-03_remi_add-support-reading.change.md -->

## <a id="71-17-0"></a>71.17.0 - 2020-05-29
* [#1109](https://github.com/stripe/stripe-go/pull/1109) Add support for BACS Debit as a `PaymentMethod` <!-- .hark/changes/2020-05-29_remi_add-support-bacs-debit-paymentmethod.change.md -->

## <a id="71-16-0"></a>71.16.0 - 2020-05-29
* [#1108](https://github.com/stripe/stripe-go/pull/1108) Add `Metadata` and `Object` on `Topup` <!-- .hark/changes/2020-05-29_remi_add-metadata-object.change.md -->

## <a id="71-15-0"></a>71.15.0 - 2020-05-28
* [#1105](https://github.com/stripe/stripe-go/pull/1105) Add `AuthenticationFlow` to `ChargePaymentMethodDetailsCardThreeDSecure` <!-- .hark/changes/2020-05-28_remi_add-authenticati-chargepaymen.change.md -->
* [#1106](https://github.com/stripe/stripe-go/pull/1106) Add support for `ProductData` on `LineItems` for Checkout `Session` <!-- .hark/changes/2020-05-28_remi_add-support-productdata.change.md -->

## <a id="71-14-0"></a>71.14.0 - 2020-05-22
* [#1103](https://github.com/stripe/stripe-go/pull/1103) Add support for `Result` and `ResultReason` on `ChargePaymentMethodDetailsCardThreeDSecure` <!-- .hark/changes/2020-05-22_remi_add-support-result.change.md -->
* [#1104](https://github.com/stripe/stripe-go/pull/1104) Add support for `TaxIDTypeAETRN`, `TaxIDTypeCLTIN` and `TaxIDTypeSAVAT` on `TaxId` <!-- .hark/changes/2020-05-22_remi_add-support-taxidtypeaet.change.md -->

## <a id="71-13-0"></a>71.13.0 - 2020-05-20
* [#1101](https://github.com/stripe/stripe-go/pull/1101) Multiple API Changes <!-- .hark/changes/2020-05-21_remi_multiple-api-changes.change.md -->
  * Add `BalanceTransactionTypeAnticipationRepayment` as a `Type` on `BalanceTransaction`
  * Add `PaymentMethodTypeInteracPresent` as a `Type` on `PaymentMethod`
  * Add `ChargePaymentMethodDetailsInteracPresent` on `Charge`
  * Add `TransferData ` on `SubscriptionSchedule`

## <a id="71-12-0"></a>71.12.0 - 2020-05-18
* [#1099](https://github.com/stripe/stripe-go/pull/1099) Multiple API changes <!-- .hark/changes/2020-05-19_remi_multiple-api-changes.change.md -->
  * Add `issuing_dispute` as a `type` on `BalanceTransaction`
  * Add `BalanceTransactions` as a a list of `BalanceTransaction` on Issuing `Dispute`
  * Add `Fingerprint` and `TransactionId` in `ChargePaymentMethodDetailsAlipay` on `Charge`
  * Add `Amount` in `InvoiceTransferData` and `InvoiceTransferDataParams` on `Invoice`
  * Add `AmountPercent` in `SubscriptionTransferData` and `SubscriptionTransferDataParams` on `Subscription`

## <a id="71-11-1"></a>71.11.1 - 2020-05-13
* [#1097](https://github.com/stripe/stripe-go/pull/1097) Fixing `LineItems` to be `LineItemList` on Checkout `Session` <!-- .hark/changes/2020-05-14_remi_fixing-lineitems-lineitemlist.change.md -->

## <a id="71-11-0"></a>71.11.0 - 2020-05-13
* [#1096](https://github.com/stripe/stripe-go/pull/1096) Add support for `PurchaseDetails` on Issuing `Transaction` <!-- .hark/changes/2020-05-13_remi_add-support-purchasedeta.change.md -->

## <a id="71-10-0"></a>71.10.0 - 2020-05-12
* [#1091](https://github.com/stripe/stripe-go/pull/1091) Add support for the `LineItem` resource and APIs <!-- .hark/changes/2020-05-12_remi_add-support-lineitem.change.md -->

## <a id="71-9-0"></a>71.9.0 - 2020-05-07
* [#1093](https://github.com/stripe/stripe-go/pull/1093) Add support for `Metadata` for `PaymentIntentData` and `SubscriptionData` on Checkout `Session` <!-- .hark/changes/2020-05-07_remi_add-support-metadata.change.md -->
* [#1095](https://github.com/stripe/stripe-go/pull/1095) Add `SupportAddress` in `BusinessProfile` on `Account` creation and update <!-- .hark/changes/2020-05-07_remi_add-supportaddre-businessprof.change.md -->
* [#1094](https://github.com/stripe/stripe-go/pull/1094) Fix parameters supported in `Recurring` for `PriceData` across the API <!-- .hark/changes/2020-05-07_remi_fix-parameters-supported.change.md -->

## <a id="71-8-0"></a>71.8.0 - 2020-05-01
* [#1089](https://github.com/stripe/stripe-go/pull/1089) Add support for `Issuing` in `Balance` <!-- .hark/changes/2020-05-01_remi_add-support-issuing.change.md -->

## <a id="71-7-0"></a>71.7.0 - 2020-04-29
* [#1085](https://github.com/stripe/stripe-go/pull/1085) Add `Object` on `BankAccount` <!-- .hark/changes/2020-04-29_remi_add-object-bankaccount.change.md -->
* [#1087](https://github.com/stripe/stripe-go/pull/1087) Add support for Brazilian tax ids on `TaxID` <!-- .hark/changes/2020-04-29_remi_add-support-brazilian.change.md -->
* [#1065](https://github.com/stripe/stripe-go/pull/1065) Adding support for the `Price` resource and APIs <!-- .hark/changes/2020-04-29_remi_adding-support-price.change.md -->

## <a id="71-6-0"></a>71.6.0 - 2020-04-23
* [#1082](https://github.com/stripe/stripe-go/pull/1082) Add support for expandable `CVC` and `Number` on Issuing `Card` <!-- .hark/changes/2020-04-24_remi_add-support-expandable.change.md -->
* [#1083](https://github.com/stripe/stripe-go/pull/1083) Add support for `JCBPayments` and `CardIssuing` as a `Capability` <!-- .hark/changes/2020-04-24_remi_add-support-jcbpayments.change.md -->

## <a id="71-5-0"></a>71.5.0 - 2020-04-22
* [#1080](https://github.com/stripe/stripe-go/pull/1080) Remove spurious newline in logs <!-- .hark/changes/2020-04-23_brandur_remove-spurious-newline.change.md -->

## <a id="71-4-0"></a>71.4.0 - 2020-04-22
* [#1079](https://github.com/stripe/stripe-go/pull/1079) Add support for `Coupon` when for subscriptions on Checkout <!-- .hark/changes/2020-04-22_remi_add-support-coupon.change.md -->

## <a id="71-3-0"></a>71.3.0 - 2020-04-22
* [#1078](https://github.com/stripe/stripe-go/pull/1078) Add missing error codes such as `ErrorCodeCardDeclinedRateLimitExceeded` <!-- .hark/changes/2020-04-22_remi_add-missing-error.change.md -->
* [#1063](https://github.com/stripe/stripe-go/pull/1063) Add support for the `BillingPortal` namespace and the `Session` API and resource <!-- .hark/changes/2020-04-22_remi_add-support-billingporta.change.md -->

## <a id="71-2-0"></a>71.2.0 - 2020-04-21
* [#1076](https://github.com/stripe/stripe-go/pull/1076) Add `Deleted` on `Invoice` <!-- .hark/changes/2020-04-21_remi_add-deleted-invoice.change.md -->

## <a id="71-1-0"></a>71.1.0 - 2020-04-17
* [#1074](https://github.com/stripe/stripe-go/pull/1074) Add `CardholderName` to `ChargePaymentMethodDetailsCardPresent` on `Charge` <!-- .hark/changes/2020-04-18_remi_add-cardholderna-chargepaymen.change.md -->
* [#1075](https://github.com/stripe/stripe-go/pull/1075) Add new enum values for `AccountCompanyStructure` on `Account` <!-- .hark/changes/2020-04-18_remi_add-new-enum.change.md -->

## <a id="71-0-0"></a>71.0.0 - 2020-04-17
Version 71 of stripe-go contains some major changes. Many of them are breaking, but only in minor ways. We've written [a migration guide](https://github.com/stripe/stripe-go/blob/master/v71_migration_guide.md) with more details to help with the upgrade.

* [#1054](https://github.com/stripe/stripe-go/pull/1054) Make API response accessible on returned API structs <!-- .hark/changes/2020-04-03_brandur_make-api-response.change.md -->
* [#1068](https://github.com/stripe/stripe-go/pull/1068) Multiple breaking API changes <!-- .hark/changes/2020-04-16_remi_multiple-breaking-api.change.md -->
  * `PaymentIntent` is now expandable on `Charge`
  * `Percentage` was removed as a filter when listing `TaxRate`
  * Removed `RenewalInterval` on `SubscriptionSchedule`
  * Removed `Country` and `RoutingNumber` from `ChargePaymentMethodDetailsAcssDebit`
* [#1052](https://github.com/stripe/stripe-go/pull/1052) Remove all beta features from Issuing APIs <!-- .hark/changes/2020-04-16_remi_remove-all-beta.change.md -->
* [#1061](https://github.com/stripe/stripe-go/pull/1061) Start using Go Modules <!-- .hark/changes/2020-04-16_remi_start-using-go.change.md -->
* [#1070](https://github.com/stripe/stripe-go/pull/1070) Clean up logging for next major <!-- .hark/changes/2020-04-17_brandur_clean-up-logging.change.md -->
* [#1069](https://github.com/stripe/stripe-go/pull/1069) Default number of network retries to 2 <!-- .hark/changes/2020-04-17_brandur_default-number-network.change.md -->

## <a id="70-15-0"></a>70.15.0 - 2020-04-14
* [#1066](https://github.com/stripe/stripe-go/pull/1066) Add support for `SecondaryColor` on `Account` <!-- .hark/changes/2020-04-14_remi_add-support-secondarycol.change.md -->

## <a id="70-14-0"></a>70.14.0 - 2020-04-13
* [#1062](https://github.com/stripe/stripe-go/pull/1062) Add `Description` on `WebhookEndpoint` <!-- .hark/changes/2020-04-13_remi_add-description-webhookendpo.change.md -->

## <a id="70-13-0"></a>70.13.0 - 2020-04-10
* [#1060](https://github.com/stripe/stripe-go/pull/1060) Add support for `CancellationReason` on Issuing `Card` <!-- .hark/changes/2020-04-10_remi_add-support-cancellation.change.md -->
* [#1058](https://github.com/stripe/stripe-go/pull/1058) Add support for `TaxIDTypeSGGST` on `TaxId` <!-- .hark/changes/2020-04-10_remi_add-support-taxidtypesgg.change.md -->

## <a id="70-12-0"></a>70.12.0 - 2020-04-09
* [#1057](https://github.com/stripe/stripe-go/pull/1057) Add missing properties on `Review` <!-- .hark/changes/2020-04-10_remi_add-missing-properties.change.md -->

## <a id="70-11-0"></a>70.11.0 - 2020-04-03
* [#1056](https://github.com/stripe/stripe-go/pull/1056) Add `CalculatedStatementDescriptor` on `Charge` <!-- .hark/changes/2020-04-03_remi_add-calculatedst-charge.change.md -->

## <a id="70-10-0"></a>70.10.0 - 2020-03-30
* [#1053](https://github.com/stripe/stripe-go/pull/1053) Add `AccountCapabilityCardIssuing` as a `Capability` <!-- .hark/changes/2020-03-30_remi_add-accountcapab-capability.change.md -->

## <a id="70-9-0"></a>70.9.0 - 2020-03-26
* [#1050](https://github.com/stripe/stripe-go/pull/1050) Multiple API changes for Issuing <!-- .hark/changes/2020-03-26_remi_multiple-api-changes-issuing.change.md -->
  * Add support for `SpendingControls` on `Card` and `Cardholder`
  * Add new values for `Reason` on `Authorization`
  * Add new value for `Type` on `Cardholder`
  * Add new value for `Service` on `Card`
  * Mark many classes and other fields as deprecated for the next major

## <a id="70-8-0"></a>70.8.0 - 2020-03-24
* [#1049](https://github.com/stripe/stripe-go/pull/1049) Add support for `PauseCollection` on `Subscription` <!-- .hark/changes/2020-03-24_remi_add-support-pausecollect.change.md -->

## <a id="70-7-0"></a>70.7.0 - 2020-03-23
* [#1048](https://github.com/stripe/stripe-go/pull/1048) Add new capabilities for AU Becs Debit and tax reporting <!-- .hark/changes/2020-03-24_remi_add-new-capabilities.change.md -->

## <a id="70-6-0"></a>70.6.0 - 2020-03-20
* [#1046](https://github.com/stripe/stripe-go/pull/1046) Add new fields to Issuing `Card` and `Authorization` <!-- .hark/changes/2020-03-20_remi_add-new-fields.change.md -->

## <a id="70-5-0"></a>70.5.0 - 2020-03-13
* [#1044](https://github.com/stripe/stripe-go/pull/1044) Multiple changes for Issuing APIs <!-- .hark/changes/2020-03-13_remi_multiple-changes-issuing.change.md -->
  * Rename `Speed` to `Service` on Issuing `Card`
  * Rename `WalletProvider` to `Wallet` and `AddressZipCheck` to `AddressPostalCodeCheck` on Issuing `Authorization`
  * Mark `IsDefault` as deprecated on Issuing `Cardholder`

## <a id="70-4-0"></a>70.4.0 - 2020-03-12
* [#1043](https://github.com/stripe/stripe-go/pull/1043) Add support for `Shipping` and `ShippingAddressCollection` on Checkout `Session` <!-- .hark/changes/2020-03-12_remi_add-support-shipping.change.md -->

## <a id="70-3-0"></a>70.3.0 - 2020-03-12
* [#1042](https://github.com/stripe/stripe-go/pull/1042) Add support for `ThreeDSecure` on Issuing `Authorization` <!-- .hark/changes/2020-03-12_remi_add-support-threedsecure.change.md -->

## <a id="70-2-0"></a>70.2.0 - 2020-03-04
* [#1041](https://github.com/stripe/stripe-go/pull/1041) Add new reason values and `ExpiryCheck` for Issuing `authorization <!-- .hark/changes/2020-03-04_remi_add-new-reason.change.md -->

## <a id="70-1-0"></a>70.1.0 - 2020-03-04
* [#1040](https://github.com/stripe/stripe-go/pull/1040) Add support for `Errors` in `Requirements` on `Account`, `Capability` and `Person` <!-- .hark/changes/2020-03-04_remi_add-support-errors.change.md -->

## <a id="70-0-0"></a>70.0.0 - 2020-03-03
This release changes the pinned API version to `2020-03-02`.

* [#1039](https://github.com/stripe/stripe-go/pull/1039) Multiple API changes: <!-- .hark/changes/2020-03-03_remi_multiple-api-changes.change.md -->
  * Move to latest API version `2020-03-02`
  * Add support for `NextInvoiceSequence` on `Customer`

## <a id="69-4-0"></a>69.4.0 - 2020-02-28
* [#1038](https://github.com/stripe/stripe-go/pull/1038) Add `TaxIDTypeMYSST` for `TaxId` <!-- .hark/changes/2020-02-28_remi_add-taxidtypemys-taxid.change.md -->

## <a id="69-3-0"></a>69.3.0 - 2020-02-24
* [#1037](https://github.com/stripe/stripe-go/pull/1037) Add new enum values for `IssuingDisputeReason` <!-- .hark/changes/2020-02-25_remi_add-new-enum.change.md -->

## <a id="69-2-0"></a>69.2.0 - 2020-02-24
* [#1036](https://github.com/stripe/stripe-go/pull/1036) Add support for listing Checkout `Session` and passing tax rate information <!-- .hark/changes/2020-02-24_remi_add-support-listing.change.md -->

## <a id="69-1-0"></a>69.1.0 - 2020-02-21
* [#1035](https://github.com/stripe/stripe-go/pull/1035) Add support for `ProrationBehavior` on `SubscriptionSchedule` <!-- .hark/changes/2020-02-21_remi_add-support-prorationbeh.change.md -->
* [#1034](https://github.com/stripe/stripe-go/pull/1034) Add support for `Timezone` on `ReportRun` <!-- .hark/changes/2020-02-21_remi_add-support-timezone.change.md -->

## <a id="69-0-0"></a>69.0.0 - 2020-02-20
* [#1033](https://github.com/stripe/stripe-go/pull/1033) Make `Subscription` expandable on `Invoice` <!-- .hark/changes/2020-02-21_remi_make-subscription-expandable.change.md -->

## <a id="68-20-0"></a>68.20.0 - 2020-02-12
* [#1029](https://github.com/stripe/stripe-go/pull/1029) Add support for `Amount` in `CheckoutSessionPaymentIntentDataTransferDataParams` <!-- .hark/changes/2020-02-12_remi_add-support-amount.change.md -->

## <a id="68-19-0"></a>68.19.0 - 2020-02-10
* [#1027](https://github.com/stripe/stripe-go/pull/1027) Add new constants for `TaxIDType` <!-- .hark/changes/2020-02-10_remi_add-new-constants.change.md -->
* [#1028](https://github.com/stripe/stripe-go/pull/1028) Add support for `StatementDescriptorSuffix` on Checkout `Session` <!-- .hark/changes/2020-02-10_remi_add-support-statementdes.change.md -->

## <a id="68-18-0"></a>68.18.0 - 2020-02-05
* [#1026](https://github.com/stripe/stripe-go/pull/1026) Multiple changes on the `Balance` resource: <!-- .hark/changes/2020-02-05_remi_multiple-changes-balance.change.md -->
  * Add support for `ConnectReserved`
  * Add support for `SourceTypes` for a given type of balance.
  * Add support for FPX balance as a constant.

## <a id="68-17-0"></a>68.17.0 - 2020-02-03
* [#1018](https://github.com/stripe/stripe-go/pull/1018) Add support for `ErrorOnRequiresAction` on `PaymentIntent` <!-- .hark/changes/2020-02-03_remi_add-support-erroronrequi.change.md -->
* [#1024](https://github.com/stripe/stripe-go/pull/1024) Add `FilePurposeAdditionalVerification` and `FilePurposeBusinessIcon` on `File` <!-- .hark/changes/2020-02-04_remi_add-filepurposea-filepurposeb.change.md -->

## <a id="68-16-0"></a>68.16.0 - 2020-01-31
* [#1023](https://github.com/stripe/stripe-go/pull/1023) Add support for `TaxIDTypeTHVAT` and `TaxIDTypeTWVAT` on `TaxId` <!-- .hark/changes/2020-01-31_remi_add-support-taxidtypethv.change.md -->

## <a id="68-15-0"></a>68.15.0 - 2020-01-30
* [#1022](https://github.com/stripe/stripe-go/pull/1022) Add support for `Structure` on `Account` <!-- .hark/changes/2020-01-31_remi_add-support-structure.change.md -->

## <a id="68-14-0"></a>68.14.0 - 2020-01-28
* [#1021](https://github.com/stripe/stripe-go/pull/1021) Add support for `TaxIDTypeESCIF` on `TaxId` <!-- .hark/changes/2020-01-28_remi_add-support-taxidtypeesc.change.md -->

## <a id="68-13-0"></a>68.13.0 - 2020-01-24
* [#1019](https://github.com/stripe/stripe-go/pull/1019) Add support for `Shipping.Speed` and `Shipping.TrackingURL` on `IssuingCard` <!-- .hark/changes/2020-01-24_remi_add-support-shipping.change.md -->

## <a id="68-12-0"></a>68.12.0 - 2020-01-23
* [#1015](https://github.com/stripe/stripe-go/pull/1015) Replace duplicate code in GetBackend method <!-- .hark/changes/2020-01-21_brandur_replace-duplicate-code.change.md -->
* [#1017](https://github.com/stripe/stripe-go/pull/1017) Add new values for `TaxIDType` and fix `TaxIDTypeCHVAT` <!-- .hark/changes/2020-01-23_remi_add-new-values.change.md -->

## <a id="68-11-0"></a>68.11.0 - 2020-01-17
* [#1014](https://github.com/stripe/stripe-go/pull/1014) Add `Metadata` support on Checkout `Session` <!-- .hark/changes/2020-01-17_remi_add-metadata-support.change.md -->

## <a id="68-10-0"></a>68.10.0 - 2020-01-15
* [#1012](https://github.com/stripe/stripe-go/pull/1012) Adds `PendingUpdate` to `Subscription` <!-- .hark/changes/2020-01-15_remi_adds-pendingupdat-subscription.change.md -->

## <a id="68-9-0"></a>68.9.0 - 2020-01-14
* [#1013](https://github.com/stripe/stripe-go/pull/1013) Add support for `CreditNoteLineItem` <!-- .hark/changes/2020-01-14_remi_add-support-creditnoteli.change.md -->

## <a id="68-8-0"></a>68.8.0 - 2020-01-08
* [#1011](https://github.com/stripe/stripe-go/pull/1011) Add support for `InvoiceItem` and fix `Livemode` on `InvoiceLine` <!-- .hark/changes/2020-01-08_remi_add-support-invoiceitem.change.md -->

## <a id="68-7-0"></a>68.7.0 - 2020-01-07
* [#1008](https://github.com/stripe/stripe-go/pull/1008) Add `ReportingCategory` to `BalanceTransaction` <!-- .hark/changes/2020-01-07_remi_add-reportingcat-balancetrans.change.md -->

## <a id="68-6-0"></a>68.6.0 - 2020-01-06
* [#1009](https://github.com/stripe/stripe-go/pull/1009) Add constant for `TaxIDTypeSGUEN` on `TaxId` <!-- .hark/changes/2020-01-07_remi_add-constant-taxidtypesgu.change.md -->

## <a id="68-5-0"></a>68.5.0 - 2020-01-03
* [#1007](https://github.com/stripe/stripe-go/pull/1007) Add support for `SpendingLimitsCurrency` on Issuing `Card` and `Cardholder` <!-- .hark/changes/2020-01-04_remi_add-support-spendinglimi.change.md -->

## <a id="68-4-0"></a>68.4.0 - 2019-12-20
* [#1006](https://github.com/stripe/stripe-go/pull/1006) Adds `ExecutivesProvided` to `Account` <!-- .hark/changes/2019-12-20_remi_adds-executivespr-account.change.md -->

## <a id="68-3-0"></a>68.3.0 - 2019-12-19
* [#1005](https://github.com/stripe/stripe-go/pull/1005) Add `Metadata` and `Livemode` to Terminal `Reader` and `Location' <!-- .hark/changes/2019-12-19_remi_add-metadata-livemode.change.md -->

## <a id="68-2-0"></a>68.2.0 - 2019-12-09
* [#1002](https://github.com/stripe/stripe-go/pull/1002) Add support for AU BECS Debit on PaymentMethod <!-- .hark/changes/2019-12-09_remi_add-support-au.change.md -->

## <a id="68-1-0"></a>68.1.0 - 2019-12-04
* [#1001](https://github.com/stripe/stripe-go/pull/1001) Add support for `Network` on `Charge` <!-- .hark/changes/2019-12-04_remi_add-support-network.change.md -->

## <a id="68-0-0"></a>68.0.0 - 2019-12-03
This release changes the pinned API version to `2019-12-03`.

* [#1000](https://github.com/stripe/stripe-go/pull/1000) Multiple breaking changes: <!-- .hark/changes/2019-12-04_remi_multiple-breaking-changes.change.md -->
  * Pin to API version `2019-12-03`
  * Rename `InvoiceBillingStatus` to `InvoiceStatus` for consistency
  * Remove typo-ed field `OutOfBankdAmount` on `CreditNote`
  * Remove deprecated `PaymentIntentPaymentMethodOptionsCardRequestThreeDSecureChallengeOnly` and `SetupIntentPaymentMethodOptionsCardRequestThreeDSecureChallengeOnly` from `PaymentIntent` and `SetupIntent`.
  * Remove `OperatorAccount` on `TerminalLocationListParams`

## <a id="67-10-0"></a>67.10.0 - 2019-12-02
* [#999](https://github.com/stripe/stripe-go/pull/999) Add support for `Status` filter when listing `Invoice`s. <!-- .hark/changes/2019-12-02_remi_add-support-status.change.md -->

## <a id="67-9-0"></a>67.9.0 - 2019-11-26
* [#997](https://github.com/stripe/stripe-go/pull/997) Add new refund reason `RefundReasonExpiredUncapturedCharge` <!-- .hark/changes/2019-11-27_remi_add-new-refund.change.md -->

## <a id="67-8-0"></a>67.8.0 - 2019-11-26
* [#998](https://github.com/stripe/stripe-go/pull/998) Add support for `CreditNote` preview <!-- .hark/changes/2019-11-27_remi_add-support-creditnote.change.md -->

## <a id="67-7-0"></a>67.7.0 - 2019-11-25
* [#995](https://github.com/stripe/stripe-go/pull/995) Fix comment typos <!-- .hark/changes/2019-11-25_brandur_fix-comment-typos.change.md -->
* [#996](https://github.com/stripe/stripe-go/pull/996) Add support for `OutOfBandAmount` on `CreditNote` creation <!-- .hark/changes/2019-11-25_remi_add-support-outofbandamo.change.md -->

## <a id="67-6-0"></a>67.6.0 - 2019-11-22
* [#994](https://github.com/stripe/stripe-go/pull/994) Support for the `now` on `StartDate` on Subscription Schedule creation <!-- .hark/changes/2019-11-22_ob_support-now-startdate.change.md -->

## <a id="67-5-0"></a>67.5.0 - 2019-11-21
* [#993](https://github.com/stripe/stripe-go/pull/993) Add `PaymentIntent` filter when listing `Dispute`s <!-- .hark/changes/2019-11-21_remi_add-paymentinten-filter.change.md -->

## <a id="67-4-1"></a>67.4.1 - 2019-11-19
* [#991](https://github.com/stripe/stripe-go/pull/991) Add missing constant for PaymentMethod of type FPX <!-- .hark/changes/2019-11-19_remi_add-missing-constant.change.md -->

## <a id="67-4-0"></a>67.4.0 - 2019-11-18
* [#989](https://github.com/stripe/stripe-go/pull/989) Add support for `ViolatedAuthorizationControls` on Issuing `Authorization` <!-- .hark/changes/2019-11-18_remi_add-support-violatedauth.change.md -->

## <a id="67-3-0"></a>67.3.0 - 2019-11-07
* [#988](https://github.com/stripe/stripe-go/pull/988) Add `Company` and `Individual` to Issuing `Cardholder` <!-- .hark/changes/2019-11-08_remi_add-company-individual.change.md -->

## <a id="67-2-0"></a>67.2.0 - 2019-11-06
* [#985](https://github.com/stripe/stripe-go/pull/985) Multiple API changes <!-- .hark/changes/2019-11-07_remi_multiple-api-changes.change.md -->
  * Add `Disputed` to `Charge`
  * Add `PaymentIntent` to `Refund` and `Dispute`
  * Add `Charge` to `DisputeListParams`
  * Add `PaymentIntent` to `RefundListParams` and `RefundParams`

## <a id="67-1-0"></a>67.1.0 - 2019-11-06
* [#986](https://github.com/stripe/stripe-go/pull/986) Add support for iDEAL and SEPA debit on `PaymentMethod` <!-- .hark/changes/2019-11-06_ob_add-support-ideal.change.md -->

## <a id="67-0-0"></a>67.0.0 - 2019-11-05
This release changes the pinned API version to `2019-11-05`.

* [#987](https://github.com/stripe/stripe-go/pull/987) Move to the latest API version and add new changes <!-- .hark/changes/2019-11-06_remi_move-latest-api.change.md -->
  * Move to API version `2019-11-05`
  * Add `DefaultSettings` on `SubscritionSchedule`
  * Remove `BillingThresholds`, `CollectionMethod`, `DefaultPaymentMethod` and `DefaultSource` and `invoice_settings` from `SubscriptionSchedule`
  * `OffSession` on `PaymentIntent` is now always a boolean

## <a id="66-3-0"></a>66.3.0 - 2019-11-04
* [#984](https://github.com/stripe/stripe-go/pull/984) Add support for `UseStripeSDK` on `PaymentIntent` create and confirm <!-- .hark/changes/2019-11-04_remi_add-support-usestripesdk.change.md -->

## <a id="66-2-0"></a>66.2.0 - 2019-11-04
* [#980](https://github.com/stripe/stripe-go/pull/980) Improve docs for ephemeral keys <!-- .hark/changes/2019-10-29_remi_improve-docs-ephemeral.change.md -->
* [#983](https://github.com/stripe/stripe-go/pull/983) Add support for cloning saved PaymentMethods <!-- .hark/changes/2019-11-04_remi_add-support-cloning.change.md -->

## <a id="66-1-1"></a>66.1.1 - 2019-10-24
* [#977](https://github.com/stripe/stripe-go/pull/977) Contributor Convenant <!-- .hark/changes/2019-10-24_ob_contributor-convenant.change.md -->
* [#978](https://github.com/stripe/stripe-go/pull/978) Properly pass `Type` in `PaymentIntentPaymentMethodOptionsCardInstallmentsPlanParams` <!-- .hark/changes/2019-10-25_remi_properly-pass-type.change.md -->
  * Note that this is technically a breaking change, however we've chosen to release it as a patch version as this shipped yesterday and is a new feature

## <a id="66-1-0"></a>66.1.0 - 2019-10-23
* [#974](https://github.com/stripe/stripe-go/pull/974) Add support for installments on `PaymentIntent` and `Charge` <!-- .hark/changes/2019-10-24_remi_add-support-installments.change.md -->
* [#975](https://github.com/stripe/stripe-go/pull/975) Add support for `PendingInvoiceItemInterval` on `Subscription` <!-- .hark/changes/2019-10-24_remi_add-support-pendinginvoi.change.md -->
* [#976](https://github.com/stripe/stripe-go/pull/976) Add `TaxIDTypeMXRFC` constant to `TaxIDType` <!-- .hark/changes/2019-10-24_remi_add-taxidtypemxr-constant.change.md -->

## <a id="66-0-0"></a>66.0.0 - 2019-10-18
This release changes the pinned API version to `2019-10-17`.

* [#973](https://github.com/stripe/stripe-go/pull/973) Multiple breaking changes <!-- .hark/changes/2019-10-19_remi_multiple-breaking-changes.change.md -->
  * Pin to the latest API version `2019-10-17`
  * Remove `RenewalBehavior` on `SubscriptionSchedule`
  * Remove `RenewalBehavior` and `RenewalInterval` as parameters on `SubscriptionSchedule`

## <a id="65-2-0"></a>65.2.0 - 2019-10-17
* [#972](https://github.com/stripe/stripe-go/pull/972) Various API changes <!-- .hark/changes/2019-10-18_remi_various-api-changes.change.md -->
  * `Requirements` on Issuing `Cardholder`
  * `PaymentMethodDetails.AuBecsDebit.Mandate` on `Charge`
  * `PaymentBehavior` on `Subscription` creation can now take the value `pending_if_incomplete`
  * `PaymentBehavior` on `SubscriptionItem` creation is now supported
  * `SubscriptionData.TrialFromPlan` is now supported on Checkout `Session` creation
  * New values for `TaxIDType`

## <a id="65-1-1"></a>65.1.1 - 2019-10-11
* [#970](https://github.com/stripe/stripe-go/pull/970) Properly deserialize `Fulfilled` on `StatusTransitions` in the `order` package <!-- .hark/changes/2019-10-11_remi_properly-deserialize-fulfilled.change.md -->

## <a id="65-1-0"></a>65.1.0 - 2019-10-09
* [#969](https://github.com/stripe/stripe-go/pull/969) Add `DeviceType` filter when listing Terminal `Reader`s <!-- .hark/changes/2019-10-10_remi_add-devicetype-filter.change.md -->

## <a id="65-0-0"></a>65.0.0 - 2019-10-09
This release changes the pinned API version to `2019-10-08`.

* [#951](https://github.com/stripe/stripe-go/pull/951) Move to API version [`2019-10-08`](https://docs.stripe.com/changelog/2019-10-08) and other changes <!-- .hark/changes/2019-10-10_ob_move-api-version.change.md -->
  * [#950](https://github.com/stripe/stripe-go/pull/950) Remove lossy "MarshalJSON" implementations
  * [#962](https://github.com/stripe/stripe-go/pull/962) Removed deprecated properties and most todos
    * Removed `GetBalanceTransaction` and `List` from the `balance` package. Prefer using `Get` and `List` in the `balancetransaction` package.
    * Removed `ApplicationFee` from the `charge` and `paymentintent` packages. Prefer using `ApplicationFeeAmount`.
    * Removed `TaxInfo` and related fields from the `customer` packager. Prefer using the `customertaxid` package.
    * Removed unsupported `Customer` parameter on `PaymentMethodParams` and `PaymentMethodDetachParams` in the `paymentmethod` package.
    * Removed `Billing` properties in the `invoice`, `sub` and `subschedule` packages. Prefer using `CollectionMethod`.
    * Removed the `InvoiceBilling` type from the `invoice` package. Prefer using `InvoiceCollectionMethod`.
    * Removed the `SubscriptionBilling` type from the `sub` package. Prefer using `SubscriptionCollectionMethod`.
    * Removed deprecated constants for `PaymentIntentConfirmationMethod` in `paymentintent` package.
    * Removed `OperatorAccount` from Terminal APIs.
  * [#960](https://github.com/stripe/stripe-go/pull/960) Remove `issuerfraudrecord` package. Prefer using `earlyfraudwarning`
  * [#968](https://github.com/stripe/stripe-go/pull/968) Rename `AccountOpener` to `Representative` and update to latest API version

## <a id="64-1-0"></a>64.1.0 - 2019-10-09
* [#967](https://github.com/stripe/stripe-go/pull/967) Add `Get` method to `OrderReturn` <!-- .hark/changes/2019-10-09_richardm_add-get-method.change.md -->

## <a id="64-0-0"></a>64.0.0 - 2019-10-08
* ~[#968](https://github.com/stripe/stripe-go/pull/968) Update to latest API version [`2019-10-08`](https://docs.stripe.com/changelog/2019-10-08)~ <!-- .hark/changes/2019-10-08_unknown_968-update-latest.change.md -->
  * **Note:** This release is actually a no-op as we failed to merge the changes. Please use 65.0.0 instead.

## <a id="63-5-0"></a>63.5.0 - 2019-10-03
* [#966](https://github.com/stripe/stripe-go/pull/966) Add the `Account` field to `BankAccount` <!-- .hark/changes/2019-10-03_remi_add-account-field.change.md -->
* [#955](https://github.com/stripe/stripe-go/pull/955) Add FPX `PaymentMethod` Support <!-- .hark/changes/2019-10-03_remi_add-fpx-paymentmetho.change.md -->

## <a id="63-4-0"></a>63.4.0 - 2019-09-30
* [#952](https://github.com/stripe/stripe-go/pull/952) Add AU BECS Debit Support <!-- .hark/changes/2019-10-01_remi_add-au-becs.change.md -->

## <a id="63-3-0"></a>63.3.0 - 2019-09-30
* [#964](https://github.com/stripe/stripe-go/pull/964) Add support for `Status` and `Location` filters when listing `Reader`s <!-- .hark/changes/2019-09-30_remi_add-support-status.change.md -->

## <a id="63-2-2"></a>63.2.2 - 2019-09-26
* [#963](https://github.com/stripe/stripe-go/pull/963) Update `SourceSourceOrder` `Items` field to fix unmarshalling errors <!-- .hark/changes/2019-09-26_ob_update-sourcesource-items.change.md -->

## <a id="63-2-1"></a>63.2.1 - 2019-09-25
* [#961](https://github.com/stripe/stripe-go/pull/961) Properly tag `Customer` as deprecated in `PaymentMethodDetachParams` <!-- .hark/changes/2019-09-25_remi_properly-tag-customer.change.md -->

## <a id="63-2-0"></a>63.2.0 - 2019-09-25
* [#957](https://github.com/stripe/stripe-go/pull/957) Add missing error code <!-- .hark/changes/2019-09-25_remi_add-missing-error.change.md -->
* [#959](https://github.com/stripe/stripe-go/pull/959) Mark `Customer` on `PaymentMethodDetachParams` as deprecated <!-- .hark/changes/2019-09-25_remi_mark-customer-paymentmetho.change.md -->

## <a id="63-1-1"></a>63.1.1 - 2019-09-23
* [#954](https://github.com/stripe/stripe-go/pull/954) Add support for `Stripe-Should-Retry` header <!-- .hark/changes/2019-09-24_remi_add-support-stripe.change.md -->

## <a id="63-1-0"></a>63.1.0 - 2019-09-13
* [#949](https://github.com/stripe/stripe-go/pull/949) Add support for `DeclineCode` on `Error` top-level <!-- .hark/changes/2019-09-13_remi_add-support-declinecode.change.md -->

## <a id="63-0-0"></a>63.0.0 - 2019-09-10
This release changes the pinned API version to `2019-09-09`.

* [#947](https://github.com/stripe/stripe-go/pull/947) Bump API version to [`2019-09-09`](https://docs.stripe.com/changelog/2019-09-09) <!-- .hark/changes/2019-09-10_ob_bump-api-version.change.md -->

## <a id="62-10-0"></a>62.10.0 - 2019-09-09
* [#945](https://github.com/stripe/stripe-go/pull/945) Changes to `Account` and `Person` to represent identity verification state <!-- .hark/changes/2019-09-09_ob_changes-account-person.change.md -->

## <a id="62-9-0"></a>62.9.0 - 2019-09-04
* [#943](https://github.com/stripe/stripe-go/pull/943) Add support for `Authentication` and `URL` on Issuing `Authorization` <!-- .hark/changes/2019-09-04_ob_add-support-authenticati.change.md -->

## <a id="62-8-2"></a>62.8.2 - 2019-08-29
* [#939](https://github.com/stripe/stripe-go/pull/939) Also log error in case of non-`stripe.Error` <!-- .hark/changes/2019-08-30_brandur_also-log-error.change.md -->

## <a id="62-8-1"></a>62.8.1 - 2019-08-29
* [#938](https://github.com/stripe/stripe-go/pull/938) Rearrange error logging so that 402 doesn't log an error <!-- .hark/changes/2019-08-29_brandur_rearrange-error-logging.change.md -->

## <a id="62-8-0"></a>62.8.0 - 2019-08-29
* [#937](https://github.com/stripe/stripe-go/pull/937) Add support for `EndBehavior` on `SubscriptionSchedule` <!-- .hark/changes/2019-08-29_remi_add-support-endbehavior.change.md -->

## <a id="62-7-0"></a>62.7.0 - 2019-08-27
* [#935](https://github.com/stripe/stripe-go/pull/935) Retry requests on a 429 that's a lock timeout <!-- .hark/changes/2019-08-27_brandur_retry-requests-429.change.md -->

## <a id="62-6-0"></a>62.6.0 - 2019-08-26
* [#933](https://github.com/stripe/stripe-go/pull/933) Add `PendingVerification` on `Account`, `Person` and `Capability` <!-- .hark/changes/2019-08-26_remi_add-pendingverif-account.change.md -->
* [#934](https://github.com/stripe/stripe-go/pull/934) Add support for `SubscriptionBillingCycleAnchorNow` and `SubscriptionBillingCycleAnchorUnchanged` on `Invoice` <!-- .hark/changes/2019-08-26_remi_add-support-subscription.change.md -->

## <a id="62-5-0"></a>62.5.0 - 2019-08-23
* [#930](https://github.com/stripe/stripe-go/pull/930) Add `FailureReason` to `Refund` <!-- .hark/changes/2019-08-23_remi_add-failurereaso-refund.change.md -->

## <a id="62-4-0"></a>62.4.0 - 2019-08-22
* [#926](https://github.com/stripe/stripe-go/pull/926) Add support for decimal amounts on Billing resources <!-- .hark/changes/2019-08-23_remi_add-support-decimal.change.md -->

## <a id="62-3-0"></a>62.3.0 - 2019-08-22
* [#928](https://github.com/stripe/stripe-go/pull/928) Bring retry code in-line with current best practices <!-- .hark/changes/2019-08-22_brandur_bring-retry-code.change.md -->

## <a id="62-2-0"></a>62.2.0 - 2019-08-21
* [#923](https://github.com/stripe/stripe-go/pull/923) Add support for `Mode` on Checkout `Session` <!-- .hark/changes/2019-08-22_remi_add-support-mode.change.md -->
* [#922](https://github.com/stripe/stripe-go/pull/922) A few Billing changes <!-- .hark/changes/2019-08-22_remi_few-billing-changes.change.md -->
  * Add `Schedule` to `Subscription`
  * Add missing parameters for the Upcoming Invoice API: `Schedule`, `SubscriptionCancelAt`, `SubscriptionCancelNow`
  * Add missing properties and parameters for a `SubscriptionSchedule` phase: `BillingThresholds`, `CollectionMethod`, `DefaultPaymentMethod`, `InvoiceSettings`

## <a id="62-1-2"></a>62.1.2 - 2019-08-19
* [#921](https://github.com/stripe/stripe-go/pull/921) Mark `Customer` as an invalid parameter on PaymentMethod creation <!-- .hark/changes/2019-08-19_remi_mark-customer-invalid.change.md -->

## <a id="62-1-1"></a>62.1.1 - 2019-08-15
* [#918](https://github.com/stripe/stripe-go/pull/918) Fix `RadarEarlyFraudWarnings` to use the proper API endpoint <!-- .hark/changes/2019-08-15_remi_fix-radarearlyfr-use.change.md -->

## <a id="62-1-0"></a>62.1.0 - 2019-08-15
* [#916](https://github.com/stripe/stripe-go/pull/916) Update generated code <!-- .hark/changes/2019-08-15_remi_update-generated-code.change.md -->
  * Add support for `PIN` on Issuing `Card` to reflect the status of a card's PIN
  * Add support for `Executive` on Person create, update and list

## <a id="62-0-0"></a>62.0.0 - 2019-08-14
This release changes the pinned API version to `2019-08-14`.

* [#914](https://github.com/stripe/stripe-go/pull/914) Update webhook handler example to use `http.MaxBytesReader` <!-- .hark/changes/2019-08-12_brandur_update-webhook-handler.change.md -->
* [#915](https://github.com/stripe/stripe-go/pull/915) Move to API version [`2019-08-14`](https://docs.stripe.com/changelog/2019-08-14) and other changes <!-- .hark/changes/2019-08-15_ob_move-api-version.change.md -->
  * Pin to API version `2019-08-14`
  * Rename `AccountCapabilityPlatformPayments` to `AccountCapabilityTransfers`
  * Add `Executive` in `PersonRelationship`
  * Remove `PayentMethodOptions` as there was a typo which was fixed
  * Make `OffSession` only support booleans on `PaymentIntent`
  * Remove `PaymentIntentLastPaymentError` and use `Error` instead
  * Move `DeclineCode` on `Error` to the `DeclineCode` type instead of `string`

## <a id="61-27-0"></a>61.27.0 - 2019-08-09
* [#913](https://github.com/stripe/stripe-go/pull/913) Remove `SubscriptionScheduleRevision` <!-- .hark/changes/2019-08-09_ob_remove-subscription.change.md -->
  * Note that this is technically a breaking change, however we've chosen to release it as a minor version in light of the fact that this resource and its API methods were virtually unused.

## <a id="61-26-0"></a>61.26.0 - 2019-08-08
* [#911](https://github.com/stripe/stripe-go/pull/911) Update generated code <!-- .hark/changes/2019-08-08_remi_update-generated-code-card-moto.change.md -->
  * Add support for `PaymentMethodDetails.Card.Moto` on `Charge`
  * Add support `StatementDescriptorSuffix` on `Charge` and `PaymentIntent`
  * Add support `SubscriptionData.ApplicationFeePercent` on Checkout `Session`

## <a id="61-25-0"></a>61.25.0 - 2019-07-30
* [#910](https://github.com/stripe/stripe-go/pull/910) Add `balancetransaction` package with a `Get` and `List` methods <!-- .hark/changes/2019-07-31_remi_add-balancetrans-package.change.md -->

## <a id="61-24-0"></a>61.24.0 - 2019-07-30
* [#906](https://github.com/stripe/stripe-go/pull/906) Add decline code type and constants (for use with card errors) <!-- .hark/changes/2019-07-31_brandur_add-decline-code.change.md -->

## <a id="61-23-0"></a>61.23.0 - 2019-07-29
* [#879](https://github.com/stripe/stripe-go/pull/879) Add support for OAuth API endpoints <!-- .hark/changes/2019-07-30_brandur_add-support-oauth.change.md -->

## <a id="61-22-0"></a>61.22.0 - 2019-07-29
* [#909](https://github.com/stripe/stripe-go/pull/909) Rename `PayentMethodOptions` to `PaymentMethodOptions` on `PaymentIntent` and `SetupIntent`. Keep the old name until the next major version for backwards-compatibility <!-- .hark/changes/2019-07-29_remi_rename-payentmethod-paymentmetho.change.md -->

## <a id="61-21-0"></a>61.21.0 - 2019-07-26
* [#904](https://github.com/stripe/stripe-go/pull/904) Add support for Klarna and source orders <!-- .hark/changes/2019-07-26_brandur_add-support-klarna.change.md -->

## <a id="61-20-0"></a>61.20.0 - 2019-07-25
* [#897](https://github.com/stripe/stripe-go/pull/897) Add all missing error codes <!-- .hark/changes/2019-07-25_brandur_add-all-missing.change.md -->
* [#905](https://github.com/stripe/stripe-go/pull/905) Add missing `Authenticated` field for 3DS charges <!-- .hark/changes/2019-07-25_brandur_add-missing-authenticate.change.md -->
* [#903](https://github.com/stripe/stripe-go/pull/903) Disable HTTP/2 by default (until underlying bug in Go's implementation is fixed) <!-- .hark/changes/2019-07-25_brandur_disable-http-2.change.md -->

## <a id="61-19-0"></a>61.19.0 - 2019-07-22
* [#902](https://github.com/stripe/stripe-go/pull/902) Add support for `StatementDescriptor` when capturing a `PaymentIntent` <!-- .hark/changes/2019-07-22_remi_add-support-statementdes.change.md -->

## <a id="61-18-0"></a>61.18.0 - 2019-07-19
* [#898](https://github.com/stripe/stripe-go/pull/898) Add `Customer` filter when listing `CreditNote` <!-- .hark/changes/2019-07-19_remi_add-customer-filter.change.md -->
* [#899](https://github.com/stripe/stripe-go/pull/899) Add `OffSession` parameter when updating `SubscriptionItem` <!-- .hark/changes/2019-07-19_remi_add-offsession-parameter.change.md -->

## <a id="61-17-0"></a>61.17.0 - 2019-07-17
* [#895](https://github.com/stripe/stripe-go/pull/895) Add `VoidedAt` on `CreditNote` <!-- .hark/changes/2019-07-17_remi_add-voidedat-creditnote.change.md -->

## <a id="61-16-0"></a>61.16.0 - 2019-07-16
* [#894](https://github.com/stripe/stripe-go/pull/894) Introduce encoding for high precision decimal fields <!-- .hark/changes/2019-07-16_brandur_introduce-encoding-high.change.md -->

## <a id="61-15-0"></a>61.15.0 - 2019-07-15
* [#893](https://github.com/stripe/stripe-go/pull/893) Update generated code <!-- .hark/changes/2019-07-16_remi_update-generated-code-payment-method-options.change.md -->
  * Add support for `PaymentMethodOptions` on `PaymentIntent` and `SetupIntent`
  * Add missing parameters to `PaymentIntentConfirmParams`

## <a id="61-14-0"></a>61.14.0 - 2019-07-15
* [#891](https://github.com/stripe/stripe-go/pull/891) Various changes relaed to SCA for Billing <!-- .hark/changes/2019-07-15_remi_various-changes-relaed.change.md -->
  * Add support for `PendingSetupIntent` on `Subscription`
  * Add support for `PaymentBehavior` on `Subscription` creation and update
  * Add support for `PaymentBehavior` on `SubscriptionItem` update
  * Add support for `OffSession` when paying an `Invoice`
  * Add support for `OffSession` on `Subscription` creation and update

## <a id="61-13-0"></a>61.13.0 - 2019-07-05
* [#888](https://github.com/stripe/stripe-go/pull/888) Add support for `SetupFutureUsage` on `PaymentIntent` update and confirm <!-- .hark/changes/2019-07-05_remi_add-support-setupfutureu.change.md -->
* [#890](https://github.com/stripe/stripe-go/pull/890) Add support for `SetupFutureUsage` on Checkout `Session` <!-- .hark/changes/2019-07-05_remi_add-support-setupfutureu2.change.md -->

## <a id="61-12-0"></a>61.12.0 - 2019-07-01
* [#887](https://github.com/stripe/stripe-go/pull/887) Allow `OffSession` to be a bool on `PaymentIntent` creation and confirmation <!-- .hark/changes/2019-07-01_remi_allow-offsession-bool.change.md -->

## <a id="61-11-0"></a>61.11.0 - 2019-07-01
* [#886](https://github.com/stripe/stripe-go/pull/886) Add `CardVerificationUnavailable` constant value <!-- .hark/changes/2019-07-01_remi_add-cardverifica-constant.change.md -->

## <a id="61-10-0"></a>61.10.0 - 2019-07-01
* [#884](https://github.com/stripe/stripe-go/pull/884) Add support for the `SetupIntent` resource and APIs <!-- .hark/changes/2019-07-01_remi_add-support-setupintent.change.md -->
* [#885](https://github.com/stripe/stripe-go/pull/885) Quick fix to the `NextAction` property on `SetupIntent` <!-- .hark/changes/2019-07-01_remi_quick-fix-nextaction.change.md -->

## <a id="61-9-0"></a>61.9.0 - 2019-06-27
* [#882](https://github.com/stripe/stripe-go/pull/882) Add `DefaultPaymentMethod` and `DefaultSource` to `SubscriptionSchedule` <!-- .hark/changes/2019-06-27_remi_add-defaultpayme-defaultsourc.change.md -->

## <a id="61-8-0"></a>61.8.0 - 2019-06-27
* **Note:** This release was deleted after we merged some bad code. Please use 61.9.0 instead. <!-- .hark/changes/2019-06-27_unknown_note-release-deleted.change.md -->

## <a id="61-7-1"></a>61.7.1 - 2019-06-25
* [#881](https://github.com/stripe/stripe-go/pull/881) Documentation fixes <!-- .hark/changes/2019-06-25_remi_documentatio-fixes.change.md -->

## <a id="61-7-0"></a>61.7.0 - 2019-06-25
* [#880](https://github.com/stripe/stripe-go/pull/880) Update generated code <!-- .hark/changes/2019-06-25_remi_update-generated-code-collection-method.change.md -->
  * Add support for `CollectionMethod` on `Invoice`, `Subscription` and `SubscriptionSchedule`
  * Add support for `UnifiedProration` on `InvoiceLine`

## <a id="61-6-0"></a>61.6.0 - 2019-06-24
* [#878](https://github.com/stripe/stripe-go/pull/878) Enable request latency telemetry by default <!-- .hark/changes/2019-06-25_ob_enable-request-latency.change.md -->

## <a id="61-5-0"></a>61.5.0 - 2019-06-20
* [#877](https://github.com/stripe/stripe-go/pull/877) Add `CancellationReason` to `PaymentIntent` <!-- .hark/changes/2019-06-20_remi_add-cancellation-paymentinten.change.md -->

## <a id="61-4-0"></a>61.4.0 - 2019-06-18
* [#875](https://github.com/stripe/stripe-go/pull/875) Add missing `Account` settings <!-- .hark/changes/2019-06-18_ob_add-missing-account.change.md -->
* [#845](https://github.com/stripe/stripe-go/pull/845) Add support for `CustomerBalanceTransaction` resource and APIs <!-- .hark/changes/2019-06-18_remi_add-support-customerbala.change.md -->

## <a id="61-3-0"></a>61.3.0 - 2019-06-18
* [#874](https://github.com/stripe/stripe-go/pull/874) Log only to info on 402 errors from Stripe <!-- .hark/changes/2019-06-18_brandur_log-only-info.change.md -->

## <a id="61-2-0"></a>61.2.0 - 2019-06-14
* [#870](https://github.com/stripe/stripe-go/pull/870) Add support for `MerchantAmount` `MerchantCurrency` to Issuing `Transaction` <!-- .hark/changes/2019-06-14_remi_add-support-merchantamou.change.md -->
* [#871](https://github.com/stripe/stripe-go/pull/871) Add support for `SubmitType` to Checkout `Session` <!-- .hark/changes/2019-06-14_remi_add-support-submittype.change.md -->

## <a id="61-1-0"></a>61.1.0 - 2019-06-06
* [#868](https://github.com/stripe/stripe-go/pull/868) Add support for `Balance` and deprecate `AccountBalance` on Customer <!-- .hark/changes/2019-06-06_remi_add-support-balance.change.md -->
* [#867](https://github.com/stripe/stripe-go/pull/867) Add support for `Location` on Terminal `ConnectionToken` <!-- .hark/changes/2019-06-06_remi_add-support-location.change.md -->

## <a id="61-0-1"></a>61.0.1 - 2019-05-24
* [#865](https://github.com/stripe/stripe-go/pull/865) Fix `earlyfraudwarning` client <!-- .hark/changes/2019-05-24_ob_fix-earlyfraudwa-client.change.md -->

## <a id="61-0-0"></a>61.0.0 - 2019-05-24
This release changes the pinned API version to `2019-05-16`.

* [#864](https://github.com/stripe/stripe-go/pull/864) Pin library to API version `2019-05-16` <!-- .hark/changes/2019-05-24_ob_pin-library-api.change.md -->

## <a id="60-19-0"></a>60.19.0 - 2019-05-24
* [#862](https://github.com/stripe/stripe-go/pull/862) Add support for `radar.early_fraud_warning` resource <!-- .hark/changes/2019-05-24_ob_add-support-radar.change.md -->

## <a id="60-18-0"></a>60.18.0 - 2019-05-22
* [#861](https://github.com/stripe/stripe-go/pull/861) Add new tax ID types: `TaxIDTypeINGST` and `TaxIDTypeNOVAT` <!-- .hark/changes/2019-05-22_ob_add-new-tax.change.md -->

## <a id="60-17-0"></a>60.17.0 - 2019-05-16
* [#860](https://github.com/stripe/stripe-go/pull/860) Add `OffSession` parameter to payment intents <!-- .hark/changes/2019-05-16_brandur_add-offsession-parameter.change.md -->

## <a id="60-16-0"></a>60.16.0 - 2019-05-14
* [#859](https://github.com/stripe/stripe-go/pull/859) Add missing `InvoiceSettings` to `Customer` <!-- .hark/changes/2019-05-15_brandur_add-missing-invoicesetti.change.md -->

## <a id="60-15-0"></a>60.15.0 - 2019-05-14
* [#855](https://github.com/stripe/stripe-go/pull/855) Add support for the capability resource and APIs <!-- .hark/changes/2019-05-14_brandur_add-support-capability.change.md -->

## <a id="60-14-0"></a>60.14.0 - 2019-05-10
* [#858](https://github.com/stripe/stripe-go/pull/858) Add `StartDate` to `Subscription` <!-- .hark/changes/2019-05-10_remi_add-startdate-subscription.change.md -->

## <a id="60-13-2"></a>60.13.2 - 2019-05-10
* [#857](https://github.com/stripe/stripe-go/pull/857) Fix invoice's `PaymentIntent` so its JSON tag uses API snakecase <!-- .hark/changes/2019-05-10_brandur_fix-invoice-s.change.md -->

## <a id="60-13-1"></a>60.13.1 - 2019-05-08
* [#853](https://github.com/stripe/stripe-go/pull/853) Add paymentmethod package to the clients list <!-- .hark/changes/2019-05-08_remi_add-paymentmetho-package.change.md -->

## <a id="60-13-0"></a>60.13.0 - 2019-05-07
* [#851](https://github.com/stripe/stripe-go/pull/851) Add `Customer` on the `Source` object <!-- .hark/changes/2019-05-08_remi_add-customer-source.change.md -->
* [#850](https://github.com/stripe/stripe-go/pull/850) `OperatorAccount` is now deprecated across all Terminal endpoints <!-- .hark/changes/2019-05-08_remi_operatoracco-now-deprecated.change.md -->

## <a id="60-12-2"></a>60.12.2 - 2019-05-06
* [#843](https://github.com/stripe/stripe-go/pull/843) Lock mutex while in `SetBackends` <!-- .hark/changes/2019-05-06_brandur_lock-mutex-while.change.md -->

## <a id="60-12-1"></a>60.12.1 - 2019-05-06
* [#848](https://github.com/stripe/stripe-go/pull/848) Fix `Items` on `CheckoutSessionSubscriptionDataParams` to be a slice <!-- .hark/changes/2019-05-06_remi_fix-items-checkoutsess.change.md -->

## <a id="60-12-0"></a>60.12.0 - 2019-05-05
* [#846](https://github.com/stripe/stripe-go/pull/846) Add support for the `PaymentIntent` filter on `ChargeListParams` <!-- .hark/changes/2019-05-05_remi_add-support-paymentintent-filter-charge-list.change.md -->

## <a id="60-11-0"></a>60.11.0 - 2019-05-02
* [#841](https://github.com/stripe/stripe-go/pull/841) Add support for the `Customer` filter on `PaymentIntentListParams` <!-- .hark/changes/2019-05-03_remi_add-support-customer.change.md -->
* [#842](https://github.com/stripe/stripe-go/pull/842) Add support for replacing another Issuing `Card` on creation <!-- .hark/changes/2019-05-03_remi_add-support-replacing.change.md -->

## <a id="60-10-0"></a>60.10.0 - 2019-04-30
* [#839](https://github.com/stripe/stripe-go/pull/839) Add support for ACSS Debit in `PaymentMethodDetails` on `Charge` <!-- .hark/changes/2019-04-30_remi_add-support-acss.change.md -->
* [#840](https://github.com/stripe/stripe-go/pull/840) Add support for `FileLinkData` on `File` creation <!-- .hark/changes/2019-04-30_remi_add-support-filelinkdata.change.md -->

## <a id="60-9-0"></a>60.9.0 - 2019-04-24
* [#828](https://github.com/stripe/stripe-go/pull/828) Add support for the `TaxRate` resource and APIs <!-- .hark/changes/2019-04-25_remi_add-support-taxrate.change.md -->

## <a id="60-8-0"></a>60.8.0 - 2019-04-23
* [#834](https://github.com/stripe/stripe-go/pull/834) Add support for the `TaxId` resource and APIs <!-- .hark/changes/2019-04-23_remi_add-support-taxid.change.md -->

## <a id="60-7-0"></a>60.7.0 - 2019-04-18
* [#829](https://github.com/stripe/stripe-go/pull/829) Add support for `Address`, `Name`, `Phone` and `PreferredLocales` on `Customer` and related fields on `Invoice` <!-- .hark/changes/2019-04-18_remi_add-support-address.change.md -->
* [#823](https://github.com/stripe/stripe-go/pull/823) Add support for the `CreditNote` resource and APIs <!-- .hark/changes/2019-04-18_remi_add-support-creditnote.change.md -->

## <a id="60-6-0"></a>60.6.0 - 2019-04-18
* [#837](https://github.com/stripe/stripe-go/pull/837) Add helpers to go from `[]T` to `[]*T` for `string`, `int64`, `float64`, `bool` <!-- .hark/changes/2019-04-18_brandur_add-helpers-go.change.md -->

## <a id="60-5-1"></a>60.5.1 - 2019-04-16
* [#836](https://github.com/stripe/stripe-go/pull/836) Fix `SpendingLimits` on `AuthorizationControlsParams` and `AuthorizationControls` to be a slice on Issuing `Card` and `Cardholder` <!-- .hark/changes/2019-04-16_remi_fix-spendinglimi-authorizatio.change.md -->

## <a id="60-5-0"></a>60.5.0 - 2019-04-16
* [#740](https://github.com/stripe/stripe-go/pull/740) Add support for the Checkout `Session` resource and APIs <!-- .hark/changes/2019-04-16_remi_add-support-checkout.change.md -->
* [#835](https://github.com/stripe/stripe-go/pull/835) Add support for passing `payment_method` on `Customer` creation <!-- .hark/changes/2019-04-16_remi_add-support-passing-payment-method-customer.change.md -->
* [#832](https://github.com/stripe/stripe-go/pull/832) Add support for `version` and `succeeded` properties in the `payment_method_details[card][three_d_secure]` hash for `Charge`. <!-- .hark/changes/2019-04-16_remi_add-support-version.change.md -->

## <a id="60-4-0"></a>60.4.0 - 2019-04-15
* [#833](https://github.com/stripe/stripe-go/pull/833) Add more context when failing to unmarshal JSON <!-- .hark/changes/2019-04-15_brandur_add-more-context.change.md -->

## <a id="60-3-0"></a>60.3.0 - 2019-04-12
* [#831](https://github.com/stripe/stripe-go/pull/831) Add support for `authorization_controls` on `Cardholder` and `authorization_controls[spending_limits]` added to `Card` too for Issuing resources <!-- .hark/changes/2019-04-12_remi_add-support-authorizatio.change.md -->

## <a id="60-2-0"></a>60.2.0 - 2019-04-09
* [#827](https://github.com/stripe/stripe-go/pull/827) Add support for `confirmation_method` on `PaymentIntent` creation <!-- .hark/changes/2019-04-10_remi_add-support-confirmation.change.md -->

## <a id="60-1-0"></a>60.1.0 - 2019-04-09
* [#824](https://github.com/stripe/stripe-go/pull/824) Add support for `PaymentIntent` and `PaymentMethod` on `Customer`, `Subscription` and `Invoice`. <!-- .hark/changes/2019-04-09_remi_add-support-paymentintent-customer-subscription-invoice.change.md -->

## <a id="60-0-1"></a>60.0.1 - 2019-04-02
* [#825](https://github.com/stripe/stripe-go/pull/825) Fix the API for usage record summary listing <!-- .hark/changes/2019-04-03_brandur_fix-api-usage.change.md -->

## <a id="60-0-0"></a>60.0.0 - 2019-03-27
* [#820](https://github.com/stripe/stripe-go/pull/820) Add various missing parameters <!-- .hark/changes/2019-03-27_mickjermsurawong_add-various-missing.change.md -->
  * On `PIIParams` the previous `PersonalIDNumber` is fixed to `IDNumber` which we're releasing as a minor breaking change even though the old version probably didn't work correctly

## <a id="59-1-0"></a>59.1.0 - 2019-03-22
* [#819](https://github.com/stripe/stripe-go/pull/819) Add default level prefixes in messages from `LeveledLogger` <!-- .hark/changes/2019-03-23_brandur_add-default-level.change.md -->

## <a id="59-0-0"></a>59.0.0 - 2019-03-22
* [#818](https://github.com/stripe/stripe-go/pull/818) Implement leveled logging (very minor breaking change -- only a couple properties were removed from the internal `BackendImplementation`) <!-- .hark/changes/2019-03-22_brandur_implement-leveled-logging.change.md -->

## <a id="58-1-0"></a>58.1.0 - 2019-03-19
* [#815](https://github.com/stripe/stripe-go/pull/815) Add support for passing token on account or person creation <!-- .hark/changes/2019-03-19_brandur_add-support-passing-token-account-person.change.md -->

## <a id="58-0-0"></a>58.0.0 - 2019-03-19
This release changes the pinned API version to `2019-03-14`.

* [#811](https://github.com/stripe/stripe-go/pull/811) Add support for API version 2019-03-14 <!-- .hark/changes/2019-03-19_brandur_add-support-api.change.md -->
* [#814](https://github.com/stripe/stripe-go/pull/814) Properly override API version if it's set in the request <!-- .hark/changes/2019-03-19_brandur_properly-override-api.change.md -->

## <a id="57-8-0"></a>57.8.0 - 2019-03-18
* [#812](https://github.com/stripe/stripe-go/pull/812) Add support for deleting a Terminal `Location` and `Reader` <!-- .hark/changes/2019-03-19_remi_add-support-deleting.change.md -->
* [#806](https://github.com/stripe/stripe-go/pull/806) Add support for the `PaymentMethod` resource and APIs <!-- .hark/changes/2019-03-19_remi_add-support-paymentmetho.change.md -->

## <a id="57-7-0"></a>57.7.0 - 2019-03-13
* [#810](https://github.com/stripe/stripe-go/pull/810) Add support for `columns` on `ReportRun` and `default_columns` on `ReportType`. <!-- .hark/changes/2019-03-14_remi_add-support-columns.change.md -->

## <a id="57-6-0"></a>57.6.0 - 2019-03-06
* [#808](https://github.com/stripe/stripe-go/pull/808) Add support for `backdate_start_date` and `cancel_at` on `Subscription`. <!-- .hark/changes/2019-03-07_remi_add-support-backdatestar.change.md -->

## <a id="57-5-0"></a>57.5.0 - 2019-03-05
* [#807](https://github.com/stripe/stripe-go/pull/807) Add support for `current_period_end` and `current_period_start` filters when listing `Invoice`. <!-- .hark/changes/2019-03-06_remi_add-support-currentperio.change.md -->

## <a id="57-4-0"></a>57.4.0 - 2019-03-04
* [#798](https://github.com/stripe/stripe-go/pull/798) Properly support serialization of `Event`. <!-- .hark/changes/2019-03-04_remi_properly-support-serializatio.change.md -->

## <a id="57-3-0"></a>57.3.0 - 2019-02-28
* [#803](https://github.com/stripe/stripe-go/pull/803) Add support for `api_version` on `WebhookEndpoint`. <!-- .hark/changes/2019-02-28_remi_add-support-apiversion.change.md -->

## <a id="57-2-0"></a>57.2.0 - 2019-02-27
* [#795](https://github.com/stripe/stripe-go/pull/795) Add support for `created` and `status_transitions` on `Invoice` <!-- .hark/changes/2019-02-27_remi_add-support-created.change.md -->
* [#802](https://github.com/stripe/stripe-go/pull/802) Add support for `latest_invoice` on `Subscription` <!-- .hark/changes/2019-02-27_remi_add-support-latestinvoic.change.md -->

## <a id="57-1-1"></a>57.1.1 - 2019-02-26
* [#800](https://github.com/stripe/stripe-go/pull/800) Add `UsageRecordSummaries` to the list of clients. <!-- .hark/changes/2019-02-27_remi_add-usagerecords-list.change.md -->

## <a id="57-1-0"></a>57.1.0 - 2019-02-22
* [#796](https://github.com/stripe/stripe-go/pull/796) Correct `InvoiceItems` in `InvoiceParams` to be a slice of structs instead of a struct (this is technically a breaking change, but the previous implementation was non-functional, so we're releasing it as a minor version) <!-- .hark/changes/2019-02-22_brandur_correct-invoiceitems-invoiceparam.change.md -->

## <a id="57-0-1"></a>57.0.1 - 2019-02-20
* [#794](https://github.com/stripe/stripe-go/pull/794) Properly pin to API version `2019-02-19`. The previous major version incorrectly stayed on API version `2019-02-11` which prevented requests to manage Connected accounts from working and charges to have the new statement descriptor behavior. <!-- .hark/changes/2019-02-20_remi_properly-pin-api.change.md -->

## <a id="57-0-0"></a>57.0.0 - 2019-02-19
**Important:** This version is non-functional and has been yanked in favor of 57.0.1.

* [#782](https://github.com/stripe/stripe-go/pull/782) Changes related to the new API version `2019-02-19`: <!-- .hark/changes/2019-02-19_remi_changes-related-new.change.md -->
  * The library is now pinned to API version `2019-02-19`
  * Numerous changes to the `Account` resource and APIs:
    * The `legal_entity` property on the Account API resource has been replaced with `individual`, `company`, and `business_type`
    * The `verification` hash has been replaced with a `requirements` hash
    * Multiple top-level properties were moved to the `settings` hash
    * The `keys` property on `Account` has been removed. Platforms should authenticate as their connected accounts with their own key via the `Stripe-Account` [header](https://stripe.com/docs/connect/authentication#authentication-via-the-stripe-account-header)
  * The `requested_capabilities` property on `Account` creation is now required for accounts in the US
  * The deprecated parameter `save_source_to_customer` on `PaymentIntent` has now been removed. Use `save_payment_method` instead

## <a id="56-1-0"></a>56.1.0 - 2019-02-18
* [#793](https://github.com/stripe/stripe-go/pull/793) Add support for `save_payment_method` on `PaymentIntent` <!-- .hark/changes/2019-02-18_remi_add-support-savepaymentm.change.md -->
* [#737](https://github.com/stripe/stripe-go/pull/737) Add support for setting `request_capabilities` and retrieving `capabilities` on `Account` <!-- .hark/changes/2019-02-18_remi_add-support-setting.change.md -->

## <a id="56-0-0"></a>56.0.0 - 2019-02-13
This release changes the pinned API version to `2019-02-11`.

* [#789](https://github.com/stripe/stripe-go/pull/789) Allow API arrays to be emptied by setting an empty array <!-- .hark/changes/2019-02-13_brandur_allow-api-arrays.change.md -->
* [#785](https://github.com/stripe/stripe-go/pull/785) Changes to the Payment Intent APIs for the next API version <!-- .hark/changes/2019-02-13_brandur_changes-payment-intent.change.md -->

## <a id="55-15-0"></a>55.15.0 - 2019-02-12
* [#764](https://github.com/stripe/stripe-go/pull/764) Add support for `transfer_data[destination]` on `Invoice` and `Subscription` <!-- .hark/changes/2019-02-12_brandur_add-support-transferdata-destination-invoice-subscription.change.md -->
* [#787](https://github.com/stripe/stripe-go/pull/787) Add support for `transfer_data[amount]` on `Charge` <!-- .hark/changes/2019-02-12_remi_add-support-transferdata-amount-charge.change.md -->
* [#784](https://github.com/stripe/stripe-go/pull/784) Update generated code <!-- .hark/changes/2019-02-13_brandur_update-generated-code.change.md -->
  * Add support for `SubscriptionSchedule` and `SubscriptionScheduleRevision`
  * Add support for `payment_method_types` on `PaymentIntent`

## <a id="55-14-0"></a>55.14.0 - 2019-01-25
* [#765](https://github.com/stripe/stripe-go/pull/765) Add support for `destination_payment_refund` and `source_refund` on the `Reversal` resource <!-- .hark/changes/2019-01-25_remi_add-support-destinationp.change.md -->

## <a id="55-13-0"></a>55.13.0 - 2019-01-17
* [#779](https://github.com/stripe/stripe-go/pull/779) Add support for `receipt_url` on `Charge` <!-- .hark/changes/2019-01-18_remi_add-support-receipturl.change.md -->

## <a id="55-12-0"></a>55.12.0 - 2019-01-17
* [#766](https://github.com/stripe/stripe-go/pull/766) Add optional support for sending request telemetry to Stripe <!-- .hark/changes/2019-01-17_brandur_add-optional-support.change.md -->

## <a id="55-11-0"></a>55.11.0 - 2019-01-17
* [#776](https://github.com/stripe/stripe-go/pull/776) Add support for billing thresholds <!-- .hark/changes/2019-01-17_brandur_add-support-billing.change.md -->

## <a id="55-10-0"></a>55.10.0 - 2019-01-16
* [#773](https://github.com/stripe/stripe-go/pull/773) Add support for `custom_fields` and `footer` on `Invoice` <!-- .hark/changes/2019-01-16_brandur_add-support-customfields.change.md -->
* [#774](https://github.com/stripe/stripe-go/pull/774) Revert Go module support <!-- .hark/changes/2019-01-16_brandur_revert-go-module.change.md -->

## <a id="55-9-0"></a>55.9.0 - 2019-01-15
* [#769](https://github.com/stripe/stripe-go/pull/769) Add field `Amount` to `IssuingTransaction` <!-- .hark/changes/2019-01-15_brandur_add-field-amount.change.md -->

## <a id="55-8-0"></a>55.8.0 - 2019-01-09
* [#763](https://github.com/stripe/stripe-go/pull/763) Add `application_fee_amount` to `Charge` and on charge create and capture params <!-- .hark/changes/2019-01-09_brandur_add-applicationf-charge.change.md -->

## <a id="55-7-0"></a>55.7.0 - 2019-01-09
* [#738](https://github.com/stripe/stripe-go/pull/738) Add support for the account link resource <!-- .hark/changes/2019-01-09_brandur_add-support-account.change.md -->

## <a id="55-6-0"></a>55.6.0 - 2019-01-09
* [#762](https://github.com/stripe/stripe-go/pull/762) Add support for new invoice items parameters when retrieving an upcoming invoice <!-- .hark/changes/2019-01-09_brandur_add-support-new.change.md -->

## <a id="55-5-0"></a>55.5.0 - 2019-01-07
* [#744](https://github.com/stripe/stripe-go/pull/744) Add support for `transfer_data[destination]` on Charge struct and params <!-- .hark/changes/2019-01-07_brandur_add-support-transferdata-destination-charge.change.md -->
* [#746](https://github.com/stripe/stripe-go/pull/746) Add support for `wallet_provider` on the Issuing Authorization <!-- .hark/changes/2019-01-07_brandur_add-support-walletprovid.change.md -->

## <a id="55-4-0"></a>55.4.0 - 2019-01-07
* [#745](https://github.com/stripe/stripe-go/pull/745) Add support for `pending` parameter when listing invoice items <!-- .hark/changes/2019-01-07_brandur_add-support-pending.change.md -->

## <a id="55-3-0"></a>55.3.0 - 2019-01-02
* [#742](https://github.com/stripe/stripe-go/pull/742) Add field `FraudType` to `IssuerFraudRecord` <!-- .hark/changes/2019-01-02_brandur_add-field-fraudtype.change.md -->

## <a id="55-2-0"></a>55.2.0 - 2018-12-31
* [#741](https://github.com/stripe/stripe-go/pull/741) Add missing parameters `InvoiceNow` and `Prorate` for subscription cancellation <!-- .hark/changes/2018-12-31_brandur_add-missing-parameters.change.md -->

## <a id="55-1-0"></a>55.1.0 - 2018-12-27
* [#743](https://github.com/stripe/stripe-go/pull/743) Add support for `clear_usage` on `SubscriptionItem` deletion <!-- .hark/changes/2018-12-27_remi_add-support-clearusage.change.md -->

## <a id="55-0-0"></a>55.0.0 - 2018-12-13
* [#739](https://github.com/stripe/stripe-go/pull/739) Use `ApplicationFee` struct for `FeeRefund.Fee` (minor breaking change) <!-- .hark/changes/2018-12-13_brandur_use-applicationf-struct.change.md -->

## <a id="54-2-0"></a>54.2.0 - 2018-11-30
* [#734](https://github.com/stripe/stripe-go/pull/734) Put `/v1/` prefix as part of all paths instead of URL <!-- .hark/changes/2018-12-01_brandur_put-v1-prefix.change.md -->

## <a id="54-1-1"></a>54.1.1 - 2018-11-30
* [#733](https://github.com/stripe/stripe-go/pull/733) Fix malformed URL generated for the uploads API when using `NewBackends` <!-- .hark/changes/2018-11-30_brandur_fix-malformed-url.change.md -->

## <a id="54-1-0"></a>54.1.0 - 2018-11-28
* [#731](https://github.com/stripe/stripe-go/pull/731) Add missing properties on the Refund resource <!-- .hark/changes/2018-11-28_brandur_add-missing-properties.change.md -->
* [#730](https://github.com/stripe/stripe-go/pull/730) Add support for the Review resource <!-- .hark/changes/2018-11-28_brandur_add-support-review-resource.change.md -->

## <a id="54-0-0"></a>54.0.0 - 2018-11-27
* [#721](https://github.com/stripe/stripe-go/pull/721) Add `PaidOutOfBand` to `InvoicePayParams` <!-- .hark/changes/2018-11-27_ob_add-paidoutofban-invoicepaypa.change.md -->
* [#721](https://github.com/stripe/stripe-go/pull/721) Add support for `RadarValueList` and `RadarValueListItem` <!-- .hark/changes/2018-11-27_ob_add-support-radarvalueli.change.md -->
* [#721](https://github.com/stripe/stripe-go/pull/721) Remove `Closed` and `Forgiven` from `InvoiceParams` <!-- .hark/changes/2018-11-27_ob_remove-closed-forgiven.change.md -->

## <a id="53-4-0"></a>53.4.0 - 2018-11-26
* [#728](https://github.com/stripe/stripe-go/pull/728) Add `IssuingCard` to `EphemeralKeyParams` <!-- .hark/changes/2018-11-26_brandur_add-issuingcard-ephemeralkey.change.md -->

## <a id="53-3-0"></a>53.3.0 - 2018-11-26
* [#727](https://github.com/stripe/stripe-go/pull/727) Add support for `TransferData` on payment intent create and update <!-- .hark/changes/2018-11-26_brandur_add-support-transferdata-paymentintent-create-update.change.md -->

## <a id="53-2-0"></a>53.2.0 - 2018-11-21
* [#725](https://github.com/stripe/stripe-go/pull/725) Improved error deserialization <!-- .hark/changes/2018-11-21_brandur_improved-error-deserializat.change.md -->

## <a id="53-1-0"></a>53.1.0 - 2018-11-15
* [#723](https://github.com/stripe/stripe-go/pull/723) Add support for `last_payment_error` on `PaymentIntent`. <!-- .hark/changes/2018-11-15_remi_add-support-lastpaymente.change.md -->
* [#724](https://github.com/stripe/stripe-go/pull/724) Add support for `transfer_data[destination]` on `PaymentIntent`. <!-- .hark/changes/2018-11-15_remi_add-support-transferdata-destination-paymentintent.change.md -->

## <a id="53-0-1"></a>53.0.1 - 2018-11-12
* [#714](https://github.com/stripe/stripe-go/pull/714) Fix bug in retry logic that would cause the client to panic <!-- .hark/changes/2018-11-12_brandur_fix-bug-retry.change.md -->

## <a id="53-0-0"></a>53.0.0 - 2018-11-08
This release changes the pinned API version to `2018-11-08`.

* [#716](https://github.com/stripe/stripe-go/pull/716) Drop support for Go 1.8. <!-- .hark/changes/2018-11-06_brandur_drop-support-go.change.md -->
* [#717](https://github.com/stripe/stripe-go/pull/717) Add support for `flat_amount` on `Plan` tiers. <!-- .hark/changes/2018-11-07_remi_add-support-flatamount.change.md -->
* [#718](https://github.com/stripe/stripe-go/pull/718) Add support for `supported_transfer_countries` on `CountrySpec`. <!-- .hark/changes/2018-11-07_remi_add-support-supportedtra.change.md -->
* [#715](https://github.com/stripe/stripe-go/pull/715) Ship changes to the `PaymentIntent` resource to match the final layout. <!-- .hark/changes/2018-11-07_remi_ship-changes-paymentinten.change.md -->
* [#707](https://github.com/stripe/stripe-go/pull/707) Add new invoice methods and fixes to the Issuing Cardholder resource (multiple breaking changes) <!-- .hark/changes/2018-11-08_remi_add-new-invoice.change.md -->
  * Move to API version 2018-11-08.
  * Add support for new API methods, properties and parameters for `Invoice`.
  * Add support for `default_source` on `Subscription` and `Invoice`.
* [#720](https://github.com/stripe/stripe-go/pull/720) Add support for `review` on `PaymentIntent`. <!-- .hark/changes/2018-11-08_remi_add-support-review-paymentintent.change.md -->

## <a id="52-1-0"></a>52.1.0 - 2018-10-31
* [#705](https://github.com/stripe/stripe-go/pull/705) Add support for the `Person` resource <!-- .hark/changes/2018-10-31_remi_add-support-person.change.md -->
* [#706](https://github.com/stripe/stripe-go/pull/706) Add support for the `WebhookEndpoint` resource <!-- .hark/changes/2018-10-31_remi_add-support-webhookendpo.change.md -->

## <a id="52-0-0"></a>52.0.0 - 2018-10-29
* [#711](https://github.com/stripe/stripe-go/pull/711) Drop support for Go 1.7 (hasn't been supported by Go core since the release of Go 1.9 in August 2017) <!-- .hark/changes/2018-10-29_brandur_drop-support-go.change.md -->
* [#711](https://github.com/stripe/stripe-go/pull/711) Set `Request.GetBody` when making requests <!-- .hark/changes/2018-10-29_brandur_set-request-getbody.change.md -->

## <a id="51-4-0"></a>51.4.0 - 2018-10-19
* [#708](https://github.com/stripe/stripe-go/pull/708) Add Stripe Terminal endpoints to master to `client.API` <!-- .hark/changes/2018-10-19_brandur_add-stripe-terminal.change.md -->

## <a id="51-3-0"></a>51.3.0 - 2018-10-09
* [#704](https://github.com/stripe/stripe-go/pull/704) Add support for `subscription_cancel_at_period_end` on the Upcoming Invoice API. <!-- .hark/changes/2018-10-09_remi_add-support-subscription.change.md -->

## <a id="51-2-0"></a>51.2.0 - 2018-10-09
* [#702](https://github.com/stripe/stripe-go/pull/702) Add support for `delivery_success` filter when listing Events. <!-- .hark/changes/2018-10-09_remi_add-support-deliverysucc.change.md -->

## <a id="51-1-0"></a>51.1.0 - 2018-10-03
* [#700](https://github.com/stripe/stripe-go/pull/700) Add support for `on_behalf_of` on Subscription and Charge resources. <!-- .hark/changes/2018-10-03_remi_add-support-onbehalfof.change.md -->

## <a id="51-0-0"></a>51.0.0 - 2018-09-27
This release changes the pinned API version to `2018-09-24`.

* [#698](https://github.com/stripe/stripe-go/pull/698) Move to API version 2018-09-24 <!-- .hark/changes/2018-09-27_ob_move-api-version.change.md -->
  * Rename `FileUpload` to `File` (and all `FileUpload*` structs to `File*`)
  * Fix file links client

## <a id="50-0-0"></a>50.0.0 - 2018-09-24
* [#695](https://github.com/stripe/stripe-go/pull/695) Add support for Stripe Terminal <!-- .hark/changes/2018-09-24_brandur_add-support-stripe.change.md -->
* [#695](https://github.com/stripe/stripe-go/pull/695) Rename `Transaction` to `DisputedTransaction` in `IssuingDisputeParams` (minor breaking change) <!-- .hark/changes/2018-09-24_brandur_rename-transaction-disputedtran.change.md -->

## <a id="49-2-0"></a>49.2.0 - 2018-09-24
* [#697](https://github.com/stripe/stripe-go/pull/697) Fix `number` JSON tag on the `IssuingCardDetails` resource. <!-- .hark/changes/2018-09-24_remi_fix-number-json.change.md -->

## <a id="49-1-0"></a>49.1.0 - 2018-09-11
* [#694](https://github.com/stripe/stripe-go/pull/694) Add `ErrorCodeResourceMissing` error code constant <!-- .hark/changes/2018-09-11_brandur_add-errorcoderes-error.change.md -->

## <a id="49-0-0"></a>49.0.0 - 2018-09-11
* [#693](https://github.com/stripe/stripe-go/pull/693) Change `Product` under `Plan` from a string to a full `Product` struct pointer (this is a minor breaking change -- upgrade by changing to `plan.Product.ID`) <!-- .hark/changes/2018-09-11_brandur_change-product-under.change.md -->

## <a id="48-3-0"></a>48.3.0 - 2018-09-06
* [#691](https://github.com/stripe/stripe-go/pull/691) Add `InvoicePrefix` to `Customer` and `CustomerParams` <!-- .hark/changes/2018-09-06_brandur_add-invoiceprefi-customer.change.md -->

## <a id="48-2-0"></a>48.2.0 - 2018-09-05
* [#690](https://github.com/stripe/stripe-go/pull/690) Add support for reporting resources <!-- .hark/changes/2018-09-05_brandur_add-support-reporting.change.md -->

## <a id="48-1-0"></a>48.1.0 - 2018-09-05
* [#683](https://github.com/stripe/stripe-go/pull/683) Add `StatusTransitions` filter parameters to `OrderListParams` <!-- .hark/changes/2018-09-05_brandur_add-statustransi-filter.change.md -->

## <a id="48-0-0"></a>48.0.0 - 2018-09-05
* [#681](https://github.com/stripe/stripe-go/pull/681) Handle deserialization of `OrderItem` parent into an object if expanded (minor breaking change) <!-- .hark/changes/2018-09-05_brandur_handle-deserializat-orderitem.change.md -->

## <a id="47-0-0"></a>47.0.0 - 2018-09-04
* New major version for better compatibility with Go's new module system (no breaking changes) <!-- .hark/changes/2018-09-04_unknown_new-major-version.change.md -->

## <a id="46-1-0"></a>46.1.0 - 2018-09-04
* [#689](https://github.com/stripe/stripe-go/pull/689) Add `go.mod` for the new module system <!-- .hark/changes/2018-09-04_brandur_add-go-mod.change.md -->
* [#688](https://github.com/stripe/stripe-go/pull/688) Encode `Params` in `AppendToAsSourceOrExternalAccount` (bug fix) <!-- .hark/changes/2018-09-04_brandur_encode-params-appendtoasso.change.md -->

## <a id="46-0-0"></a>46.0.0 - 2018-09-04
* [#686](https://github.com/stripe/stripe-go/pull/686) Add `Mandate` and `Receiver` to `SourceObjectParams` and change `Date` on `SourceMandateAcceptance` to `int64` (minor breaking change) <!-- .hark/changes/2018-09-04_brandur_add-mandate-receiver.change.md -->

## <a id="45-0-0"></a>45.0.0 - 2018-08-30
* [#680](https://github.com/stripe/stripe-go/pull/680) Change `SubscriptionTaxPercent` on `Invoice` from `int64` to `float64` (minor breaking change) <!-- .hark/changes/2018-08-30_brandur_change-subscription-invoice.change.md -->

## <a id="44-0-0"></a>44.0.0 - 2018-08-28
* [#678](https://github.com/stripe/stripe-go/pull/678) Allow payment intent capture to take its own parameters <!-- .hark/changes/2018-08-30_brandur_allow-payment-intent.change.md -->

## <a id="43-1-1"></a>43.1.1 - 2018-08-28
* [#675](https://github.com/stripe/stripe-go/pull/675) Fix incorrectly encoded parameter in `UsageRecordSummaryListParams` <!-- .hark/changes/2018-08-28_brandur_fix-incorrectly-encoded.change.md -->

## <a id="43-1-0"></a>43.1.0 - 2018-08-28
* [#669](https://github.com/stripe/stripe-go/pull/669) Add `AuthorizationCode` to `Charge` <!-- .hark/changes/2018-08-28_brandur_add-authorizatio-charge.change.md -->
* [#671](https://github.com/stripe/stripe-go/pull/671) Fix deserialization of `TaxID` on `CustomerTaxInfo` <!-- .hark/changes/2018-08-28_brandur_fix-deserializat-taxid.change.md -->

## <a id="43-0-0"></a>43.0.0 - 2018-08-23
This release changes the pinned API version to `2018-08-23`.

* [#668](https://github.com/stripe/stripe-go/pull/668) Move to API version 2018-08-23 <!-- .hark/changes/2018-08-23_brandur_move-api-version.change.md -->
  * Add `TaxInfo` and `TaxInfoVerification` to `Customer`
  * Rename `Amount` to `UnitAmount` on `PlanTierParams`
  * Remove `BusinessVATID` from `Customer`
  * Remove `AtPeriodEnd` from `SubscriptionCancelParams`

## <a id="42-3-0"></a>42.3.0 - 2018-08-23
* [#667](https://github.com/stripe/stripe-go/pull/667) Add `Forgive` to `InvoicePayParams` <!-- .hark/changes/2018-08-23_brandur_add-forgive-invoicepaypa.change.md -->

## <a id="42-2-0"></a>42.2.0 - 2018-08-22
* [#666](https://github.com/stripe/stripe-go/pull/666) Add `Subscription` to `SubscriptionItem` <!-- .hark/changes/2018-08-22_brandur_add-subscription-subscription.change.md -->

## <a id="42-1-0"></a>42.1.0 - 2018-08-22
* [#664](https://github.com/stripe/stripe-go/pull/664) Add `AvailablePayoutMethods` to `Card` <!-- .hark/changes/2018-08-22_brandur_add-availablepay-card.change.md -->

## <a id="42-0-0"></a>42.0.0 - 2018-08-20
* [#663](https://github.com/stripe/stripe-go/pull/663) Add support for usage record summaries and rename `Live` on `IssuerFraudRecord, `SourceTransaction`, and `UsageRecord` to `Livemode` (a minor breaking change) <!-- .hark/changes/2018-08-20_brandur_add-support-usage.change.md -->

## <a id="41-0-0"></a>41.0.0 - 2018-08-17
* [#661](https://github.com/stripe/stripe-go/pull/661) Correct `IssuingCardShipping`'s type to `int64` <!-- .hark/changes/2018-08-17_brandur_correct-issuingcards-s.change.md -->
* [#659](https://github.com/stripe/stripe-go/pull/659) Remove mutating Bitcoin receiver API calls (these were no longer functional anyway) <!-- .hark/changes/2018-08-17_brandur_remove-mutating-bitcoin.change.md -->
* [#662](https://github.com/stripe/stripe-go/pull/662) Rename `IssuingCardShipping`'s `Eta` to `ETA` <!-- .hark/changes/2018-08-17_brandur_rename-issuingcards-s.change.md -->

## <a id="40-2-0"></a>40.2.0 - 2018-08-15
* [#657](https://github.com/stripe/stripe-go/pull/657) Use integer-indexed encoding for all arrays <!-- .hark/changes/2018-08-15_brandur_use-integer-indexed.change.md -->

## <a id="40-1-0"></a>40.1.0 - 2018-08-10
* [#656](https://github.com/stripe/stripe-go/pull/656) Expose new `ValidatePayload` functions for validating incoming payloads without constructing an event <!-- .hark/changes/2018-08-10_brandur_expose-new-validatepayl.change.md -->

## <a id="40-0-2"></a>40.0.2 - 2018-08-07
* [#652](https://github.com/stripe/stripe-go/pull/652) Change the type of `FileUpload.Links` to `FileLinkList` (this is a bug fix given that the previous type would never have worked) <!-- .hark/changes/2018-08-07_brandur_change-type-fileupload.change.md -->

## <a id="40-0-1"></a>40.0.1 - 2018-08-07
* [#653](https://github.com/stripe/stripe-go/pull/653) All `BackendImplementation`s should sleep by default on retries <!-- .hark/changes/2018-08-07_brandur_all-backendimple-should.change.md -->

## <a id="40-0-0"></a>40.0.0 - 2018-08-06
* [#650](https://github.com/stripe/stripe-go/pull/650) Export `webhook.ComputeSignature` <!-- .hark/changes/2018-08-06_brandur_export-webhook-computesigna.change.md -->
* [#648](https://github.com/stripe/stripe-go/pull/648) Introduce buffers so a request's body can be read multiple times (this modifies the interface of a few exported internal functions so it's technically breaking, but it will probably not be breaking for most users) <!-- .hark/changes/2018-08-06_brandur_introduce-buffers-request.change.md -->
* [#649](https://github.com/stripe/stripe-go/pull/649) Rename `BackendConfiguration` to `BackendImplementation` (likewise, technically breaking, but minor) <!-- .hark/changes/2018-08-06_brandur_rename-backendconfi-backendimple.change.md -->

## <a id="39-0-0"></a>39.0.0 - 2018-08-04
* [#646](https://github.com/stripe/stripe-go/pull/646) Set request body before every retry (this modifies the interface of a few exported internal functions so it's technically breaking, but it will probably not be breaking for most users) <!-- .hark/changes/2018-08-04_brandur_set-request-body.change.md -->

## <a id="38-2-0"></a>38.2.0 - 2018-08-03
* [#645](https://github.com/stripe/stripe-go/pull/645) Add support for `Cancel` to topups <!-- .hark/changes/2018-08-02_brandur_add-support-cancel.change.md -->
* [#644](https://github.com/stripe/stripe-go/pull/644) Add support for file links <!-- .hark/changes/2018-08-03_brandur_add-support-file.change.md -->

## <a id="38-1-0"></a>38.1.0 - 2018-08-01
* [#643](https://github.com/stripe/stripe-go/pull/643) Bug fix and various code/logging improvements to retry code <!-- .hark/changes/2018-08-01_brandur_bug-fix-various.change.md -->

## <a id="38-0-0"></a>38.0.0 - 2018-07-30
* [#641](https://github.com/stripe/stripe-go/pull/641) Minor breaking changes to correct a few naming inconsistencies: <!-- .hark/changes/2018-07-30_brandur_minor-breaking-changes.change.md -->
  * `IdentityVerificationDetailsCodeScanIdCountryNotSupported` becomes `IdentityVerificationDetailsCodeScanIDCountryNotSupported`
  * `IdentityVerificationDetailsCodeScanIdTypeNotSupported` becomes `IdentityVerificationDetailsCodeScanIDTypeNotSupported`
  * `BitcoinUri` on `BitcoinReceiver` becomes `BitcoinURI`
  * `NetworkId` on `IssuingAuthorization` becomes `NetworkID`

## <a id="37-0-0"></a>37.0.0 - 2018-07-30
This release changes the pinned API version to `2018-07-27`.

* [#640](https://github.com/stripe/stripe-go/pull/640) Add missing field `Created` to `Account` <!-- .hark/changes/2018-07-30_brandur_add-missing-field.change.md -->
* [#637](https://github.com/stripe/stripe-go/pull/637) Add support for Sigma scheduled query runs <!-- .hark/changes/2018-07-30_brandur_add-support-sigma.change.md -->
* [#639](https://github.com/stripe/stripe-go/pull/639) Move to API version `2018-07-27` (breaking) <!-- .hark/changes/2018-07-30_brandur_move-api-version.change.md -->
  * Remove `SKUs` from `Product`
  * Subscription creation and update can no longer take a source
  * Change `PercentOff` on coupon struct and params from integer to float

## <a id="36-3-0"></a>36.3.0 - 2018-07-27
* [#636](https://github.com/stripe/stripe-go/pull/636) Add `RiskScore` to `ChargeOutcome` <!-- .hark/changes/2018-07-27_brandur_add-riskscore-chargeoutcom.change.md -->

## <a id="36-2-0"></a>36.2.0 - 2018-07-26
* [#635](https://github.com/stripe/stripe-go/pull/635) Add support for Stripe Issuing <!-- .hark/changes/2018-07-26_brandur_add-support-stripe.change.md -->

## <a id="36-1-2"></a>36.1.2 - 2018-07-24
* [#633](https://github.com/stripe/stripe-go/pull/633) Fix encoding of list params for bank accounts and cards <!-- .hark/changes/2018-07-24_brandur_fix-encoding-list.change.md -->

## <a id="36-1-1"></a>36.1.1 - 2018-07-17
* [#627](https://github.com/stripe/stripe-go/pull/627) Wire an `http.Client` from `NewBackends` through to backends <!-- .hark/changes/2018-07-17_brandur_wire-http-client.change.md -->

## <a id="36-1-0"></a>36.1.0 - 2018-07-11
* [#624](https://github.com/stripe/stripe-go/pull/624) Add `AutoAdvance` for `Invoice` <!-- .hark/changes/2018-07-11_brandur_add-autoadvance-invoice.change.md -->

## <a id="36-0-0"></a>36.0.0 - 2018-07-09
* [#606](https://github.com/stripe/stripe-go/pull/606) Add support for payment intents <!-- .hark/changes/2018-07-09_brandur_add-support-payment.change.md -->
* [#623](https://github.com/stripe/stripe-go/pull/623) Changed `Payout.Destination` from `string` to `*PayoutDestination` to support expanding (minor breaking change) <!-- .hark/changes/2018-07-09_brandur_changed-payout-destination.change.md -->

## <a id="35-13-0"></a>35.13.0 - 2018-07-06
* [#622](https://github.com/stripe/stripe-go/pull/622) Correct position of `DeclineChargeOn` (it was added accidentally on `LegalEntityParams` when it should have been on `AccountParams`) <!-- .hark/changes/2018-07-06_brandur_correct-position-declinecharg.change.md -->

## <a id="35-12-0"></a>35.12.0 - 2018-07-05
* [#620](https://github.com/stripe/stripe-go/pull/620) Add support for `Quantity` and `UnitAmount` to `InvoiceItemParams` and `Quantity` to `InvoiceItem` <!-- .hark/changes/2018-07-06_brandur_add-support-quantity.change.md -->

## <a id="35-11-0"></a>35.11.0 - 2018-07-05
* [#618](https://github.com/stripe/stripe-go/pull/618) Add support for `DeclineChargeOn` to `Account` and `AccountParams` <!-- .hark/changes/2018-07-05_brandur_add-support-declinecharg.change.md -->

## <a id="35-10-0"></a>35.10.0 - 2018-07-04
* [#616](https://github.com/stripe/stripe-go/pull/616) Adding missing clients to the `API` struct including a `UsageRecords` entry <!-- .hark/changes/2018-07-04_brandur_adding-missing-clients.change.md -->

## <a id="35-9-0"></a>35.9.0 - 2018-07-03
* [#611](https://github.com/stripe/stripe-go/pull/611) Introduce `GetBackendWithConfig` and make logging configurable per backend <!-- .hark/changes/2018-07-03_brandur_introduce-getbackendwi-make.change.md -->

## <a id="35-8-0"></a>35.8.0 - 2018-06-28
* [#607](https://github.com/stripe/stripe-go/pull/607) Add support for `PartnerID` from `stripe.SetAppInfo` <!-- .hark/changes/2018-06-28_brandur_add-support-partnerid.change.md -->

## <a id="35-7-0"></a>35.7.0 - 2018-06-26
* [#604](https://github.com/stripe/stripe-go/pull/604) Add extra parameters `CustomerReference` and `ShippingFromZip` to `ChargeLevel3Params` and `ChargeLevel3` <!-- .hark/changes/2018-06-26_brandur_add-extra-parameters.change.md -->

## <a id="35-6-0"></a>35.6.0 - 2018-06-25
* [#603](https://github.com/stripe/stripe-go/pull/603) Add support for Level III data on charge creation <!-- .hark/changes/2018-06-25_brandur_add-support-level.change.md -->

## <a id="35-5-0"></a>35.5.0 - 2018-06-22
* [#601](https://github.com/stripe/stripe-go/pull/601) Add missing parameters for retrieving an upcoming invoice <!-- .hark/changes/2018-06-22_brandur_add-missing-parameters.change.md -->

## <a id="35-4-0"></a>35.4.0 - 2018-06-21
* [#599](https://github.com/stripe/stripe-go/pull/599) Add `ExchangeRate` to `BalanceTransaction` <!-- .hark/changes/2018-06-21_brandur_add-exchangerate-balancetrans.change.md -->

## <a id="35-3-0"></a>35.3.0 - 2018-06-20
* [#596](https://github.com/stripe/stripe-go/pull/596) Add `Type` to `ProductListParams` so that products can be listed by type <!-- .hark/changes/2018-06-20_brandur_add-type-productlistp.change.md -->

## <a id="35-2-0"></a>35.2.0 - 2018-06-19
* [#595](https://github.com/stripe/stripe-go/pull/595) Add `Product` to `PlanListParams` so that plans can be listed by product <!-- .hark/changes/2018-06-19_brandur_add-product-planlistpara.change.md -->

## <a id="35-1-0"></a>35.1.0 - 2018-06-17
* [#592](https://github.com/stripe/stripe-go/pull/592) Add `Name` field to `Coupon` and `CouponParams` <!-- .hark/changes/2018-06-18_brandur_add-name-field.change.md -->

## <a id="35-0-0"></a>35.0.0 - 2018-06-15
* [#557](https://github.com/stripe/stripe-go/pull/557) Add automatic retries for intermittent errors (enabling using `BackendConfiguration.SetMaxNetworkRetries`) <!-- .hark/changes/2018-06-15_brandur_add-automatic-retries.change.md -->
* [#589](https://github.com/stripe/stripe-go/pull/589) Fix all `Get` methods to support standardized parameter structs + remove some deprecated functions <!-- .hark/changes/2018-06-15_brandur_fix-all-get.change.md -->
  * `IssuerFraudRecordListParams` now uses `*string` for `Charge` (set it using `stripe.String` like elsewhere)
  * `event.Get` now takes `stripe.EventParams` instead of `Params` for consistency
  * The `Get` method for `countryspec`, `exchangerate`, `issuerfraudrecord` now take an extra params struct parameter to be consistent and allow setting a connected account (use `stripe.CountrySpecParams`, `stripe.ExchangeRateParams`, and `IssuerFraudRecordParams`)
  * `charge.MarkFraudulent` and `charge.MarkSafe` have been removed; use `charge.Update` instead
  * `charge.CloseDispute` and `charge.UpdateDispute` have been removed; use `dispute.Update` or `dispute.Close` instead
  * `loginlink.New` now properly passes its params struct into its API call

## <a id="34-3-0"></a>34.3.0 - 2018-06-14
* [#587](https://github.com/stripe/stripe-go/pull/587) Use `net/http` constants instead of string literals for HTTP verbs (this is an internal cleanup and should not affect library behavior) <!-- .hark/changes/2018-06-14_brandur_use-net-http.change.md -->

## <a id="34-2-0"></a>34.2.0 - 2018-06-14
* [#581](https://github.com/stripe/stripe-go/pull/581) Push parameter encoding into `BackendConfiguration.Call` (this is an internal cleanup and should not affect library behavior) <!-- .hark/changes/2018-06-14_brandur_push-parameter-encoding.change.md -->

## <a id="34-1-0"></a>34.1.0 - 2018-06-13
* [#586](https://github.com/stripe/stripe-go/pull/586) Add `AmountPaid`, `AmountRemaining`, `BillingReason` (including new `InvoiceBillingReason` and constants), and `SubscriptionProrationDate` to `Invoice` <!-- .hark/changes/2018-06-13_brandur_add-amountpaid-amountremain.change.md -->

## <a id="34-0-0"></a>34.0.0 - 2018-06-12
* [#585](https://github.com/stripe/stripe-go/pull/585) Remove `File` in favor of `FileUpload`, and consolidating both classes which were already nearly identical except `MIMEType` has been replaced by `Type` (this is technically a breaking change, but quite a small one) <!-- .hark/changes/2018-06-12_brandur_remove-file-favor.change.md -->

## <a id="33-1-0"></a>33.1.0 - 2018-06-12
* [#578](https://github.com/stripe/stripe-go/pull/578) Improve expansion parsing by not discarding unmarshal errors <!-- .hark/changes/2018-06-12_brandur_improve-expansion-parsing.change.md -->

## <a id="33-0-0"></a>33.0.0 - 2018-06-11
* [#583](https://github.com/stripe/stripe-go/pull/583) Add new account constants, rename one, and fix `DueBy` (this is technically a breaking change, but quite a small one) <!-- .hark/changes/2018-06-11_brandur_add-new-account.change.md -->

## <a id="32-4-1"></a>32.4.1 - 2018-06-11
* [#582](https://github.com/stripe/stripe-go/pull/582) Fix unmarshaling of `LegalEntity` (specifically when we have `legal_entity[additional_owners][][verification]`) so that it comes out as a struct <!-- .hark/changes/2018-06-11_brandur_fix-unmarshaling-legalentity.change.md -->

## <a id="32-4-0"></a>32.4.0 - 2018-06-07
* [#577](https://github.com/stripe/stripe-go/pull/577) Add `DocumentBack` to account legal entity identity verification parameters and response <!-- .hark/changes/2018-06-07_brandur_add-documentback-account.change.md -->

## <a id="32-3-0"></a>32.3.0 - 2018-06-07
* [#576](https://github.com/stripe/stripe-go/pull/576) Fix plan transform usage to use `BucketSize` instead of `DivideBy`; note this is technically a breaking API change, but we've released it as a minor because the previous manifestation didn't work <!-- .hark/changes/2018-06-07_brandur_fix-plan-transform.change.md -->

## <a id="32-2-0"></a>32.2.0 - 2018-06-06
* [#573](https://github.com/stripe/stripe-go/pull/573) Add `FormatURLPath` helper to allow safer URL path building <!-- .hark/changes/2018-06-07_brandur_add-formaturlpat-helper.change.md -->
* [#571](https://github.com/stripe/stripe-go/pull/571) Add `HostedInvoiceURL` and `InvoicePDF` to `Invoice` <!-- .hark/changes/2018-06-07_brandur_add-hostedinvoic-invoicepdf.change.md -->

## <a id="32-1-0"></a>32.1.0 - 2018-06-06
* [#572](https://github.com/stripe/stripe-go/pull/572) Add `Active` to plan parameters and response <!-- .hark/changes/2018-06-06_brandur_add-active-plan.change.md -->

## <a id="32-0-1"></a>32.0.1 - 2018-06-06
* [#569](https://github.com/stripe/stripe-go/pull/569) Fix unmarshaling of expanded transaction sources in balance transactions <!-- .hark/changes/2018-06-06_brandur_fix-unmarshaling-expanded.change.md -->

## <a id="32-0-0"></a>32.0.0 - 2018-06-06
* [#544](https://github.com/stripe/stripe-go/pull/544) **MAJOR** changes that make all fields on parameter structs pointers, and rename many fields on parameter and response structs to be consistent with naming in the REST API; we've written [a migration guide with complete details](https://github.com/stripe/stripe-go/blob/master/v32_migration_guide.md) to help with the upgrade <!-- .hark/changes/2018-06-06_brandur_major-changes-make.change.md -->

## <a id="31-0-0"></a>31.0.0 - 2018-06-06
* [#566](https://github.com/stripe/stripe-go/pull/566) Support `DisputeParams` in `dispute.Close` <!-- .hark/changes/2018-06-06_brandur_support-disputeparam-dispute.change.md -->

## <a id="30-8-1"></a>30.8.1 - 2018-05-24
* [#562](https://github.com/stripe/stripe-go/pull/562) Add `go.mod` for vgo support <!-- .hark/changes/2018-05-24_brandur_add-go-mod.change.md -->

## <a id="30-8-0"></a>30.8.0 - 2018-05-22
* [#558](https://github.com/stripe/stripe-go/pull/558) Add `SubscriptionItem` to `InvoiceLine` <!-- .hark/changes/2018-05-22_brandur_add-subscription-invoiceline.change.md -->

## <a id="30-7-0"></a>30.7.0 - 2018-05-09
* [#552](https://github.com/stripe/stripe-go/pull/552) Add support for issuer fraud records <!-- .hark/changes/2018-05-09_brandur_add-support-issuer.change.md -->

## <a id="30-6-1"></a>30.6.1 - 2018-05-04
* [#550](https://github.com/stripe/stripe-go/pull/550) Append standard `Params` as well as card options when encoding `CardParams` <!-- .hark/changes/2018-05-04_brandur_append-standard-params.change.md -->

## <a id="30-6-0"></a>30.6.0 - 2018-04-17
* [#546](https://github.com/stripe/stripe-go/pull/546) Add `SubParams.TrialFromPlan` and `SubItemsParams.ClearUsage` <!-- .hark/changes/2018-04-17_brandur_add-subparams-trialfrompla.change.md -->

## <a id="30-5-0"></a>30.5.0 - 2018-04-09
* [#543](https://github.com/stripe/stripe-go/pull/543) Support listing orders by customer (add `Customer` to `OrderListParams`) <!-- .hark/changes/2018-04-10_brandur_support-listing-orders.change.md -->

## <a id="30-4-0"></a>30.4.0 - 2018-04-06
* [#541](https://github.com/stripe/stripe-go/pull/541) Add `Mandate` on `Source` (and associated mandate structs) <!-- .hark/changes/2018-04-06_brandur_add-mandate-source.change.md -->

## <a id="30-3-0"></a>30.3.0 - 2018-04-02
* [#538](https://github.com/stripe/stripe-go/pull/538) Introduce flexible billing primitives for subscriptions <!-- .hark/changes/2018-04-02_brandur_introduce-flexible-billing.change.md -->

## <a id="30-2-0"></a>30.2.0 - 2018-03-23
* [#535](https://github.com/stripe/stripe-go/pull/535) Add constant for redirect status `not_required` (`RedirectFlowStatusNotRequired`) <!-- .hark/changes/2018-03-23_brandur_add-constant-redirect.change.md -->

## <a id="30-1-0"></a>30.1.0 - 2018-03-17
* [#534](https://github.com/stripe/stripe-go/pull/534) Add `AmountZero` to `InvoiceItemParams` <!-- .hark/changes/2018-03-17_brandur_add-amountzero-invoiceitemp.change.md -->

## <a id="30-0-0"></a>30.0.0 - 2018-03-14
* [#533](https://github.com/stripe/stripe-go/pull/533) Make `DestPayment` under `Transfer` expandable by changing it from a string to a `Charge` <!-- .hark/changes/2018-03-14_brandur_make-destpayment-under.change.md -->

## <a id="29-3-1"></a>29.3.1 - 2018-03-08
* [#530](https://github.com/stripe/stripe-go/pull/530) Fix mixed up types in `CountrySpec.SupportedBankAccountCurrencies` <!-- .hark/changes/2018-03-08_ob_fix-mixed-up.change.md -->

## <a id="29-3-0"></a>29.3.0 - 2018-03-01
* [#527](https://github.com/stripe/stripe-go/pull/527) Add `MaidenName`, `PersonalIDNumber`, `PersonalIDNumberProvided` fields to `Owner` struct <!-- .hark/changes/2018-03-01_brandur_add-maidenname-personalidnu.change.md -->

## <a id="29-2-0"></a>29.2.0 - 2018-02-26
* [#526](https://github.com/stripe/stripe-go/pull/526) Fix ignored `commonParams` when returning an order <!-- .hark/changes/2018-02-26_brandur_fix-ignored-commonparams.change.md -->
* [#525](https://github.com/stripe/stripe-go/pull/525) Support shipping carrier and tracking number in orders <!-- .hark/changes/2018-02-26_brandur_support-shipping-carrier.change.md -->

## <a id="29-1-1"></a>29.1.1 - 2018-02-21
This release changes the pinned API version to `2018-02-06`.

* [#522](https://github.com/stripe/stripe-go/pull/522) Bump API version and fix creating plans with a product <!-- .hark/changes/2018-02-22_brandur_bump-api-version.change.md -->

## <a id="29-1-0"></a>29.1.0 - 2018-02-21
* [#520](https://github.com/stripe/stripe-go/pull/520) Add support for topups <!-- .hark/changes/2018-02-21_brandur_add-support-topups.change.md -->

## <a id="29-0-1"></a>29.0.1 - 2018-02-16
**WARNING:** Please use 29.1.1 instead.

* [#519](https://github.com/stripe/stripe-go/pull/519) Correct the implementation of `PaymentSource.MarshalJSON` to also handle bank account sources <!-- .hark/changes/2018-02-16_brandur_correct-implementati-paymentsourc.change.md -->

## <a id="29-0-0"></a>29.0.0 - 2018-02-14
**WARNING:** Please use 29.1.1 instead.

* [#518](https://github.com/stripe/stripe-go/pull/518) Bump API version to 2018-02-06 and add support for Product & Plan API <!-- .hark/changes/2018-02-15_ob_bump-api-version.change.md -->

## <a id="28-12-0"></a>28.12.0 - 2018-02-09
* [#517](https://github.com/stripe/stripe-go/pull/517) Add `BillingCycleAnchor` to `Sub` and `BillingCycleAnchorUnchanged` to `SubParams` <!-- .hark/changes/2018-02-09_brandur_add-billingcycle-sub.change.md -->

## <a id="28-11-0"></a>28.11.0 - 2018-01-29
* [#516](https://github.com/stripe/stripe-go/pull/516) Add `AmountZero` to `PlanParams` to it's possible to send zero values when creating or updating a plan <!-- .hark/changes/2018-01-29_brandur_add-amountzero-planparams.change.md -->

## <a id="28-10-1"></a>28.10.1 - 2018-01-18
* [#512](https://github.com/stripe/stripe-go/pull/512) Encode empty values found in maps (like `Meta`) <!-- .hark/changes/2018-01-18_brandur_encode-empty-values.change.md -->

## <a id="28-10-0"></a>28.10.0 - 2018-01-09
* [#509](https://github.com/stripe/stripe-go/pull/509) Plumb through additional possible errors when unmarshaling polymorphic types (please test your integrations while upgrading) <!-- .hark/changes/2018-01-09_brandur_plumb-through-additional.change.md -->

## <a id="28-9-0"></a>28.9.0 - 2018-01-08
* [#506](https://github.com/stripe/stripe-go/pull/506) Add support for recursing into slices in `event.GetObjValue` <!-- .hark/changes/2018-01-08_brandur_add-support-recursing.change.md -->

## <a id="28-8-0"></a>28.8.0 - 2017-12-12
* [#500](https://github.com/stripe/stripe-go/pull/500) Support sharing for bank accounts and cards (adds `ID` field to bank account and charge parameters) <!-- .hark/changes/2017-12-13_brandur_support-sharing-bank.change.md -->

## <a id="28-7-0"></a>28.7.0 - 2017-12-05
* [#494](https://github.com/stripe/stripe-go/pull/494) Add `Automatic` to `Payout` struct <!-- .hark/changes/2017-12-05_brandur_add-automatic-payout.change.md -->

## <a id="28-6-1"></a>28.6.1 - 2017-11-02
* [#492](https://github.com/stripe/stripe-go/pull/492) Correct name of user agent header used to send Go version to Stripe's API <!-- .hark/changes/2017-11-02_brandur_correct-name-user.change.md -->

## <a id="28-6-0"></a>28.6.0 - 2017-10-31
* [#491](https://github.com/stripe/stripe-go/pull/491) Support for exchange rates APIs <!-- .hark/changes/2017-10-31_brandur_support-exchange-rates.change.md -->

## <a id="28-5-0"></a>28.5.0 - 2017-10-27
* [#488](https://github.com/stripe/stripe-go/pull/488) Support for listing source transactions <!-- .hark/changes/2017-10-27_brandur_support-listing-source.change.md -->

## <a id="28-4-2"></a>28.4.2 - 2017-10-25
* [#487](https://github.com/stripe/stripe-go/pull/487) Make bank account's `account_holder_name` and `account_holder_type` parameters truly optional <!-- .hark/changes/2017-10-25_brandur_make-bank-account.change.md -->
* [#486](https://github.com/stripe/stripe-go/pull/486) Send the required `object=bank_account` parameter when adding a bank account through an account <!-- .hark/changes/2017-10-25_brandur_send-required-object.change.md -->

## <a id="28-4-1"></a>28.4.1 - 2017-10-24
* [#484](https://github.com/stripe/stripe-go/pull/484) Error early when params not specified for card-related API calls <!-- .hark/changes/2017-10-24_brandur_error-early-params.change.md -->

## <a id="28-4-0"></a>28.4.0 - 2017-10-19
* [#477](https://github.com/stripe/stripe-go/pull/477) Support context on API requests with `Params.Context` and `ListParams.Context` <!-- .hark/changes/2017-10-19_brandur_support-context-api.change.md -->

## <a id="28-3-2"></a>28.3.2 - 2017-10-19
* [#479](https://github.com/stripe/stripe-go/pull/479) Pass token in only one of `external_account` *or* source when appending card <!-- .hark/changes/2017-10-19_brandur_pass-token-only.change.md -->

## <a id="28-3-1"></a>28.3.1 - 2017-10-17
* [#476](https://github.com/stripe/stripe-go/pull/476) Make initializing new backends concurrency-safe <!-- .hark/changes/2017-10-17_brandur_make-initializing-new.change.md -->

## <a id="28-3-0"></a>28.3.0 - 2017-10-10
* [#359](https://github.com/stripe/stripe-go/pull/359) Add support for verify sources (added `Values` on `SourceVerifyParams`) <!-- .hark/changes/2017-10-10_brandur_add-support-verify.change.md -->

## <a id="28-2-0"></a>28.2.0 - 2017-10-09
* [#473](https://github.com/stripe/stripe-go/pull/473) Add support for detaching sources from customers <!-- .hark/changes/2017-10-09_brandur_add-support-detaching.change.md -->
* [#472](https://github.com/stripe/stripe-go/pull/472) Add support for `statement_descriptor` in source objects <!-- .hark/changes/2017-10-09_brandur_add-support-statementdes.change.md -->

## <a id="28-1-0"></a>28.1.0 - 2017-10-05
* [#471](https://github.com/stripe/stripe-go/pull/471) Add support for `RedirectFlow.FailureReason` for sources <!-- .hark/changes/2017-10-05_brandur_add-support-redirectflow.change.md -->

## <a id="28-0-1"></a>28.0.1 - 2017-10-03
* [#470](https://github.com/stripe/stripe-go/pull/470) Fix concurrent race in `form` package's encoding caches <!-- .hark/changes/2017-10-02_brandur_fix-concurrent-race.change.md -->
* [#468](https://github.com/stripe/stripe-go/pull/468) Fix encoding of pointer-based scalars (e.g. `Active *bool` in `Product`) <!-- .hark/changes/2017-10-03_brandur_fix-encoding-pointer.change.md -->

## <a id="28-0-0"></a>28.0.0 - 2017-09-27
* [#467](https://github.com/stripe/stripe-go/pull/467) Change `Product.Get` to include `ProductParams` for request metadata <!-- .hark/changes/2017-09-27_brandur_change-product-get.change.md -->
* [#467](https://github.com/stripe/stripe-go/pull/467) Fix sending extra parameters on product and SKU requests <!-- .hark/changes/2017-09-27_brandur_fix-sending-extra.change.md -->

## <a id="27-0-2"></a>27.0.2 - 2017-09-26
* [#465](https://github.com/stripe/stripe-go/pull/465) Fix encoding of `CVC` parameter in `CardParams` <!-- .hark/changes/2017-09-26_brandur_fix-encoding-cvc.change.md -->

## <a id="27-0-1"></a>27.0.1 - 2017-09-20
* [#461](https://github.com/stripe/stripe-go/pull/461) Fix encoding of `TypeData` under sources <!-- .hark/changes/2017-09-20_brandur_fix-encoding-typedata.change.md -->

## <a id="27-0-0"></a>27.0.0 - 2017-09-19
* [#458](https://github.com/stripe/stripe-go/pull/458) Remove `ChargeParams.Token` (this seems like it was added accidentally) <!-- .hark/changes/2017-09-19_brandur_remove-chargeparams-token.change.md -->

## <a id="26-0-0"></a>26.0.0 - 2017-09-17
* Add `FraudDetails` to `ChargeParams` <!-- .hark/changes/2017-09-17_unknown_add-frauddetails-chargeparams.change.md -->
* Alphabetize all struct fields -- this may result in position-based struct initialization to fail if it was being used <!-- .hark/changes/2017-09-17_unknown_alphabetize-all-struct.change.md -->
* Introduce `form` package so it's no longer necessary to build conditional structures to encode parameters -- this may result in parameters that were set but previously not encoded to now be encoded so **PLEASE TEST CAREFULLY WHEN UPGRADING**! <!-- .hark/changes/2017-09-17_unknown_introduce-form-package.change.md -->
* Remote Displayer interface and Display implementations <!-- .hark/changes/2017-09-17_unknown_remote-displayer-interface.change.md -->
* Remove `FraudReport` from `ChargeParams` (use `FraudDetails` instead) <!-- .hark/changes/2017-09-17_unknown_remove-fraudreport-chargeparams.change.md -->
* Switch to stripe-mock for testing (test suite now runs completely!) <!-- .hark/changes/2017-09-17_unknown_switch-stripe-mock.change.md -->

## <a id="25-2-0"></a>25.2.0 - 2017-09-13
* Add `OnBehalfOf` to charge parameters. <!-- .hark/changes/2017-09-13_unknown_add-onbehalfof-charge.change.md -->
* Add `OnBehalfOf` to subscription parameters. <!-- .hark/changes/2017-09-13_unknown_add-onbehalfof-subscription.change.md -->

## <a id="25-1-0"></a>25.1.0 - 2017-09-06
* Use bearer token authentication for API requests <!-- .hark/changes/2017-09-06_unknown_use-bearer-token.change.md -->

## <a id="25-0-0"></a>25.0.0 - 2017-08-21
* All `Del` methods now take params as second argument (which may be `nil`) <!-- .hark/changes/2017-08-21_unknown_all-del-methods.change.md -->
* Product `Delete` now returns `(*Product, error)` for consistency <!-- .hark/changes/2017-08-21_unknown_product-delete-now.change.md -->
* Product `Delete` has been renamed to `Del` for consistency <!-- .hark/changes/2017-08-21_unknown_product-delete-renamed.change.md -->
* SKU `Delete` now returns `(*SKU, error)` for consistency <!-- .hark/changes/2017-08-21_unknown_sku-delete-now.change.md -->
* SKU `Delete` has been renamed to `Del` for consistency <!-- .hark/changes/2017-08-21_unknown_sku-delete-renamed.change.md -->

## <a id="24-3-0"></a>24.3.0 - 2017-08-08
* Add `FeeZero` to invoice and `TaxPercentZero` to subscription for zeroing values <!-- .hark/changes/2017-08-08_unknown_add-feezero-invoice.change.md -->

## <a id="24-2-0"></a>24.2.0 - 2017-07-25
* Add "range queries" for supported parameters (e.g. `created[gte]=123`) <!-- .hark/changes/2017-07-25_unknown_add-range-queries.change.md -->

## <a id="24-1-0"></a>24.1.0 - 2017-07-17
* Add metadata to subscription items <!-- .hark/changes/2017-07-17_unknown_add-metadata-subscription.change.md -->

## <a id="24-0-0"></a>24.0.0 - 2017-06-27
`Pay` on invoice now takes specific pay parameters

## <a id="23-2-1"></a>23.2.1 - 2017-06-26
* Fix bank account retrieval when using a customer ID <!-- .hark/changes/2017-06-26_unknown_fix-bank-account.change.md -->

## <a id="23-2-0"></a>23.2.0 - 2017-06-26
* Support sharing path while creating a source <!-- .hark/changes/2017-06-26_unknown_support-sharing-path.change.md -->

## <a id="23-1-0"></a>23.1.0 - 2017-06-26
* Add LoginLinks to client list <!-- .hark/changes/2017-06-26_unknown_add-loginlinks-client.change.md -->

## <a id="23-0-0"></a>23.0.0 - 2017-06-23
plan.Del now takes `stripe.PlanParams` as a second argument

## <a id="22-6-0"></a>22.6.0 - 2017-06-19
* Support for ephemeral keys <!-- .hark/changes/2017-06-19_unknown_support-ephemeral-keys.change.md -->

## <a id="22-5-0"></a>22.5.0 - 2017-06-15
* Support for checking webhook signatures <!-- .hark/changes/2017-06-15_unknown_support-checking-webhook.change.md -->

## <a id="22-4-1"></a>22.4.1 - 2017-06-15
* Fix returned type of subscription items list <!-- .hark/changes/2017-06-15_unknown_fix-returned-type.change.md -->
* Note: I meant to release this as 22.3.1, but I'm leaving it as it was released <!-- .hark/changes/2017-06-15_unknown_note-i-meant.change.md -->

## <a id="22-3-0"></a>22.3.0 - 2017-06-14
* Fix parameters for subscription items list <!-- .hark/changes/2017-06-14_unknown_fix-parameters-subscription.change.md -->

## <a id="22-2-0"></a>22.2.0 - 2017-06-13
* Support setting subscription's quantity to zero when getting upcoming invoice <!-- .hark/changes/2017-06-13_unknown_support-setting-subscription.change.md -->
* Support subscription items when getting upcoming invoice <!-- .hark/changes/2017-06-13_unknown_support-subscription-items.change.md -->

## <a id="22-1-1"></a>22.1.1 - 2017-06-12
* Handle `deleted` parameter when updating subscription items in a subscription <!-- .hark/changes/2017-06-12_unknown_handle-deleted-parameter.change.md -->

## <a id="22-1-0"></a>22.1.0 - 2017-05-25
* Change `Logger` to a `log.Logger`-like interface so other loggers are usable <!-- .hark/changes/2017-05-25_unknown_change-logger-log.change.md -->

## <a id="22-0-0"></a>22.0.0 - 2017-05-25
This release changes the pinned API version to `2017-05-25`.

* Add support for login links <!-- .hark/changes/2017-05-25_unknown_add-support-login.change.md -->
* Add support for new `Type` for accounts <!-- .hark/changes/2017-05-25_unknown_add-support-new.change.md -->
* Make `Event` `Request` (renamed from `Req`) a struct with a new idempotency key <!-- .hark/changes/2017-05-25_unknown_make-event-request.change.md -->
* Rename `Event` `UserID` to `Account` <!-- .hark/changes/2017-05-25_unknown_rename-event-userid.change.md -->

## <a id="21-5-1"></a>21.5.1 - 2017-05-23
* Fix plan update so `TrialPeriod` parameter is sent <!-- .hark/changes/2017-05-23_unknown_fix-plan-update.change.md -->

## <a id="21-5-0"></a>21.5.0 - 2017-05-15
* Implement `Get` for `RequestValues` <!-- .hark/changes/2017-05-15_unknown_implement-get-requestvalue.change.md -->

## <a id="21-4-1"></a>21.4.1 - 2017-05-11
* Pass extra parameters to API calls on bank account deletion <!-- .hark/changes/2017-05-11_unknown_pass-extra-parameters.change.md -->

## <a id="21-4-0"></a>21.4.0 - 2017-05-04
* Add `Billing` and `DueDate` filters to invoice listing <!-- .hark/changes/2017-05-04_unknown_add-billing-duedate.change.md -->
* Add `Billing` filter to subscription listing <!-- .hark/changes/2017-05-04_unknown_add-billing-filter.change.md -->

## <a id="21-3-0"></a>21.3.0 - 2017-05-02
* Add `DetailsCode` to `IdentityVerification` <!-- .hark/changes/2017-05-02_unknown_add-detailscode-identityveri.change.md -->

## <a id="21-2-0"></a>21.2.0 - 2017-04-19
* Add `stripe.SetAppInfo` for plugin authors to register app information <!-- .hark/changes/2017-04-19_unknown_add-stripe-setappinfo.change.md -->
* Send user agent information with `X-Stripe-Client-User-Agent` <!-- .hark/changes/2017-04-19_unknown_send-user-agent.change.md -->

## <a id="21-1-0"></a>21.1.0 - 2017-04-12
* Allow coupon to be specified when creating orders <!-- .hark/changes/2017-04-12_unknown_allow-coupon-specified.change.md -->
* No longer require that items have descriptions when creating orders <!-- .hark/changes/2017-04-12_unknown_longer-require-items.change.md -->

## <a id="21-0-0"></a>21.0.0 - 2017-04-07
* Balances are now retrieved by payout instead of by transfer <!-- .hark/changes/2017-04-07_unknown_balances-now-retrieved.change.md -->

## <a id="20-0-0"></a>20.0.0 - 2017-04-06
* Add support for payouts and recipient transfers <!-- .hark/changes/2017-04-06_unknown_add-support-payouts.change.md -->
* Bump API version to 2017-04-06: https://docs.stripe.com/changelog/2017-04-06 <!-- .hark/changes/2017-04-06_unknown_bump-api-version.change.md -->
* Change the transfer resource to support its new format <!-- .hark/changes/2017-04-06_unknown_change-transfer-resource.change.md -->
* Deprecate recipient creation <!-- .hark/changes/2017-04-06_unknown_deprecate-recipient-creation.change.md -->
* Disputes under charges are now expandable and collapsed by default <!-- .hark/changes/2017-04-06_unknown_disputes-under-charges.change.md -->
* Rules under charge outcomes are now expandable and collapsed by default <!-- .hark/changes/2017-04-06_unknown_rules-under-charge.change.md -->

## <a id="19-17-0"></a>19.17.0 - 2017-04-06
This release changes the pinned API version to `2017-04-06`.

* Please see 20.0.0 (bad release) <!-- .hark/changes/2017-04-06_unknown_please-see-20.change.md -->

## <a id="19-16-0"></a>19.16.0 - 2017-03-23
* Allow the ID of an identity document to be passed into an account owner update <!-- .hark/changes/2017-03-23_unknown_allow-id-identity.change.md -->

## <a id="19-15-0"></a>19.15.0 - 2017-03-22
* Add `ShippingCarrier` to dispute evidence <!-- .hark/changes/2017-03-22_unknown_add-shippingcarr-dispute.change.md -->

## <a id="19-14-0"></a>19.14.0 - 2017-03-20
* Add `Period`, `Plan`, and `Quantity` to `InvoiceItem` <!-- .hark/changes/2017-03-20_unknown_add-period-plan.change.md -->

## <a id="19-13-0"></a>19.13.0 - 2017-03-20
* Add `AdditionalOwnersEmpty` to allow additional owners to be unset <!-- .hark/changes/2017-03-20_unknown_add-additionalow-allow.change.md -->

## <a id="19-12-0"></a>19.12.0 - 2017-03-17
* Add new form of file upload using `io.FileReader` and filename <!-- .hark/changes/2017-03-17_unknown_add-new-form.change.md -->

## <a id="19-11-0"></a>19.11.0 - 2017-03-13
* Add `Token` to `SourceObjectParams` <!-- .hark/changes/2017-03-13_unknown_add-token-sourceobject.change.md -->

## <a id="19-10-0"></a>19.10.0 - 2017-03-13
* Add `CouponEmpty` (allowing a coupon to be cleared) to customer parameters <!-- .hark/changes/2017-03-13_unknown_add-couponempty-allowing.change.md -->
* Add `CouponEmpty` (allowing a coupon to be cleared) to subscription parameters <!-- .hark/changes/2017-03-13_unknown_add-couponempty-allowing2.change.md -->

## <a id="19-9-0"></a>19.9.0 - 2017-03-08
* Add missing value "all" to subscription statuses <!-- .hark/changes/2017-03-08_unknown_add-missing-value.change.md -->

## <a id="19-8-0"></a>19.8.0 - 2017-03-02
* Add subscription items client to main `client.API` struct <!-- .hark/changes/2017-03-02_unknown_add-subscription-items.change.md -->

## <a id="19-7-0"></a>19.7.0 - 2017-03-01
* Add `Statement` (statement descriptor) to `CaptureParams` <!-- .hark/changes/2017-03-01_unknown_add-statement-statement.change.md -->

## <a id="19-6-0"></a>19.6.0 - 2017-02-22
* Add new parameters for invoices and subscriptions <!-- .hark/changes/2017-02-22_unknown_add-new-parameters.change.md -->

## <a id="19-5-0"></a>19.5.0 - 2017-02-13
* Add new rich `Destination` type to `ChargeParams` <!-- .hark/changes/2017-02-13_unknown_add-new-rich.change.md -->

## <a id="19-4-0"></a>19.4.0 - 2017-02-03
* Support Connect account as payment source <!-- .hark/changes/2017-02-03_unknown_support-connect-account.change.md -->

## <a id="19-3-0"></a>19.3.0 - 2017-02-02
* Add transfer group to charges and transfers <!-- .hark/changes/2017-02-02_unknown_add-transfer-group.change.md -->

## <a id="19-2-0"></a>19.2.0 - 2017-01-23
* Add `Rule` to `ChargeOutcome` <!-- .hark/changes/2017-01-23_unknown_add-rule-chargeoutcom.change.md -->

## <a id="19-1-0"></a>19.1.0 - 2017-01-18
* Add support for updating sources <!-- .hark/changes/2017-01-18_unknown_add-support-updating.change.md -->

## <a id="19-0-2"></a>19.0.2 - 2017-01-04
* Fix subscription `trial_period_days` to be populated by the right value <!-- .hark/changes/2017-01-04_unknown_fix-subscription-trialperiodd.change.md -->

## <a id="19-0-1"></a>19.0.1 - 2016-12-08
* Include verification document details when persisting `LegalEntity` <!-- .hark/changes/2016-12-08_unknown_include-verification-document.change.md -->

## <a id="19-0-0"></a>19.0.0 - 2016-12-07
* Remote `SubProrationDateNow` field from `InvoiceParams` <!-- .hark/changes/2016-12-07_unknown_remote-subproration-field.change.md -->

## <a id="18-14-1"></a>18.14.1 - 2016-12-05
* Truncate `tax_percent` at four decimals (e.g. 3.9750%) instead of two <!-- .hark/changes/2016-12-05_unknown_truncate-taxpercent-four.change.md -->

## <a id="18-14-0"></a>18.14.0 - 2016-11-23
* Add retrieve method for 3-D Secure resources <!-- .hark/changes/2016-11-23_unknown_add-retrieve-method.change.md -->

## <a id="18-13-0"></a>18.13.0 - 2016-11-15
* Add `PaymentSource` to `API` <!-- .hark/changes/2016-11-15_unknown_add-paymentsourc-api.change.md -->

## <a id="18-12-0"></a>18.12.0 - 2016-11-14
* Allow bank accounts to be created as a customer source <!-- .hark/changes/2016-11-14_unknown_allow-bank-accounts.change.md -->

## <a id="18-11-0"></a>18.11.0 - 2016-11-14
* Add `TrialPeriodEnd` to `SubParams` <!-- .hark/changes/2016-11-14_unknown_add-trialperiode-subparams.change.md -->

## <a id="18-10-0"></a>18.10.0 - 2016-11-09
* Add `StatusTransitions` to `Order` <!-- .hark/changes/2016-11-09_unknown_add-statustransi-order.change.md -->

## <a id="18-9-0"></a>18.9.0 - 2016-11-04
* Add `Application` to `Charge` <!-- .hark/changes/2016-11-04_unknown_add-application-charge.change.md -->

## <a id="18-8-0"></a>18.8.0 - 2016-10-24
* Add `Review` to `Charge` for the charge reviews <!-- .hark/changes/2016-10-24_unknown_add-review-charge.change.md -->

## <a id="18-7-0"></a>18.7.0 - 2016-10-18
* Add `RiskLevel` to `ChargeOutcome` <!-- .hark/changes/2016-10-18_unknown_add-risklevel-chargeoutcom.change.md -->

## <a id="18-6-0"></a>18.6.0 - 2016-10-18
* Support for 403 status codes (permission denied) <!-- .hark/changes/2016-10-18_unknown_support-403-status.change.md -->

## <a id="18-5-0"></a>18.5.0 - 2016-10-18
* Add `Status` to `SubListParams` to allow filtering subscriptions by status <!-- .hark/changes/2016-10-18_unknown_add-status-sublistparam.change.md -->

## <a id="18-4-0"></a>18.4.0 - 2016-10-14
* Add `HasEvidence` and `PastDue` to `EvidenceDetails` <!-- .hark/changes/2016-10-14_unknown_add-hasevidence-pastdue.change.md -->

## <a id="18-3-0"></a>18.3.0 - 2016-10-10
* Add `NoDiscountable` to `InvoiceItemParams` <!-- .hark/changes/2016-10-10_unknown_add-nodiscountab-invoiceitemp.change.md -->

## <a id="18-2-0"></a>18.2.0 - 2016-10-10
* Add `BusinessLogo` to `Account` <!-- .hark/changes/2016-10-10_unknown_add-businesslogo-account.change.md -->
* Add `DestPayment` to `Transfer` <!-- .hark/changes/2016-10-10_unknown_add-destpayment-transfer.change.md -->
* Add `ReceiptNumber` to `Charge` <!-- .hark/changes/2016-10-10_unknown_add-receiptnumbe-charge.change.md -->

## <a id="18-1-0"></a>18.1.0 - 2016-10-04
* Support for Apple Pay domains <!-- .hark/changes/2016-10-04_unknown_support-apple-pay.change.md -->

## <a id="18-0-0"></a>18.0.0 - 2016-10-03
* Change `Charge` on `Resource` to be expandable (now a struct instead of string) <!-- .hark/changes/2016-10-03_unknown_change-charge-resource.change.md -->
* Correct `SourceTx` on `Transfer` to be a `SourceTransaction` <!-- .hark/changes/2016-10-03_unknown_correct-sourcetx-transfer.change.md -->
* Support for subscription items <!-- .hark/changes/2016-10-03_unknown_support-subscription-items.change.md -->

## <a id="17-5-0"></a>17.5.0 - 2016-09-22
* Support customer-related operations for bank accounts <!-- .hark/changes/2016-09-22_unknown_support-customer-related.change.md -->

## <a id="17-4-2"></a>17.4.2 - 2016-09-19
* Fix but where some parameters were not being included on order update <!-- .hark/changes/2016-09-19_unknown_fix-where-some.change.md -->

## <a id="17-4-1"></a>17.4.1 - 2016-09-15
* Fix bug that required a date of birth to be included on account update <!-- .hark/changes/2016-09-15_unknown_fix-bug-required.change.md -->

## <a id="17-4-0"></a>17.4.0 - 2016-09-13
* Add missing Kana and Kanji address and name fields to account's legal entity <!-- .hark/changes/2016-09-13_unknown_add-missing-kana.change.md -->
* Add `ReceiptNumber` and `Status` to `Refund` <!-- .hark/changes/2016-09-13_unknown_add-receiptnumbe-status.change.md -->

## <a id="17-3-0"></a>17.3.0 - 2016-09-07
* Add support for sources endpoint <!-- .hark/changes/2016-09-07_unknown_add-support-sources.change.md -->

## <a id="17-2-0"></a>17.2.0 - 2016-08-29
* Add order returns to `API` <!-- .hark/changes/2016-08-29_unknown_add-order-returns.change.md -->

## <a id="17-1-0"></a>17.1.0 - 2016-08-22
* Add `DeactiveOn` to `Product` <!-- .hark/changes/2016-08-22_unknown_add-deactiveon-product.change.md -->

## <a id="17-0-0"></a>17.0.0 - 2016-08-18
* Allow expansion of destination on transfers <!-- .hark/changes/2016-08-18_unknown_allow-expansion-destination.change.md -->
* Allow expansion of sources on balance transactions <!-- .hark/changes/2016-08-18_unknown_allow-expansion-sources.change.md -->

## <a id="16-8-0"></a>16.8.0 - 2016-08-17
* Add `OriginatingTransaction` to `Fee` <!-- .hark/changes/2016-08-17_unknown_add-originatingt-fee.change.md -->

## <a id="16-7-1"></a>16.7.1 - 2016-08-17
* Allow params to be nil when retrieving a refund <!-- .hark/changes/2016-08-17_unknown_allow-params-nil.change.md -->

## <a id="16-7-0"></a>16.7.0 - 2016-08-11
* Add support for 3-D Secure <!-- .hark/changes/2016-08-11_unknown_add-support-3.change.md -->

## <a id="16-6-0"></a>16.6.0 - 2016-08-09
* Add `ReceiptNumber` to `Invoice` <!-- .hark/changes/2016-08-09_unknown_add-receiptnumbe-invoice.change.md -->

## <a id="16-5-0"></a>16.5.0 - 2016-08-08
* Add `Meta` to `Account` <!-- .hark/changes/2016-08-08_unknown_add-meta-account.change.md -->

## <a id="16-4-0"></a>16.4.0 - 2016-08-05
* Add `MigratedTo` to `Recipient` <!-- .hark/changes/2016-08-05_unknown_add-migratedto-recipient.change.md -->
* Allow the migration of recipients to accounts <!-- .hark/changes/2016-08-05_unknown_allow-migration-recipients.change.md -->

## <a id="16-3-1"></a>16.3.1 - 2016-07-25
* URL-escape the IDs of coupons and plans when making API requests <!-- .hark/changes/2016-07-25_unknown_url-escape-ids.change.md -->

## <a id="16-3-0"></a>16.3.0 - 2016-07-19
* Add `NoClosed` to `InvoiceParams` to allow an invoice to be reopened <!-- .hark/changes/2016-07-19_unknown_add-noclosed-invoiceparam.change.md -->

## <a id="16-2-1"></a>16.2.1 - 2016-07-11
* Consider `SubParams.QuantityZero` when updating a subscription <!-- .hark/changes/2016-07-11_unknown_consider-subparams-quantityzero.change.md -->

## <a id="16-2-0"></a>16.2.0 - 2016-07-07
This release changes the pinned API version to `2016-07-06`.

* Upgrade API version to 2016-07-06 <!-- .hark/changes/2016-07-07_unknown_upgrade-api-version.change.md -->

## <a id="16-1-0"></a>16.1.0 - 2016-07-07
* Add `Returns` field to `Order` <!-- .hark/changes/2016-07-07_unknown_add-returns-field.change.md -->

## <a id="16-0-0"></a>16.0.0 - 2016-06-30
* Remove `Name` field on `SKU`; it's not actually supported <!-- .hark/changes/2016-06-30_unknown_remove-name-field.change.md -->
* Support updating `Product` on `SKU` <!-- .hark/changes/2016-06-30_unknown_support-updating-product.change.md -->

## <a id="15-6-0"></a>15.6.0 - 2016-06-24
* Allow product and SKU attributes to be updated <!-- .hark/changes/2016-06-24_unknown_allow-product-sku.change.md -->

## <a id="15-5-0"></a>15.5.0 - 2016-06-24
* Add `TaxPercent` and `TaxPercentZero` to `CustomerParams` <!-- .hark/changes/2016-06-24_unknown_add-taxpercent-taxpercentze.change.md -->

## <a id="15-4-0"></a>15.4.0 - 2016-06-20
* Add `TokenizationMethod` to `Card` struct <!-- .hark/changes/2016-06-20_unknown_add-tokenization-card.change.md -->

## <a id="15-3-0"></a>15.3.0 - 2016-06-15
* Add `BalanceZero` to `CustomerParams` so that balance can be zeroed out <!-- .hark/changes/2016-06-15_unknown_add-balancezero-customerpara.change.md -->

## <a id="15-2-0"></a>15.2.0 - 2016-06-03
* Add `ToValues` to `RequestValues` struct <!-- .hark/changes/2016-06-03_unknown_add-tovalues-requestvalue.change.md -->

## <a id="15-1-0"></a>15.1.0 - 2016-05-26
* Add `BusinessVatID` to customer creation parameters <!-- .hark/changes/2016-05-26_unknown_add-businessvati-customer.change.md -->

## <a id="15-0-0"></a>15.0.0 - 2016-05-24
* Fix handling of nested objects in arrays in request parameters <!-- .hark/changes/2016-05-24_unknown_fix-handling-nested.change.md -->

## <a id="14-4-0"></a>14.4.0 - 2016-05-24
* Add granular error types in new `Err` field on `stripe.Error` <!-- .hark/changes/2016-05-24_unknown_add-granular-error.change.md -->

## <a id="14-3-0"></a>14.3.0 - 2016-05-20
* Allow Relay orders to be returned and add associated types <!-- .hark/changes/2016-05-20_unknown_allow-relay-orders.change.md -->

## <a id="14-2-3"></a>14.2.3 - 2016-05-20
* When creating a bank account token, only send routing number if it's been set <!-- .hark/changes/2016-05-20_unknown_creating-bank-account-token.change.md -->

## <a id="14-2-2"></a>14.2.2 - 2016-05-17
* When creating a bank account, only send routing number if it's been set <!-- .hark/changes/2016-05-17_unknown_creating-bank-account.change.md -->

## <a id="14-2-1"></a>14.2.1 - 2016-05-17
* Add missing SKU clinet to client API type <!-- .hark/changes/2016-05-17_unknown_add-missing-sku.change.md -->

## <a id="14-2-0"></a>14.2.0 - 2016-05-11
* Add `Reversed` and `AmountReversed` fields to `Transfer` <!-- .hark/changes/2016-05-11_unknown_add-reversed-amountrevers.change.md -->

## <a id="14-1-0"></a>14.1.0 - 2016-05-05
* Allow `default_for_currency` to be set when creating a card <!-- .hark/changes/2016-05-05_unknown_allow-defaultforcu-set.change.md -->

## <a id="14-0-0"></a>14.0.0 - 2016-05-04
* Change the signature for `sub.Delete`. The customer ID is no longer required. <!-- .hark/changes/2016-05-04_unknown_change-signature-sub.change.md -->

## <a id="13-12-0"></a>13.12.0 - 2016-04-28
* Add `Currency` to `Card` <!-- .hark/changes/2016-04-28_unknown_add-currency-card.change.md -->

## <a id="13-11-1"></a>13.11.1 - 2016-04-22
* Fix bug where new external accounts could not be marked default from token <!-- .hark/changes/2016-04-22_unknown_fix-bug-where.change.md -->

## <a id="13-11-0"></a>13.11.0 - 2016-04-21
* Expose a number of list types that were previously internal (full list below) <!-- .hark/changes/2016-04-21_unknown_expose-number-list.change.md -->
* Expose `stripe.AccountList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-accountlist.change.md -->
* Expose `stripe.BitcoinReceiverList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-bitcoinrecei.change.md -->
* Expose `stripe.ChargeList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-chargelist.change.md -->
* Expose `stripe.CountrySpecList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-countryspecl.change.md -->
* Expose `stripe.CouponList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-couponlist.change.md -->
* Expose `stripe.CustomerList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-customerlist.change.md -->
* Expose `stripe.DisputeList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-disputelist.change.md -->
* Expose `stripe.EventList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-eventlist.change.md -->
* Expose `stripe.FeeList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-feelist.change.md -->
* Expose `stripe.FileUploadList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-fileuploadli.change.md -->
* Expose `stripe.InvoiceList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-invoicelist.change.md -->
* Expose `stripe.OrderList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-orderlist.change.md -->
* Expose `stripe.ProductList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-productlist.change.md -->
* Expose `stripe.RecipientList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-recipientlis.change.md -->
* Expose `stripe.TransactionList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-transactionl.change.md -->
* Expose `stripe.TransferList` <!-- .hark/changes/2016-04-21_unknown_expose-stripe-transferlist.change.md -->
* Switch to use of `stripe.BitcoinTransactionList` <!-- .hark/changes/2016-04-21_unknown_switch-use-stripe.change.md -->
* Switch to use of `stripe.SKUList` <!-- .hark/changes/2016-04-21_unknown_switch-use-stripe2.change.md -->

## <a id="13-10-1"></a>13.10.1 - 2016-04-20
* Add support for `TaxPercentZero` to invoice and subscription updates <!-- .hark/changes/2016-04-20_unknown_add-support-taxpercentze.change.md -->

## <a id="13-10-0"></a>13.10.0 - 2016-04-19
* Expose `stripe.PlanList` (previously an internal type) <!-- .hark/changes/2016-04-19_unknown_expose-stripe-planlist.change.md -->

## <a id="13-9-0"></a>13.9.0 - 2016-04-18
* Add `TaxPercentZero` struct to `InvoiceParams` <!-- .hark/changes/2016-04-18_unknown_add-taxpercentze-struct.change.md -->
* Add `TaxPercentZero` to `SubParams` <!-- .hark/changes/2016-04-18_unknown_add-taxpercentze-subparams.change.md -->

## <a id="13-8-0"></a>13.8.0 - 2016-04-12
* Add `Outcome` struct to `Charge` <!-- .hark/changes/2016-04-12_unknown_add-outcome-struct.change.md -->

## <a id="13-7-0"></a>13.7.0 - 2016-04-06
* Add `Description`, `IIN`, and `Issuer` to `Card` <!-- .hark/changes/2016-04-06_unknown_add-description-iin.change.md -->

## <a id="13-6-0"></a>13.6.0 - 2016-04-05
* Add `SourceType` (and associated constants) to `Transfer` <!-- .hark/changes/2016-04-05_unknown_add-sourcetype-associated.change.md -->

## <a id="13-5-0"></a>13.5.0 - 2016-03-29
* Add `Meta` (metadata) to `BankAccount` <!-- .hark/changes/2016-03-29_unknown_add-meta-metadata.change.md -->

## <a id="13-4-0"></a>13.4.0 - 2016-03-29
* Add `Meta` (metadata) to `Card` <!-- .hark/changes/2016-03-29_unknown_add-meta-metadata2.change.md -->

## <a id="13-3-0"></a>13.3.0 - 2016-03-29
* Add `DefaultCurrency` to `CountrySpec` <!-- .hark/changes/2016-03-29_unknown_add-defaultcurre-countryspec.change.md -->

## <a id="13-2-0"></a>13.2.0 - 2016-03-18
* Add `SourceTransfer` to `Charge` <!-- .hark/changes/2016-03-18_unknown_add-sourcetransf-charge.change.md -->
* Add `SourceTx` to `Transfer` <!-- .hark/changes/2016-03-18_unknown_add-sourcetx-transfer.change.md -->

## <a id="13-1-0"></a>13.1.0 - 2016-03-15
* Add `Reject` on `Account` to support the new API feature <!-- .hark/changes/2016-03-15_unknown_add-reject-account.change.md -->

## <a id="13-0-0"></a>13.0.0 - 2016-03-15
This release changes the pinned API version to `2016-03-07`.

* Remove `Account.BankAccounts` in favor of `ExternalAccounts` <!-- .hark/changes/2016-03-15_unknown_remove-account-bankaccounts.change.md -->
* Remove `Account.Currencies` in favor of `CountrySpec` <!-- .hark/changes/2016-03-15_unknown_remove-account-currencies.change.md -->
* Upgrade API version to 2016-03-07 <!-- .hark/changes/2016-03-15_unknown_upgrade-api-version.change.md -->

## <a id="12-1-0"></a>12.1.0 - 2016-03-04
* Add `ListParams.StripeAccount` for making list calls on behalf of connected accounts <!-- .hark/changes/2016-03-04_unknown_add-listparams-stripeaccoun.change.md -->
* Add `Params.StripeAccount` for symmetry with `ListParams.StripeAccount` <!-- .hark/changes/2016-03-04_unknown_add-params-stripeaccoun.change.md -->
* Deprecate `Params.Account` in favor of `Params.StripeAccount` <!-- .hark/changes/2016-03-04_unknown_deprecate-params-account.change.md -->

## <a id="12-0-0"></a>12.0.0 - 2016-03-02
* Add support for fetching events for managed accounts (`event.Get` now takes `Params`) <!-- .hark/changes/2016-03-02_unknown_add-support-fetching.change.md -->

## <a id="11-5-0"></a>11.5.0 - 2016-02-26
* Allow a `PII.PersonalIDNumber` number to be used to create a token <!-- .hark/changes/2016-02-26_unknown_allow-pii-personalidnu.change.md -->

## <a id="11-4-0"></a>11.4.0 - 2016-02-24
* Add missing subscription fields to `InvoiceParams` for use with `invoice.GetNext` <!-- .hark/changes/2016-02-24_unknown_add-missing-subscription.change.md -->

## <a id="11-3-0"></a>11.3.0 - 2016-02-19
* Add `AccountHolderName` and `AccountHolderType` to bank accounts <!-- .hark/changes/2016-02-19_unknown_add-accountholde-accountholde.change.md -->

## <a id="11-2-0"></a>11.2.0 - 2016-02-11
* Add `SSNProvided`, `PersonalIDProvided` and `BusinessTaxIDProvided` to `LegalEntity` <!-- .hark/changes/2016-02-11_unknown_add-ssnprovided-personalidpr.change.md -->
* Add support for `CountrySpec` <!-- .hark/changes/2016-02-11_unknown_add-support-countryspec.change.md -->

## <a id="11-1-2"></a>11.1.2 - 2016-02-02
* Fix card update method to correctly take expiration date <!-- .hark/changes/2016-02-02_unknown_fix-card-update.change.md -->

## <a id="11-1-1"></a>11.1.1 - 2016-02-01
* Fix recipient update so that it can take a bank token (like create) <!-- .hark/changes/2016-02-01_unknown_fix-recipient-update.change.md -->

## <a id="11-1-0"></a>11.1.0 - 2016-01-25

## <a id="11-0-1"></a>11.0.1 - 2016-01-11
* Add missing field `country` to shipping details of `Charge` and `Customer` <!-- .hark/changes/2016-01-11_unknown_add-missing-field-shipping-country.change.md -->

## <a id="11-0-0"></a>11.0.0 - 2016-01-07
* Add missing field `Default` to `BankAccount` <!-- .hark/changes/2016-01-07_unknown_add-missing-field-bankaccount-default.change.md -->
* Add `OrderParams` parameter to `Order` retrieval <!-- .hark/changes/2016-01-07_unknown_add-orderparams-parameter.change.md -->
* Fix parameter bug when creating a new `Order` <!-- .hark/changes/2016-01-07_unknown_fix-parameter-bug.change.md -->
* Support special value of 'now' for trial end when updating subscriptions <!-- .hark/changes/2016-01-07_unknown_support-special-value.change.md -->

## <a id="10-3-0"></a>10.3.0 - 2015-12-10
* Allow an account to be referenced when creating a card <!-- .hark/changes/2015-12-10_unknown_allow-account-referenced.change.md -->

## <a id="10-2-0"></a>10.2.0 - 2015-12-04
* Add `Update` function on `Coupon` client so that metadata can be set <!-- .hark/changes/2015-12-04_unknown_add-update-function.change.md -->

## <a id="10-1-0"></a>10.1.0 - 2015-12-01
* Add a verification routine for external accounts <!-- .hark/changes/2015-12-01_unknown_add-verification-routine.change.md -->

## <a id="10-0-0"></a>10.0.0 - 2015-11-30
* Fix bug where country parameter wasn't included for some account creation <!-- .hark/changes/2015-11-30_unknown_fix-bug-where.change.md -->
* Return models along with `error` when deleting resources with `Del` <!-- .hark/changes/2015-11-30_unknown_return-models-along.change.md -->

## <a id="9-0-0"></a>9.0.0 - 2015-11-13
* Return model (`Sub`) when cancelling a subscription (`sub.Cancel`) <!-- .hark/changes/2015-11-13_unknown_return-model-sub.change.md -->

## <a id="8-0-0"></a>8.0.0 - 2015-08-17
* Add ability to list and retrieve refunds without a Charge <!-- .hark/changes/2015-08-17_unknown_add-ability-list-refunds.change.md -->

## <a id="7-0-0"></a>7.0.0 - 2015-08-03
* Add ability to list and retrieve disputes <!-- .hark/changes/2015-08-03_unknown_add-ability-list-disputes.change.md -->

## <a id="6-8-0"></a>6.8.0 - 2015-07-29
* Add ability to delete an account <!-- .hark/changes/2015-07-29_unknown_add-ability-delete.change.md -->

## <a id="6-7-1"></a>6.7.1 - 2015-07-17
* Bug fixes <!-- .hark/changes/2015-07-17_unknown_bug-fixes.change.md -->

## <a id="6-7-0"></a>6.7.0 - 2015-07-16
This release changes the pinned API version to `2015-07-13`.

* Expand logging object <!-- .hark/changes/2015-07-16_unknown_expand-logging-object.change.md -->
* Move proration date to subscription update <!-- .hark/changes/2015-07-16_unknown_move-proration-date.change.md -->
* Send country when creating/updating account <!-- .hark/changes/2015-07-16_unknown_send-country-creating.change.md -->

## <a id="6-6-0"></a>6.6.0 - 2015-07-06
* Add request ID to errors <!-- .hark/changes/2015-07-06_unknown_add-request-id.change.md -->

## <a id="6-5-0"></a>6.5.0 - 2015-07-06
* Add destination, application fee, transfer to Charge struct <!-- .hark/changes/2015-07-06_unknown_add-destination-application.change.md -->
* Add missing fields to invoice line item <!-- .hark/changes/2015-07-06_unknown_add-missing-fields.change.md -->
* Rename deprecated customer param value <!-- .hark/changes/2015-07-06_unknown_rename-deprecated-customer.change.md -->
* Update bank account creation API <!-- .hark/changes/2015-07-06_unknown_update-bank-account.change.md -->

## <a id="6-4-2"></a>6.4.2 - 2015-06-23
* Add BusinessUrl, BusinessUrl, BusinessPrimaryColor, SupportEmail, and <!-- .hark/changes/2015-06-23_unknown_add-businessurl-businessurl.change.md -->
* SupportUrl to Account. <!-- .hark/changes/2015-06-23_unknown_supporturl-account.change.md -->

## <a id="6-4-1"></a>6.4.1 - 2015-06-16
* Change card.dynamic_last_four to card.dynamic_last4 <!-- .hark/changes/2015-06-16_unknown_change-card-dynamiclastf.change.md -->

## <a id="6-4-0"></a>6.4.0 - 2015-05-28
* Rename customer.default_card -> default_source <!-- .hark/changes/2015-05-28_unknown_rename-customer-defaultcard.change.md -->

## <a id="6-3-0"></a>6.3.0 - 2015-05-19
This release changes the pinned API version to `2015-04-07`.

* Add shipping address to charges <!-- .hark/changes/2015-05-19_unknown_add-shipping-address.change.md -->
* Bug fixes <!-- .hark/changes/2015-05-19_unknown_bug-fixes.change.md -->
* Bump API version to most recent one <!-- .hark/changes/2015-05-19_unknown_bump-api-version.change.md -->
* Expose account.tos_acceptance <!-- .hark/changes/2015-05-19_unknown_expose-account-tosacceptanc.change.md -->
* Expose card.dynamic_last_four <!-- .hark/changes/2015-05-19_unknown_expose-card-dynamiclastf.change.md -->

## <a id="6-2-0"></a>6.2.0 - 2015-04-09
* Add Extra to parameters <!-- .hark/changes/2015-04-09_unknown_add-extra-parameters.change.md -->
* Bug fixes <!-- .hark/changes/2015-04-09_unknown_bug-fixes.change.md -->

## <a id="6-1-0"></a>6.1.0 - 2015-03-17
* Add TaxPercent for subscriptions <!-- .hark/changes/2015-03-17_unknown_add-taxpercent-subscription.change.md -->
* Event bug fixes <!-- .hark/changes/2015-03-17_unknown_event-bug-fixes.change.md -->

## <a id="6-0-0"></a>6.0.0 - 2015-03-17
* Add /accounts/bank_accounts endpoint <!-- .hark/changes/2015-03-17_unknown_add-accounts-bankaccounts.change.md -->
* Add more operations for /accounts endpoint <!-- .hark/changes/2015-03-17_unknown_add-more-operations.change.md -->
* Add support for Stripe-Account header <!-- .hark/changes/2015-03-17_unknown_add-support-stripe.change.md -->
* Add /transfers/reversals endpoint <!-- .hark/changes/2015-03-17_unknown_add-transfers-reversals.change.md -->

## <a id="5-1-0"></a>5.1.0 - 2015-03-01
* Add new dispute status `warning_closed` <!-- .hark/changes/2015-03-01_unknown_add-new-dispute.change.md -->
* Add SubParams.TrialEndNow to support `trial_end = "now"` <!-- .hark/changes/2015-03-01_unknown_add-subparams-trialendnow.change.md -->

## <a id="5-0-1"></a>5.0.1 - 2015-02-25
* Fix URL for upcoming invoices <!-- .hark/changes/2015-02-25_unknown_fix-url-upcoming.change.md -->

## <a id="5-0-0"></a>5.0.0 - 2015-02-19
This release changes the pinned API version to `2015-02-18`.

* Add paymentsource package for manipulating Customer's sources <!-- .hark/changes/2015-02-19_unknown_add-paymentsourc-package.change.md -->
* Bump to API version 2014-02-18 <!-- .hark/changes/2015-02-19_unknown_bump-api-version.change.md -->
* Change Card, DefaultCard, Cards to Source, DefaultSource, Sources in Stripe response objects <!-- .hark/changes/2015-02-19_unknown_change-card-defaultcard.change.md -->
* Support Update action for Bitcoin Receivers <!-- .hark/changes/2015-02-19_unknown_support-update-action.change.md -->

## <a id="4-4-3"></a>4.4.3 - 2015-02-08
* Modify NewIdempotencyKey() algorithm to increase likelihood of randomness <!-- .hark/changes/2015-02-08_unknown_modify-newidempoten-algorithm.change.md -->

## <a id="4-4-2"></a>4.4.2 - 2015-01-24
* Add BankAccountParams.Token <!-- .hark/changes/2015-01-24_unknown_add-bankaccountp-token.change.md -->
* Add LogLevel <!-- .hark/changes/2015-01-24_unknown_add-loglevel.change.md -->
* Add Token.ClientIP <!-- .hark/changes/2015-01-24_unknown_add-token-clientip.change.md -->

## <a id="4-4-1"></a>4.4.1 - 2015-01-24

## <a id="4-4-0"></a>4.4.0 - 2015-01-21
* Add Bitcoin support <!-- .hark/changes/2015-01-21_unknown_add-bitcoin-support.change.md -->

## <a id="4-3-0"></a>4.3.0 - 2015-01-13
This release changes the pinned API version to `2015-01-11`.

* Added support for listing FileUploads <!-- .hark/changes/2015-01-13_unknown_added-support-listing.change.md -->
* Mime parameter on FileUpload has been changed to Type <!-- .hark/changes/2015-01-13_unknown_mime-parameter-fileupload.change.md -->

## <a id="4-2-1"></a>4.2.1 - 2014-12-27
* Handle charges with customer card tokens <!-- .hark/changes/2014-12-27_unknown_handle-charges-customer.change.md -->

## <a id="4-2-0"></a>4.2.0 - 2014-12-18
* Add idempotency support <!-- .hark/changes/2014-12-18_unknown_add-idempotency-support.change.md -->

## <a id="4-1-0"></a>4.1.0 - 2014-12-17
This release changes the pinned API version to `2014-12-17`.

* Bump to API version 2014-12-17. <!-- .hark/changes/2014-12-17_unknown_bump-api-version.change.md -->

## <a id="4-0-0"></a>4.0.0 - 2014-12-17
* Add FileUpload resource. This brings in a new endpoint (uploads.stripe.com) and thus makes changes to some of the existing interfaces. <!-- .hark/changes/2014-12-17_unknown_add-fileupload-resource.change.md -->
* This also adds support for multipart content. <!-- .hark/changes/2014-12-17_unknown_also-adds-support.change.md -->

## <a id="3-1-0"></a>3.1.0 - 2014-12-17
* Add Charge.FraudDetails <!-- .hark/changes/2014-12-17_unknown_add-charge-frauddetails.change.md -->

## <a id="3-0-1"></a>3.0.1 - 2014-12-15
* Add timeout value to HTTP requests <!-- .hark/changes/2014-12-15_unknown_add-timeout-value.change.md -->

## <a id="3-0-0"></a>3.0.0 - 2014-12-05
* Add Dispute.EvidenceDetails <!-- .hark/changes/2014-12-05_unknown_add-dispute-evidencedeta.change.md -->
* Change Dispute.Evidence from string to struct <!-- .hark/changes/2014-12-05_unknown_change-dispute-evidence.change.md -->
* Remove Dispute.DueDate <!-- .hark/changes/2014-12-05_unknown_remove-dispute-duedate.change.md -->

## <a id="2-0-0"></a>2.0.0 - 2014-11-26
This release changes the pinned API version to `2014-11-20`.

* Better error messages for Get() methods <!-- .hark/changes/2014-11-26_unknown_better-error-messages.change.md -->
* Change List interface to .Next() and .Resource() <!-- .hark/changes/2014-11-26_unknown_change-list-interface.change.md -->
* EventData.Raw contains the raw event message <!-- .hark/changes/2014-11-26_unknown_eventdata-raw-contains.change.md -->
* SubParams.QuantityZero can be used for free subscriptions <!-- .hark/changes/2014-11-26_unknown_subparams-quantityzero-can.change.md -->

## <a id="1-0-3"></a>1.0.3 - 2014-10-22
* Add AddMeta method <!-- .hark/changes/2014-10-22_unknown_add-addmeta-method.change.md -->

## <a id="1-0-2"></a>1.0.2 - 2014-09-23
* Minor fixes <!-- .hark/changes/2014-09-23_unknown_minor-fixes.change.md -->

## <a id="1-0-1"></a>1.0.1 - 2014-09-23
* Linter-based updates <!-- .hark/changes/2014-09-23_unknown_linter-based-updates.change.md -->

## <a id="1-0-0"></a>1.0.0 - 2014-09-22
* Initial version <!-- .hark/changes/2014-09-22_unknown_initial-version.change.md -->
