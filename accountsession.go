//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The list of features enabled in the embedded component.
type AccountSessionComponentsAccountManagementFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
}

// Configuration for the [account management](https://docs.stripe.com/connect/supported-embedded-components/account-management/) embedded component.
type AccountSessionComponentsAccountManagementParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsAccountManagementFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsAccountOnboardingFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
}

// Configuration for the [account onboarding](https://docs.stripe.com/connect/supported-embedded-components/account-onboarding/) embedded component.
type AccountSessionComponentsAccountOnboardingParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsAccountOnboardingFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsAgenticCommerceSettingsFeaturesParams struct{}

// Configuration for the [agentic commerce settings](https://docs.stripe.com/connect/supported-embedded-components/agentic-commerce-settings/) embedded component.
type AccountSessionComponentsAgenticCommerceSettingsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsAgenticCommerceSettingsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsAppInstallFeaturesParams struct {
	// The list of apps allowed to be enabled in the embedded component.
	AllowedApps []*string                                                    `form:"allowed_apps" json:"allowed_apps,omitempty"`
	UnsetFields []AccountSessionComponentsAppInstallFeaturesParamsUnsetField `form:"-" json:"-"`
}

// AccountSessionComponentsAppInstallFeaturesParamsUnsetField is the list of fields that can be cleared/unset on AccountSessionComponentsAppInstallFeaturesParams.
type AccountSessionComponentsAppInstallFeaturesParamsUnsetField string

const (
	AccountSessionComponentsAppInstallFeaturesParamsUnsetFieldAllowedApps AccountSessionComponentsAppInstallFeaturesParamsUnsetField = "allowed_apps"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSessionComponentsAppInstallFeaturesParams) AddUnsetField(field AccountSessionComponentsAppInstallFeaturesParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration for the [app install](https://docs.stripe.com/connect/supported-embedded-components/app-install/) embedded component.
type AccountSessionComponentsAppInstallParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsAppInstallFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsAppViewportFeaturesParams struct {
	// The list of apps allowed to be enabled in the embedded component.
	AllowedApps []*string                                                     `form:"allowed_apps" json:"allowed_apps,omitempty"`
	UnsetFields []AccountSessionComponentsAppViewportFeaturesParamsUnsetField `form:"-" json:"-"`
}

// AccountSessionComponentsAppViewportFeaturesParamsUnsetField is the list of fields that can be cleared/unset on AccountSessionComponentsAppViewportFeaturesParams.
type AccountSessionComponentsAppViewportFeaturesParamsUnsetField string

const (
	AccountSessionComponentsAppViewportFeaturesParamsUnsetFieldAllowedApps AccountSessionComponentsAppViewportFeaturesParamsUnsetField = "allowed_apps"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSessionComponentsAppViewportFeaturesParams) AddUnsetField(field AccountSessionComponentsAppViewportFeaturesParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration for the [app viewport](https://docs.stripe.com/connect/supported-embedded-components/app-viewport/) embedded component.
type AccountSessionComponentsAppViewportParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsAppViewportFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsBalanceReportFeaturesParams struct{}

// Configuration for the [balance report](https://docs.stripe.com/connect/supported-embedded-components/financial-reports#balance-report) embedded component.
type AccountSessionComponentsBalanceReportParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsBalanceReportFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsBalancesFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow payout schedule to be changed. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	EditPayoutSchedule *bool `form:"edit_payout_schedule" json:"edit_payout_schedule,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
	// Whether instant payouts are enabled for this component.
	InstantPayouts *bool `form:"instant_payouts" json:"instant_payouts,omitempty"`
	// Whether to allow creation of standard payouts. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	StandardPayouts *bool `form:"standard_payouts" json:"standard_payouts,omitempty"`
}

// Configuration for the [balances](https://docs.stripe.com/connect/supported-embedded-components/balances/) embedded component.
type AccountSessionComponentsBalancesParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsBalancesFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsBillsFeaturesParams struct {
	// Whether to allow bill management features.
	BillManagement *bool `form:"bill_management" json:"bill_management,omitempty"`
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
}

// Configuration for the [Bills](https://docs.stripe.com/connect/supported-embedded-components/bills/) embedded component.
type AccountSessionComponentsBillsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsBillsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsBusinessProfileManagementFeaturesParams struct{}

// Configuration for the [Business profile management](https://docs.stripe.com/connect/supported-embedded-components/business-profile-management/) embedded component.
type AccountSessionComponentsBusinessProfileManagementParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsBusinessProfileManagementFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsCapitalFinancingFeaturesParams struct{}

// Configuration for the [Capital financing](https://docs.stripe.com/connect/supported-embedded-components/capital-financing/) embedded component.
type AccountSessionComponentsCapitalFinancingParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsCapitalFinancingFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsCapitalFinancingApplicationFeaturesParams struct{}

// Configuration for the [Capital financing application](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-application/) embedded component.
type AccountSessionComponentsCapitalFinancingApplicationParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsCapitalFinancingApplicationFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsCapitalFinancingManualPaymentFeaturesParams struct{}

// Configuration for the [Capital financing manual payment](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-manual-payment/) embedded component.
type AccountSessionComponentsCapitalFinancingManualPaymentParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsCapitalFinancingManualPaymentFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsCapitalFinancingPromotionFeaturesParams struct{}

// Configuration for the [Capital financing promotion](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-promotion/) embedded component.
type AccountSessionComponentsCapitalFinancingPromotionParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsCapitalFinancingPromotionFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsCapitalOverviewFeaturesParams struct{}

// Configuration for the [Capital overview](https://docs.stripe.com/connect/supported-embedded-components/capital-overview/) embedded component.
type AccountSessionComponentsCapitalOverviewParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsCapitalOverviewFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsCheckScanningFeaturesParams struct {
	CreateUSPaperCheckOnApplication *bool `form:"create_us_paper_check_on_application" json:"create_us_paper_check_on_application,omitempty"`
}

// Configuration for the [check scanning](https://docs.stripe.com/connect/supported-embedded-components/check-scanning/) embedded component.
type AccountSessionComponentsCheckScanningParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsCheckScanningFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsDisputesListFeaturesParams struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments *bool `form:"capture_payments" json:"capture_payments,omitempty"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement *bool `form:"smart_disputes_management" json:"smart_disputes_management,omitempty"`
}

// Configuration for the [disputes list](https://docs.stripe.com/connect/supported-embedded-components/disputes-list/) embedded component.
type AccountSessionComponentsDisputesListParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsDisputesListFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsDocumentsFeaturesParams struct{}

// Configuration for the [documents](https://docs.stripe.com/connect/supported-embedded-components/documents/) embedded component.
type AccountSessionComponentsDocumentsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsDocumentsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsExportTaxTransactionsFeaturesParams struct{}

// Configuration for the [export tax transactions](https://docs.stripe.com/connect/supported-embedded-components/export-tax-transactions/) embedded component.
type AccountSessionComponentsExportTaxTransactionsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsExportTaxTransactionsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsFinancialAccountFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
	// Whether to allow transferring balance.
	TransferBalance *bool `form:"transfer_balance" json:"transfer_balance,omitempty"`
}

// Configuration for the [financial account](https://docs.stripe.com/connect/supported-embedded-components/financial-account/) embedded component.
type AccountSessionComponentsFinancialAccountParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsFinancialAccountFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsFinancialAccountRewardsFeaturesParams struct{}

// Configuration for the [financial account rewards](https://docs.stripe.com/connect/supported-embedded-components/financial-account-rewards/) embedded component.
type AccountSessionComponentsFinancialAccountRewardsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsFinancialAccountRewardsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsFinancialAccountTransactionsFeaturesParams struct {
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement *bool `form:"card_spend_dispute_management" json:"card_spend_dispute_management,omitempty"`
}

// Configuration for the [financial account transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-account-transactions/) embedded component.
type AccountSessionComponentsFinancialAccountTransactionsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsFinancialAccountTransactionsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsFinancialAccountsFeaturesParams struct {
	// Whether to allow bill management features.
	BillManagement *bool `form:"bill_management" json:"bill_management,omitempty"`
	// Whether to allow card management features.
	CardManagement *bool `form:"card_management" json:"card_management,omitempty"`
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow payout schedule to be changed. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	EditPayoutSchedule *bool `form:"edit_payout_schedule" json:"edit_payout_schedule,omitempty"`
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
}

// Configuration for the [financial accounts](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts/) embedded component.
type AccountSessionComponentsFinancialAccountsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsFinancialAccountsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsFinancialAccountsTransactionsFeaturesParams struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments *bool `form:"capture_payments" json:"capture_payments,omitempty"`
	// Whether to allow card management features.
	CardManagement *bool `form:"card_management" json:"card_management,omitempty"`
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement *bool `form:"card_spend_dispute_management" json:"card_spend_dispute_management,omitempty"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
}

// Configuration for the [financial accounts transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts-transactions/) embedded component.
type AccountSessionComponentsFinancialAccountsTransactionsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsFinancialAccountsTransactionsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsInstantPayoutsPromotionFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
	// Whether instant payouts are enabled for this component.
	InstantPayouts *bool `form:"instant_payouts" json:"instant_payouts,omitempty"`
}

// Configuration for the [instant payouts promotion](https://docs.stripe.com/connect/supported-embedded-components/instant-payouts-promotion/) embedded component.
type AccountSessionComponentsInstantPayoutsPromotionParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsInstantPayoutsPromotionFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsIssuingCardFeaturesParams struct {
	// Whether to allow cardholder management features.
	CardholderManagement *bool `form:"cardholder_management" json:"cardholder_management,omitempty"`
	// Whether to allow card management features.
	CardManagement *bool `form:"card_management" json:"card_management,omitempty"`
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement *bool `form:"card_spend_dispute_management" json:"card_spend_dispute_management,omitempty"`
	// Whether to allow spend control management features.
	SpendControlManagement *bool `form:"spend_control_management" json:"spend_control_management,omitempty"`
}

// Configuration for the [issuing card](https://docs.stripe.com/connect/supported-embedded-components/issuing-card/) embedded component.
type AccountSessionComponentsIssuingCardParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsIssuingCardFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsIssuingCardsListFeaturesParams struct {
	// Whether to allow cardholder management features.
	CardholderManagement *bool `form:"cardholder_management" json:"cardholder_management,omitempty"`
	// Whether to allow card management features.
	CardManagement *bool `form:"card_management" json:"card_management,omitempty"`
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement *bool `form:"card_spend_dispute_management" json:"card_spend_dispute_management,omitempty"`
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow spend control management features.
	SpendControlManagement *bool `form:"spend_control_management" json:"spend_control_management,omitempty"`
}

// Configuration for the [issuing cards list](https://docs.stripe.com/connect/supported-embedded-components/issuing-cards-list/) embedded component.
type AccountSessionComponentsIssuingCardsListParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsIssuingCardsListFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsNetworkCostPassthroughReportFeaturesParams struct{}

// Configuration for the [network cost passthrough report](https://docs.stripe.com/connect/supported-embedded-components/network-cost-passthrough-report/) embedded component.
type AccountSessionComponentsNetworkCostPassthroughReportParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsNetworkCostPassthroughReportFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsNotificationBannerFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
}

// Configuration for the [notification banner](https://docs.stripe.com/connect/supported-embedded-components/notification-banner/) embedded component.
type AccountSessionComponentsNotificationBannerParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsNotificationBannerFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsPaymentDetailsFeaturesParams struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments *bool `form:"capture_payments" json:"capture_payments,omitempty"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement *bool `form:"smart_disputes_management" json:"smart_disputes_management,omitempty"`
}

// Configuration for the [payment details](https://docs.stripe.com/connect/supported-embedded-components/payment-details/) embedded component.
type AccountSessionComponentsPaymentDetailsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsPaymentDetailsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsPaymentDisputesFeaturesParams struct {
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement *bool `form:"smart_disputes_management" json:"smart_disputes_management,omitempty"`
}

// Configuration for the [payment disputes](https://docs.stripe.com/connect/supported-embedded-components/payment-disputes/) embedded component.
type AccountSessionComponentsPaymentDisputesParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsPaymentDisputesFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsPaymentMethodSettingsFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
}

