//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// Execution status of the Run.
type V2ExtendExtensionRunStatus string

// List of values that V2ExtendExtensionRunStatus can take
const (
	V2ExtendExtensionRunStatusFailed    V2ExtendExtensionRunStatus = "failed"
	V2ExtendExtensionRunStatusSucceeded V2ExtendExtensionRunStatus = "succeeded"
)

// Failure details, or null when the Run has not failed.
type V2ExtendExtensionRunStatusDetailsFailed struct {
	// Safe failure message without provider diagnostics or caller data.
	ErrorMessage string `json:"error_message"`
}

// Additional status details. The failed detail is null when the Run has succeeded.
type V2ExtendExtensionRunStatusDetails struct {
	// Failure details, or null when the Run has not failed.
	Failed *V2ExtendExtensionRunStatusDetailsFailed `json:"failed,omitempty"`
}

// The result of an Extension Version invocation.
type V2ExtendExtensionRun struct {
	APIResource
	// Account in which the invocation executed.
	Account string `json:"account"`
	// Time at which execution completed.
	CompletedAt time.Time `json:"completed_at"`
	// Time at which the object was created.
	Created time.Time `json:"created"`
	// Composite identifier of the Extension Version invoked by this Run.
	ExtensionVersion string `json:"extension_version"`
	// Unique identifier of the Run.
	ID string `json:"id"`
	// Input provided to the invocation.
	Input map[string]any `json:"input"`
	// Whether the object belongs to live mode or test mode.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// Output returned by a successful invocation, or null when the Run has no successful output.
	Output map[string]any `json:"output,omitempty"`
	// Time at which execution started.
	StartedAt time.Time `json:"started_at"`
	// Execution status of the Run.
	Status V2ExtendExtensionRunStatus `json:"status"`
	// Additional status details. The failed detail is null when the Run has succeeded.
	StatusDetails *V2ExtendExtensionRunStatusDetails `json:"status_details"`
}
