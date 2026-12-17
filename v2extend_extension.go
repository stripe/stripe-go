//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// Details of the App and its installation, or null when the Extension is not provided by an App.
type V2ExtendExtensionAppDetails struct {
	// Unique identifier of the App installation in the target account.
	AppInstall string `json:"app_install,omitempty"`
	// Public identifier of the App.
	AppPublicID string `json:"app_public_id,omitempty"`
	// Unique identifier of the App.
	ID string `json:"id,omitempty"`
}

// An Extension exposes installed functionality and its available versions to an account.
type V2ExtendExtension struct {
	APIResource
	// Details of the App and its installation, or null when the Extension is not provided by an App.
	AppDetails *V2ExtendExtensionAppDetails `json:"app_details,omitempty"`
	// Time at which the object was created.
	Created time.Time `json:"created"`
	// Current description of the Extension.
	Description string `json:"description,omitempty"`
	// Unique identifier of the Extension.
	ID string `json:"id"`
	// Interface implemented by the Extension.
	InterfaceID string `json:"interface_id"`
	// Whether an existing usage in this account references the Extension.
	InUse bool `json:"in_use"`
	// Composite identifier of the newest available version, or null when none is available.
	LatestAvailableVersion string `json:"latest_available_version,omitempty"`
	// Whether the object belongs to live mode or test mode.
	Livemode bool `json:"livemode"`
	// Current display name of the Extension.
	Name string `json:"name"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
}