// Configuration for the [payment method settings](https://docs.stripe.com/connect/supported-embedded-components/payment-method-settings/) embedded component.
type AccountSessionComponentsPaymentMethodSettingsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsPaymentMethodSettingsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsPaymentsFeaturesParams struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments *bool `form:"capture_payments" json:"capture_payments,omitempty"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement *bool `form:"smart_disputes_management" json:"smart_disputes_management,omitempty"`
}

// Configuration for the [payments](https://docs.stripe.com/connect/supported-embedded-components/payments/) embedded component.
type AccountSessionComponentsPaymentsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsPaymentsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsPayoutDetailsFeaturesParams struct{}

// Configuration for the [payout details](https://docs.stripe.com/connect/supported-embedded-components/payout-details/) embedded component.
type AccountSessionComponentsPayoutDetailsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsPayoutDetailsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsPayoutReconciliationReportFeaturesParams struct{}

// Configuration for the [payout reconciliation report](https://docs.stripe.com/connect/supported-embedded-components/financial-reports#payout-reconciliation-report) embedded component.
type AccountSessionComponentsPayoutReconciliationReportParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsPayoutReconciliationReportFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsPayoutsFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow payout schedule to be changed. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	EditPayoutSchedule *bool `form:"edit_payout_schedule" json:"edit_payout_schedule,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
	// Whether instant payouts are enabled for this component.
	InstantPayouts *bool `form:"instant_payouts" json:"instant_payouts,omitempty"`
	// Whether to allow creation of standard payouts. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	StandardPayouts *bool `form:"standard_payouts" json:"standard_payouts,omitempty"`
}

// Configuration for the [payouts](https://docs.stripe.com/connect/supported-embedded-components/payouts/) embedded component.
type AccountSessionComponentsPayoutsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsPayoutsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsPayoutsListFeaturesParams struct{}

// Configuration for the [payouts list](https://docs.stripe.com/connect/supported-embedded-components/payouts-list/) embedded component.
type AccountSessionComponentsPayoutsListParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsPayoutsListFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsProductTaxCodeSelectorFeaturesParams struct{}

// Configuration for the [product tax code selector](https://docs.stripe.com/connect/supported-embedded-components/product-tax-code-selector/) embedded component.
type AccountSessionComponentsProductTaxCodeSelectorParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsProductTaxCodeSelectorFeaturesParams `form:"features" json:"features,omitempty"`
}
type AccountSessionComponentsRecipientsFeaturesParams struct {
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
}

// Configuration for the [recipients](https://docs.stripe.com/connect/supported-embedded-components/recipients/) embedded component.
type AccountSessionComponentsRecipientsParams struct {
	// Whether the embedded component is enabled.
	Enabled  *bool                                             `form:"enabled" json:"enabled"`
	Features *AccountSessionComponentsRecipientsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionComponentsRecipientsListFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
}

// Configuration for the [recipients list](https://docs.stripe.com/connect/supported-embedded-components/recipients-list/) embedded component.
type AccountSessionComponentsRecipientsListParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionComponentsRecipientsListFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsReportingChartFeaturesParams struct{}

// Configuration for the [reporting chart](https://docs.stripe.com/connect/supported-embedded-components/reporting-chart/) embedded component.
type AccountSessionComponentsReportingChartParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsReportingChartFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsTaxRegistrationsFeaturesParams struct{}

// Configuration for the [tax registrations](https://docs.stripe.com/connect/supported-embedded-components/tax-registrations/) embedded component.
type AccountSessionComponentsTaxRegistrationsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsTaxRegistrationsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsTaxSettingsFeaturesParams struct{}

// Configuration for the [tax settings](https://docs.stripe.com/connect/supported-embedded-components/tax-settings/) embedded component.
type AccountSessionComponentsTaxSettingsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsTaxSettingsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsTaxThresholdMonitoringFeaturesParams struct{}

// Configuration for the [tax threshold monitoring](https://docs.stripe.com/connect/supported-embedded-components/tax-threshold-monitoring/) embedded component.
type AccountSessionComponentsTaxThresholdMonitoringParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsTaxThresholdMonitoringFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsTerminalHardwareOrdersFeaturesParams struct{}

// Configuration for the [Terminal hardware orders](https://docs.stripe.com/connect/supported-embedded-components/terminal-hardware-orders/) embedded component.
type AccountSessionComponentsTerminalHardwareOrdersParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsTerminalHardwareOrdersFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionComponentsTerminalHardwareShopFeaturesParams struct{}

// Configuration for the [Terminal hardware shop](https://docs.stripe.com/connect/supported-embedded-components/terminal-hardware-shop/) embedded component.
type AccountSessionComponentsTerminalHardwareShopParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionComponentsTerminalHardwareShopFeaturesParams `form:"features" json:"features,omitempty"`
}

