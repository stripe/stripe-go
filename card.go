//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"encoding/json"
	"fmt"
	"github.com/stripe/stripe-go/v87/form"
	"strconv"
)

// If `address_line1` was provided, results of the check: `pass`, `fail`, `unavailable`, or `unchecked`.
type CardAddressLine1Check string

// List of values that CardAddressLine1Check can take
const (
	CardAddressLine1CheckFail        CardAddressLine1Check = "fail"
	CardAddressLine1CheckPass        CardAddressLine1Check = "pass"
	CardAddressLine1CheckUnavailable CardAddressLine1Check = "unavailable"
	CardAddressLine1CheckUnchecked   CardAddressLine1Check = "unchecked"
)

// If `address_zip` was provided, results of the check: `pass`, `fail`, `unavailable`, or `unchecked`.
type CardAddressZipCheck string

// List of values that CardAddressZipCheck can take
const (
	CardAddressZipCheckFail        CardAddressZipCheck = "fail"
	CardAddressZipCheckPass        CardAddressZipCheck = "pass"
	CardAddressZipCheckUnavailable CardAddressZipCheck = "unavailable"
	CardAddressZipCheckUnchecked   CardAddressZipCheck = "unchecked"
)

// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to “unspecified”.
type CardAllowRedisplay string

// List of values that CardAllowRedisplay can take
const (
	CardAllowRedisplayAlways      CardAllowRedisplay = "always"
	CardAllowRedisplayLimited     CardAllowRedisplay = "limited"
	CardAllowRedisplayUnspecified CardAllowRedisplay = "unspecified"
)

// A set of available payout methods for this card. Only values from this set should be passed as the `method` when creating a payout.
type CardAvailablePayoutMethod string

// List of values that CardAvailablePayoutMethod can take
const (
	CardAvailablePayoutMethodInstant  CardAvailablePayoutMethod = "instant"
	CardAvailablePayoutMethodStandard CardAvailablePayoutMethod = "standard"
)

// Card brand. Can be `American Express`, `Cartes Bancaires`, `Diners Club`, `Discover`, `Eftpos Australia`, `Girocard`, `JCB`, `MasterCard`, `UnionPay`, `Visa`, or `Unknown`.
type CardBrand string

// List of values that CardBrand can take
const (
	CardBrandAmericanExpress CardBrand = "American Express"
	CardBrandDiscover        CardBrand = "Discover"
	CardBrandDinersClub      CardBrand = "Diners Club"
	CardBrandJCB             CardBrand = "JCB"
	CardBrandMasterCard      CardBrand = "MasterCard"
	CardBrandUnknown         CardBrand = "Unknown"
	CardBrandUnionPay        CardBrand = "UnionPay"
	CardBrandVisa            CardBrand = "Visa"
)

// If a CVC was provided, results of the check: `pass`, `fail`, `unavailable`, or `unchecked`. A result of unchecked indicates that CVC was provided but hasn't been checked yet. Checks are typically performed when attaching a card to a Customer object, or when creating a charge. For more details, see [Check if a card is valid without a charge](https://support.stripe.com/questions/check-if-a-card-is-valid-without-a-charge).
type CardCVCCheck string

// List of values that CardCVCCheck can take
const (
	CardCVCCheckFail        CardCVCCheck = "fail"
	CardCVCCheckPass        CardCVCCheck = "pass"
	CardCVCCheckUnavailable CardCVCCheck = "unavailable"
	CardCVCCheckUnchecked   CardCVCCheck = "unchecked"
)

// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
type CardFunding string

// List of values that CardFunding can take
const (
	CardFundingCredit  CardFunding = "credit"
	CardFundingDebit   CardFunding = "debit"
	CardFundingPrepaid CardFunding = "prepaid"
	CardFundingUnknown CardFunding = "unknown"
)

// Indicates whether this object and its related objects have been redacted or not.
type CardRedactionStatus string

