//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// A machine-readable code identifying the error. Stripe can add new codes over time.
type V2CoreAccountMergeErrorCode string

// List of values that V2CoreAccountMergeErrorCode can take
const (
	V2CoreAccountMergeErrorCodeDeletedSource                                   V2CoreAccountMergeErrorCode = "deleted_source"
	V2CoreAccountMergeErrorCodeDeletedTarget                                   V2CoreAccountMergeErrorCode = "deleted_target"
	V2CoreAccountMergeErrorCodeFieldConflict                                   V2CoreAccountMergeErrorCode = "field_conflict"
	V2CoreAccountMergeErrorCodeFieldConflictWithNullTarget                     V2CoreAccountMergeErrorCode = "field_conflict_with_null_target"
	V2CoreAccountMergeErrorCodeKeyConflict                                     V2CoreAccountMergeErrorCode = "key_conflict"
	V2CoreAccountMergeErrorCodeMetadataUnionExceedsLimit                       V2CoreAccountMergeErrorCode = "metadata_union_exceeds_limit"
	V2CoreAccountMergeErrorCodeSourceAddressCountryInvalid                     V2CoreAccountMergeErrorCode = "source_address_country_invalid"
	V2CoreAccountMergeErrorCodeSourceAddressCountryInvalidPostalCode           V2CoreAccountMergeErrorCode = "source_address_country_invalid_postal_code"
	V2CoreAccountMergeErrorCodeSourceAddressCountryInvalidState                V2CoreAccountMergeErrorCode = "source_address_country_invalid_state"
	V2CoreAccountMergeErrorCodeSourceAddressFieldEmptyString                   V2CoreAccountMergeErrorCode = "source_address_field_empty_string"
	V2CoreAccountMergeErrorCodeSourceAddressStatePostalCodeMismatch            V2CoreAccountMergeErrorCode = "source_address_state_postal_code_mismatch"
	V2CoreAccountMergeErrorCodeSourceCustomerExistsAsV2Account                 V2CoreAccountMergeErrorCode = "source_customer_exists_as_v2_account"
	V2CoreAccountMergeErrorCodeSourceCustomerIsShared                          V2CoreAccountMergeErrorCode = "source_customer_is_shared"
	V2CoreAccountMergeErrorCodeSourceInvalidEmail                              V2CoreAccountMergeErrorCode = "source_invalid_email"
	V2CoreAccountMergeErrorCodeSourceInvalidPhone                              V2CoreAccountMergeErrorCode = "source_invalid_phone"
	V2CoreAccountMergeErrorCodeSourceUnsupportedAddressPostalCode              V2CoreAccountMergeErrorCode = "source_unsupported_address_postal_code"
	V2CoreAccountMergeErrorCodeTargetHasAdditionalConfigurations               V2CoreAccountMergeErrorCode = "target_has_additional_configurations"
	V2CoreAccountMergeErrorCodeTargetHasExistingDeactivatedSourceConfiguration V2CoreAccountMergeErrorCode = "target_has_existing_deactivated_source_configuration"
	V2CoreAccountMergeErrorCodeTargetHasExistingSourceConfiguration            V2CoreAccountMergeErrorCode = "target_has_existing_source_configuration"
	V2CoreAccountMergeErrorCodeTargetHasNoEligibleConfiguration                V2CoreAccountMergeErrorCode = "target_has_no_eligible_configuration"
	V2CoreAccountMergeErrorCodeTargetIsNotCbsp                                 V2CoreAccountMergeErrorCode = "target_is_not_cbsp"
)

// A list of Account configurations associated with the error. `null` if the error doesn't identify any impacted configurations.
type V2CoreAccountMergeErrorImpactedConfiguration string