// Each key of the dictionary represents an embedded component, and each embedded component maps to its configuration (e.g. whether it has been enabled or not).
type AccountSessionComponentsParams struct {
	// Configuration for the [account management](https://docs.stripe.com/connect/supported-embedded-components/account-management/) embedded component.
	AccountManagement *AccountSessionComponentsAccountManagementParams `form:"account_management" json:"account_management,omitempty"`
	// Configuration for the [account onboarding](https://docs.stripe.com/connect/supported-embedded-components/account-onboarding/) embedded component.
	AccountOnboarding *AccountSessionComponentsAccountOnboardingParams `form:"account_onboarding" json:"account_onboarding,omitempty"`
	// Configuration for the [agentic commerce settings](https://docs.stripe.com/connect/supported-embedded-components/agentic-commerce-settings/) embedded component.
	AgenticCommerceSettings *AccountSessionComponentsAgenticCommerceSettingsParams `form:"agentic_commerce_settings" json:"agentic_commerce_settings,omitempty"`
	// Configuration for the [app install](https://docs.stripe.com/connect/supported-embedded-components/app-install/) embedded component.
	AppInstall *AccountSessionComponentsAppInstallParams `form:"app_install" json:"app_install,omitempty"`
	// Configuration for the [app viewport](https://docs.stripe.com/connect/supported-embedded-components/app-viewport/) embedded component.
	AppViewport *AccountSessionComponentsAppViewportParams `form:"app_viewport" json:"app_viewport,omitempty"`
	// Configuration for the [balance report](https://docs.stripe.com/connect/supported-embedded-components/financial-reports#balance-report) embedded component.
	BalanceReport *AccountSessionComponentsBalanceReportParams `form:"balance_report" json:"balance_report,omitempty"`
	// Configuration for the [balances](https://docs.stripe.com/connect/supported-embedded-components/balances/) embedded component.
	Balances *AccountSessionComponentsBalancesParams `form:"balances" json:"balances,omitempty"`
	// Configuration for the [Bills](https://docs.stripe.com/connect/supported-embedded-components/bills/) embedded component.
	Bills *AccountSessionComponentsBillsParams `form:"bills" json:"bills,omitempty"`
	// Configuration for the [Business profile management](https://docs.stripe.com/connect/supported-embedded-components/business-profile-management/) embedded component.
	BusinessProfileManagement *AccountSessionComponentsBusinessProfileManagementParams `form:"business_profile_management" json:"business_profile_management,omitempty"`
	// Configuration for the [Capital financing](https://docs.stripe.com/connect/supported-embedded-components/capital-financing/) embedded component.
	CapitalFinancing *AccountSessionComponentsCapitalFinancingParams `form:"capital_financing" json:"capital_financing,omitempty"`
	// Configuration for the [Capital financing application](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-application/) embedded component.
	CapitalFinancingApplication *AccountSessionComponentsCapitalFinancingApplicationParams `form:"capital_financing_application" json:"capital_financing_application,omitempty"`
	// Configuration for the [Capital financing manual payment](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-manual-payment/) embedded component.
	CapitalFinancingManualPayment *AccountSessionComponentsCapitalFinancingManualPaymentParams `form:"capital_financing_manual_payment" json:"capital_financing_manual_payment,omitempty"`
	// Configuration for the [Capital financing promotion](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-promotion/) embedded component.
	CapitalFinancingPromotion *AccountSessionComponentsCapitalFinancingPromotionParams `form:"capital_financing_promotion" json:"capital_financing_promotion,omitempty"`
	// Configuration for the [Capital overview](https://docs.stripe.com/connect/supported-embedded-components/capital-overview/) embedded component.
	CapitalOverview *AccountSessionComponentsCapitalOverviewParams `form:"capital_overview" json:"capital_overview,omitempty"`
	// Configuration for the [check scanning](https://docs.stripe.com/connect/supported-embedded-components/check-scanning/) embedded component.
	CheckScanning *AccountSessionComponentsCheckScanningParams `form:"check_scanning" json:"check_scanning,omitempty"`
	// Configuration for the [disputes list](https://docs.stripe.com/connect/supported-embedded-components/disputes-list/) embedded component.
	DisputesList *AccountSessionComponentsDisputesListParams `form:"disputes_list" json:"disputes_list,omitempty"`
	// Configuration for the [documents](https://docs.stripe.com/connect/supported-embedded-components/documents/) embedded component.
	Documents *AccountSessionComponentsDocumentsParams `form:"documents" json:"documents,omitempty"`
	// Configuration for the [export tax transactions](https://docs.stripe.com/connect/supported-embedded-components/export-tax-transactions/) embedded component.
	ExportTaxTransactions *AccountSessionComponentsExportTaxTransactionsParams `form:"export_tax_transactions" json:"export_tax_transactions,omitempty"`
	// Configuration for the [financial account](https://docs.stripe.com/connect/supported-embedded-components/financial-account/) embedded component.
	FinancialAccount *AccountSessionComponentsFinancialAccountParams `form:"financial_account" json:"financial_account,omitempty"`
	// Configuration for the [financial account rewards](https://docs.stripe.com/connect/supported-embedded-components/financial-account-rewards/) embedded component.
	FinancialAccountRewards *AccountSessionComponentsFinancialAccountRewardsParams `form:"financial_account_rewards" json:"financial_account_rewards,omitempty"`
	// Configuration for the [financial accounts](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts/) embedded component.
	FinancialAccounts *AccountSessionComponentsFinancialAccountsParams `form:"financial_accounts" json:"financial_accounts,omitempty"`
	// Configuration for the [financial accounts transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts-transactions/) embedded component.
	FinancialAccountsTransactions *AccountSessionComponentsFinancialAccountsTransactionsParams `form:"financial_accounts_transactions" json:"financial_accounts_transactions,omitempty"`
	// Configuration for the [financial account transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-account-transactions/) embedded component.
	FinancialAccountTransactions *AccountSessionComponentsFinancialAccountTransactionsParams `form:"financial_account_transactions" json:"financial_account_transactions,omitempty"`
	// Configuration for the [instant payouts promotion](https://docs.stripe.com/connect/supported-embedded-components/instant-payouts-promotion/) embedded component.
	InstantPayoutsPromotion *AccountSessionComponentsInstantPayoutsPromotionParams `form:"instant_payouts_promotion" json:"instant_payouts_promotion,omitempty"`
	// Configuration for the [issuing card](https://docs.stripe.com/connect/supported-embedded-components/issuing-card/) embedded component.
	IssuingCard *AccountSessionComponentsIssuingCardParams `form:"issuing_card" json:"issuing_card,omitempty"`
	// Configuration for the [issuing cards list](https://docs.stripe.com/connect/supported-embedded-components/issuing-cards-list/) embedded component.
	IssuingCardsList *AccountSessionComponentsIssuingCardsListParams `form:"issuing_cards_list" json:"issuing_cards_list,omitempty"`
	// Configuration for the [network cost passthrough report](https://docs.stripe.com/connect/supported-embedded-components/network-cost-passthrough-report/) embedded component.
	NetworkCostPassthroughReport *AccountSessionComponentsNetworkCostPassthroughReportParams `form:"network_cost_passthrough_report" json:"network_cost_passthrough_report,omitempty"`
	// Configuration for the [notification banner](https://docs.stripe.com/connect/supported-embedded-components/notification-banner/) embedded component.
	NotificationBanner *AccountSessionComponentsNotificationBannerParams `form:"notification_banner" json:"notification_banner,omitempty"`
	// Configuration for the [payment details](https://docs.stripe.com/connect/supported-embedded-components/payment-details/) embedded component.
	PaymentDetails *AccountSessionComponentsPaymentDetailsParams `form:"payment_details" json:"payment_details,omitempty"`
	// Configuration for the [payment disputes](https://docs.stripe.com/connect/supported-embedded-components/payment-disputes/) embedded component.
	PaymentDisputes *AccountSessionComponentsPaymentDisputesParams `form:"payment_disputes" json:"payment_disputes,omitempty"`
	// Configuration for the [payment method settings](https://docs.stripe.com/connect/supported-embedded-components/payment-method-settings/) embedded component.
	PaymentMethodSettings *AccountSessionComponentsPaymentMethodSettingsParams `form:"payment_method_settings" json:"payment_method_settings,omitempty"`
	// Configuration for the [payments](https://docs.stripe.com/connect/supported-embedded-components/payments/) embedded component.
	Payments *AccountSessionComponentsPaymentsParams `form:"payments" json:"payments,omitempty"`
	// Configuration for the [payout details](https://docs.stripe.com/connect/supported-embedded-components/payout-details/) embedded component.
	PayoutDetails *AccountSessionComponentsPayoutDetailsParams `form:"payout_details" json:"payout_details,omitempty"`
	// Configuration for the [payout reconciliation report](https://docs.stripe.com/connect/supported-embedded-components/financial-reports#payout-reconciliation-report) embedded component.
	PayoutReconciliationReport *AccountSessionComponentsPayoutReconciliationReportParams `form:"payout_reconciliation_report" json:"payout_reconciliation_report,omitempty"`
	// Configuration for the [payouts](https://docs.stripe.com/connect/supported-embedded-components/payouts/) embedded component.
	Payouts *AccountSessionComponentsPayoutsParams `form:"payouts" json:"payouts,omitempty"`
	// Configuration for the [payouts list](https://docs.stripe.com/connect/supported-embedded-components/payouts-list/) embedded component.
	PayoutsList *AccountSessionComponentsPayoutsListParams `form:"payouts_list" json:"payouts_list,omitempty"`
	// Configuration for the [product tax code selector](https://docs.stripe.com/connect/supported-embedded-components/product-tax-code-selector/) embedded component.
	ProductTaxCodeSelector *AccountSessionComponentsProductTaxCodeSelectorParams `form:"product_tax_code_selector" json:"product_tax_code_selector,omitempty"`
	// Configuration for the [recipients](https://docs.stripe.com/connect/supported-embedded-components/recipients/) embedded component.
	Recipients *AccountSessionComponentsRecipientsParams `form:"recipients" json:"recipients,omitempty"`
	// Configuration for the [recipients list](https://docs.stripe.com/connect/supported-embedded-components/recipients-list/) embedded component.
	RecipientsList *AccountSessionComponentsRecipientsListParams `form:"recipients_list" json:"recipients_list,omitempty"`
	// Configuration for the [reporting chart](https://docs.stripe.com/connect/supported-embedded-components/reporting-chart/) embedded component.
	ReportingChart *AccountSessionComponentsReportingChartParams `form:"reporting_chart" json:"reporting_chart,omitempty"`
	// Configuration for the [tax registrations](https://docs.stripe.com/connect/supported-embedded-components/tax-registrations/) embedded component.
	TaxRegistrations *AccountSessionComponentsTaxRegistrationsParams `form:"tax_registrations" json:"tax_registrations,omitempty"`
	// Configuration for the [tax settings](https://docs.stripe.com/connect/supported-embedded-components/tax-settings/) embedded component.
	TaxSettings *AccountSessionComponentsTaxSettingsParams `form:"tax_settings" json:"tax_settings,omitempty"`
	// Configuration for the [tax threshold monitoring](https://docs.stripe.com/connect/supported-embedded-components/tax-threshold-monitoring/) embedded component.
	TaxThresholdMonitoring *AccountSessionComponentsTaxThresholdMonitoringParams `form:"tax_threshold_monitoring" json:"tax_threshold_monitoring,omitempty"`
	// Configuration for the [Terminal hardware orders](https://docs.stripe.com/connect/supported-embedded-components/terminal-hardware-orders/) embedded component.
	TerminalHardwareOrders *AccountSessionComponentsTerminalHardwareOrdersParams `form:"terminal_hardware_orders" json:"terminal_hardware_orders,omitempty"`
	// Configuration for the [Terminal hardware shop](https://docs.stripe.com/connect/supported-embedded-components/terminal-hardware-shop/) embedded component.
	TerminalHardwareShop *AccountSessionComponentsTerminalHardwareShopParams `form:"terminal_hardware_shop" json:"terminal_hardware_shop,omitempty"`
}

// Creates an AccountSession object that includes a single-use token that the platform can use on their front-end to grant client-side API access.
type AccountSessionParams struct {
	Params `form:"*"`
	// The identifier of the account to create an Account Session for.
	Account *string `form:"account" json:"account"`
	// Each key of the dictionary represents an embedded component, and each embedded component maps to its configuration (e.g. whether it has been enabled or not).
	Components *AccountSessionComponentsParams `form:"components" json:"components"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *AccountSessionParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsAccountManagementFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
}

// Configuration for the [account management](https://docs.stripe.com/connect/supported-embedded-components/account-management/) embedded component.
type AccountSessionCreateComponentsAccountManagementParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsAccountManagementFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsAccountOnboardingFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
}

// Configuration for the [account onboarding](https://docs.stripe.com/connect/supported-embedded-components/account-onboarding/) embedded component.
type AccountSessionCreateComponentsAccountOnboardingParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsAccountOnboardingFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsAgenticCommerceSettingsFeaturesParams struct{}

// Configuration for the [agentic commerce settings](https://docs.stripe.com/connect/supported-embedded-components/agentic-commerce-settings/) embedded component.
type AccountSessionCreateComponentsAgenticCommerceSettingsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsAgenticCommerceSettingsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsAppInstallFeaturesParams struct {
	// The list of apps allowed to be enabled in the embedded component.
	AllowedApps []*string                                                          `form:"allowed_apps" json:"allowed_apps,omitempty"`
	UnsetFields []AccountSessionCreateComponentsAppInstallFeaturesParamsUnsetField `form:"-" json:"-"`
}

// AccountSessionCreateComponentsAppInstallFeaturesParamsUnsetField is the list of fields that can be cleared/unset on AccountSessionCreateComponentsAppInstallFeaturesParams.
type AccountSessionCreateComponentsAppInstallFeaturesParamsUnsetField string

const (
	AccountSessionCreateComponentsAppInstallFeaturesParamsUnsetFieldAllowedApps AccountSessionCreateComponentsAppInstallFeaturesParamsUnsetField = "allowed_apps"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSessionCreateComponentsAppInstallFeaturesParams) AddUnsetField(field AccountSessionCreateComponentsAppInstallFeaturesParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration for the [app install](https://docs.stripe.com/connect/supported-embedded-components/app-install/) embedded component.
type AccountSessionCreateComponentsAppInstallParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsAppInstallFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsAppViewportFeaturesParams struct {
	// The list of apps allowed to be enabled in the embedded component.
	AllowedApps []*string                                                           `form:"allowed_apps" json:"allowed_apps,omitempty"`
	UnsetFields []AccountSessionCreateComponentsAppViewportFeaturesParamsUnsetField `form:"-" json:"-"`
}

// AccountSessionCreateComponentsAppViewportFeaturesParamsUnsetField is the list of fields that can be cleared/unset on AccountSessionCreateComponentsAppViewportFeaturesParams.
type AccountSessionCreateComponentsAppViewportFeaturesParamsUnsetField string

const (
	AccountSessionCreateComponentsAppViewportFeaturesParamsUnsetFieldAllowedApps AccountSessionCreateComponentsAppViewportFeaturesParamsUnsetField = "allowed_apps"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *AccountSessionCreateComponentsAppViewportFeaturesParams) AddUnsetField(field AccountSessionCreateComponentsAppViewportFeaturesParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration for the [app viewport](https://docs.stripe.com/connect/supported-embedded-components/app-viewport/) embedded component.
type AccountSessionCreateComponentsAppViewportParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsAppViewportFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsBalanceReportFeaturesParams struct{}

// Configuration for the [balance report](https://docs.stripe.com/connect/supported-embedded-components/financial-reports#balance-report) embedded component.
type AccountSessionCreateComponentsBalanceReportParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsBalanceReportFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsBalancesFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow payout schedule to be changed. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	EditPayoutSchedule *bool `form:"edit_payout_schedule" json:"edit_payout_schedule,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
	// Whether instant payouts are enabled for this component.
	InstantPayouts *bool `form:"instant_payouts" json:"instant_payouts,omitempty"`
	// Whether to allow creation of standard payouts. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	StandardPayouts *bool `form:"standard_payouts" json:"standard_payouts,omitempty"`
}

