//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Indicates if the person or any of their representatives, family members, or other closely related persons, declares that they hold or have held an important public job or function, in any jurisdiction.
type PersonPoliticalExposure string

// List of values that PersonPoliticalExposure can take
const (
	PersonPoliticalExposureExisting PersonPoliticalExposure = "existing"
	PersonPoliticalExposureNone     PersonPoliticalExposure = "none"
)

// The persons ethnicity
type PersonUSCfpbDataEthnicityDetailsEthnicity string

// List of values that PersonUSCfpbDataEthnicityDetailsEthnicity can take
const (
	PersonUSCfpbDataEthnicityDetailsEthnicityCuban                 PersonUSCfpbDataEthnicityDetailsEthnicity = "cuban"
	PersonUSCfpbDataEthnicityDetailsEthnicityHispanicOrLatino      PersonUSCfpbDataEthnicityDetailsEthnicity = "hispanic_or_latino"
	PersonUSCfpbDataEthnicityDetailsEthnicityMexican               PersonUSCfpbDataEthnicityDetailsEthnicity = "mexican"
	PersonUSCfpbDataEthnicityDetailsEthnicityNotHispanicOrLatino   PersonUSCfpbDataEthnicityDetailsEthnicity = "not_hispanic_or_latino"
	PersonUSCfpbDataEthnicityDetailsEthnicityOtherHispanicOrLatino PersonUSCfpbDataEthnicityDetailsEthnicity = "other_hispanic_or_latino"
	PersonUSCfpbDataEthnicityDetailsEthnicityPreferNotToAnswer     PersonUSCfpbDataEthnicityDetailsEthnicity = "prefer_not_to_answer"
	PersonUSCfpbDataEthnicityDetailsEthnicityPuertoRican           PersonUSCfpbDataEthnicityDetailsEthnicity = "puerto_rican"
)

// The persons race.
type PersonUSCfpbDataRaceDetailsRace string

// List of values that PersonUSCfpbDataRaceDetailsRace can take
const (
	PersonUSCfpbDataRaceDetailsRaceAfricanAmerican                      PersonUSCfpbDataRaceDetailsRace = "african_american"
	PersonUSCfpbDataRaceDetailsRaceAmericanIndianOrAlaskaNative         PersonUSCfpbDataRaceDetailsRace = "american_indian_or_alaska_native"
	PersonUSCfpbDataRaceDetailsRaceAsian                                PersonUSCfpbDataRaceDetailsRace = "asian"
	PersonUSCfpbDataRaceDetailsRaceAsianIndian                          PersonUSCfpbDataRaceDetailsRace = "asian_indian"
	PersonUSCfpbDataRaceDetailsRaceBlackOrAfricanAmerican               PersonUSCfpbDataRaceDetailsRace = "black_or_african_american"
	PersonUSCfpbDataRaceDetailsRaceChinese                              PersonUSCfpbDataRaceDetailsRace = "chinese"
	PersonUSCfpbDataRaceDetailsRaceEthiopian                            PersonUSCfpbDataRaceDetailsRace = "ethiopian"
	PersonUSCfpbDataRaceDetailsRaceFilipino                             PersonUSCfpbDataRaceDetailsRace = "filipino"
	PersonUSCfpbDataRaceDetailsRaceGuamanianOrChamorro                  PersonUSCfpbDataRaceDetailsRace = "guamanian_or_chamorro"
	PersonUSCfpbDataRaceDetailsRaceHaitian                              PersonUSCfpbDataRaceDetailsRace = "haitian"
	PersonUSCfpbDataRaceDetailsRaceJamaican                             PersonUSCfpbDataRaceDetailsRace = "jamaican"
	PersonUSCfpbDataRaceDetailsRaceJapanese                             PersonUSCfpbDataRaceDetailsRace = "japanese"
	PersonUSCfpbDataRaceDetailsRaceKorean                               PersonUSCfpbDataRaceDetailsRace = "korean"
	PersonUSCfpbDataRaceDetailsRaceNativeHawaiian                       PersonUSCfpbDataRaceDetailsRace = "native_hawaiian"
	PersonUSCfpbDataRaceDetailsRaceNativeHawaiianOrOtherPacificIslander PersonUSCfpbDataRaceDetailsRace = "native_hawaiian_or_other_pacific_islander"
	PersonUSCfpbDataRaceDetailsRaceNigerian                             PersonUSCfpbDataRaceDetailsRace = "nigerian"
	PersonUSCfpbDataRaceDetailsRaceOtherAsian                           PersonUSCfpbDataRaceDetailsRace = "other_asian"
	PersonUSCfpbDataRaceDetailsRaceOtherBlackOrAfricanAmerican          PersonUSCfpbDataRaceDetailsRace = "other_black_or_african_american"
	PersonUSCfpbDataRaceDetailsRaceOtherPacificIslander                 PersonUSCfpbDataRaceDetailsRace = "other_pacific_islander"
	PersonUSCfpbDataRaceDetailsRacePreferNotToAnswer                    PersonUSCfpbDataRaceDetailsRace = "prefer_not_to_answer"
	PersonUSCfpbDataRaceDetailsRaceSamoan                               PersonUSCfpbDataRaceDetailsRace = "samoan"
	PersonUSCfpbDataRaceDetailsRaceSomali                               PersonUSCfpbDataRaceDetailsRace = "somali"
	PersonUSCfpbDataRaceDetailsRaceVietnamese                           PersonUSCfpbDataRaceDetailsRace = "vietnamese"
	PersonUSCfpbDataRaceDetailsRaceWhite                                PersonUSCfpbDataRaceDetailsRace = "white"
)

// One of `document_corrupt`, `document_country_not_supported`, `document_expired`, `document_failed_copy`, `document_failed_other`, `document_failed_test_mode`, `document_fraudulent`, `document_failed_greyscale`, `document_incomplete`, `document_invalid`, `document_manipulated`, `document_missing_back`, `document_missing_front`, `document_not_readable`, `document_not_uploaded`, `document_photo_mismatch`, `document_too_large`, or `document_type_not_supported`. A machine-readable code specifying the verification state for this document.
type PersonVerificationDocumentDetailsCode string

// List of values that PersonVerificationDocumentDetailsCode can take
const (
	PersonVerificationDocumentDetailsCodeDocumentCorrupt               PersonVerificationDocumentDetailsCode = "document_corrupt"
	PersonVerificationDocumentDetailsCodeDocumentCountryNotSupported   PersonVerificationDocumentDetailsCode = "document_country_not_supported"
	PersonVerificationDocumentDetailsCodeDocumentExpired               PersonVerificationDocumentDetailsCode = "document_expired"
	PersonVerificationDocumentDetailsCodeDocumentFailedCopy            PersonVerificationDocumentDetailsCode = "document_failed_copy"
	PersonVerificationDocumentDetailsCodeDocumentFailedOther           PersonVerificationDocumentDetailsCode = "document_failed_other"
	PersonVerificationDocumentDetailsCodeDocumentFailedTestMode        PersonVerificationDocumentDetailsCode = "document_failed_test_mode"
	PersonVerificationDocumentDetailsCodeDocumentFraudulent            PersonVerificationDocumentDetailsCode = "document_fraudulent"
	PersonVerificationDocumentDetailsCodeDocumentIDTypeNotSupported    PersonVerificationDocumentDetailsCode = "document_id_type_not_supported"
	PersonVerificationDocumentDetailsCodeDocumentIDCountryNotSupported PersonVerificationDocumentDetailsCode = "document_id_country_not_supported"
	PersonVerificationDocumentDetailsCodeDocumentFailedGreyscale       PersonVerificationDocumentDetailsCode = "document_failed_greyscale"
	PersonVerificationDocumentDetailsCodeDocumentIncomplete            PersonVerificationDocumentDetailsCode = "document_incomplete"
	PersonVerificationDocumentDetailsCodeDocumentInvalid               PersonVerificationDocumentDetailsCode = "document_invalid"
	PersonVerificationDocumentDetailsCodeDocumentManipulated           PersonVerificationDocumentDetailsCode = "document_manipulated"
	PersonVerificationDocumentDetailsCodeDocumentMissingBack           PersonVerificationDocumentDetailsCode = "document_missing_back"
	PersonVerificationDocumentDetailsCodeDocumentMissingFront          PersonVerificationDocumentDetailsCode = "document_missing_front"
	PersonVerificationDocumentDetailsCodeDocumentNotReadable           PersonVerificationDocumentDetailsCode = "document_not_readable"
	PersonVerificationDocumentDetailsCodeDocumentNotUploaded           PersonVerificationDocumentDetailsCode = "document_not_uploaded"
	PersonVerificationDocumentDetailsCodeDocumentPhotoMismatch         PersonVerificationDocumentDetailsCode = "document_photo_mismatch"
	PersonVerificationDocumentDetailsCodeDocumentTooLarge              PersonVerificationDocumentDetailsCode = "document_too_large"
	PersonVerificationDocumentDetailsCodeDocumentTypeNotSupported      PersonVerificationDocumentDetailsCode = "document_type_not_supported"
)