// List of values that CardRedactionStatus can take
const (
	CardRedactionStatusProcessing CardRedactionStatus = "processing"
	CardRedactionStatusRedacted   CardRedactionStatus = "redacted"
	CardRedactionStatusValidated  CardRedactionStatus = "validated"
)

// Status of a card based on the card issuer.
type CardRegulatedStatus string

// List of values that CardRegulatedStatus can take
const (
	CardRegulatedStatusRegulated   CardRegulatedStatus = "regulated"
	CardRegulatedStatusUnregulated CardRegulatedStatus = "unregulated"
)

// If the card number is tokenized, this is the method that was used. Can be `android_pay` (includes Google Pay), `apple_pay`, `masterpass`, `visa_checkout`, or null.
type CardTokenizationMethod string

// List of values that CardTokenizationMethod can take
const (
	CardTokenizationMethodAndroidPay CardTokenizationMethod = "android_pay"
	CardTokenizationMethodApplePay   CardTokenizationMethod = "apple_pay"
)

// cardSource is a string that's used to build card form parameters. It's a
// constant just to make mistakes less likely.
const cardSource = "source"

// Delete a specified source for a given customer.
type CardParams struct {
	Params  `form:"*"`
	Token   *string `form:"-"` // Included in URL
	Account *string `form:"-"` // Included in URL
	// The ID of the customer whose source to update.
	Customer *string `form:"-"` // Included in URL
	// The name of the person or business that owns the bank account.
	AccountHolderName *string `form:"account_holder_name" json:"account_holder_name,omitempty"`
	// The type of entity that holds the account. This can be either `individual` or `company`.
	AccountHolderType *string `form:"account_holder_type" json:"account_holder_type,omitempty"`
	// City / District / Suburb / Town / Village.
	AddressCity *string `form:"address_city" json:"address_city,omitempty"`
	// Billing address country, if provided when creating card.
	AddressCountry *string `form:"address_country" json:"address_country,omitempty"`
	// Address line 1 (Street address/PO Box/Company name).
	AddressLine1 *string `form:"address_line1" json:"address_line1,omitempty"`
	// Address line 2 (Apartment/Suite/Unit/Building).
	AddressLine2 *string `form:"address_line2" json:"address_line2,omitempty"`
	// State/County/Province/Region.
	AddressState *string `form:"address_state" json:"address_state,omitempty"`
	// ZIP or postal code.
	AddressZip *string `form:"address_zip" json:"address_zip,omitempty"`
	// Required when adding a card to an account (not applicable to customers or recipients). The card (which must be a debit card) can be used as a transfer destination for funds in this currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Card security code. Highly recommended to always include this value, but it's required only for accounts based in European countries.
	CVC *string `form:"cvc" json:"cvc,omitempty"`
	// Applicable only on accounts (not customers or recipients). If you set this to `true` (or if this is the first external account being added in this currency), this card will become the default external account for its currency.
	DefaultForCurrency *bool `form:"default_for_currency" json:"default_for_currency,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Two-digit number representing the card's expiration month.
	ExpMonth *string `form:"exp_month" json:"exp_month,omitempty"`
	// Two- or -four-digit number representing the card's expiration year.
	ExpYear *string `form:"exp_year" json:"exp_year,omitempty"`
	// Set of [key-value pairs](https://stripe.com/docs/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Cardholder's full name.
	Name *string `form:"name" json:"name,omitempty"`
	// The card number, as a string without any separators.
	Number      *string                `form:"number" json:"number,omitempty"`
	Owner       *CardOwnerParams       `form:"owner" json:"owner,omitempty"`
	UnsetFields []CardParamsUnsetField `form:"-" json:"-"`
	// ID is used when tokenizing a card for shared customers
	ID string `form:"*"`
}

// AppendToAsCardSourceOrExternalAccount appends the given CardParams as either a
// card or external account.
//
// It may look like an AppendTo from the form package, but it's not, and is
// only used in the special case where we create a new Card. It's needed because
// we have some weird encoding logic here that can't be handled by the form
// package (and it's special enough that it wouldn't be desirable to have it do
// so).
//
// This is not a pattern that we want to push forward, and this largely exists
// because the cards endpoint is a little unusual. There is one other resource
// like it, which is bank account.
func (p *CardParams) AppendToAsCardSourceOrExternalAccount(body *form.Values, keyParts []string) {
	// Rather than being called in addition to `AppendTo`, this function
	// *replaces* `AppendTo`, so we must also make sure to handle the encoding
	// of `Params` so metadata and the like is included in the encoded payload.
	form.AppendToPrefixed(body, p.Params, keyParts)
	if p.DefaultForCurrency != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, "default_for_currency")), strconv.FormatBool(
				BoolValue(p.DefaultForCurrency)))
	}
	if p.Token != nil {
		if p.Account != nil {
			body.Add(form.FormatKey(append(keyParts, "external_account")), StringValue(p.Token))
		} else {
			body.Add(form.FormatKey(append(keyParts, cardSource)), StringValue(p.Token))
		}
	}

	if p.Number != nil {
		body.Add(form.FormatKey(append(keyParts, cardSource, "object")), "card")
		body.Add(form.FormatKey(append(keyParts, cardSource, "number")), StringValue(p.Number))
	}
	if p.CVC != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "cvc")), StringValue(p.CVC))
	}
	if p.Currency != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "currency")), StringValue(
				p.Currency))
	}
	if p.ExpMonth != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "exp_month")), StringValue(
				p.ExpMonth))
	}
	if p.ExpYear != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "exp_year")), StringValue(
				p.ExpYear))
	}
	if p.Name != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "name")), StringValue(p.Name))
	}
	if p.AddressCity != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "address_city")), StringValue(
				p.AddressCity))
	}
	if p.AddressCountry != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, cardSource, "address_country")), StringValue(
				p.AddressCountry))
	}
	if p.AddressLine1 != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, cardSource, "address_line1")), StringValue(
				p.AddressLine1))
	}
	if p.AddressLine2 != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, cardSource, "address_line2")), StringValue(
				p.AddressLine2))
	}
	if p.AddressState != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, cardSource, "address_state")), StringValue(
				p.AddressState))
	}
	if p.AddressZip != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "address_zip")), StringValue(
				p.AddressZip))
	}
}

// CardParamsUnsetField is the list of fields that can be cleared/unset on CardParams.
type CardParamsUnsetField string

const (
	CardParamsUnsetFieldMetadata CardParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CardParams) AddUnsetField(field CardParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CardParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CardParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type CardOwnerParams struct {
	// Owner's address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Owner's email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Owner's full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Owner's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}
type CardListParams struct {
	ListParams `form:"*"`
	Customer   *string `form:"-"` // Included in URL
	Account    *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	Object *string   `form:"object" json:"object,omitempty"`
}

// AppendTo implements custom encoding logic for CardListParams
// so that we can send the special required `object` field up along with the
// other specified parameters.
func (p *CardListParams) AppendTo(body *form.Values, keyParts []string) {
	if p.Account != nil || p.Customer != nil {
		body.Add(form.FormatKey(append(keyParts, "object")), "card")
	}
}

// AddExpand appends a new field to expand.
func (p *CardListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Delete a specified source for a given customer.
type CardDeleteParams struct {
	Params  `form:"*"`
	Account *string `form:"-"` // Included in URL
	// The ID of the customer whose source to delete.
	Customer *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CardDeleteParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

type CardUpdateOwnerParams struct {
	// Owner's address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// Owner's email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Owner's full name.
	Name *string `form:"name" json:"name,omitempty"`
	// Owner's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Update a specified source for a given customer.
type CardUpdateParams struct {
	Params  `form:"*"`
	Account *string `form:"-"` // Included in URL
	// The ID of the customer whose source to update.
	Customer *string `form:"-"` // Included in URL
	// City/District/Suburb/Town/Village.
	AddressCity *string `form:"address_city" json:"address_city,omitempty"`
	// Billing address country, if provided when creating card.
	AddressCountry *string `form:"address_country" json:"address_country,omitempty"`
	// Address line 1 (Street address/PO Box/Company name).
	AddressLine1 *string `form:"address_line1" json:"address_line1,omitempty"`
	// Address line 2 (Apartment/Suite/Unit/Building).
	AddressLine2 *string `form:"address_line2" json:"address_line2,omitempty"`
	// State/County/Province/Region.
	AddressState *string `form:"address_state" json:"address_state,omitempty"`
	// ZIP or postal code.
	AddressZip *string `form:"address_zip" json:"address_zip,omitempty"`
	// Applicable only on accounts (not customers or recipients). If you set this to `true` (or if this is the first external account being added in this currency), this card will become the default external account for its currency.
	DefaultForCurrency *bool `form:"default_for_currency" json:"default_for_currency,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Two digit number representing the card's expiration month.
	ExpMonth *string `form:"exp_month" json:"exp_month,omitempty"`
	// Four digit number representing the card's expiration year.
	ExpYear *string `form:"exp_year" json:"exp_year,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Cardholder name.
	Name        *string                      `form:"name" json:"name,omitempty"`
	UnsetFields []CardUpdateParamsUnsetField `form:"-" json:"-"`
}

// CardUpdateParamsUnsetField is the list of fields that can be cleared/unset on CardUpdateParams.
type CardUpdateParamsUnsetField string

const (
	CardUpdateParamsUnsetFieldMetadata CardUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CardUpdateParams) AddUnsetField(field CardUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CardUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CardUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Create creates a new card
type CardCreateParams struct {
	Params   `form:"*"`
	Account  *string `form:"-"` // Included in URL
	Customer *string `form:"-"` // Included in URL
	Token    *string `form:"-"` // Included in URL
	// City / District / Suburb / Town / Village.
	AddressCity *string `form:"address_city" json:"address_city,omitempty"`
	// Billing address country, if provided.
	AddressCountry *string `form:"address_country" json:"address_country,omitempty"`
	// Address line 1 (Street address/PO Box/Company name).
	AddressLine1 *string `form:"address_line1" json:"address_line1,omitempty"`
	// Address line 2 (Apartment/Suite/Unit/Building).
	AddressLine2 *string `form:"address_line2" json:"address_line2,omitempty"`
	// State/County/Province/Region.
	AddressState *string `form:"address_state" json:"address_state,omitempty"`
	// ZIP or postal code.
	AddressZip *string `form:"address_zip" json:"address_zip,omitempty"`
	// Required when adding a card to an account (not applicable to customers or recipients). The card (which must be a debit card) can be used as a transfer destination for funds in this currency.
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Card security code. Highly recommended to always include this value, but it's required only for accounts based in European countries.
	CVC *string `form:"cvc" json:"cvc,omitempty"`
	// Applicable only on accounts (not customers or recipients). If you set this to `true` (or if this is the first external account being added in this currency), this card will become the default external account for its currency.
	DefaultForCurrency *bool `form:"default_for_currency" json:"default_for_currency,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Two-digit number representing the card's expiration month.
	ExpMonth *string `form:"exp_month" json:"exp_month"`
	// Two- or -four-digit number representing the card's expiration year.
	ExpYear *string `form:"exp_year" json:"exp_year"`
	// Set of [key-value pairs](https://stripe.com/docs/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Cardholder's full name.
	Name *string `form:"name" json:"name,omitempty"`
	// The card number, as a string without any separators.
	Number      *string                      `form:"number" json:"number"`
	UnsetFields []CardCreateParamsUnsetField `form:"-" json:"-"`
}

