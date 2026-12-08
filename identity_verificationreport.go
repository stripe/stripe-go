//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// A short machine-readable string giving the reason for the verification failure.
type IdentityVerificationReportDocumentErrorCode string

// List of values that IdentityVerificationReportDocumentErrorCode can take
const (
	IdentityVerificationReportDocumentErrorCodeDocumentExpired          IdentityVerificationReportDocumentErrorCode = "document_expired"
	IdentityVerificationReportDocumentErrorCodeDocumentTypeNotSupported IdentityVerificationReportDocumentErrorCode = "document_type_not_supported"
	IdentityVerificationReportDocumentErrorCodeDocumentUnverifiedOther  IdentityVerificationReportDocumentErrorCode = "document_unverified_other"
)

// Sex of the person in the document.
type IdentityVerificationReportDocumentSex string

// List of values that IdentityVerificationReportDocumentSex can take
const (
	IdentityVerificationReportDocumentSexRedacted IdentityVerificationReportDocumentSex = "[redacted]"
	IdentityVerificationReportDocumentSexFemale   IdentityVerificationReportDocumentSex = "female"
	IdentityVerificationReportDocumentSexMale     IdentityVerificationReportDocumentSex = "male"
	IdentityVerificationReportDocumentSexUnknown  IdentityVerificationReportDocumentSex = "unknown"
)

// Status of this `document` check.
type IdentityVerificationReportDocumentStatus string

// List of values that IdentityVerificationReportDocumentStatus can take
const (
	IdentityVerificationReportDocumentStatusUnverified IdentityVerificationReportDocumentStatus = "unverified"
	IdentityVerificationReportDocumentStatusVerified   IdentityVerificationReportDocumentStatus = "verified"
)

// Type of the document.
type IdentityVerificationReportDocumentType string

// List of values that IdentityVerificationReportDocumentType can take
const (
	IdentityVerificationReportDocumentTypeDrivingLicense IdentityVerificationReportDocumentType = "driving_license"
	IdentityVerificationReportDocumentTypeIDCard         IdentityVerificationReportDocumentType = "id_card"
	IdentityVerificationReportDocumentTypePassport       IdentityVerificationReportDocumentType = "passport"
)

// Confidence that the provided address matches the email records.
type IdentityVerificationReportEmailAddressMatchConfidence string

// List of values that IdentityVerificationReportEmailAddressMatchConfidence can take
const (
	IdentityVerificationReportEmailAddressMatchConfidenceHighest IdentityVerificationReportEmailAddressMatchConfidence = "highest"
	IdentityVerificationReportEmailAddressMatchConfidenceLow     IdentityVerificationReportEmailAddressMatchConfidence = "low"
	IdentityVerificationReportEmailAddressMatchConfidenceNormal  IdentityVerificationReportEmailAddressMatchConfidence = "normal"
	IdentityVerificationReportEmailAddressMatchConfidenceUnknown IdentityVerificationReportEmailAddressMatchConfidence = "unknown"
)

// Confidence that the email address exists.
type IdentityVerificationReportEmailEmailExistsConfidence string

// List of values that IdentityVerificationReportEmailEmailExistsConfidence can take
const (
	IdentityVerificationReportEmailEmailExistsConfidenceHighest IdentityVerificationReportEmailEmailExistsConfidence = "highest"
	IdentityVerificationReportEmailEmailExistsConfidenceLow     IdentityVerificationReportEmailEmailExistsConfidence = "low"
	IdentityVerificationReportEmailEmailExistsConfidenceNormal  IdentityVerificationReportEmailEmailExistsConfidence = "normal"
	IdentityVerificationReportEmailEmailExistsConfidenceUnknown IdentityVerificationReportEmailEmailExistsConfidence = "unknown"
)

// A short machine-readable string giving the reason for the verification failure.
type IdentityVerificationReportEmailErrorCode string

// List of values that IdentityVerificationReportEmailErrorCode can take
const (
	IdentityVerificationReportEmailErrorCodeEmailAddressMismatch      IdentityVerificationReportEmailErrorCode = "email_address_mismatch"
	IdentityVerificationReportEmailErrorCodeEmailNameMismatch         IdentityVerificationReportEmailErrorCode = "email_name_mismatch"
	IdentityVerificationReportEmailErrorCodeEmailOwnershipUnverified  IdentityVerificationReportEmailErrorCode = "email_ownership_unverified"
	IdentityVerificationReportEmailErrorCodeEmailPhoneMismatch        IdentityVerificationReportEmailErrorCode = "email_phone_mismatch"
	IdentityVerificationReportEmailErrorCodeEmailShortTenure          IdentityVerificationReportEmailErrorCode = "email_short_tenure"
	IdentityVerificationReportEmailErrorCodeEmailUnverifiedOther      IdentityVerificationReportEmailErrorCode = "email_unverified_other"
	IdentityVerificationReportEmailErrorCodeEmailVerificationDeclined IdentityVerificationReportEmailErrorCode = "email_verification_declined"
)

// Confidence that the provided name matches the email records.
type IdentityVerificationReportEmailNameMatchConfidence string

// List of values that IdentityVerificationReportEmailNameMatchConfidence can take
const (
	IdentityVerificationReportEmailNameMatchConfidenceHighest IdentityVerificationReportEmailNameMatchConfidence = "highest"
	IdentityVerificationReportEmailNameMatchConfidenceLow     IdentityVerificationReportEmailNameMatchConfidence = "low"
	IdentityVerificationReportEmailNameMatchConfidenceNormal  IdentityVerificationReportEmailNameMatchConfidence = "normal"
	IdentityVerificationReportEmailNameMatchConfidenceUnknown IdentityVerificationReportEmailNameMatchConfidence = "unknown"
)

// Confidence that the provided phone matches the email records.
type IdentityVerificationReportEmailPhoneMatchConfidence string