// Configuration for the [balances](https://docs.stripe.com/connect/supported-embedded-components/balances/) embedded component.
type AccountSessionCreateComponentsBalancesParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsBalancesFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsBillsFeaturesParams struct {
	// Whether to allow bill management features.
	BillManagement *bool `form:"bill_management" json:"bill_management,omitempty"`
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
}

// Configuration for the [Bills](https://docs.stripe.com/connect/supported-embedded-components/bills/) embedded component.
type AccountSessionCreateComponentsBillsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsBillsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsBusinessProfileManagementFeaturesParams struct{}

// Configuration for the [Business profile management](https://docs.stripe.com/connect/supported-embedded-components/business-profile-management/) embedded component.
type AccountSessionCreateComponentsBusinessProfileManagementParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsBusinessProfileManagementFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsCapitalFinancingFeaturesParams struct{}

// Configuration for the [Capital financing](https://docs.stripe.com/connect/supported-embedded-components/capital-financing/) embedded component.
type AccountSessionCreateComponentsCapitalFinancingParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsCapitalFinancingFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsCapitalFinancingApplicationFeaturesParams struct{}

// Configuration for the [Capital financing application](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-application/) embedded component.
type AccountSessionCreateComponentsCapitalFinancingApplicationParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsCapitalFinancingApplicationFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsCapitalFinancingManualPaymentFeaturesParams struct{}

// Configuration for the [Capital financing manual payment](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-manual-payment/) embedded component.
type AccountSessionCreateComponentsCapitalFinancingManualPaymentParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsCapitalFinancingManualPaymentFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsCapitalFinancingPromotionFeaturesParams struct{}

// Configuration for the [Capital financing promotion](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-promotion/) embedded component.
type AccountSessionCreateComponentsCapitalFinancingPromotionParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsCapitalFinancingPromotionFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsCapitalOverviewFeaturesParams struct{}

// Configuration for the [Capital overview](https://docs.stripe.com/connect/supported-embedded-components/capital-overview/) embedded component.
type AccountSessionCreateComponentsCapitalOverviewParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsCapitalOverviewFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsCheckScanningFeaturesParams struct {
	CreateUSPaperCheckOnApplication *bool `form:"create_us_paper_check_on_application" json:"create_us_paper_check_on_application,omitempty"`
}

// Configuration for the [check scanning](https://docs.stripe.com/connect/supported-embedded-components/check-scanning/) embedded component.
type AccountSessionCreateComponentsCheckScanningParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsCheckScanningFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsDisputesListFeaturesParams struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments *bool `form:"capture_payments" json:"capture_payments,omitempty"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement *bool `form:"smart_disputes_management" json:"smart_disputes_management,omitempty"`
}

// Configuration for the [disputes list](https://docs.stripe.com/connect/supported-embedded-components/disputes-list/) embedded component.
type AccountSessionCreateComponentsDisputesListParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsDisputesListFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsDocumentsFeaturesParams struct{}

// Configuration for the [documents](https://docs.stripe.com/connect/supported-embedded-components/documents/) embedded component.
type AccountSessionCreateComponentsDocumentsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsDocumentsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsExportTaxTransactionsFeaturesParams struct{}

// Configuration for the [export tax transactions](https://docs.stripe.com/connect/supported-embedded-components/export-tax-transactions/) embedded component.
type AccountSessionCreateComponentsExportTaxTransactionsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsExportTaxTransactionsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsFinancialAccountFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
	// Whether to allow transferring balance.
	TransferBalance *bool `form:"transfer_balance" json:"transfer_balance,omitempty"`
}

// Configuration for the [financial account](https://docs.stripe.com/connect/supported-embedded-components/financial-account/) embedded component.
type AccountSessionCreateComponentsFinancialAccountParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsFinancialAccountFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsFinancialAccountRewardsFeaturesParams struct{}

// Configuration for the [financial account rewards](https://docs.stripe.com/connect/supported-embedded-components/financial-account-rewards/) embedded component.
type AccountSessionCreateComponentsFinancialAccountRewardsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsFinancialAccountRewardsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsFinancialAccountTransactionsFeaturesParams struct {
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement *bool `form:"card_spend_dispute_management" json:"card_spend_dispute_management,omitempty"`
}

// Configuration for the [financial account transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-account-transactions/) embedded component.
type AccountSessionCreateComponentsFinancialAccountTransactionsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsFinancialAccountTransactionsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsFinancialAccountsFeaturesParams struct {
	// Whether to allow bill management features.
	BillManagement *bool `form:"bill_management" json:"bill_management,omitempty"`
	// Whether to allow card management features.
	CardManagement *bool `form:"card_management" json:"card_management,omitempty"`
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow payout schedule to be changed. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	EditPayoutSchedule *bool `form:"edit_payout_schedule" json:"edit_payout_schedule,omitempty"`
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
}

// Configuration for the [financial accounts](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts/) embedded component.
type AccountSessionCreateComponentsFinancialAccountsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsFinancialAccountsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsFinancialAccountsTransactionsFeaturesParams struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments *bool `form:"capture_payments" json:"capture_payments,omitempty"`
	// Whether to allow card management features.
	CardManagement *bool `form:"card_management" json:"card_management,omitempty"`
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement *bool `form:"card_spend_dispute_management" json:"card_spend_dispute_management,omitempty"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
}

// Configuration for the [financial accounts transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts-transactions/) embedded component.
type AccountSessionCreateComponentsFinancialAccountsTransactionsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsFinancialAccountsTransactionsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsInstantPayoutsPromotionFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
	// Whether instant payouts are enabled for this component.
	InstantPayouts *bool `form:"instant_payouts" json:"instant_payouts,omitempty"`
}

// Configuration for the [instant payouts promotion](https://docs.stripe.com/connect/supported-embedded-components/instant-payouts-promotion/) embedded component.
type AccountSessionCreateComponentsInstantPayoutsPromotionParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsInstantPayoutsPromotionFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsIssuingCardFeaturesParams struct {
	// Whether to allow cardholder management features.
	CardholderManagement *bool `form:"cardholder_management" json:"cardholder_management,omitempty"`
	// Whether to allow card management features.
	CardManagement *bool `form:"card_management" json:"card_management,omitempty"`
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement *bool `form:"card_spend_dispute_management" json:"card_spend_dispute_management,omitempty"`
	// Whether to allow spend control management features.
	SpendControlManagement *bool `form:"spend_control_management" json:"spend_control_management,omitempty"`
}

// Configuration for the [issuing card](https://docs.stripe.com/connect/supported-embedded-components/issuing-card/) embedded component.
type AccountSessionCreateComponentsIssuingCardParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsIssuingCardFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsIssuingCardsListFeaturesParams struct {
	// Whether to allow cardholder management features.
	CardholderManagement *bool `form:"cardholder_management" json:"cardholder_management,omitempty"`
	// Whether to allow card management features.
	CardManagement *bool `form:"card_management" json:"card_management,omitempty"`
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement *bool `form:"card_spend_dispute_management" json:"card_spend_dispute_management,omitempty"`
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow spend control management features.
	SpendControlManagement *bool `form:"spend_control_management" json:"spend_control_management,omitempty"`
}

// Configuration for the [issuing cards list](https://docs.stripe.com/connect/supported-embedded-components/issuing-cards-list/) embedded component.
type AccountSessionCreateComponentsIssuingCardsListParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsIssuingCardsListFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsNetworkCostPassthroughReportFeaturesParams struct{}

// Configuration for the [network cost passthrough report](https://docs.stripe.com/connect/supported-embedded-components/network-cost-passthrough-report/) embedded component.
type AccountSessionCreateComponentsNetworkCostPassthroughReportParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsNetworkCostPassthroughReportFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsNotificationBannerFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
}

