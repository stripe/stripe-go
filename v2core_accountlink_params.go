//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Hash containing configuration options for an Account Link that provides access to the account's Stripe-hosted Dashboard.
type V2CoreAccountLinkUseCaseAccountDashboardParams struct {
	// The URL to redirect to if the Account Link has expired or has already
	// been used. Authenticate the user before generating a replacement link.
	RefreshURL *string `form:"refresh_url" json:"refresh_url"`
}

// Specifies the requirements that Stripe collects from v2/core/accounts in the Onboarding flow.
type V2CoreAccountLinkUseCaseAccountOnboardingCollectionOptionsParams struct {
	// Specifies whether the platform collects only currently_due requirements (`currently_due`) or both currently_due and eventually_due requirements (`eventually_due`). If you don't specify collection_options, the default value is currently_due.
	Fields *string `form:"fields" json:"fields,omitempty"`
	// Specifies whether the platform collects future_requirements in addition to requirements in Connect Onboarding. The default value is `omit`.
	FutureRequirements *string `form:"future_requirements" json:"future_requirements,omitempty"`
}

// Hash containing configuration options for an Account Link object that onboards a new account.
type V2CoreAccountLinkUseCaseAccountOnboardingParams struct {
	// Specifies the requirements that Stripe collects from v2/core/accounts in the Onboarding flow.
	CollectionOptions *V2CoreAccountLinkUseCaseAccountOnboardingCollectionOptionsParams `form:"collection_options" json:"collection_options,omitempty"`
	// The URL the user will be redirected to if the AccountLink is expired, has been used, or is otherwise invalid. The URL you specify should attempt to generate a new AccountLink with the same parameters used to create the original AccountLink, then redirect the user to the new AccountLink's URL so they can continue the flow. If a new AccountLink cannot be generated or the redirect fails you should display a useful error to the user. Please make sure to implement authentication before redirecting the user in case this URL is leaked to a third party.
	RefreshURL *string `form:"refresh_url" json:"refresh_url"`
	// The URL that the user will be redirected to upon completing the linked flow.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// Specifies the requirements that Stripe collects from v2/core/accounts in the Onboarding flow.
type V2CoreAccountLinkUseCaseAccountUpdateCollectionOptionsParams struct {
	// Specifies whether the platform collects only currently_due requirements (`currently_due`) or both currently_due and eventually_due requirements (`eventually_due`). The default value is `currently_due`.
	Fields *string `form:"fields" json:"fields,omitempty"`
	// Specifies whether the platform collects future_requirements in addition to requirements in Connect Onboarding. The default value is `omit`.
	FutureRequirements *string `form:"future_requirements" json:"future_requirements,omitempty"`
}

// Hash containing configuration options for an Account Link that updates an existing account.
type V2CoreAccountLinkUseCaseAccountUpdateParams struct {
	// Specifies the requirements that Stripe collects from v2/core/accounts in the Onboarding flow.
	CollectionOptions *V2CoreAccountLinkUseCaseAccountUpdateCollectionOptionsParams `form:"collection_options" json:"collection_options,omitempty"`
	// The URL the user will be redirected to if the Account Link is expired, has been used, or is otherwise invalid. The URL you specify should attempt to generate a new Account Link with the same parameters used to create the original Account Link, then redirect the user to the new Account Link URL so they can continue the flow. Make sure to authenticate the user before redirecting to the new Account Link, in case the URL leaks to a third party. If a new Account Link can't be generated, or if the redirect fails, you should display a useful error to the user.
	RefreshURL *string `form:"refresh_url" json:"refresh_url"`
	// The URL that the user will be redirected to upon completing the linked flow.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// What the account owner can do with the link, such as complete onboarding or update account information.
// Set `type` to `account_onboarding` to collect the information Stripe needs for the configurations
// already on the account. By default, Stripe asks only for information that's due now. Use
// `collection_options` to also ask for information that's due later.
type V2CoreAccountLinkUseCaseParams struct {
	// Hash containing configuration options for an Account Link that provides access to the account's Stripe-hosted Dashboard.
	AccountDashboard *V2CoreAccountLinkUseCaseAccountDashboardParams `form:"account_dashboard" json:"account_dashboard,omitempty"`
	// Hash containing configuration options for an Account Link object that onboards a new account.
	AccountOnboarding *V2CoreAccountLinkUseCaseAccountOnboardingParams `form:"account_onboarding" json:"account_onboarding,omitempty"`
	// Hash containing configuration options for an Account Link that updates an existing account.
	AccountUpdate *V2CoreAccountLinkUseCaseAccountUpdateParams `form:"account_update" json:"account_update,omitempty"`
	// Open Enum. The type of Account Link the user is requesting.
	Type *string `form:"type" json:"type"`
}

// Creates an AccountLink object that includes a single-use URL that an account can use to access a Stripe-hosted flow for collecting or updating required information, or to access its Stripe-hosted Dashboard.
type V2CoreAccountLinkParams struct {
	Params `form:"*"`
	// The ID of the Account to create link for.
	Account *string `form:"account" json:"account"`
	// What the account owner can do with the link, such as complete onboarding or update account information.
	// Set `type` to `account_onboarding` to collect the information Stripe needs for the configurations
	// already on the account. By default, Stripe asks only for information that's due now. Use
	// `collection_options` to also ask for information that's due later.
	UseCase *V2CoreAccountLinkUseCaseParams `form:"use_case" json:"use_case"`
}

// Hash containing configuration options for an Account Link that provides access to the account's Stripe-hosted Dashboard.
type V2CoreAccountLinkCreateUseCaseAccountDashboardParams struct {
	// The URL to redirect to if the Account Link has expired or has already
	// been used. Authenticate the user before generating a replacement link.
	RefreshURL *string `form:"refresh_url" json:"refresh_url"`
}

// Specifies the requirements that Stripe collects from v2/core/accounts in the Onboarding flow.
type V2CoreAccountLinkCreateUseCaseAccountOnboardingCollectionOptionsParams struct {
	// Specifies whether the platform collects only currently_due requirements (`currently_due`) or both currently_due and eventually_due requirements (`eventually_due`). If you don't specify collection_options, the default value is currently_due.
	Fields *string `form:"fields" json:"fields,omitempty"`
	// Specifies whether the platform collects future_requirements in addition to requirements in Connect Onboarding. The default value is `omit`.
	FutureRequirements *string `form:"future_requirements" json:"future_requirements,omitempty"`
}

// Hash containing configuration options for an Account Link object that onboards a new account.
type V2CoreAccountLinkCreateUseCaseAccountOnboardingParams struct {
	// Specifies the requirements that Stripe collects from v2/core/accounts in the Onboarding flow.
	CollectionOptions *V2CoreAccountLinkCreateUseCaseAccountOnboardingCollectionOptionsParams `form:"collection_options" json:"collection_options,omitempty"`
	// The URL the user will be redirected to if the AccountLink is expired, has been used, or is otherwise invalid. The URL you specify should attempt to generate a new AccountLink with the same parameters used to create the original AccountLink, then redirect the user to the new AccountLink's URL so they can continue the flow. If a new AccountLink cannot be generated or the redirect fails you should display a useful error to the user. Please make sure to implement authentication before redirecting the user in case this URL is leaked to a third party.
	RefreshURL *string `form:"refresh_url" json:"refresh_url"`
	// The URL that the user will be redirected to upon completing the linked flow.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// Specifies the requirements that Stripe collects from v2/core/accounts in the Onboarding flow.
type V2CoreAccountLinkCreateUseCaseAccountUpdateCollectionOptionsParams struct {
	// Specifies whether the platform collects only currently_due requirements (`currently_due`) or both currently_due and eventually_due requirements (`eventually_due`). The default value is `currently_due`.
	Fields *string `form:"fields" json:"fields,omitempty"`
	// Specifies whether the platform collects future_requirements in addition to requirements in Connect Onboarding. The default value is `omit`.
	FutureRequirements *string `form:"future_requirements" json:"future_requirements,omitempty"`
}

// Hash containing configuration options for an Account Link that updates an existing account.
type V2CoreAccountLinkCreateUseCaseAccountUpdateParams struct {
	// Specifies the requirements that Stripe collects from v2/core/accounts in the Onboarding flow.
	CollectionOptions *V2CoreAccountLinkCreateUseCaseAccountUpdateCollectionOptionsParams `form:"collection_options" json:"collection_options,omitempty"`
	// The URL the user will be redirected to if the Account Link is expired, has been used, or is otherwise invalid. The URL you specify should attempt to generate a new Account Link with the same parameters used to create the original Account Link, then redirect the user to the new Account Link URL so they can continue the flow. Make sure to authenticate the user before redirecting to the new Account Link, in case the URL leaks to a third party. If a new Account Link can't be generated, or if the redirect fails, you should display a useful error to the user.
	RefreshURL *string `form:"refresh_url" json:"refresh_url"`
	// The URL that the user will be redirected to upon completing the linked flow.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
}

// What the account owner can do with the link, such as complete onboarding or update account information.
// Set `type` to `account_onboarding` to collect the information Stripe needs for the configurations
// already on the account. By default, Stripe asks only for information that's due now. Use
// `collection_options` to also ask for information that's due later.
type V2CoreAccountLinkCreateUseCaseParams struct {
	// Hash containing configuration options for an Account Link that provides access to the account's Stripe-hosted Dashboard.
	AccountDashboard *V2CoreAccountLinkCreateUseCaseAccountDashboardParams `form:"account_dashboard" json:"account_dashboard,omitempty"`
	// Hash containing configuration options for an Account Link object that onboards a new account.
	AccountOnboarding *V2CoreAccountLinkCreateUseCaseAccountOnboardingParams `form:"account_onboarding" json:"account_onboarding,omitempty"`
	// Hash containing configuration options for an Account Link that updates an existing account.
	AccountUpdate *V2CoreAccountLinkCreateUseCaseAccountUpdateParams `form:"account_update" json:"account_update,omitempty"`
	// Open Enum. The type of Account Link the user is requesting.
	Type *string `form:"type" json:"type"`
}

// Creates an AccountLink object that includes a single-use URL that an account can use to access a Stripe-hosted flow for collecting or updating required information, or to access its Stripe-hosted Dashboard.
type V2CoreAccountLinkCreateParams struct {
	Params `form:"*"`
	// The ID of the Account to create link for.
	Account *string `form:"account" json:"account"`
	// What the account owner can do with the link, such as complete onboarding or update account information.
	// Set `type` to `account_onboarding` to collect the information Stripe needs for the configurations
	// already on the account. By default, Stripe asks only for information that's due now. Use
	// `collection_options` to also ask for information that's due later.
	UseCase *V2CoreAccountLinkCreateUseCaseParams `form:"use_case" json:"use_case"`
}
