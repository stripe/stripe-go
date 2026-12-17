//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// Indicates which party created this ReservePlan.
type ReservePlanCreatedBy string

// List of values that ReservePlanCreatedBy can take
const (
	ReservePlanCreatedByApplication ReservePlanCreatedBy = "application"
	ReservePlanCreatedByStripe      ReservePlanCreatedBy = "stripe"
)

// The balance destination to which the reserved funds are sent.
type ReservePlanDestination string

// List of values that ReservePlanDestination can take
const (
	ReservePlanDestinationOther              ReservePlanDestination = "other"
	ReservePlanDestinationRiskReserved       ReservePlanDestination = "risk_reserved"
	ReservePlanDestinationSettlementReserved ReservePlanDestination = "settlement_reserved"
)

// The current status of the ReservePlan. The ReservePlan only affects charges if it is `active`.
type ReservePlanStatus string

// List of values that ReservePlanStatus can take
const (
	ReservePlanStatusActive   ReservePlanStatus = "active"
	ReservePlanStatusDisabled ReservePlanStatus = "disabled"
	ReservePlanStatusExpired  ReservePlanStatus = "expired"
	ReservePlanStatusOther    ReservePlanStatus = "other"
)

// The type of the ReservePlan.
type ReservePlanType string

// List of values that ReservePlanType can take
const (
	ReservePlanTypeFixedRelease   ReservePlanType = "fixed_release"
	ReservePlanTypeManualRelease  ReservePlanType = "manual_release"
	ReservePlanTypeOther          ReservePlanType = "other"
	ReservePlanTypeRollingRelease ReservePlanType = "rolling_release"
)

// Returns a list of ReservePlans on your account or on one of your connected accounts. The ReservePlans are returned in sorted order, with the most recent ReservePlans appearing first.
type ReservePlanListParams struct {
	ListParams `form:"*"`
	// Only return ReservePlans with the specified destination. If omitted, returns ReservePlans with any destination.
	Destination *string `form:"destination" json:"destination,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Only return ReservePlans with the specified status. If omitted, returns ReservePlans with any status.
	Status *string `form:"status" json:"status,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ReservePlanListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve a ReservePlan on your account or on one of your connected accounts.
type ReservePlanParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ReservePlanParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve a ReservePlan on your account or on one of your connected accounts.
type ReservePlanRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ReservePlanRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

type ReservePlanFixedRelease struct {
	// The time after which all reserved funds are requested for release.
	ReleaseAfter int64 `json:"release_after"`
	// The time at which reserved funds are scheduled for release, automatically set to midnight UTC of the day after `release_after`.
	ScheduledRelease int64 `json:"scheduled_release"`
}
type ReservePlanManualRelease struct{}
type ReservePlanRollingRelease struct {
	// The number of days to reserve funds before releasing.
	DaysAfterCharge int64 `json:"days_after_charge"`
	// The number of days after a payment's `fulfillment_date` to reserve funds before releasing them. The hold releases at midnight UTC that many days after the fulfillment date. Charges without a `fulfillment_date` use `days_after_charge`.
	DaysAfterFulfillment int64 `json:"days_after_fulfillment,omitempty"`
	// The time at which the ReservePlan expires.
	ExpiresOn int64 `json:"expires_on"`
}

// ReservePlans are used to automatically place holds on a merchant's funds until the plan expires. It takes a portion of each incoming Charge (including those resulting from a Transfer from a platform account).
type ReservePlan struct {
	APIResource
	// The amount, in the smallest unit of the plan's currency, at or above which the plan pauses collection. Stripe compares the threshold with the amount in the plan's destination balance in that currency. The plan stays `active` and resumes collection when the balance falls below the threshold. Omitted if no threshold is set. The plan may briefly collect above the threshold while the collection status update propagates.
	CollectionThreshold int64 `json:"collection_threshold,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Indicates which party created this ReservePlan.
	CreatedBy ReservePlanCreatedBy `json:"created_by"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies). An unset currency indicates that the plan applies to all currencies.
	Currency Currency `json:"currency"`
	// The balance destination to which the reserved funds are sent.
	Destination ReservePlanDestination `json:"destination"`
	// Time at which the ReservePlan was disabled.
	DisabledAt   int64                    `json:"disabled_at"`
	FixedRelease *ReservePlanFixedRelease `json:"fixed_release,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode      bool                      `json:"livemode"`
	ManualRelease *ReservePlanManualRelease `json:"manual_release,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The percent of each Charge to reserve.
	Percent        int64                      `json:"percent"`
	RollingRelease *ReservePlanRollingRelease `json:"rolling_release,omitempty"`
	// The current status of the ReservePlan. The ReservePlan only affects charges if it is `active`.
	Status ReservePlanStatus `json:"status"`
	// The type of the ReservePlan.
	Type ReservePlanType `json:"type"`
}

// ReservePlanList is a list of Plans as retrieved from a list endpoint.
type ReservePlanList struct {
	APIResource
	ListMeta
	Data []*ReservePlan `json:"data"`
}

// UnmarshalJSON handles deserialization of a ReservePlan.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (r *ReservePlan) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		r.ID = id
		return nil
	}

	type reservePlan ReservePlan
	var v reservePlan
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*r = ReservePlan(v)
	return nil
}
