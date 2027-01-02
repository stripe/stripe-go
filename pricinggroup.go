//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// Product pricing governed by this group.
type PricingGroupPricingType string

// List of values that PricingGroupPricingType can take
const (
	PricingGroupPricingTypeInstantPayouts PricingGroupPricingType = "instant_payouts"
	PricingGroupPricingTypePayments       PricingGroupPricingType = "payments"
)

// Kind of pricing group.
type PricingGroupType string

// List of values that PricingGroupType can take
const (
	PricingGroupTypeDefault PricingGroupType = "default"
	PricingGroupTypeNamed   PricingGroupType = "named"
)

// A platform-owned group of accounts that inherit a pricing configuration.
type PricingGroup struct {
	// Name of the group. Default groups are named Default.
	DisplayName string `json:"display_name"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Product pricing governed by this group.
	PricingType PricingGroupPricingType `json:"pricing_type"`
	// ID of the pricing configuration assigned to this group. Null if no configuration is assigned or its ID is unavailable.
	ProfileConfig string `json:"profile_config"`
	// Kind of pricing group.
	Type PricingGroupType `json:"type"`
}

// UnmarshalJSON handles deserialization of a PricingGroup.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (p *PricingGroup) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		p.ID = id
		return nil
	}

	type pricingGroup PricingGroup
	var v pricingGroup
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*p = PricingGroup(v)
	return nil
}
