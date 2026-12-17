//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// The reason(s) the card logo was rejected.
type IssuingPersonalizationDesignRejectionReasonsCardLogo string

// List of values that IssuingPersonalizationDesignRejectionReasonsCardLogo can take
const (
	IssuingPersonalizationDesignRejectionReasonsCardLogoGeographicLocation  IssuingPersonalizationDesignRejectionReasonsCardLogo = "geographic_location"
	IssuingPersonalizationDesignRejectionReasonsCardLogoInappropriate       IssuingPersonalizationDesignRejectionReasonsCardLogo = "inappropriate"
	IssuingPersonalizationDesignRejectionReasonsCardLogoNetworkName         IssuingPersonalizationDesignRejectionReasonsCardLogo = "network_name"
	IssuingPersonalizationDesignRejectionReasonsCardLogoNonBinaryImage      IssuingPersonalizationDesignRejectionReasonsCardLogo = "non_binary_image"
	IssuingPersonalizationDesignRejectionReasonsCardLogoNonFiatCurrency     IssuingPersonalizationDesignRejectionReasonsCardLogo = "non_fiat_currency"
	IssuingPersonalizationDesignRejectionReasonsCardLogoOther               IssuingPersonalizationDesignRejectionReasonsCardLogo = "other"
	IssuingPersonalizationDesignRejectionReasonsCardLogoOtherEntity         IssuingPersonalizationDesignRejectionReasonsCardLogo = "other_entity"
	IssuingPersonalizationDesignRejectionReasonsCardLogoPromotionalMaterial IssuingPersonalizationDesignRejectionReasonsCardLogo = "promotional_material"
)

// The reason(s) the carrier text was rejected.
type IssuingPersonalizationDesignRejectionReasonsCarrierText string

// List of values that IssuingPersonalizationDesignRejectionReasonsCarrierText can take
const (
	IssuingPersonalizationDesignRejectionReasonsCarrierTextGeographicLocation  IssuingPersonalizationDesignRejectionReasonsCarrierText = "geographic_location"
	IssuingPersonalizationDesignRejectionReasonsCarrierTextInappropriate       IssuingPersonalizationDesignRejectionReasonsCarrierText = "inappropriate"
	IssuingPersonalizationDesignRejectionReasonsCarrierTextNetworkName         IssuingPersonalizationDesignRejectionReasonsCarrierText = "network_name"
	IssuingPersonalizationDesignRejectionReasonsCarrierTextNonFiatCurrency     IssuingPersonalizationDesignRejectionReasonsCarrierText = "non_fiat_currency"
	IssuingPersonalizationDesignRejectionReasonsCarrierTextOther               IssuingPersonalizationDesignRejectionReasonsCarrierText = "other"
	IssuingPersonalizationDesignRejectionReasonsCarrierTextOtherEntity         IssuingPersonalizationDesignRejectionReasonsCarrierText = "other_entity"
	IssuingPersonalizationDesignRejectionReasonsCarrierTextPromotionalMaterial IssuingPersonalizationDesignRejectionReasonsCarrierText = "promotional_material"
)

// Whether this personalization design can be used to create cards.
type IssuingPersonalizationDesignStatus string

// List of values that IssuingPersonalizationDesignStatus can take
const (
	IssuingPersonalizationDesignStatusActive   IssuingPersonalizationDesignStatus = "active"
	IssuingPersonalizationDesignStatusInactive IssuingPersonalizationDesignStatus = "inactive"
	IssuingPersonalizationDesignStatusRejected IssuingPersonalizationDesignStatus = "rejected"
	IssuingPersonalizationDesignStatusReview   IssuingPersonalizationDesignStatus = "review"
)

// Only return personalization designs with the given preferences.
type IssuingPersonalizationDesignListPreferencesParams struct {
	// Only return the personalization design that's set as the default. A connected account uses the Connect platform's default design if no personalization design is set as the default.
	IsDefault *bool `form:"is_default" json:"is_default,omitempty"`
	// Only return the personalization design that is set as the Connect platform's default. This parameter is only applicable to connected accounts.
	IsPlatformDefault *bool `form:"is_platform_default" json:"is_platform_default,omitempty"`
}

