//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The type of evaluation event.
type RadarCustomerEvaluationEventType string

// List of values that RadarCustomerEvaluationEventType can take
const (
	RadarCustomerEvaluationEventTypeLogin        RadarCustomerEvaluationEventType = "login"
	RadarCustomerEvaluationEventTypeRegistration RadarCustomerEvaluationEventType = "registration"
)

// The risk level for this signal.
type RadarCustomerEvaluationSignalsAccountSharingRiskLevel string

// List of values that RadarCustomerEvaluationSignalsAccountSharingRiskLevel can take
const (
	RadarCustomerEvaluationSignalsAccountSharingRiskLevelElevated    RadarCustomerEvaluationSignalsAccountSharingRiskLevel = "elevated"
	RadarCustomerEvaluationSignalsAccountSharingRiskLevelHighest     RadarCustomerEvaluationSignalsAccountSharingRiskLevel = "highest"
	RadarCustomerEvaluationSignalsAccountSharingRiskLevelLow         RadarCustomerEvaluationSignalsAccountSharingRiskLevel = "low"
	RadarCustomerEvaluationSignalsAccountSharingRiskLevelNormal      RadarCustomerEvaluationSignalsAccountSharingRiskLevel = "normal"
	RadarCustomerEvaluationSignalsAccountSharingRiskLevelNotAssessed RadarCustomerEvaluationSignalsAccountSharingRiskLevel = "not_assessed"
	RadarCustomerEvaluationSignalsAccountSharingRiskLevelUnknown     RadarCustomerEvaluationSignalsAccountSharingRiskLevel = "unknown"
)

// The risk level for this signal.
type RadarCustomerEvaluationSignalsMultiAccountingRiskLevel string

// List of values that RadarCustomerEvaluationSignalsMultiAccountingRiskLevel can take
const (
	RadarCustomerEvaluationSignalsMultiAccountingRiskLevelElevated    RadarCustomerEvaluationSignalsMultiAccountingRiskLevel = "elevated"
	RadarCustomerEvaluationSignalsMultiAccountingRiskLevelHighest     RadarCustomerEvaluationSignalsMultiAccountingRiskLevel = "highest"
	RadarCustomerEvaluationSignalsMultiAccountingRiskLevelLow         RadarCustomerEvaluationSignalsMultiAccountingRiskLevel = "low"
	RadarCustomerEvaluationSignalsMultiAccountingRiskLevelNormal      RadarCustomerEvaluationSignalsMultiAccountingRiskLevel = "normal"
	RadarCustomerEvaluationSignalsMultiAccountingRiskLevelNotAssessed RadarCustomerEvaluationSignalsMultiAccountingRiskLevel = "not_assessed"
	RadarCustomerEvaluationSignalsMultiAccountingRiskLevelUnknown     RadarCustomerEvaluationSignalsMultiAccountingRiskLevel = "unknown"
)