// List of values that IdentityVerificationReportEmailPhoneMatchConfidence can take
const (
	IdentityVerificationReportEmailPhoneMatchConfidenceHighest IdentityVerificationReportEmailPhoneMatchConfidence = "highest"
	IdentityVerificationReportEmailPhoneMatchConfidenceLow     IdentityVerificationReportEmailPhoneMatchConfidence = "low"
	IdentityVerificationReportEmailPhoneMatchConfidenceNormal  IdentityVerificationReportEmailPhoneMatchConfidence = "normal"
	IdentityVerificationReportEmailPhoneMatchConfidenceUnknown IdentityVerificationReportEmailPhoneMatchConfidence = "unknown"
)

// Status of this `email` check.
type IdentityVerificationReportEmailStatus string

// List of values that IdentityVerificationReportEmailStatus can take
const (
	IdentityVerificationReportEmailStatusUnverified IdentityVerificationReportEmailStatus = "unverified"
	IdentityVerificationReportEmailStatusVerified   IdentityVerificationReportEmailStatus = "verified"
)

// A short machine-readable string giving the reason for the verification failure.
type IdentityVerificationReportIDNumberErrorCode string

// List of values that IdentityVerificationReportIDNumberErrorCode can take
const (
	IdentityVerificationReportIDNumberErrorCodeIDNumberInsufficientDocumentData IdentityVerificationReportIDNumberErrorCode = "id_number_insufficient_document_data"
	IdentityVerificationReportIDNumberErrorCodeIDNumberMismatch                 IdentityVerificationReportIDNumberErrorCode = "id_number_mismatch"
	IdentityVerificationReportIDNumberErrorCodeIDNumberUnverifiedOther          IdentityVerificationReportIDNumberErrorCode = "id_number_unverified_other"
)

// Type of ID number.
type IdentityVerificationReportIDNumberIDNumberType string

// List of values that IdentityVerificationReportIDNumberIDNumberType can take
const (
	IdentityVerificationReportIDNumberIDNumberTypeBRCPF  IdentityVerificationReportIDNumberIDNumberType = "br_cpf"
	IdentityVerificationReportIDNumberIDNumberTypeSGNRIC IdentityVerificationReportIDNumberIDNumberType = "sg_nric"
	IdentityVerificationReportIDNumberIDNumberTypeUSSSN  IdentityVerificationReportIDNumberIDNumberType = "us_ssn"
)

// Status of this `id_number` check.
type IdentityVerificationReportIDNumberStatus string

// List of values that IdentityVerificationReportIDNumberStatus can take
const (
	IdentityVerificationReportIDNumberStatusUnverified IdentityVerificationReportIDNumberStatus = "unverified"
	IdentityVerificationReportIDNumberStatusVerified   IdentityVerificationReportIDNumberStatus = "verified"
)

// Array of strings of allowed identity document types. If the provided identity document isn't one of the allowed types, the verification check will fail with a document_type_not_allowed error code.
type IdentityVerificationReportOptionsDocumentAllowedType string

// List of values that IdentityVerificationReportOptionsDocumentAllowedType can take
const (
	IdentityVerificationReportOptionsDocumentAllowedTypeDrivingLicense IdentityVerificationReportOptionsDocumentAllowedType = "driving_license"
	IdentityVerificationReportOptionsDocumentAllowedTypeIDCard         IdentityVerificationReportOptionsDocumentAllowedType = "id_card"
	IdentityVerificationReportOptionsDocumentAllowedTypePassport       IdentityVerificationReportOptionsDocumentAllowedType = "passport"
)

// Confidence that the provided address matches the phone records.
type IdentityVerificationReportPhoneAddressMatchConfidence string

// List of values that IdentityVerificationReportPhoneAddressMatchConfidence can take
const (
	IdentityVerificationReportPhoneAddressMatchConfidenceHighest IdentityVerificationReportPhoneAddressMatchConfidence = "highest"
	IdentityVerificationReportPhoneAddressMatchConfidenceLow     IdentityVerificationReportPhoneAddressMatchConfidence = "low"
	IdentityVerificationReportPhoneAddressMatchConfidenceNormal  IdentityVerificationReportPhoneAddressMatchConfidence = "normal"
	IdentityVerificationReportPhoneAddressMatchConfidenceUnknown IdentityVerificationReportPhoneAddressMatchConfidence = "unknown"
)

// A short machine-readable string giving the reason for the verification failure.
type IdentityVerificationReportPhoneErrorCode string

// List of values that IdentityVerificationReportPhoneErrorCode can take
const (
	IdentityVerificationReportPhoneErrorCodePhoneAddressMismatch      IdentityVerificationReportPhoneErrorCode = "phone_address_mismatch"
	IdentityVerificationReportPhoneErrorCodePhoneInvalid              IdentityVerificationReportPhoneErrorCode = "phone_invalid"
	IdentityVerificationReportPhoneErrorCodePhoneInvalidLineType      IdentityVerificationReportPhoneErrorCode = "phone_invalid_line_type"
	IdentityVerificationReportPhoneErrorCodePhoneNameMismatch         IdentityVerificationReportPhoneErrorCode = "phone_name_mismatch"
	IdentityVerificationReportPhoneErrorCodePhoneOwnershipUnverified  IdentityVerificationReportPhoneErrorCode = "phone_ownership_unverified"
	IdentityVerificationReportPhoneErrorCodePhoneShortTenure          IdentityVerificationReportPhoneErrorCode = "phone_short_tenure"
	IdentityVerificationReportPhoneErrorCodePhoneUnsupportedCountry   IdentityVerificationReportPhoneErrorCode = "phone_unsupported_country"
	IdentityVerificationReportPhoneErrorCodePhoneUnverifiedOther      IdentityVerificationReportPhoneErrorCode = "phone_unverified_other"
	IdentityVerificationReportPhoneErrorCodePhoneVerificationDeclined IdentityVerificationReportPhoneErrorCode = "phone_verification_declined"
)

// The type of phone line.
type IdentityVerificationReportPhoneLineType string

// List of values that IdentityVerificationReportPhoneLineType can take
const (
	IdentityVerificationReportPhoneLineTypeLandline IdentityVerificationReportPhoneLineType = "landline"
	IdentityVerificationReportPhoneLineTypeMobile   IdentityVerificationReportPhoneLineType = "mobile"
	IdentityVerificationReportPhoneLineTypeVoip     IdentityVerificationReportPhoneLineType = "voip"
)

