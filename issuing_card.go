//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// The reason why the card was canceled.
type IssuingCardCancellationReason string

// List of values that IssuingCardCancellationReason can take
const (
	IssuingCardCancellationReasonDesignRejected   IssuingCardCancellationReason = "design_rejected"
	IssuingCardCancellationReasonFulfillmentError IssuingCardCancellationReason = "fulfillment_error"
	IssuingCardCancellationReasonLost             IssuingCardCancellationReason = "lost"
	IssuingCardCancellationReasonStolen           IssuingCardCancellationReason = "stolen"
)

// The type of crypto wallet.
type IssuingCardCryptoWalletType string

// List of values that IssuingCardCryptoWalletType can take
const (
	IssuingCardCryptoWalletTypeBridgeWallet IssuingCardCryptoWalletType = "bridge_wallet"
	IssuingCardCryptoWalletTypeSquads       IssuingCardCryptoWalletType = "squads"
	IssuingCardCryptoWalletTypeStandard     IssuingCardCryptoWalletType = "standard"
)

// The funding source that this credential can support.
type IssuingCardFlexibleCredentialSecondaryCredentialFunding string

// List of values that IssuingCardFlexibleCredentialSecondaryCredentialFunding can take
const (
	IssuingCardFlexibleCredentialSecondaryCredentialFundingCredit  IssuingCardFlexibleCredentialSecondaryCredentialFunding = "credit"
	IssuingCardFlexibleCredentialSecondaryCredentialFundingDebit   IssuingCardFlexibleCredentialSecondaryCredentialFunding = "debit"
	IssuingCardFlexibleCredentialSecondaryCredentialFundingPrepaid IssuingCardFlexibleCredentialSecondaryCredentialFunding = "prepaid"
)

// The type of fraud warning that most recently took place on this card. This field updates with every new fraud warning, so the value changes over time. If populated, cancel and reissue the card.
type IssuingCardLatestFraudWarningType string

// List of values that IssuingCardLatestFraudWarningType can take
const (
	IssuingCardLatestFraudWarningTypeCardTestingExposure IssuingCardLatestFraudWarningType = "card_testing_exposure"
	IssuingCardLatestFraudWarningTypeFraudDisputeFiled   IssuingCardLatestFraudWarningType = "fraud_dispute_filed"
	IssuingCardLatestFraudWarningTypeThirdPartyReported  IssuingCardLatestFraudWarningType = "third_party_reported"
	IssuingCardLatestFraudWarningTypeUserIndicatedFraud  IssuingCardLatestFraudWarningType = "user_indicated_fraud"
)

// Status of the product graduation request. `pending` while awaiting card network confirmation, `succeeded` once confirmed, `failed` if rejected.
type IssuingCardProductGraduationStateState string

// List of values that IssuingCardProductGraduationStateState can take
const (
	IssuingCardProductGraduationStateStateFailed    IssuingCardProductGraduationStateState = "failed"
	IssuingCardProductGraduationStateStatePending   IssuingCardProductGraduationStateState = "pending"
	IssuingCardProductGraduationStateStateSucceeded IssuingCardProductGraduationStateState = "succeeded"
)

// Indicates whether this object and its related objects have been redacted or not.
type IssuingCardRedactionStatus string

// List of values that IssuingCardRedactionStatus can take
const (
	IssuingCardRedactionStatusProcessing IssuingCardRedactionStatus = "processing"
	IssuingCardRedactionStatusRedacted   IssuingCardRedactionStatus = "redacted"
	IssuingCardRedactionStatusValidated  IssuingCardRedactionStatus = "validated"
)

// The reason why the previous card needed to be replaced.
type IssuingCardReplacementReason string

// List of values that IssuingCardReplacementReason can take
const (
	IssuingCardReplacementReasonDamaged          IssuingCardReplacementReason = "damaged"
	IssuingCardReplacementReasonExpired          IssuingCardReplacementReason = "expired"
	IssuingCardReplacementReasonFulfillmentError IssuingCardReplacementReason = "fulfillment_error"
	IssuingCardReplacementReasonLost             IssuingCardReplacementReason = "lost"
	IssuingCardReplacementReasonStolen           IssuingCardReplacementReason = "stolen"
)

// The address validation capabilities to use.
type IssuingCardShippingAddressValidationMode string

// List of values that IssuingCardShippingAddressValidationMode can take
const (
	IssuingCardShippingAddressValidationModeDisabled                   IssuingCardShippingAddressValidationMode = "disabled"
	IssuingCardShippingAddressValidationModeNormalizationOnly          IssuingCardShippingAddressValidationMode = "normalization_only"
	IssuingCardShippingAddressValidationModeValidationAndNormalization IssuingCardShippingAddressValidationMode = "validation_and_normalization"
)

// The validation result for the shipping address.
type IssuingCardShippingAddressValidationResult string

// List of values that IssuingCardShippingAddressValidationResult can take
const (
	IssuingCardShippingAddressValidationResultIndeterminate       IssuingCardShippingAddressValidationResult = "indeterminate"
	IssuingCardShippingAddressValidationResultLikelyDeliverable   IssuingCardShippingAddressValidationResult = "likely_deliverable"
	IssuingCardShippingAddressValidationResultLikelyUndeliverable IssuingCardShippingAddressValidationResult = "likely_undeliverable"
)

// The delivery company that shipped a card.
type IssuingCardShippingCarrier string

// List of values that IssuingCardShippingCarrier can take
const (
	IssuingCardShippingCarrierAustraliaPost IssuingCardShippingCarrier = "australia_post"
	IssuingCardShippingCarrierCorreos       IssuingCardShippingCarrier = "correos"
	IssuingCardShippingCarrierDHL           IssuingCardShippingCarrier = "dhl"
	IssuingCardShippingCarrierFedEx         IssuingCardShippingCarrier = "fedex"
	IssuingCardShippingCarrierRoyalMail     IssuingCardShippingCarrier = "royal_mail"
	IssuingCardShippingCarrierUSPS          IssuingCardShippingCarrier = "usps"
)

// What the carrier reported.
type IssuingCardShippingLatestTrackingEventEventType string

// List of values that IssuingCardShippingLatestTrackingEventEventType can take
const (
	IssuingCardShippingLatestTrackingEventEventTypeArrivedAtFacility IssuingCardShippingLatestTrackingEventEventType = "arrived_at_facility"
	IssuingCardShippingLatestTrackingEventEventTypeDeliveryInferred  IssuingCardShippingLatestTrackingEventEventType = "delivery_inferred"
	IssuingCardShippingLatestTrackingEventEventTypeDepartedFacility  IssuingCardShippingLatestTrackingEventEventType = "departed_facility"
	IssuingCardShippingLatestTrackingEventEventTypeOutForDelivery    IssuingCardShippingLatestTrackingEventEventType = "out_for_delivery"
	IssuingCardShippingLatestTrackingEventEventTypeProcessing        IssuingCardShippingLatestTrackingEventEventType = "processing"
	IssuingCardShippingLatestTrackingEventEventTypeReceived          IssuingCardShippingLatestTrackingEventEventType = "received"
	IssuingCardShippingLatestTrackingEventEventTypeRerouted          IssuingCardShippingLatestTrackingEventEventType = "rerouted"
	IssuingCardShippingLatestTrackingEventEventTypeReturningToSender IssuingCardShippingLatestTrackingEventEventType = "returning_to_sender"
)

// Shipment service, such as `standard` or `express`.
type IssuingCardShippingService string

// List of values that IssuingCardShippingService can take
const (
	IssuingCardShippingServiceExpress  IssuingCardShippingService = "express"
	IssuingCardShippingServicePriority IssuingCardShippingService = "priority"
	IssuingCardShippingServiceStandard IssuingCardShippingService = "standard"
)