// One of `document_address_mismatch`, `document_dob_mismatch`, `document_duplicate_type`, `document_id_number_mismatch`, `document_name_mismatch`, `document_nationality_mismatch`, `failed_keyed_identity`, or `failed_other`. A machine-readable code specifying the verification state for the person.
type PersonVerificationDetailsCode string

// List of values that PersonVerificationDetailsCode can take
const (
	PersonVerificationDetailsCodeFailedKeyedIdentity         PersonVerificationDetailsCode = "failed_keyed_identity"
	PersonVerificationDetailsCodeFailedOther                 PersonVerificationDetailsCode = "failed_other"
	PersonVerificationDetailsCodeScanNameMismatch            PersonVerificationDetailsCode = "scan_name_mismatch"
	PersonVerificationDetailsCodeDocumentAddressMismatch     PersonVerificationDetailsCode = "document_address_mismatch"
	PersonVerificationDetailsCodeDocumentDOBMismatch         PersonVerificationDetailsCode = "document_dob_mismatch"
	PersonVerificationDetailsCodeDocumentDuplicateType       PersonVerificationDetailsCode = "document_duplicate_type"
	PersonVerificationDetailsCodeDocumentIDNumberMismatch    PersonVerificationDetailsCode = "document_id_number_mismatch"
	PersonVerificationDetailsCodeDocumentNameMismatch        PersonVerificationDetailsCode = "document_name_mismatch"
	PersonVerificationDetailsCodeDocumentNationalityMismatch PersonVerificationDetailsCode = "document_nationality_mismatch"
)

// The state of verification for the person. Possible values are `unverified`, `pending`, or `verified`. Please refer [guide](https://docs.stripe.com/connect/handling-api-verification) to handle verification updates.
type PersonVerificationStatus string

// List of values that PersonVerificationStatus can take
const (
	PersonVerificationStatusPending    PersonVerificationStatus = "pending"
	PersonVerificationStatusUnverified PersonVerificationStatus = "unverified"
	PersonVerificationStatusVerified   PersonVerificationStatus = "verified"
)

// Deletes an existing person's relationship to the account's legal entity. Any person with a relationship for an account can be deleted through the API, except if the person is the representative. If your integration is using the executive parameter, you cannot delete the only verified executive on file.
type PersonParams struct {
	Params `form:"*"`
	// The ID of the [account](https://docs.stripe.com/api/accounts) the person is associated with.
	Account *string `form:"-"` // Included in URL
	// Details on the legal guardian's or authorizer's acceptance of the required Stripe agreements.
	AdditionalTOSAcceptances *PersonAdditionalTOSAcceptancesParams `form:"additional_tos_acceptances" json:"additional_tos_acceptances,omitempty"`
	// The person's address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The Kana variation of the person's address (Japan only).
	AddressKana *PersonAddressKanaParams `form:"address_kana" json:"address_kana,omitempty"`
	// The Kanji variation of the person's address (Japan only).
	AddressKanji *PersonAddressKanjiParams `form:"address_kanji" json:"address_kanji,omitempty"`
	// The person's place of birth.
	BirthAddress *AddressParams `form:"birth_address" json:"birth_address,omitempty"`
	// The person's date of birth.
	DOB *PersonDOBParams `form:"dob" json:"dob,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *PersonDocumentsParams `form:"documents" json:"documents,omitempty"`
	// The person's email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The person's first name.
	FirstName *string `form:"first_name" json:"first_name,omitempty"`
	// The Kana variation of the person's first name (Japan only).
	FirstNameKana *string `form:"first_name_kana" json:"first_name_kana,omitempty"`
	// The Kanji variation of the person's first name (Japan only).
	FirstNameKanji *string `form:"first_name_kanji" json:"first_name_kanji,omitempty"`
	// A list of alternate names or aliases that the person is known by.
	FullNameAliases []*string `form:"full_name_aliases" json:"full_name_aliases,omitempty"`
	// The person's gender (International regulations require either "male" or "female").
	Gender *string `form:"gender" json:"gender,omitempty"`
	// The person's ID number, as appropriate for their country. For example, a social security number in the U.S., social insurance number in Canada, etc. Instead of the number itself, you can also provide a [PII token provided by Stripe.js](https://docs.stripe.com/js/tokens/create_token?type=pii).
	//
	// Changing this value for the account's representative requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	IDNumber *string `form:"id_number" json:"id_number,omitempty"`
	// The person's secondary ID number, as appropriate for their country, will be used for enhanced verification checks. In Thailand, this would be the laser code found on the back of an ID card. Instead of the number itself, you can also provide a [PII token provided by Stripe.js](https://docs.stripe.com/js/tokens/create_token?type=pii).
	//
	// Changing this value for the account's representative requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	IDNumberSecondary *string `form:"id_number_secondary" json:"id_number_secondary,omitempty"`
	// The person's last name.
	LastName *string `form:"last_name" json:"last_name,omitempty"`
	// The Kana variation of the person's last name (Japan only).
	LastNameKana *string `form:"last_name_kana" json:"last_name_kana,omitempty"`
	// The Kanji variation of the person's last name (Japan only).
	LastNameKanji *string `form:"last_name_kanji" json:"last_name_kanji,omitempty"`
	// The person's maiden name.
	MaidenName *string `form:"maiden_name" json:"maiden_name,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The country where the person is a national. Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)), or "XX" if unavailable.
	Nationality *string `form:"nationality" json:"nationality,omitempty"`
	// A [person token](https://docs.stripe.com/connect/account-tokens), used to securely provide details to the person.
	PersonToken *string `form:"person_token" json:"person_token,omitempty"`
	// The person's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Indicates if the person or any of their representatives, family members, or other closely related persons, declares that they hold or have held an important public job or function, in any jurisdiction.
	PoliticalExposure *string `form:"political_exposure" json:"political_exposure,omitempty"`
	// The person's registered address.
	RegisteredAddress *AddressParams `form:"registered_address" json:"registered_address,omitempty"`
	// The relationship that this person has with the account's legal entity.
	Relationship *PersonRelationshipParams `form:"relationship" json:"relationship,omitempty"`
	// The credit applicant's self-reported yearly income in minor units.
	SelfReportedIncome *PersonSelfReportedIncomeParams `form:"self_reported_income" json:"self_reported_income,omitempty"`
	// The credit applicant's self-reported monthly housing payment in minor units.
	SelfReportedMonthlyHousingPayment *PersonSelfReportedMonthlyHousingPaymentParams `form:"self_reported_monthly_housing_payment" json:"self_reported_monthly_housing_payment,omitempty"`
	// The last four digits of the person's Social Security number (U.S. only).
	//
	// Changing this value for the account's representative requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	SSNLast4 *string `form:"ssn_last_4" json:"ssn_last_4,omitempty"`
	// Demographic data related to the person.
	USCfpbData *PersonUSCfpbDataParams `form:"us_cfpb_data" json:"us_cfpb_data,omitempty"`
	// The person's verification status.
	Verification *PersonVerificationParams `form:"verification" json:"verification,omitempty"`
	UnsetFields  []PersonParamsUnsetField  `form:"-" json:"-"`
}

// PersonParamsUnsetField is the list of fields that can be cleared/unset on PersonParams.
type PersonParamsUnsetField string