// Confidence that the provided name matches the phone records.
type IdentityVerificationReportPhoneNameMatchConfidence string

// List of values that IdentityVerificationReportPhoneNameMatchConfidence can take
const (
	IdentityVerificationReportPhoneNameMatchConfidenceHighest IdentityVerificationReportPhoneNameMatchConfidence = "highest"
	IdentityVerificationReportPhoneNameMatchConfidenceLow     IdentityVerificationReportPhoneNameMatchConfidence = "low"
	IdentityVerificationReportPhoneNameMatchConfidenceNormal  IdentityVerificationReportPhoneNameMatchConfidence = "normal"
	IdentityVerificationReportPhoneNameMatchConfidenceUnknown IdentityVerificationReportPhoneNameMatchConfidence = "unknown"
)

// Status of this `phone` check.
type IdentityVerificationReportPhoneStatus string

// List of values that IdentityVerificationReportPhoneStatus can take
const (
	IdentityVerificationReportPhoneStatusUnverified IdentityVerificationReportPhoneStatus = "unverified"
	IdentityVerificationReportPhoneStatusVerified   IdentityVerificationReportPhoneStatus = "verified"
)

// A short machine-readable string giving the reason for the verification failure.
type IdentityVerificationReportSelfieErrorCode string

// List of values that IdentityVerificationReportSelfieErrorCode can take
const (
	IdentityVerificationReportSelfieErrorCodeSelfieDocumentMissingPhoto IdentityVerificationReportSelfieErrorCode = "selfie_document_missing_photo"
	IdentityVerificationReportSelfieErrorCodeSelfieFaceMismatch         IdentityVerificationReportSelfieErrorCode = "selfie_face_mismatch"
	IdentityVerificationReportSelfieErrorCodeSelfieManipulated          IdentityVerificationReportSelfieErrorCode = "selfie_manipulated"
	IdentityVerificationReportSelfieErrorCodeSelfieUnverifiedOther      IdentityVerificationReportSelfieErrorCode = "selfie_unverified_other"
)

// Status of this `selfie` check.
type IdentityVerificationReportSelfieStatus string

// List of values that IdentityVerificationReportSelfieStatus can take
const (
	IdentityVerificationReportSelfieStatusUnverified IdentityVerificationReportSelfieStatus = "unverified"
	IdentityVerificationReportSelfieStatusVerified   IdentityVerificationReportSelfieStatus = "verified"
)

// The effect this indicator had on the overall risk level.
type IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpact string

// List of values that IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpact can take
const (
	IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpactDecrease       IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpact = "decrease"
	IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpactNeutral        IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpact = "neutral"
	IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpactSlightIncrease IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpact = "slight_increase"
	IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpactStrongIncrease IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpact = "strong_increase"
)

// The name of the specific indicator used in the risk assessment.
type IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicator string

// List of values that IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicator can take
const (
	IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicatorDOBMismatch        IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicator = "dob_mismatch"
	IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicatorForgedDocument     IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicator = "forged_document"
	IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicatorNameMismatch       IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicator = "name_mismatch"
	IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicatorOther              IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicator = "other"
	IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicatorPresentationAttack IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicator = "presentation_attack"
)

// Categorical assessment of the document risk.
type IdentityVerificationReportSignalsFraudulentDocumentRiskLevel string

// List of values that IdentityVerificationReportSignalsFraudulentDocumentRiskLevel can take
const (
	IdentityVerificationReportSignalsFraudulentDocumentRiskLevelElevated    IdentityVerificationReportSignalsFraudulentDocumentRiskLevel = "elevated"
	IdentityVerificationReportSignalsFraudulentDocumentRiskLevelHighest     IdentityVerificationReportSignalsFraudulentDocumentRiskLevel = "highest"
	IdentityVerificationReportSignalsFraudulentDocumentRiskLevelLow         IdentityVerificationReportSignalsFraudulentDocumentRiskLevel = "low"
	IdentityVerificationReportSignalsFraudulentDocumentRiskLevelNormal      IdentityVerificationReportSignalsFraudulentDocumentRiskLevel = "normal"
	IdentityVerificationReportSignalsFraudulentDocumentRiskLevelNotAssessed IdentityVerificationReportSignalsFraudulentDocumentRiskLevel = "not_assessed"
	IdentityVerificationReportSignalsFraudulentDocumentRiskLevelUnknown     IdentityVerificationReportSignalsFraudulentDocumentRiskLevel = "unknown"
)

// The effect this indicator had on the overall risk level.
type IdentityVerificationReportSignalsFraudulentEmailIndicatorImpact string

// List of values that IdentityVerificationReportSignalsFraudulentEmailIndicatorImpact can take
const (
	IdentityVerificationReportSignalsFraudulentEmailIndicatorImpactDecrease       IdentityVerificationReportSignalsFraudulentEmailIndicatorImpact = "decrease"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorImpactNeutral        IdentityVerificationReportSignalsFraudulentEmailIndicatorImpact = "neutral"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorImpactSlightIncrease IdentityVerificationReportSignalsFraudulentEmailIndicatorImpact = "slight_increase"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorImpactStrongIncrease IdentityVerificationReportSignalsFraudulentEmailIndicatorImpact = "strong_increase"
)

// The name of the specific indicator used in the risk assessment.
type IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator string

// List of values that IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator can take
const (
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorAddressMismatch  IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "address_mismatch"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorDomainReputation IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "domain_reputation"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorDomainTenure     IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "domain_tenure"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorEmailReputation  IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "email_reputation"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorEmailTenure      IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "email_tenure"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorGibberishEmail   IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "gibberish_email"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorInvalidEmail     IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "invalid_email"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorNameMismatch     IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "name_mismatch"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorOther            IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "other"
	IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicatorPhoneMismatch    IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator = "phone_mismatch"
)

// Categorical assessment of the email risk.
type IdentityVerificationReportSignalsFraudulentEmailRiskLevel string

