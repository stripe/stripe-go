//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The button style for the choice. Can be `primary` or `secondary`.
type TerminalReaderActionCollectInputsInputSelectionChoiceStyle string

// List of values that TerminalReaderActionCollectInputsInputSelectionChoiceStyle can take
const (
	TerminalReaderActionCollectInputsInputSelectionChoiceStylePrimary   TerminalReaderActionCollectInputsInputSelectionChoiceStyle = "primary"
	TerminalReaderActionCollectInputsInputSelectionChoiceStyleSecondary TerminalReaderActionCollectInputsInputSelectionChoiceStyle = "secondary"
)

// The toggle's default value. Can be `enabled` or `disabled`.
type TerminalReaderActionCollectInputsInputToggleDefaultValue string

// List of values that TerminalReaderActionCollectInputsInputToggleDefaultValue can take
const (
	TerminalReaderActionCollectInputsInputToggleDefaultValueDisabled TerminalReaderActionCollectInputsInputToggleDefaultValue = "disabled"
	TerminalReaderActionCollectInputsInputToggleDefaultValueEnabled  TerminalReaderActionCollectInputsInputToggleDefaultValue = "enabled"
)

// The toggle's collected value. Can be `enabled` or `disabled`.
type TerminalReaderActionCollectInputsInputToggleValue string

// List of values that TerminalReaderActionCollectInputsInputToggleValue can take
const (
	TerminalReaderActionCollectInputsInputToggleValueDisabled TerminalReaderActionCollectInputsInputToggleValue = "disabled"
	TerminalReaderActionCollectInputsInputToggleValueEnabled  TerminalReaderActionCollectInputsInputToggleValue = "enabled"
)

// Type of input being collected.
type TerminalReaderActionCollectInputsInputType string

// List of values that TerminalReaderActionCollectInputsInputType can take
const (
	TerminalReaderActionCollectInputsInputTypeEmail     TerminalReaderActionCollectInputsInputType = "email"
	TerminalReaderActionCollectInputsInputTypeNumeric   TerminalReaderActionCollectInputsInputType = "numeric"
	TerminalReaderActionCollectInputsInputTypePhone     TerminalReaderActionCollectInputsInputType = "phone"
	TerminalReaderActionCollectInputsInputTypeSelection TerminalReaderActionCollectInputsInputType = "selection"
	TerminalReaderActionCollectInputsInputTypeSignature TerminalReaderActionCollectInputsInputType = "signature"
	TerminalReaderActionCollectInputsInputTypeText      TerminalReaderActionCollectInputsInputType = "text"
)

// Whether a surcharge can be applied to this PaymentIntent.
type TerminalReaderActionCollectPaymentMethodSurchargeStatus string

// List of values that TerminalReaderActionCollectPaymentMethodSurchargeStatus can take
const (
	TerminalReaderActionCollectPaymentMethodSurchargeStatusAvailable   TerminalReaderActionCollectPaymentMethodSurchargeStatus = "available"
	TerminalReaderActionCollectPaymentMethodSurchargeStatusUnavailable TerminalReaderActionCollectPaymentMethodSurchargeStatus = "unavailable"
)

// Surcharge amount to be used when confirming the PaymentIntent
type TerminalReaderActionConfirmPaymentIntentConfirmConfigSurchargeConsentCollection string

// List of values that TerminalReaderActionConfirmPaymentIntentConfirmConfigSurchargeConsentCollection can take
const (
	TerminalReaderActionConfirmPaymentIntentConfirmConfigSurchargeConsentCollectionDisabled TerminalReaderActionConfirmPaymentIntentConfirmConfigSurchargeConsentCollection = "disabled"
	TerminalReaderActionConfirmPaymentIntentConfirmConfigSurchargeConsentCollectionEnabled  TerminalReaderActionConfirmPaymentIntentConfirmConfigSurchargeConsentCollection = "enabled"
)

// The type of content to print. Currently supports `image`.
type TerminalReaderActionPrintContentType string

// List of values that TerminalReaderActionPrintContentType can take
const (
	TerminalReaderActionPrintContentTypeImage TerminalReaderActionPrintContentType = "image"
)

// The reason for the refund.
type TerminalReaderActionRefundPaymentReason string

// List of values that TerminalReaderActionRefundPaymentReason can take
const (
	TerminalReaderActionRefundPaymentReasonDuplicate           TerminalReaderActionRefundPaymentReason = "duplicate"
	TerminalReaderActionRefundPaymentReasonFraudulent          TerminalReaderActionRefundPaymentReason = "fraudulent"
	TerminalReaderActionRefundPaymentReasonRequestedByCustomer TerminalReaderActionRefundPaymentReason = "requested_by_customer"
)

// The brand of the destination gift card collected on the reader.
type TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardBrand string

// List of values that TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardBrand can take
const (
	TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardBrandFiservValuelink TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardBrand = "fiserv_valuelink"
	TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardBrandSvs             TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardBrand = "svs"
)

// The gift card operation to perform with the refund amount.
type TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardOperationType string

// List of values that TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardOperationType can take
const (
	TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardOperationTypeActivation TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardOperationType = "activation"
	TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardOperationTypeReload     TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardOperationType = "reload"
)

// Type of information to be displayed by the reader. Only `cart` is currently supported.
type TerminalReaderActionSetReaderDisplayType string

// List of values that TerminalReaderActionSetReaderDisplayType can take
const (
	TerminalReaderActionSetReaderDisplayTypeCart TerminalReaderActionSetReaderDisplayType = "cart"
)

// Status of the action performed by the reader.
type TerminalReaderActionStatus string

// List of values that TerminalReaderActionStatus can take
const (
	TerminalReaderActionStatusFailed     TerminalReaderActionStatus = "failed"
	TerminalReaderActionStatusInProgress TerminalReaderActionStatus = "in_progress"
	TerminalReaderActionStatusSucceeded  TerminalReaderActionStatus = "succeeded"
)

// Type of action performed by the reader.
type TerminalReaderActionType string

// List of values that TerminalReaderActionType can take
const (
	TerminalReaderActionTypeActivateGiftCard     TerminalReaderActionType = "activate_gift_card"
	TerminalReaderActionTypeCashoutGiftCard      TerminalReaderActionType = "cashout_gift_card"
	TerminalReaderActionTypeCheckGiftCardBalance TerminalReaderActionType = "check_gift_card_balance"
	TerminalReaderActionTypeCollectInputs        TerminalReaderActionType = "collect_inputs"
	TerminalReaderActionTypeCollectPaymentMethod TerminalReaderActionType = "collect_payment_method"
	TerminalReaderActionTypeConfirmPaymentIntent TerminalReaderActionType = "confirm_payment_intent"
	TerminalReaderActionTypeDeactivateGiftCard   TerminalReaderActionType = "deactivate_gift_card"
	TerminalReaderActionTypePrintContent         TerminalReaderActionType = "print_content"
	TerminalReaderActionTypeProcessPaymentIntent TerminalReaderActionType = "process_payment_intent"
	TerminalReaderActionTypeProcessSetupIntent   TerminalReaderActionType = "process_setup_intent"
	TerminalReaderActionTypeRefundPayment        TerminalReaderActionType = "refund_payment"
	TerminalReaderActionTypeReloadGiftCard       TerminalReaderActionType = "reload_gift_card"
	TerminalReaderActionTypeSetReaderDisplay     TerminalReaderActionType = "set_reader_display"
)

