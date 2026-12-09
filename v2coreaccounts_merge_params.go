//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The source resource to merge onto the target Account.
type V2CoreAccountsMergeSourceParams struct {
	// ID of the [Customer](https://docs.stripe.com/api/customers/object). Required when `source.type` is `customer`.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The type of source resource to merge.
	Type *string `form:"type" json:"type"`
}

// Submits a request to merge a source resource onto a target Account. The merge runs asynchronously.
// To resubmit a failed merge, call this endpoint again with the same source and target.
// Returns the Account Merge object, not the merged Account. The response includes any merge errors
// Stripe found during submission. If the merge is `pending`, later validation can add errors to the object.
type V2CoreAccountsMergeParams struct {
	Params `form:"*"`
	// The ID of the target [Account](https://docs.stripe.com/api/v2/core/accounts) associated with the Account Merge.
	AccountID *string `form:"-" json:"-"` // Included in URL
	// Whether to fill `null` fields on the target Account with corresponding values from the source when those fields would otherwise cause a conflict.
	// If `true`, Stripe uses the source values, which may change the status of capabilities on the target Account.
	// If `false`, Stripe reports those conflicts instead. Defaults to `false` for a new merge.
	// If omitted when resubmitting a failed merge, Stripe uses the previously set value.
	PopulateNullTargetFieldsFromSource *bool `form:"populate_null_target_fields_from_source" json:"populate_null_target_fields_from_source,omitempty"`
	// The source resource to merge onto the target Account.
	Source *V2CoreAccountsMergeSourceParams `form:"source" json:"source,omitempty"`
}

// The source resource to merge onto the target Account.
type V2CoreAccountsMergeCreateSourceParams struct {
	// ID of the [Customer](https://docs.stripe.com/api/customers/object). Required when `source.type` is `customer`.
	Customer *string `form:"customer" json:"customer,omitempty"`
	// The type of source resource to merge.
	Type *string `form:"type" json:"type"`
}

// Submits a request to merge a source resource onto a target Account. The merge runs asynchronously.
// To resubmit a failed merge, call this endpoint again with the same source and target.
// Returns the Account Merge object, not the merged Account. The response includes any merge errors
// Stripe found during submission. If the merge is `pending`, later validation can add errors to the object.
type V2CoreAccountsMergeCreateParams struct {
	Params `form:"*"`
	// The ID of the target [Account](https://docs.stripe.com/api/v2/core/accounts) to merge the source onto.
	AccountID *string `form:"-" json:"-"` // Included in URL
	// Whether to fill `null` fields on the target Account with corresponding values from the source when those fields would otherwise cause a conflict.
	// If `true`, Stripe uses the source values, which may change the status of capabilities on the target Account.
	// If `false`, Stripe reports those conflicts instead. Defaults to `false` for a new merge.
	// If omitted when resubmitting a failed merge, Stripe uses the previously set value.
	PopulateNullTargetFieldsFromSource *bool `form:"populate_null_target_fields_from_source" json:"populate_null_target_fields_from_source,omitempty"`
	// The source resource to merge onto the target Account.
	Source *V2CoreAccountsMergeCreateSourceParams `form:"source" json:"source"`
}

// Retrieves an Account Merge associated with an Account.
// Returns the Account Merge object with its current status and any recorded errors.
// Retrieving the merge doesn't recompute its errors.
type V2CoreAccountsMergeRetrieveParams struct {
	Params `form:"*"`
	// The ID of the target [Account](https://docs.stripe.com/api/v2/core/accounts) associated with the Account Merge.
	AccountID *string `form:"-" json:"-"` // Included in URL
}