// AppendToAsCardSourceOrExternalAccount appends the given CardCreateParams as either a
// card or external account.
//
// It may look like an AppendTo from the form package, but it's not, and is
// only used in the special case where we create a new Card. It's needed because
// we have some weird encoding logic here that can't be handled by the form
// package (and it's special enough that it wouldn't be desirable to have it do
// so).
//
// This is not a pattern that we want to push forward, and this largely exists
// because the cards endpoint is a little unusual. There is one other resource
// like it, which is bank account.
func (p *CardCreateParams) AppendToAsCardSourceOrExternalAccount(body *form.Values, keyParts []string) error {
	// Rather than being called in addition to `AppendTo`, this function
	// *replaces* `AppendTo`, so we must also make sure to handle the encoding
	// of `Params` so metadata and the like is included in the encoded payload.
	form.AppendToPrefixed(body, p.Params, keyParts)
	if p.Metadata != nil && p.Params.Metadata != nil {
		return fmt.Errorf(
			"you cannot specify both the (deprecated) .Params.Metadata and .Metadata in `CardCreateParams`")
	}
	if p.Expand != nil && p.Params.Expand != nil {
		return fmt.Errorf(
			"you cannot specify both the (deprecated) .Params.Expand and .Expand in `CardCreateParams`")
	}
	if p.Metadata != nil {
		for k, v := range p.Metadata {
			body.Add("metadata["+k+"]", v)
		}
	}
	if p.Expand != nil {
		for _, v := range p.Expand {
			body.Add("expand[]", StringValue(v))
		}
	}
	if p.DefaultForCurrency != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, "default_for_currency")), strconv.FormatBool(
				BoolValue(p.DefaultForCurrency)))
	}
	if p.Token != nil {
		if p.Account != nil {
			body.Add(form.FormatKey(append(keyParts, "external_account")), StringValue(p.Token))
		} else {
			body.Add(form.FormatKey(append(keyParts, cardSource)), StringValue(p.Token))
		}
	}

	if p.Number != nil {
		body.Add(form.FormatKey(append(keyParts, cardSource, "object")), "card")
		body.Add(form.FormatKey(append(keyParts, cardSource, "number")), StringValue(p.Number))
	}
	if p.CVC != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "cvc")), StringValue(p.CVC))
	}
	if p.Currency != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "currency")), StringValue(
				p.Currency))
	}
	if p.ExpMonth != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "exp_month")), StringValue(
				p.ExpMonth))
	}
	if p.ExpYear != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "exp_year")), StringValue(
				p.ExpYear))
	}
	if p.Name != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "name")), StringValue(p.Name))
	}
	if p.AddressCity != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "address_city")), StringValue(
				p.AddressCity))
	}
	if p.AddressCountry != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, cardSource, "address_country")), StringValue(
				p.AddressCountry))
	}
	if p.AddressLine1 != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, cardSource, "address_line1")), StringValue(
				p.AddressLine1))
	}
	if p.AddressLine2 != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, cardSource, "address_line2")), StringValue(
				p.AddressLine2))
	}
	if p.AddressState != nil {
		body.Add(
			form.FormatKey(
				append(keyParts, cardSource, "address_state")), StringValue(
				p.AddressState))
	}
	if p.AddressZip != nil {
		body.Add(
			form.FormatKey(append(keyParts, cardSource, "address_zip")), StringValue(
				p.AddressZip))
	}
	return nil
}