// The result of the update
type TerminalReaderDeploymentDetailsCompletionStatus string

// List of values that TerminalReaderDeploymentDetailsCompletionStatus can take
const (
	TerminalReaderDeploymentDetailsCompletionStatusDeferredBatteryInsufficient TerminalReaderDeploymentDetailsCompletionStatus = "deferred_battery_insufficient"
	TerminalReaderDeploymentDetailsCompletionStatusDeferredUser                TerminalReaderDeploymentDetailsCompletionStatus = "deferred_user"
	TerminalReaderDeploymentDetailsCompletionStatusFailedDownload              TerminalReaderDeploymentDetailsCompletionStatus = "failed_download"
	TerminalReaderDeploymentDetailsCompletionStatusFailedInstall               TerminalReaderDeploymentDetailsCompletionStatus = "failed_install"
	TerminalReaderDeploymentDetailsCompletionStatusFailedUnknown               TerminalReaderDeploymentDetailsCompletionStatus = "failed_unknown"
	TerminalReaderDeploymentDetailsCompletionStatusPending                     TerminalReaderDeploymentDetailsCompletionStatus = "pending"
	TerminalReaderDeploymentDetailsCompletionStatusServed                      TerminalReaderDeploymentDetailsCompletionStatus = "served"
	TerminalReaderDeploymentDetailsCompletionStatusSuccess                     TerminalReaderDeploymentDetailsCompletionStatus = "success"
)

// The reported device health of the reader. Device health is currently available only for smart readers. `needs_attention` indicates a reported security issue. Informational only, reports can originate from unauthenticated devices, so this field should not be used to block payments or money movement.
type TerminalReaderDeviceHealth string

// List of values that TerminalReaderDeviceHealth can take
const (
	TerminalReaderDeviceHealthNeedsAttention   TerminalReaderDeviceHealth = "needs_attention"
	TerminalReaderDeviceHealthNoIssuesDetected TerminalReaderDeviceHealth = "no_issues_detected"
	TerminalReaderDeviceHealthUnavailable      TerminalReaderDeviceHealth = "unavailable"
)

// The type of condition affecting the reader's device health.
type TerminalReaderDeviceHealthDetailType string

// List of values that TerminalReaderDeviceHealthDetailType can take
const (
	TerminalReaderDeviceHealthDetailTypeUnrecoverableTamper TerminalReaderDeviceHealthDetailType = "unrecoverable_tamper"
)

// Device type of the reader.
type TerminalReaderDeviceType string

// List of values that TerminalReaderDeviceType can take
const (
	TerminalReaderDeviceTypeBBPOSChipper2X         TerminalReaderDeviceType = "bbpos_chipper2x"
	TerminalReaderDeviceTypeBBPOSWisePad3          TerminalReaderDeviceType = "bbpos_wisepad3"
	TerminalReaderDeviceTypeBBPOSWisePOSE          TerminalReaderDeviceType = "bbpos_wisepos_e"
	TerminalReaderDeviceTypeMobilePhoneReader      TerminalReaderDeviceType = "mobile_phone_reader"
	TerminalReaderDeviceTypeSimulatedStripeS700    TerminalReaderDeviceType = "simulated_stripe_s700"
	TerminalReaderDeviceTypeSimulatedStripeS710    TerminalReaderDeviceType = "simulated_stripe_s710"
	TerminalReaderDeviceTypeSimulatedStripeT600    TerminalReaderDeviceType = "simulated_stripe_t600"
	TerminalReaderDeviceTypeSimulatedVerifoneM425  TerminalReaderDeviceType = "simulated_verifone_m425"
	TerminalReaderDeviceTypeSimulatedVerifoneP630  TerminalReaderDeviceType = "simulated_verifone_p630"
	TerminalReaderDeviceTypeSimulatedVerifoneUx700 TerminalReaderDeviceType = "simulated_verifone_ux700"
	TerminalReaderDeviceTypeSimulatedVerifoneV660p TerminalReaderDeviceType = "simulated_verifone_v660p"
	TerminalReaderDeviceTypeSimulatedWisePOSE      TerminalReaderDeviceType = "simulated_wisepos_e"
	TerminalReaderDeviceTypeStripeM2               TerminalReaderDeviceType = "stripe_m2"
	TerminalReaderDeviceTypeStripeS700             TerminalReaderDeviceType = "stripe_s700"
	TerminalReaderDeviceTypeStripeS700Devkit       TerminalReaderDeviceType = "stripe_s700_devkit"
	TerminalReaderDeviceTypeStripeS710             TerminalReaderDeviceType = "stripe_s710"
	TerminalReaderDeviceTypeStripeS710Devkit       TerminalReaderDeviceType = "stripe_s710_devkit"
	TerminalReaderDeviceTypeStripeT600             TerminalReaderDeviceType = "stripe_t600"
	TerminalReaderDeviceTypeStripeT600Devkit       TerminalReaderDeviceType = "stripe_t600_devkit"
	TerminalReaderDeviceTypeVerifoneP400           TerminalReaderDeviceType = "verifone_P400"
	TerminalReaderDeviceTypeVerifoneM425           TerminalReaderDeviceType = "verifone_m425"
	TerminalReaderDeviceTypeVerifoneP630           TerminalReaderDeviceType = "verifone_p630"
	TerminalReaderDeviceTypeVerifoneUx700          TerminalReaderDeviceType = "verifone_ux700"
	TerminalReaderDeviceTypeVerifoneUx700Devkit    TerminalReaderDeviceType = "verifone_ux700_devkit"
	TerminalReaderDeviceTypeVerifoneV660p          TerminalReaderDeviceType = "verifone_v660p"
	TerminalReaderDeviceTypeVerifoneV660pDevkit    TerminalReaderDeviceType = "verifone_v660p_devkit"
)

// The networking status of the reader. This value is `null` for mobile readers. We do not recommend using this field in flows that may block taking payments.
type TerminalReaderStatus string

// List of values that TerminalReaderStatus can take
const (
	TerminalReaderStatusOffline TerminalReaderStatus = "offline"
	TerminalReaderStatusOnline  TerminalReaderStatus = "online"
)

