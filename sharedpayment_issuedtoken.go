//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// The reason why the SharedPaymentIssuedToken has been deactivated.
type SharedPaymentIssuedTokenDeactivatedReason string

// List of values that SharedPaymentIssuedTokenDeactivatedReason can take
const (
	SharedPaymentIssuedTokenDeactivatedReasonConsumed SharedPaymentIssuedTokenDeactivatedReason = "consumed"
	SharedPaymentIssuedTokenDeactivatedReasonExpired  SharedPaymentIssuedTokenDeactivatedReason = "expired"
	SharedPaymentIssuedTokenDeactivatedReasonResolved SharedPaymentIssuedTokenDeactivatedReason = "resolved"
	SharedPaymentIssuedTokenDeactivatedReasonRevoked  SharedPaymentIssuedTokenDeactivatedReason = "revoked"
)

// The verification code delivery channel.
type SharedPaymentIssuedTokenNextActionInitiateOtpAuthMethodType string

// List of values that SharedPaymentIssuedTokenNextActionInitiateOtpAuthMethodType can take
const (
	SharedPaymentIssuedTokenNextActionInitiateOtpAuthMethodTypeEmail SharedPaymentIssuedTokenNextActionInitiateOtpAuthMethodType = "email"
	SharedPaymentIssuedTokenNextActionInitiateOtpAuthMethodTypeSms   SharedPaymentIssuedTokenNextActionInitiateOtpAuthMethodType = "sms"
)

// Specifies the type of next action required. Determines which child attribute contains action details.
type SharedPaymentIssuedTokenNextActionType string

// List of values that SharedPaymentIssuedTokenNextActionType can take
const (
	SharedPaymentIssuedTokenNextActionTypeConfirmOtp    SharedPaymentIssuedTokenNextActionType = "confirm_otp"
	SharedPaymentIssuedTokenNextActionTypeInitiateOtp   SharedPaymentIssuedTokenNextActionType = "initiate_otp"
	SharedPaymentIssuedTokenNextActionTypeRedirectToURL SharedPaymentIssuedTokenNextActionType = "redirect_to_url"
	SharedPaymentIssuedTokenNextActionTypeUseStripeSDK  SharedPaymentIssuedTokenNextActionType = "use_stripe_sdk"
)

// Indicates that you intend to save the PaymentMethod of this SharedPaymentToken to a customer later.
type SharedPaymentIssuedTokenSetupFutureUsage string

// List of values that SharedPaymentIssuedTokenSetupFutureUsage can take
const (
	SharedPaymentIssuedTokenSetupFutureUsageOnSession SharedPaymentIssuedTokenSetupFutureUsage = "on_session"
)

// Status of this SharedPaymentIssuedToken, one of `active`, `requires_action`, or `deactivated`.
type SharedPaymentIssuedTokenStatus string

// List of values that SharedPaymentIssuedTokenStatus can take
const (
	SharedPaymentIssuedTokenStatusActive         SharedPaymentIssuedTokenStatus = "active"
	SharedPaymentIssuedTokenStatusDeactivated    SharedPaymentIssuedTokenStatus = "deactivated"
	SharedPaymentIssuedTokenStatusRequiresAction SharedPaymentIssuedTokenStatus = "requires_action"
)

// The interval at which the shared payment token's amount usage restrictions reset.
type SharedPaymentIssuedTokenUsageLimitsRecurringInterval string

// List of values that SharedPaymentIssuedTokenUsageLimitsRecurringInterval can take
const (
	SharedPaymentIssuedTokenUsageLimitsRecurringIntervalDay   SharedPaymentIssuedTokenUsageLimitsRecurringInterval = "day"
	SharedPaymentIssuedTokenUsageLimitsRecurringIntervalHour  SharedPaymentIssuedTokenUsageLimitsRecurringInterval = "hour"
	SharedPaymentIssuedTokenUsageLimitsRecurringIntervalMonth SharedPaymentIssuedTokenUsageLimitsRecurringInterval = "month"
	SharedPaymentIssuedTokenUsageLimitsRecurringIntervalWeek  SharedPaymentIssuedTokenUsageLimitsRecurringInterval = "week"
	SharedPaymentIssuedTokenUsageLimitsRecurringIntervalYear  SharedPaymentIssuedTokenUsageLimitsRecurringInterval = "year"
)

