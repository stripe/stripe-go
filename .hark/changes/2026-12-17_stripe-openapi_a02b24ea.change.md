---
title: Update generated code
pr_url: https://github.com/stripe/stripe-go/pull/2500
semver_level: major
is_stripe_api_change: true
released_in_version: 87.4.0-beta.2
---

* Add support for new resources `V2BillingContractTermQuantityChange`, `V2BillingContractTerm`, `V2BillingContract`, `V2MoneyManagementCurrencyConversion`, `V2MoneyManagementFinancialAddressDebitSimulation`, `V2MoneyManagementSpendingMandate`, and `V2PaymentsOffSessionPayment`
* ⚠️ Remove support for resources `V2BillingBillSettingVersion`, `V2BillingBillSetting`, `V2BillingCollectionSettingVersion`, `V2BillingCollectionSetting`, and `V2BillingProfile`
* Add support for `Cancel`, `Get`, `List`, `New`, `Pause`, `Resume`, and `Update` methods on resource `V2PaymentsOffSessionPayment`
* Add support for `Cancel`, `Get`, `List`, `New`, and `Update` methods on resource `V2MoneyManagementSpendingMandate`
* Add support for `Get`, `List`, and `New` methods on resource `V2MoneyManagementCurrencyConversion`
* Add support for `Activate`, `Cancel`, `Del`, `Get`, `List`, `New`, and `Update` methods on resource `V2BillingContract`
* Add support for `ListContractTerms` and `RetrieveContractTerm` methods on resource `V2BillingContractTerm`
* ⚠️ Remove support for `Get`, `List`, `New`, and `Update` methods on resources `V2BillingBillSetting`, `V2BillingCollectionSetting`, and `V2BillingProfile`
* ⚠️ Remove support for `Get` and `List` methods on resources `V2BillingBillSettingVersion` and `V2BillingCollectionSettingVersion`
* Add support for `Debit` method on resource `V2MoneyManagementFinancialAddressDebitSimulation`
* Add support for `CreateFromFinancialConnections` method on resource `V2MoneyManagementOutboundSetupIntent`
* Add support for `ForCurrencyConversion` on `BalanceAvailable`
* Add support for `Vipps` on `ChargePaymentMethodDetails`, `ConfirmationTokenPaymentMethodDataParams`, `ConfirmationTokenPaymentMethodPreview`, `PaymentAttemptRecordPaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodDataParams`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodDataParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, `PaymentMethodParams`, `PaymentMethod`, `PaymentRecordPaymentMethodDetails`, `SetupIntentConfirmPaymentMethodDataParams`, and `SetupIntentPaymentMethodDataParams`
* Add support for `AccountFunding` on `ChargePaymentMethodDetailsCard`
* Add support for `ExpMonth`, `ExpYear`, and `Fingerprint` on `ChargePaymentMethodDetailsCardNetworkToken`, `ChargePaymentMethodDetailsCardWalletLinkFundingSourceCardNetworkToken`, and `ChargePaymentMethodDetailsLinkFundingSourceCardNetworkToken`
* Add support for `Last4` on `ChargePaymentMethodDetailsCardNetworkToken`, `ChargePaymentMethodDetailsCardWalletLinkFundingSourceCardNetworkToken`, `ChargePaymentMethodDetailsLinkFundingSourceCardNetworkToken`, and `PaymentMethodCardParams`
* Add support for `NetworkToken` on `ConfirmationTokenPaymentMethodPreviewCard`, `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardParams`, `PaymentMethodCardParams`, `PaymentMethodCard`, `SetupAttemptPaymentMethodDetailsCard`, `SetupIntentConfirmPaymentMethodOptionsCardParams`, and `SetupIntentPaymentMethodOptionsCardParams`
* Add support for new value `currency_conversion` on enum `FxQuoteUsage.Type`
* Add support for `ContractDetails` on `InvoiceItemParent`, `InvoiceLineItemParent`, `InvoiceParent`, and `QuotePreviewInvoiceParent`
* ⚠️ Change type of `InvoiceItemParent.Type` from `literal('subscription_details')` to `enum('contract_details'|'subscription_details')`
* Add support for `Contract` on `InvoiceCreatePreviewParams` and `InvoiceListParams`
* Add support for new value `contract_details` on enums `InvoiceParent.Type` and `QuotePreviewInvoiceParent.Type`
* Add support for new value `vipps` on enums `InvoicePaymentSettings.PaymentMethodTypes` and `QuotePreviewInvoicePaymentSettings.PaymentMethodTypes`
* Add support for new value `contract_details` on enum `InvoiceLineItemParent.Type`
* Add support for `FailureDetails` on `PaymentAttemptRecord` and `PaymentRecord`
* Add support for `Stripe` on `PaymentAttemptRecordProcessorDetails` and `PaymentRecordProcessorDetails`
* ⚠️ Change type of `PaymentAttemptRecordProcessorDetails.Type` and `PaymentRecordProcessorDetails.Type` from `literal('custom')` to `enum('custom'|'stripe')`
* Add support for `MoneyServices` on `PaymentIntentConfirmPaymentDetailsParams`, `PaymentIntentPaymentDetailsParams`, and `PaymentIntentPaymentDetails`
* Add support for `PaymentDetails` on `PaymentIntentConfirmPaymentMethodOptionsCardParams`, `PaymentIntentConfirmPaymentMethodOptionsCardPresentParams`, `PaymentIntentPaymentMethodOptionsCardParams`, `PaymentIntentPaymentMethodOptionsCardPresentParams`, `PaymentIntentPaymentMethodOptionsCardPresent`, and `PaymentIntentPaymentMethodOptionsCard`
* Add support for `PaymentRecord` on `RefundListParams`, `RefundParams`, and `Refund`
* Add support for `CollectionThreshold` on `ReservePlan`
* Add support for `Timestamp` on `SubscriptionBillingCycleAnchorParams` and `SubscriptionResumeBillingCycleAnchorParams`
* Add support for `DeviceHealthDetails` and `DeviceHealth` on `TerminalReaderListParams` and `TerminalReader`
* Add support for `SurchargeNotice` on `TerminalReaderActionCollectPaymentMethodCollectConfig` and `TerminalReaderCollectPaymentMethodCollectConfigParams`
* Add support for `AmountSurcharge` on `TerminalReaderActionConfirmPaymentIntentConfirmConfig` and `TerminalReaderConfirmPaymentIntentConfirmConfigParams`
* Add support for `Surcharge` on `TerminalReaderActionCollectPaymentMethod`, `TerminalReaderActionConfirmPaymentIntentConfirmConfig`, and `TerminalReaderConfirmPaymentIntentConfirmConfigParams`
* Add support for `Currency` on `TerminalReaderActionCollectPaymentMethod` and `TerminalReaderActionConfirmPaymentIntent`
* ⚠️ Remove support for `ReceiptURL` on `V2MoneyManagementAdjustment`, `V2MoneyManagementInboundTransfer`, `V2MoneyManagementOutboundPayment`, `V2MoneyManagementOutboundTransfer`, `V2MoneyManagementReceivedCredit`, and `V2MoneyManagementReceivedDebit`
* Add support for `FlowSettings` on `V2MoneyManagementFinancialAccountParams` and `V2MoneyManagementFinancialAccount`
* Add support for new value `sepa_instant` on enum `V2MoneyManagementOutboundPaymentQuoteEstimatedFeeNetworkFeeDetails.Network`
* Add support for new value `sepa_instant` on enum `V2MoneyManagementOutboundPaymentQuoteToPayoutMethodOptionsBankAccount.PreferredNetworks`
* Add support for new value `sepa_instant` on enum `V2MoneyManagementOutboundTransferToPayoutMethodOptionsBankAccount.PreferredNetworks`
* Add support for `SpendingMandate` on `V2MoneyManagementReceivedDebitBankTransfer` and `V2MoneyManagementReceivedDebitListParams`
* Add support for new values `debits_disabled`, `no_mandate`, and `transaction_limit_exceeded` on enum `V2MoneyManagementReceivedDebitStatusDetailsFailed.Reason`
* ⚠️ Remove support for `Identity` on `V2SignalsAccountActivityAccountDetailsDataParams` and `V2SignalsAccountActivityAccountDetailsData`
* Add support for `AdditionalDetails` on `V2SignalsAccountEvaluationEvaluatedSignalsFraudulentWebsite` and `V2SignalsAccountSignalFraudulentWebsite`
* ⚠️ Remove support for `Details` on `V2SignalsAccountEvaluationEvaluatedSignalsFraudulentWebsite` and `V2SignalsAccountSignalFraudulentWebsite`
* Add support for `Created` and `LatestPerType` on `V2SignalsAccountSignalListParams`
* Add support for `TestClock` on `CannotProceedError`
* Add support for event notifications `V2BillingContractActivatedEvent`, `V2BillingContractCanceledEvent`, `V2BillingContractCollectionBlockedEvent`, `V2BillingContractCollectionCurrentEvent`, `V2BillingContractCollectionPastDueEvent`, `V2BillingContractCollectionUnpaidEvent`, `V2BillingContractCreatedEvent`, `V2BillingContractEndedEvent`, and `V2BillingContractUpdatedEvent` with related object `V2BillingContract`
* Add support for event notifications `V2BillingContractTermCreatedEvent`, `V2BillingContractTermDeletedEvent`, `V2BillingContractTermPricingOverrideEndedEvent`, `V2BillingContractTermPricingOverrideStartedEvent`, `V2BillingContractTermRecurringPriceEndedEvent`, `V2BillingContractTermRecurringPriceStartedEvent`, `V2BillingContractTermScheduledFeeServicePeriodEndedEvent`, `V2BillingContractTermScheduledFeeServicePeriodStartedEvent`, and `V2BillingContractTermUpdatedEvent` with related object `V2BillingContractTerm`
* Add support for event notifications `V2MoneyManagementSpendingMandateCanceledEvent`, `V2MoneyManagementSpendingMandateCreatedEvent`, and `V2MoneyManagementSpendingMandateUpdatedEvent` with related object `V2MoneyManagementSpendingMandate`
* Add support for event notifications `V2PaymentsOffSessionPaymentAttemptFailedEvent`, `V2PaymentsOffSessionPaymentAttemptStartedEvent`, `V2PaymentsOffSessionPaymentCanceledEvent`, `V2PaymentsOffSessionPaymentCreatedEvent`, `V2PaymentsOffSessionPaymentFailedEvent`, `V2PaymentsOffSessionPaymentPausedEvent`, `V2PaymentsOffSessionPaymentResumedEvent`, and `V2PaymentsOffSessionPaymentSucceededEvent` with related object `V2PaymentsOffSessionPayment`
* Add support for error type `FxQuoteExpiredError`
* Add support for error code `billing_cycle_anchor_invalid_timestamp` on `QuotePreviewInvoiceLastFinalizationError`
* Add support for error code `contract_number_already_exists` on `AlreadyExistsError`
* Add support for error codes `contract_test_clock_advancing` and `scheduled_cancellation_conflicts_with_updated_terms` on `CannotProceedError`
* Add support for error code `billing_contract_rate_limit_exceeded` on `RateLimitError`