// List of values that V2CoreAccountMergeErrorImpactedConfiguration can take
const (
	V2CoreAccountMergeErrorImpactedConfigurationBorrower     V2CoreAccountMergeErrorImpactedConfiguration = "borrower"
	V2CoreAccountMergeErrorImpactedConfigurationCardholder   V2CoreAccountMergeErrorImpactedConfiguration = "cardholder"
	V2CoreAccountMergeErrorImpactedConfigurationCardCreator  V2CoreAccountMergeErrorImpactedConfiguration = "card_creator"
	V2CoreAccountMergeErrorImpactedConfigurationCustom       V2CoreAccountMergeErrorImpactedConfiguration = "custom"
	V2CoreAccountMergeErrorImpactedConfigurationCustomer     V2CoreAccountMergeErrorImpactedConfiguration = "customer"
	V2CoreAccountMergeErrorImpactedConfigurationDeveloper    V2CoreAccountMergeErrorImpactedConfiguration = "developer"
	V2CoreAccountMergeErrorImpactedConfigurationMerchant     V2CoreAccountMergeErrorImpactedConfiguration = "merchant"
	V2CoreAccountMergeErrorImpactedConfigurationRecipient    V2CoreAccountMergeErrorImpactedConfiguration = "recipient"
	V2CoreAccountMergeErrorImpactedConfigurationMoneyManager V2CoreAccountMergeErrorImpactedConfiguration = "money_manager"
)

// The type of source resource.
type V2CoreAccountMergeSourceType string

// List of values that V2CoreAccountMergeSourceType can take
const (
	V2CoreAccountMergeSourceTypeCustomer V2CoreAccountMergeSourceType = "customer"
)

// The current status of the merge.
type V2CoreAccountMergeStatus string

// List of values that V2CoreAccountMergeStatus can take
const (
	V2CoreAccountMergeStatusFailed    V2CoreAccountMergeStatus = "failed"
	V2CoreAccountMergeStatusPending   V2CoreAccountMergeStatus = "pending"
	V2CoreAccountMergeStatusReverted  V2CoreAccountMergeStatus = "reverted"
	V2CoreAccountMergeStatusSucceeded V2CoreAccountMergeStatus = "succeeded"
)

// A machine-readable code that explains the current merge status.
type V2CoreAccountMergeStatusDetailsCode string

// List of values that V2CoreAccountMergeStatusDetailsCode can take
const (
	V2CoreAccountMergeStatusDetailsCodeDeterminingStatus    V2CoreAccountMergeStatusDetailsCode = "determining_status"
	V2CoreAccountMergeStatusDetailsCodeIneligible           V2CoreAccountMergeStatusDetailsCode = "ineligible"
	V2CoreAccountMergeStatusDetailsCodePreparingCredentials V2CoreAccountMergeStatusDetailsCode = "preparing_credentials"
	V2CoreAccountMergeStatusDetailsCodeUnresolvedErrors     V2CoreAccountMergeStatusDetailsCode = "unresolved_errors"
)

// The action the user can take, if any, to proceed with the merge.
type V2CoreAccountMergeStatusDetailsResolution string

// List of values that V2CoreAccountMergeStatusDetailsResolution can take
const (
	V2CoreAccountMergeStatusDetailsResolutionNoResolution  V2CoreAccountMergeStatusDetailsResolution = "no_resolution"
	V2CoreAccountMergeStatusDetailsResolutionResolveErrors V2CoreAccountMergeStatusDetailsResolution = "resolve_errors"
)

// A reference to the pair of field paths or metadata keys on the source and target associated with the error. `null` if the error doesn't identify a pair.
type V2CoreAccountMergeErrorImpactedFields struct {
	// The field path or metadata key on the source.
	SourceField string `json:"source_field"`
	// The field path or metadata key on the target Account.
	TargetField string `json:"target_field"`
}

