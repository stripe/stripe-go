//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// Reason this version cannot accept a new invocation, or null when it is available.
type V2ExtendExtensionVersionEligibilityReason string

// List of values that V2ExtendExtensionVersionEligibilityReason can take
const (
	V2ExtendExtensionVersionEligibilityReasonVersionArchived   V2ExtendExtensionVersionEligibilityReason = "version_archived"
	V2ExtendExtensionVersionEligibilityReasonVersionDeprecated V2ExtendExtensionVersionEligibilityReason = "version_deprecated"
)

// Format of the schema definition.
type V2ExtendExtensionVersionSchemasConfigurationType string

// List of values that V2ExtendExtensionVersionSchemasConfigurationType can take
const (
	V2ExtendExtensionVersionSchemasConfigurationTypeJSONSchema V2ExtendExtensionVersionSchemasConfigurationType = "json_schema"
)

// Format of the schema definition.
type V2ExtendExtensionVersionSchemasInputType string

// List of values that V2ExtendExtensionVersionSchemasInputType can take
const (
	V2ExtendExtensionVersionSchemasInputTypeJSONSchema V2ExtendExtensionVersionSchemasInputType = "json_schema"
)

// Format of the schema definition.
type V2ExtendExtensionVersionSchemasOutputType string

// List of values that V2ExtendExtensionVersionSchemasOutputType can take
const (
	V2ExtendExtensionVersionSchemasOutputTypeJSONSchema V2ExtendExtensionVersionSchemasOutputType = "json_schema"
)

// Lifecycle status of this version.
type V2ExtendExtensionVersionStatus string

// List of values that V2ExtendExtensionVersionStatus can take
const (
	V2ExtendExtensionVersionStatusArchived   V2ExtendExtensionVersionStatus = "archived"
	V2ExtendExtensionVersionStatusAvailable  V2ExtendExtensionVersionStatus = "available"
	V2ExtendExtensionVersionStatusDeprecated V2ExtendExtensionVersionStatus = "deprecated"
)

// Details of the App and its installation, or null when the Extension is not provided by an App.
type V2ExtendExtensionVersionParentDetailsAppDetails struct {
	// Unique identifier of the App installation in the target account.
	AppInstall string `json:"app_install,omitempty"`
	// Public identifier of the App.
	AppPublicID string `json:"app_public_id,omitempty"`
	// Unique identifier of the App.
	ID string `json:"id,omitempty"`
}

// Current details of the parent Extension.
type V2ExtendExtensionVersionParentDetails struct {
	// Details of the App and its installation, or null when the Extension is not provided by an App.
	AppDetails *V2ExtendExtensionVersionParentDetailsAppDetails `json:"app_details,omitempty"`
	// Current description of the parent Extension.
	Description string `json:"description,omitempty"`
	// Unique identifier of the parent Extension.
	ID string `json:"id"`
	// Interface implemented by the parent Extension.
	InterfaceID string `json:"interface_id"`
	// Current display name of the parent Extension.
	Name string `json:"name"`
}

// Configuration schema for product consumers such as Billing, not API invocation.
type V2ExtendExtensionVersionSchemasConfiguration struct {
	// JSON Schema defining the accepted shape of the value.
	JSONSchema map[string]any `json:"json_schema"`
	// Format of the schema definition.
	Type V2ExtendExtensionVersionSchemasConfigurationType `json:"type"`
}

// Schema for all caller-provided invocation arguments.
type V2ExtendExtensionVersionSchemasInput struct {
	// JSON Schema defining the accepted shape of the value.
	JSONSchema map[string]any `json:"json_schema"`
	// Format of the schema definition.
	Type V2ExtendExtensionVersionSchemasInputType `json:"type"`
}

// Schema for the invocation result.
type V2ExtendExtensionVersionSchemasOutput struct {
	// JSON Schema defining the accepted shape of the value.
	JSONSchema map[string]any `json:"json_schema"`
	// Format of the schema definition.
	Type V2ExtendExtensionVersionSchemasOutputType `json:"type"`
}

// Schemas for configuration and method input and output.
type V2ExtendExtensionVersionSchemas struct {
	// Configuration schema for product consumers such as Billing, not API invocation.
	Configuration *V2ExtendExtensionVersionSchemasConfiguration `json:"configuration"`
	// Schema for all caller-provided invocation arguments.
	Input *V2ExtendExtensionVersionSchemasInput `json:"input"`
	// Schema for the invocation result.
	Output *V2ExtendExtensionVersionSchemasOutput `json:"output"`
}

// A published version of an Extension and the schemas needed to invoke it.
type V2ExtendExtensionVersion struct {
	APIResource
	// Time at which the object was created.
	Created time.Time `json:"created"`
	// Reason this version cannot accept a new invocation, or null when it is available.
	EligibilityReason V2ExtendExtensionVersionEligibilityReason `json:"eligibility_reason,omitempty"`
	// Unique identifier of the parent Extension.
	Extension string `json:"extension"`
	// Composite identifier formed from the Extension ID, @, and the complete semantic version.
	ID string `json:"id"`
	// Whether an existing usage in this account references this version.
	InUse bool `json:"in_use"`
	// Whether the object belongs to live mode or test mode.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// Current details of the parent Extension.
	ParentDetails *V2ExtendExtensionVersionParentDetails `json:"parent_details"`
	// Schemas for configuration and method input and output.
	Schemas *V2ExtendExtensionVersionSchemas `json:"schemas"`
	// Lifecycle status of this version.
	Status V2ExtendExtensionVersionStatus `json:"status"`
	// Complete semantic version, including any prerelease and build metadata.
	Version string `json:"version"`
}