// Configuration for the [notification banner](https://docs.stripe.com/connect/supported-embedded-components/notification-banner/) embedded component.
type AccountSessionCreateComponentsNotificationBannerParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsNotificationBannerFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsPaymentDetailsFeaturesParams struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments *bool `form:"capture_payments" json:"capture_payments,omitempty"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement *bool `form:"smart_disputes_management" json:"smart_disputes_management,omitempty"`
}

// Configuration for the [payment details](https://docs.stripe.com/connect/supported-embedded-components/payment-details/) embedded component.
type AccountSessionCreateComponentsPaymentDetailsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsPaymentDetailsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsPaymentDisputesFeaturesParams struct {
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement *bool `form:"smart_disputes_management" json:"smart_disputes_management,omitempty"`
}

// Configuration for the [payment disputes](https://docs.stripe.com/connect/supported-embedded-components/payment-disputes/) embedded component.
type AccountSessionCreateComponentsPaymentDisputesParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsPaymentDisputesFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsPaymentMethodSettingsFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
}

// Configuration for the [payment method settings](https://docs.stripe.com/connect/supported-embedded-components/payment-method-settings/) embedded component.
type AccountSessionCreateComponentsPaymentMethodSettingsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsPaymentMethodSettingsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsPaymentsFeaturesParams struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments *bool `form:"capture_payments" json:"capture_payments,omitempty"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement *bool `form:"destination_on_behalf_of_charge_management" json:"destination_on_behalf_of_charge_management,omitempty"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement *bool `form:"dispute_management" json:"dispute_management,omitempty"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement *bool `form:"refund_management" json:"refund_management,omitempty"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement *bool `form:"smart_disputes_management" json:"smart_disputes_management,omitempty"`
}

// Configuration for the [payments](https://docs.stripe.com/connect/supported-embedded-components/payments/) embedded component.
type AccountSessionCreateComponentsPaymentsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsPaymentsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsPayoutDetailsFeaturesParams struct{}

// Configuration for the [payout details](https://docs.stripe.com/connect/supported-embedded-components/payout-details/) embedded component.
type AccountSessionCreateComponentsPayoutDetailsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsPayoutDetailsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsPayoutReconciliationReportFeaturesParams struct{}

// Configuration for the [payout reconciliation report](https://docs.stripe.com/connect/supported-embedded-components/financial-reports#payout-reconciliation-report) embedded component.
type AccountSessionCreateComponentsPayoutReconciliationReportParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsPayoutReconciliationReportFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsPayoutsFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow payout schedule to be changed. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	EditPayoutSchedule *bool `form:"edit_payout_schedule" json:"edit_payout_schedule,omitempty"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection *bool `form:"external_account_collection" json:"external_account_collection,omitempty"`
	// Whether instant payouts are enabled for this component.
	InstantPayouts *bool `form:"instant_payouts" json:"instant_payouts,omitempty"`
	// Whether to allow creation of standard payouts. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	StandardPayouts *bool `form:"standard_payouts" json:"standard_payouts,omitempty"`
}

// Configuration for the [payouts](https://docs.stripe.com/connect/supported-embedded-components/payouts/) embedded component.
type AccountSessionCreateComponentsPayoutsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsPayoutsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsPayoutsListFeaturesParams struct{}

// Configuration for the [payouts list](https://docs.stripe.com/connect/supported-embedded-components/payouts-list/) embedded component.
type AccountSessionCreateComponentsPayoutsListParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsPayoutsListFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsProductTaxCodeSelectorFeaturesParams struct{}

// Configuration for the [product tax code selector](https://docs.stripe.com/connect/supported-embedded-components/product-tax-code-selector/) embedded component.
type AccountSessionCreateComponentsProductTaxCodeSelectorParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsProductTaxCodeSelectorFeaturesParams `form:"features" json:"features,omitempty"`
}
type AccountSessionCreateComponentsRecipientsFeaturesParams struct {
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
}

// Configuration for the [recipients](https://docs.stripe.com/connect/supported-embedded-components/recipients/) embedded component.
type AccountSessionCreateComponentsRecipientsParams struct {
	// Whether the embedded component is enabled.
	Enabled  *bool                                                   `form:"enabled" json:"enabled"`
	Features *AccountSessionCreateComponentsRecipientsFeaturesParams `form:"features" json:"features,omitempty"`
}

// The list of features enabled in the embedded component.
type AccountSessionCreateComponentsRecipientsListFeaturesParams struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication *bool `form:"disable_stripe_user_authentication" json:"disable_stripe_user_authentication,omitempty"`
	// Whether to allow sending money.
	SendMoney *bool `form:"send_money" json:"send_money,omitempty"`
}

// Configuration for the [recipients list](https://docs.stripe.com/connect/supported-embedded-components/recipients-list/) embedded component.
type AccountSessionCreateComponentsRecipientsListParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// The list of features enabled in the embedded component.
	Features *AccountSessionCreateComponentsRecipientsListFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsReportingChartFeaturesParams struct{}

// Configuration for the [reporting chart](https://docs.stripe.com/connect/supported-embedded-components/reporting-chart/) embedded component.
type AccountSessionCreateComponentsReportingChartParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsReportingChartFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsTaxRegistrationsFeaturesParams struct{}

// Configuration for the [tax registrations](https://docs.stripe.com/connect/supported-embedded-components/tax-registrations/) embedded component.
type AccountSessionCreateComponentsTaxRegistrationsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsTaxRegistrationsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsTaxSettingsFeaturesParams struct{}

// Configuration for the [tax settings](https://docs.stripe.com/connect/supported-embedded-components/tax-settings/) embedded component.
type AccountSessionCreateComponentsTaxSettingsParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsTaxSettingsFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsTaxThresholdMonitoringFeaturesParams struct{}

// Configuration for the [tax threshold monitoring](https://docs.stripe.com/connect/supported-embedded-components/tax-threshold-monitoring/) embedded component.
type AccountSessionCreateComponentsTaxThresholdMonitoringParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsTaxThresholdMonitoringFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsTerminalHardwareOrdersFeaturesParams struct{}

// Configuration for the [Terminal hardware orders](https://docs.stripe.com/connect/supported-embedded-components/terminal-hardware-orders/) embedded component.
type AccountSessionCreateComponentsTerminalHardwareOrdersParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsTerminalHardwareOrdersFeaturesParams `form:"features" json:"features,omitempty"`
}

// An empty list, because this embedded component has no features.
type AccountSessionCreateComponentsTerminalHardwareShopFeaturesParams struct{}

// Configuration for the [Terminal hardware shop](https://docs.stripe.com/connect/supported-embedded-components/terminal-hardware-shop/) embedded component.
type AccountSessionCreateComponentsTerminalHardwareShopParams struct {
	// Whether the embedded component is enabled.
	Enabled *bool `form:"enabled" json:"enabled"`
	// An empty list, because this embedded component has no features.
	Features *AccountSessionCreateComponentsTerminalHardwareShopFeaturesParams `form:"features" json:"features,omitempty"`
}

