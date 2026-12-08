//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The result of an Account tax information requirements update. This does not indicate that tax information collection is complete.
type V2CoreAccountTaxInformationRequirementsUpdateResult struct {
	APIResource
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// Whether the update completed successfully. This does not indicate that tax information collection is complete.
	Success bool `json:"success"`
}