// The delivery status of the card.
type IssuingCardShippingStatus string

// List of values that IssuingCardShippingStatus can take
const (
	IssuingCardShippingStatusCanceled  IssuingCardShippingStatus = "canceled"
	IssuingCardShippingStatusDelivered IssuingCardShippingStatus = "delivered"
	IssuingCardShippingStatusFailure   IssuingCardShippingStatus = "failure"
	IssuingCardShippingStatusPending   IssuingCardShippingStatus = "pending"
	IssuingCardShippingStatusReturned  IssuingCardShippingStatus = "returned"
	IssuingCardShippingStatusShipped   IssuingCardShippingStatus = "shipped"
	IssuingCardShippingStatusSubmitted IssuingCardShippingStatus = "submitted"
)

// What the carrier reported.
type IssuingCardShippingTrackingEventEventType string

// List of values that IssuingCardShippingTrackingEventEventType can take
const (
	IssuingCardShippingTrackingEventEventTypeArrivedAtFacility IssuingCardShippingTrackingEventEventType = "arrived_at_facility"
	IssuingCardShippingTrackingEventEventTypeDeliveryInferred  IssuingCardShippingTrackingEventEventType = "delivery_inferred"
	IssuingCardShippingTrackingEventEventTypeDepartedFacility  IssuingCardShippingTrackingEventEventType = "departed_facility"
	IssuingCardShippingTrackingEventEventTypeOutForDelivery    IssuingCardShippingTrackingEventEventType = "out_for_delivery"
	IssuingCardShippingTrackingEventEventTypeProcessing        IssuingCardShippingTrackingEventEventType = "processing"
	IssuingCardShippingTrackingEventEventTypeReceived          IssuingCardShippingTrackingEventEventType = "received"
	IssuingCardShippingTrackingEventEventTypeRerouted          IssuingCardShippingTrackingEventEventType = "rerouted"
	IssuingCardShippingTrackingEventEventTypeReturningToSender IssuingCardShippingTrackingEventEventType = "returning_to_sender"
)

// Packaging options.
type IssuingCardShippingType string

// List of values that IssuingCardShippingType can take
const (
	IssuingCardShippingTypeBulk       IssuingCardShippingType = "bulk"
	IssuingCardShippingTypeIndividual IssuingCardShippingType = "individual"
)

// Array of card presence statuses from which authorizations will be allowed. Possible options are `present`, `not_present`. All other statuses will be blocked. Cannot be set with `blocked_card_presences`. Provide an empty value to unset this control.
type IssuingCardSpendingControlsAllowedCardPresence string

// List of values that IssuingCardSpendingControlsAllowedCardPresence can take
const (
	IssuingCardSpendingControlsAllowedCardPresenceNotPresent IssuingCardSpendingControlsAllowedCardPresence = "not_present"
	IssuingCardSpendingControlsAllowedCardPresencePresent    IssuingCardSpendingControlsAllowedCardPresence = "present"
)

// Array of card presence statuses from which authorizations will be declined. Possible options are `present`, `not_present`. Cannot be set with `allowed_card_presences`. Provide an empty value to unset this control.
type IssuingCardSpendingControlsBlockedCardPresence string

// List of values that IssuingCardSpendingControlsBlockedCardPresence can take
const (
	IssuingCardSpendingControlsBlockedCardPresenceNotPresent IssuingCardSpendingControlsBlockedCardPresence = "not_present"
	IssuingCardSpendingControlsBlockedCardPresencePresent    IssuingCardSpendingControlsBlockedCardPresence = "present"
)

// Interval (or event) to which the amount applies.
type IssuingCardSpendingControlsSpendingLimitInterval string

// List of values that IssuingCardSpendingControlsSpendingLimitInterval can take
const (
	IssuingCardSpendingControlsSpendingLimitIntervalAllTime          IssuingCardSpendingControlsSpendingLimitInterval = "all_time"
	IssuingCardSpendingControlsSpendingLimitIntervalDaily            IssuingCardSpendingControlsSpendingLimitInterval = "daily"
	IssuingCardSpendingControlsSpendingLimitIntervalMonthly          IssuingCardSpendingControlsSpendingLimitInterval = "monthly"
	IssuingCardSpendingControlsSpendingLimitIntervalPerAuthorization IssuingCardSpendingControlsSpendingLimitInterval = "per_authorization"
	IssuingCardSpendingControlsSpendingLimitIntervalWeekly           IssuingCardSpendingControlsSpendingLimitInterval = "weekly"
	IssuingCardSpendingControlsSpendingLimitIntervalYearly           IssuingCardSpendingControlsSpendingLimitInterval = "yearly"
)

// Whether authorizations can be approved on this card. May be blocked from activating cards depending on past-due Cardholder requirements. Defaults to `inactive`.
type IssuingCardStatus string

// List of values that IssuingCardStatus can take
const (
	IssuingCardStatusActive   IssuingCardStatus = "active"
	IssuingCardStatusCanceled IssuingCardStatus = "canceled"
	IssuingCardStatusInactive IssuingCardStatus = "inactive"
)

// The type of the card.
type IssuingCardType string

// List of values that IssuingCardType can take
const (
	IssuingCardTypePhysical IssuingCardType = "physical"
	IssuingCardTypeVirtual  IssuingCardType = "virtual"
)

// Reason the card is ineligible for Apple Pay
type IssuingCardWalletsApplePayIneligibleReason string

// List of values that IssuingCardWalletsApplePayIneligibleReason can take
const (
	IssuingCardWalletsApplePayIneligibleReasonMissingAgreement         IssuingCardWalletsApplePayIneligibleReason = "missing_agreement"
	IssuingCardWalletsApplePayIneligibleReasonMissingCardholderContact IssuingCardWalletsApplePayIneligibleReason = "missing_cardholder_contact"
	IssuingCardWalletsApplePayIneligibleReasonUnsupportedRegion        IssuingCardWalletsApplePayIneligibleReason = "unsupported_region"
)

// Reason the card is ineligible for Google Pay
type IssuingCardWalletsGooglePayIneligibleReason string

// List of values that IssuingCardWalletsGooglePayIneligibleReason can take
const (
	IssuingCardWalletsGooglePayIneligibleReasonMissingAgreement         IssuingCardWalletsGooglePayIneligibleReason = "missing_agreement"
	IssuingCardWalletsGooglePayIneligibleReasonMissingCardholderContact IssuingCardWalletsGooglePayIneligibleReason = "missing_cardholder_contact"
	IssuingCardWalletsGooglePayIneligibleReasonUnsupportedRegion        IssuingCardWalletsGooglePayIneligibleReason = "unsupported_region"
)

// Filter cards by Apple Pay wallet details.
type IssuingCardListWalletsApplePayParams struct {
	// Query by Apple Pay primary account identifier.
	PrimaryAccountIdentifier *string `form:"primary_account_identifier" json:"primary_account_identifier,omitempty"`
}

// Filter cards by Google Pay wallet details.
type IssuingCardListWalletsGooglePayParams struct {
	// Query by Google Pay primary account identifier.
	PrimaryAccountIdentifier *string `form:"primary_account_identifier" json:"primary_account_identifier,omitempty"`
}

// Filter cards by wallet settings.
type IssuingCardListWalletsParams struct {
	// Filter cards by Apple Pay wallet details.
	ApplePay *IssuingCardListWalletsApplePayParams `form:"apple_pay" json:"apple_pay,omitempty"`
	// Filter cards by Google Pay wallet details.
	GooglePay *IssuingCardListWalletsGooglePayParams `form:"google_pay" json:"google_pay,omitempty"`
}