// Each key of the dictionary represents an embedded component, and each embedded component maps to its configuration (e.g. whether it has been enabled or not).
type AccountSessionCreateComponentsParams struct {
	// Configuration for the [account management](https://docs.stripe.com/connect/supported-embedded-components/account-management/) embedded component.
	AccountManagement *AccountSessionCreateComponentsAccountManagementParams `form:"account_management" json:"account_management,omitempty"`
	// Configuration for the [account onboarding](https://docs.stripe.com/connect/supported-embedded-components/account-onboarding/) embedded component.
	AccountOnboarding *AccountSessionCreateComponentsAccountOnboardingParams `form:"account_onboarding" json:"account_onboarding,omitempty"`
	// Configuration for the [agentic commerce settings](https://docs.stripe.com/connect/supported-embedded-components/agentic-commerce-settings/) embedded component.
	AgenticCommerceSettings *AccountSessionCreateComponentsAgenticCommerceSettingsParams `form:"agentic_commerce_settings" json:"agentic_commerce_settings,omitempty"`
	// Configuration for the [app install](https://docs.stripe.com/connect/supported-embedded-components/app-install/) embedded component.
	AppInstall *AccountSessionCreateComponentsAppInstallParams `form:"app_install" json:"app_install,omitempty"`
	// Configuration for the [app viewport](https://docs.stripe.com/connect/supported-embedded-components/app-viewport/) embedded component.
	AppViewport *AccountSessionCreateComponentsAppViewportParams `form:"app_viewport" json:"app_viewport,omitempty"`
	// Configuration for the [balance report](https://docs.stripe.com/connect/supported-embedded-components/financial-reports#balance-report) embedded component.
	BalanceReport *AccountSessionCreateComponentsBalanceReportParams `form:"balance_report" json:"balance_report,omitempty"`
	// Configuration for the [balances](https://docs.stripe.com/connect/supported-embedded-components/balances/) embedded component.
	Balances *AccountSessionCreateComponentsBalancesParams `form:"balances" json:"balances,omitempty"`
	// Configuration for the [Bills](https://docs.stripe.com/connect/supported-embedded-components/bills/) embedded component.
	Bills *AccountSessionCreateComponentsBillsParams `form:"bills" json:"bills,omitempty"`
	// Configuration for the [Business profile management](https://docs.stripe.com/connect/supported-embedded-components/business-profile-management/) embedded component.
	BusinessProfileManagement *AccountSessionCreateComponentsBusinessProfileManagementParams `form:"business_profile_management" json:"business_profile_management,omitempty"`
	// Configuration for the [Capital financing](https://docs.stripe.com/connect/supported-embedded-components/capital-financing/) embedded component.
	CapitalFinancing *AccountSessionCreateComponentsCapitalFinancingParams `form:"capital_financing" json:"capital_financing,omitempty"`
	// Configuration for the [Capital financing application](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-application/) embedded component.
	CapitalFinancingApplication *AccountSessionCreateComponentsCapitalFinancingApplicationParams `form:"capital_financing_application" json:"capital_financing_application,omitempty"`
	// Configuration for the [Capital financing manual payment](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-manual-payment/) embedded component.
	CapitalFinancingManualPayment *AccountSessionCreateComponentsCapitalFinancingManualPaymentParams `form:"capital_financing_manual_payment" json:"capital_financing_manual_payment,omitempty"`
	// Configuration for the [Capital financing promotion](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-promotion/) embedded component.
	CapitalFinancingPromotion *AccountSessionCreateComponentsCapitalFinancingPromotionParams `form:"capital_financing_promotion" json:"capital_financing_promotion,omitempty"`
	// Configuration for the [Capital overview](https://docs.stripe.com/connect/supported-embedded-components/capital-overview/) embedded component.
	CapitalOverview *AccountSessionCreateComponentsCapitalOverviewParams `form:"capital_overview" json:"capital_overview,omitempty"`
	// Configuration for the [check scanning](https://docs.stripe.com/connect/supported-embedded-components/check-scanning/) embedded component.
	CheckScanning *AccountSessionCreateComponentsCheckScanningParams `form:"check_scanning" json:"check_scanning,omitempty"`
	// Configuration for the [disputes list](https://docs.stripe.com/connect/supported-embedded-components/disputes-list/) embedded component.
	DisputesList *AccountSessionCreateComponentsDisputesListParams `form:"disputes_list" json:"disputes_list,omitempty"`
	// Configuration for the [documents](https://docs.stripe.com/connect/supported-embedded-components/documents/) embedded component.
	Documents *AccountSessionCreateComponentsDocumentsParams `form:"documents" json:"documents,omitempty"`
	// Configuration for the [export tax transactions](https://docs.stripe.com/connect/supported-embedded-components/export-tax-transactions/) embedded component.
	ExportTaxTransactions *AccountSessionCreateComponentsExportTaxTransactionsParams `form:"export_tax_transactions" json:"export_tax_transactions,omitempty"`
	// Configuration for the [financial account](https://docs.stripe.com/connect/supported-embedded-components/financial-account/) embedded component.
	FinancialAccount *AccountSessionCreateComponentsFinancialAccountParams `form:"financial_account" json:"financial_account,omitempty"`
	// Configuration for the [financial account rewards](https://docs.stripe.com/connect/supported-embedded-components/financial-account-rewards/) embedded component.
	FinancialAccountRewards *AccountSessionCreateComponentsFinancialAccountRewardsParams `form:"financial_account_rewards" json:"financial_account_rewards,omitempty"`
	// Configuration for the [financial accounts](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts/) embedded component.
	FinancialAccounts *AccountSessionCreateComponentsFinancialAccountsParams `form:"financial_accounts" json:"financial_accounts,omitempty"`
	// Configuration for the [financial accounts transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts-transactions/) embedded component.
	FinancialAccountsTransactions *AccountSessionCreateComponentsFinancialAccountsTransactionsParams `form:"financial_accounts_transactions" json:"financial_accounts_transactions,omitempty"`
	// Configuration for the [financial account transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-account-transactions/) embedded component.
	FinancialAccountTransactions *AccountSessionCreateComponentsFinancialAccountTransactionsParams `form:"financial_account_transactions" json:"financial_account_transactions,omitempty"`
	// Configuration for the [instant payouts promotion](https://docs.stripe.com/connect/supported-embedded-components/instant-payouts-promotion/) embedded component.
	InstantPayoutsPromotion *AccountSessionCreateComponentsInstantPayoutsPromotionParams `form:"instant_payouts_promotion" json:"instant_payouts_promotion,omitempty"`
	// Configuration for the [issuing card](https://docs.stripe.com/connect/supported-embedded-components/issuing-card/) embedded component.
	IssuingCard *AccountSessionCreateComponentsIssuingCardParams `form:"issuing_card" json:"issuing_card,omitempty"`
	// Configuration for the [issuing cards list](https://docs.stripe.com/connect/supported-embedded-components/issuing-cards-list/) embedded component.
	IssuingCardsList *AccountSessionCreateComponentsIssuingCardsListParams `form:"issuing_cards_list" json:"issuing_cards_list,omitempty"`
	// Configuration for the [network cost passthrough report](https://docs.stripe.com/connect/supported-embedded-components/network-cost-passthrough-report/) embedded component.
	NetworkCostPassthroughReport *AccountSessionCreateComponentsNetworkCostPassthroughReportParams `form:"network_cost_passthrough_report" json:"network_cost_passthrough_report,omitempty"`
	// Configuration for the [notification banner](https://docs.stripe.com/connect/supported-embedded-components/notification-banner/) embedded component.
	NotificationBanner *AccountSessionCreateComponentsNotificationBannerParams `form:"notification_banner" json:"notification_banner,omitempty"`
	// Configuration for the [payment details](https://docs.stripe.com/connect/supported-embedded-components/payment-details/) embedded component.
	PaymentDetails *AccountSessionCreateComponentsPaymentDetailsParams `form:"payment_details" json:"payment_details,omitempty"`
	// Configuration for the [payment disputes](https://docs.stripe.com/connect/supported-embedded-components/payment-disputes/) embedded component.
	PaymentDisputes *AccountSessionCreateComponentsPaymentDisputesParams `form:"payment_disputes" json:"payment_disputes,omitempty"`
	// Configuration for the [payment method settings](https://docs.stripe.com/connect/supported-embedded-components/payment-method-settings/) embedded component.
	PaymentMethodSettings *AccountSessionCreateComponentsPaymentMethodSettingsParams `form:"payment_method_settings" json:"payment_method_settings,omitempty"`
	// Configuration for the [payments](https://docs.stripe.com/connect/supported-embedded-components/payments/) embedded component.
	Payments *AccountSessionCreateComponentsPaymentsParams `form:"payments" json:"payments,omitempty"`
	// Configuration for the [payout details](https://docs.stripe.com/connect/supported-embedded-components/payout-details/) embedded component.
	PayoutDetails *AccountSessionCreateComponentsPayoutDetailsParams `form:"payout_details" json:"payout_details,omitempty"`
	// Configuration for the [payout reconciliation report](https://docs.stripe.com/connect/supported-embedded-components/financial-reports#payout-reconciliation-report) embedded component.
	PayoutReconciliationReport *AccountSessionCreateComponentsPayoutReconciliationReportParams `form:"payout_reconciliation_report" json:"payout_reconciliation_report,omitempty"`
	// Configuration for the [payouts](https://docs.stripe.com/connect/supported-embedded-components/payouts/) embedded component.
	Payouts *AccountSessionCreateComponentsPayoutsParams `form:"payouts" json:"payouts,omitempty"`
	// Configuration for the [payouts list](https://docs.stripe.com/connect/supported-embedded-components/payouts-list/) embedded component.
	PayoutsList *AccountSessionCreateComponentsPayoutsListParams `form:"payouts_list" json:"payouts_list,omitempty"`
	// Configuration for the [product tax code selector](https://docs.stripe.com/connect/supported-embedded-components/product-tax-code-selector/) embedded component.
	ProductTaxCodeSelector *AccountSessionCreateComponentsProductTaxCodeSelectorParams `form:"product_tax_code_selector" json:"product_tax_code_selector,omitempty"`
	// Configuration for the [recipients](https://docs.stripe.com/connect/supported-embedded-components/recipients/) embedded component.
	Recipients *AccountSessionCreateComponentsRecipientsParams `form:"recipients" json:"recipients,omitempty"`
	// Configuration for the [recipients list](https://docs.stripe.com/connect/supported-embedded-components/recipients-list/) embedded component.
	RecipientsList *AccountSessionCreateComponentsRecipientsListParams `form:"recipients_list" json:"recipients_list,omitempty"`
	// Configuration for the [reporting chart](https://docs.stripe.com/connect/supported-embedded-components/reporting-chart/) embedded component.
	ReportingChart *AccountSessionCreateComponentsReportingChartParams `form:"reporting_chart" json:"reporting_chart,omitempty"`
	// Configuration for the [tax registrations](https://docs.stripe.com/connect/supported-embedded-components/tax-registrations/) embedded component.
	TaxRegistrations *AccountSessionCreateComponentsTaxRegistrationsParams `form:"tax_registrations" json:"tax_registrations,omitempty"`
	// Configuration for the [tax settings](https://docs.stripe.com/connect/supported-embedded-components/tax-settings/) embedded component.
	TaxSettings *AccountSessionCreateComponentsTaxSettingsParams `form:"tax_settings" json:"tax_settings,omitempty"`
	// Configuration for the [tax threshold monitoring](https://docs.stripe.com/connect/supported-embedded-components/tax-threshold-monitoring/) embedded component.
	TaxThresholdMonitoring *AccountSessionCreateComponentsTaxThresholdMonitoringParams `form:"tax_threshold_monitoring" json:"tax_threshold_monitoring,omitempty"`
	// Configuration for the [Terminal hardware orders](https://docs.stripe.com/connect/supported-embedded-components/terminal-hardware-orders/) embedded component.
	TerminalHardwareOrders *AccountSessionCreateComponentsTerminalHardwareOrdersParams `form:"terminal_hardware_orders" json:"terminal_hardware_orders,omitempty"`
	// Configuration for the [Terminal hardware shop](https://docs.stripe.com/connect/supported-embedded-components/terminal-hardware-shop/) embedded component.
	TerminalHardwareShop *AccountSessionCreateComponentsTerminalHardwareShopParams `form:"terminal_hardware_shop" json:"terminal_hardware_shop,omitempty"`
}

// Creates an AccountSession object that includes a single-use token that the platform can use on their front-end to grant client-side API access.
type AccountSessionCreateParams struct {
	Params `form:"*"`
	// The identifier of the account to create an Account Session for.
	Account *string `form:"account" json:"account"`
	// Each key of the dictionary represents an embedded component, and each embedded component maps to its configuration (e.g. whether it has been enabled or not).
	Components *AccountSessionCreateComponentsParams `form:"components" json:"components"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *AccountSessionCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

type AccountSessionComponentsAccountManagementFeatures struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection bool `json:"external_account_collection"`
}
type AccountSessionComponentsAccountManagement struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                               `json:"enabled"`
	Features *AccountSessionComponentsAccountManagementFeatures `json:"features"`
}
type AccountSessionComponentsAccountOnboardingFeatures struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection bool `json:"external_account_collection"`
}
type AccountSessionComponentsAccountOnboarding struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                               `json:"enabled"`
	Features *AccountSessionComponentsAccountOnboardingFeatures `json:"features"`
}
type AccountSessionComponentsAgenticCommerceSettingsFeatures struct{}

// Configuration for the [agentic commerce settings](https://docs.stripe.com/connect/supported-embedded-components/agentic-commerce-settings/) embedded component.
type AccountSessionComponentsAgenticCommerceSettings struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                     `json:"enabled"`
	Features *AccountSessionComponentsAgenticCommerceSettingsFeatures `json:"features"`
}
type AccountSessionComponentsBalanceReportFeatures struct{}
type AccountSessionComponentsBalanceReport struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                           `json:"enabled"`
	Features *AccountSessionComponentsBalanceReportFeatures `json:"features"`
}
type AccountSessionComponentsBalancesFeatures struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether to allow payout schedule to be changed. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	EditPayoutSchedule bool `json:"edit_payout_schedule"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection bool `json:"external_account_collection"`
	// Whether to allow creation of instant payouts. The default value is `enabled` when Stripe is responsible for negative account balances, and `use_dashboard_rules` otherwise.
	InstantPayouts bool `json:"instant_payouts"`
	// Whether to allow creation of standard payouts. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	StandardPayouts bool `json:"standard_payouts"`
}
type AccountSessionComponentsBalances struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                      `json:"enabled"`
	Features *AccountSessionComponentsBalancesFeatures `json:"features"`
}
type AccountSessionComponentsBillsFeatures struct {
	// Whether to enable the bill management feature that grants access to bill creation and payment.
	BillManagement bool `json:"bill_management"`
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether to enable the send money feature that grants access to bill creation and payment.
	SendMoney bool `json:"send_money"`
}

// Configuration for the [Bills](https://docs.stripe.com/connect/supported-embedded-components/bills/) embedded component.
type AccountSessionComponentsBills struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                   `json:"enabled"`
	Features *AccountSessionComponentsBillsFeatures `json:"features"`
}
type AccountSessionComponentsBusinessProfileManagementFeatures struct{}

