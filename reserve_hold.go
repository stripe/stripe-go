//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// Indicates which party created this ReserveHold.
type ReserveHoldCreatedBy string

// List of values that ReserveHoldCreatedBy can take
const (
	ReserveHoldCreatedByApplication ReserveHoldCreatedBy = "application"
	ReserveHoldCreatedByStripe      ReserveHoldCreatedBy = "stripe"
)

// The balance destination to which the reserved funds are sent.
type ReserveHoldDestination string

// List of values that ReserveHoldDestination can take
const (
	ReserveHoldDestinationOther              ReserveHoldDestination = "other"
	ReserveHoldDestinationRiskReserved       ReserveHoldDestination = "risk_reserved"
	ReserveHoldDestinationSettlementReserved ReserveHoldDestination = "settlement_reserved"
)

// The reason for the ReserveHold.
type ReserveHoldReason string

// List of values that ReserveHoldReason can take
const (
	ReserveHoldReasonCharge     ReserveHoldReason = "charge"
	ReserveHoldReasonStandalone ReserveHoldReason = "standalone"
)

// Which source balance type this ReserveHold reserves funds from. One of `bank_account`, `card`, or `fpx`.
type ReserveHoldSourceType string

// List of values that ReserveHoldSourceType can take
const (
	ReserveHoldSourceTypeBankAccount ReserveHoldSourceType = "bank_account"
	ReserveHoldSourceTypeCard        ReserveHoldSourceType = "card"
	ReserveHoldSourceTypeFPX         ReserveHoldSourceType = "fpx"
)

// Returns a list of ReserveHolds on your account or on one of your connected accounts. The ReserveHolds are returned in sorted order, with the most recent ReserveHolds appearing first.
type ReserveHoldListParams struct {
	ListParams `form:"*"`
	// Only return ReserveHolds associated with the currency specified by this currency code. Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Only return ReserveHolds that are releasable.
	IsReleasable *bool   `form:"is_releasable" json:"is_releasable,omitempty"`
	Reason       *string `form:"reason" json:"reason,omitempty"`
	// Only return ReserveHolds associated with the ReservePlan specified by this ReservePlan ID.
	ReservePlan *string `form:"reserve_plan" json:"reserve_plan,omitempty"`
	// Only return ReserveHolds associated with the ReserveRelease specified by this ReserveRelease ID.
	ReserveRelease *string `form:"reserve_release" json:"reserve_release,omitempty"`
	// Only return ReserveHolds associated with the Charge specified by this source charge ID.
	SourceCharge *string `form:"source_charge" json:"source_charge,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ReserveHoldListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve a ReserveHold on your account or on one of your connected accounts.
type ReserveHoldParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ReserveHoldParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve a ReserveHold on your account or on one of your connected accounts.
type ReserveHoldRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ReserveHoldRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// List of ReserveReleases and the amounts released from this ReserveHold.
type ReserveHoldReleaseDetail struct {
	// The amount released by the ReserveRelease from this ReserveHold. A positive integer representing how much is released in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount int64 `json:"amount"`
	// The ReserveRelease which released funds from this ReserveHold (e.g., resrel_123).
	ReserveRelease string `json:"reserve_release"`
}
type ReserveHoldReleaseSchedule struct {
	// The time after which the ReserveHold is requested to be released.
	ReleaseAfter int64 `json:"release_after"`
	// The time at which the ReserveHold is scheduled to be released, automatically set to midnight UTC of the day after `release_after`.
	ScheduledRelease int64 `json:"scheduled_release"`
}

// A ReserveHold holds a portion of an account's funds until it's released. Stripe or the account's platform can create a ReserveHold directly, and a ReservePlan creates ReserveHolds automatically from incoming Charges.
type ReserveHold struct {
	APIResource
	// Amount reserved. A positive integer representing how much is reserved in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount int64 `json:"amount"`
	// Amount in cents that can be released from this ReserveHold
	AmountReleasable int64 `json:"amount_releasable,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Indicates which party created this ReserveHold.
	CreatedBy ReserveHoldCreatedBy `json:"created_by"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// The balance destination to which the reserved funds are sent.
	Destination ReserveHoldDestination `json:"destination"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Whether there are any funds available to release on this ReserveHold. Note that if the ReserveHold is in the process of being released, this could be false, even though the funds haven't been fully released yet.
	IsReleasable bool `json:"is_releasable,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The reason for the ReserveHold.
	Reason ReserveHoldReason `json:"reason"`
	// List of ReserveReleases and the amounts released from this ReserveHold.
	ReleaseDetails  []*ReserveHoldReleaseDetail `json:"release_details,omitempty"`
	ReleaseSchedule *ReserveHoldReleaseSchedule `json:"release_schedule"`
	// The ReservePlan which produced this ReserveHold (i.e., resplan_123)
	ReservePlan *ReservePlan `json:"reserve_plan"`
	// The Charge which funded this ReserveHold (e.g., ch_123)
	SourceCharge *Charge `json:"source_charge"`
	// Which source balance type this ReserveHold reserves funds from. One of `bank_account`, `card`, or `fpx`.
	SourceType ReserveHoldSourceType `json:"source_type"`
}

// ReserveHoldList is a list of Holds as retrieved from a list endpoint.
type ReserveHoldList struct {
	APIResource
	ListMeta
	Data []*ReserveHold `json:"data"`
}

// UnmarshalJSON handles deserialization of a ReserveHold.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (r *ReserveHold) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		r.ID = id
		return nil
	}

	type reserveHold ReserveHold
	var v reserveHold
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*r = ReserveHold(v)
	return nil
}