// Returns a list of Issuing Card objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
type IssuingCardListParams struct {
	ListParams `form:"*"`
	// Only return cards belonging to the Cardholder with the provided ID.
	Cardholder *string `form:"cardholder" json:"cardholder,omitempty"`
	// Only return cards that were issued during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return cards that were issued during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Only return cards that have the given expiration month.
	ExpMonth *int64 `form:"exp_month" json:"exp_month,omitempty"`
	// Only return cards that have the given expiration year.
	ExpYear *int64 `form:"exp_year" json:"exp_year,omitempty"`
	// Only return cards that have the given last four digits.
	Last4                 *string `form:"last4" json:"last4,omitempty"`
	PersonalizationDesign *string `form:"personalization_design" json:"personalization_design,omitempty"`
	// Only return cards that have the given status. One of `active`, `inactive`, or `canceled`.
	Status *string `form:"status" json:"status,omitempty"`
	// Only return cards that have the given type. One of `virtual` or `physical`.
	Type *string `form:"type" json:"type,omitempty"`
	// Filter cards by wallet settings.
	Wallets *IssuingCardListWalletsParams `form:"wallets" json:"wallets,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IssuingCardListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The crypto wallet to attach this card to for Bridge integration.
type IssuingCardCryptoWalletParams struct {
	// Updates the public address of the card's crypto wallet. Omit to keep the current address.
	Address *string `form:"address" json:"address,omitempty"`
	// Updates the blockchain network of the card's crypto wallet. Omit to keep the current chain.
	Chain *string `form:"chain" json:"chain,omitempty"`
	// Updates the crypto wallet's funding currency for subsequent card movements. This doesn't convert existing balances or change the wallet's type.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// The type of crypto wallet.
	Type *string `form:"type" json:"type,omitempty"`
}

// Cancels the card after the specified conditions are met.
type IssuingCardLifecycleControlsCancelAfterParams struct {
	// The card is automatically cancelled when it makes this number of non-zero payment authorizations and transactions. The count includes penny authorizations, but doesn't include non-payment actions, such as authorization advice.
	PaymentCount *int64 `form:"payment_count" json:"payment_count"`
}

// Rules that control the lifecycle of this card, such as automatic cancellation. Refer to our [documentation](https://docs.stripe.com/issuing/controls/lifecycle-controls) for more details.
type IssuingCardLifecycleControlsParams struct {
	// Cancels the card after the specified conditions are met.
	CancelAfter *IssuingCardLifecycleControlsCancelAfterParams `form:"cancel_after" json:"cancel_after"`
}

// The desired PIN for this card.
type IssuingCardPINParams struct {
	// The card's desired new PIN, encrypted under Stripe's public key.
	EncryptedNumber *string `form:"encrypted_number" json:"encrypted_number,omitempty"`
}

// Address validation settings.
type IssuingCardShippingAddressValidationParams struct {
	// The address validation capabilities to use.
	Mode *string `form:"mode" json:"mode"`
}

// Customs information for the shipment.
type IssuingCardShippingCustomsParams struct {
	// The Economic Operators Registration and Identification (EORI) number to use for Customs. Required for bulk shipments to Europe.
	EORINumber *string `form:"eori_number" json:"eori_number,omitempty"`
}

// The address where the card will be shipped.
type IssuingCardShippingParams struct {
	// The address that the card is shipped to.
	Address *AddressParams `form:"address" json:"address"`
	// Address validation settings.
	AddressValidation *IssuingCardShippingAddressValidationParams `form:"address_validation" json:"address_validation,omitempty"`
	// The name of the business at the shipping address, used on the shipping label to ensure delivery when the card is shipped to a cardholder's workplace. Allowed characters: `A-Z`, `a-z`, `0-9`, ` `, `.`, `-`. All other characters are stripped or ASCII-normalized when printed.
	BusinessName *string `form:"business_name" json:"business_name,omitempty"`
	// Customs information for the shipment.
	Customs *IssuingCardShippingCustomsParams `form:"customs" json:"customs,omitempty"`
	// The name printed on the shipping label when shipping the card.
	Name *string `form:"name" json:"name"`
	// Phone number of the recipient of the shipment.
	PhoneNumber *string `form:"phone_number" json:"phone_number,omitempty"`
	// Whether a signature is required for card delivery.
	RequireSignature *bool `form:"require_signature" json:"require_signature,omitempty"`
	// Shipment service.
	Service *string `form:"service" json:"service,omitempty"`
	// Packaging options.
	Type *string `form:"type" json:"type,omitempty"`
}

// Limit spending with amount-based rules that apply across any cards this card replaced (i.e., its `replacement_for` card and _that_ card's `replacement_for` card, up the chain).
type IssuingCardSpendingControlsSpendingLimitParams struct {
	// Maximum amount allowed to spend per interval.
	Amount *int64 `form:"amount" json:"amount"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) this limit applies to. Omitting this field will apply the limit to all categories.
	Categories []*string `form:"categories" json:"categories,omitempty"`
	// Interval (or event) to which the amount applies.
	Interval *string `form:"interval" json:"interval"`
}

// Rules that control spending for this card. Refer to our [documentation](https://docs.stripe.com/issuing/controls/spending-controls) for more details.
type IssuingCardSpendingControlsParams struct {
	// Array of card presence statuses from which authorizations will be allowed. Possible options are `present`, `not_present`. All other statuses will be blocked. Cannot be set with `blocked_card_presences`. Provide an empty value to unset this control.
	AllowedCardPresences []*string `form:"allowed_card_presences" json:"allowed_card_presences,omitempty"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) of authorizations to allow. All other categories will be blocked. Cannot be set with `blocked_categories`.
	AllowedCategories []*string `form:"allowed_categories" json:"allowed_categories,omitempty"`
	// Array of strings containing representing countries from which authorizations will be allowed. Authorizations from merchants in all other countries will be declined. Country codes should be ISO 3166 alpha-2 country codes (e.g. `US`). Cannot be set with `blocked_merchant_countries`. Provide an empty value to unset this control.
	AllowedMerchantCountries []*string `form:"allowed_merchant_countries" json:"allowed_merchant_countries,omitempty"`
	// Array of card presence statuses from which authorizations will be declined. Possible options are `present`, `not_present`. Cannot be set with `allowed_card_presences`. Provide an empty value to unset this control.
	BlockedCardPresences []*string `form:"blocked_card_presences" json:"blocked_card_presences,omitempty"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) of authorizations to decline. All other categories will be allowed. Cannot be set with `allowed_categories`.
	BlockedCategories []*string `form:"blocked_categories" json:"blocked_categories,omitempty"`
	// Array of strings containing representing countries from which authorizations will be declined. Country codes should be ISO 3166 alpha-2 country codes (e.g. `US`). Cannot be set with `allowed_merchant_countries`. Provide an empty value to unset this control.
	BlockedMerchantCountries []*string `form:"blocked_merchant_countries" json:"blocked_merchant_countries,omitempty"`
	// Limit spending with amount-based rules that apply across any cards this card replaced (i.e., its `replacement_for` card and _that_ card's `replacement_for` card, up the chain).
	SpendingLimits []*IssuingCardSpendingControlsSpendingLimitParams `form:"spending_limits" json:"spending_limits,omitempty"`
}

