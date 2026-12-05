//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Deletes the feature attachment to a product
type ProductFeatureParams struct {
	Params `form:"*"`
	// Unique identifier for the object.
	Product *string `form:"-"` // Included in URL
	// The ID of the [Feature](https://docs.stripe.com/api/entitlements/feature) object attached to this product.
	EntitlementFeature *string `form:"entitlement_feature" json:"entitlement_feature,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ProductFeatureParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve a list of features for a product
type ProductFeatureListParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Product *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ProductFeatureListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Deletes the feature attachment to a product
type ProductFeatureDeleteParams struct {
	Params `form:"*"`
	// Unique identifier for the object.
	Product *string `form:"-"` // Included in URL
}

// Retrieves a product_feature, which represents a feature attachment to a product
type ProductFeatureRetrieveParams struct {
	Params `form:"*"`
	// The ID of the product.
	Product *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ProductFeatureRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Creates a product_feature, which represents a feature attachment to a product
type ProductFeatureCreateParams struct {
	Params `form:"*"`
	// Unique identifier for the object.
	Product *string `form:"-"` // Included in URL
	// The ID of the [Feature](https://docs.stripe.com/api/entitlements/feature) object attached to this product.
	EntitlementFeature *string `form:"entitlement_feature" json:"entitlement_feature"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *ProductFeatureCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// A product_feature represents an attachment between a feature and a product.
// When a product is purchased that has a feature attached, Stripe will create an entitlement to the feature for the purchasing customer.
type ProductFeature struct {
	APIResource
	Deleted bool `json:"deleted,omitempty"`
	// A feature represents a monetizable ability or functionality in your system.
	// Features can be assigned to products, and when those products are purchased, Stripe will create an entitlement to the feature for the purchasing customer.
	EntitlementFeature *EntitlementsFeature `json:"entitlement_feature"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
}

// ProductFeatureList is a list of ProductFeatures as retrieved from a list endpoint.
type ProductFeatureList struct {
	APIResource
	ListMeta
	Data []*ProductFeature `json:"data"`
}
