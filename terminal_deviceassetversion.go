//
//
// File generated from our OpenAPI spec
//
//

package stripe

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
	Status TerminalDeviceAssetVersionStatus `json:"status,omitempty"`
	// The asset type of the File object used when creating this object
	Type TerminalDeviceAssetVersionType `json:"type"`
}