// Creates an Issuing Card object.
type IssuingCardParams struct {
	Params `form:"*"`
	// The [Cardholder](https://docs.stripe.com/api#issuing_cardholder_object) object with which the card will be associated.
	Cardholder *string `form:"cardholder" json:"cardholder,omitempty"`
	// The crypto wallet to attach this card to for Bridge integration.
	CryptoWallet *IssuingCardCryptoWalletParams `form:"crypto_wallet" json:"crypto_wallet,omitempty"`
	// The currency for the card.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The desired expiration month (1-12) for this card if [specifying a custom expiration date](https://docs.stripe.com/issuing/cards/virtual/issue-cards?testing-method=with-code#exp-dates).
	ExpMonth *int64 `form:"exp_month" json:"exp_month,omitempty"`
	// The desired 4-digit expiration year for this card if [specifying a custom expiration date](https://docs.stripe.com/issuing/cards/virtual/issue-cards?testing-method=with-code#exp-dates).
	ExpYear *int64 `form:"exp_year" json:"exp_year,omitempty"`
	// The new financial account ID the card will be associated with. This field allows a card to be reassigned to a different financial account.
	FinancialAccount *string `form:"financial_account" json:"financial_account,omitempty"`
	// Rules that control the lifecycle of this card, such as automatic cancellation. Refer to our [documentation](https://docs.stripe.com/issuing/controls/lifecycle-controls) for more details.
	LifecycleControls *IssuingCardLifecycleControlsParams `form:"lifecycle_controls" json:"lifecycle_controls,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The personalization design object belonging to this card.
	PersonalizationDesign *string `form:"personalization_design" json:"personalization_design,omitempty"`
	// The desired new PIN for this card.
	PIN *IssuingCardPINParams `form:"pin" json:"pin,omitempty"`
	// The product code to request via product graduation.
	ProductCode *string `form:"product_code" json:"product_code,omitempty"`
	// The card this is meant to be a replacement for (if any).
	ReplacementFor *string `form:"replacement_for" json:"replacement_for,omitempty"`
	// If `replacement_for` is specified, this should indicate why that card is being replaced.
	ReplacementReason *string `form:"replacement_reason" json:"replacement_reason,omitempty"`
	// The second line to print on the card. Max length: 24 characters.
	SecondLine *string `form:"second_line" json:"second_line,omitempty"`
	// The address where the card will be shipped.
	Shipping *IssuingCardShippingParams `form:"shipping" json:"shipping,omitempty"`
	// Rules that control spending for this card. Refer to our [documentation](https://docs.stripe.com/issuing/controls/spending-controls) for more details.
	SpendingControls *IssuingCardSpendingControlsParams `form:"spending_controls" json:"spending_controls,omitempty"`
	// Dictates whether authorizations can be approved on this card. May be blocked from activating cards depending on past-due Cardholder requirements. If this card is being canceled because it was lost or stolen, this information should be provided as `cancellation_reason`.
	Status *string `form:"status" json:"status,omitempty"`
	// The type of card to issue. Possible values are `physical` or `virtual`.
	Type        *string                       `form:"type" json:"type,omitempty"`
	UnsetFields []IssuingCardParamsUnsetField `form:"-" json:"-"`
	// The following parameter is only supported when updating a card
	// Reason why the `status` of this card is `canceled`.
	CancellationReason *string `form:"cancellation_reason" json:"cancellation_reason,omitempty"`
}

// IssuingCardParamsUnsetField is the list of fields that can be cleared/unset on IssuingCardParams.
type IssuingCardParamsUnsetField string

const (
	IssuingCardParamsUnsetFieldMetadata   IssuingCardParamsUnsetField = "metadata"
	IssuingCardParamsUnsetFieldSecondLine IssuingCardParamsUnsetField = "second_line"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingCardParams) AddUnsetField(field IssuingCardParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *IssuingCardParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingCardParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The crypto wallet to attach this card to for Bridge integration.
type IssuingCardCreateCryptoWalletParams struct {
	// The public address of the crypto wallet.
	Address *string `form:"address" json:"address,omitempty"`
	// The blockchain network the wallet is on.
	Chain *string `form:"chain" json:"chain"`
	// The cryptocurrency held in the wallet.
	Currency *string `form:"currency" json:"currency"`
	// The type of crypto wallet.
	Type *string `form:"type" json:"type,omitempty"`
}

// Cancels the card after the specified conditions are met.
type IssuingCardCreateLifecycleControlsCancelAfterParams struct {
	// The card is automatically cancelled when it makes this number of non-zero payment authorizations and transactions. The count includes penny authorizations, but doesn't include non-payment actions, such as authorization advice.
	PaymentCount *int64 `form:"payment_count" json:"payment_count"`
}

// Rules that control the lifecycle of this card, such as automatic cancellation. Refer to our [documentation](https://docs.stripe.com/issuing/controls/lifecycle-controls) for more details.
type IssuingCardCreateLifecycleControlsParams struct {
	// Cancels the card after the specified conditions are met.
	CancelAfter *IssuingCardCreateLifecycleControlsCancelAfterParams `form:"cancel_after" json:"cancel_after"`
}

// The desired PIN for this card.
type IssuingCardCreatePINParams struct {
	// The card's desired new PIN, encrypted under Stripe's public key.
	EncryptedNumber *string `form:"encrypted_number" json:"encrypted_number,omitempty"`
}

// Address validation settings.
type IssuingCardCreateShippingAddressValidationParams struct {
	// The address validation capabilities to use.
	Mode *string `form:"mode" json:"mode"`
}

// Customs information for the shipment.
type IssuingCardCreateShippingCustomsParams struct {
	// The Economic Operators Registration and Identification (EORI) number to use for Customs. Required for bulk shipments to Europe.
	EORINumber *string `form:"eori_number" json:"eori_number,omitempty"`
}

// The address where the card will be shipped.
type IssuingCardCreateShippingParams struct {
	// The address that the card is shipped to.
	Address *AddressParams `form:"address" json:"address"`
	// Address validation settings.
	AddressValidation *IssuingCardCreateShippingAddressValidationParams `form:"address_validation" json:"address_validation,omitempty"`
	// The name of the business at the shipping address, used on the shipping label to ensure delivery when the card is shipped to a cardholder's workplace. Allowed characters: `A-Z`, `a-z`, `0-9`, ` `, `.`, `-`. All other characters are stripped or ASCII-normalized when printed.
	BusinessName *string `form:"business_name" json:"business_name,omitempty"`
	// Customs information for the shipment.
	Customs *IssuingCardCreateShippingCustomsParams `form:"customs" json:"customs,omitempty"`
	// The name printed on the shipping label when shipping the card.
	Name *string `form:"name" json:"name"`
	// Phone number of the recipient of the shipment.
	PhoneNumber *string `form:"phone_number" json:"phone_number,omitempty"`
	// Whether a signature is required for card delivery.
	RequireSignature *bool `form:"require_signature" json:"require_signature,omitempty"`
	// Shipment service.
	Service *string `form:"service" json:"service,omitempty"`
	// Packaging options.
	Type *string `form:"type" json:"type,omitempty"`
}

// Limit spending with amount-based rules that apply across any cards this card replaced (i.e., its `replacement_for` card and _that_ card's `replacement_for` card, up the chain).
type IssuingCardCreateSpendingControlsSpendingLimitParams struct {
	// Maximum amount allowed to spend per interval.
	Amount *int64 `form:"amount" json:"amount"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) this limit applies to. Omitting this field will apply the limit to all categories.
	Categories []*string `form:"categories" json:"categories,omitempty"`
	// Interval (or event) to which the amount applies.
	Interval *string `form:"interval" json:"interval"`
}