// List of values that IdentityVerificationReportSignalsFraudulentEmailRiskLevel can take
const (
	IdentityVerificationReportSignalsFraudulentEmailRiskLevelElevated    IdentityVerificationReportSignalsFraudulentEmailRiskLevel = "elevated"
	IdentityVerificationReportSignalsFraudulentEmailRiskLevelHighest     IdentityVerificationReportSignalsFraudulentEmailRiskLevel = "highest"
	IdentityVerificationReportSignalsFraudulentEmailRiskLevelLow         IdentityVerificationReportSignalsFraudulentEmailRiskLevel = "low"
	IdentityVerificationReportSignalsFraudulentEmailRiskLevelNormal      IdentityVerificationReportSignalsFraudulentEmailRiskLevel = "normal"
	IdentityVerificationReportSignalsFraudulentEmailRiskLevelNotAssessed IdentityVerificationReportSignalsFraudulentEmailRiskLevel = "not_assessed"
	IdentityVerificationReportSignalsFraudulentEmailRiskLevelUnknown     IdentityVerificationReportSignalsFraudulentEmailRiskLevel = "unknown"
)

// The effect this indicator had on the overall risk level.
type IdentityVerificationReportSignalsFraudulentPersonIndicatorImpact string

// List of values that IdentityVerificationReportSignalsFraudulentPersonIndicatorImpact can take
const (
	IdentityVerificationReportSignalsFraudulentPersonIndicatorImpactDecrease       IdentityVerificationReportSignalsFraudulentPersonIndicatorImpact = "decrease"
	IdentityVerificationReportSignalsFraudulentPersonIndicatorImpactNeutral        IdentityVerificationReportSignalsFraudulentPersonIndicatorImpact = "neutral"
	IdentityVerificationReportSignalsFraudulentPersonIndicatorImpactSlightIncrease IdentityVerificationReportSignalsFraudulentPersonIndicatorImpact = "slight_increase"
	IdentityVerificationReportSignalsFraudulentPersonIndicatorImpactStrongIncrease IdentityVerificationReportSignalsFraudulentPersonIndicatorImpact = "strong_increase"
)

// The name of the specific indicator used in the risk assessment.
type IdentityVerificationReportSignalsFraudulentPersonIndicatorIndicator string

// List of values that IdentityVerificationReportSignalsFraudulentPersonIndicatorIndicator can take
const (
	IdentityVerificationReportSignalsFraudulentPersonIndicatorIndicatorFraudulentPersonMatch IdentityVerificationReportSignalsFraudulentPersonIndicatorIndicator = "fraudulent_person_match"
	IdentityVerificationReportSignalsFraudulentPersonIndicatorIndicatorNoTransactionMatch    IdentityVerificationReportSignalsFraudulentPersonIndicatorIndicator = "no_transaction_match"
	IdentityVerificationReportSignalsFraudulentPersonIndicatorIndicatorOther                 IdentityVerificationReportSignalsFraudulentPersonIndicatorIndicator = "other"
)

// Categorical assessment of the fraudulent person risk.
type IdentityVerificationReportSignalsFraudulentPersonRiskLevel string

// List of values that IdentityVerificationReportSignalsFraudulentPersonRiskLevel can take
const (
	IdentityVerificationReportSignalsFraudulentPersonRiskLevelElevated    IdentityVerificationReportSignalsFraudulentPersonRiskLevel = "elevated"
	IdentityVerificationReportSignalsFraudulentPersonRiskLevelHighest     IdentityVerificationReportSignalsFraudulentPersonRiskLevel = "highest"
	IdentityVerificationReportSignalsFraudulentPersonRiskLevelLow         IdentityVerificationReportSignalsFraudulentPersonRiskLevel = "low"
	IdentityVerificationReportSignalsFraudulentPersonRiskLevelNormal      IdentityVerificationReportSignalsFraudulentPersonRiskLevel = "normal"
	IdentityVerificationReportSignalsFraudulentPersonRiskLevelNotAssessed IdentityVerificationReportSignalsFraudulentPersonRiskLevel = "not_assessed"
	IdentityVerificationReportSignalsFraudulentPersonRiskLevelUnknown     IdentityVerificationReportSignalsFraudulentPersonRiskLevel = "unknown"
)

// The effect this indicator had on the overall risk level.
type IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpact string

// List of values that IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpact can take
const (
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpactDecrease       IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpact = "decrease"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpactNeutral        IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpact = "neutral"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpactSlightIncrease IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpact = "slight_increase"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpactStrongIncrease IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpact = "strong_increase"
)

// The name of the specific indicator used in the risk assessment.
type IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator string

// List of values that IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator can take
const (
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicatorAddressMismatch   IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator = "address_mismatch"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicatorCarrierReputation IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator = "carrier_reputation"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicatorLineType          IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator = "line_type"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicatorNameMismatch      IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator = "name_mismatch"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicatorOther             IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator = "other"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicatorPhoneReputation   IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator = "phone_reputation"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicatorPhoneTenure       IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator = "phone_tenure"
	IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicatorPhoneVelocity     IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator = "phone_velocity"
)

// Categorical assessment of the phone risk.
type IdentityVerificationReportSignalsFraudulentPhoneRiskLevel string

// List of values that IdentityVerificationReportSignalsFraudulentPhoneRiskLevel can take
const (
	IdentityVerificationReportSignalsFraudulentPhoneRiskLevelElevated    IdentityVerificationReportSignalsFraudulentPhoneRiskLevel = "elevated"
	IdentityVerificationReportSignalsFraudulentPhoneRiskLevelHighest     IdentityVerificationReportSignalsFraudulentPhoneRiskLevel = "highest"
	IdentityVerificationReportSignalsFraudulentPhoneRiskLevelLow         IdentityVerificationReportSignalsFraudulentPhoneRiskLevel = "low"
	IdentityVerificationReportSignalsFraudulentPhoneRiskLevelNormal      IdentityVerificationReportSignalsFraudulentPhoneRiskLevel = "normal"
	IdentityVerificationReportSignalsFraudulentPhoneRiskLevelNotAssessed IdentityVerificationReportSignalsFraudulentPhoneRiskLevel = "not_assessed"
	IdentityVerificationReportSignalsFraudulentPhoneRiskLevelUnknown     IdentityVerificationReportSignalsFraudulentPhoneRiskLevel = "unknown"
)