// Configuration for the [Business profile management](https://docs.stripe.com/connect/supported-embedded-components/business-profile-management/) embedded component.
type AccountSessionComponentsBusinessProfileManagement struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                       `json:"enabled"`
	Features *AccountSessionComponentsBusinessProfileManagementFeatures `json:"features"`
}
type AccountSessionComponentsCapitalFinancingFeatures struct{}
type AccountSessionComponentsCapitalFinancing struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                              `json:"enabled"`
	Features *AccountSessionComponentsCapitalFinancingFeatures `json:"features"`
}
type AccountSessionComponentsCapitalFinancingApplicationFeatures struct{}
type AccountSessionComponentsCapitalFinancingApplication struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                         `json:"enabled"`
	Features *AccountSessionComponentsCapitalFinancingApplicationFeatures `json:"features"`
}
type AccountSessionComponentsCapitalFinancingManualPaymentFeatures struct{}

// Configuration for the [Capital financing manual payment](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-manual-payment/) embedded component.
type AccountSessionComponentsCapitalFinancingManualPayment struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                           `json:"enabled"`
	Features *AccountSessionComponentsCapitalFinancingManualPaymentFeatures `json:"features"`
}
type AccountSessionComponentsCapitalFinancingPromotionFeatures struct{}
type AccountSessionComponentsCapitalFinancingPromotion struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                       `json:"enabled"`
	Features *AccountSessionComponentsCapitalFinancingPromotionFeatures `json:"features"`
}
type AccountSessionComponentsCheckScanningFeatures struct{}

// Configuration for the [check scanning](https://docs.stripe.com/connect/supported-embedded-components/check-scanning/) embedded component.
type AccountSessionComponentsCheckScanning struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                           `json:"enabled"`
	Features *AccountSessionComponentsCheckScanningFeatures `json:"features"`
}
type AccountSessionComponentsDisputesListFeatures struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments bool `json:"capture_payments"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement bool `json:"destination_on_behalf_of_charge_management"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement bool `json:"dispute_management"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement bool `json:"refund_management"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement bool `json:"smart_disputes_management"`
}
type AccountSessionComponentsDisputesList struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                          `json:"enabled"`
	Features *AccountSessionComponentsDisputesListFeatures `json:"features"`
}
type AccountSessionComponentsDocumentsFeatures struct{}
type AccountSessionComponentsDocuments struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                       `json:"enabled"`
	Features *AccountSessionComponentsDocumentsFeatures `json:"features"`
}
type AccountSessionComponentsExportTaxTransactionsFeatures struct{}
type AccountSessionComponentsExportTaxTransactions struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                   `json:"enabled"`
	Features *AccountSessionComponentsExportTaxTransactionsFeatures `json:"features"`
}
type AccountSessionComponentsFinancialAccountFeatures struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection bool `json:"external_account_collection"`
	// Whether to allow sending money.
	SendMoney bool `json:"send_money"`
	// Whether to allow transferring balance.
	TransferBalance bool `json:"transfer_balance"`
}
type AccountSessionComponentsFinancialAccount struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                              `json:"enabled"`
	Features *AccountSessionComponentsFinancialAccountFeatures `json:"features"`
}
type AccountSessionComponentsFinancialAccountRewardsFeatures struct{}

// Configuration for the [financial account rewards](https://docs.stripe.com/connect/supported-embedded-components/financial-account-rewards/) embedded component.
type AccountSessionComponentsFinancialAccountRewards struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                     `json:"enabled"`
	Features *AccountSessionComponentsFinancialAccountRewardsFeatures `json:"features"`
}
type AccountSessionComponentsFinancialAccountTransactionsFeatures struct {
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement bool `json:"card_spend_dispute_management"`
}
type AccountSessionComponentsFinancialAccountTransactions struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                          `json:"enabled"`
	Features *AccountSessionComponentsFinancialAccountTransactionsFeatures `json:"features"`
}
type AccountSessionComponentsFinancialAccountsFeatures struct {
	// Whether to allow bill management features.
	BillManagement bool `json:"bill_management"`
	// Whether to allow card management features.
	CardManagement bool `json:"card_management"`
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether to allow payout schedule to be changed. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	EditPayoutSchedule bool `json:"edit_payout_schedule"`
	// Whether to enable the send money feature that grants access to the v2 CreateOutboundPayment API.
	SendMoney bool `json:"send_money"`
}

// Configuration for the [financial accounts](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts/) embedded component.
type AccountSessionComponentsFinancialAccounts struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                               `json:"enabled"`
	Features *AccountSessionComponentsFinancialAccountsFeatures `json:"features"`
}
type AccountSessionComponentsFinancialAccountsTransactionsFeatures struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments bool `json:"capture_payments"`
	// Whether to allow card management features.
	CardManagement bool `json:"card_management"`
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement bool `json:"card_spend_dispute_management"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement bool `json:"destination_on_behalf_of_charge_management"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement bool `json:"dispute_management"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement bool `json:"refund_management"`
}

// Configuration for the [financial accounts transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts-transactions/) embedded component.
type AccountSessionComponentsFinancialAccountsTransactions struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                           `json:"enabled"`
	Features *AccountSessionComponentsFinancialAccountsTransactionsFeatures `json:"features"`
}
type AccountSessionComponentsInstantPayoutsPromotionFeatures struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection bool `json:"external_account_collection"`
	// Whether to allow creation of instant payouts. The default value is `enabled` when Stripe is responsible for negative account balances, and `use_dashboard_rules` otherwise.
	InstantPayouts bool `json:"instant_payouts"`
}
type AccountSessionComponentsInstantPayoutsPromotion struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                     `json:"enabled"`
	Features *AccountSessionComponentsInstantPayoutsPromotionFeatures `json:"features"`
}
type AccountSessionComponentsIssuingCardFeatures struct {
	// Whether to allow cardholder management features.
	CardholderManagement bool `json:"cardholder_management"`
	// Whether to allow card management features.
	CardManagement bool `json:"card_management"`
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement bool `json:"card_spend_dispute_management"`
	// Whether to allow spend control management features.
	SpendControlManagement bool `json:"spend_control_management"`
}
type AccountSessionComponentsIssuingCard struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                         `json:"enabled"`
	Features *AccountSessionComponentsIssuingCardFeatures `json:"features"`
}
type AccountSessionComponentsIssuingCardsListFeatures struct {
	// Whether to allow cardholder management features.
	CardholderManagement bool `json:"cardholder_management"`
	// Whether to allow card management features.
	CardManagement bool `json:"card_management"`
	// Whether to allow card spend dispute management features.
	CardSpendDisputeManagement bool `json:"card_spend_dispute_management"`
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether to allow spend control management features.
	SpendControlManagement bool `json:"spend_control_management"`
}
type AccountSessionComponentsIssuingCardsList struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                              `json:"enabled"`
	Features *AccountSessionComponentsIssuingCardsListFeatures `json:"features"`
}
type AccountSessionComponentsNetworkCostPassthroughReportFeatures struct{}

// Configuration for the [network cost passthrough report](https://docs.stripe.com/connect/supported-embedded-components/network-cost-passthrough-report/) embedded component.
type AccountSessionComponentsNetworkCostPassthroughReport struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                          `json:"enabled"`
	Features *AccountSessionComponentsNetworkCostPassthroughReportFeatures `json:"features"`
}
type AccountSessionComponentsNotificationBannerFeatures struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection bool `json:"external_account_collection"`
}
type AccountSessionComponentsNotificationBanner struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                `json:"enabled"`
	Features *AccountSessionComponentsNotificationBannerFeatures `json:"features"`
}
type AccountSessionComponentsPaymentDetailsFeatures struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments bool `json:"capture_payments"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement bool `json:"destination_on_behalf_of_charge_management"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement bool `json:"dispute_management"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement bool `json:"refund_management"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement bool `json:"smart_disputes_management"`
}
type AccountSessionComponentsPaymentDetails struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                            `json:"enabled"`
	Features *AccountSessionComponentsPaymentDetailsFeatures `json:"features"`
}
type AccountSessionComponentsPaymentDisputesFeatures struct {
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement bool `json:"destination_on_behalf_of_charge_management"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement bool `json:"dispute_management"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement bool `json:"refund_management"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement bool `json:"smart_disputes_management"`
}
type AccountSessionComponentsPaymentDisputes struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                             `json:"enabled"`
	Features *AccountSessionComponentsPaymentDisputesFeatures `json:"features"`
}
type AccountSessionComponentsPaymentMethodSettingsFeatures struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
}
type AccountSessionComponentsPaymentMethodSettings struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                   `json:"enabled"`
	Features *AccountSessionComponentsPaymentMethodSettingsFeatures `json:"features"`
}
type AccountSessionComponentsPaymentsFeatures struct {
	// Whether to allow capturing and cancelling payment intents. This is `true` by default.
	CapturePayments bool `json:"capture_payments"`
	// Whether connected accounts can manage destination charges that are created on behalf of them. This is `false` by default.
	DestinationOnBehalfOfChargeManagement bool `json:"destination_on_behalf_of_charge_management"`
	// Whether responding to disputes is enabled, including submitting evidence and accepting disputes. This is `true` by default.
	DisputeManagement bool `json:"dispute_management"`
	// Whether sending refunds is enabled. This is `true` by default.
	RefundManagement bool `json:"refund_management"`
	// Whether to allow connected accounts to submit disputes using Smart Disputes. Defaults to the value of `dispute_management`.
	SmartDisputesManagement bool `json:"smart_disputes_management"`
}
type AccountSessionComponentsPayments struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                      `json:"enabled"`
	Features *AccountSessionComponentsPaymentsFeatures `json:"features"`
}
type AccountSessionComponentsPayoutDetailsFeatures struct{}
type AccountSessionComponentsPayoutDetails struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                           `json:"enabled"`
	Features *AccountSessionComponentsPayoutDetailsFeatures `json:"features"`
}
type AccountSessionComponentsPayoutReconciliationReportFeatures struct{}
type AccountSessionComponentsPayoutReconciliationReport struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                        `json:"enabled"`
	Features *AccountSessionComponentsPayoutReconciliationReportFeatures `json:"features"`
}
type AccountSessionComponentsPayoutsFeatures struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. The default value is the opposite of the `external_account_collection` value. For example, if you don't set `external_account_collection`, it defaults to `true` and `disable_stripe_user_authentication` defaults to `false`.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether to allow payout schedule to be changed. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	EditPayoutSchedule bool `json:"edit_payout_schedule"`
	// Whether external account collection is enabled. This feature can only be `false` for accounts where you're responsible for collecting updated information when requirements are due or change, like Custom accounts. The default value for this feature is `true`.
	ExternalAccountCollection bool `json:"external_account_collection"`
	// Whether to allow creation of instant payouts. The default value is `enabled` when Stripe is responsible for negative account balances, and `use_dashboard_rules` otherwise.
	InstantPayouts bool `json:"instant_payouts"`
	// Whether to allow creation of standard payouts. Defaults to `true` when `controller.losses.payments` is set to `stripe` for the account, otherwise `false`.
	StandardPayouts bool `json:"standard_payouts"`
}
type AccountSessionComponentsPayouts struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                     `json:"enabled"`
	Features *AccountSessionComponentsPayoutsFeatures `json:"features"`
}
type AccountSessionComponentsPayoutsListFeatures struct{}
type AccountSessionComponentsPayoutsList struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                         `json:"enabled"`
	Features *AccountSessionComponentsPayoutsListFeatures `json:"features"`
}
type AccountSessionComponentsProductTaxCodeSelectorFeatures struct{}
type AccountSessionComponentsProductTaxCodeSelector struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                    `json:"enabled"`
	Features *AccountSessionComponentsProductTaxCodeSelectorFeatures `json:"features"`
}
type AccountSessionComponentsRecipientsListFeatures struct {
	// Whether Stripe user authentication is disabled. This value can only be `true` for accounts where `controller.requirement_collection` is `application` for the account. This is `false` by default.
	DisableStripeUserAuthentication bool `json:"disable_stripe_user_authentication"`
	// Whether to allow sending money.
	SendMoney bool `json:"send_money"`
}