// Rules that control spending for this card. Refer to our [documentation](https://docs.stripe.com/issuing/controls/spending-controls) for more details.
type IssuingCardCreateSpendingControlsParams struct {
	// Array of card presence statuses from which authorizations will be allowed. Possible options are `present`, `not_present`. All other statuses will be blocked. Cannot be set with `blocked_card_presences`. Provide an empty value to unset this control.
	AllowedCardPresences []*string `form:"allowed_card_presences" json:"allowed_card_presences,omitempty"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) of authorizations to allow. All other categories will be blocked. Cannot be set with `blocked_categories`.
	AllowedCategories []*string `form:"allowed_categories" json:"allowed_categories,omitempty"`
	// Array of strings containing representing countries from which authorizations will be allowed. Authorizations from merchants in all other countries will be declined. Country codes should be ISO 3166 alpha-2 country codes (e.g. `US`). Cannot be set with `blocked_merchant_countries`. Provide an empty value to unset this control.
	AllowedMerchantCountries []*string `form:"allowed_merchant_countries" json:"allowed_merchant_countries,omitempty"`
	// Array of card presence statuses from which authorizations will be declined. Possible options are `present`, `not_present`. Cannot be set with `allowed_card_presences`. Provide an empty value to unset this control.
	BlockedCardPresences []*string `form:"blocked_card_presences" json:"blocked_card_presences,omitempty"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) of authorizations to decline. All other categories will be allowed. Cannot be set with `allowed_categories`.
	BlockedCategories []*string `form:"blocked_categories" json:"blocked_categories,omitempty"`
	// Array of strings containing representing countries from which authorizations will be declined. Country codes should be ISO 3166 alpha-2 country codes (e.g. `US`). Cannot be set with `allowed_merchant_countries`. Provide an empty value to unset this control.
	BlockedMerchantCountries []*string `form:"blocked_merchant_countries" json:"blocked_merchant_countries,omitempty"`
	// Limit spending with amount-based rules that apply across any cards this card replaced (i.e., its `replacement_for` card and _that_ card's `replacement_for` card, up the chain).
	SpendingLimits []*IssuingCardCreateSpendingControlsSpendingLimitParams `form:"spending_limits" json:"spending_limits,omitempty"`
}

// Creates an Issuing Card object.
type IssuingCardCreateParams struct {
	Params `form:"*"`
	// The [Cardholder](https://docs.stripe.com/api#issuing_cardholder_object) object with which the card will be associated.
	Cardholder *string `form:"cardholder" json:"cardholder,omitempty"`
	// The crypto wallet to attach this card to for Bridge integration.
	CryptoWallet *IssuingCardCreateCryptoWalletParams `form:"crypto_wallet" json:"crypto_wallet,omitempty"`
	// The currency for the card.
	Currency *string `form:"currency" json:"currency"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The desired expiration month (1-12) for this card if [specifying a custom expiration date](https://docs.stripe.com/issuing/cards/virtual/issue-cards?testing-method=with-code#exp-dates).
	ExpMonth *int64 `form:"exp_month" json:"exp_month,omitempty"`
	// The desired 4-digit expiration year for this card if [specifying a custom expiration date](https://docs.stripe.com/issuing/cards/virtual/issue-cards?testing-method=with-code#exp-dates).
	ExpYear *int64 `form:"exp_year" json:"exp_year,omitempty"`
	// The new financial account ID the card will be associated with. This field allows a card to be reassigned to a different financial account.
	FinancialAccount *string `form:"financial_account" json:"financial_account,omitempty"`
	// Rules that control the lifecycle of this card, such as automatic cancellation. Refer to our [documentation](https://docs.stripe.com/issuing/controls/lifecycle-controls) for more details.
	LifecycleControls *IssuingCardCreateLifecycleControlsParams `form:"lifecycle_controls" json:"lifecycle_controls,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The personalization design object belonging to this card.
	PersonalizationDesign *string `form:"personalization_design" json:"personalization_design,omitempty"`
	// The desired PIN for this card.
	PIN *IssuingCardCreatePINParams `form:"pin" json:"pin,omitempty"`
	// The product code to request via product graduation.
	ProductCode *string `form:"product_code" json:"product_code,omitempty"`
	// The card this is meant to be a replacement for (if any).
	ReplacementFor *string `form:"replacement_for" json:"replacement_for,omitempty"`
	// If `replacement_for` is specified, this should indicate why that card is being replaced.
	ReplacementReason *string `form:"replacement_reason" json:"replacement_reason,omitempty"`
	// The second line to print on the card. Max length: 24 characters.
	SecondLine *string `form:"second_line" json:"second_line,omitempty"`
	// The address where the card will be shipped.
	Shipping *IssuingCardCreateShippingParams `form:"shipping" json:"shipping,omitempty"`
	// Rules that control spending for this card. Refer to our [documentation](https://docs.stripe.com/issuing/controls/spending-controls) for more details.
	SpendingControls *IssuingCardCreateSpendingControlsParams `form:"spending_controls" json:"spending_controls,omitempty"`
	// Whether authorizations can be approved on this card. May be blocked from activating cards depending on past-due Cardholder requirements. Defaults to `inactive`.
	Status *string `form:"status" json:"status,omitempty"`
	// The type of card to issue. Possible values are `physical` or `virtual`.
	Type        *string                             `form:"type" json:"type"`
	UnsetFields []IssuingCardCreateParamsUnsetField `form:"-" json:"-"`
}

// IssuingCardCreateParamsUnsetField is the list of fields that can be cleared/unset on IssuingCardCreateParams.
type IssuingCardCreateParamsUnsetField string

