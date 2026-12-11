//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The type of mandatory update configuration.
type TerminalDeployPlanMandatoryUpdateConfigurationType string

// List of values that TerminalDeployPlanMandatoryUpdateConfigurationType can take
const (
	TerminalDeployPlanMandatoryUpdateConfigurationTypeDeferred  TerminalDeployPlanMandatoryUpdateConfigurationType = "deferred"
	TerminalDeployPlanMandatoryUpdateConfigurationTypeImmediate TerminalDeployPlanMandatoryUpdateConfigurationType = "immediate"
	TerminalDeployPlanMandatoryUpdateConfigurationTypeNever     TerminalDeployPlanMandatoryUpdateConfigurationType = "never"
)

// The current status of the deploy plan.
type TerminalDeployPlanStatus string

// List of values that TerminalDeployPlanStatus can take
const (
	TerminalDeployPlanStatusActive    TerminalDeployPlanStatus = "active"
	TerminalDeployPlanStatusCanceled  TerminalDeployPlanStatus = "canceled"
	TerminalDeployPlanStatusCompleted TerminalDeployPlanStatus = "completed"
	TerminalDeployPlanStatusPaused    TerminalDeployPlanStatus = "paused"
	TerminalDeployPlanStatusSubmitted TerminalDeployPlanStatus = "submitted"
)

// List of activated rollout stages and device counts. For non-progressive plans, `rollout_percent` defaults to `100` and device counts default to `0`. `0` means the count is unavailable, not that no devices checked for or received updates. To see device counts by stage for your next deployment, create a new plan with progressive rollout.
type TerminalDeployPlanActivatedRolloutStage struct {
	// Time at which the rollout stage completed. Measured in seconds since the Unix epoch.
	CompletedAt int64 `json:"completed_at,omitempty"`
	// Total number of devices in deploy group checking for updates since this stage was activated
	ConnectedDeviceCount int64 `json:"connected_device_count"`
	// Total number of devices served for this deploy plan
	CumulativeServedDeviceCount int64 `json:"cumulative_served_device_count"`
	// Percent value of stage from rollout plan
	RolloutPercent int64 `json:"rollout_percent"`
	// Total number of devices in deploy group served updates from this deploy plan since the stage was activated
	ServedDeviceCount int64 `json:"served_device_count"`
	// Time at which the rollout stage started. Measured in seconds since the Unix epoch.
	StartedAt int64 `json:"started_at"`
}

// Rollout state info
type TerminalDeployPlanCurrentRolloutStage struct {
	// Time at which the rollout stage completed. Measured in seconds since the Unix epoch.
	CompletedAt int64 `json:"completed_at,omitempty"`
	// Total number of devices in deploy group checking for updates since this stage was activated
	ConnectedDeviceCount int64 `json:"connected_device_count"`
	// Total number of devices served for this deploy plan
	CumulativeServedDeviceCount int64 `json:"cumulative_served_device_count"`
	// Percent value of stage from rollout plan
	RolloutPercent int64 `json:"rollout_percent"`
	// Total number of devices in deploy group served updates from this deploy plan since the stage was activated
	ServedDeviceCount int64 `json:"served_device_count"`
	// Time at which the rollout stage started. Measured in seconds since the Unix epoch.
	StartedAt int64 `json:"started_at"`
}
type TerminalDeployPlanInstallDeployStatusProgress struct {
	// The number of devices on which the asset version was successfully installed.
	Applied int64 `json:"applied"`
	// The number of devices on which the asset version failed to install.
	Error int64 `json:"error"`
	// The number of devices that have not yet checked the Terminal backend for updates.
	Pending int64 `json:"pending"`
	// The number of devices to which the asset version has been served.
	Served int64 `json:"served"`
}

// Aggregate installation status for each DeviceAssetVersion in this deploy plan. Defaults to an empty array when stats are unavailable.
type TerminalDeployPlanInstallDeployStatus struct {
	// Device asset version id this status associated to
	DeviceAssetVersion string                                         `json:"device_asset_version"`
	Progress           *TerminalDeployPlanInstallDeployStatusProgress `json:"progress"`
}

// Configuration for updates that become mandatory at a specified future time.
type TerminalDeployPlanMandatoryUpdateConfigurationDeferred struct {
	// A timestamp (measured in seconds since the Unix epoch) representing when the updates should be enforced.
	MandatoryAt int64 `json:"mandatory_at"`
}

