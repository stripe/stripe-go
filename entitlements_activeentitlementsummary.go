//
//
// File generated from our OpenAPI spec
//
//

package stripe

// A summary of a customer's active entitlements.
type EntitlementsActiveEntitlementSummary struct {
	// The customer that is entitled to this feature.
	Customer string `json:"customer"`
	// The list of entitlements this customer has.
	Entitlements *EntitlementsActiveEntitlementList `json:"entitlements"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
}