const (
	IssuingCardCreateParamsUnsetFieldSecondLine IssuingCardCreateParamsUnsetField = "second_line"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingCardCreateParams) AddUnsetField(field IssuingCardCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *IssuingCardCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingCardCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves an Issuing Card object.
type IssuingCardRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IssuingCardRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Updates this card's existing crypto wallet.
type IssuingCardUpdateCryptoWalletParams struct {
	// Updates the public address of the card's crypto wallet. Omit to keep the current address.
	Address *string `form:"address" json:"address,omitempty"`
	// Updates the blockchain network of the card's crypto wallet. Omit to keep the current chain.
	Chain *string `form:"chain" json:"chain,omitempty"`
	// Updates the crypto wallet's funding currency for subsequent card movements. This doesn't convert existing balances or change the wallet's type.
	Currency *string `form:"currency" json:"currency,omitempty"`
}

// The desired new PIN for this card.
type IssuingCardUpdatePINParams struct {
	// The card's desired new PIN, encrypted under Stripe's public key.
	EncryptedNumber *string `form:"encrypted_number" json:"encrypted_number,omitempty"`
}

// Address validation settings.
type IssuingCardUpdateShippingAddressValidationParams struct {
	// The address validation capabilities to use.
	Mode *string `form:"mode" json:"mode"`
}

// Customs information for the shipment.
type IssuingCardUpdateShippingCustomsParams struct {
	// The Economic Operators Registration and Identification (EORI) number to use for Customs. Required for bulk shipments to Europe.
	EORINumber *string `form:"eori_number" json:"eori_number,omitempty"`
}

// Updated shipping information for the card.
type IssuingCardUpdateShippingParams struct {
	// The address that the card is shipped to.
	Address *AddressParams `form:"address" json:"address"`
	// Address validation settings.
	AddressValidation *IssuingCardUpdateShippingAddressValidationParams `form:"address_validation" json:"address_validation,omitempty"`
	// The name of the business at the shipping address, used on the shipping label to ensure delivery when the card is shipped to a cardholder's workplace. Allowed characters: `A-Z`, `a-z`, `0-9`, ` `, `.`, `-`. All other characters are stripped or ASCII-normalized when printed.
	BusinessName *string `form:"business_name" json:"business_name,omitempty"`
	// Customs information for the shipment.
	Customs *IssuingCardUpdateShippingCustomsParams `form:"customs" json:"customs,omitempty"`
	// The name printed on the shipping label when shipping the card.
	Name *string `form:"name" json:"name"`
	// Phone number of the recipient of the shipment.
	PhoneNumber *string `form:"phone_number" json:"phone_number,omitempty"`
	// Whether a signature is required for card delivery.
	RequireSignature *bool `form:"require_signature" json:"require_signature,omitempty"`
	// Shipment service.
	Service *string `form:"service" json:"service,omitempty"`
	// Packaging options.
	Type *string `form:"type" json:"type,omitempty"`
}

// Limit spending with amount-based rules that apply across any cards this card replaced (i.e., its `replacement_for` card and _that_ card's `replacement_for` card, up the chain).
type IssuingCardUpdateSpendingControlsSpendingLimitParams struct {
	// Maximum amount allowed to spend per interval.
	Amount *int64 `form:"amount" json:"amount"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) this limit applies to. Omitting this field will apply the limit to all categories.
	Categories []*string `form:"categories" json:"categories,omitempty"`
	// Interval (or event) to which the amount applies.
	Interval *string `form:"interval" json:"interval"`
}

// Rules that control spending for this card. Refer to our [documentation](https://docs.stripe.com/issuing/controls/spending-controls) for more details.
type IssuingCardUpdateSpendingControlsParams struct {
	// Array of card presence statuses from which authorizations will be allowed. Possible options are `present`, `not_present`. All other statuses will be blocked. Cannot be set with `blocked_card_presences`. Provide an empty value to unset this control.
	AllowedCardPresences []*string `form:"allowed_card_presences" json:"allowed_card_presences,omitempty"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) of authorizations to allow. All other categories will be blocked. Cannot be set with `blocked_categories`.
	AllowedCategories []*string `form:"allowed_categories" json:"allowed_categories,omitempty"`
	// Array of strings containing representing countries from which authorizations will be allowed. Authorizations from merchants in all other countries will be declined. Country codes should be ISO 3166 alpha-2 country codes (e.g. `US`). Cannot be set with `blocked_merchant_countries`. Provide an empty value to unset this control.
	AllowedMerchantCountries []*string `form:"allowed_merchant_countries" json:"allowed_merchant_countries,omitempty"`
	// Array of card presence statuses from which authorizations will be declined. Possible options are `present`, `not_present`. Cannot be set with `allowed_card_presences`. Provide an empty value to unset this control.
	BlockedCardPresences []*string `form:"blocked_card_presences" json:"blocked_card_presences,omitempty"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) of authorizations to decline. All other categories will be allowed. Cannot be set with `allowed_categories`.
	BlockedCategories []*string `form:"blocked_categories" json:"blocked_categories,omitempty"`
	// Array of strings containing representing countries from which authorizations will be declined. Country codes should be ISO 3166 alpha-2 country codes (e.g. `US`). Cannot be set with `allowed_merchant_countries`. Provide an empty value to unset this control.
	BlockedMerchantCountries []*string `form:"blocked_merchant_countries" json:"blocked_merchant_countries,omitempty"`
	// Limit spending with amount-based rules that apply across any cards this card replaced (i.e., its `replacement_for` card and _that_ card's `replacement_for` card, up the chain).
	SpendingLimits []*IssuingCardUpdateSpendingControlsSpendingLimitParams `form:"spending_limits" json:"spending_limits,omitempty"`
}

// Updates the specified Issuing Card object by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
type IssuingCardUpdateParams struct {
	Params `form:"*"`
	// Reason why the `status` of this card is `canceled`.
	CancellationReason *string `form:"cancellation_reason" json:"cancellation_reason,omitempty"`
	// Updates this card's existing crypto wallet.
	CryptoWallet *IssuingCardUpdateCryptoWalletParams `form:"crypto_wallet" json:"crypto_wallet,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The new financial account ID the card will be associated with. This field allows a card to be reassigned to a different financial account.
	FinancialAccount *string `form:"financial_account" json:"financial_account,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata              map[string]string `form:"metadata" json:"metadata,omitempty"`
	PersonalizationDesign *string           `form:"personalization_design" json:"personalization_design,omitempty"`
	// The desired new PIN for this card.
	PIN *IssuingCardUpdatePINParams `form:"pin" json:"pin,omitempty"`
	// The product code to request via product graduation.
	ProductCode *string `form:"product_code" json:"product_code,omitempty"`
	// Updated shipping information for the card.
	Shipping *IssuingCardUpdateShippingParams `form:"shipping" json:"shipping,omitempty"`
	// Rules that control spending for this card. Refer to our [documentation](https://docs.stripe.com/issuing/controls/spending-controls) for more details.
	SpendingControls *IssuingCardUpdateSpendingControlsParams `form:"spending_controls" json:"spending_controls,omitempty"`
	// Dictates whether authorizations can be approved on this card. May be blocked from activating cards depending on past-due Cardholder requirements. If this card is being canceled because it was lost or stolen, this information should be provided as `cancellation_reason`.
	Status      *string                             `form:"status" json:"status,omitempty"`
	UnsetFields []IssuingCardUpdateParamsUnsetField `form:"-" json:"-"`
}

// IssuingCardUpdateParamsUnsetField is the list of fields that can be cleared/unset on IssuingCardUpdateParams.
type IssuingCardUpdateParamsUnsetField string

const (
	IssuingCardUpdateParamsUnsetFieldMetadata IssuingCardUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingCardUpdateParams) AddUnsetField(field IssuingCardUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *IssuingCardUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingCardUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type IssuingCardCryptoWallet struct {
	// The public address of the wallet.
	Address string `json:"address"`
	// The blockchain network the wallet is on.
	Chain string `json:"chain"`
	// The cryptocurrency held in the wallet.
	Currency Currency `json:"currency"`
	// The type of crypto wallet.
	Type IssuingCardCryptoWalletType `json:"type"`
}

// Details about the secondary credentials for this card.
type IssuingCardFlexibleCredentialSecondaryCredential struct {
	// The funding source that this credential can support.
	Funding IssuingCardFlexibleCredentialSecondaryCredentialFunding `json:"funding,omitempty"`
}

// Details about the flexible credential configuration for this card. This is only populated when enrolled to flex credentials, and is omitted unless you explicitly request it with `include[]=flexible_credential`.
type IssuingCardFlexibleCredential struct {
	// Details about the secondary credentials for this card.
	SecondaryCredentials []*IssuingCardFlexibleCredentialSecondaryCredential `json:"secondary_credentials,omitempty"`
}

// Stripe's assessment of whether this card's details have been compromised. If this property isn't null, cancel and reissue the card to reduce the risk of fraudulent activity. Stripe may remove a fraud warning if the cardholder confirms that the activity on the card is legitimate.
type IssuingCardLatestFraudWarning struct {
	// Timestamp of the most recent fraud warning.
	StartedAt int64 `json:"started_at"`
	// The type of fraud warning that most recently took place on this card. This field updates with every new fraud warning, so the value changes over time. If populated, cancel and reissue the card.
	Type IssuingCardLatestFraudWarningType `json:"type"`
}
type IssuingCardLifecycleControlsCancelAfter struct {
	// The card is automatically cancelled when it makes this number of non-zero payment authorizations and transactions. The count includes penny authorizations, but doesn't include non-payment actions, such as authorization advice.
	PaymentCount int64 `json:"payment_count"`
}

// Rules that control the lifecycle of this card, such as automatic cancellation. Refer to our [documentation](https://docs.stripe.com/issuing/controls/lifecycle-controls) for more details.
type IssuingCardLifecycleControls struct {
	CancelAfter *IssuingCardLifecycleControlsCancelAfter `json:"cancel_after"`
}

// State of the product graduation request on this card. Only present when a product graduation has been requested.
type IssuingCardProductGraduationState struct {
	// Status of the product graduation request. `pending` while awaiting card network confirmation, `succeeded` once confirmed, `failed` if rejected.
	State IssuingCardProductGraduationStateState `json:"state"`
	// The product code the card graduation is targeting.
	TargetProductCode string `json:"target_product_code"`
}

// Redaction status of this card. If not null, this card is associated to a redaction job.
type IssuingCardRedaction struct {
	// Indicates whether this object and its related objects have been redacted or not.
	Status IssuingCardRedactionStatus `json:"status"`
}

// Address validation details for the shipment.
type IssuingCardShippingAddressValidation struct {
	// The address validation capabilities to use.
	Mode IssuingCardShippingAddressValidationMode `json:"mode"`
	// The normalized shipping address.
	NormalizedAddress *Address `json:"normalized_address"`
	// The validation result for the shipping address.
	Result IssuingCardShippingAddressValidationResult `json:"result"`
}

// Additional information that may be required for clearing customs.
type IssuingCardShippingCustoms struct {
	// A registration number used for customs in Europe. See [https://www.gov.uk/eori](https://www.gov.uk/eori) for the UK and [https://ec.europa.eu/taxation_customs/business/customs-procedures-import-and-export/customs-procedures/economic-operators-registration-and-identification-number-eori_en](https://ec.europa.eu/taxation_customs/business/customs-procedures-import-and-export/customs-procedures/economic-operators-registration-and-identification-number-eori_en) for the EU.
	EORINumber string `json:"eori_number"`
}

// Where the carrier reports the event occurred, when known.
type IssuingCardShippingLatestTrackingEventLocation struct {
	// City of the carrier facility, when the carrier reports one.
	City string `json:"city"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country string `json:"country"`
	// ZIP or postal code of the carrier facility. For `delivery_inferred`, the destination postal code.
	PostalCode string `json:"postal_code"`
	// State, county, province, or region of the carrier facility, when the carrier reports one.
	State string `json:"state"`
}

