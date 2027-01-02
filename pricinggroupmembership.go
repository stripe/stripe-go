//
//
// File generated from our OpenAPI spec
//
//

package stripe

// A connected account's effective pricing groups.
type PricingGroupMembership struct {
	// Effective instant payouts pricing group. Null for custom pricing or when no default group exists.
	InstantPayoutsPricingGroup *PricingGroup `json:"instant_payouts_pricing_group"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Effective payments pricing group. Null for custom pricing or when no default group exists.
	PaymentsPricingGroup *PricingGroup `json:"payments_pricing_group"`
}