// The effect this indicator had on the overall risk level.
type IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpact string

// List of values that IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpact can take
const (
	IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpactDecrease       IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpact = "decrease"
	IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpactNeutral        IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpact = "neutral"
	IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpactSlightIncrease IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpact = "slight_increase"
	IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpactStrongIncrease IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpact = "strong_increase"
)

// The name of the specific indicator used in the risk assessment.
type IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicator string

// List of values that IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicator can take
const (
	IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicatorDuplicateSelfie               IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicator = "duplicate_selfie"
	IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicatorDuplicateSelfieMismatchedData IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicator = "duplicate_selfie_mismatched_data"
	IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicatorFaceMismatch                  IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicator = "face_mismatch"
	IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicatorOther                         IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicator = "other"
	IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicatorPresentationAttack            IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicator = "presentation_attack"
)

// Categorical assessment of the selfie risk.
type IdentityVerificationReportSignalsFraudulentSelfieRiskLevel string

// List of values that IdentityVerificationReportSignalsFraudulentSelfieRiskLevel can take
const (
	IdentityVerificationReportSignalsFraudulentSelfieRiskLevelElevated    IdentityVerificationReportSignalsFraudulentSelfieRiskLevel = "elevated"
	IdentityVerificationReportSignalsFraudulentSelfieRiskLevelHighest     IdentityVerificationReportSignalsFraudulentSelfieRiskLevel = "highest"
	IdentityVerificationReportSignalsFraudulentSelfieRiskLevelLow         IdentityVerificationReportSignalsFraudulentSelfieRiskLevel = "low"
	IdentityVerificationReportSignalsFraudulentSelfieRiskLevelNormal      IdentityVerificationReportSignalsFraudulentSelfieRiskLevel = "normal"
	IdentityVerificationReportSignalsFraudulentSelfieRiskLevelNotAssessed IdentityVerificationReportSignalsFraudulentSelfieRiskLevel = "not_assessed"
	IdentityVerificationReportSignalsFraudulentSelfieRiskLevelUnknown     IdentityVerificationReportSignalsFraudulentSelfieRiskLevel = "unknown"
)

// The effect this indicator had on the overall risk level.
type IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpact string

// List of values that IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpact can take
const (
	IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpactDecrease       IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpact = "decrease"
	IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpactNeutral        IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpact = "neutral"
	IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpactSlightIncrease IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpact = "slight_increase"
	IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpactStrongIncrease IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpact = "strong_increase"
)

// The name of the specific indicator used in the risk assessment.
type IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorIndicator string

// List of values that IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorIndicator can take
const (
	IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorIndicatorGeolocation IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorIndicator = "geolocation"
	IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorIndicatorOther       IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorIndicator = "other"
)

// Categorical assessment of the behavior risk.
type IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevel string

// List of values that IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevel can take
const (
	IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevelElevated    IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevel = "elevated"
	IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevelHighest     IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevel = "highest"
	IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevelLow         IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevel = "low"
	IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevelNormal      IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevel = "normal"
	IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevelNotAssessed IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevel = "not_assessed"
	IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevelUnknown     IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevel = "unknown"
)

// Type of report.
type IdentityVerificationReportType string

// List of values that IdentityVerificationReportType can take
const (
	IdentityVerificationReportTypeDocument         IdentityVerificationReportType = "document"
	IdentityVerificationReportTypeIDNumber         IdentityVerificationReportType = "id_number"
	IdentityVerificationReportTypeVerificationFlow IdentityVerificationReportType = "verification_flow"
)

