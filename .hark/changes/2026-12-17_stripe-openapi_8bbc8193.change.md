---
title: Update generated code
pr_url: https://github.com/stripe/stripe-go/pull/2515
semver_level: minor
is_stripe_api_change: true
released_in_version: 87.3.0
---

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
