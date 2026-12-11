//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// List of compatible device types for this deploy group
type TerminalDeviceDeployGroupCompatibleDeviceType string

// List of values that TerminalDeviceDeployGroupCompatibleDeviceType can take
const (
	TerminalDeviceDeployGroupCompatibleDeviceTypeStripeS700          TerminalDeviceDeployGroupCompatibleDeviceType = "stripe_s700"
	TerminalDeviceDeployGroupCompatibleDeviceTypeStripeS700Devkit    TerminalDeviceDeployGroupCompatibleDeviceType = "stripe_s700_devkit"
	TerminalDeviceDeployGroupCompatibleDeviceTypeStripeS710          TerminalDeviceDeployGroupCompatibleDeviceType = "stripe_s710"
	TerminalDeviceDeployGroupCompatibleDeviceTypeStripeS710Devkit    TerminalDeviceDeployGroupCompatibleDeviceType = "stripe_s710_devkit"
	TerminalDeviceDeployGroupCompatibleDeviceTypeStripeT600          TerminalDeviceDeployGroupCompatibleDeviceType = "stripe_t600"
	TerminalDeviceDeployGroupCompatibleDeviceTypeStripeT600Devkit    TerminalDeviceDeployGroupCompatibleDeviceType = "stripe_t600_devkit"
	TerminalDeviceDeployGroupCompatibleDeviceTypeVerifoneUx700       TerminalDeviceDeployGroupCompatibleDeviceType = "verifone_ux700"
	TerminalDeviceDeployGroupCompatibleDeviceTypeVerifoneUx700Devkit TerminalDeviceDeployGroupCompatibleDeviceType = "verifone_ux700_devkit"
	TerminalDeviceDeployGroupCompatibleDeviceTypeVerifoneV660p       TerminalDeviceDeployGroupCompatibleDeviceType = "verifone_v660p"
	TerminalDeviceDeployGroupCompatibleDeviceTypeVerifoneV660pDevkit TerminalDeviceDeployGroupCompatibleDeviceType = "verifone_v660p_devkit"
)

// Deletes a DeviceDeployGroup object. Remove all location assignments from the deploy group before deleting it.
type TerminalDeviceDeployGroupParams struct {
	Params `form:"*"`
	// List of compatible device types for this device deploy group.
	CompatibleDeviceTypes []*string `form:"compatible_device_types" json:"compatible_device_types,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Whether or not this is the default device deploy group.
	IsDefault *bool `form:"is_default" json:"is_default,omitempty"`
	// Name of the device deploy group.
	Name *string `form:"name" json:"name,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceDeployGroupParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Returns a list of DeviceDeployGroup objects.
type TerminalDeviceDeployGroupListParams struct {
	ListParams `form:"*"`
	// Device type that maps to a deploy group
	DeviceType *string `form:"device_type" json:"device_type,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Whether or not to return default device deploy groups
	IsDefault *bool `form:"is_default" json:"is_default,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceDeployGroupListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Deletes a DeviceDeployGroup object. Remove all location assignments from the deploy group before deleting it.
type TerminalDeviceDeployGroupDeleteParams struct {
	Params `form:"*"`
}

// Retrieves a DeviceDeployGroup object.
type TerminalDeviceDeployGroupRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceDeployGroupRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Updates a new DeviceDeployGroup object.
type TerminalDeviceDeployGroupUpdateParams struct {
	Params `form:"*"`
	// List of compatible device types for this device deploy group.
	CompatibleDeviceTypes []*string `form:"compatible_device_types" json:"compatible_device_types,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Name of the device deploy group.
	Name *string `form:"name" json:"name,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceDeployGroupUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Creates a new DeviceDeployGroup object.
type TerminalDeviceDeployGroupCreateParams struct {
	Params `form:"*"`
	// List of compatible device types for this device deploy group.
	CompatibleDeviceTypes []*string `form:"compatible_device_types" json:"compatible_device_types"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Whether or not this is the default device deploy group.
	IsDefault *bool `form:"is_default" json:"is_default,omitempty"`
	// Name of the device deploy group.
	Name *string `form:"name" json:"name"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceDeployGroupCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Preferred Android APK device assets
type TerminalDeviceDeployGroupPreferredDeviceAssetsAndroidApk struct {
	// ID of the DeviceAsset for the app that launches automatically when the device starts
	DefaultLaunchApp string `json:"default_launch_app"`
}

// Preferred device assets to use for the deployment
type TerminalDeviceDeployGroupPreferredDeviceAssets struct {
	// Preferred Android APK device assets
	AndroidApk *TerminalDeviceDeployGroupPreferredDeviceAssetsAndroidApk `json:"android_apk"`
}

// A device deploy group represents the deployable device assets for a set of readers with the same device type at a particular location.
type TerminalDeviceDeployGroup struct {
	APIResource
	// List of compatible device types for this deploy group
	CompatibleDeviceTypes []TerminalDeviceDeployGroupCompatibleDeviceType `json:"compatible_device_types"`
	// Number of devices served assets from this device deploy group within the last 24 hours.
	ConnectedDevicesLast24HoursCount int64 `json:"connected_devices_last_24_hours_count"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// A list of device asset versions currently in this device deploy group
	CurrentDeviceAssetVersions []*TerminalDeviceAssetVersion `json:"current_device_asset_versions"`
	Deleted                    bool                          `json:"deleted,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Whether or not this is the default device deploy group
	IsDefault bool `json:"is_default"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Name of this device deploy group
	Name string `json:"name"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Preferred device assets to use for the deployment
	PreferredDeviceAssets *TerminalDeviceDeployGroupPreferredDeviceAssets `json:"preferred_device_assets"`
	// Number of devices assigned to this device deploy group.
	TotalDeviceCount int64 `json:"total_device_count"`
}

// TerminalDeviceDeployGroupList is a list of DeviceDeployGroups as retrieved from a list endpoint.
type TerminalDeviceDeployGroupList struct {
	APIResource
	ListMeta
	Data []*TerminalDeviceDeployGroup `json:"data"`
}

// UnmarshalJSON handles deserialization of a TerminalDeviceDeployGroup.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (t *TerminalDeviceDeployGroup) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		t.ID = id
		return nil
	}

	type terminalDeviceDeployGroup TerminalDeviceDeployGroup
	var v terminalDeviceDeployGroup
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*t = TerminalDeviceDeployGroup(v)
	return nil
}
