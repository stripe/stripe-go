//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// Current P2PE compliance status.
type TerminalDeviceAssetVersionAndroidApkAppReviewP2peComplianceStatus string

// List of values that TerminalDeviceAssetVersionAndroidApkAppReviewP2peComplianceStatus can take
const (
	TerminalDeviceAssetVersionAndroidApkAppReviewP2peComplianceStatusCompliant    TerminalDeviceAssetVersionAndroidApkAppReviewP2peComplianceStatus = "compliant"
	TerminalDeviceAssetVersionAndroidApkAppReviewP2peComplianceStatusNonCompliant TerminalDeviceAssetVersionAndroidApkAppReviewP2peComplianceStatus = "non_compliant"
	TerminalDeviceAssetVersionAndroidApkAppReviewP2peComplianceStatusUnverified   TerminalDeviceAssetVersionAndroidApkAppReviewP2peComplianceStatus = "unverified"
)

// List of compatible device types for this object
type TerminalDeviceAssetVersionCompatibleDeviceType string

// List of values that TerminalDeviceAssetVersionCompatibleDeviceType can take
const (
	TerminalDeviceAssetVersionCompatibleDeviceTypeStripeS700          TerminalDeviceAssetVersionCompatibleDeviceType = "stripe_s700"
	TerminalDeviceAssetVersionCompatibleDeviceTypeStripeS700Devkit    TerminalDeviceAssetVersionCompatibleDeviceType = "stripe_s700_devkit"
	TerminalDeviceAssetVersionCompatibleDeviceTypeStripeS710          TerminalDeviceAssetVersionCompatibleDeviceType = "stripe_s710"
	TerminalDeviceAssetVersionCompatibleDeviceTypeStripeS710Devkit    TerminalDeviceAssetVersionCompatibleDeviceType = "stripe_s710_devkit"
	TerminalDeviceAssetVersionCompatibleDeviceTypeStripeT600          TerminalDeviceAssetVersionCompatibleDeviceType = "stripe_t600"
	TerminalDeviceAssetVersionCompatibleDeviceTypeStripeT600Devkit    TerminalDeviceAssetVersionCompatibleDeviceType = "stripe_t600_devkit"
	TerminalDeviceAssetVersionCompatibleDeviceTypeVerifoneUx700       TerminalDeviceAssetVersionCompatibleDeviceType = "verifone_ux700"
	TerminalDeviceAssetVersionCompatibleDeviceTypeVerifoneUx700Devkit TerminalDeviceAssetVersionCompatibleDeviceType = "verifone_ux700_devkit"
	TerminalDeviceAssetVersionCompatibleDeviceTypeVerifoneV660p       TerminalDeviceAssetVersionCompatibleDeviceType = "verifone_v660p"
	TerminalDeviceAssetVersionCompatibleDeviceTypeVerifoneV660pDevkit TerminalDeviceAssetVersionCompatibleDeviceType = "verifone_v660p_devkit"
)

// The status of this device asset version.
type TerminalDeviceAssetVersionStatus string

// List of values that TerminalDeviceAssetVersionStatus can take
const (
	TerminalDeviceAssetVersionStatusApproved       TerminalDeviceAssetVersionStatus = "approved"
	TerminalDeviceAssetVersionStatusArchived       TerminalDeviceAssetVersionStatus = "archived"
	TerminalDeviceAssetVersionStatusAwaitingReview TerminalDeviceAssetVersionStatus = "awaiting_review"
	TerminalDeviceAssetVersionStatusRejected       TerminalDeviceAssetVersionStatus = "rejected"
)

// The asset type of the File object used when creating this object
type TerminalDeviceAssetVersionType string

// List of values that TerminalDeviceAssetVersionType can take
const (
	TerminalDeviceAssetVersionTypeAndroidApk TerminalDeviceAssetVersionType = "android_apk"
)