// Retrieves an existing SharedPaymentIssuedToken object
type SharedPaymentIssuedTokenParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The ID of an Issuing card (`ic_...`) associated with this SharedPaymentToken.
	IssuingCard *string `form:"issuing_card" json:"issuing_card,omitempty"`
	// The PaymentMethod that is going to be shared by the SharedPaymentIssuedToken.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// Referral fee details for this SharedPaymentToken.
	ReferralFeeDetails *SharedPaymentIssuedTokenReferralFeeDetailsParams `form:"referral_fee_details" json:"referral_fee_details,omitempty"`
	// If the customer does not exit their browser while authenticating, they will be redirected to this specified URL after completion.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// {% if $features.spt_issuer_scoped_creation_lifecycle %}
	// The recipient of the SharedPaymentIssuedToken. Omit this parameter or set `seller_details.network_business_profile` to your account's own business profile to create a token that you resolve yourself.
	// {% else /%}
	// Seller details of the SharedPaymentIssuedToken, including network_id and external_id.
	// {% /if %}
	SellerDetails *SharedPaymentIssuedTokenSellerDetailsParams `form:"seller_details" json:"seller_details,omitempty"`
	// Indicates that you intend to save the PaymentMethod of this SharedPaymentToken to a customer later.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to the SharedPaymentIssuedToken. The values here are visible by default with the party that you share this SharedPaymentIssuedToken with.
	SharedMetadata map[string]string `form:"shared_metadata" json:"shared_metadata,omitempty"`
	// {% if $features.spt_issuer_scoped_creation_lifecycle %}
	// Limits on how this SharedPaymentToken can be used. Tokens created without usage limits expire after 10 minutes. You can't resolve these tokens.
	// {% else /%}
	// Limits on how this SharedPaymentToken can be used.
	// {% /if %}
	UsageLimits *SharedPaymentIssuedTokenUsageLimitsParams `form:"usage_limits" json:"usage_limits,omitempty"`
	// Set to true when using Stripe.js, iOS, or Android client-side SDKs to handle next actions.
	UseStripeSDK *bool `form:"use_stripe_sdk" json:"use_stripe_sdk,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SharedPaymentIssuedTokenParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Referral fee details for this SharedPaymentToken.
type SharedPaymentIssuedTokenReferralFeeDetailsParams struct {
	// The Customer to be invoiced for fees assessed.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The account with a Customer configuration to be invoiced for fees assessed.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// The percentage of the payment to charge as a referral fee, from 0 through 50 with at most two decimal places.
	ReferralFeePercent *float64 `form:"referral_fee_percent" json:"referral_fee_percent"`
}

// {% if $features.spt_issuer_scoped_creation_lifecycle %}
// The recipient of the SharedPaymentIssuedToken. Omit this parameter or set `seller_details.network_business_profile` to your account's own business profile to create a token that you resolve yourself.
// {% else /%}
// Seller details of the SharedPaymentIssuedToken, including network_id and external_id.
// {% /if %}
type SharedPaymentIssuedTokenSellerDetailsParams struct {
	// A unique id within a network that identifies a logical seller, usually this would be the unique merchant id.
	ExternalID *string `form:"external_id" json:"external_id,omitempty"`
	// A string that identifies the network that this SharedToken is being created for.
	NetworkBusinessProfile *string `form:"network_business_profile" json:"network_business_profile,omitempty"`
}

// The recurring schedule for the shared payment token's amount usage restrictions.
type SharedPaymentIssuedTokenUsageLimitsRecurringParams struct {
	// The interval at which the shared payment token's amount usage restrictions reset.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between each reset. Defaults to 1.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// {% if $features.spt_issuer_scoped_creation_lifecycle %}
// Limits on how this SharedPaymentToken can be used. Tokens created without usage limits expire after 10 minutes. You can't resolve these tokens.
// {% else /%}
// Limits on how this SharedPaymentToken can be used.
// {% /if %}
type SharedPaymentIssuedTokenUsageLimitsParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Time at which this SharedPaymentToken expires and can no longer be used to confirm a PaymentIntent.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
	// Max amount that can be captured using this SharedPaymentToken
	MaxAmount *int64 `form:"max_amount" json:"max_amount"`
	// The recurring schedule for the shared payment token's amount usage restrictions.
	Recurring *SharedPaymentIssuedTokenUsageLimitsRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// The recurring interval at which the shared payment token's amount usage restrictions reset.
	RecurringInterval *string `form:"recurring_interval" json:"recurring_interval,omitempty"`
}

// Revokes a SharedPaymentIssuedToken
type SharedPaymentIssuedTokenRevokeParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SharedPaymentIssuedTokenRevokeParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves an existing SharedPaymentIssuedToken object
type SharedPaymentIssuedTokenRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SharedPaymentIssuedTokenRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Referral fee details for this SharedPaymentToken.
type SharedPaymentIssuedTokenCreateReferralFeeDetailsParams struct {
	// The Customer to be invoiced for fees assessed.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The account with a Customer configuration to be invoiced for fees assessed.
	CustomerAccount *string `form:"customer_account" json:"customer_account,omitempty"`
	// The percentage of the payment to charge as a referral fee, from 0 through 50 with at most two decimal places.
	ReferralFeePercent *float64 `form:"referral_fee_percent" json:"referral_fee_percent"`
}

// {% if $features.spt_issuer_scoped_creation_lifecycle %}
// The recipient of the SharedPaymentIssuedToken. Omit this parameter or set `seller_details.network_business_profile` to your account's own business profile to create a token that you resolve yourself.
// {% else /%}
// Seller details of the SharedPaymentIssuedToken, including network_id and external_id.
// {% /if %}
type SharedPaymentIssuedTokenCreateSellerDetailsParams struct {
	// A unique id within a network that identifies a logical seller, usually this would be the unique merchant id.
	ExternalID *string `form:"external_id" json:"external_id,omitempty"`
	// A string that identifies the network that this SharedToken is being created for.
	NetworkBusinessProfile *string `form:"network_business_profile" json:"network_business_profile,omitempty"`
}

// The recurring schedule for the shared payment token's amount usage restrictions.
type SharedPaymentIssuedTokenCreateUsageLimitsRecurringParams struct {
	// The interval at which the shared payment token's amount usage restrictions reset.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals between each reset. Defaults to 1.
	IntervalCount *int64 `form:"interval_count" json:"interval_count,omitempty"`
}

// {% if $features.spt_issuer_scoped_creation_lifecycle %}
// Limits on how this SharedPaymentToken can be used. Tokens created without usage limits expire after 10 minutes. You can't resolve these tokens.
// {% else /%}
// Limits on how this SharedPaymentToken can be used.
// {% /if %}
type SharedPaymentIssuedTokenCreateUsageLimitsParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Time at which this SharedPaymentToken expires and can no longer be used to confirm a PaymentIntent.
	ExpiresAt *int64 `form:"expires_at" json:"expires_at,omitempty"`
	// Max amount that can be captured using this SharedPaymentToken
	MaxAmount *int64 `form:"max_amount" json:"max_amount"`
	// The recurring schedule for the shared payment token's amount usage restrictions.
	Recurring *SharedPaymentIssuedTokenCreateUsageLimitsRecurringParams `form:"recurring" json:"recurring,omitempty"`
	// The recurring interval at which the shared payment token's amount usage restrictions reset.
	RecurringInterval *string `form:"recurring_interval" json:"recurring_interval,omitempty"`
}

// Creates a SharedPaymentIssuedToken.
type SharedPaymentIssuedTokenCreateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The ID of an Issuing card (`ic_...`) associated with this SharedPaymentToken.
	IssuingCard *string `form:"issuing_card" json:"issuing_card,omitempty"`
	// The PaymentMethod that is going to be shared by the SharedPaymentIssuedToken.
	PaymentMethod *string `form:"payment_method" json:"payment_method,omitempty"`
	// Referral fee details for this SharedPaymentToken.
	ReferralFeeDetails *SharedPaymentIssuedTokenCreateReferralFeeDetailsParams `form:"referral_fee_details" json:"referral_fee_details,omitempty"`
	// If the customer does not exit their browser while authenticating, they will be redirected to this specified URL after completion.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// {% if $features.spt_issuer_scoped_creation_lifecycle %}
	// The recipient of the SharedPaymentIssuedToken. Omit this parameter or set `seller_details.network_business_profile` to your account's own business profile to create a token that you resolve yourself.
	// {% else /%}
	// Seller details of the SharedPaymentIssuedToken, including network_id and external_id.
	// {% /if %}
	SellerDetails *SharedPaymentIssuedTokenCreateSellerDetailsParams `form:"seller_details" json:"seller_details,omitempty"`
	// Indicates that you intend to save the PaymentMethod of this SharedPaymentToken to a customer later.
	SetupFutureUsage *string `form:"setup_future_usage" json:"setup_future_usage,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to the SharedPaymentIssuedToken. The values here are visible by default with the party that you share this SharedPaymentIssuedToken with.
	SharedMetadata map[string]string `form:"shared_metadata" json:"shared_metadata,omitempty"`
	// {% if $features.spt_issuer_scoped_creation_lifecycle %}
	// Limits on how this SharedPaymentToken can be used. Tokens created without usage limits expire after 10 minutes. You can't resolve these tokens.
	// {% else /%}
	// Limits on how this SharedPaymentToken can be used.
	// {% /if %}
	UsageLimits *SharedPaymentIssuedTokenCreateUsageLimitsParams `form:"usage_limits" json:"usage_limits,omitempty"`
	// Set to true when using Stripe.js, iOS, or Android client-side SDKs to handle next actions.
	UseStripeSDK *bool `form:"use_stripe_sdk" json:"use_stripe_sdk,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *SharedPaymentIssuedTokenCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The selected verification method when `next_action.type` is `confirm_otp`.
type SharedPaymentIssuedTokenNextActionConfirmOtp struct {
	// The selected authentication method ID.
	AuthMethodID string `json:"auth_method_id"`
}

// The available issuer-provided methods for receiving a verification code.
type SharedPaymentIssuedTokenNextActionInitiateOtpAuthMethod struct {
	// The opaque partner authentication method ID.
	ID string `json:"id"`
	// The masked phone number or email address supplied by the issuer.
	MaskedDestination string `json:"masked_destination"`
	// The verification code delivery channel.
	Type SharedPaymentIssuedTokenNextActionInitiateOtpAuthMethodType `json:"type"`
}

// Available verification methods when `next_action.type` is `initiate_otp`.
type SharedPaymentIssuedTokenNextActionInitiateOtp struct {
	// The available issuer-provided methods for receiving a verification code.
	AuthMethods []*SharedPaymentIssuedTokenNextActionInitiateOtpAuthMethod `json:"auth_methods"`
}

// Contains details for handling the next action by redirecting the customer. Present when `next_action.type` is `redirect_to_url`.
type SharedPaymentIssuedTokenNextActionRedirectToURL struct {
	// If the customer does not exit their browser while authenticating, they will be redirected to this specified URL after completion.
	ReturnURL string `json:"return_url"`
	// The URL you must redirect your customer to in order to authenticate the payment.
	URL string `json:"url"`
}

// Contains details for handling the next action using Stripe.js, iOS, or Android SDKs. Present when `next_action.type` is `use_stripe_sdk`.
type SharedPaymentIssuedTokenNextActionUseStripeSDK struct {
	// A base64-encoded string used by Stripe.js and the iOS and Android client SDKs to handle the next action. Its content is subject to change.
	Value string `json:"value"`
}

// If present, describes the action required to make this `SharedPaymentIssuedToken` usable for payments. Present when the token is in `requires_action` state.
type SharedPaymentIssuedTokenNextAction struct {
	// The selected verification method when `next_action.type` is `confirm_otp`.
	ConfirmOtp *SharedPaymentIssuedTokenNextActionConfirmOtp `json:"confirm_otp,omitempty"`
	// Available verification methods when `next_action.type` is `initiate_otp`.
	InitiateOtp *SharedPaymentIssuedTokenNextActionInitiateOtp `json:"initiate_otp,omitempty"`
	// Contains details for handling the next action by redirecting the customer. Present when `next_action.type` is `redirect_to_url`.
	RedirectToURL *SharedPaymentIssuedTokenNextActionRedirectToURL `json:"redirect_to_url"`
	// Specifies the type of next action required. Determines which child attribute contains action details.
	Type SharedPaymentIssuedTokenNextActionType `json:"type"`
	// Contains details for handling the next action using Stripe.js, iOS, or Android SDKs. Present when `next_action.type` is `use_stripe_sdk`.
	UseStripeSDK *SharedPaymentIssuedTokenNextActionUseStripeSDK `json:"use_stripe_sdk"`
}

// Referral fee details of the SharedPaymentIssuedToken.
type SharedPaymentIssuedTokenReferralFeeDetails struct {
	// The Customer to be invoiced for fees assessed.
	Customer string `json:"customer"`
	// The account to be invoiced for fees assessed.
	CustomerAccount string `json:"customer_account"`
	// The percentage of the payment charged as a referral fee.
	ReferralFeePercent float64 `json:"referral_fee_percent"`
}

// Bot risk insight.
type SharedPaymentIssuedTokenRiskDetailsInsightsBot struct {
	// Recommended action for this insight.
	RecommendedAction string `json:"recommended_action"`
	// Risk score for this insight.
	Score float64 `json:"score"`
}

// Card issuer decline risk insight.
type SharedPaymentIssuedTokenRiskDetailsInsightsCardIssuerDecline struct {
	// Recommended action for this insight.
	RecommendedAction string `json:"recommended_action"`
	// Risk score for this insight.
	Score float64 `json:"score"`
}

// Card testing risk insight.
type SharedPaymentIssuedTokenRiskDetailsInsightsCardTesting struct {
	// Recommended action for this insight.
	RecommendedAction string `json:"recommended_action"`
	// Risk score for this insight.
	Score float64 `json:"score"`
}

// Fraudulent dispute risk insight.
type SharedPaymentIssuedTokenRiskDetailsInsightsFraudulentDispute struct {
	// Recommended action for this insight.
	RecommendedAction string `json:"recommended_action"`
	// Risk score for this insight.
	Score int64 `json:"score"`
}

// Stolen card risk insight.
type SharedPaymentIssuedTokenRiskDetailsInsightsStolenCard struct {
	// Recommended action for this insight.
	RecommendedAction string `json:"recommended_action"`
	// Risk score for this insight.
	Score int64 `json:"score"`
}

// Risk insights for this token, including scores and recommended actions for each risk type.
type SharedPaymentIssuedTokenRiskDetailsInsights struct {
	// Bot risk insight.
	Bot *SharedPaymentIssuedTokenRiskDetailsInsightsBot `json:"bot,omitempty"`
	// Card issuer decline risk insight.
	CardIssuerDecline *SharedPaymentIssuedTokenRiskDetailsInsightsCardIssuerDecline `json:"card_issuer_decline,omitempty"`
	// Card testing risk insight.
	CardTesting *SharedPaymentIssuedTokenRiskDetailsInsightsCardTesting `json:"card_testing,omitempty"`
	// Fraudulent dispute risk insight.
	FraudulentDispute *SharedPaymentIssuedTokenRiskDetailsInsightsFraudulentDispute `json:"fraudulent_dispute"`
	// Stolen card risk insight.
	StolenCard *SharedPaymentIssuedTokenRiskDetailsInsightsStolenCard `json:"stolen_card,omitempty"`
}

// Risk details of the SharedPaymentIssuedToken.
type SharedPaymentIssuedTokenRiskDetails struct {
	// Risk insights for this token, including scores and recommended actions for each risk type.
	Insights *SharedPaymentIssuedTokenRiskDetailsInsights `json:"insights"`
}

// Seller details of the SharedPaymentIssuedToken, including network_id and external_id.
type SharedPaymentIssuedTokenSellerDetails struct {
	// A unique id within a network that identifies a logical seller. This should usually be the merchant id on the seller platform.
	ExternalID string `json:"external_id"`
	// The unique and logical string that identifies the seller platform that this SharedToken is being created for.
	NetworkBusinessProfile string `json:"network_business_profile"`
}

// The total amount captured using this SharedPaymentToken.
type SharedPaymentIssuedTokenUsageDetailsAmountCaptured struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// Integer value of the amount in the smallest currency unit.
	Value int64 `json:"value"`
}

// Usage details of the SharedPaymentIssuedToken
type SharedPaymentIssuedTokenUsageDetails struct {
	// The total amount captured using this SharedPaymentToken.
	AmountCaptured *SharedPaymentIssuedTokenUsageDetailsAmountCaptured `json:"amount_captured"`
}

// The recurring schedule for the shared payment token's amount usage restrictions.
type SharedPaymentIssuedTokenUsageLimitsRecurring struct {
	// The interval at which the shared payment token's amount usage restrictions reset.
	Interval SharedPaymentIssuedTokenUsageLimitsRecurringInterval `json:"interval"`
	// The number of intervals between each reset.
	IntervalCount int64 `json:"interval_count"`
}

// Usage limits of the SharedPaymentIssuedToken.
type SharedPaymentIssuedTokenUsageLimits struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// Time at which this SharedPaymentToken expires and can no longer be used to confirm a PaymentIntent.
	ExpiresAt int64 `json:"expires_at"`
	// Max amount that can be captured using this SharedPaymentToken.
	MaxAmount int64 `json:"max_amount"`
	// The recurring schedule for the shared payment token's amount usage restrictions.
	Recurring *SharedPaymentIssuedTokenUsageLimitsRecurring `json:"recurring,omitempty"`
	// The recurring interval at which the shared payment token's amount usage restrictions reset.
	RecurringInterval SharedPaymentIssuedTokenUsageLimitsRecurringInterval `json:"recurring_interval,omitempty"`
}

// A SharedPaymentIssuedToken is a limited-use reference to a PaymentMethod that you create on your server. Sharing it with another Stripe account (the seller) lets that account process a payment on Stripe with your account's PaymentMethod, or forward a usable credential to process the payment off-Stripe.
//
// {% if $features.spt_issuer_scoped_creation_lifecycle %}
// With Vault for agents you can also create a token that you resolve yourself. To do this, omit `seller_details` or supply your account's own network business profile.
// {% /if %}
type SharedPaymentIssuedToken struct {
	APIResource
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Time at which this SharedPaymentIssuedToken was deactivated.
	DeactivatedAt int64 `json:"deactivated_at"`
	// The reason why the SharedPaymentIssuedToken has been deactivated.
	DeactivatedReason SharedPaymentIssuedTokenDeactivatedReason `json:"deactivated_reason"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// If present, describes the action required to make this `SharedPaymentIssuedToken` usable for payments. Present when the token is in `requires_action` state.
	NextAction *SharedPaymentIssuedTokenNextAction `json:"next_action"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// ID of an existing PaymentMethod.
	PaymentMethod string `json:"payment_method"`
	// Referral fee details of the SharedPaymentIssuedToken.
	ReferralFeeDetails *SharedPaymentIssuedTokenReferralFeeDetails `json:"referral_fee_details,omitempty"`
	// If the customer does not exit their browser while authenticating, they will be redirected to this specified URL after completion.
	ReturnURL string `json:"return_url,omitempty"`
	// Risk details of the SharedPaymentIssuedToken.
	RiskDetails *SharedPaymentIssuedTokenRiskDetails `json:"risk_details,omitempty"`
	// Seller details of the SharedPaymentIssuedToken, including network_id and external_id.
	SellerDetails *SharedPaymentIssuedTokenSellerDetails `json:"seller_details"`
	// Indicates that you intend to save the PaymentMethod of this SharedPaymentToken to a customer later.
	SetupFutureUsage SharedPaymentIssuedTokenSetupFutureUsage `json:"setup_future_usage"`
	// Metadata about the SharedPaymentIssuedToken.
	SharedMetadata map[string]string `json:"shared_metadata"`
	// Status of this SharedPaymentIssuedToken, one of `active`, `requires_action`, or `deactivated`.
	Status SharedPaymentIssuedTokenStatus `json:"status"`
	// Usage details of the SharedPaymentIssuedToken
	UsageDetails *SharedPaymentIssuedTokenUsageDetails `json:"usage_details"`
	// Usage limits of the SharedPaymentIssuedToken.
	UsageLimits *SharedPaymentIssuedTokenUsageLimits `json:"usage_limits"`
	// Set to true when using Stripe.js, iOS, or Android client-side SDKs to handle next actions.
	UseStripeSDK bool `json:"use_stripe_sdk"`
}

// UnmarshalJSON handles deserialization of a SharedPaymentIssuedToken.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (s *SharedPaymentIssuedToken) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		s.ID = id
		return nil
	}

	type sharedPaymentIssuedToken SharedPaymentIssuedToken
	var v sharedPaymentIssuedToken
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*s = SharedPaymentIssuedToken(v)
	return nil
}
