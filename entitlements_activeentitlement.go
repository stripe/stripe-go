//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Retrieve a list of active entitlements for a customer
type EntitlementsActiveEntitlementListParams struct {
	ListParams `form:"*"`
	// The ID of the customer.
	Customer *string `form:"customer" json:"customer"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *EntitlementsActiveEntitlementListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve an active entitlement
type EntitlementsActiveEntitlementParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *EntitlementsActiveEntitlementParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve an active entitlement
type EntitlementsActiveEntitlementRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *EntitlementsActiveEntitlementRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// An active entitlement describes access to a feature for a customer.
type EntitlementsActiveEntitlement struct {
	APIResource
	// The [Feature](https://docs.stripe.com/api/entitlements/feature) that the customer is entitled to.
	Feature *EntitlementsFeature `json:"feature"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// A unique key you provide as your own system identifier. This may be up to 80 characters.
	LookupKey string `json:"lookup_key"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
}

// EntitlementsActiveEntitlementList is a list of ActiveEntitlements as retrieved from a list endpoint.
type EntitlementsActiveEntitlementList struct {
	APIResource
	ListMeta
	Data []*EntitlementsActiveEntitlement `json:"data"`
}