// CardCreateParamsUnsetField is the list of fields that can be cleared/unset on CardCreateParams.
type CardCreateParamsUnsetField string

const (
	CardCreateParamsUnsetFieldMetadata CardCreateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CardCreateParams) AddUnsetField(field CardCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CardCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CardCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Get returns the details of a card.
type CardRetrieveParams struct {
	Params   `form:"*"`
	Customer *string `form:"-"` // Included in URL
	Account  *string `form:"-"` // Included in URL
}
type CardBenefits struct {
	// Issuer of this benefit card
	Issuer string `json:"issuer"`
	// Available benefit programs for this card
	Programs []string `json:"programs"`
}
type CardNetworks struct {
	// The preferred network for co-branded cards. Can be `cartes_bancaires`, `mastercard`, `visa` or `invalid_preference` if requested network is not valid for the card.
	Preferred string `json:"preferred"`
}

// Redaction status of this card. If not null, this card is associated to a redaction job.
type CardRedaction struct {
	// Indicates whether this object and its related objects have been redacted or not.
	Status CardRedactionStatus `json:"status"`
}

// You can store multiple cards on a customer in order to charge the customer
// later. You can also store multiple debit cards on a recipient in order to
// transfer to those cards later.
//
// This API is deprecated. Use the [PaymentMethods API](https://docs.stripe.com/api/payment_methods) instead.
//
// Related guide: [Card payments with Sources](https://docs.stripe.com/sources/cards)
type Card struct {
	APIResource
	// The account this card belongs to. Only applicable on Accounts (not customers or recipients) This property is only available when returned as an [External Account](https://docs.stripe.com/api/external_account_cards/object) where [controller.is_controller](https://docs.stripe.com/api/accounts/object#account_object-controller-is_controller) is `true`.
	Account *Account `json:"account,omitempty"`
	// City/District/Suburb/Town/Village.
	AddressCity string `json:"address_city"`
	// Billing address country, if provided when creating card.
	AddressCountry string `json:"address_country"`
	// Address line 1 (Street address/PO Box/Company name).
	AddressLine1 string `json:"address_line1"`
	// If `address_line1` was provided, results of the check: `pass`, `fail`, `unavailable`, or `unchecked`.
	AddressLine1Check CardAddressLine1Check `json:"address_line1_check"`
	// Address line 2 (Apartment/Suite/Unit/Building).
	AddressLine2 string `json:"address_line2"`
	// State/County/Province/Region.
	AddressState string `json:"address_state"`
	// ZIP or postal code.
	AddressZip string `json:"address_zip"`
	// If `address_zip` was provided, results of the check: `pass`, `fail`, `unavailable`, or `unchecked`.
	AddressZipCheck CardAddressZipCheck `json:"address_zip_check"`
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow. The field defaults to “unspecified”.
	AllowRedisplay CardAllowRedisplay `json:"allow_redisplay,omitempty"`
	// A set of available payout methods for this card. Only values from this set should be passed as the `method` when creating a payout.
	AvailablePayoutMethods []CardAvailablePayoutMethod `json:"available_payout_methods,omitempty"`
	Benefits               *CardBenefits               `json:"benefits,omitempty"`
	// Card brand. Can be `American Express`, `Cartes Bancaires`, `Diners Club`, `Discover`, `Eftpos Australia`, `Girocard`, `JCB`, `MasterCard`, `UnionPay`, `Visa`, or `Unknown`.
	Brand CardBrand `json:"brand"`
	// The [product code](https://stripe.com/docs/card-product-codes) that identifies the specific program or product associated with a card. (For internal use only and not typically available in standard API requests.)
	BrandProduct string `json:"brand_product,omitempty"`
	// Two-letter ISO code representing the country of the card. You could use this attribute to get a sense of the international breakdown of cards you've collected.
	Country string `json:"country"`
	// Three-letter [ISO code for currency](https://www.iso.org/iso-4217-currency-codes.html) in lowercase. Must be a [supported currency](https://docs.stripe.com/currencies). Only applicable on accounts (not customers or recipients). The card can be used as a transfer destination for funds in this currency. This property is only available when returned as an [External Account](https://docs.stripe.com/api/external_account_cards/object) where [controller.is_controller](https://docs.stripe.com/api/accounts/object#account_object-controller-is_controller) is `true`.
	Currency Currency `json:"currency,omitempty"`
	// The customer that this card belongs to. This attribute will not be in the card object if the card belongs to an account or recipient instead.
	Customer *Customer `json:"customer,omitempty"`
	// If a CVC was provided, results of the check: `pass`, `fail`, `unavailable`, or `unchecked`. A result of unchecked indicates that CVC was provided but hasn't been checked yet. Checks are typically performed when attaching a card to a Customer object, or when creating a charge. For more details, see [Check if a card is valid without a charge](https://support.stripe.com/questions/check-if-a-card-is-valid-without-a-charge).
	CVCCheck CardCVCCheck `json:"cvc_check"`
	// Whether this card is the default external account for its currency. This property is only available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `application`, which includes Custom accounts.
	DefaultForCurrency bool `json:"default_for_currency,omitempty"`
	Deleted            bool `json:"deleted,omitempty"`
	// Description is a succinct summary of the card's information.
	//
	// Please note that this field is for internal use only and is not returned
	// as part of standard API requests.
	// A high-level description of the type of cards issued in this range. (For internal use only and not typically available in standard API requests.)
	Description string `json:"description,omitempty"`
	// (For tokenized numbers only.) The last four digits of the device account number.
	DynamicLast4 string `json:"dynamic_last4"`
	// Two-digit number representing the card's expiration month.
	ExpMonth int64 `json:"exp_month"`
	// Four-digit number representing the card's expiration year.
	ExpYear int64 `json:"exp_year"`
	// Uniquely identifies this particular card number. You can use this attribute to check whether two customers who've signed up with you are using the same card number, for example. For payment methods that tokenize card information (Apple Pay, Google Pay), the tokenized number might be provided instead of the underlying card number.
	//
	// *As of May 1, 2021, card fingerprint in India for Connect changed to allow two fingerprints for the same card---one for India and one for the rest of the world.*
	Fingerprint string `json:"fingerprint,omitempty"`
	// Card funding type. Can be `credit`, `debit`, `prepaid`, or `unknown`.
	Funding CardFunding `json:"funding"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// IIN is the card's "Issuer Identification Number".
	//
	// Please note that this field is for internal use only and is not returned
	// as part of standard API requests.
	// Issuer identification number of the card. (For internal use only and not typically available in standard API requests.)
	IIN string `json:"iin,omitempty"`
	// Issuer is a bank or financial institution that provides the card.
	//
	// Please note that this field is for internal use only and is not returned
	// as part of standard API requests.
	// The name of the card's issuing bank. (For internal use only and not typically available in standard API requests.)
	Issuer string `json:"issuer,omitempty"`
	// The last four digits of the card.
	Last4 string `json:"last4"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// Cardholder name.
	Name     string        `json:"name"`
	Networks *CardNetworks `json:"networks,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Redaction status of this card. If not null, this card is associated to a redaction job.
	Redaction *CardRedaction `json:"redaction,omitempty"`
	// Status of a card based on the card issuer.
	RegulatedStatus CardRegulatedStatus `json:"regulated_status"`
	// For external accounts that are cards, possible values are `new` and `errored`. If a payout fails, the status is set to `errored` and [scheduled payouts](https://stripe.com/docs/payouts#payout-schedule) are stopped until account details are updated.
	Status string `json:"status,omitempty"`
	// If the card number is tokenized, this is the method that was used. Can be `android_pay` (includes Google Pay), `apple_pay`, `masterpass`, `visa_checkout`, or null.
	TokenizationMethod CardTokenizationMethod `json:"tokenization_method"`
}

// CardList is a list of Cards as retrieved from a list endpoint.
type CardList struct {
	APIResource
	ListMeta
	Data []*Card `json:"data"`
}

// UnmarshalJSON handles deserialization of a Card.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (c *Card) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		c.ID = id
		return nil
	}

	type card Card
	var v card
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*c = Card(v)
	return nil
}