// List all verification reports.
type IdentityVerificationReportListParams struct {
	ListParams `form:"*"`
	// Only return VerificationReports that were blocked by this BlocklistEntry id.
	BlockedByEntry *string `form:"blocked_by_entry" json:"blocked_by_entry,omitempty"`
	// A string to reference this user. This can be a customer ID, a session ID, or similar, and can be used to reconcile this verification with your internal systems.
	ClientReferenceID *string `form:"client_reference_id" json:"client_reference_id,omitempty"`
	// Only return VerificationReports that were created during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return VerificationReports that were created during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Only return VerificationReports of this type
	Type *string `form:"type" json:"type,omitempty"`
	// Only return VerificationReports created by this VerificationSession ID. It is allowed to provide a VerificationIntent ID.
	VerificationSession *string `form:"verification_session" json:"verification_session,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IdentityVerificationReportListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves an existing VerificationReport
type IdentityVerificationReportParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IdentityVerificationReportParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves an existing VerificationReport
type IdentityVerificationReportRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IdentityVerificationReportRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Date of birth as it appears in the document.
type IdentityVerificationReportDocumentDOB struct {
	// Numerical day between 1 and 31.
	Day int64 `json:"day"`
	// Numerical month between 1 and 12.
	Month int64 `json:"month"`
	// The four-digit year.
	Year int64 `json:"year"`
}

// Details on the verification error. Present when status is `unverified`.
type IdentityVerificationReportDocumentError struct {
	// A short machine-readable string giving the reason for the verification failure.
	Code IdentityVerificationReportDocumentErrorCode `json:"code"`
	// A human-readable message giving the reason for the failure. These messages can be shown to your users.
	Reason string `json:"reason"`
}

// Expiration date of the document.
type IdentityVerificationReportDocumentExpirationDate struct {
	// Numerical day between 1 and 31.
	Day int64 `json:"day"`
	// Numerical month between 1 and 12.
	Month int64 `json:"month"`
	// The four-digit year.
	Year int64 `json:"year"`
}

// Issued date of the document.
type IdentityVerificationReportDocumentIssuedDate struct {
	// Numerical day between 1 and 31.
	Day int64 `json:"day"`
	// Numerical month between 1 and 12.
	Month int64 `json:"month"`
	// The four-digit year.
	Year int64 `json:"year"`
}

// Result from a document check
type IdentityVerificationReportDocument struct {
	// Address as it appears in the document.
	Address *Address `json:"address"`
	// If document was not verified due to extracted data being on the blocklist, this is the token of the BlocklistEntry that blocked it
	BlockedByEntry *IdentityBlocklistEntry `json:"blocked_by_entry,omitempty"`
	// Date of birth as it appears in the document.
	DOB *IdentityVerificationReportDocumentDOB `json:"dob,omitempty"`
	// Details on the verification error. Present when status is `unverified`.
	Error *IdentityVerificationReportDocumentError `json:"error"`
	// Expiration date of the document.
	ExpirationDate *IdentityVerificationReportDocumentExpirationDate `json:"expiration_date,omitempty"`
	// Array of [File](https://docs.stripe.com/api/files) ids containing images for this document.
	Files []string `json:"files"`
	// First name as it appears in the document.
	FirstName string `json:"first_name"`
	// Issued date of the document.
	IssuedDate *IdentityVerificationReportDocumentIssuedDate `json:"issued_date"`
	// Issuing country of the document.
	IssuingCountry string `json:"issuing_country"`
	// Last name as it appears in the document.
	LastName string `json:"last_name"`
	// Document ID number.
	Number string `json:"number,omitempty"`
	// Sex of the person in the document.
	Sex IdentityVerificationReportDocumentSex `json:"sex,omitempty"`
	// Status of this `document` check.
	Status IdentityVerificationReportDocumentStatus `json:"status"`
	// Type of the document.
	Type IdentityVerificationReportDocumentType `json:"type"`
	// Place of birth as it appears in the document.
	UnparsedPlaceOfBirth string `json:"unparsed_place_of_birth,omitempty"`
	// Sex as it appears in the document.
	UnparsedSex string `json:"unparsed_sex,omitempty"`
}

// Details on the verification error. Present when status is `unverified`.
type IdentityVerificationReportEmailError struct {
	// A short machine-readable string giving the reason for the verification failure.
	Code IdentityVerificationReportEmailErrorCode `json:"code"`
	// A human-readable message giving the reason for the failure. These messages can be shown to your users.
	Reason string `json:"reason"`
}

// Result from a email check
type IdentityVerificationReportEmail struct {
	// Confidence that the provided address matches the email records.
	AddressMatchConfidence IdentityVerificationReportEmailAddressMatchConfidence `json:"address_match_confidence,omitempty"`
	// Two-letter country code of the email domain's country.
	DomainCountry string `json:"domain_country,omitempty"`
	// Email to be verified.
	Email string `json:"email"`
	// Confidence that the email address exists.
	EmailExistsConfidence IdentityVerificationReportEmailEmailExistsConfidence `json:"email_exists_confidence,omitempty"`
	// Details on the verification error. Present when status is `unverified`.
	Error *IdentityVerificationReportEmailError `json:"error"`
	// Confidence that the provided name matches the email records.
	NameMatchConfidence IdentityVerificationReportEmailNameMatchConfidence `json:"name_match_confidence,omitempty"`
	// The observed number of days the email domain has existed.
	ObservedDomainTenureDays float64 `json:"observed_domain_tenure_days,omitempty"`
	// The observed number of days the email address has existed.
	ObservedEmailTenureDays float64 `json:"observed_email_tenure_days,omitempty"`
	// Whether ownership of the email address has been verified.
	OwnershipVerified bool `json:"ownership_verified,omitempty"`
	// Confidence that the provided phone matches the email records.
	PhoneMatchConfidence IdentityVerificationReportEmailPhoneMatchConfidence `json:"phone_match_confidence,omitempty"`
	// Status of this `email` check.
	Status IdentityVerificationReportEmailStatus `json:"status"`
}

// Date of birth.
type IdentityVerificationReportIDNumberDOB struct {
	// Numerical day between 1 and 31.
	Day int64 `json:"day"`
	// Numerical month between 1 and 12.
	Month int64 `json:"month"`
	// The four-digit year.
	Year int64 `json:"year"`
}

// Details on the verification error. Present when status is `unverified`.
type IdentityVerificationReportIDNumberError struct {
	// A short machine-readable string giving the reason for the verification failure.
	Code IdentityVerificationReportIDNumberErrorCode `json:"code"`
	// A human-readable message giving the reason for the failure. These messages can be shown to your users.
	Reason string `json:"reason"`
}

// Result from an id_number check
type IdentityVerificationReportIDNumber struct {
	// Date of birth.
	DOB *IdentityVerificationReportIDNumberDOB `json:"dob,omitempty"`
	// Details on the verification error. Present when status is `unverified`.
	Error *IdentityVerificationReportIDNumberError `json:"error"`
	// First name.
	FirstName string `json:"first_name"`
	// ID number. When `id_number_type` is `us_ssn`, only the last 4 digits are present.
	IDNumber string `json:"id_number,omitempty"`
	// Type of ID number.
	IDNumberType IdentityVerificationReportIDNumberIDNumberType `json:"id_number_type"`
	// Last name.
	LastName string `json:"last_name"`
	// Status of this `id_number` check.
	Status IdentityVerificationReportIDNumberStatus `json:"status"`
}
type IdentityVerificationReportOptionsDocument struct {
	// Array of strings of allowed identity document types. If the provided identity document isn't one of the allowed types, the verification check will fail with a document_type_not_allowed error code.
	AllowedTypes []IdentityVerificationReportOptionsDocumentAllowedType `json:"allowed_types,omitempty"`
	// Collect an ID number and perform an [ID number check](https://docs.stripe.com/identity/verification-checks?type=id-number) with the document's extracted name and date of birth.
	RequireIDNumber bool `json:"require_id_number,omitempty"`
	// Disable image uploads, identity document images have to be captured using the device's camera.
	RequireLiveCapture bool `json:"require_live_capture,omitempty"`
	// Capture a face image and perform a [selfie check](https://docs.stripe.com/identity/verification-checks?type=selfie) comparing a photo ID and a picture of your user's face. [Learn more](https://docs.stripe.com/identity/selfie).
	RequireMatchingSelfie bool `json:"require_matching_selfie,omitempty"`
}
type IdentityVerificationReportOptionsIDNumber struct{}
type IdentityVerificationReportOptions struct {
	Document *IdentityVerificationReportOptionsDocument `json:"document,omitempty"`
	IDNumber *IdentityVerificationReportOptionsIDNumber `json:"id_number,omitempty"`
}

// Details on the verification error. Present when status is `unverified`.
type IdentityVerificationReportPhoneError struct {
	// A short machine-readable string giving the reason for the verification failure.
	Code IdentityVerificationReportPhoneErrorCode `json:"code"`
	// A human-readable message giving the reason for the failure. These messages can be shown to your users.
	Reason string `json:"reason"`
}

// Result from a phone check
type IdentityVerificationReportPhone struct {
	// Confidence that the provided address matches the phone records.
	AddressMatchConfidence IdentityVerificationReportPhoneAddressMatchConfidence `json:"address_match_confidence,omitempty"`
	// The phone carrier.
	Carrier string `json:"carrier,omitempty"`
	// Details on the verification error. Present when status is `unverified`.
	Error *IdentityVerificationReportPhoneError `json:"error"`
	// The type of phone line.
	LineType IdentityVerificationReportPhoneLineType `json:"line_type,omitempty"`
	// Confidence that the provided name matches the phone records.
	NameMatchConfidence IdentityVerificationReportPhoneNameMatchConfidence `json:"name_match_confidence,omitempty"`
	// The observed number of days the person has owned the phone number.
	ObservedPhoneTenureDays float64 `json:"observed_phone_tenure_days,omitempty"`
	// Whether ownership of the phone number has been verified.
	OwnershipVerified bool `json:"ownership_verified,omitempty"`
	// Phone to be verified.
	Phone string `json:"phone"`
	// Status of this `phone` check.
	Status IdentityVerificationReportPhoneStatus `json:"status"`
}

// Details on the verification error. Present when status is `unverified`.
type IdentityVerificationReportSelfieError struct {
	// A short machine-readable string giving the reason for the verification failure.
	Code IdentityVerificationReportSelfieErrorCode `json:"code"`
	// A human-readable message giving the reason for the failure. These messages can be shown to your users.
	Reason string `json:"reason"`
}

// Result from a selfie check
type IdentityVerificationReportSelfie struct {
	// If selfie was not verified due to being on the blocklist, this is the token of the BlocklistEntry that blocked it
	BlockedByEntry *IdentityBlocklistEntry `json:"blocked_by_entry,omitempty"`
	// ID of the [File](https://docs.stripe.com/api/files) holding the image of the identity document used in this check.
	Document string `json:"document"`
	// Details on the verification error. Present when status is `unverified`.
	Error *IdentityVerificationReportSelfieError `json:"error"`
	// ID of the [File](https://docs.stripe.com/api/files) holding the image of the selfie used in this check.
	Selfie string `json:"selfie"`
	// Status of this `selfie` check.
	Status IdentityVerificationReportSelfieStatus `json:"status"`
}

// Array of objects representing individual factors that contributed to the calculated risk level.
type IdentityVerificationReportSignalsFraudulentDocumentIndicator struct {
	// A brief explanation of how this indicator contributed to the risk level.
	Explanation string `json:"explanation"`
	// The effect this indicator had on the overall risk level.
	Impact IdentityVerificationReportSignalsFraudulentDocumentIndicatorImpact `json:"impact"`
	// The name of the specific indicator used in the risk assessment.
	Indicator IdentityVerificationReportSignalsFraudulentDocumentIndicatorIndicator `json:"indicator"`
}
type IdentityVerificationReportSignalsFraudulentDocument struct {
	// Array of objects representing individual factors that contributed to the calculated risk level.
	Indicators []*IdentityVerificationReportSignalsFraudulentDocumentIndicator `json:"indicators"`
	// Categorical assessment of the document risk.
	RiskLevel IdentityVerificationReportSignalsFraudulentDocumentRiskLevel `json:"risk_level"`
}

// Array of objects representing individual factors that contributed to the calculated risk level.
type IdentityVerificationReportSignalsFraudulentEmailIndicator struct {
	// A brief explanation of how this indicator contributed to the risk level
	Explanation string `json:"explanation"`
	// The effect this indicator had on the overall risk level.
	Impact IdentityVerificationReportSignalsFraudulentEmailIndicatorImpact `json:"impact"`
	// The name of the specific indicator used in the risk assessment.
	Indicator IdentityVerificationReportSignalsFraudulentEmailIndicatorIndicator `json:"indicator"`
}
type IdentityVerificationReportSignalsFraudulentEmail struct {
	// Array of objects representing individual factors that contributed to the calculated risk level.
	Indicators []*IdentityVerificationReportSignalsFraudulentEmailIndicator `json:"indicators"`
	// Categorical assessment of the email risk.
	RiskLevel IdentityVerificationReportSignalsFraudulentEmailRiskLevel `json:"risk_level"`
}

// Array of objects representing individual factors that contributed to the calculated risk level.
type IdentityVerificationReportSignalsFraudulentPersonIndicator struct {
	// A brief explanation of how this indicator contributed to the risk level
	Explanation string `json:"explanation"`
	// The effect this indicator had on the overall risk level.
	Impact IdentityVerificationReportSignalsFraudulentPersonIndicatorImpact `json:"impact"`
	// The name of the specific indicator used in the risk assessment.
	Indicator IdentityVerificationReportSignalsFraudulentPersonIndicatorIndicator `json:"indicator"`
}
type IdentityVerificationReportSignalsFraudulentPerson struct {
	// Array of objects representing individual factors that contributed to the calculated risk level.
	Indicators []*IdentityVerificationReportSignalsFraudulentPersonIndicator `json:"indicators"`
	// Categorical assessment of the fraudulent person risk.
	RiskLevel IdentityVerificationReportSignalsFraudulentPersonRiskLevel `json:"risk_level"`
}

// Array of objects representing individual factors that contributed to the calculated risk level.
type IdentityVerificationReportSignalsFraudulentPhoneIndicator struct {
	// A brief explanation of how this indicator contributed to the risk level
	Explanation string `json:"explanation"`
	// The effect this indicator had on the overall risk level.
	Impact IdentityVerificationReportSignalsFraudulentPhoneIndicatorImpact `json:"impact"`
	// The name of the specific indicator used in the risk assessment.
	Indicator IdentityVerificationReportSignalsFraudulentPhoneIndicatorIndicator `json:"indicator"`
}
type IdentityVerificationReportSignalsFraudulentPhone struct {
	// Array of objects representing individual factors that contributed to the calculated risk level.
	Indicators []*IdentityVerificationReportSignalsFraudulentPhoneIndicator `json:"indicators"`
	// Categorical assessment of the phone risk.
	RiskLevel IdentityVerificationReportSignalsFraudulentPhoneRiskLevel `json:"risk_level"`
}

// Array of objects representing individual factors that contributed to the calculated risk level.
type IdentityVerificationReportSignalsFraudulentSelfieIndicator struct {
	// A brief explanation of how this indicator contributed to the risk level.
	Explanation string `json:"explanation"`
	// The effect this indicator had on the overall risk level.
	Impact IdentityVerificationReportSignalsFraudulentSelfieIndicatorImpact `json:"impact"`
	// The name of the specific indicator used in the risk assessment.
	Indicator IdentityVerificationReportSignalsFraudulentSelfieIndicatorIndicator `json:"indicator"`
}
type IdentityVerificationReportSignalsFraudulentSelfie struct {
	// Array of objects representing individual factors that contributed to the calculated risk level.
	Indicators []*IdentityVerificationReportSignalsFraudulentSelfieIndicator `json:"indicators"`
	// Categorical assessment of the selfie risk.
	RiskLevel IdentityVerificationReportSignalsFraudulentSelfieRiskLevel `json:"risk_level"`
}

// Array of objects representing individual factors that contributed to the calculated risk level.
type IdentityVerificationReportSignalsSuspiciousBehaviorIndicator struct {
	// A brief explanation of how this indicator contributed to the risk level.
	Explanation string `json:"explanation"`
	// The effect this indicator had on the overall risk level.
	Impact IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorImpact `json:"impact"`
	// The name of the specific indicator used in the risk assessment.
	Indicator IdentityVerificationReportSignalsSuspiciousBehaviorIndicatorIndicator `json:"indicator"`
}
type IdentityVerificationReportSignalsSuspiciousBehavior struct {
	// Array of objects representing individual factors that contributed to the calculated risk level.
	Indicators []*IdentityVerificationReportSignalsSuspiciousBehaviorIndicator `json:"indicators"`
	// Categorical assessment of the behavior risk.
	RiskLevel IdentityVerificationReportSignalsSuspiciousBehaviorRiskLevel `json:"risk_level"`
}
type IdentityVerificationReportSignals struct {
	FraudulentDocument *IdentityVerificationReportSignalsFraudulentDocument `json:"fraudulent_document,omitempty"`
	FraudulentEmail    *IdentityVerificationReportSignalsFraudulentEmail    `json:"fraudulent_email,omitempty"`
	FraudulentPerson   *IdentityVerificationReportSignalsFraudulentPerson   `json:"fraudulent_person,omitempty"`
	FraudulentPhone    *IdentityVerificationReportSignalsFraudulentPhone    `json:"fraudulent_phone,omitempty"`
	FraudulentSelfie   *IdentityVerificationReportSignalsFraudulentSelfie   `json:"fraudulent_selfie,omitempty"`
	SuspiciousBehavior *IdentityVerificationReportSignalsSuspiciousBehavior `json:"suspicious_behavior,omitempty"`
}

// A VerificationReport is the result of an attempt to collect and verify data from a user.
// The collection of verification checks performed is determined from the `type` and `options`
// parameters used. You can find the result of each verification check performed in the
// appropriate sub-resource: `document`, `id_number`, `selfie`.
//
// Each VerificationReport contains a copy of any data collected by the user as well as
// reference IDs which can be used to access collected images through the [FileUpload](https://docs.stripe.com/api/files)
// API. To configure and create VerificationReports, use the
// [VerificationSession](https://docs.stripe.com/api/identity/verification_sessions) API.
//
// Related guide: [Accessing verification results](https://docs.stripe.com/identity/verification-sessions#results).
type IdentityVerificationReport struct {
	APIResource
	// A string to reference this user. This can be a customer ID, a session ID, or similar, and can be used to reconcile this verification with your internal systems.
	ClientReferenceID string `json:"client_reference_id"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Result from a document check
	Document *IdentityVerificationReportDocument `json:"document,omitempty"`
	// Result from a email check
	Email *IdentityVerificationReportEmail `json:"email,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Result from an id_number check
	IDNumber *IdentityVerificationReportIDNumber `json:"id_number,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// String representing the object's type. Objects of the same type share the same value.
	Object  string                             `json:"object"`
	Options *IdentityVerificationReportOptions `json:"options,omitempty"`
	// Result from a phone check
	Phone *IdentityVerificationReportPhone `json:"phone,omitempty"`
	// Result from a selfie check
	Selfie  *IdentityVerificationReportSelfie  `json:"selfie,omitempty"`
	Signals *IdentityVerificationReportSignals `json:"signals,omitempty"`
	// Type of report.
	Type IdentityVerificationReportType `json:"type"`
	// The configuration token of a verification flow from the dashboard.
	VerificationFlow string `json:"verification_flow,omitempty"`
	// ID of the VerificationSession that created this report.
	VerificationSession string `json:"verification_session"`
}

// IdentityVerificationReportList is a list of VerificationReports as retrieved from a list endpoint.
type IdentityVerificationReportList struct {
	APIResource
	ListMeta
	Data []*IdentityVerificationReport `json:"data"`
}

// UnmarshalJSON handles deserialization of an IdentityVerificationReport.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (i *IdentityVerificationReport) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		i.ID = id
		return nil
	}

	type identityVerificationReport IdentityVerificationReport
	var v identityVerificationReport
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*i = IdentityVerificationReport(v)
	return nil
}