// The most recent tracking event the carrier reported for the current shipment. Tracking events are observations reported by the carrier and do not change `status`.
type IssuingCardShippingLatestTrackingEvent struct {
	// What the carrier reported.
	EventType IssuingCardShippingLatestTrackingEventEventType `json:"event_type"`
	// Where the carrier reports the event occurred, when known.
	Location *IssuingCardShippingLatestTrackingEventLocation `json:"location"`
	// Time at which the carrier reports the event occurred.
	OccurredAt int64 `json:"occurred_at"`
}

// Where the carrier reports the event occurred, when known.
type IssuingCardShippingTrackingEventLocation struct {
	// City of the carrier facility, when the carrier reports one.
	City string `json:"city"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country string `json:"country"`
	// ZIP or postal code of the carrier facility. For `delivery_inferred`, the destination postal code.
	PostalCode string `json:"postal_code"`
	// State, county, province, or region of the carrier facility, when the carrier reports one.
	State string `json:"state"`
}

// Up to 50 of the most recent tracking events the carrier reported for the current shipment, newest first. Null when there are none. Only returned when expanded.
type IssuingCardShippingTrackingEvent struct {
	// What the carrier reported.
	EventType IssuingCardShippingTrackingEventEventType `json:"event_type"`
	// Where the carrier reports the event occurred, when known.
	Location *IssuingCardShippingTrackingEventLocation `json:"location"`
	// Time at which the carrier reports the event occurred.
	OccurredAt int64 `json:"occurred_at"`
}

// Where and how the card will be shipped.
type IssuingCardShipping struct {
	Address *Address `json:"address"`
	// Address validation details for the shipment.
	AddressValidation *IssuingCardShippingAddressValidation `json:"address_validation"`
	// The name of the business at the shipping address, used on the shipping label to ensure delivery when the card is shipped to a cardholder's workplace.
	BusinessName string `json:"business_name"`
	// The delivery company that shipped a card.
	Carrier IssuingCardShippingCarrier `json:"carrier"`
	// Additional information that may be required for clearing customs.
	Customs *IssuingCardShippingCustoms `json:"customs"`
	// The time the card was reported as delivered. Null for undelivered or untracked shipments, or if Stripe has not recorded a delivery time.
	DeliveredAt int64 `json:"delivered_at"`
	// A unix timestamp representing a best estimate of when the card will be delivered.
	ETA int64 `json:"eta"`
	// The most recent tracking event the carrier reported for the current shipment. Tracking events are observations reported by the carrier and do not change `status`.
	LatestTrackingEvent *IssuingCardShippingLatestTrackingEvent `json:"latest_tracking_event,omitempty"`
	// Recipient name.
	Name string `json:"name"`
	// The phone number of the receiver of the shipment. Our courier partners will use this number to contact you in the event of card delivery issues. For individual shipments to the EU/UK, if this field is empty, we will provide them with the phone number provided when the cardholder was initially created.
	PhoneNumber string `json:"phone_number"`
	// Whether a signature is required for card delivery. This feature is only supported for US users. Standard shipping service does not support signature on delivery. Defaults to `false` for `standard`, `express`, and `priority` shipping; set it to `true` to require a signature for `express` or `priority` shipments.
	RequireSignature bool `json:"require_signature"`
	// Shipment service, such as `standard` or `express`.
	Service IssuingCardShippingService `json:"service"`
	// The time the card was reported as shipped. Null if Stripe has not recorded a shipment time.
	ShippedAt int64 `json:"shipped_at"`
	// The delivery status of the card.
	Status IssuingCardShippingStatus `json:"status"`
	// Up to 50 of the most recent tracking events the carrier reported for the current shipment, newest first. Null when there are none. Only returned when expanded.
	TrackingEvents []*IssuingCardShippingTrackingEvent `json:"tracking_events,omitempty"`
	// A tracking number for a card shipment.
	TrackingNumber string `json:"tracking_number"`
	// A link to the shipping carrier's site where you can view detailed information about a card shipment.
	TrackingURL string `json:"tracking_url"`
	// Packaging options.
	Type IssuingCardShippingType `json:"type"`
}

// Limit spending with amount-based rules that apply across any cards this card replaced (i.e., its `replacement_for` card and _that_ card's `replacement_for` card, up the chain).
type IssuingCardSpendingControlsSpendingLimit struct {
	// Maximum amount allowed to spend per interval. This amount is in the card's currency and in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount int64 `json:"amount"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) this limit applies to. Omitting this field will apply the limit to all categories.
	Categories []string `json:"categories"`
	// Interval (or event) to which the amount applies.
	Interval IssuingCardSpendingControlsSpendingLimitInterval `json:"interval"`
}
type IssuingCardSpendingControls struct {
	// Array of card presence statuses from which authorizations will be allowed. Possible options are `present`, `not_present`. All other statuses will be blocked. Cannot be set with `blocked_card_presences`. Provide an empty value to unset this control.
	AllowedCardPresences []IssuingCardSpendingControlsAllowedCardPresence `json:"allowed_card_presences"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) of authorizations to allow. All other categories will be blocked. Cannot be set with `blocked_categories`.
	AllowedCategories []string `json:"allowed_categories"`
	// Array of strings containing representing countries from which authorizations will be allowed. Authorizations from merchants in all other countries will be declined. Country codes should be ISO 3166 alpha-2 country codes (e.g. `US`). Cannot be set with `blocked_merchant_countries`. Provide an empty value to unset this control.
	AllowedMerchantCountries []string `json:"allowed_merchant_countries"`
	// Array of card presence statuses from which authorizations will be declined. Possible options are `present`, `not_present`. Cannot be set with `allowed_card_presences`. Provide an empty value to unset this control.
	BlockedCardPresences []IssuingCardSpendingControlsBlockedCardPresence `json:"blocked_card_presences"`
	// Array of strings containing [categories](https://docs.stripe.com/api#issuing_authorization_object-merchant_data-category) of authorizations to decline. All other categories will be allowed. Cannot be set with `allowed_categories`.
	BlockedCategories []string `json:"blocked_categories"`
	// Array of strings containing representing countries from which authorizations will be declined. Country codes should be ISO 3166 alpha-2 country codes (e.g. `US`). Cannot be set with `allowed_merchant_countries`. Provide an empty value to unset this control.
	BlockedMerchantCountries []string `json:"blocked_merchant_countries"`
	// Limit spending with amount-based rules that apply across any cards this card replaced (i.e., its `replacement_for` card and _that_ card's `replacement_for` card, up the chain).
	SpendingLimits []*IssuingCardSpendingControlsSpendingLimit `json:"spending_limits"`
	// Currency of the amounts within `spending_limits`. Always the same as the currency of the card.
	SpendingLimitsCurrency Currency `json:"spending_limits_currency"`
}
type IssuingCardWalletsApplePay struct {
	// Apple Pay Eligibility
	Eligible bool `json:"eligible"`
	// Reason the card is ineligible for Apple Pay
	IneligibleReason IssuingCardWalletsApplePayIneligibleReason `json:"ineligible_reason"`
	// Unique identifier for the card in Apple Pay
	PrimaryAccountIdentifier string `json:"primary_account_identifier,omitempty"`
}
type IssuingCardWalletsGooglePay struct {
	// Google Pay Eligibility
	Eligible bool `json:"eligible"`
	// Reason the card is ineligible for Google Pay
	IneligibleReason IssuingCardWalletsGooglePayIneligibleReason `json:"ineligible_reason"`
	// Unique identifier for the card in Google Pay
	PrimaryAccountIdentifier string `json:"primary_account_identifier,omitempty"`
}

// Information relating to digital wallets (like Apple Pay and Google Pay).
type IssuingCardWallets struct {
	ApplePay  *IssuingCardWalletsApplePay  `json:"apple_pay"`
	GooglePay *IssuingCardWalletsGooglePay `json:"google_pay"`
	// Unique identifier for a card used with digital wallets
	PrimaryAccountIdentifier string `json:"primary_account_identifier"`
}

// You can [create physical or virtual cards](https://docs.stripe.com/issuing) that are issued to cardholders.
type IssuingCard struct {
	APIResource
	// The brand of the card.
	Brand string `json:"brand"`
	// The reason why the card was canceled.
	CancellationReason IssuingCardCancellationReason `json:"cancellation_reason"`
	// An Issuing `Cardholder` object represents an individual or business entity who is [issued](https://docs.stripe.com/issuing) cards.
	//
	// Related guide: [How to create a cardholder](https://docs.stripe.com/issuing/cards/virtual/issue-cards#create-cardholder)
	Cardholder *IssuingCardholder `json:"cardholder"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created      int64                    `json:"created"`
	CryptoWallet *IssuingCardCryptoWallet `json:"crypto_wallet,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Supported currencies are `usd` in the US, `eur` in the EU, and `gbp` in the UK.
	Currency Currency `json:"currency"`
	// The card's CVC. For security reasons, this is only available for virtual cards, and will be omitted unless you explicitly request it with [the `expand` parameter](https://docs.stripe.com/api/expanding_objects). Additionally, it's only available via the ["Retrieve a card" endpoint](https://docs.stripe.com/api/issuing/cards/retrieve), not via "List all cards" or any other endpoint.
	CVC string `json:"cvc,omitempty"`
	// The expiration month of the card.
	ExpMonth int64 `json:"exp_month"`
	// The expiration year of the card.
	ExpYear int64 `json:"exp_year"`
	// The financial account this card is attached to.
	FinancialAccount string `json:"financial_account,omitempty"`
	// Details about the flexible credential configuration for this card. This is only populated when enrolled to flex credentials, and is omitted unless you explicitly request it with `include[]=flexible_credential`.
	FlexibleCredential *IssuingCardFlexibleCredential `json:"flexible_credential,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// The last 4 digits of the card number.
	Last4 string `json:"last4"`
	// Stripe's assessment of whether this card's details have been compromised. If this property isn't null, cancel and reissue the card to reduce the risk of fraudulent activity. Stripe may remove a fraud warning if the cardholder confirms that the activity on the card is legitimate.
	LatestFraudWarning *IssuingCardLatestFraudWarning `json:"latest_fraud_warning"`
	// Rules that control the lifecycle of this card, such as automatic cancellation. Refer to our [documentation](https://docs.stripe.com/issuing/controls/lifecycle-controls) for more details.
	LifecycleControls *IssuingCardLifecycleControls `json:"lifecycle_controls"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// The full unredacted card number. For security reasons, this is only available for virtual cards, and will be omitted unless you explicitly request it with [the `expand` parameter](https://docs.stripe.com/api/expanding_objects). Additionally, it's only available via the ["Retrieve a card" endpoint](https://docs.stripe.com/api/issuing/cards/retrieve), not via "List all cards" or any other endpoint.
	Number string `json:"number,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The personalization design object belonging to this card.
	PersonalizationDesign *IssuingPersonalizationDesign `json:"personalization_design"`
	// The product code the card is currently enrolled under. `product_graduation_state` reflects any in-flight product graduation and whether the card network has confirmed it.
	ProductCode string `json:"product_code,omitempty"`
	// State of the product graduation request on this card. Only present when a product graduation has been requested.
	ProductGraduationState *IssuingCardProductGraduationState `json:"product_graduation_state,omitempty"`
	// The program that this card belongs to — will not be nil.
	Program string `json:"program,omitempty"`
	// Redaction status of this card. If not null, this card is associated to a redaction job.
	Redaction *IssuingCardRedaction `json:"redaction,omitempty"`
	// The latest card that replaces this card, if any.
	ReplacedBy *IssuingCard `json:"replaced_by"`
	// The card this card replaces, if any.
	ReplacementFor *IssuingCard `json:"replacement_for"`
	// The reason why the previous card needed to be replaced.
	ReplacementReason IssuingCardReplacementReason `json:"replacement_reason"`
	// Text separate from cardholder name, printed on the card.
	SecondLine string `json:"second_line"`
	// Where and how the card will be shipped.
	Shipping         *IssuingCardShipping         `json:"shipping"`
	SpendingControls *IssuingCardSpendingControls `json:"spending_controls"`
	// Whether authorizations can be approved on this card. May be blocked from activating cards depending on past-due Cardholder requirements. Defaults to `inactive`.
	Status IssuingCardStatus `json:"status"`
	// The type of the card.
	Type IssuingCardType `json:"type"`
	// Information relating to digital wallets (like Apple Pay and Google Pay).
	Wallets *IssuingCardWallets `json:"wallets"`
}

// IssuingCardList is a list of Cards as retrieved from a list endpoint.
type IssuingCardList struct {
	APIResource
	ListMeta
	Data []*IssuingCard `json:"data"`
}

// UnmarshalJSON handles deserialization of an IssuingCard.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (i *IssuingCard) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		i.ID = id
		return nil
	}

	type issuingCard IssuingCard
	var v issuingCard
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*i = IssuingCard(v)
	return nil
}