// Returns a list of personalization design objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
type IssuingPersonalizationDesignListParams struct {
	ListParams `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Only return personalization designs with the given lookup keys.
	LookupKeys []*string `form:"lookup_keys" json:"lookup_keys,omitempty"`
	// Only return personalization designs with the given preferences.
	Preferences *IssuingPersonalizationDesignListPreferencesParams `form:"preferences" json:"preferences,omitempty"`
	// Only return personalization designs with the given status.
	Status *string `form:"status" json:"status,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IssuingPersonalizationDesignListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Hash containing carrier text, for use with physical bundles that support carrier text.
type IssuingPersonalizationDesignCarrierTextParams struct {
	// The footer body text of the carrier letter.
	FooterBody *string `form:"footer_body" json:"footer_body,omitempty"`
	// The footer title text of the carrier letter.
	FooterTitle *string `form:"footer_title" json:"footer_title,omitempty"`
	// The header body text of the carrier letter.
	HeaderBody *string `form:"header_body" json:"header_body,omitempty"`
	// The header title text of the carrier letter.
	HeaderTitle *string                                                   `form:"header_title" json:"header_title,omitempty"`
	UnsetFields []IssuingPersonalizationDesignCarrierTextParamsUnsetField `form:"-" json:"-"`
}

// IssuingPersonalizationDesignCarrierTextParamsUnsetField is the list of fields that can be cleared/unset on IssuingPersonalizationDesignCarrierTextParams.
type IssuingPersonalizationDesignCarrierTextParamsUnsetField string

const (
	IssuingPersonalizationDesignCarrierTextParamsUnsetFieldFooterBody  IssuingPersonalizationDesignCarrierTextParamsUnsetField = "footer_body"
	IssuingPersonalizationDesignCarrierTextParamsUnsetFieldFooterTitle IssuingPersonalizationDesignCarrierTextParamsUnsetField = "footer_title"
	IssuingPersonalizationDesignCarrierTextParamsUnsetFieldHeaderBody  IssuingPersonalizationDesignCarrierTextParamsUnsetField = "header_body"
	IssuingPersonalizationDesignCarrierTextParamsUnsetFieldHeaderTitle IssuingPersonalizationDesignCarrierTextParamsUnsetField = "header_title"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingPersonalizationDesignCarrierTextParams) AddUnsetField(field IssuingPersonalizationDesignCarrierTextParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Information on whether this personalization design is used to create cards when one is not specified.
type IssuingPersonalizationDesignPreferencesParams struct {
	// Whether we use this personalization design to create cards when one isn't specified. A connected account uses the Connect platform's default design if no personalization design is set as the default design.
	IsDefault *bool `form:"is_default" json:"is_default"`
}

// Creates a personalization design object.
type IssuingPersonalizationDesignParams struct {
	Params `form:"*"`
	// The file for the card logo, for use with physical bundles that support card logos. Must have a `purpose` value of `issuing_logo`.
	CardLogo *string `form:"card_logo" json:"card_logo,omitempty"`
	// Hash containing carrier text, for use with physical bundles that support carrier text.
	CarrierText *IssuingPersonalizationDesignCarrierTextParams `form:"carrier_text" json:"carrier_text,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A lookup key used to retrieve personalization designs dynamically from a static string. This may be up to 200 characters.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Friendly display name. Providing an empty string will set the field to null.
	Name *string `form:"name" json:"name,omitempty"`
	// The physical bundle object belonging to this personalization design.
	PhysicalBundle *string `form:"physical_bundle" json:"physical_bundle,omitempty"`
	// Information on whether this personalization design is used to create cards when one is not specified.
	Preferences *IssuingPersonalizationDesignPreferencesParams `form:"preferences" json:"preferences,omitempty"`
	// If set to true, will atomically remove the lookup key from the existing personalization design, and assign it to this personalization design.
	TransferLookupKey *bool                                          `form:"transfer_lookup_key" json:"transfer_lookup_key,omitempty"`
	UnsetFields       []IssuingPersonalizationDesignParamsUnsetField `form:"-" json:"-"`
}

// IssuingPersonalizationDesignParamsUnsetField is the list of fields that can be cleared/unset on IssuingPersonalizationDesignParams.
type IssuingPersonalizationDesignParamsUnsetField string

const (
	IssuingPersonalizationDesignParamsUnsetFieldCardLogo    IssuingPersonalizationDesignParamsUnsetField = "card_logo"
	IssuingPersonalizationDesignParamsUnsetFieldCarrierText IssuingPersonalizationDesignParamsUnsetField = "carrier_text"
	IssuingPersonalizationDesignParamsUnsetFieldLookupKey   IssuingPersonalizationDesignParamsUnsetField = "lookup_key"
	IssuingPersonalizationDesignParamsUnsetFieldName        IssuingPersonalizationDesignParamsUnsetField = "name"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingPersonalizationDesignParams) AddUnsetField(field IssuingPersonalizationDesignParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *IssuingPersonalizationDesignParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingPersonalizationDesignParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Hash containing carrier text, for use with physical bundles that support carrier text.
type IssuingPersonalizationDesignCreateCarrierTextParams struct {
	// The footer body text of the carrier letter.
	FooterBody *string `form:"footer_body" json:"footer_body,omitempty"`
	// The footer title text of the carrier letter.
	FooterTitle *string `form:"footer_title" json:"footer_title,omitempty"`
	// The header body text of the carrier letter.
	HeaderBody *string `form:"header_body" json:"header_body,omitempty"`
	// The header title text of the carrier letter.
	HeaderTitle *string                                                         `form:"header_title" json:"header_title,omitempty"`
	UnsetFields []IssuingPersonalizationDesignCreateCarrierTextParamsUnsetField `form:"-" json:"-"`
}

// IssuingPersonalizationDesignCreateCarrierTextParamsUnsetField is the list of fields that can be cleared/unset on IssuingPersonalizationDesignCreateCarrierTextParams.
type IssuingPersonalizationDesignCreateCarrierTextParamsUnsetField string

const (
	IssuingPersonalizationDesignCreateCarrierTextParamsUnsetFieldFooterBody  IssuingPersonalizationDesignCreateCarrierTextParamsUnsetField = "footer_body"
	IssuingPersonalizationDesignCreateCarrierTextParamsUnsetFieldFooterTitle IssuingPersonalizationDesignCreateCarrierTextParamsUnsetField = "footer_title"
	IssuingPersonalizationDesignCreateCarrierTextParamsUnsetFieldHeaderBody  IssuingPersonalizationDesignCreateCarrierTextParamsUnsetField = "header_body"
	IssuingPersonalizationDesignCreateCarrierTextParamsUnsetFieldHeaderTitle IssuingPersonalizationDesignCreateCarrierTextParamsUnsetField = "header_title"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingPersonalizationDesignCreateCarrierTextParams) AddUnsetField(field IssuingPersonalizationDesignCreateCarrierTextParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Information on whether this personalization design is used to create cards when one is not specified.
type IssuingPersonalizationDesignCreatePreferencesParams struct {
	// Whether we use this personalization design to create cards when one isn't specified. A connected account uses the Connect platform's default design if no personalization design is set as the default design.
	IsDefault *bool `form:"is_default" json:"is_default"`
}

// Creates a personalization design object.
type IssuingPersonalizationDesignCreateParams struct {
	Params `form:"*"`
	// The file for the card logo, for use with physical bundles that support card logos. Must have a `purpose` value of `issuing_logo`.
	CardLogo *string `form:"card_logo" json:"card_logo,omitempty"`
	// Hash containing carrier text, for use with physical bundles that support carrier text.
	CarrierText *IssuingPersonalizationDesignCreateCarrierTextParams `form:"carrier_text" json:"carrier_text,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A lookup key used to retrieve personalization designs dynamically from a static string. This may be up to 200 characters.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Friendly display name.
	Name *string `form:"name" json:"name,omitempty"`
	// The physical bundle object belonging to this personalization design.
	PhysicalBundle *string `form:"physical_bundle" json:"physical_bundle"`
	// Information on whether this personalization design is used to create cards when one is not specified.
	Preferences *IssuingPersonalizationDesignCreatePreferencesParams `form:"preferences" json:"preferences,omitempty"`
	// If set to true, will atomically remove the lookup key from the existing personalization design, and assign it to this personalization design.
	TransferLookupKey *bool `form:"transfer_lookup_key" json:"transfer_lookup_key,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IssuingPersonalizationDesignCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingPersonalizationDesignCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves a personalization design object.
type IssuingPersonalizationDesignRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IssuingPersonalizationDesignRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Hash containing carrier text, for use with physical bundles that support carrier text.
type IssuingPersonalizationDesignUpdateCarrierTextParams struct {
	// The footer body text of the carrier letter.
	FooterBody *string `form:"footer_body" json:"footer_body,omitempty"`
	// The footer title text of the carrier letter.
	FooterTitle *string `form:"footer_title" json:"footer_title,omitempty"`
	// The header body text of the carrier letter.
	HeaderBody *string `form:"header_body" json:"header_body,omitempty"`
	// The header title text of the carrier letter.
	HeaderTitle *string                                                         `form:"header_title" json:"header_title,omitempty"`
	UnsetFields []IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetField `form:"-" json:"-"`
}

// IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetField is the list of fields that can be cleared/unset on IssuingPersonalizationDesignUpdateCarrierTextParams.
type IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetField string

const (
	IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetFieldFooterBody  IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetField = "footer_body"
	IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetFieldFooterTitle IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetField = "footer_title"
	IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetFieldHeaderBody  IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetField = "header_body"
	IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetFieldHeaderTitle IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetField = "header_title"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingPersonalizationDesignUpdateCarrierTextParams) AddUnsetField(field IssuingPersonalizationDesignUpdateCarrierTextParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Information on whether this personalization design is used to create cards when one is not specified.
type IssuingPersonalizationDesignUpdatePreferencesParams struct {
	// Whether we use this personalization design to create cards when one isn't specified. A connected account uses the Connect platform's default design if no personalization design is set as the default design.
	IsDefault *bool `form:"is_default" json:"is_default"`
}

// Updates a card personalization object.
type IssuingPersonalizationDesignUpdateParams struct {
	Params `form:"*"`
	// The file for the card logo, for use with physical bundles that support card logos. Must have a `purpose` value of `issuing_logo`.
	CardLogo *string `form:"card_logo" json:"card_logo,omitempty"`
	// Hash containing carrier text, for use with physical bundles that support carrier text.
	CarrierText *IssuingPersonalizationDesignUpdateCarrierTextParams `form:"carrier_text" json:"carrier_text,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A lookup key used to retrieve personalization designs dynamically from a static string. This may be up to 200 characters.
	LookupKey *string `form:"lookup_key" json:"lookup_key,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Friendly display name. Providing an empty string will set the field to null.
	Name *string `form:"name" json:"name,omitempty"`
	// The physical bundle object belonging to this personalization design.
	PhysicalBundle *string `form:"physical_bundle" json:"physical_bundle,omitempty"`
	// Information on whether this personalization design is used to create cards when one is not specified.
	Preferences *IssuingPersonalizationDesignUpdatePreferencesParams `form:"preferences" json:"preferences,omitempty"`
	// If set to true, will atomically remove the lookup key from the existing personalization design, and assign it to this personalization design.
	TransferLookupKey *bool                                                `form:"transfer_lookup_key" json:"transfer_lookup_key,omitempty"`
	UnsetFields       []IssuingPersonalizationDesignUpdateParamsUnsetField `form:"-" json:"-"`
}

// IssuingPersonalizationDesignUpdateParamsUnsetField is the list of fields that can be cleared/unset on IssuingPersonalizationDesignUpdateParams.
type IssuingPersonalizationDesignUpdateParamsUnsetField string

const (
	IssuingPersonalizationDesignUpdateParamsUnsetFieldCardLogo    IssuingPersonalizationDesignUpdateParamsUnsetField = "card_logo"
	IssuingPersonalizationDesignUpdateParamsUnsetFieldCarrierText IssuingPersonalizationDesignUpdateParamsUnsetField = "carrier_text"
	IssuingPersonalizationDesignUpdateParamsUnsetFieldLookupKey   IssuingPersonalizationDesignUpdateParamsUnsetField = "lookup_key"
	IssuingPersonalizationDesignUpdateParamsUnsetFieldName        IssuingPersonalizationDesignUpdateParamsUnsetField = "name"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingPersonalizationDesignUpdateParams) AddUnsetField(field IssuingPersonalizationDesignUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *IssuingPersonalizationDesignUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingPersonalizationDesignUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Hash containing carrier text, for use with physical bundles that support carrier text.
type IssuingPersonalizationDesignCarrierText struct {
	// The footer body text of the carrier letter.
	FooterBody string `json:"footer_body"`
	// The footer title text of the carrier letter.
	FooterTitle string `json:"footer_title"`
	// The header body text of the carrier letter.
	HeaderBody string `json:"header_body"`
	// The header title text of the carrier letter.
	HeaderTitle string `json:"header_title"`
}
type IssuingPersonalizationDesignPreferences struct {
	// Whether we use this personalization design to create cards when one isn't specified. A connected account uses the Connect platform's default design if no personalization design is set as the default design.
	IsDefault bool `json:"is_default"`
	// Whether this personalization design is used to create cards when one is not specified and a default for this connected account does not exist.
	IsPlatformDefault bool `json:"is_platform_default"`
}
type IssuingPersonalizationDesignRejectionReasons struct {
	// The reason(s) the card logo was rejected.
	CardLogo []IssuingPersonalizationDesignRejectionReasonsCardLogo `json:"card_logo"`
	// The reason(s) the carrier text was rejected.
	CarrierText []IssuingPersonalizationDesignRejectionReasonsCarrierText `json:"carrier_text"`
}

// A Personalization Design is a logical grouping of a Physical Bundle, card logo, and carrier text that represents a product line.
type IssuingPersonalizationDesign struct {
	APIResource
	// The file for the card logo to use with physical bundles that support card logos. Must have a `purpose` value of `issuing_logo`. Image must be in PNG format with dimensions of 1000px by 200px. It must be a binary (black and white) image containing a black logo on a white background. We don't accept grayscale.
	CardLogo *File `json:"card_logo"`
	// Hash containing carrier text, for use with physical bundles that support carrier text.
	CarrierText *IssuingPersonalizationDesignCarrierText `json:"carrier_text"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// A lookup key used to retrieve personalization designs dynamically from a static string. This may be up to 200 characters.
	LookupKey string `json:"lookup_key"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// Friendly display name.
	Name string `json:"name"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The physical bundle object belonging to this personalization design.
	PhysicalBundle   *IssuingPhysicalBundle                        `json:"physical_bundle"`
	Preferences      *IssuingPersonalizationDesignPreferences      `json:"preferences"`
	RejectionReasons *IssuingPersonalizationDesignRejectionReasons `json:"rejection_reasons"`
	// Whether this personalization design can be used to create cards.
	Status IssuingPersonalizationDesignStatus `json:"status"`
}

// IssuingPersonalizationDesignList is a list of PersonalizationDesigns as retrieved from a list endpoint.
type IssuingPersonalizationDesignList struct {
	APIResource
	ListMeta
	Data []*IssuingPersonalizationDesign `json:"data"`
}

// UnmarshalJSON handles deserialization of an IssuingPersonalizationDesign.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (i *IssuingPersonalizationDesign) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		i.ID = id
		return nil
	}

	type issuingPersonalizationDesign IssuingPersonalizationDesign
	var v issuingPersonalizationDesign
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*i = IssuingPersonalizationDesign(v)
	return nil
}
