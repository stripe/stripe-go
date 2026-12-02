---
title: Update generated code
pr_url: https://github.com/stripe/stripe-go/pull/2501
semver_level: major
is_stripe_api_change: true
released_in_version: 87.3.0-alpha.2
---

* Add support for new resources `V2MoneyManagementDisputeAdjustment`, `V2MoneyManagementDispute`, and `V2RiskEvaluationOutcome`
* ⚠️ Remove support for `UpdateCryptoRefundAddress` method on resource `PaymentIntent`
* ⚠️ Remove support for `AttachCadence` method on resource `Subscription`
* Add support for `Fail` and `Succeed` methods on resource `V2MoneyManagementInboundTransfer`
* Add support for `Get` and `List` methods on resources `V2MoneyManagementDisputeAdjustment` and `V2RiskEvaluationOutcome`
* Add support for `Get`, `List`, and `New` methods on resource `V2MoneyManagementDispute`
* Add support for `New` and `Update` methods on resource `V2MoneyManagementSpendingMandate`
* Add support for `BillingScheme`, `TiersMode`, and `Tiers` on `V2BillingContractActionAddTermPricingOverrideOverwriteParams`, `V2BillingContractPricingLinesDataPricingPriceDetailsPricingOverridesDataOverwritePrice`, `V2BillingContractTermPricingOverrideOverwriteParams`, and `V2BillingContractTermPricingOverrideOverwrite`
* Add support for `Quantity` on `V2BillingContractActionAddTermScheduledFeeBillScheduleCustomParams`, `V2BillingContractActionUpdateTermScheduledFeeBillScheduleCustomParams`, `V2BillingContractTermScheduledFeeBillScheduleCustomParams`, and `V2BillingContractTermScheduledFeeBillScheduleCustom`
* Add support for `UnitAmountDecimal` on `V2BillingContractTermScheduledFeeBillScheduleCustom`
* ⚠️ Remove support for `Amount` on `V2BillingContractActionAddTermScheduledFeeBillScheduleCustomParams`, `V2BillingContractActionUpdateTermScheduledFeeBillScheduleCustomParams`, `V2BillingContractTermScheduledFeeBillScheduleCustomParams`, and `V2BillingContractTermScheduledFeeBillScheduleCustom`
* Add support for `PaymentMethodUpdate` on `BillingPortalSessionFlowDataParams` and `BillingPortalSessionFlow`
* Add support for `Benefits` on `ChargePaymentMethodDetailsCardPresent`, `ConfirmationTokenPaymentMethodPreviewCardGeneratedFromPaymentMethodDetailsCardPresent`, `ConfirmationTokenPaymentMethodPreviewCardPresent`, `PaymentAttemptRecordPaymentMethodDetailsCardPresent`, `PaymentMethodCardGeneratedFromPaymentMethodDetailsCardPresent`, `PaymentMethodCardPresent`, and `PaymentRecordPaymentMethodDetailsCardPresent`
* Add support for `Mandate` on `ChargePaymentMethodDetailsTossPay`
* Add support for `TemplateVersion` on `CheckoutSessionInvoiceCreationInvoiceDataRenderingOptionsParams`, `CheckoutSessionInvoiceCreationInvoiceDataRenderingOptions`, and `PaymentLinkInvoiceCreationInvoiceDataRenderingOptions`
* Add support for `OneTimePrice` on `CheckoutSessionItemParams` and `CheckoutSessionItem`
* Add support for `SourceURL` and `UserAgent` on `CheckoutSessionMarketingAttributionAdConversionParams`, `CheckoutSessionMarketingAttributionsAdConversion`, `CustomerMarketingAttributionAdConversionParams`, and `CustomerMarketingAttributionAdConversion`
* Add support for new value `heycentric` on enums `CheckoutSessionAutomaticSurcharge.Provider` and `PaymentLinkAutomaticSurcharge.Provider`
* Add support for new value `one_time_price` on enum `CheckoutSessionItem.Type`
* ⚠️ Change type of `CryptoDepositAddressSupportedToken.TokenCurrency` from `literal('usdc')` to `enum('ousd'|'phantom_cash'|'usdc')`
* Add support for `PaymentMethod` on `CryptoOnrampSessionParams`
* Add support for `PaymentMethodOptions` on `CryptoOnrampSessionCheckoutParams`
* Add support for `CreationSource` on `CustomerTaxExemption`
* Add support for `AppealMethod` on `DisputeEvidenceDetails`
* Add support for `DisputeID` on `DisputePaymentMethodDetailsKlarna`
* Add support for `SuspiciousBehavior` on `IdentityVerificationReportSignals`
* ⚠️ Add support for new value `presentation_attack` on enum `IdentityVerificationReportSignalsFraudulentDocumentIndicator.Indicator`
* ⚠️ Remove support for value `static_document` from enum `IdentityVerificationReportSignalsFraudulentDocumentIndicator.Indicator`
* ⚠️ Add support for new value `presentation_attack` on enum `IdentityVerificationReportSignalsFraudulentSelfieIndicator.Indicator`
* ⚠️ Remove support for value `static_selfie` from enum `IdentityVerificationReportSignalsFraudulentSelfieIndicator.Indicator`
* Add support for `CustomPlainText` on `InvoiceRenderingTemplateRenderingSettingsInvoicePdfBlock` and `InvoiceRenderingTemplateRenderingSettingsInvoicePdfBlocksParams`
* Add support for new value `custom_plain_text` on enum `InvoiceRenderingTemplateRenderingSettingsInvoicePdfBlock.Type`
* ⚠️ Remove support for `AppliedCreditMemos` on `Invoice` and `QuotePreviewInvoice`
* Add support for `AtmData` on `IssuingAuthorization` and `IssuingTransaction`
* Add support for `FlexibleCredential` on `IssuingCard`
* Add support for `AeonPay`, `AuPay`, `Dbarai`, `Merpay`, and `RakutenPay` on `MandatePaymentMethodDetails`, `PaymentIntentConfirmPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptionsParams`, `PaymentIntentPaymentMethodOptions`, and `SetupAttemptPaymentMethodDetails`
* Add support for `Stripe` on `PaymentAttemptRecordProcessorDetails` and `PaymentRecordProcessorDetails`
* Add support for new value `stripe` on enums `PaymentAttemptRecordProcessorDetails.Type` and `PaymentRecordProcessorDetails.Type`
* ⚠️ Remove support for `StaticAddress` on `PaymentIntentConfirmPaymentMethodOptionsCryptoDepositOptionsParams`, `PaymentIntentPaymentMethodOptionsCryptoDepositOptionsParams`, and `PaymentIntentPaymentMethodOptionsCryptoDepositOptions`
* ⚠️ Remove support for `Ethereum` and `Polygon` on `PaymentIntentNextActionCryptoDisplayDetailsDepositAddresses`
* ⚠️ Remove support for `RefundAddress` on `PaymentIntentNextActionCryptoDisplayDetailsDepositAddressesBase`, `PaymentIntentNextActionCryptoDisplayDetailsDepositAddressesSolana`, and `PaymentIntentNextActionCryptoDisplayDetailsDepositAddressesTempo`
* ⚠️ Add support for new values `ousd` and `phantom_cash` on enums `PaymentIntentNextActionCryptoDisplayDetailsDepositAddressesBaseSupportedToken.TokenCurrency`, `PaymentIntentNextActionCryptoDisplayDetailsDepositAddressesSolanaSupportedToken.TokenCurrency`, and `PaymentIntentNextActionCryptoDisplayDetailsDepositAddressesTempoSupportedToken.TokenCurrency`
* ⚠️ Remove support for values `usdg` and `usdp` from enums `PaymentIntentNextActionCryptoDisplayDetailsDepositAddressesBaseSupportedToken.TokenCurrency`, `PaymentIntentNextActionCryptoDisplayDetailsDepositAddressesSolanaSupportedToken.TokenCurrency`, and `PaymentIntentNextActionCryptoDisplayDetailsDepositAddressesTempoSupportedToken.TokenCurrency`
* ⚠️ Remove support for values `ethereum` and `polygon` from enum `PaymentIntentPaymentMethodOptionsCryptoDepositOptions.Networks`
* ⚠️ Remove support for values `ethereum` and `polygon` from enum `PaymentIntentPaymentMethodOptionsCryptoTransactionVerificationOptions.Network`
* Add support for new values `aeon_pay`, `au_pay`, `dbarai`, `merpay`, and `rakuten_pay` on enum `PaymentLink.PaymentMethodTypes`
* Add support for `Carecredit` and `Getflex` on `PaymentMethodConfigurationParams`, `PaymentMethodConfiguration`, and `SetupAttemptPaymentMethodDetails`
* Add support for `Sezzle` on `PaymentMethodConfigurationParams` and `PaymentMethodConfiguration`
* Add support for `AdditionalDetails` on `RadarAccountEvaluationSignalsAccountSharing` and `RadarAccountEvaluationSignalsMultiAccounting`
* ⚠️ Change type of `RefundPaymentMethodDataParams.Type` from `enum` to `literal('gift_card')`
* Add support for `TreasuryTippedOccupationCode` on `TaxFormUs1099K`, `TaxFormUs1099Misc`, and `TaxFormUs1099Nec`
* Add support for `GiftCard` on `TerminalReaderActionRefundPaymentRefundPaymentConfig` and `TerminalReaderRefundPaymentRefundPaymentConfigParams`
* Add support for `TieringMode` on `V2BillingContractPricingLinesDataPricingPriceDetailsPricingOverridesDataOverwritePrice`
* Add support for new value `user_buyer_classification` on enum `V2CoreAccountEvaluation.EvaluationsTriggered`
* Add support for `CHF`, `HKD`, `Huf`, `JPY`, `Ron`, and `Zar` on `V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInboundParams`, `V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageInbound`, `V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutboundParams`, and `V2CoreAccountConfigurationMoneyManagerCapabilitiesBusinessStorageOutbound`
* Add support for `ReservesFunds` on `V2CoreAccountFutureRequirementsEntryImpact` and `V2CoreAccountRequirementsEntryImpact`
* Add support for `SelfCustodialWallet` on `V2CoreAccountIdentityAttestationsTermsOfServiceParams` and `V2CoreAccountIdentityAttestationsTermsOfService`
* Add support for new value `shared_payment_token_issuer` on enums `V2CoreFeeBatchCollectedBy.Type` and `V2CoreFeeEntryChargedBy.Type`
* Add support for new value `canceled` on enum `V2CoreFeeBatch.Status`
* Add support for `CanceledAt` on `V2CoreFeeBatchStatusTransitions`
* Add support for `Status` on `V2CoreFeeEntry`
* Add support for `SharedPaymentTokenIssuer` on `V2CoreFeeEntryChargedBy`
* Add support for new value `referral_fee` on enum `V2CoreFeeEntry.Type`
* Add support for `FlowSettings` on `V2MoneyManagementFinancialAccountParams` and `V2MoneyManagementFinancialAccount`
* Add support for `Disputed` on `V2MoneyManagementReceivedDebit`
* Add support for new value `sepa` on enum `V2MoneyManagementReceivedDebitBankTransfer.Network`
* Add support for new value `sepa_bank_account` on enum `V2MoneyManagementReceivedDebitBankTransfer.OriginType`
* Add support for `IBAN` on `V2MoneyManagementReceivedDebitBankTransferOriginatingBankAccount`
* Add support for new value `iban` on enum `V2MoneyManagementReceivedDebitBankTransferOriginatingBankAccount.Type`
* Add support for new value `sepa_bank_account` on enum `V2MoneyManagementReceivedDebitBankTransfer.PaymentMethodType`
* Add support for new values `debits_disabled` and `transaction_limit_exceeded` on enum `V2MoneyManagementReceivedDebitStatusDetailsFailed.Reason`
* Add support for new value `dispute_won` on enum `V2MoneyManagementReceivedDebitStatusDetailsReturned.Reason`
* Add support for `ACH` on `V2MoneyManagementSpendingMandateBankTransfer`
* Add support for new values `ach` and `sepa` on enum `V2MoneyManagementSpendingMandateBankTransfer.Network`
* Add support for new value `dispute_adjustment` on enums `V2MoneyManagementTransaction.Category` and `V2MoneyManagementTransactionEntryTransactionDetails.Category`
* Add support for `DisputeAdjustment` on `V2MoneyManagementTransactionEntryTransactionDetailsFlow` and `V2MoneyManagementTransactionFlow`
* Add support for new value `dispute_adjustment` on enums `V2MoneyManagementTransactionEntryTransactionDetailsFlow.Type` and `V2MoneyManagementTransactionFlow.Type`
* Add support for `UserBuyerClassification` on `V2SignalsAccountEvaluationEvaluatedSignals` and `V2SignalsAccountSignal`
* Add support for new value `user_buyer_classification` on enum `V2SignalsAccountEvaluation.PendingSignals`
* Add support for new value `user_buyer_classification` on enum `V2SignalsAccountEvaluation.RequestedSignals`
* Add support for new value `user_buyer_classification` on enum `V2SignalsAccountSignal.Type`
* Add support for `NetworkDetails` on `V2MoneyManagementFinancialAddressDebitSimulationDebitParams`
* Add support for `Network` on `V2MoneyManagementSpendingMandateListParams`
* Add support for `Statuses` on `V2CoreFeeBatchListParams`
* ⚠️ Add support for `UnitAmountDecimal` on `V2BillingContractActionAddTermScheduledFeeBillScheduleCustomParams`, `V2BillingContractActionUpdateTermScheduledFeeBillScheduleCustomParams`, and `V2BillingContractTermScheduledFeeBillScheduleCustomParams`
* Add support for new values `business_storage.inbound.chf`, `business_storage.inbound.hkd`, `business_storage.inbound.huf`, `business_storage.inbound.jpy`, `business_storage.inbound.ron`, `business_storage.inbound.zar`, `business_storage.outbound.chf`, `business_storage.outbound.hkd`, `business_storage.outbound.huf`, `business_storage.outbound.jpy`, `business_storage.outbound.ron`, and `business_storage.outbound.zar` on enum `EventsV2CoreAccountIncludingConfigurationMoneyManagerCapabilityStatusUpdatedEvent.UpdatedCapability`
* Add support for event notifications `V2MoneyManagementDisputeCreatedEvent`, `V2MoneyManagementDisputeLostEvent`, `V2MoneyManagementDisputeUpdatedEvent`, and `V2MoneyManagementDisputeWonEvent` with related object `V2MoneyManagementDispute`
* Add support for event notification `V2MoneyManagementDisputeAdjustmentCreatedEvent` with related object `V2MoneyManagementDisputeAdjustment`
* Add support for event notification `V2RiskEvaluationOutcomeDelinquencyReadyEvent` with related object `V2RiskEvaluationOutcome`
* Add support for error code `dispute_already_exists` on `AlreadyExistsError`
* Add support for error codes `cash_funding_intent_amount_too_large`, `cash_funding_intent_amount_too_small`, `cash_funding_intent_cannot_be_confirmed`, `dispute_path_unavailable`, `dispute_reason_not_supported`, `dispute_target_invalid_status`, and `dispute_window_closed` on `CannotProceedError`