// Deletes a Reader object.
type TerminalReaderParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Custom label given to the reader for easier identification. If no label is specified, the registration code will be used.
	Label *string `form:"label" json:"label,omitempty"`
	// The location to assign the reader to.
	Location *string `form:"location" json:"location,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// A code generated by the reader used for registering to an account.
	RegistrationCode *string                          `form:"registration_code" json:"registration_code,omitempty"`
	UnsetFields      []TerminalReaderParamsUnsetField `form:"-" json:"-"`
}

// TerminalReaderParamsUnsetField is the list of fields that can be cleared/unset on TerminalReaderParams.
type TerminalReaderParamsUnsetField string

const (
	TerminalReaderParamsUnsetFieldLabel    TerminalReaderParamsUnsetField = "label"
	TerminalReaderParamsUnsetFieldMetadata TerminalReaderParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *TerminalReaderParams) AddUnsetField(field TerminalReaderParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *TerminalReaderParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Filters readers by deployment details
type TerminalReaderListDeploymentDetailsParams struct {
	// Filters readers by deployment completion status
	CompletionStatuses []*string `form:"completion_statuses" json:"completion_statuses"`
}

// Filters readers by a device health condition type
type TerminalReaderListDeviceHealthDetailsParams struct {
	// Filters readers by a device health condition type.
	Type *string `form:"type" json:"type,omitempty"`
}

// Returns a list of Reader objects.
type TerminalReaderListParams struct {
	ListParams `form:"*"`
	// Filters readers by deployment details
	DeploymentDetails *TerminalReaderListDeploymentDetailsParams `form:"deployment_details" json:"deployment_details,omitempty"`
	// Filters readers by device deploy group
	DeviceDeployGroup *string `form:"device_deploy_group" json:"device_deploy_group,omitempty"`
	// Filters readers by device health
	DeviceHealth *string `form:"device_health" json:"device_health,omitempty"`
	// Filters readers by a device health condition type
	DeviceHealthDetails *TerminalReaderListDeviceHealthDetailsParams `form:"device_health_details" json:"device_health_details,omitempty"`
	// Filters readers by device type
	DeviceType *string `form:"device_type" json:"device_type,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A location ID to filter the response list to only readers at the specific location
	Location *string `form:"location" json:"location,omitempty"`
	// Filters readers by serial number
	SerialNumber *string `form:"serial_number" json:"serial_number,omitempty"`
	// A status filter to filter readers to only offline or online readers
	Status *string `form:"status" json:"status,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The initial balance to set on the gift card.
type TerminalReaderActivateGiftCardBalanceParams struct {
	// The initial balance amount to be loaded when activating the gift card, in the smallest currency unit
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// Initiates a gift card activation flow on a Reader and optionally sets its balance.
type TerminalReaderActivateGiftCardParams struct {
	Params `form:"*"`
	// The initial balance to set on the gift card.
	Balance *TerminalReaderActivateGiftCardBalanceParams `form:"balance" json:"balance,omitempty"`
	// The brand of the gift card.
	Brand *string `form:"brand" json:"brand"`
	// Enables cancel button on gift card operation screens.
	EnableCustomerCancellation *bool `form:"enable_customer_cancellation" json:"enable_customer_cancellation,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The Stripe account ID to process the gift card operation on behalf of.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderActivateGiftCardParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Cancels the current reader action. See [Programmatic Cancellation](https://docs.stripe.com/docs/terminal/payments/collect-card-payment?terminal-sdk-platform=server-driven#programmatic-cancellation) for more details.
type TerminalReaderCancelActionParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderCancelActionParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Initiates a gift card cashout flow on a Reader. A cashout sets the gift card balance to 0.
type TerminalReaderCashoutGiftCardParams struct {
	Params `form:"*"`
	// The brand of the gift card.
	Brand *string `form:"brand" json:"brand"`
	// Enables cancel button on gift card operation screens.
	EnableCustomerCancellation *bool `form:"enable_customer_cancellation" json:"enable_customer_cancellation,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The Stripe account ID to process the gift card operation on behalf of.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderCashoutGiftCardParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Initiates a gift card balance check flow on a Reader.
type TerminalReaderCheckGiftCardBalanceParams struct {
	Params `form:"*"`
	// The brand of the gift card.
	Brand *string `form:"brand" json:"brand"`
	// Enables cancel button on gift card operation screens.
	EnableCustomerCancellation *bool `form:"enable_customer_cancellation" json:"enable_customer_cancellation,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The Stripe account ID to process the gift card operation on behalf of.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderCheckGiftCardBalanceParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Customize the text which will be displayed while collecting this input
type TerminalReaderCollectInputsInputCustomTextParams struct {
	// The description which will be displayed when collecting this input
	Description *string `form:"description" json:"description,omitempty"`
	// Custom text for the skip button. Maximum 14 characters.
	SkipButton *string `form:"skip_button" json:"skip_button,omitempty"`
	// Custom text for the submit button. Maximum 30 characters.
	SubmitButton *string `form:"submit_button" json:"submit_button,omitempty"`
	// The title which will be displayed when collecting this input
	Title *string `form:"title" json:"title"`
}

// List of choices for the `selection` input
type TerminalReaderCollectInputsInputSelectionChoiceParams struct {
	// The unique identifier for this choice
	ID *string `form:"id" json:"id"`
	// The style of the button which will be shown for this choice. Can be `primary` or `secondary`.
	Style *string `form:"style" json:"style,omitempty"`
	// The text which will be shown on the button for this choice
	Text *string `form:"text" json:"text"`
}

// Options for the `selection` input
type TerminalReaderCollectInputsInputSelectionParams struct {
	// List of choices for the `selection` input
	Choices []*TerminalReaderCollectInputsInputSelectionChoiceParams `form:"choices" json:"choices"`
}

// List of toggles to be displayed and customization for the toggles
type TerminalReaderCollectInputsInputToggleParams struct {
	// The default value of the toggle. Can be `enabled` or `disabled`.
	DefaultValue *string `form:"default_value" json:"default_value,omitempty"`
	// The description which will be displayed for the toggle. Maximum 50 characters. At least one of title or description must be provided.
	Description *string `form:"description" json:"description,omitempty"`
	// The title which will be displayed for the toggle. Maximum 50 characters. At least one of title or description must be provided.
	Title *string `form:"title" json:"title,omitempty"`
}

// List of inputs to be collected from the customer using the Reader. Maximum 5 inputs.
type TerminalReaderCollectInputsInputParams struct {
	// Customize the text which will be displayed while collecting this input
	CustomText *TerminalReaderCollectInputsInputCustomTextParams `form:"custom_text" json:"custom_text"`
	// Indicate that this input is required, disabling the skip button
	Required *bool `form:"required" json:"required,omitempty"`
	// Options for the `selection` input
	Selection *TerminalReaderCollectInputsInputSelectionParams `form:"selection" json:"selection,omitempty"`
	// List of toggles to be displayed and customization for the toggles
	Toggles []*TerminalReaderCollectInputsInputToggleParams `form:"toggles" json:"toggles,omitempty"`
	// The type of input to collect
	Type *string `form:"type" json:"type"`
}

// Initiates an [input collection flow](https://docs.stripe.com/docs/terminal/features/collect-inputs) on a Reader to display input forms and collect information from your customers.
type TerminalReaderCollectInputsParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// List of inputs to be collected from the customer using the Reader. Maximum 5 inputs.
	Inputs []*TerminalReaderCollectInputsInputParams `form:"inputs" json:"inputs"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderCollectInputsParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *TerminalReaderCollectInputsParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Tipping configuration for this transaction.
type TerminalReaderCollectPaymentMethodCollectConfigTippingParams struct {
	// Amount used to calculate tip suggestions on tipping selection screen for this transaction. Must be a non-negative integer in the smallest currency unit (e.g., 100 cents to represent $1.00 or 100 to represent ¥100, a zero-decimal currency).
	AmountEligible *int64 `form:"amount_eligible" json:"amount_eligible,omitempty"`
}

// Configuration overrides for this collection, such as tipping, surcharging, and customer cancellation settings.
type TerminalReaderCollectPaymentMethodCollectConfigParams struct {
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// Enables cancel button on transaction screens.
	EnableCustomerCancellation *bool `form:"enable_customer_cancellation" json:"enable_customer_cancellation,omitempty"`
	// The gift card brand to use in the transaction.
	GiftCardBrand *string `form:"gift_card_brand" json:"gift_card_brand,omitempty"`
	// Override showing a tipping selection screen on this transaction.
	SkipTipping *bool `form:"skip_tipping" json:"skip_tipping,omitempty"`
	// Surcharge notice that will be displayed to the customer on the reader screen
	SurchargeNotice *string `form:"surcharge_notice" json:"surcharge_notice,omitempty"`
	// Tipping configuration for this transaction.
	Tipping *TerminalReaderCollectPaymentMethodCollectConfigTippingParams `form:"tipping" json:"tipping,omitempty"`
}

// Initiates a payment flow on a Reader and updates the PaymentIntent with card details before manual confirmation. See [Collecting a Payment method](https://docs.stripe.com/docs/terminal/payments/collect-card-payment?terminal-sdk-platform=server-driven&process=inspect#collect-a-paymentmethod) for more details.
type TerminalReaderCollectPaymentMethodParams struct {
	Params `form:"*"`
	// Configuration overrides for this collection, such as tipping, surcharging, and customer cancellation settings.
	CollectConfig *TerminalReaderCollectPaymentMethodCollectConfigParams `form:"collect_config" json:"collect_config,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The ID of the PaymentIntent to collect a payment method for.
	PaymentIntent *string `form:"payment_intent" json:"payment_intent"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderCollectPaymentMethodParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The consent information for the surcharge.
type TerminalReaderConfirmPaymentIntentConfirmConfigSurchargeConsentParams struct {
	// Whether to collect consent for surcharging.
	Collection *string `form:"collection" json:"collection"`
	// The notice to display to the customer when collecting consent for surcharging.
	Notice *string `form:"notice" json:"notice,omitempty"`
	// The simulated consent result. Only available for simulated readers in a sandbox with consent collection enabled.
	SimulatedResult *string `form:"simulated_result" json:"simulated_result,omitempty"`
}

// Configure surcharge related parameters for the transaction.
type TerminalReaderConfirmPaymentIntentConfirmConfigSurchargeParams struct {
	// The surcharge amount to apply to the transaction in cents.
	Amount *int64 `form:"amount" json:"amount"`
	// The consent information for the surcharge.
	Consent *TerminalReaderConfirmPaymentIntentConfirmConfigSurchargeConsentParams `form:"consent" json:"consent,omitempty"`
}

// Configuration overrides for this confirmation, such as surcharge settings and return URL.
type TerminalReaderConfirmPaymentIntentConfirmConfigParams struct {
	// Surcharge amount to use when confirming the PaymentIntent. Use `confirm_config[surcharge][amount]` instead.
	AmountSurcharge *int64 `form:"amount_surcharge" json:"amount_surcharge,omitempty"`
	// The URL to redirect your customer back to after they authenticate or cancel their payment on the payment method's app or site. If you'd prefer to redirect to a mobile application, you can alternatively supply an application URI scheme.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// Configure surcharge related parameters for the transaction.
	Surcharge *TerminalReaderConfirmPaymentIntentConfirmConfigSurchargeParams `form:"surcharge" json:"surcharge,omitempty"`
}

// Finalizes a payment on a Reader. See [Confirming a Payment](https://docs.stripe.com/docs/terminal/payments/collect-card-payment?terminal-sdk-platform=server-driven&process=inspect#confirm-the-paymentintent) for more details.
type TerminalReaderConfirmPaymentIntentParams struct {
	Params `form:"*"`
	// Configuration overrides for this confirmation, such as surcharge settings and return URL.
	ConfirmConfig *TerminalReaderConfirmPaymentIntentConfirmConfigParams `form:"confirm_config" json:"confirm_config,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The ID of the PaymentIntent to confirm.
	PaymentIntent *string `form:"payment_intent" json:"payment_intent"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderConfirmPaymentIntentParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Tipping configuration for this transaction.
type TerminalReaderProcessPaymentIntentProcessConfigTippingParams struct {
	// Amount used to calculate tip suggestions on tipping selection screen for this transaction. Must be a non-negative integer in the smallest currency unit (e.g., 100 cents to represent $1.00 or 100 to represent ¥100, a zero-decimal currency).
	AmountEligible *int64 `form:"amount_eligible" json:"amount_eligible,omitempty"`
}

// Configuration overrides for this transaction, such as tipping and customer cancellation settings.
type TerminalReaderProcessPaymentIntentProcessConfigParams struct {
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// Enables cancel button on transaction screens.
	EnableCustomerCancellation *bool `form:"enable_customer_cancellation" json:"enable_customer_cancellation,omitempty"`
	// The gift card brand to use in the transaction.
	GiftCardBrand *string `form:"gift_card_brand" json:"gift_card_brand,omitempty"`
	// The URL to redirect your customer back to after they authenticate or cancel their payment on the payment method's app or site. If you'd prefer to redirect to a mobile application, you can alternatively supply an application URI scheme.
	ReturnURL *string `form:"return_url" json:"return_url,omitempty"`
	// Override showing a tipping selection screen on this transaction.
	SkipTipping *bool `form:"skip_tipping" json:"skip_tipping,omitempty"`
	// Tipping configuration for this transaction.
	Tipping *TerminalReaderProcessPaymentIntentProcessConfigTippingParams `form:"tipping" json:"tipping,omitempty"`
}

// Initiates a payment flow on a Reader. See [process the payment](https://docs.stripe.com/docs/terminal/payments/collect-card-payment?terminal-sdk-platform=server-driven&process=immediately#process-payment) for more details.
type TerminalReaderProcessPaymentIntentParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The ID of the PaymentIntent to process on the reader.
	PaymentIntent *string `form:"payment_intent" json:"payment_intent"`
	// Configuration overrides for this transaction, such as tipping and customer cancellation settings.
	ProcessConfig *TerminalReaderProcessPaymentIntentProcessConfigParams `form:"process_config" json:"process_config,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderProcessPaymentIntentParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Configuration overrides for this setup, such as MOTO and customer cancellation settings.
type TerminalReaderProcessSetupIntentProcessConfigParams struct {
	// Enables cancel button on transaction screens.
	EnableCustomerCancellation *bool `form:"enable_customer_cancellation" json:"enable_customer_cancellation,omitempty"`
}

// Initiates a SetupIntent flow on a Reader. See [Save directly without charging](https://docs.stripe.com/docs/terminal/features/saving-payment-details/save-directly) for more details.
type TerminalReaderProcessSetupIntentParams struct {
	Params `form:"*"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Configuration overrides for this setup, such as MOTO and customer cancellation settings.
	ProcessConfig *TerminalReaderProcessSetupIntentProcessConfigParams `form:"process_config" json:"process_config,omitempty"`
	// The ID of the SetupIntent to process on the reader.
	SetupIntent *string `form:"setup_intent" json:"setup_intent"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderProcessSetupIntentParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Collect a destination gift card on the reader to reload or activate with the refund amount. If omitted, refund the original gift card without collecting card data.
type TerminalReaderRefundPaymentRefundPaymentConfigGiftCardParams struct {
	// The brand of the destination gift card to collect on the reader.
	Brand *string `form:"brand" json:"brand"`
	// The gift card operation to perform with the refund amount.
	OperationType *string `form:"operation_type" json:"operation_type"`
}

// Configuration overrides for this refund, such as customer cancellation settings.
type TerminalReaderRefundPaymentRefundPaymentConfigParams struct {
	// Enables cancel button on transaction screens.
	EnableCustomerCancellation *bool `form:"enable_customer_cancellation" json:"enable_customer_cancellation,omitempty"`
	// Collect a destination gift card on the reader to reload or activate with the refund amount. If omitted, refund the original gift card without collecting card data.
	GiftCard *TerminalReaderRefundPaymentRefundPaymentConfigGiftCardParams `form:"gift_card" json:"gift_card,omitempty"`
}

// Initiates an in-person refund on a Reader. See [Refund an Interac Payment](https://docs.stripe.com/docs/terminal/payments/regional?integration-country=CA#refund-an-interac-payment) for more details.
type TerminalReaderRefundPaymentParams struct {
	Params `form:"*"`
	// A positive integer in __cents__ representing how much of this charge to refund.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// ID of the Charge to refund.
	Charge *string `form:"charge" json:"charge,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// ID of the PaymentIntent to refund.
	PaymentIntent *string `form:"payment_intent" json:"payment_intent,omitempty"`
	// Boolean indicating whether the application fee should be refunded when refunding this charge. If a full charge refund is given, the full application fee will be refunded. Otherwise, the application fee will be refunded in an amount proportional to the amount of the charge refunded. An application fee can be refunded only by the application that created the charge.
	RefundApplicationFee *bool `form:"refund_application_fee" json:"refund_application_fee,omitempty"`
	// Configuration overrides for this refund, such as customer cancellation settings.
	RefundPaymentConfig *TerminalReaderRefundPaymentRefundPaymentConfigParams `form:"refund_payment_config" json:"refund_payment_config,omitempty"`
	// Boolean indicating whether the transfer should be reversed when refunding this charge. The transfer will be reversed proportionally to the amount being refunded (either the entire or partial amount). A transfer can be reversed only by the application that created the charge.
	ReverseTransfer *bool `form:"reverse_transfer" json:"reverse_transfer,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderRefundPaymentParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *TerminalReaderRefundPaymentParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Initiates a gift card reload flow on a Reader by adding the specified amount to its balance.
type TerminalReaderReloadGiftCardParams struct {
	Params `form:"*"`
	// The amount to add to the gift card balance, in the smallest currency unit.
	Amount *int64 `form:"amount" json:"amount"`
	// The brand of the gift card.
	Brand *string `form:"brand" json:"brand"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Enables cancel button on gift card operation screens.
	EnableCustomerCancellation *bool `form:"enable_customer_cancellation" json:"enable_customer_cancellation,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The Stripe account ID to process the gift card operation on behalf of.
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderReloadGiftCardParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Array of line items to display.
type TerminalReaderSetReaderDisplayCartLineItemParams struct {
	// The price of the item in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount *int64 `form:"amount" json:"amount"`
	// The description or name of the item.
	Description *string `form:"description" json:"description"`
	// The quantity of the line item being purchased.
	Quantity *int64 `form:"quantity" json:"quantity"`
}

// Cart details to display on the reader screen, including line items, amounts, and currency.
type TerminalReaderSetReaderDisplayCartParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Array of line items to display.
	LineItems []*TerminalReaderSetReaderDisplayCartLineItemParams `form:"line_items" json:"line_items"`
	// The amount of tax in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Tax *int64 `form:"tax" json:"tax,omitempty"`
	// Total balance of cart due in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Total *int64 `form:"total" json:"total"`
}

// Sets the reader display to show [cart details](https://docs.stripe.com/docs/terminal/features/display).
type TerminalReaderSetReaderDisplayParams struct {
	Params `form:"*"`
	// Cart details to display on the reader screen, including line items, amounts, and currency.
	Cart *TerminalReaderSetReaderDisplayCartParams `form:"cart" json:"cart,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Type of information to display. Only `cart` is currently supported.
	Type *string `form:"type" json:"type"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderSetReaderDisplayParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Deletes a Reader object.
type TerminalReaderDeleteParams struct {
	Params `form:"*"`
}

// Retrieves a Reader object.
type TerminalReaderRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Updates a Reader object by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
type TerminalReaderUpdateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The new label of the reader.
	Label *string `form:"label" json:"label,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata    map[string]string                      `form:"metadata" json:"metadata,omitempty"`
	UnsetFields []TerminalReaderUpdateParamsUnsetField `form:"-" json:"-"`
}

// TerminalReaderUpdateParamsUnsetField is the list of fields that can be cleared/unset on TerminalReaderUpdateParams.
type TerminalReaderUpdateParamsUnsetField string

const (
	TerminalReaderUpdateParamsUnsetFieldLabel    TerminalReaderUpdateParamsUnsetField = "label"
	TerminalReaderUpdateParamsUnsetFieldMetadata TerminalReaderUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *TerminalReaderUpdateParams) AddUnsetField(field TerminalReaderUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *TerminalReaderUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Creates a new Reader object.
type TerminalReaderCreateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Custom label given to the reader for easier identification. If no label is specified, the registration code will be used.
	Label *string `form:"label" json:"label,omitempty"`
	// The location to assign the reader to.
	Location *string `form:"location" json:"location,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// A code generated by the reader used for registering to an account.
	RegistrationCode *string                                `form:"registration_code" json:"registration_code"`
	UnsetFields      []TerminalReaderCreateParamsUnsetField `form:"-" json:"-"`
}

// TerminalReaderCreateParamsUnsetField is the list of fields that can be cleared/unset on TerminalReaderCreateParams.
type TerminalReaderCreateParamsUnsetField string

const (
	TerminalReaderCreateParamsUnsetFieldMetadata TerminalReaderCreateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *TerminalReaderCreateParams) AddUnsetField(field TerminalReaderCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *TerminalReaderCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *TerminalReaderCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Represents a reader action to activate a gift card
type TerminalReaderActionActivateGiftCard struct {
	// The gift card used in this reader action.
	GiftCard *GiftCard `json:"gift_card,omitempty"`
	// The GiftCardOperation created for this reader action.
	GiftCardOperation *GiftCardOperation `json:"gift_card_operation,omitempty"`
}

// Represents a reader action to cash out a gift card
type TerminalReaderActionCashoutGiftCard struct {
	// The gift card used in this reader action.
	GiftCard *GiftCard `json:"gift_card,omitempty"`
	// The GiftCardOperation created for this reader action.
	GiftCardOperation *GiftCardOperation `json:"gift_card_operation,omitempty"`
}

// Represents a reader action to check a gift card balance
type TerminalReaderActionCheckGiftCardBalance struct {
	// The gift card used in this reader action.
	GiftCard *GiftCard `json:"gift_card,omitempty"`
	// The GiftCardOperation created for this reader action.
	GiftCardOperation *GiftCardOperation `json:"gift_card_operation,omitempty"`
}

// Default text of input being collected.
type TerminalReaderActionCollectInputsInputCustomText struct {
	// Customize the default description for this input
	Description string `json:"description"`
	// Customize the default label for this input's skip button
	SkipButton string `json:"skip_button"`
	// Customize the default label for this input's submit button
	SubmitButton string `json:"submit_button"`
	// Customize the default title for this input
	Title string `json:"title"`
}

// Information about a email being collected using a reader
type TerminalReaderActionCollectInputsInputEmail struct {
	// The collected email address
	Value string `json:"value"`
}

// Information about a number being collected using a reader
type TerminalReaderActionCollectInputsInputNumeric struct {
	// The collected number
	Value string `json:"value"`
}

// Information about a phone number being collected using a reader
type TerminalReaderActionCollectInputsInputPhone struct {
	// The collected phone number
	Value string `json:"value"`
}

// List of possible choices to be selected
type TerminalReaderActionCollectInputsInputSelectionChoice struct {
	// The identifier for the selected choice. Maximum 50 characters.
	ID string `json:"id"`
	// The button style for the choice. Can be `primary` or `secondary`.
	Style TerminalReaderActionCollectInputsInputSelectionChoiceStyle `json:"style"`
	// The text to be selected. Maximum 30 characters.
	Text string `json:"text"`
}

// Information about a selection being collected using a reader
type TerminalReaderActionCollectInputsInputSelection struct {
	// List of possible choices to be selected
	Choices []*TerminalReaderActionCollectInputsInputSelectionChoice `json:"choices"`
	// The id of the selected choice
	ID string `json:"id"`
	// The text of the selected choice
	Text string `json:"text"`
}

// Information about a signature being collected using a reader
type TerminalReaderActionCollectInputsInputSignature struct {
	// The File ID of a collected signature image
	Value string `json:"value"`
}

// Information about text being collected using a reader
type TerminalReaderActionCollectInputsInputText struct {
	// The collected text value
	Value string `json:"value"`
}

// List of toggles being collected. Values are present if collection is complete.
type TerminalReaderActionCollectInputsInputToggle struct {
	// The toggle's default value. Can be `enabled` or `disabled`.
	DefaultValue TerminalReaderActionCollectInputsInputToggleDefaultValue `json:"default_value"`
	// The toggle's description text. Maximum 50 characters.
	Description string `json:"description"`
	// The toggle's title text. Maximum 50 characters.
	Title string `json:"title"`
	// The toggle's collected value. Can be `enabled` or `disabled`.
	Value TerminalReaderActionCollectInputsInputToggleValue `json:"value"`
}

// List of inputs to be collected.
type TerminalReaderActionCollectInputsInput struct {
	// Default text of input being collected.
	CustomText *TerminalReaderActionCollectInputsInputCustomText `json:"custom_text"`
	// Information about a email being collected using a reader
	Email *TerminalReaderActionCollectInputsInputEmail `json:"email,omitempty"`
	// Information about a number being collected using a reader
	Numeric *TerminalReaderActionCollectInputsInputNumeric `json:"numeric,omitempty"`
	// Information about a phone number being collected using a reader
	Phone *TerminalReaderActionCollectInputsInputPhone `json:"phone,omitempty"`
	// Indicate that this input is required, disabling the skip button.
	Required bool `json:"required"`
	// Information about a selection being collected using a reader
	Selection *TerminalReaderActionCollectInputsInputSelection `json:"selection,omitempty"`
	// Information about a signature being collected using a reader
	Signature *TerminalReaderActionCollectInputsInputSignature `json:"signature,omitempty"`
	// Indicate that this input was skipped by the user.
	Skipped bool `json:"skipped,omitempty"`
	// Information about text being collected using a reader
	Text *TerminalReaderActionCollectInputsInputText `json:"text,omitempty"`
	// List of toggles being collected. Values are present if collection is complete.
	Toggles []*TerminalReaderActionCollectInputsInputToggle `json:"toggles"`
	// Type of input being collected.
	Type TerminalReaderActionCollectInputsInputType `json:"type"`
}

// Represents a reader action to collect customer inputs
type TerminalReaderActionCollectInputs struct {
	// List of inputs to be collected.
	Inputs []*TerminalReaderActionCollectInputsInput `json:"inputs"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
}

// Represents a per-transaction tipping configuration
type TerminalReaderActionCollectPaymentMethodCollectConfigTipping struct {
	// Amount used to calculate tip suggestions on tipping selection screen for this transaction. Must be a non-negative integer in the smallest currency unit (e.g., 100 cents to represent $1.00 or 100 to represent ¥100, a zero-decimal currency).
	AmountEligible int64 `json:"amount_eligible,omitempty"`
}

// Represents a per-transaction override of a reader configuration
type TerminalReaderActionCollectPaymentMethodCollectConfig struct {
	// Enable customer-initiated cancellation when processing this payment.
	EnableCustomerCancellation bool `json:"enable_customer_cancellation,omitempty"`
	// Override showing a tipping selection screen on this transaction.
	SkipTipping bool `json:"skip_tipping,omitempty"`
	// Surcharge notice to be displayed to the cardholder on the reader screen.
	SurchargeNotice string `json:"surcharge_notice,omitempty"`
	// Represents a per-transaction tipping configuration
	Tipping *TerminalReaderActionCollectPaymentMethodCollectConfigTipping `json:"tipping,omitempty"`
}

// Represents a surcharge to be displayed on the reader
type TerminalReaderActionCollectPaymentMethodSurcharge struct {
	// The maximum surcharge amount allowed for this PaymentIntent. Not returned when surcharge validation is disabled.
	MaximumAmount int64 `json:"maximum_amount,omitempty"`
	// Whether a surcharge can be applied to this PaymentIntent.
	Status TerminalReaderActionCollectPaymentMethodSurchargeStatus `json:"status"`
}

// Represents a reader action to collect a payment method
type TerminalReaderActionCollectPaymentMethod struct {
	// Account the payment intent belongs to.
	Account string `json:"account,omitempty"`
	// Represents a per-transaction override of a reader configuration
	CollectConfig *TerminalReaderActionCollectPaymentMethodCollectConfig `json:"collect_config,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency,omitempty"`
	// Most recent PaymentIntent processed by the reader.
	PaymentIntent *PaymentIntent `json:"payment_intent"`
	// PaymentMethod objects represent your customer's payment instruments.
	// You can use them with [PaymentIntents](https://docs.stripe.com/payments/payment-intents) to collect payments or save them to
	// Customer objects to store instrument details for future payments.
	//
	// Related guides: [Payment Methods](https://docs.stripe.com/payments/payment-methods) and [More Payment Scenarios](https://docs.stripe.com/payments/more-payment-scenarios).
	PaymentMethod *PaymentMethod `json:"payment_method,omitempty"`
	// Represents a surcharge to be displayed on the reader
	Surcharge *TerminalReaderActionCollectPaymentMethodSurcharge `json:"surcharge,omitempty"`
}

// The consent information for the surcharge.
type TerminalReaderActionConfirmPaymentIntentConfirmConfigSurchargeConsent struct {
	// Surcharge amount to be used when confirming the PaymentIntent
	Collection TerminalReaderActionConfirmPaymentIntentConfirmConfigSurchargeConsentCollection `json:"collection"`
	// The notice to display to the customer when collecting consent for surcharging.
	Notice string `json:"notice"`
}

// Configure surcharge related parameters for the transaction.
type TerminalReaderActionConfirmPaymentIntentConfirmConfigSurcharge struct {
	// Surcharge amount to be used when confirming the PaymentIntent
	Amount int64 `json:"amount"`
	// The consent information for the surcharge.
	Consent *TerminalReaderActionConfirmPaymentIntentConfirmConfigSurchargeConsent `json:"consent,omitempty"`
}

// Represents a per-transaction override of a reader configuration
type TerminalReaderActionConfirmPaymentIntentConfirmConfig struct {
	// Surcharge amount to be used when confirming the PaymentIntent
	AmountSurcharge int64 `json:"amount_surcharge,omitempty"`
	// If the customer doesn't abandon authenticating the payment, they're redirected to this URL after completion.
	ReturnURL string `json:"return_url,omitempty"`
	// Configure surcharge related parameters for the transaction.
	Surcharge *TerminalReaderActionConfirmPaymentIntentConfirmConfigSurcharge `json:"surcharge,omitempty"`
}

// Represents a reader action to confirm a payment
type TerminalReaderActionConfirmPaymentIntent struct {
	// Account the payment intent belongs to.
	Account string `json:"account,omitempty"`
	// Represents a per-transaction override of a reader configuration
	ConfirmConfig *TerminalReaderActionConfirmPaymentIntentConfirmConfig `json:"confirm_config,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency,omitempty"`
	// Most recent PaymentIntent processed by the reader.
	PaymentIntent *PaymentIntent `json:"payment_intent"`
}

// Represents a reader action to deactivate a gift card
type TerminalReaderActionDeactivateGiftCard struct {
	// The gift card used in this reader action.
	GiftCard *GiftCard `json:"gift_card,omitempty"`
	// The GiftCardOperation created for this reader action.
	GiftCardOperation *GiftCardOperation `json:"gift_card_operation,omitempty"`
}

// Metadata of an uploaded file
type TerminalReaderActionPrintContentImage struct {
	// Creation time of the object (in seconds since the Unix epoch).
	CreatedAt int64 `json:"created_at"`
	// The original name of the uploaded file (e.g. `receipt.png`).
	Filename string `json:"filename"`
	// The size (in bytes) of the uploaded file.
	Size int64 `json:"size"`
	// The format of the uploaded file.
	Type string `json:"type"`
}

// Represents a reader action to print content
type TerminalReaderActionPrintContent struct {
	// Metadata of an uploaded file
	Image *TerminalReaderActionPrintContentImage `json:"image,omitempty"`
	// The type of content to print. Currently supports `image`.
	Type TerminalReaderActionPrintContentType `json:"type"`
}

// Represents a per-transaction tipping configuration
type TerminalReaderActionProcessPaymentIntentProcessConfigTipping struct {
	// Amount used to calculate tip suggestions on tipping selection screen for this transaction. Must be a non-negative integer in the smallest currency unit (e.g., 100 cents to represent $1.00 or 100 to represent ¥100, a zero-decimal currency).
	AmountEligible int64 `json:"amount_eligible,omitempty"`
}

// Represents a per-transaction override of a reader configuration
type TerminalReaderActionProcessPaymentIntentProcessConfig struct {
	// Enable customer-initiated cancellation when processing this payment.
	EnableCustomerCancellation bool `json:"enable_customer_cancellation,omitempty"`
	// If the customer doesn't abandon authenticating the payment, they're redirected to this URL after completion.
	ReturnURL string `json:"return_url,omitempty"`
	// Override showing a tipping selection screen on this transaction.
	SkipTipping bool `json:"skip_tipping,omitempty"`
	// Represents a per-transaction tipping configuration
	Tipping *TerminalReaderActionProcessPaymentIntentProcessConfigTipping `json:"tipping,omitempty"`
}

// Represents a reader action to process a payment intent
type TerminalReaderActionProcessPaymentIntent struct {
	// Account the payment intent belongs to.
	Account string `json:"account,omitempty"`
	// Most recent PaymentIntent processed by the reader.
	PaymentIntent *PaymentIntent `json:"payment_intent"`
	// Represents a per-transaction override of a reader configuration
	ProcessConfig *TerminalReaderActionProcessPaymentIntentProcessConfig `json:"process_config,omitempty"`
}

// Represents a per-setup override of a reader configuration
type TerminalReaderActionProcessSetupIntentProcessConfig struct {
	// Enable customer-initiated cancellation when processing this SetupIntent.
	EnableCustomerCancellation bool `json:"enable_customer_cancellation,omitempty"`
}

// Represents a reader action to process a setup intent
type TerminalReaderActionProcessSetupIntent struct {
	// ID of a card PaymentMethod generated from the card_present PaymentMethod that may be attached to a Customer for future transactions. Only present if it was possible to generate a card PaymentMethod.
	GeneratedCard string `json:"generated_card,omitempty"`
	// Represents a per-setup override of a reader configuration
	ProcessConfig *TerminalReaderActionProcessSetupIntentProcessConfig `json:"process_config,omitempty"`
	// Most recent SetupIntent processed by the reader.
	SetupIntent *SetupIntent `json:"setup_intent"`
}

// Represents the destination gift card configuration for a refund
type TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCard struct {
	// The brand of the destination gift card collected on the reader.
	Brand TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardBrand `json:"brand"`
	// The gift card operation to perform with the refund amount.
	OperationType TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCardOperationType `json:"operation_type"`
}

// Represents a per-transaction override of a reader configuration
type TerminalReaderActionRefundPaymentRefundPaymentConfig struct {
	// Enable customer-initiated cancellation when refunding this payment.
	EnableCustomerCancellation bool `json:"enable_customer_cancellation,omitempty"`
	// Represents the destination gift card configuration for a refund
	GiftCard *TerminalReaderActionRefundPaymentRefundPaymentConfigGiftCard `json:"gift_card,omitempty"`
}

// Represents a reader action to refund a payment
type TerminalReaderActionRefundPayment struct {
	// Account the payment intent belongs to.
	Account string `json:"account,omitempty"`
	// The amount being refunded.
	Amount int64 `json:"amount,omitempty"`
	// Charge that is being refunded.
	Charge *Charge `json:"charge,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// Payment intent that is being refunded.
	PaymentIntent *PaymentIntent `json:"payment_intent,omitempty"`
	// The reason for the refund.
	Reason TerminalReaderActionRefundPaymentReason `json:"reason,omitempty"`
	// Unique identifier for the refund object.
	Refund *Refund `json:"refund,omitempty"`
	// Boolean indicating whether the application fee should be refunded when refunding this charge. If a full charge refund is given, the full application fee will be refunded. Otherwise, the application fee will be refunded in an amount proportional to the amount of the charge refunded. An application fee can be refunded only by the application that created the charge.
	RefundApplicationFee bool `json:"refund_application_fee,omitempty"`
	// Represents a per-transaction override of a reader configuration
	RefundPaymentConfig *TerminalReaderActionRefundPaymentRefundPaymentConfig `json:"refund_payment_config,omitempty"`
	// Boolean indicating whether the transfer should be reversed when refunding this charge. The transfer will be reversed proportionally to the amount being refunded (either the entire or partial amount). A transfer can be reversed only by the application that created the charge.
	ReverseTransfer bool `json:"reverse_transfer,omitempty"`
}

// Represents a reader action to reload a gift card
type TerminalReaderActionReloadGiftCard struct {
	// The gift card used in this reader action.
	GiftCard *GiftCard `json:"gift_card,omitempty"`
	// The GiftCardOperation created for this reader action.
	GiftCardOperation *GiftCardOperation `json:"gift_card_operation,omitempty"`
}

// List of line items in the cart.
type TerminalReaderActionSetReaderDisplayCartLineItem struct {
	// The amount of the line item. A positive integer in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount int64 `json:"amount"`
	// Description of the line item.
	Description string `json:"description"`
	// The quantity of the line item.
	Quantity int64 `json:"quantity"`
}

// Cart object to be displayed by the reader, including line items, amounts, and currency.
type TerminalReaderActionSetReaderDisplayCart struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// List of line items in the cart.
	LineItems []*TerminalReaderActionSetReaderDisplayCartLineItem `json:"line_items"`
	// Tax amount for the entire cart. A positive integer in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Tax int64 `json:"tax"`
	// Total amount for the entire cart, including tax. A positive integer in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Total int64 `json:"total"`
}

// Represents a reader action to set the reader display
type TerminalReaderActionSetReaderDisplay struct {
	// Cart object to be displayed by the reader, including line items, amounts, and currency.
	Cart *TerminalReaderActionSetReaderDisplayCart `json:"cart"`
	// Type of information to be displayed by the reader. Only `cart` is currently supported.
	Type TerminalReaderActionSetReaderDisplayType `json:"type"`
}

// The most recent action performed by the reader.
type TerminalReaderAction struct {
	// Represents a reader action to activate a gift card
	ActivateGiftCard *TerminalReaderActionActivateGiftCard `json:"activate_gift_card,omitempty"`
	// The reader action failed due to an [API error](https://docs.stripe.com/api/errors). Only present when `status` is `failed` and the underlying failure was an API error. Avoid parsing the `message` field for programmatic logic; use `type` or `code` instead. The `message` field is for display to humans only and may be updated at anytime. Requires [reader version](https://docs.stripe.com/terminal/readers/stripe-reader-s700-s710#reader-software-version) 2.42 or later. Readers on older versions always return null.
	APIError *Error `json:"api_error"`
	// Represents a reader action to cash out a gift card
	CashoutGiftCard *TerminalReaderActionCashoutGiftCard `json:"cashout_gift_card,omitempty"`
	// Represents a reader action to check a gift card balance
	CheckGiftCardBalance *TerminalReaderActionCheckGiftCardBalance `json:"check_gift_card_balance,omitempty"`
	// Represents a reader action to collect customer inputs
	CollectInputs *TerminalReaderActionCollectInputs `json:"collect_inputs,omitempty"`
	// Represents a reader action to collect a payment method
	CollectPaymentMethod *TerminalReaderActionCollectPaymentMethod `json:"collect_payment_method,omitempty"`
	// Represents a reader action to confirm a payment
	ConfirmPaymentIntent *TerminalReaderActionConfirmPaymentIntent `json:"confirm_payment_intent,omitempty"`
	// Represents a reader action to deactivate a gift card
	DeactivateGiftCard *TerminalReaderActionDeactivateGiftCard `json:"deactivate_gift_card,omitempty"`
	// Failure code, only set if status is `failed`.
	FailureCode string `json:"failure_code"`
	// Detailed failure message, only set if status is `failed`.
	FailureMessage string `json:"failure_message"`
	// Represents a reader action to print content
	PrintContent *TerminalReaderActionPrintContent `json:"print_content,omitempty"`
	// Represents a reader action to process a payment intent
	ProcessPaymentIntent *TerminalReaderActionProcessPaymentIntent `json:"process_payment_intent,omitempty"`
	// Represents a reader action to process a setup intent
	ProcessSetupIntent *TerminalReaderActionProcessSetupIntent `json:"process_setup_intent,omitempty"`
	// Represents a reader action to refund a payment
	RefundPayment *TerminalReaderActionRefundPayment `json:"refund_payment,omitempty"`
	// Represents a reader action to reload a gift card
	ReloadGiftCard *TerminalReaderActionReloadGiftCard `json:"reload_gift_card,omitempty"`
	// Represents a reader action to set the reader display
	SetReaderDisplay *TerminalReaderActionSetReaderDisplay `json:"set_reader_display,omitempty"`
	// Status of the action performed by the reader.
	Status TerminalReaderActionStatus `json:"status"`
	// Type of action performed by the reader.
	Type TerminalReaderActionType `json:"type"`
}

// Details about the last deployment for this Reader.
type TerminalReaderDeploymentDetails struct {
	// The result of the update
	CompletionStatus TerminalReaderDeploymentDetailsCompletionStatus `json:"completion_status"`
	// The DeployPlan this reader most recently checked for updates against
	LatestDeployPlan string `json:"latest_deploy_plan"`
}

// The reported conditions affecting the reader's device health. Empty when device health is unavailable or no conditions are reported. Informational only, reports can originate from unauthenticated devices, so this field should not be used to block payments or money movement.
type TerminalReaderDeviceHealthDetail struct {
	// The type of condition affecting the reader's device health.
	Type TerminalReaderDeviceHealthDetailType `json:"type"`
}

// A description of software versions on this reader.
type TerminalReaderSoftware struct {
	// list of installed android apks on this reader
	DeviceAssetVersions []*TerminalDeviceAssetVersion `json:"device_asset_versions,omitempty"`
	// A description of software versions on this reader
	Version string `json:"version"`
}

// A Reader represents a physical device for accepting payment details.
//
// Related guide: [Connecting to a reader](https://docs.stripe.com/terminal/payments/connect-reader)
type TerminalReader struct {
	APIResource
	// The most recent action performed by the reader.
	Action  *TerminalReaderAction `json:"action"`
	Deleted bool                  `json:"deleted,omitempty"`
	// Details about the last deployment for this Reader.
	DeploymentDetails *TerminalReaderDeploymentDetails `json:"deployment_details"`
	// The DeviceDeployGroup which this reader belongs to.
	DeviceDeployGroup *TerminalDeviceDeployGroup `json:"device_deploy_group"`
	// The reported device health of the reader. Device health is currently available only for smart readers. `needs_attention` indicates a reported security issue. Informational only, reports can originate from unauthenticated devices, so this field should not be used to block payments or money movement.
	DeviceHealth TerminalReaderDeviceHealth `json:"device_health"`
	// The reported conditions affecting the reader's device health. Empty when device health is unavailable or no conditions are reported. Informational only, reports can originate from unauthenticated devices, so this field should not be used to block payments or money movement.
	DeviceHealthDetails []*TerminalReaderDeviceHealthDetail `json:"device_health_details"`
	// The current software version of the reader.
	DeviceSwVersion string `json:"device_sw_version"`
	// Device type of the reader.
	DeviceType TerminalReaderDeviceType `json:"device_type"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// The local IP address of the reader.
	IPAddress string `json:"ip_address"`
	// Custom label given to the reader for easier identification.
	Label string `json:"label"`
	// The last time this reader reported to Stripe backend. Measured in seconds since the Unix epoch.
	LastReportedAt int64 `json:"last_reported_at"`
	// The last time this reader reported to Stripe backend. Timestamp is measured in milliseconds since the Unix epoch. Unlike most other Stripe timestamp fields which use seconds, this field uses milliseconds.
	LastSeenAt int64 `json:"last_seen_at"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// The location identifier of the reader.
	Location *TerminalLocation `json:"location"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Serial number of the reader.
	SerialNumber string `json:"serial_number"`
	// A description of software versions on this reader.
	Software *TerminalReaderSoftware `json:"software"`
	// The networking status of the reader. This value is `null` for mobile readers. We do not recommend using this field in flows that may block taking payments.
	Status TerminalReaderStatus `json:"status"`
}

// TerminalReaderList is a list of Readers as retrieved from a list endpoint.
type TerminalReaderList struct {
	APIResource
	ListMeta
	Data []*TerminalReader `json:"data"`
}
