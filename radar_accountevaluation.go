//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Retrieves an AccountEvaluation object.
type RadarAccountEvaluationParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Event payload for login_failed.
	LoginFailed *RadarAccountEvaluationLoginFailedParams `form:"login_failed" json:"login_failed,omitempty"`
	// Event payload for login_initiated.
	LoginInitiated *RadarAccountEvaluationLoginInitiatedParams `form:"login_initiated" json:"login_initiated,omitempty"`
	// Event payload for login_succeeded.
	LoginSucceeded *RadarAccountEvaluationLoginSucceededParams `form:"login_succeeded" json:"login_succeeded,omitempty"`
	// Event payload for registration_failed.
	RegistrationFailed *RadarAccountEvaluationRegistrationFailedParams `form:"registration_failed" json:"registration_failed,omitempty"`
	// Event payload for registration_initiated.
	RegistrationInitiated *RadarAccountEvaluationRegistrationInitiatedParams `form:"registration_initiated" json:"registration_initiated,omitempty"`
	// Event payload for registration_succeeded.
	RegistrationSucceeded *RadarAccountEvaluationRegistrationSucceededParams `form:"registration_succeeded" json:"registration_succeeded,omitempty"`
	// The type of evaluation requested.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *RadarAccountEvaluationParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Raw client metadata fallback when Stripe.js is blocked. Required unless radar_session is provided.