// Returns a list of DeviceAssetVersion objects.
type TerminalDeviceAssetVersionListParams struct {
	ListParams `form:"*"`
	// ID of this object's DeviceAsset
	DeviceAsset *string `form:"device_asset" json:"device_asset"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetVersionListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Field that contains app review related data
type TerminalDeviceAssetVersionAppReviewParams struct {
	// Optional instructions and test credentials for the app reviewer to complete review
	Instructions *string                                               `form:"instructions" json:"instructions,omitempty"`
	UnsetFields  []TerminalDeviceAssetVersionAppReviewParamsUnsetField `form:"-" json:"-"`
}

// TerminalDeviceAssetVersionAppReviewParamsUnsetField is the list of fields that can be cleared/unset on TerminalDeviceAssetVersionAppReviewParams.
type TerminalDeviceAssetVersionAppReviewParamsUnsetField string

const (
	TerminalDeviceAssetVersionAppReviewParamsUnsetFieldInstructions TerminalDeviceAssetVersionAppReviewParamsUnsetField = "instructions"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *TerminalDeviceAssetVersionAppReviewParams) AddUnsetField(field TerminalDeviceAssetVersionAppReviewParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Creates a new DeviceAssetVersion object.
type TerminalDeviceAssetVersionParams struct {
	Params `form:"*"`
	// Field that contains app review related data
	AppReview *TerminalDeviceAssetVersionAppReviewParams `form:"app_review" json:"app_review,omitempty"`
	// List of compatible device types for this object
	CompatibleDeviceTypes []*string `form:"compatible_device_types" json:"compatible_device_types,omitempty"`
	// ID of this object's DeviceAsset
	DeviceAsset *string `form:"device_asset" json:"device_asset,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// ID of File object used to create this object
	File *string `form:"file" json:"file,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetVersionParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Archives a DeviceAssetVersion object.
type TerminalDeviceAssetVersionArchiveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetVersionArchiveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Unarchives a DeviceAssetVersion object.
type TerminalDeviceAssetVersionUnarchiveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetVersionUnarchiveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Field that contains app review related data
type TerminalDeviceAssetVersionCreateAppReviewParams struct {
	// Optional instructions and test credentials for the app reviewer to complete review
	Instructions *string                                                     `form:"instructions" json:"instructions,omitempty"`
	UnsetFields  []TerminalDeviceAssetVersionCreateAppReviewParamsUnsetField `form:"-" json:"-"`
}

// TerminalDeviceAssetVersionCreateAppReviewParamsUnsetField is the list of fields that can be cleared/unset on TerminalDeviceAssetVersionCreateAppReviewParams.
type TerminalDeviceAssetVersionCreateAppReviewParamsUnsetField string

const (
	TerminalDeviceAssetVersionCreateAppReviewParamsUnsetFieldInstructions TerminalDeviceAssetVersionCreateAppReviewParamsUnsetField = "instructions"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *TerminalDeviceAssetVersionCreateAppReviewParams) AddUnsetField(field TerminalDeviceAssetVersionCreateAppReviewParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Creates a new DeviceAssetVersion object.
type TerminalDeviceAssetVersionCreateParams struct {
	Params `form:"*"`
	// Field that contains app review related data
	AppReview *TerminalDeviceAssetVersionCreateAppReviewParams `form:"app_review" json:"app_review,omitempty"`
	// List of compatible device types for this object
	CompatibleDeviceTypes []*string `form:"compatible_device_types" json:"compatible_device_types"`
	// ID of this object's DeviceAsset
	DeviceAsset *string `form:"device_asset" json:"device_asset"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// ID of File object used to create this object
	File *string `form:"file" json:"file"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetVersionCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieve a DeviceAssetVersion object.
type TerminalDeviceAssetVersionRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetVersionRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Field that contains app review related data
type TerminalDeviceAssetVersionUpdateAppReviewParams struct {
	// Optional instructions and test credentials for the app reviewer to complete review
	Instructions *string                                                     `form:"instructions" json:"instructions,omitempty"`
	UnsetFields  []TerminalDeviceAssetVersionUpdateAppReviewParamsUnsetField `form:"-" json:"-"`
}

// TerminalDeviceAssetVersionUpdateAppReviewParamsUnsetField is the list of fields that can be cleared/unset on TerminalDeviceAssetVersionUpdateAppReviewParams.
type TerminalDeviceAssetVersionUpdateAppReviewParamsUnsetField string

const (
	TerminalDeviceAssetVersionUpdateAppReviewParamsUnsetFieldInstructions TerminalDeviceAssetVersionUpdateAppReviewParamsUnsetField = "instructions"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *TerminalDeviceAssetVersionUpdateAppReviewParams) AddUnsetField(field TerminalDeviceAssetVersionUpdateAppReviewParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Update a DeviceAssetVersion object.
type TerminalDeviceAssetVersionUpdateParams struct {
	Params `form:"*"`
	// Field that contains app review related data
	AppReview *TerminalDeviceAssetVersionUpdateAppReviewParams `form:"app_review" json:"app_review,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalDeviceAssetVersionUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

type TerminalDeviceAssetVersionAndroidApkAppReview struct {
	// Optional instructions and test credentials for the app reviewer to complete review
	Instructions string `json:"instructions,omitempty"`
	// Current P2PE compliance status.
	P2peComplianceStatus TerminalDeviceAssetVersionAndroidApkAppReviewP2peComplianceStatus `json:"p2pe_compliance_status"`
}
type TerminalDeviceAssetVersionAndroidApk struct {
	AppReview *TerminalDeviceAssetVersionAndroidApkAppReview `json:"app_review"`
	// Positive integer used to determine whether one version is more recent than another, with higher numbers indicating more recent versions
	VersionCode int64 `json:"version_code"`
	// String version number shown to users
	VersionName string `json:"version_name"`
}

// A DeviceAssetVersion defines a unique version of a DeviceAsset.
type TerminalDeviceAssetVersion struct {
	APIResource
	AndroidApk *TerminalDeviceAssetVersionAndroidApk `json:"android_apk,omitempty"`
	// List of compatible device types for this object
	CompatibleDeviceTypes []TerminalDeviceAssetVersionCompatibleDeviceType `json:"compatible_device_types"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// ID of this object's DeviceAsset
	DeviceAsset string `json:"device_asset"`
	// ID of the File containing the APK used to create this DeviceAssetVersion.
	File string `json:"file"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The status of this device asset version.
	Status TerminalDeviceAssetVersionStatus `json:"status"`
	// The asset type of the File object used when creating this object
	Type TerminalDeviceAssetVersionType `json:"type"`
}

// TerminalDeviceAssetVersionList is a list of DeviceAssetVersions as retrieved from a list endpoint.
type TerminalDeviceAssetVersionList struct {
	APIResource
	ListMeta
	Data []*TerminalDeviceAssetVersion `json:"data"`
}

// UnmarshalJSON handles deserialization of a TerminalDeviceAssetVersion.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (t *TerminalDeviceAssetVersion) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		t.ID = id
		return nil
	}

	type terminalDeviceAssetVersion TerminalDeviceAssetVersion
	var v terminalDeviceAssetVersion
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*t = TerminalDeviceAssetVersion(v)
	return nil
}