// Configuration for the [recipients list](https://docs.stripe.com/connect/supported-embedded-components/recipients-list/) embedded component.
type AccountSessionComponentsRecipientsList struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                            `json:"enabled"`
	Features *AccountSessionComponentsRecipientsListFeatures `json:"features"`
}
type AccountSessionComponentsReportingChartFeatures struct{}
type AccountSessionComponentsReportingChart struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                            `json:"enabled"`
	Features *AccountSessionComponentsReportingChartFeatures `json:"features"`
}
type AccountSessionComponentsTaxRegistrationsFeatures struct{}
type AccountSessionComponentsTaxRegistrations struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                              `json:"enabled"`
	Features *AccountSessionComponentsTaxRegistrationsFeatures `json:"features"`
}
type AccountSessionComponentsTaxSettingsFeatures struct{}
type AccountSessionComponentsTaxSettings struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                         `json:"enabled"`
	Features *AccountSessionComponentsTaxSettingsFeatures `json:"features"`
}
type AccountSessionComponentsTaxThresholdMonitoringFeatures struct{}
type AccountSessionComponentsTaxThresholdMonitoring struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                    `json:"enabled"`
	Features *AccountSessionComponentsTaxThresholdMonitoringFeatures `json:"features"`
}
type AccountSessionComponentsTerminalHardwareOrdersFeatures struct{}
type AccountSessionComponentsTerminalHardwareOrders struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                    `json:"enabled"`
	Features *AccountSessionComponentsTerminalHardwareOrdersFeatures `json:"features"`
}
type AccountSessionComponentsTerminalHardwareShopFeatures struct{}
type AccountSessionComponentsTerminalHardwareShop struct {
	// Whether the embedded component is enabled.
	Enabled  bool                                                  `json:"enabled"`
	Features *AccountSessionComponentsTerminalHardwareShopFeatures `json:"features"`
}
type AccountSessionComponents struct {
	AccountManagement *AccountSessionComponentsAccountManagement `json:"account_management"`
	AccountOnboarding *AccountSessionComponentsAccountOnboarding `json:"account_onboarding"`
	// Configuration for the [agentic commerce settings](https://docs.stripe.com/connect/supported-embedded-components/agentic-commerce-settings/) embedded component.
	AgenticCommerceSettings *AccountSessionComponentsAgenticCommerceSettings `json:"agentic_commerce_settings,omitempty"`
	BalanceReport           *AccountSessionComponentsBalanceReport           `json:"balance_report"`
	Balances                *AccountSessionComponentsBalances                `json:"balances"`
	// Configuration for the [Bills](https://docs.stripe.com/connect/supported-embedded-components/bills/) embedded component.
	Bills *AccountSessionComponentsBills `json:"bills,omitempty"`
	// Configuration for the [Business profile management](https://docs.stripe.com/connect/supported-embedded-components/business-profile-management/) embedded component.
	BusinessProfileManagement   *AccountSessionComponentsBusinessProfileManagement   `json:"business_profile_management,omitempty"`
	CapitalFinancing            *AccountSessionComponentsCapitalFinancing            `json:"capital_financing,omitempty"`
	CapitalFinancingApplication *AccountSessionComponentsCapitalFinancingApplication `json:"capital_financing_application,omitempty"`
	// Configuration for the [Capital financing manual payment](https://docs.stripe.com/connect/supported-embedded-components/capital-financing-manual-payment/) embedded component.
	CapitalFinancingManualPayment *AccountSessionComponentsCapitalFinancingManualPayment `json:"capital_financing_manual_payment,omitempty"`
	CapitalFinancingPromotion     *AccountSessionComponentsCapitalFinancingPromotion     `json:"capital_financing_promotion,omitempty"`
	// Configuration for the [check scanning](https://docs.stripe.com/connect/supported-embedded-components/check-scanning/) embedded component.
	CheckScanning         *AccountSessionComponentsCheckScanning         `json:"check_scanning,omitempty"`
	DisputesList          *AccountSessionComponentsDisputesList          `json:"disputes_list"`
	Documents             *AccountSessionComponentsDocuments             `json:"documents"`
	ExportTaxTransactions *AccountSessionComponentsExportTaxTransactions `json:"export_tax_transactions,omitempty"`
	FinancialAccount      *AccountSessionComponentsFinancialAccount      `json:"financial_account"`
	// Configuration for the [financial account rewards](https://docs.stripe.com/connect/supported-embedded-components/financial-account-rewards/) embedded component.
	FinancialAccountRewards *AccountSessionComponentsFinancialAccountRewards `json:"financial_account_rewards,omitempty"`
	// Configuration for the [financial accounts](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts/) embedded component.
	FinancialAccounts *AccountSessionComponentsFinancialAccounts `json:"financial_accounts,omitempty"`
	// Configuration for the [financial accounts transactions](https://docs.stripe.com/connect/supported-embedded-components/financial-accounts-transactions/) embedded component.
	FinancialAccountsTransactions *AccountSessionComponentsFinancialAccountsTransactions `json:"financial_accounts_transactions,omitempty"`
	FinancialAccountTransactions  *AccountSessionComponentsFinancialAccountTransactions  `json:"financial_account_transactions"`
	InstantPayoutsPromotion       *AccountSessionComponentsInstantPayoutsPromotion       `json:"instant_payouts_promotion"`
	IssuingCard                   *AccountSessionComponentsIssuingCard                   `json:"issuing_card"`
	IssuingCardsList              *AccountSessionComponentsIssuingCardsList              `json:"issuing_cards_list"`
	// Configuration for the [network cost passthrough report](https://docs.stripe.com/connect/supported-embedded-components/network-cost-passthrough-report/) embedded component.
	NetworkCostPassthroughReport *AccountSessionComponentsNetworkCostPassthroughReport `json:"network_cost_passthrough_report,omitempty"`
	NotificationBanner           *AccountSessionComponentsNotificationBanner           `json:"notification_banner"`
	PaymentDetails               *AccountSessionComponentsPaymentDetails               `json:"payment_details"`
	PaymentDisputes              *AccountSessionComponentsPaymentDisputes              `json:"payment_disputes"`
	PaymentMethodSettings        *AccountSessionComponentsPaymentMethodSettings        `json:"payment_method_settings"`
	Payments                     *AccountSessionComponentsPayments                     `json:"payments"`
	PayoutDetails                *AccountSessionComponentsPayoutDetails                `json:"payout_details"`
	PayoutReconciliationReport   *AccountSessionComponentsPayoutReconciliationReport   `json:"payout_reconciliation_report"`
	Payouts                      *AccountSessionComponentsPayouts                      `json:"payouts"`
	PayoutsList                  *AccountSessionComponentsPayoutsList                  `json:"payouts_list"`
	ProductTaxCodeSelector       *AccountSessionComponentsProductTaxCodeSelector       `json:"product_tax_code_selector,omitempty"`
	// Configuration for the [recipients list](https://docs.stripe.com/connect/supported-embedded-components/recipients-list/) embedded component.
	RecipientsList         *AccountSessionComponentsRecipientsList         `json:"recipients_list,omitempty"`
	ReportingChart         *AccountSessionComponentsReportingChart         `json:"reporting_chart"`
	TaxRegistrations       *AccountSessionComponentsTaxRegistrations       `json:"tax_registrations"`
	TaxSettings            *AccountSessionComponentsTaxSettings            `json:"tax_settings"`
	TaxThresholdMonitoring *AccountSessionComponentsTaxThresholdMonitoring `json:"tax_threshold_monitoring,omitempty"`
	TerminalHardwareOrders *AccountSessionComponentsTerminalHardwareOrders `json:"terminal_hardware_orders"`
	TerminalHardwareShop   *AccountSessionComponentsTerminalHardwareShop   `json:"terminal_hardware_shop"`
}

// An AccountSession allows a Connect platform to grant access to a connected account in Connect embedded components.
//
// We recommend that you create an AccountSession each time you need to display an embedded component
// to your user. Do not save AccountSessions to your database as they expire relatively
// quickly, and cannot be used more than once.
//
// Related guide: [Connect embedded components](https://docs.stripe.com/connect/get-started-connect-embedded-components)
type AccountSession struct {
	APIResource
	// The ID of the account the AccountSession was created for
	Account string `json:"account"`
	// The client secret of this AccountSession. Used on the client to set up secure access to the given `account`.
	//
	// The client secret can be used to provide access to `account` from your frontend. It should not be stored, logged, or exposed to anyone other than the connected account. Make sure that you have TLS enabled on any page that includes the client secret.
	//
	// Refer to our docs to [setup Connect embedded components](https://docs.stripe.com/connect/get-started-connect-embedded-components) and learn about how `client_secret` should be handled.
	ClientSecret string                    `json:"client_secret"`
	Components   *AccountSessionComponents `json:"components"`
	// The timestamp at which this AccountSession will expire.
	ExpiresAt int64 `json:"expires_at"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
}