type RadarAccountEvaluationLoginInitiatedClientDeviceMetadataDetailsDataParams struct {
	// The end user's IP address. Used for proxy detection and IP-clustering signals.
	IP *string `form:"ip" json:"ip"`
	// The referring URL of the login or registration page.
	Referrer *string `form:"referrer" json:"referrer,omitempty"`
	// The User-Agent HTTP header.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Client device metadata details (e.g., radar_session).
type RadarAccountEvaluationLoginInitiatedClientDeviceMetadataDetailsParams struct {
	// Raw client metadata fallback when Stripe.js is blocked. Required unless radar_session is provided.
	Data *RadarAccountEvaluationLoginInitiatedClientDeviceMetadataDetailsDataParams `form:"data" json:"data,omitempty"`
	// ID for the Radar Session. Required unless data is provided.
	RadarSession *string `form:"radar_session" json:"radar_session,omitempty"`
}

// Event payload for login_initiated.
type RadarAccountEvaluationLoginInitiatedParams struct {
	// Client device metadata details (e.g., radar_session).
	ClientDeviceMetadataDetails *RadarAccountEvaluationLoginInitiatedClientDeviceMetadataDetailsParams `form:"client_device_metadata_details" json:"client_device_metadata_details"`
	// Stripe customer ID
	Customer *string `form:"customer" json:"customer"`
}

// Raw client metadata fallback when Stripe.js is blocked. Required unless radar_session is provided.
type RadarAccountEvaluationRegistrationInitiatedClientDeviceMetadataDetailsDataParams struct {
	// The end user's IP address. Used for proxy detection and IP-clustering signals.
	IP *string `form:"ip" json:"ip"`
	// The referring URL of the login or registration page.
	Referrer *string `form:"referrer" json:"referrer,omitempty"`
	// The User-Agent HTTP header.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Client device metadata details (e.g., radar_session).
type RadarAccountEvaluationRegistrationInitiatedClientDeviceMetadataDetailsParams struct {
	// Raw client metadata fallback when Stripe.js is blocked. Required unless radar_session is provided.
	Data *RadarAccountEvaluationRegistrationInitiatedClientDeviceMetadataDetailsDataParams `form:"data" json:"data,omitempty"`
	// ID for the Radar Session. Required unless data is provided.
	RadarSession *string `form:"radar_session" json:"radar_session,omitempty"`
}

// Customer data
type RadarAccountEvaluationRegistrationInitiatedCustomerDataParams struct {
	// Customer email
	Email *string `form:"email" json:"email,omitempty"`
	// Customer name
	Name *string `form:"name" json:"name,omitempty"`
	// Customer phone
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Event payload for registration_initiated.
type RadarAccountEvaluationRegistrationInitiatedParams struct {
	// Client device metadata details (e.g., radar_session).
	ClientDeviceMetadataDetails *RadarAccountEvaluationRegistrationInitiatedClientDeviceMetadataDetailsParams `form:"client_device_metadata_details" json:"client_device_metadata_details"`
	// Stripe customer ID
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Customer data
	CustomerData *RadarAccountEvaluationRegistrationInitiatedCustomerDataParams `form:"customer_data" json:"customer_data,omitempty"`
}

// Event payload for login_failed.
type RadarAccountEvaluationLoginFailedParams struct {
	// The reason why this login failed.
	Reason *string `form:"reason" json:"reason"`
}

// Event payload for login_succeeded.
type RadarAccountEvaluationLoginSucceededParams struct {
	// An optional qualification for a login success.
	Qualification *string `form:"qualification" json:"qualification,omitempty"`
}

// Event payload for registration_failed.
type RadarAccountEvaluationRegistrationFailedParams struct {
	// The reason why this registration failed.
	Reason *string `form:"reason" json:"reason"`
}

// Event payload for registration_succeeded.
type RadarAccountEvaluationRegistrationSucceededParams struct {
	// An optional qualification for a registration success.
	Qualification *string `form:"qualification" json:"qualification,omitempty"`
}

// Retrieves an AccountEvaluation object.
type RadarAccountEvaluationRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *RadarAccountEvaluationRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Raw client metadata fallback when Stripe.js is blocked. Required unless radar_session is provided.
type RadarAccountEvaluationCreateLoginInitiatedClientDeviceMetadataDetailsDataParams struct {
	// The end user's IP address. Used for proxy detection and IP-clustering signals.
	IP *string `form:"ip" json:"ip"`
	// The referring URL of the login or registration page.
	Referrer *string `form:"referrer" json:"referrer,omitempty"`
	// The User-Agent HTTP header.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Client device metadata details (e.g., radar_session).
type RadarAccountEvaluationCreateLoginInitiatedClientDeviceMetadataDetailsParams struct {
	// Raw client metadata fallback when Stripe.js is blocked. Required unless radar_session is provided.
	Data *RadarAccountEvaluationCreateLoginInitiatedClientDeviceMetadataDetailsDataParams `form:"data" json:"data,omitempty"`
	// ID for the Radar Session. Required unless data is provided.
	RadarSession *string `form:"radar_session" json:"radar_session,omitempty"`
}

// Event payload for login_initiated.
type RadarAccountEvaluationCreateLoginInitiatedParams struct {
	// Client device metadata details (e.g., radar_session).
	ClientDeviceMetadataDetails *RadarAccountEvaluationCreateLoginInitiatedClientDeviceMetadataDetailsParams `form:"client_device_metadata_details" json:"client_device_metadata_details"`
	// Stripe customer ID
	Customer *string `form:"customer" json:"customer"`
}

// Raw client metadata fallback when Stripe.js is blocked. Required unless radar_session is provided.
type RadarAccountEvaluationCreateRegistrationInitiatedClientDeviceMetadataDetailsDataParams struct {
	// The end user's IP address. Used for proxy detection and IP-clustering signals.
	IP *string `form:"ip" json:"ip"`
	// The referring URL of the login or registration page.
	Referrer *string `form:"referrer" json:"referrer,omitempty"`
	// The User-Agent HTTP header.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Client device metadata details (e.g., radar_session).
type RadarAccountEvaluationCreateRegistrationInitiatedClientDeviceMetadataDetailsParams struct {
	// Raw client metadata fallback when Stripe.js is blocked. Required unless radar_session is provided.
	Data *RadarAccountEvaluationCreateRegistrationInitiatedClientDeviceMetadataDetailsDataParams `form:"data" json:"data,omitempty"`
	// ID for the Radar Session. Required unless data is provided.
	RadarSession *string `form:"radar_session" json:"radar_session,omitempty"`
}

// Customer data
type RadarAccountEvaluationCreateRegistrationInitiatedCustomerDataParams struct {
	// Customer email
	Email *string `form:"email" json:"email,omitempty"`
	// Customer name
	Name *string `form:"name" json:"name,omitempty"`
	// Customer phone
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Event payload for registration_initiated.
type RadarAccountEvaluationCreateRegistrationInitiatedParams struct {
	// Client device metadata details (e.g., radar_session).
	ClientDeviceMetadataDetails *RadarAccountEvaluationCreateRegistrationInitiatedClientDeviceMetadataDetailsParams `form:"client_device_metadata_details" json:"client_device_metadata_details"`
	// Stripe customer ID
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Customer data
	CustomerData *RadarAccountEvaluationCreateRegistrationInitiatedCustomerDataParams `form:"customer_data" json:"customer_data,omitempty"`
}

// Creates a new AccountEvaluation object.
type RadarAccountEvaluationCreateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Event payload for login_initiated.
	LoginInitiated *RadarAccountEvaluationCreateLoginInitiatedParams `form:"login_initiated" json:"login_initiated,omitempty"`
	// Event payload for registration_initiated.
	RegistrationInitiated *RadarAccountEvaluationCreateRegistrationInitiatedParams `form:"registration_initiated" json:"registration_initiated,omitempty"`
	// The type of evaluation requested.
	Type *string `form:"type" json:"type"`
}

// AddExpand appends a new field to expand.
func (p *RadarAccountEvaluationCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Event payload for login_failed.
type RadarAccountEvaluationUpdateLoginFailedParams struct {
	// The reason why this login failed.
	Reason *string `form:"reason" json:"reason"`
}

// Event payload for login_succeeded.
type RadarAccountEvaluationUpdateLoginSucceededParams struct {
	// An optional qualification for a login success.
	Qualification *string `form:"qualification" json:"qualification,omitempty"`
}

// Event payload for registration_failed.
type RadarAccountEvaluationUpdateRegistrationFailedParams struct {
	// The reason why this registration failed.
	Reason *string `form:"reason" json:"reason"`
}

// Event payload for registration_succeeded.
type RadarAccountEvaluationUpdateRegistrationSucceededParams struct {
	// An optional qualification for a registration success.
	Qualification *string `form:"qualification" json:"qualification,omitempty"`
}

// Reports an event on an AccountEvaluation object.
type RadarAccountEvaluationUpdateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Event payload for login_failed.
	LoginFailed *RadarAccountEvaluationUpdateLoginFailedParams `form:"login_failed" json:"login_failed,omitempty"`
	// Event payload for login_succeeded.
	LoginSucceeded *RadarAccountEvaluationUpdateLoginSucceededParams `form:"login_succeeded" json:"login_succeeded,omitempty"`
	// Event payload for registration_failed.
	RegistrationFailed *RadarAccountEvaluationUpdateRegistrationFailedParams `form:"registration_failed" json:"registration_failed,omitempty"`
	// Event payload for registration_succeeded.
	RegistrationSucceeded *RadarAccountEvaluationUpdateRegistrationSucceededParams `form:"registration_succeeded" json:"registration_succeeded,omitempty"`
	// The type of event to report.
	Type *string `form:"type" json:"type"`
}

// AddExpand appends a new field to expand.
func (p *RadarAccountEvaluationUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Data about a failed login event.
type RadarAccountEvaluationEventLoginFailed struct {
	// The reason why this login failed.
	Reason string `json:"reason"`
}

// Data about a succeeded login event.
type RadarAccountEvaluationEventLoginSucceeded struct {
	// The qualification for a login success.
	Qualification string `json:"qualification"`
}

// Data about a failed registration event.
type RadarAccountEvaluationEventRegistrationFailed struct {
	// The reason why this registration failed.
	Reason string `json:"reason"`
}

// Data about a succeeded registration event.
type RadarAccountEvaluationEventRegistrationSucceeded struct {
	// The qualification for a registration success.
	Qualification string `json:"qualification"`
}

// The list of events that were reported for this Account Evaluation object via the report API.
type RadarAccountEvaluationEvent struct {
	// Data about a failed login event.
	LoginFailed *RadarAccountEvaluationEventLoginFailed `json:"login_failed,omitempty"`
	// Data about a succeeded login event.
	LoginSucceeded *RadarAccountEvaluationEventLoginSucceeded `json:"login_succeeded,omitempty"`
	// Time at which the event occurred. Measured in seconds since the Unix epoch.
	OccurredAt int64 `json:"occurred_at"`
	// Data about a failed registration event.
	RegistrationFailed *RadarAccountEvaluationEventRegistrationFailed `json:"registration_failed,omitempty"`
	// Data about a succeeded registration event.
	RegistrationSucceeded *RadarAccountEvaluationEventRegistrationSucceeded `json:"registration_succeeded,omitempty"`
	// The type of event that occurred.
	Type string `json:"type"`
}
type RadarAccountEvaluationSignalsAccountSharingAdditionalDetails struct {
	// Whether the email address is disposable.
	IsDisposableEmail bool `json:"is_disposable_email"`
}
type RadarAccountEvaluationSignalsAccountSharing struct {
	AdditionalDetails *RadarAccountEvaluationSignalsAccountSharingAdditionalDetails `json:"additional_details,omitempty"`
	// Score for this signal (float between 0.0-100.0).
	Score float64 `json:"score"`
}
type RadarAccountEvaluationSignalsMultiAccountingAdditionalDetails struct {
	// Whether the device fingerprint is reused.
	IsDeviceFingerprintReuse bool `json:"is_device_fingerprint_reuse"`
	// Whether the email address is disposable.
	IsDisposableEmail bool `json:"is_disposable_email"`
	// Whether the email address is reused.
	IsEmailReuse bool `json:"is_email_reuse"`
	// Whether the IP address is reused.
	IsIPReuse bool `json:"is_ip_reuse"`
}
type RadarAccountEvaluationSignalsMultiAccounting struct {
	AdditionalDetails *RadarAccountEvaluationSignalsMultiAccountingAdditionalDetails `json:"additional_details,omitempty"`
	// Score for this signal (float between 0.0-100.0).
	Score float64 `json:"score"`
}

// A hash of signal objects providing Radar's evaluation for the lifecycle event.
type RadarAccountEvaluationSignals struct {
	AccountSharing  *RadarAccountEvaluationSignalsAccountSharing  `json:"account_sharing,omitempty"`
	MultiAccounting *RadarAccountEvaluationSignalsMultiAccounting `json:"multi_accounting,omitempty"`
}

// Account Evaluation resource returned by the Radar Account Evaluations API.
type RadarAccountEvaluation struct {
	APIResource
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	CreatedAt int64 `json:"created_at"`
	// The ID of the Stripe customer the account evaluation is associated with.
	Customer string `json:"customer"`
	// The list of events that were reported for this Account Evaluation object via the report API.
	Events []*RadarAccountEvaluationEvent `json:"events"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// A hash of signal objects providing Radar's evaluation for the lifecycle event.
	Signals *RadarAccountEvaluationSignals `json:"signals"`
	// The type of evaluation returned, based on the user's request.
	Type string `json:"type"`
}