// Mandatory update configuration for a deploy plan.
type TerminalDeployPlanMandatoryUpdateConfiguration struct {
	// Configuration for updates that become mandatory at a specified future time.
	Deferred *TerminalDeployPlanMandatoryUpdateConfigurationDeferred `json:"deferred,omitempty"`
	// Configuration for updates that become mandatory immediately.
	Immediate map[string]any `json:"immediate,omitempty"`
	// Configuration for updates that never become mandatory.
	Never map[string]any `json:"never,omitempty"`
	// The type of mandatory update configuration.
	Type TerminalDeployPlanMandatoryUpdateConfigurationType `json:"type"`
}

// Preferred Android APK device assets
type TerminalDeployPlanPreferredDeviceAssetsAndroidApk struct {
	// ID of the DeviceAsset for the app that launches automatically when the device starts
	DefaultLaunchApp string `json:"default_launch_app"`
}

// Preferred device assets to use for the deployment
type TerminalDeployPlanPreferredDeviceAssets struct {
	// Preferred Android APK device assets
	AndroidApk *TerminalDeployPlanPreferredDeviceAssetsAndroidApk `json:"android_apk"`
}
type TerminalDeployPlanUninstallDeployStatusProgress struct {
	// The number of devices on which the asset was successfully uninstalled.
	Applied int64 `json:"applied"`
	// The number of devices on which the asset failed to uninstall.
	Error int64 `json:"error"`
	// The number of devices that have not yet checked the Terminal backend for the asset uninstallation request.
	Pending int64 `json:"pending"`
	// The number of devices to which the asset uninstallation request has been served.
	Served int64 `json:"served"`
}

// Aggregate uninstallation status for each DeviceAsset in this deploy plan. Defaults to an empty array when stats are unavailable.
type TerminalDeployPlanUninstallDeployStatus struct {
	// Device asset id this status associated to
	DeviceAsset string                                           `json:"device_asset"`
	Progress    *TerminalDeployPlanUninstallDeployStatusProgress `json:"progress"`
}

// A DeployPlan includes deployment instructions and to-be-deployed assets for a given deploy group.
type TerminalDeployPlan struct {
	// List of activated rollout stages and device counts. For non-progressive plans, `rollout_percent` defaults to `100` and device counts default to `0`. `0` means the count is unavailable, not that no devices checked for or received updates. To see device counts by stage for your next deployment, create a new plan with progressive rollout.
	ActivatedRolloutStages []*TerminalDeployPlanActivatedRolloutStage `json:"activated_rollout_stages"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Rollout state info
	CurrentRolloutStage *TerminalDeployPlanCurrentRolloutStage `json:"current_rollout_stage,omitempty"`
	// Detailed explanation about changes brought by this deploy plan
	Description string `json:"description"`
	// A list of IDs of DeviceAsset objects to uninstall. Any version of this asset will be uninstalled.
	DeviceAssetsToUninstall []string `json:"device_assets_to_uninstall"`
	// A list of IDs of DeviceAssetVersion objects to install.
	DeviceAssetVersionsToInstall []string `json:"device_asset_versions_to_install"`
	// The ID of DeviceDeployGroup this deploy plan points to
	DeviceDeployGroup string `json:"device_deploy_group"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Aggregate installation status for each DeviceAssetVersion in this deploy plan. Defaults to an empty array when stats are unavailable.
	InstallDeployStatuses []*TerminalDeployPlanInstallDeployStatus `json:"install_deploy_statuses"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Mandatory update configuration for a deploy plan.
	MandatoryUpdateConfiguration *TerminalDeployPlanMandatoryUpdateConfiguration `json:"mandatory_update_configuration"`
	// Brief explanation about changes brought by this deploy plan
	Name string `json:"name"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Preferred device assets to use for the deployment
	PreferredDeviceAssets *TerminalDeployPlanPreferredDeviceAssets `json:"preferred_device_assets"`
	// List of stages in percentages which deploy plan should follow
	RolloutPercentages []int64 `json:"rollout_percentages"`
	// The current status of the deploy plan.
	Status TerminalDeployPlanStatus `json:"status"`
	// Total device count affected by this deploy plan. Defaults to 0 when stats are unavailable.
	TotalDeviceCount int64 `json:"total_device_count"`
	// Aggregate uninstallation status for each DeviceAsset in this deploy plan. Defaults to an empty array when stats are unavailable.
	UninstallDeployStatuses []*TerminalDeployPlanUninstallDeployStatus `json:"uninstall_deploy_statuses"`
}
