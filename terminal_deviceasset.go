//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Status of this device asset
type TerminalDeviceAssetStatus string

// List of values that TerminalDeviceAssetStatus can take
const (
	TerminalDeviceAssetStatusActive   TerminalDeviceAssetStatus = "active"
	TerminalDeviceAssetStatusArchived TerminalDeviceAssetStatus = "archived"
)

// Type of this device asset
type TerminalDeviceAssetType string

// List of values that TerminalDeviceAssetType can take
const (
	TerminalDeviceAssetTypeAndroidApk TerminalDeviceAssetType = "android_apk"
)

// Returns a list of DeviceAsset objects.
type TerminalDeviceAssetListParams struct {
	ListParams `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The type of DeviceAssets to list
	Type *string `form:"type" json:"type,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Metadata about the DeviceAsset if the type is android_apk
type TerminalDeviceAssetAndroidApkParams struct {
	// The app's Android application ID. Must contain at least two dot-separated segments, each starting with an ASCII letter and containing only ASCII letters, digits, or underscores. Must be 95 characters or fewer.
	PackageName *string `form:"package_name" json:"package_name"`
}

// Creates a new DeviceAsset object.
type TerminalDeviceAssetParams struct {
	Params `form:"*"`
	// Metadata about the DeviceAsset if the type is android_apk
	AndroidApk *TerminalDeviceAssetAndroidApkParams `form:"android_apk" json:"android_apk,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Name of this DeviceAsset
	Name *string `form:"name" json:"name,omitempty"`
	// Type of this DeviceAsset
	Type *string `form:"type" json:"type,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Archives a DeviceAsset object.
type TerminalDeviceAssetArchiveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetArchiveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Unarchives a DeviceAsset object.
type TerminalDeviceAssetUnarchiveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetUnarchiveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Metadata about the DeviceAsset if the type is android_apk
type TerminalDeviceAssetCreateAndroidApkParams struct {
	// The app's Android application ID. Must contain at least two dot-separated segments, each starting with an ASCII letter and containing only ASCII letters, digits, or underscores. Must be 95 characters or fewer.
	PackageName *string `form:"package_name" json:"package_name"`
}

// Creates a new DeviceAsset object.
type TerminalDeviceAssetCreateParams struct {
	Params `form:"*"`
	// Metadata about the DeviceAsset if the type is android_apk
	AndroidApk *TerminalDeviceAssetCreateAndroidApkParams `form:"android_apk" json:"android_apk,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Name of this DeviceAsset
	Name *string `form:"name" json:"name"`
	// Type of this DeviceAsset
	Type *string `form:"type" json:"type"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve a DeviceAsset object.
type TerminalDeviceAssetRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

type TerminalDeviceAssetAndroidApk struct {
	// Package name of this Android APK
	PackageName string `json:"package_name"`
}

// A DeviceAsset includes metadata to define an asset class for a device.
type TerminalDeviceAsset struct {
	APIResource
	AndroidApk *TerminalDeviceAssetAndroidApk `json:"android_apk,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Name of this device asset
	Name string `json:"name"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Status of this device asset
	Status TerminalDeviceAssetStatus `json:"status"`
	// Type of this device asset
	Type TerminalDeviceAssetType `json:"type"`
}

// TerminalDeviceAssetList is a list of DeviceAssets as retrieved from a list endpoint.
type TerminalDeviceAssetList struct {
	APIResource
	ListMeta
	Data []*TerminalDeviceAsset `json:"data"`
}