// Errors recorded for the latest merge submission. Stripe can compute errors during submission or asynchronously afterward.
// To recompute the errors for a failed merge, resubmit it with the same source and target.
// Retrieving the merge or updating the source or target doesn't recompute the errors.
// When listing, `errors` is `null` unless requested with `include=errors`; when included and no errors are recorded, it's an empty array.
type V2CoreAccountMergeError struct {
	// A machine-readable code identifying the error. Stripe can add new codes over time.
	Code V2CoreAccountMergeErrorCode `json:"code"`
	// A list of Account configurations associated with the error. `null` if the error doesn't identify any impacted configurations.
	ImpactedConfigurations []V2CoreAccountMergeErrorImpactedConfiguration `json:"impacted_configurations,omitempty"`
	// A reference to the pair of field paths or metadata keys on the source and target associated with the error. `null` if the error doesn't identify a pair.
	ImpactedFields *V2CoreAccountMergeErrorImpactedFields `json:"impacted_fields,omitempty"`
	// Whether or not the user can take an action to resolve the error.
	Resolvable bool `json:"resolvable"`
}

// The source resource for the merge.
type V2CoreAccountMergeSource struct {
	// ID of the [Customer](https://docs.stripe.com/api/customers/object).
	Customer string `json:"customer"`
	// The type of source resource.
	Type V2CoreAccountMergeSourceType `json:"type"`
}

// Details about the current status and any action the user can take. `null` if the merge succeeded or was reverted.
type V2CoreAccountMergeStatusDetails struct {
	// A machine-readable code that explains the current merge status.
	Code V2CoreAccountMergeStatusDetailsCode `json:"code"`
	// The action the user can take, if any, to proceed with the merge.
	Resolution V2CoreAccountMergeStatusDetailsResolution `json:"resolution"`
}

// An Account Merge tracks an asynchronous merge of a source resource onto a target Account. It contains the source and target identifiers, the current merge status, and any recorded errors and guidance for resolving them.
// <!-- -->
// The merge unifies separate representations of the same person or business into a single Account v2 with multiple configurations. After the merge, the source's associated resources are available through the target Account. The merge preserves balances and transaction history and prepares eligible credentials for use on the target. The target keeps its ID, and its identity remains the primary identity of the merged Account.
// <!-- -->
// Stripe checks corresponding fields on the source and target for conflicts before merging. If a corresponding field is `null` on the source and set on the target, Stripe fills the source field with the target value. Stripe combines metadata from both resources.
// <!-- -->
// In private preview, the source can be a [Customer](https://docs.stripe.com/api/customers/object) that doesn't already exist as an Account v2. The target can be an Account v2 with a merchant, money manager, or recipient configuration.
type V2CoreAccountMerge struct {
	APIResource
	// The ID of the target [Account](https://docs.stripe.com/api/v2/core/accounts) for the merge.
	Account string `json:"account"`
	// Time at which the object was created. Represented as an RFC 3339 date and time in UTC with millisecond precision, for example, `2022-09-18T13:22:18.123Z`.
	Created time.Time `json:"created"`
	// Errors recorded for the latest merge submission. Stripe can compute errors during submission or asynchronously afterward.
	// To recompute the errors for a failed merge, resubmit it with the same source and target.
	// Retrieving the merge or updating the source or target doesn't recompute the errors.
	// When listing, `errors` is `null` unless requested with `include=errors`; when included and no errors are recorded, it's an empty array.
	Errors []*V2CoreAccountMergeError `json:"errors,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// Whether the merge uses values from the source to fill otherwise conflicting `null` fields on the target Account.
	PopulateNullTargetFieldsFromSource bool `json:"populate_null_target_fields_from_source"`
	// Time at which the merge was reverted. Represented as an RFC 3339 date and time in UTC with millisecond precision. `null` if the merge hasn't been reverted.
	RevertedAt time.Time `json:"reverted_at,omitempty"`
	// The source resource for the merge.
	Source *V2CoreAccountMergeSource `json:"source"`
	// The current status of the merge.
	Status V2CoreAccountMergeStatus `json:"status"`
	// Details about the current status and any action the user can take. `null` if the merge succeeded or was reverted.
	StatusDetails *V2CoreAccountMergeStatusDetails `json:"status_details,omitempty"`
}