// Retrieves an CustomerEvaluation object.
type RadarCustomerEvaluationParams struct {
	Params `form:"*"`
	// The ID of a Customer to attach to an entity-less registration evaluation.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Array of context entries for the evaluation.
	EvaluationContext []*RadarCustomerEvaluationEvaluationContextParams `form:"evaluation_context" json:"evaluation_context,omitempty"`
	// The type of evaluation event.
	EventType *string `form:"event_type" json:"event_type,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The outcome status of the evaluation: allowed, restricted, or blocked.
	Status *string `form:"status" json:"status,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *RadarCustomerEvaluationParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Raw client metadata fallback in case a Radar Session is unavailable.
type RadarCustomerEvaluationEvaluationContextClientDetailsDataParams struct {
	// The end user's IP address. Used for proxy detection and IP-clustering signals.
	IP *string `form:"ip" json:"ip"`
	// The referring URL of the login or registration page.
	Referrer *string `form:"referrer" json:"referrer,omitempty"`
	// The User-Agent HTTP header.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Client details context.
type RadarCustomerEvaluationEvaluationContextClientDetailsParams struct {
	// Raw client metadata fallback in case a Radar Session is unavailable.
	Data *RadarCustomerEvaluationEvaluationContextClientDetailsDataParams `form:"data" json:"data,omitempty"`
	// ID for the Radar Session. Required unless data is provided.
	RadarSession *string `form:"radar_session" json:"radar_session,omitempty"`
}

// Customer data
type RadarCustomerEvaluationEvaluationContextCustomerDetailsCustomerDataParams struct {
	// Customer email
	Email *string `form:"email" json:"email,omitempty"`
	// Customer name
	Name *string `form:"name" json:"name,omitempty"`
	// Customer phone
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Customer details context.
type RadarCustomerEvaluationEvaluationContextCustomerDetailsParams struct {
	// The ID of an existing Customer.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Customer data
	CustomerData *RadarCustomerEvaluationEvaluationContextCustomerDetailsCustomerDataParams `form:"customer_data" json:"customer_data,omitempty"`
}

// Array of context entries for the evaluation.
type RadarCustomerEvaluationEvaluationContextParams struct {
	// Client details context.
	ClientDetails *RadarCustomerEvaluationEvaluationContextClientDetailsParams `form:"client_details" json:"client_details,omitempty"`
	// Customer details context.
	CustomerDetails *RadarCustomerEvaluationEvaluationContextCustomerDetailsParams `form:"customer_details" json:"customer_details,omitempty"`
	// The type of context entry.
	Type *string `form:"type" json:"type"`
}

// Retrieves an CustomerEvaluation object.
type RadarCustomerEvaluationRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *RadarCustomerEvaluationRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Raw client metadata fallback in case a Radar Session is unavailable.
type RadarCustomerEvaluationCreateEvaluationContextClientDetailsDataParams struct {
	// The end user's IP address. Used for proxy detection and IP-clustering signals.
	IP *string `form:"ip" json:"ip"`
	// The referring URL of the login or registration page.
	Referrer *string `form:"referrer" json:"referrer,omitempty"`
	// The User-Agent HTTP header.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Client details context.
type RadarCustomerEvaluationCreateEvaluationContextClientDetailsParams struct {
	// Raw client metadata fallback in case a Radar Session is unavailable.
	Data *RadarCustomerEvaluationCreateEvaluationContextClientDetailsDataParams `form:"data" json:"data,omitempty"`
	// ID for the Radar Session. Required unless data is provided.
	RadarSession *string `form:"radar_session" json:"radar_session,omitempty"`
}

// Customer data
type RadarCustomerEvaluationCreateEvaluationContextCustomerDetailsCustomerDataParams struct {
	// Customer email
	Email *string `form:"email" json:"email,omitempty"`
	// Customer name
	Name *string `form:"name" json:"name,omitempty"`
	// Customer phone
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Customer details context.
type RadarCustomerEvaluationCreateEvaluationContextCustomerDetailsParams struct {
	// The ID of an existing Customer.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Customer data
	CustomerData *RadarCustomerEvaluationCreateEvaluationContextCustomerDetailsCustomerDataParams `form:"customer_data" json:"customer_data,omitempty"`
}

// Array of context entries for the evaluation.
type RadarCustomerEvaluationCreateEvaluationContextParams struct {
	// Client details context.
	ClientDetails *RadarCustomerEvaluationCreateEvaluationContextClientDetailsParams `form:"client_details" json:"client_details,omitempty"`
	// Customer details context.
	CustomerDetails *RadarCustomerEvaluationCreateEvaluationContextCustomerDetailsParams `form:"customer_details" json:"customer_details,omitempty"`
	// The type of context entry.
	Type *string `form:"type" json:"type"`
}

// Creates a new CustomerEvaluation object.
type RadarCustomerEvaluationCreateParams struct {
	Params `form:"*"`
	// Array of context entries for the evaluation.
	EvaluationContext []*RadarCustomerEvaluationCreateEvaluationContextParams `form:"evaluation_context" json:"evaluation_context"`
	// The type of evaluation event.
	EventType *string `form:"event_type" json:"event_type"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *RadarCustomerEvaluationCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Reports an event on a CustomerEvaluation object.
type RadarCustomerEvaluationUpdateParams struct {
	Params `form:"*"`
	// The ID of a Customer to attach to an entity-less registration evaluation.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The outcome status of the evaluation: allowed, restricted, or blocked.
	Status *string `form:"status" json:"status,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *RadarCustomerEvaluationUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Data about a failed login event.
type RadarCustomerEvaluationEventLoginFailed struct {
	// The reason why this login failed.
	Reason string `json:"reason"`
}

// Data about a failed registration event.
type RadarCustomerEvaluationEventRegistrationFailed struct {
	// The reason why this registration failed.
	Reason string `json:"reason"`
}

// A list of events that have been reported on this customer evaluation.
type RadarCustomerEvaluationEvent struct {
	// Data about a failed login event.
	LoginFailed *RadarCustomerEvaluationEventLoginFailed `json:"login_failed,omitempty"`
	// Time at which the event occurred. Measured in seconds since the Unix epoch.
	OccurredAt int64 `json:"occurred_at"`
	// Data about a failed registration event.
	RegistrationFailed *RadarCustomerEvaluationEventRegistrationFailed `json:"registration_failed,omitempty"`
	// The type of event that occurred.
	Type string `json:"type"`
}
type RadarCustomerEvaluationSignalsAccountSharingAdditionalDetails struct {
	// Whether the email address is disposable.
	IsDisposableEmail bool `json:"is_disposable_email"`
}
type RadarCustomerEvaluationSignalsAccountSharing struct {
	AdditionalDetails *RadarCustomerEvaluationSignalsAccountSharingAdditionalDetails `json:"additional_details,omitempty"`
	// Time at which the signal was evaluated. Measured in seconds since the Unix epoch.
	EvaluatedAt int64 `json:"evaluated_at"`
	// The risk level for this signal.
	RiskLevel RadarCustomerEvaluationSignalsAccountSharingRiskLevel `json:"risk_level,omitempty"`
	// Score for this signal (between 0.0 and 100.0).
	Score float64 `json:"score"`
}
type RadarCustomerEvaluationSignalsMultiAccountingAdditionalDetails struct {
	// Whether the device fingerprint is reused.
	IsDeviceFingerprintReuse bool `json:"is_device_fingerprint_reuse"`
	// Whether the email address is disposable.
	IsDisposableEmail bool `json:"is_disposable_email"`
	// Whether the email address is reused.
	IsEmailReuse bool `json:"is_email_reuse"`
	// Whether the IP address is reused.
	IsIPReuse bool `json:"is_ip_reuse"`
}
type RadarCustomerEvaluationSignalsMultiAccounting struct {
	AdditionalDetails *RadarCustomerEvaluationSignalsMultiAccountingAdditionalDetails `json:"additional_details,omitempty"`
	// Time at which the signal was evaluated. Measured in seconds since the Unix epoch.
	EvaluatedAt int64 `json:"evaluated_at"`
	// The risk level for this signal.
	RiskLevel RadarCustomerEvaluationSignalsMultiAccountingRiskLevel `json:"risk_level,omitempty"`
	// Score for this signal (between 0.0 and 100.0).
	Score float64 `json:"score"`
}

// A hash of signal objects providing Radar's evaluation of the customer.
type RadarCustomerEvaluationSignals struct {
	AccountSharing  *RadarCustomerEvaluationSignalsAccountSharing  `json:"account_sharing,omitempty"`
	MultiAccounting *RadarCustomerEvaluationSignalsMultiAccounting `json:"multi_accounting,omitempty"`
}

// Customer Evaluation resource returned by the Radar Customer Evaluations API.
type RadarCustomerEvaluation struct {
	APIResource
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	CreatedAt int64 `json:"created_at"`
	// The ID of the Customer to associate with this CustomerEvaluation.
	Customer string `json:"customer,omitempty"`
	// A list of events that have been reported on this customer evaluation.
	Events []*RadarCustomerEvaluationEvent `json:"events"`
	// The type of evaluation event.
	EventType RadarCustomerEvaluationEventType `json:"event_type"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// A hash of signal objects providing Radar's evaluation of the customer.
	Signals *RadarCustomerEvaluationSignals `json:"signals"`
	// The outcome status reported for this evaluation: allowed, restricted, or blocked.
	Status string `json:"status,omitempty"`
}