const (
	PersonParamsUnsetFieldDOB             PersonParamsUnsetField = "dob"
	PersonParamsUnsetFieldFullNameAliases PersonParamsUnsetField = "full_name_aliases"
	PersonParamsUnsetFieldMetadata        PersonParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PersonParams) AddUnsetField(field PersonParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PersonParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PersonParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Details on the legal guardian's acceptance of the main Stripe service agreement.
type PersonAdditionalTOSAcceptancesAccountParams struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted the service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent   *string                                                 `form:"user_agent" json:"user_agent,omitempty"`
	UnsetFields []PersonAdditionalTOSAcceptancesAccountParamsUnsetField `form:"-" json:"-"`
}

// PersonAdditionalTOSAcceptancesAccountParamsUnsetField is the list of fields that can be cleared/unset on PersonAdditionalTOSAcceptancesAccountParams.
type PersonAdditionalTOSAcceptancesAccountParamsUnsetField string

const (
	PersonAdditionalTOSAcceptancesAccountParamsUnsetFieldUserAgent PersonAdditionalTOSAcceptancesAccountParamsUnsetField = "user_agent"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PersonAdditionalTOSAcceptancesAccountParams) AddUnsetField(field PersonAdditionalTOSAcceptancesAccountParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details on the legal guardian's or authorizer's acceptance of the required Stripe agreements.
type PersonAdditionalTOSAcceptancesParams struct {
	// Details on the legal guardian's acceptance of the main Stripe service agreement.
	Account *PersonAdditionalTOSAcceptancesAccountParams `form:"account" json:"account,omitempty"`
}

// The Kana variation of the person's address (Japan only).
type PersonAddressKanaParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// The Kanji variation of the person's address (Japan only).
type PersonAddressKanjiParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// The person's date of birth.
type PersonDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// One or more documents that demonstrate proof that this person is authorized to represent the company.
type PersonDocumentsCompanyAuthorizationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents showing the person's passport page with photo and personal data.
type PersonDocumentsPassportParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents showing the person's visa required for living in the country where they are residing.
type PersonDocumentsVisaParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// Documents that may be submitted to satisfy various informational requests.
type PersonDocumentsParams struct {
	// One or more documents that demonstrate proof that this person is authorized to represent the company.
	CompanyAuthorization *PersonDocumentsCompanyAuthorizationParams `form:"company_authorization" json:"company_authorization,omitempty"`
	// One or more documents showing the person's passport page with photo and personal data.
	Passport *PersonDocumentsPassportParams `form:"passport" json:"passport,omitempty"`
	// One or more documents showing the person's visa required for living in the country where they are residing.
	Visa *PersonDocumentsVisaParams `form:"visa" json:"visa,omitempty"`
}

// The relationship that this person has with the account's legal entity.
type PersonRelationshipParams struct {
	// Whether the person is the authorizer of the account's representative.
	Authorizer *bool `form:"authorizer" json:"authorizer,omitempty"`
	// Whether the person is a director of the account's legal entity. Directors are typically members of the governing board of the company, or responsible for ensuring the company meets its regulatory obligations.
	Director *bool `form:"director" json:"director,omitempty"`
	// Whether the person has significant responsibility to control, manage, or direct the organization.
	Executive *bool `form:"executive" json:"executive,omitempty"`
	// Whether the person is the legal guardian of the account's representative.
	LegalGuardian *bool `form:"legal_guardian" json:"legal_guardian,omitempty"`
	// Whether the person is an owner of the account's legal entity.
	Owner *bool `form:"owner" json:"owner,omitempty"`
	// The percent owned by the person of the account's legal entity.
	PercentOwnership *float64 `form:"percent_ownership" json:"percent_ownership,omitempty"`
	// Whether the person is authorized as the primary representative of the account. This is the person nominated by the business to provide information about themselves, and general information about the account. There can only be one representative at any given time. At the time the account is created, this person should be set to the person responsible for opening the account.
	Representative *bool `form:"representative" json:"representative,omitempty"`
	// The person's title (e.g., CEO, Support Engineer).
	Title       *string                              `form:"title" json:"title,omitempty"`
	UnsetFields []PersonRelationshipParamsUnsetField `form:"-" json:"-"`
}

// PersonRelationshipParamsUnsetField is the list of fields that can be cleared/unset on PersonRelationshipParams.
type PersonRelationshipParamsUnsetField string

const (
	PersonRelationshipParamsUnsetFieldPercentOwnership PersonRelationshipParamsUnsetField = "percent_ownership"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PersonRelationshipParams) AddUnsetField(field PersonRelationshipParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The credit applicant's self-reported yearly income in minor units.
type PersonSelfReportedIncomeParams struct {
	// The amount in the minor currency unit (for example, cents for USD).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// The credit applicant's self-reported monthly housing payment in minor units.
type PersonSelfReportedMonthlyHousingPaymentParams struct {
	// The amount in the minor currency unit (for example, cents for USD).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// The persons ethnicity details
type PersonUSCfpbDataEthnicityDetailsParams struct {
	// The persons ethnicity
	Ethnicity []*string `form:"ethnicity" json:"ethnicity,omitempty"`
	// Please specify your origin, when other is selected.
	EthnicityOther *string `form:"ethnicity_other" json:"ethnicity_other,omitempty"`
}

// The persons race details
type PersonUSCfpbDataRaceDetailsParams struct {
	// The persons race.
	Race []*string `form:"race" json:"race,omitempty"`
	// Please specify your race, when other is selected.
	RaceOther *string `form:"race_other" json:"race_other,omitempty"`
}

// Demographic data related to the person.
type PersonUSCfpbDataParams struct {
	// The persons ethnicity details
	EthnicityDetails *PersonUSCfpbDataEthnicityDetailsParams `form:"ethnicity_details" json:"ethnicity_details,omitempty"`
	// The persons race details
	RaceDetails *PersonUSCfpbDataRaceDetailsParams `form:"race_details" json:"race_details,omitempty"`
	// The persons self-identified gender
	SelfIdentifiedGender *string `form:"self_identified_gender" json:"self_identified_gender,omitempty"`
}

// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
type PersonVerificationDocumentParams struct {
	// The back of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// The front of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// The person's verification status.
type PersonVerificationParams struct {
	// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
	AdditionalDocument *PersonVerificationDocumentParams `form:"additional_document" json:"additional_document,omitempty"`
	// An identifying document, either a passport or local ID card.
	Document *PersonVerificationDocumentParams `form:"document" json:"document,omitempty"`
}

// Filters on the list of people returned based on the person's relationship to the account's company.
type PersonListRelationshipParams struct {
	// A filter on the list of people returned based on whether these people are authorizers of the account's representative.
	Authorizer *bool `form:"authorizer" json:"authorizer,omitempty"`
	// A filter on the list of people returned based on whether these people are directors of the account's company.
	Director *bool `form:"director" json:"director,omitempty"`
	// A filter on the list of people returned based on whether these people are executives of the account's company.
	Executive *bool `form:"executive" json:"executive,omitempty"`
	// A filter on the list of people returned based on whether these people are legal guardians of the account's representative.
	LegalGuardian *bool `form:"legal_guardian" json:"legal_guardian,omitempty"`
	// A filter on the list of people returned based on whether these people are owners of the account's company.
	Owner *bool `form:"owner" json:"owner,omitempty"`
	// A filter on the list of people returned based on whether these people are the representative of the account's company.
	Representative *bool `form:"representative" json:"representative,omitempty"`
}

// Returns a list of people associated with the account's legal entity. The people are returned sorted by creation date, with the most recent people appearing first.
type PersonListParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Account *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Filters on the list of people returned based on the person's relationship to the account's company.
	Relationship *PersonListRelationshipParams `form:"relationship" json:"relationship,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PersonListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Deletes an existing person's relationship to the account's legal entity. Any person with a relationship for an account can be deleted through the API, except if the person is the representative. If your integration is using the executive parameter, you cannot delete the only verified executive on file.
type PersonDeleteParams struct {
	Params `form:"*"`
	// The ID of the [account](https://docs.stripe.com/api/accounts) the person is associated with.
	Account *string `form:"-"` // Included in URL
}

// Retrieves an existing person.
type PersonRetrieveParams struct {
	Params `form:"*"`
	// The ID of the [account](https://docs.stripe.com/api/accounts) the person is associated with.
	Account *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *PersonRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Details on the legal guardian's acceptance of the main Stripe service agreement.
type PersonUpdateAdditionalTOSAcceptancesAccountParams struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted the service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent   *string                                                       `form:"user_agent" json:"user_agent,omitempty"`
	UnsetFields []PersonUpdateAdditionalTOSAcceptancesAccountParamsUnsetField `form:"-" json:"-"`
}

// PersonUpdateAdditionalTOSAcceptancesAccountParamsUnsetField is the list of fields that can be cleared/unset on PersonUpdateAdditionalTOSAcceptancesAccountParams.
type PersonUpdateAdditionalTOSAcceptancesAccountParamsUnsetField string

const (
	PersonUpdateAdditionalTOSAcceptancesAccountParamsUnsetFieldUserAgent PersonUpdateAdditionalTOSAcceptancesAccountParamsUnsetField = "user_agent"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PersonUpdateAdditionalTOSAcceptancesAccountParams) AddUnsetField(field PersonUpdateAdditionalTOSAcceptancesAccountParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details on the legal guardian's or authorizer's acceptance of the required Stripe agreements.
type PersonUpdateAdditionalTOSAcceptancesParams struct {
	// Details on the legal guardian's acceptance of the main Stripe service agreement.
	Account *PersonUpdateAdditionalTOSAcceptancesAccountParams `form:"account" json:"account,omitempty"`
}

// The Kana variation of the person's address (Japan only).
type PersonUpdateAddressKanaParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// The Kanji variation of the person's address (Japan only).
type PersonUpdateAddressKanjiParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// The person's date of birth.
type PersonUpdateDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// One or more documents that demonstrate proof that this person is authorized to represent the company.
type PersonUpdateDocumentsCompanyAuthorizationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents showing the person's passport page with photo and personal data.
type PersonUpdateDocumentsPassportParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents showing the person's visa required for living in the country where they are residing.
type PersonUpdateDocumentsVisaParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// Documents that may be submitted to satisfy various informational requests.
type PersonUpdateDocumentsParams struct {
	// One or more documents that demonstrate proof that this person is authorized to represent the company.
	CompanyAuthorization *PersonUpdateDocumentsCompanyAuthorizationParams `form:"company_authorization" json:"company_authorization,omitempty"`
	// One or more documents showing the person's passport page with photo and personal data.
	Passport *PersonUpdateDocumentsPassportParams `form:"passport" json:"passport,omitempty"`
	// One or more documents showing the person's visa required for living in the country where they are residing.
	Visa *PersonUpdateDocumentsVisaParams `form:"visa" json:"visa,omitempty"`
}

// The relationship that this person has with the account's legal entity.
type PersonUpdateRelationshipParams struct {
	// Whether the person is the authorizer of the account's representative.
	Authorizer *bool `form:"authorizer" json:"authorizer,omitempty"`
	// Whether the person is a director of the account's legal entity. Directors are typically members of the governing board of the company, or responsible for ensuring the company meets its regulatory obligations.
	Director *bool `form:"director" json:"director,omitempty"`
	// Whether the person has significant responsibility to control, manage, or direct the organization.
	Executive *bool `form:"executive" json:"executive,omitempty"`
	// Whether the person is the legal guardian of the account's representative.
	LegalGuardian *bool `form:"legal_guardian" json:"legal_guardian,omitempty"`
	// Whether the person is an owner of the account's legal entity.
	Owner *bool `form:"owner" json:"owner,omitempty"`
	// The percent owned by the person of the account's legal entity.
	PercentOwnership *float64 `form:"percent_ownership" json:"percent_ownership,omitempty"`
	// Whether the person is authorized as the primary representative of the account. This is the person nominated by the business to provide information about themselves, and general information about the account. There can only be one representative at any given time. At the time the account is created, this person should be set to the person responsible for opening the account.
	Representative *bool `form:"representative" json:"representative,omitempty"`
	// The person's title (e.g., CEO, Support Engineer).
	Title       *string                                    `form:"title" json:"title,omitempty"`
	UnsetFields []PersonUpdateRelationshipParamsUnsetField `form:"-" json:"-"`
}

// PersonUpdateRelationshipParamsUnsetField is the list of fields that can be cleared/unset on PersonUpdateRelationshipParams.
type PersonUpdateRelationshipParamsUnsetField string

const (
	PersonUpdateRelationshipParamsUnsetFieldPercentOwnership PersonUpdateRelationshipParamsUnsetField = "percent_ownership"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PersonUpdateRelationshipParams) AddUnsetField(field PersonUpdateRelationshipParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The credit applicant's self-reported yearly income in minor units.
type PersonUpdateSelfReportedIncomeParams struct {
	// The amount in the minor currency unit (for example, cents for USD).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// The credit applicant's self-reported monthly housing payment in minor units.
type PersonUpdateSelfReportedMonthlyHousingPaymentParams struct {
	// The amount in the minor currency unit (for example, cents for USD).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// The persons ethnicity details
type PersonUpdateUSCfpbDataEthnicityDetailsParams struct {
	// The persons ethnicity
	Ethnicity []*string `form:"ethnicity" json:"ethnicity,omitempty"`
	// Please specify your origin, when other is selected.
	EthnicityOther *string `form:"ethnicity_other" json:"ethnicity_other,omitempty"`
}

// The persons race details
type PersonUpdateUSCfpbDataRaceDetailsParams struct {
	// The persons race.
	Race []*string `form:"race" json:"race,omitempty"`
	// Please specify your race, when other is selected.
	RaceOther *string `form:"race_other" json:"race_other,omitempty"`
}

// Demographic data related to the person.
type PersonUpdateUSCfpbDataParams struct {
	// The persons ethnicity details
	EthnicityDetails *PersonUpdateUSCfpbDataEthnicityDetailsParams `form:"ethnicity_details" json:"ethnicity_details,omitempty"`
	// The persons race details
	RaceDetails *PersonUpdateUSCfpbDataRaceDetailsParams `form:"race_details" json:"race_details,omitempty"`
	// The persons self-identified gender
	SelfIdentifiedGender *string `form:"self_identified_gender" json:"self_identified_gender,omitempty"`
}

// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
type PersonUpdateVerificationAdditionalDocumentParams struct {
	// The back of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// The front of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// An identifying document, either a passport or local ID card.
type PersonUpdateVerificationDocumentParams struct {
	// The back of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// The front of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// The person's verification status.
type PersonUpdateVerificationParams struct {
	// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
	AdditionalDocument *PersonUpdateVerificationAdditionalDocumentParams `form:"additional_document" json:"additional_document,omitempty"`
	// An identifying document, either a passport or local ID card.
	Document *PersonUpdateVerificationDocumentParams `form:"document" json:"document,omitempty"`
}

// Updates an existing person.
type PersonUpdateParams struct {
	Params `form:"*"`
	// Unique identifier for the object.
	Account *string `form:"-"` // Included in URL
	// Details on the legal guardian's or authorizer's acceptance of the required Stripe agreements.
	AdditionalTOSAcceptances *PersonUpdateAdditionalTOSAcceptancesParams `form:"additional_tos_acceptances" json:"additional_tos_acceptances,omitempty"`
	// The person's address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The Kana variation of the person's address (Japan only).
	AddressKana *PersonUpdateAddressKanaParams `form:"address_kana" json:"address_kana,omitempty"`
	// The Kanji variation of the person's address (Japan only).
	AddressKanji *PersonUpdateAddressKanjiParams `form:"address_kanji" json:"address_kanji,omitempty"`
	// The person's place of birth.
	BirthAddress *AddressParams `form:"birth_address" json:"birth_address,omitempty"`
	// The person's date of birth.
	DOB *PersonUpdateDOBParams `form:"dob" json:"dob,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *PersonUpdateDocumentsParams `form:"documents" json:"documents,omitempty"`
	// The person's email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The person's first name.
	FirstName *string `form:"first_name" json:"first_name,omitempty"`
	// The Kana variation of the person's first name (Japan only).
	FirstNameKana *string `form:"first_name_kana" json:"first_name_kana,omitempty"`
	// The Kanji variation of the person's first name (Japan only).
	FirstNameKanji *string `form:"first_name_kanji" json:"first_name_kanji,omitempty"`
	// A list of alternate names or aliases that the person is known by.
	FullNameAliases []*string `form:"full_name_aliases" json:"full_name_aliases,omitempty"`
	// The person's gender (International regulations require either "male" or "female").
	Gender *string `form:"gender" json:"gender,omitempty"`
	// The person's ID number, as appropriate for their country. For example, a social security number in the U.S., social insurance number in Canada, etc. Instead of the number itself, you can also provide a [PII token provided by Stripe.js](https://docs.stripe.com/js/tokens/create_token?type=pii).
	//
	// Changing this value for the account's representative requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	IDNumber *string `form:"id_number" json:"id_number,omitempty"`
	// The person's secondary ID number, as appropriate for their country, will be used for enhanced verification checks. In Thailand, this would be the laser code found on the back of an ID card. Instead of the number itself, you can also provide a [PII token provided by Stripe.js](https://docs.stripe.com/js/tokens/create_token?type=pii).
	//
	// Changing this value for the account's representative requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	IDNumberSecondary *string `form:"id_number_secondary" json:"id_number_secondary,omitempty"`
	// The person's last name.
	LastName *string `form:"last_name" json:"last_name,omitempty"`
	// The Kana variation of the person's last name (Japan only).
	LastNameKana *string `form:"last_name_kana" json:"last_name_kana,omitempty"`
	// The Kanji variation of the person's last name (Japan only).
	LastNameKanji *string `form:"last_name_kanji" json:"last_name_kanji,omitempty"`
	// The person's maiden name.
	MaidenName *string `form:"maiden_name" json:"maiden_name,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The country where the person is a national. Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)), or "XX" if unavailable.
	Nationality *string `form:"nationality" json:"nationality,omitempty"`
	// A [person token](https://docs.stripe.com/connect/account-tokens), used to securely provide details to the person.
	PersonToken *string `form:"person_token" json:"person_token,omitempty"`
	// The person's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Indicates if the person or any of their representatives, family members, or other closely related persons, declares that they hold or have held an important public job or function, in any jurisdiction.
	PoliticalExposure *string `form:"political_exposure" json:"political_exposure,omitempty"`
	// The person's registered address.
	RegisteredAddress *AddressParams `form:"registered_address" json:"registered_address,omitempty"`
	// The relationship that this person has with the account's legal entity.
	Relationship *PersonUpdateRelationshipParams `form:"relationship" json:"relationship,omitempty"`
	// The credit applicant's self-reported yearly income in minor units.
	SelfReportedIncome *PersonUpdateSelfReportedIncomeParams `form:"self_reported_income" json:"self_reported_income,omitempty"`
	// The credit applicant's self-reported monthly housing payment in minor units.
	SelfReportedMonthlyHousingPayment *PersonUpdateSelfReportedMonthlyHousingPaymentParams `form:"self_reported_monthly_housing_payment" json:"self_reported_monthly_housing_payment,omitempty"`
	// The last four digits of the person's Social Security number (U.S. only).
	//
	// Changing this value for the account's representative requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	SSNLast4 *string `form:"ssn_last_4" json:"ssn_last_4,omitempty"`
	// Demographic data related to the person.
	USCfpbData *PersonUpdateUSCfpbDataParams `form:"us_cfpb_data" json:"us_cfpb_data,omitempty"`
	// The person's verification status.
	Verification *PersonUpdateVerificationParams `form:"verification" json:"verification,omitempty"`
	UnsetFields  []PersonUpdateParamsUnsetField  `form:"-" json:"-"`
}

// PersonUpdateParamsUnsetField is the list of fields that can be cleared/unset on PersonUpdateParams.
type PersonUpdateParamsUnsetField string

const (
	PersonUpdateParamsUnsetFieldDOB             PersonUpdateParamsUnsetField = "dob"
	PersonUpdateParamsUnsetFieldFullNameAliases PersonUpdateParamsUnsetField = "full_name_aliases"
	PersonUpdateParamsUnsetFieldMetadata        PersonUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PersonUpdateParams) AddUnsetField(field PersonUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PersonUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PersonUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Details on the legal guardian's acceptance of the main Stripe service agreement.
type PersonCreateAdditionalTOSAcceptancesAccountParams struct {
	// The Unix timestamp marking when the account representative accepted the service agreement.
	Date *int64 `form:"date" json:"date,omitempty"`
	// The IP address from which the account representative accepted the service agreement.
	IP *string `form:"ip" json:"ip,omitempty"`
	// The user agent of the browser from which the account representative accepted the service agreement.
	UserAgent   *string                                                       `form:"user_agent" json:"user_agent,omitempty"`
	UnsetFields []PersonCreateAdditionalTOSAcceptancesAccountParamsUnsetField `form:"-" json:"-"`
}

// PersonCreateAdditionalTOSAcceptancesAccountParamsUnsetField is the list of fields that can be cleared/unset on PersonCreateAdditionalTOSAcceptancesAccountParams.
type PersonCreateAdditionalTOSAcceptancesAccountParamsUnsetField string

const (
	PersonCreateAdditionalTOSAcceptancesAccountParamsUnsetFieldUserAgent PersonCreateAdditionalTOSAcceptancesAccountParamsUnsetField = "user_agent"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PersonCreateAdditionalTOSAcceptancesAccountParams) AddUnsetField(field PersonCreateAdditionalTOSAcceptancesAccountParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Details on the legal guardian's or authorizer's acceptance of the required Stripe agreements.
type PersonCreateAdditionalTOSAcceptancesParams struct {
	// Details on the legal guardian's acceptance of the main Stripe service agreement.
	Account *PersonCreateAdditionalTOSAcceptancesAccountParams `form:"account" json:"account,omitempty"`
}

// The Kana variation of the person's address (Japan only).
type PersonCreateAddressKanaParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// The Kanji variation of the person's address (Japan only).
type PersonCreateAddressKanjiParams struct {
	// City or ward.
	City *string `form:"city" json:"city,omitempty"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// Block or building number.
	Line1 *string `form:"line1" json:"line1,omitempty"`
	// Building details.
	Line2 *string `form:"line2" json:"line2,omitempty"`
	// Postal code.
	PostalCode *string `form:"postal_code" json:"postal_code,omitempty"`
	// Prefecture.
	State *string `form:"state" json:"state,omitempty"`
	// Town or cho-me.
	Town *string `form:"town" json:"town,omitempty"`
}

// The person's date of birth.
type PersonCreateDOBParams struct {
	// The day of birth, between 1 and 31.
	Day *int64 `form:"day" json:"day"`
	// The month of birth, between 1 and 12.
	Month *int64 `form:"month" json:"month"`
	// The four-digit year of birth.
	Year *int64 `form:"year" json:"year"`
}

// One or more documents that demonstrate proof that this person is authorized to represent the company.
type PersonCreateDocumentsCompanyAuthorizationParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents showing the person's passport page with photo and personal data.
type PersonCreateDocumentsPassportParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// One or more documents showing the person's visa required for living in the country where they are residing.
type PersonCreateDocumentsVisaParams struct {
	// One or more document ids returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `account_requirement`.
	Files []*string `form:"files" json:"files,omitempty"`
}

// Documents that may be submitted to satisfy various informational requests.
type PersonCreateDocumentsParams struct {
	// One or more documents that demonstrate proof that this person is authorized to represent the company.
	CompanyAuthorization *PersonCreateDocumentsCompanyAuthorizationParams `form:"company_authorization" json:"company_authorization,omitempty"`
	// One or more documents showing the person's passport page with photo and personal data.
	Passport *PersonCreateDocumentsPassportParams `form:"passport" json:"passport,omitempty"`
	// One or more documents showing the person's visa required for living in the country where they are residing.
	Visa *PersonCreateDocumentsVisaParams `form:"visa" json:"visa,omitempty"`
}

// The relationship that this person has with the account's legal entity.
type PersonCreateRelationshipParams struct {
	// Whether the person is the authorizer of the account's representative.
	Authorizer *bool `form:"authorizer" json:"authorizer,omitempty"`
	// Whether the person is a director of the account's legal entity. Directors are typically members of the governing board of the company, or responsible for ensuring the company meets its regulatory obligations.
	Director *bool `form:"director" json:"director,omitempty"`
	// Whether the person has significant responsibility to control, manage, or direct the organization.
	Executive *bool `form:"executive" json:"executive,omitempty"`
	// Whether the person is the legal guardian of the account's representative.
	LegalGuardian *bool `form:"legal_guardian" json:"legal_guardian,omitempty"`
	// Whether the person is an owner of the account's legal entity.
	Owner *bool `form:"owner" json:"owner,omitempty"`
	// The percent owned by the person of the account's legal entity.
	PercentOwnership *float64 `form:"percent_ownership" json:"percent_ownership,omitempty"`
	// Whether the person is authorized as the primary representative of the account. This is the person nominated by the business to provide information about themselves, and general information about the account. There can only be one representative at any given time. At the time the account is created, this person should be set to the person responsible for opening the account.
	Representative *bool `form:"representative" json:"representative,omitempty"`
	// The person's title (e.g., CEO, Support Engineer).
	Title       *string                                    `form:"title" json:"title,omitempty"`
	UnsetFields []PersonCreateRelationshipParamsUnsetField `form:"-" json:"-"`
}

// PersonCreateRelationshipParamsUnsetField is the list of fields that can be cleared/unset on PersonCreateRelationshipParams.
type PersonCreateRelationshipParamsUnsetField string

const (
	PersonCreateRelationshipParamsUnsetFieldPercentOwnership PersonCreateRelationshipParamsUnsetField = "percent_ownership"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PersonCreateRelationshipParams) AddUnsetField(field PersonCreateRelationshipParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The credit applicant's self-reported yearly income in minor units.
type PersonCreateSelfReportedIncomeParams struct {
	// The amount in the minor currency unit (for example, cents for USD).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// The credit applicant's self-reported monthly housing payment in minor units.
type PersonCreateSelfReportedMonthlyHousingPaymentParams struct {
	// The amount in the minor currency unit (for example, cents for USD).
	Amount *int64 `form:"amount" json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
}

// The persons ethnicity details
type PersonCreateUSCfpbDataEthnicityDetailsParams struct {
	// The persons ethnicity
	Ethnicity []*string `form:"ethnicity" json:"ethnicity,omitempty"`
	// Please specify your origin, when other is selected.
	EthnicityOther *string `form:"ethnicity_other" json:"ethnicity_other,omitempty"`
}

// The persons race details
type PersonCreateUSCfpbDataRaceDetailsParams struct {
	// The persons race.
	Race []*string `form:"race" json:"race,omitempty"`
	// Please specify your race, when other is selected.
	RaceOther *string `form:"race_other" json:"race_other,omitempty"`
}

// Demographic data related to the person.
type PersonCreateUSCfpbDataParams struct {
	// The persons ethnicity details
	EthnicityDetails *PersonCreateUSCfpbDataEthnicityDetailsParams `form:"ethnicity_details" json:"ethnicity_details,omitempty"`
	// The persons race details
	RaceDetails *PersonCreateUSCfpbDataRaceDetailsParams `form:"race_details" json:"race_details,omitempty"`
	// The persons self-identified gender
	SelfIdentifiedGender *string `form:"self_identified_gender" json:"self_identified_gender,omitempty"`
}

// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
type PersonCreateVerificationAdditionalDocumentParams struct {
	// The back of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// The front of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// An identifying document, either a passport or local ID card.
type PersonCreateVerificationDocumentParams struct {
	// The back of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Back *string `form:"back" json:"back,omitempty"`
	// The front of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`. The uploaded file needs to be a color image (smaller than 8,000px by 8,000px), in JPG, PNG, or PDF format, and less than 10 MB in size.
	Front *string `form:"front" json:"front,omitempty"`
}

// The person's verification status.
type PersonCreateVerificationParams struct {
	// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
	AdditionalDocument *PersonCreateVerificationAdditionalDocumentParams `form:"additional_document" json:"additional_document,omitempty"`
	// An identifying document, either a passport or local ID card.
	Document *PersonCreateVerificationDocumentParams `form:"document" json:"document,omitempty"`
}

// Creates a new person.
type PersonCreateParams struct {
	Params `form:"*"`
	// Unique identifier for the object.
	Account *string `form:"-"` // Included in URL
	// Details on the legal guardian's or authorizer's acceptance of the required Stripe agreements.
	AdditionalTOSAcceptances *PersonCreateAdditionalTOSAcceptancesParams `form:"additional_tos_acceptances" json:"additional_tos_acceptances,omitempty"`
	// The person's address.
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// The Kana variation of the person's address (Japan only).
	AddressKana *PersonCreateAddressKanaParams `form:"address_kana" json:"address_kana,omitempty"`
	// The Kanji variation of the person's address (Japan only).
	AddressKanji *PersonCreateAddressKanjiParams `form:"address_kanji" json:"address_kanji,omitempty"`
	// The person's place of birth.
	BirthAddress *AddressParams `form:"birth_address" json:"birth_address,omitempty"`
	// The person's date of birth.
	DOB *PersonCreateDOBParams `form:"dob" json:"dob,omitempty"`
	// Documents that may be submitted to satisfy various informational requests.
	Documents *PersonCreateDocumentsParams `form:"documents" json:"documents,omitempty"`
	// The person's email address.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The person's first name.
	FirstName *string `form:"first_name" json:"first_name,omitempty"`
	// The Kana variation of the person's first name (Japan only).
	FirstNameKana *string `form:"first_name_kana" json:"first_name_kana,omitempty"`
	// The Kanji variation of the person's first name (Japan only).
	FirstNameKanji *string `form:"first_name_kanji" json:"first_name_kanji,omitempty"`
	// A list of alternate names or aliases that the person is known by.
	FullNameAliases []*string `form:"full_name_aliases" json:"full_name_aliases,omitempty"`
	// The person's gender (International regulations require either "male" or "female").
	Gender *string `form:"gender" json:"gender,omitempty"`
	// The person's ID number, as appropriate for their country. For example, a social security number in the U.S., social insurance number in Canada, etc. Instead of the number itself, you can also provide a [PII token provided by Stripe.js](https://docs.stripe.com/js/tokens/create_token?type=pii).
	//
	// Changing this value for the account's representative requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	IDNumber *string `form:"id_number" json:"id_number,omitempty"`
	// The person's secondary ID number, as appropriate for their country, will be used for enhanced verification checks. In Thailand, this would be the laser code found on the back of an ID card. Instead of the number itself, you can also provide a [PII token provided by Stripe.js](https://docs.stripe.com/js/tokens/create_token?type=pii).
	//
	// Changing this value for the account's representative requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	IDNumberSecondary *string `form:"id_number_secondary" json:"id_number_secondary,omitempty"`
	// The person's last name.
	LastName *string `form:"last_name" json:"last_name,omitempty"`
	// The Kana variation of the person's last name (Japan only).
	LastNameKana *string `form:"last_name_kana" json:"last_name_kana,omitempty"`
	// The Kanji variation of the person's last name (Japan only).
	LastNameKanji *string `form:"last_name_kanji" json:"last_name_kanji,omitempty"`
	// The person's maiden name.
	MaidenName *string `form:"maiden_name" json:"maiden_name,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The country where the person is a national. Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)), or "XX" if unavailable.
	Nationality *string `form:"nationality" json:"nationality,omitempty"`
	// A [person token](https://docs.stripe.com/connect/account-tokens), used to securely provide details to the person.
	PersonToken *string `form:"person_token" json:"person_token,omitempty"`
	// The person's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Indicates if the person or any of their representatives, family members, or other closely related persons, declares that they hold or have held an important public job or function, in any jurisdiction.
	PoliticalExposure *string `form:"political_exposure" json:"political_exposure,omitempty"`
	// The person's registered address.
	RegisteredAddress *AddressParams `form:"registered_address" json:"registered_address,omitempty"`
	// The relationship that this person has with the account's legal entity.
	Relationship *PersonCreateRelationshipParams `form:"relationship" json:"relationship,omitempty"`
	// The credit applicant's self-reported yearly income in minor units.
	SelfReportedIncome *PersonCreateSelfReportedIncomeParams `form:"self_reported_income" json:"self_reported_income,omitempty"`
	// The credit applicant's self-reported monthly housing payment in minor units.
	SelfReportedMonthlyHousingPayment *PersonCreateSelfReportedMonthlyHousingPaymentParams `form:"self_reported_monthly_housing_payment" json:"self_reported_monthly_housing_payment,omitempty"`
	// The last four digits of the person's Social Security number (U.S. only).
	//
	// Changing this value for the account's representative requires that the account re-accept the [terms of service](https://docs.stripe.com/api/accounts/object#account_object-tos_acceptance).
	SSNLast4 *string `form:"ssn_last_4" json:"ssn_last_4,omitempty"`
	// Demographic data related to the person.
	USCfpbData *PersonCreateUSCfpbDataParams `form:"us_cfpb_data" json:"us_cfpb_data,omitempty"`
	// The person's verification status.
	Verification *PersonCreateVerificationParams `form:"verification" json:"verification,omitempty"`
	UnsetFields  []PersonCreateParamsUnsetField  `form:"-" json:"-"`
}

// PersonCreateParamsUnsetField is the list of fields that can be cleared/unset on PersonCreateParams.
type PersonCreateParamsUnsetField string

const (
	PersonCreateParamsUnsetFieldDOB             PersonCreateParamsUnsetField = "dob"
	PersonCreateParamsUnsetFieldFullNameAliases PersonCreateParamsUnsetField = "full_name_aliases"
	PersonCreateParamsUnsetFieldMetadata        PersonCreateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *PersonCreateParams) AddUnsetField(field PersonCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *PersonCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *PersonCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Details on the legal guardian's acceptance of the main Stripe service agreement.
type PersonAdditionalTOSAcceptancesAccount struct {
	// The Unix timestamp marking when the legal guardian accepted the service agreement.
	Date int64 `json:"date"`
	// The IP address from which the legal guardian accepted the service agreement.
	IP string `json:"ip"`
	// The user agent of the browser from which the legal guardian accepted the service agreement.
	UserAgent string `json:"user_agent"`
}
type PersonAdditionalTOSAcceptances struct {
	// Details on the legal guardian's acceptance of the main Stripe service agreement.
	Account *PersonAdditionalTOSAcceptancesAccount `json:"account"`
}

// The Kana variation of the person's address (Japan only).
type PersonAddressKana struct {
	// City/Ward.
	City string `json:"city"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country string `json:"country"`
	// Block/Building number.
	Line1 string `json:"line1"`
	// Building details.
	Line2 string `json:"line2"`
	// ZIP or postal code.
	PostalCode string `json:"postal_code"`
	// Prefecture.
	State string `json:"state"`
	// Town/cho-me.
	Town string `json:"town"`
}

// The Kanji variation of the person's address (Japan only).
type PersonAddressKanji struct {
	// City/Ward.
	City string `json:"city"`
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country string `json:"country"`
	// Block/Building number.
	Line1 string `json:"line1"`
	// Building details.
	Line2 string `json:"line2"`
	// ZIP or postal code.
	PostalCode string `json:"postal_code"`
	// Prefecture.
	State string `json:"state"`
	// Town/cho-me.
	Town string `json:"town"`
}
type PersonDOB struct {
	// The day of birth, between 1 and 31.
	Day int64 `json:"day"`
	// The month of birth, between 1 and 12.
	Month int64 `json:"month"`
	// The four-digit year of birth.
	Year int64 `json:"year"`
}

// Fields that are due and can be resolved by providing the corresponding alternative fields instead. Many alternatives can list the same `original_fields_due`, and any of these alternatives can serve as a pathway for attempting to resolve the fields again. Re-providing `original_fields_due` also serves as a pathway for attempting to resolve the fields again.
type PersonFutureRequirementsAlternative struct {
	// Fields that can be provided to resolve all fields in `original_fields_due`.
	AlternativeFieldsDue []string `json:"alternative_fields_due"`
	// Fields that are due and can be resolved by providing all fields in `alternative_fields_due`.
	OriginalFieldsDue []string `json:"original_fields_due"`
}
type PersonFutureRequirementsErrorDetails struct {
	// The rejection code as received from our payment method partner.
	PartnerRejectionCode string `json:"partner_rejection_code,omitempty"`
}

// Fields that are `currently_due` and need to be collected again because validation or verification failed.
type PersonFutureRequirementsError struct {
	// The code for the type of error.
	Code    string                                `json:"code"`
	Details *PersonFutureRequirementsErrorDetails `json:"details,omitempty"`
	// An informative message that indicates the error type and provides additional details about the error.
	Reason string `json:"reason"`
	// The specific user onboarding requirement field (in the requirements hash) that needs to be resolved.
	Requirement string `json:"requirement"`
}

// Information about the [upcoming new requirements for this person](https://docs.stripe.com/connect/custom-accounts/future-requirements), including what information needs to be collected, and by when.
type PersonFutureRequirements struct {
	// Fields that are due and can be resolved by providing the corresponding alternative fields instead. Many alternatives can list the same `original_fields_due`, and any of these alternatives can serve as a pathway for attempting to resolve the fields again. Re-providing `original_fields_due` also serves as a pathway for attempting to resolve the fields again.
	Alternatives []*PersonFutureRequirementsAlternative `json:"alternatives"`
	// Fields that need to be resolved to keep the person's account enabled. If not resolved by the account's `future_requirements[current_deadline]`, these fields will transition to the main `requirements` hash, and may immediately become `past_due`, but the account may also be given a grace period depending on the account's enablement state prior to transition.
	CurrentlyDue []string `json:"currently_due"`
	// Fields that are `currently_due` and need to be collected again because validation or verification failed.
	Errors []*PersonFutureRequirementsError `json:"errors"`
	// Fields you must collect when all thresholds are reached. As they become required, they appear in `currently_due` as well, and the account's `future_requirements[current_deadline]` becomes set.
	EventuallyDue []string `json:"eventually_due"`
	// Fields that haven't been resolved by the account's `requirements.current_deadline`. These fields need to be resolved to enable the person's account. `future_requirements.past_due` is a subset of `requirements.past_due`.
	PastDue []string `json:"past_due"`
	// Fields that are being reviewed, or might become required depending on the results of a review. If the review fails, these fields can move to `eventually_due`, `currently_due`, `past_due` or `alternatives`. Fields might appear in `eventually_due`, `currently_due`, `past_due` or `alternatives` and in `pending_verification` if one verification fails but another is still pending.
	PendingVerification []string `json:"pending_verification"`
}
type PersonRelationship struct {
	// Whether the person is the authorizer of the account's representative.
	Authorizer bool `json:"authorizer"`
	// Whether the person is a director of the account's legal entity. Directors are typically members of the governing board of the company, or responsible for ensuring the company meets its regulatory obligations.
	Director bool `json:"director"`
	// Whether the person has significant responsibility to control, manage, or direct the organization.
	Executive bool `json:"executive"`
	// Whether the person is the legal guardian of the account's representative.
	LegalGuardian bool `json:"legal_guardian"`
	// Whether the person is an owner of the account's legal entity.
	Owner bool `json:"owner"`
	// The percent owned by the person of the account's legal entity.
	PercentOwnership float64 `json:"percent_ownership"`
	// Whether the person is authorized as the primary representative of the account. This is the person nominated by the business to provide information about themselves, and general information about the account. There can only be one representative at any given time. At the time the account is created, this person should be set to the person responsible for opening the account.
	Representative bool `json:"representative"`
	// The person's title (e.g., CEO, Support Engineer).
	Title string `json:"title"`
}

// Fields that are due and can be resolved by providing the corresponding alternative fields instead. Many alternatives can list the same `original_fields_due`, and any of these alternatives can serve as a pathway for attempting to resolve the fields again. Re-providing `original_fields_due` also serves as a pathway for attempting to resolve the fields again.
type PersonRequirementsAlternative struct {
	// Fields that can be provided to resolve all fields in `original_fields_due`.
	AlternativeFieldsDue []string `json:"alternative_fields_due"`
	// Fields that are due and can be resolved by providing all fields in `alternative_fields_due`.
	OriginalFieldsDue []string `json:"original_fields_due"`
}

// Information about the requirements for this person, including what information needs to be collected, and by when.
type PersonRequirements struct {
	// Fields that are due and can be resolved by providing the corresponding alternative fields instead. Many alternatives can list the same `original_fields_due`, and any of these alternatives can serve as a pathway for attempting to resolve the fields again. Re-providing `original_fields_due` also serves as a pathway for attempting to resolve the fields again.
	Alternatives []*PersonRequirementsAlternative `json:"alternatives"`
	// Fields that need to be resolved to keep the person's account enabled. If not resolved by the account's `current_deadline`, these fields will appear in `past_due` as well, and the account is disabled.
	CurrentlyDue []string `json:"currently_due"`
	// Fields that are `currently_due` and need to be collected again because validation or verification failed.
	Errors []*AccountRequirementsError `json:"errors"`
	// Fields you must collect when all thresholds are reached. As they become required, they appear in `currently_due` as well, and the account's `current_deadline` becomes set.
	EventuallyDue []string `json:"eventually_due"`
	// Fields that haven't been resolved by `current_deadline`. These fields need to be resolved to enable the person's account.
	PastDue []string `json:"past_due"`
	// Fields that are being reviewed, or might become required depending on the results of a review. If the review fails, these fields can move to `eventually_due`, `currently_due`, `past_due` or `alternatives`. Fields might appear in `eventually_due`, `currently_due`, `past_due` or `alternatives` and in `pending_verification` if one verification fails but another is still pending.
	PendingVerification []string `json:"pending_verification"`
}
type PersonSelfReportedIncome struct {
	// The amount in the minor currency unit (for example, cents for USD).
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
}
type PersonSelfReportedMonthlyHousingPayment struct {
	// The amount in the minor currency unit (for example, cents for USD).
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
}

// The persons ethnicity details
type PersonUSCfpbDataEthnicityDetails struct {
	// The persons ethnicity
	Ethnicity []PersonUSCfpbDataEthnicityDetailsEthnicity `json:"ethnicity"`
	// Please specify your origin, when other is selected.
	EthnicityOther string `json:"ethnicity_other"`
}

// The persons race details
type PersonUSCfpbDataRaceDetails struct {
	// The persons race.
	Race []PersonUSCfpbDataRaceDetailsRace `json:"race"`
	// Please specify your race, when other is selected.
	RaceOther string `json:"race_other"`
}

// Demographic data related to the person.
type PersonUSCfpbData struct {
	// The persons ethnicity details
	EthnicityDetails *PersonUSCfpbDataEthnicityDetails `json:"ethnicity_details"`
	// The persons race details
	RaceDetails *PersonUSCfpbDataRaceDetails `json:"race_details"`
	// The persons self-identified gender
	SelfIdentifiedGender string `json:"self_identified_gender"`
}

// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
type PersonVerificationDocument struct {
	// The back of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`.
	Back *File `json:"back"`
	// A user-displayable string describing the verification state of this document. For example, if a document is uploaded and the picture is too fuzzy, this may say "Identity document is too unclear to read".
	Details string `json:"details"`
	// One of `document_corrupt`, `document_country_not_supported`, `document_expired`, `document_failed_copy`, `document_failed_other`, `document_failed_test_mode`, `document_fraudulent`, `document_failed_greyscale`, `document_incomplete`, `document_invalid`, `document_manipulated`, `document_missing_back`, `document_missing_front`, `document_not_readable`, `document_not_uploaded`, `document_photo_mismatch`, `document_too_large`, or `document_type_not_supported`. A machine-readable code specifying the verification state for this document.
	DetailsCode PersonVerificationDocumentDetailsCode `json:"details_code"`
	// The front of an ID returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `identity_document`.
	Front *File `json:"front"`
}
type PersonVerification struct {
	// A document showing address, either a passport, local ID card, or utility bill from a well-known utility company.
	AdditionalDocument *PersonVerificationDocument `json:"additional_document,omitempty"`
	// A user-displayable string describing the verification state for the person. For example, this may say "Provided identity information could not be verified".
	Details string `json:"details,omitempty"`
	// One of `document_address_mismatch`, `document_dob_mismatch`, `document_duplicate_type`, `document_id_number_mismatch`, `document_name_mismatch`, `document_nationality_mismatch`, `failed_keyed_identity`, or `failed_other`. A machine-readable code specifying the verification state for the person.
	DetailsCode PersonVerificationDetailsCode `json:"details_code,omitempty"`
	Document    *PersonVerificationDocument   `json:"document,omitempty"`
	// The state of verification for the person. Possible values are `unverified`, `pending`, or `verified`. Please refer [guide](https://docs.stripe.com/connect/handling-api-verification) to handle verification updates.
	Status PersonVerificationStatus `json:"status"`
}

// This is an object representing a person associated with a Stripe account.
//
// A platform can only access a subset of data in a person for an account where [account.controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`, which includes Standard and Express accounts, after creating an Account Link or Account Session to start Connect onboarding.
//
// See the [Standard onboarding](https://docs.stripe.com/connect/standard-accounts) or [Express onboarding](https://docs.stripe.com/connect/express-accounts) documentation for information about prefilling information and account onboarding steps. Learn more about [handling identity verification with the API](https://docs.stripe.com/connect/handling-api-verification#person-information).
type Person struct {
	APIResource
	// The account the person is associated with.
	Account                  string                          `json:"account,omitempty"`
	AdditionalTOSAcceptances *PersonAdditionalTOSAcceptances `json:"additional_tos_acceptances,omitempty"`
	Address                  *Address                        `json:"address,omitempty"`
	// The Kana variation of the person's address (Japan only).
	AddressKana *PersonAddressKana `json:"address_kana,omitempty"`
	// The Kanji variation of the person's address (Japan only).
	AddressKanji *PersonAddressKanji `json:"address_kanji,omitempty"`
	BirthAddress *Address            `json:"birth_address,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64      `json:"created"`
	Deleted bool       `json:"deleted,omitempty"`
	DOB     *PersonDOB `json:"dob,omitempty"`
	// The person's email address. Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	Email string `json:"email,omitempty"`
	// The person's first name. Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	FirstName string `json:"first_name,omitempty"`
	// The Kana variation of the person's first name (Japan only). Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	FirstNameKana string `json:"first_name_kana,omitempty"`
	// The Kanji variation of the person's first name (Japan only). Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	FirstNameKanji string `json:"first_name_kanji,omitempty"`
	// A list of alternate names or aliases that the person is known by. Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	FullNameAliases []string `json:"full_name_aliases,omitempty"`
	// Information about the [upcoming new requirements for this person](https://docs.stripe.com/connect/custom-accounts/future-requirements), including what information needs to be collected, and by when.
	FutureRequirements *PersonFutureRequirements `json:"future_requirements,omitempty"`
	// The person's gender.
	Gender string `json:"gender,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Whether the person's `id_number` was provided. True if either the full ID number was provided or if only the required part of the ID number was provided (ex. last four of an individual's SSN for the US indicated by `ssn_last_4_provided`).
	IDNumberProvided bool `json:"id_number_provided,omitempty"`
	// Whether the person's `id_number_secondary` was provided.
	IDNumberSecondaryProvided bool `json:"id_number_secondary_provided,omitempty"`
	// The person's last name. Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	LastName string `json:"last_name,omitempty"`
	// The Kana variation of the person's last name (Japan only). Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	LastNameKana string `json:"last_name_kana,omitempty"`
	// The Kanji variation of the person's last name (Japan only). Also available for accounts where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is `stripe`.
	LastNameKanji string `json:"last_name_kanji,omitempty"`
	// The person's maiden name.
	MaidenName string `json:"maiden_name,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// The country where the person is a national.
	Nationality string `json:"nationality,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The person's phone number.
	Phone string `json:"phone,omitempty"`
	// Indicates if the person or any of their representatives, family members, or other closely related persons, declares that they hold or have held an important public job or function, in any jurisdiction.
	PoliticalExposure PersonPoliticalExposure `json:"political_exposure,omitempty"`
	RegisteredAddress *Address                `json:"registered_address,omitempty"`
	Relationship      *PersonRelationship     `json:"relationship,omitempty"`
	// Information about the requirements for this person, including what information needs to be collected, and by when.
	Requirements                      *PersonRequirements                      `json:"requirements,omitempty"`
	SelfReportedIncome                *PersonSelfReportedIncome                `json:"self_reported_income,omitempty"`
	SelfReportedMonthlyHousingPayment *PersonSelfReportedMonthlyHousingPayment `json:"self_reported_monthly_housing_payment,omitempty"`
	// Whether the last four digits of the person's Social Security number have been provided (U.S. only).
	SSNLast4Provided bool `json:"ssn_last_4_provided,omitempty"`
	// Demographic data related to the person.
	USCfpbData   *PersonUSCfpbData   `json:"us_cfpb_data,omitempty"`
	Verification *PersonVerification `json:"verification,omitempty"`
}

// PersonList is a list of Persons as retrieved from a list endpoint.
type PersonList struct {
	APIResource
	ListMeta
	Data []*Person `json:"data"`
}
