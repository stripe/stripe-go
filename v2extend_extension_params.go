//
//
// File generated from our OpenAPI spec
//
//

package stripe

// List Extensions visible to the target account. Optionally filter by interface.
type V2ExtendExtensionListParams struct {
	Params `form:"*"`
	// Only return Extensions implementing this interface.
	InterfaceID *string `form:"interface_id" json:"interface_id,omitempty"`
	// Maximum number of results to return, from 1 to 100. Defaults to 10.
	Limit *int64 `form:"limit" json:"limit,omitempty"`
}

// Retrieve the current details of an Extension visible to the target account.
type V2ExtendExtensionParams struct {
	Params `form:"*"`
}

// Retrieve the current details of an Extension visible to the target account.
type V2ExtendExtensionRetrieveParams struct {
	Params `form:"*"`
}
