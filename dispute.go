//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// List of eligibility types that are included in `enhanced_evidence`.
type DisputeEnhancedEligibilityType string

// List of values that DisputeEnhancedEligibilityType can take
const (
	DisputeEnhancedEligibilityTypeMastercardCompliance    DisputeEnhancedEligibilityType = "mastercard_compliance"
	DisputeEnhancedEligibilityTypeVisaCompellingEvidence3 DisputeEnhancedEligibilityType = "visa_compelling_evidence_3"
	DisputeEnhancedEligibilityTypeVisaCompliance          DisputeEnhancedEligibilityType = "visa_compliance"
)

// Categorization of disputed payment.
type DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionMerchandiseOrServices string

// List of values that DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionMerchandiseOrServices can take
const (
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionMerchandiseOrServicesMerchandise DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionMerchandiseOrServices = "merchandise"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionMerchandiseOrServicesServices    DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionMerchandiseOrServices = "services"
)

// If the dispute was eligible for appeal, whether the appeal was submitted manually, with Smart Disputes, or not submitted.
type DisputeEvidenceDetailsAppealMethod string

// List of values that DisputeEvidenceDetailsAppealMethod can take
const (
	DisputeEvidenceDetailsAppealMethodManual        DisputeEvidenceDetailsAppealMethod = "manual"
	DisputeEvidenceDetailsAppealMethodNotApplicable DisputeEvidenceDetailsAppealMethod = "not_applicable"
	DisputeEvidenceDetailsAppealMethodNotSubmitted  DisputeEvidenceDetailsAppealMethod = "not_submitted"
	DisputeEvidenceDetailsAppealMethodSmartDisputes DisputeEvidenceDetailsAppealMethod = "smart_disputes"
)

// Mastercard compliance eligibility status.
type DisputeEvidenceDetailsEnhancedEligibilityMastercardComplianceStatus string

// List of values that DisputeEvidenceDetailsEnhancedEligibilityMastercardComplianceStatus can take
const (
	DisputeEvidenceDetailsEnhancedEligibilityMastercardComplianceStatusFeeAcknowledged            DisputeEvidenceDetailsEnhancedEligibilityMastercardComplianceStatus = "fee_acknowledged"
	DisputeEvidenceDetailsEnhancedEligibilityMastercardComplianceStatusRequiresFeeAcknowledgement DisputeEvidenceDetailsEnhancedEligibilityMastercardComplianceStatus = "requires_fee_acknowledgement"
)

// List of actions required to qualify dispute for Visa Compelling Evidence 3.0 evidence submission.
type DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredAction string

// List of values that DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredAction can take
const (
	DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredActionMissingCustomerIdentifiers                   DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredAction = "missing_customer_identifiers"
	DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredActionMissingDisputedTransactionDescription        DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredAction = "missing_disputed_transaction_description"
	DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredActionMissingMerchandiseOrServices                 DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredAction = "missing_merchandise_or_services"
	DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredActionMissingPriorUndisputedTransactionDescription DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredAction = "missing_prior_undisputed_transaction_description"
	DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredActionMissingPriorUndisputedTransactions           DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredAction = "missing_prior_undisputed_transactions"
)

// Visa Compelling Evidence 3.0 eligibility status.
type DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3Status string

// List of values that DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3Status can take
const (
	DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3StatusNotQualified   DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3Status = "not_qualified"
	DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3StatusQualified      DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3Status = "qualified"
	DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3StatusRequiresAction DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3Status = "requires_action"
)

// Visa compliance eligibility status.
type DisputeEvidenceDetailsEnhancedEligibilityVisaComplianceStatus string

// List of values that DisputeEvidenceDetailsEnhancedEligibilityVisaComplianceStatus can take
const (
	DisputeEvidenceDetailsEnhancedEligibilityVisaComplianceStatusFeeAcknowledged            DisputeEvidenceDetailsEnhancedEligibilityVisaComplianceStatus = "fee_acknowledged"
	DisputeEvidenceDetailsEnhancedEligibilityVisaComplianceStatusRequiresFeeAcknowledgement DisputeEvidenceDetailsEnhancedEligibilityVisaComplianceStatus = "requires_fee_acknowledgement"
)

// Whether the dispute was submitted manually, with Smart Disputes, or not submitted.
type DisputeEvidenceDetailsSubmissionMethod string

// List of values that DisputeEvidenceDetailsSubmissionMethod can take
const (
	DisputeEvidenceDetailsSubmissionMethodManual        DisputeEvidenceDetailsSubmissionMethod = "manual"
	DisputeEvidenceDetailsSubmissionMethodNotSubmitted  DisputeEvidenceDetailsSubmissionMethod = "not_submitted"
	DisputeEvidenceDetailsSubmissionMethodSmartDisputes DisputeEvidenceDetailsSubmissionMethod = "smart_disputes"
)

// Intended submission method for the dispute.
type DisputeIntendedSubmissionMethod string

// List of values that DisputeIntendedSubmissionMethod can take
const (
	DisputeIntendedSubmissionMethodManual              DisputeIntendedSubmissionMethod = "manual"
	DisputeIntendedSubmissionMethodPreferManual        DisputeIntendedSubmissionMethod = "prefer_manual"
	DisputeIntendedSubmissionMethodPreferSmartDisputes DisputeIntendedSubmissionMethod = "prefer_smart_disputes"
	DisputeIntendedSubmissionMethodSmartDisputes       DisputeIntendedSubmissionMethod = "smart_disputes"
)

// The AmazonPay dispute type, chargeback or claim
type DisputePaymentMethodDetailsAmazonPayDisputeType string

// List of values that DisputePaymentMethodDetailsAmazonPayDisputeType can take
const (
	DisputePaymentMethodDetailsAmazonPayDisputeTypeChargeback DisputePaymentMethodDetailsAmazonPayDisputeType = "chargeback"
	DisputePaymentMethodDetailsAmazonPayDisputeTypeClaim      DisputePaymentMethodDetailsAmazonPayDisputeType = "claim"
)

// The type of dispute opened. Different case types may have varying fees and financial impact.
type DisputePaymentMethodDetailsCardCaseType string

// List of values that DisputePaymentMethodDetailsCardCaseType can take
const (
	DisputePaymentMethodDetailsCardCaseTypeBlock      DisputePaymentMethodDetailsCardCaseType = "block"
	DisputePaymentMethodDetailsCardCaseTypeChargeback DisputePaymentMethodDetailsCardCaseType = "chargeback"
	DisputePaymentMethodDetailsCardCaseTypeCompliance DisputePaymentMethodDetailsCardCaseType = "compliance"
	DisputePaymentMethodDetailsCardCaseTypeInquiry    DisputePaymentMethodDetailsCardCaseType = "inquiry"
	DisputePaymentMethodDetailsCardCaseTypeResolution DisputePaymentMethodDetailsCardCaseType = "resolution"
)

// Payment method type.
type DisputePaymentMethodDetailsType string

// List of values that DisputePaymentMethodDetailsType can take
const (
	DisputePaymentMethodDetailsTypeAmazonPay DisputePaymentMethodDetailsType = "amazon_pay"
	DisputePaymentMethodDetailsTypeCard      DisputePaymentMethodDetailsType = "card"
	DisputePaymentMethodDetailsTypeKlarna    DisputePaymentMethodDetailsType = "klarna"
	DisputePaymentMethodDetailsTypePaypal    DisputePaymentMethodDetailsType = "paypal"
)

// Reason given by cardholder for dispute. Possible values are `bank_cannot_process`, `check_returned`, `credit_not_processed`, `customer_initiated`, `debit_not_authorized`, `duplicate`, `fraudulent`, `general`, `incorrect_account_details`, `insufficient_funds`, `noncompliant`, `product_not_received`, `product_unacceptable`, `subscription_canceled`, or `unrecognized`. Learn more about [dispute reasons](https://docs.stripe.com/disputes/categories).
type DisputeReason string

// List of values that DisputeReason can take
const (
	DisputeReasonBankCannotProcess       DisputeReason = "bank_cannot_process"
	DisputeReasonCheckReturned           DisputeReason = "check_returned"
	DisputeReasonCreditNotProcessed      DisputeReason = "credit_not_processed"
	DisputeReasonCustomerInitiated       DisputeReason = "customer_initiated"
	DisputeReasonDebitNotAuthorized      DisputeReason = "debit_not_authorized"
	DisputeReasonDuplicate               DisputeReason = "duplicate"
	DisputeReasonFraudulent              DisputeReason = "fraudulent"
	DisputeReasonGeneral                 DisputeReason = "general"
	DisputeReasonIncorrectAccountDetails DisputeReason = "incorrect_account_details"
	DisputeReasonInsufficientFunds       DisputeReason = "insufficient_funds"
	DisputeReasonNoncompliant            DisputeReason = "noncompliant"
	DisputeReasonProductNotReceived      DisputeReason = "product_not_received"
	DisputeReasonProductUnacceptable     DisputeReason = "product_unacceptable"
	DisputeReasonSubscriptionCanceled    DisputeReason = "subscription_canceled"
	DisputeReasonUnrecognized            DisputeReason = "unrecognized"
)

// Smart Disputes auto representment packet availability status.
type DisputeSmartDisputesStatus string

// List of values that DisputeSmartDisputesStatus can take
const (
	DisputeSmartDisputesStatusAvailable        DisputeSmartDisputesStatus = "available"
	DisputeSmartDisputesStatusProcessing       DisputeSmartDisputesStatus = "processing"
	DisputeSmartDisputesStatusRequiresEvidence DisputeSmartDisputesStatus = "requires_evidence"
	DisputeSmartDisputesStatusUnavailable      DisputeSmartDisputesStatus = "unavailable"
)

// The current status of a dispute. Possible values include:`warning_needs_response`, `warning_under_review`, `warning_closed`, `needs_response`, `under_review`, `appeal_needs_response`, `appeal_under_review`, `won`, `lost`, or `prevented`.
type DisputeStatus string

// List of values that DisputeStatus can take
const (
	DisputeStatusAppealNeedsResponse  DisputeStatus = "appeal_needs_response"
	DisputeStatusAppealUnderReview    DisputeStatus = "appeal_under_review"
	DisputeStatusLost                 DisputeStatus = "lost"
	DisputeStatusNeedsResponse        DisputeStatus = "needs_response"
	DisputeStatusPrevented            DisputeStatus = "prevented"
	DisputeStatusUnderReview          DisputeStatus = "under_review"
	DisputeStatusWarningClosed        DisputeStatus = "warning_closed"
	DisputeStatusWarningNeedsResponse DisputeStatus = "warning_needs_response"
	DisputeStatusWarningUnderReview   DisputeStatus = "warning_under_review"
	DisputeStatusWon                  DisputeStatus = "won"
)

// Returns a list of your disputes.
type DisputeListParams struct {
	ListParams `form:"*"`
	// Only return disputes associated to the charge specified by this charge ID.
	Charge *string `form:"charge" json:"charge,omitempty"`
	// Only return disputes that were created during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return disputes that were created during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Only return disputes associated to the PaymentIntent specified by this PaymentIntent ID.
	PaymentIntent *string `form:"payment_intent" json:"payment_intent,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *DisputeListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves the dispute with the given ID.
type DisputeParams struct {
	Params `form:"*"`
	// If not countering the full disputed amount, specify an alternate amount, less than or equal to the disputed amount.
	AmountToCounter *int64 `form:"amount_to_counter" json:"amount_to_counter,omitempty"`
	// Evidence to upload, to respond to a dispute. Updating any field in the hash will submit all fields in the hash for review. The combined character count of all fields is limited to 150,000.
	Evidence *DisputeEvidenceParams `form:"evidence" json:"evidence,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Intended submission method for the dispute.
	IntendedSubmissionMethod *string `form:"intended_submission_method" json:"intended_submission_method,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Whether to immediately submit evidence to the bank. If `false`, evidence is staged on the dispute. Staged evidence is visible in the API and Dashboard, and can be submitted to the bank by making another request with this attribute set to `true` (the default).
	Submit      *bool                     `form:"submit" json:"submit,omitempty"`
	UnsetFields []DisputeParamsUnsetField `form:"-" json:"-"`
}

// DisputeParamsUnsetField is the list of fields that can be cleared/unset on DisputeParams.
type DisputeParamsUnsetField string

const (
	DisputeParamsUnsetFieldMetadata DisputeParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeParams) AddUnsetField(field DisputeParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *DisputeParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *DisputeParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Evidence for a card dispute appeal.
type DisputeEvidenceAppealCardParams struct {
	// An explanation of the reason for filing the appeal.
	ReasonForFiling *string `form:"reason_for_filing" json:"reason_for_filing,omitempty"`
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `dispute_evidence` to support the appeal.
	SupportingFiles []*string                                   `form:"supporting_files" json:"supporting_files,omitempty"`
	UnsetFields     []DisputeEvidenceAppealCardParamsUnsetField `form:"-" json:"-"`
}

// DisputeEvidenceAppealCardParamsUnsetField is the list of fields that can be cleared/unset on DisputeEvidenceAppealCardParams.
type DisputeEvidenceAppealCardParamsUnsetField string

const (
	DisputeEvidenceAppealCardParamsUnsetFieldReasonForFiling DisputeEvidenceAppealCardParamsUnsetField = "reason_for_filing"
	DisputeEvidenceAppealCardParamsUnsetFieldSupportingFiles DisputeEvidenceAppealCardParamsUnsetField = "supporting_files"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeEvidenceAppealCardParams) AddUnsetField(field DisputeEvidenceAppealCardParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Evidence to submit when appealing a dispute.
type DisputeEvidenceAppealParams struct {
	// Evidence for a card dispute appeal.
	Card        *DisputeEvidenceAppealCardParams        `form:"card" json:"card,omitempty"`
	UnsetFields []DisputeEvidenceAppealParamsUnsetField `form:"-" json:"-"`
}

// DisputeEvidenceAppealParamsUnsetField is the list of fields that can be cleared/unset on DisputeEvidenceAppealParams.
type DisputeEvidenceAppealParamsUnsetField string

const (
	DisputeEvidenceAppealParamsUnsetFieldCard DisputeEvidenceAppealParamsUnsetField = "card"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeEvidenceAppealParams) AddUnsetField(field DisputeEvidenceAppealParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Evidence provided for Mastercard compliance evidence submission.
type DisputeEvidenceEnhancedEvidenceMastercardComplianceParams struct {
	// A field acknowledging the fee incurred when countering a Mastercard compliance dispute. If this field is set to true, evidence can be submitted for the compliance dispute.
	FeeAcknowledged *bool `form:"fee_acknowledged" json:"fee_acknowledged,omitempty"`
}

// Disputed transaction details for Visa Compelling Evidence 3.0 evidence submission.
type DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParams struct {
	// User Account ID used to log into business platform. Must be recognizable by the user.
	CustomerAccountID *string `form:"customer_account_id" json:"customer_account_id,omitempty"`
	// Unique identifier of the cardholder's device derived from a combination of at least two hardware and software attributes. Must be at least 20 characters.
	CustomerDeviceFingerprint *string `form:"customer_device_fingerprint" json:"customer_device_fingerprint,omitempty"`
	// Unique identifier of the cardholder's device such as a device serial number (e.g., International Mobile Equipment Identity [IMEI]). Must be at least 15 characters.
	CustomerDeviceID *string `form:"customer_device_id" json:"customer_device_id,omitempty"`
	// The email address of the customer.
	CustomerEmailAddress *string `form:"customer_email_address" json:"customer_email_address,omitempty"`
	// The IP address that the customer used when making the purchase.
	CustomerPurchaseIP *string `form:"customer_purchase_ip" json:"customer_purchase_ip,omitempty"`
	// Categorization of disputed payment.
	MerchandiseOrServices *string `form:"merchandise_or_services" json:"merchandise_or_services,omitempty"`
	// A description of the product or service that was sold.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
	// The address to which a physical product was shipped. All fields are required for Visa Compelling Evidence 3.0 evidence submission.
	ShippingAddress *AddressParams                                                                              `form:"shipping_address" json:"shipping_address,omitempty"`
	UnsetFields     []DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField `form:"-" json:"-"`
}

// DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField is the list of fields that can be cleared/unset on DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParams.
type DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField string

const (
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerAccountID         DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_account_id"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerDeviceFingerprint DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_device_fingerprint"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerDeviceID          DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_device_id"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerEmailAddress      DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_email_address"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerPurchaseIP        DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_purchase_ip"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldProductDescription        DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "product_description"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParams) AddUnsetField(field DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// List of exactly two prior undisputed transaction objects for Visa Compelling Evidence 3.0 evidence submission.
type DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParams struct {
	// Stripe charge ID for the Visa Compelling Evidence 3.0 eligible prior charge.
	Charge *string `form:"charge" json:"charge"`
	// User Account ID used to log into business platform. Must be recognizable by the user.
	CustomerAccountID *string `form:"customer_account_id" json:"customer_account_id,omitempty"`
	// Unique identifier of the cardholder's device derived from a combination of at least two hardware and software attributes. Must be at least 20 characters.
	CustomerDeviceFingerprint *string `form:"customer_device_fingerprint" json:"customer_device_fingerprint,omitempty"`
	// Unique identifier of the cardholder's device such as a device serial number (e.g., International Mobile Equipment Identity [IMEI]). Must be at least 15 characters.
	CustomerDeviceID *string `form:"customer_device_id" json:"customer_device_id,omitempty"`
	// The email address of the customer.
	CustomerEmailAddress *string `form:"customer_email_address" json:"customer_email_address,omitempty"`
	// The IP address that the customer used when making the purchase.
	CustomerPurchaseIP *string `form:"customer_purchase_ip" json:"customer_purchase_ip,omitempty"`
	// A description of the product or service that was sold.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
	// The address to which a physical product was shipped. All fields are required for Visa Compelling Evidence 3.0 evidence submission.
	ShippingAddress *AddressParams                                                                                     `form:"shipping_address" json:"shipping_address,omitempty"`
	UnsetFields     []DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField `form:"-" json:"-"`
}

// DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField is the list of fields that can be cleared/unset on DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParams.
type DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField string

const (
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerAccountID         DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_account_id"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerDeviceFingerprint DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_device_fingerprint"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerDeviceID          DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_device_id"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerEmailAddress      DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_email_address"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerPurchaseIP        DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_purchase_ip"
	DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldProductDescription        DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "product_description"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParams) AddUnsetField(field DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Evidence provided for Visa Compelling Evidence 3.0 evidence submission.
type DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3Params struct {
	// Disputed transaction details for Visa Compelling Evidence 3.0 evidence submission.
	DisputedTransaction *DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParams `form:"disputed_transaction" json:"disputed_transaction,omitempty"`
	// List of exactly two prior undisputed transaction objects for Visa Compelling Evidence 3.0 evidence submission.
	PriorUndisputedTransactions []*DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParams `form:"prior_undisputed_transactions" json:"prior_undisputed_transactions,omitempty"`
}

// Evidence provided for Visa compliance evidence submission.
type DisputeEvidenceEnhancedEvidenceVisaComplianceParams struct {
	// A field acknowledging the fee incurred when countering a Visa compliance dispute. If this field is set to true, evidence can be submitted for the compliance dispute. Stripe collects a 500 USD (or local equivalent) amount to cover the network costs associated with resolving compliance disputes. Stripe refunds the 500 USD network fee if you win the dispute.
	FeeAcknowledged *bool `form:"fee_acknowledged" json:"fee_acknowledged,omitempty"`
}

// Additional evidence for qualifying evidence programs.
type DisputeEvidenceEnhancedEvidenceParams struct {
	// Evidence provided for Mastercard compliance evidence submission.
	MastercardCompliance *DisputeEvidenceEnhancedEvidenceMastercardComplianceParams `form:"mastercard_compliance" json:"mastercard_compliance,omitempty"`
	// Evidence provided for Visa Compelling Evidence 3.0 evidence submission.
	VisaCompellingEvidence3 *DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3Params `form:"visa_compelling_evidence_3" json:"visa_compelling_evidence_3,omitempty"`
	// Evidence provided for Visa compliance evidence submission.
	VisaCompliance *DisputeEvidenceEnhancedEvidenceVisaComplianceParams `form:"visa_compliance" json:"visa_compliance,omitempty"`
}

// Evidence to upload, to respond to a dispute. Updating any field in the hash will submit all fields in the hash for review. The combined character count of all fields is limited to 150,000.
type DisputeEvidenceParams struct {
	// Any server or activity logs showing proof that the customer accessed or downloaded the purchased digital product. This information should include IP addresses, corresponding timestamps, and any detailed recorded activity. Has a maximum character count of 20,000.
	AccessActivityLog *string `form:"access_activity_log" json:"access_activity_log,omitempty"`
	// Evidence to submit when appealing a dispute.
	Appeal *DisputeEvidenceAppealParams `form:"appeal" json:"appeal,omitempty"`
	// The billing address provided by the customer.
	BillingAddress *string `form:"billing_address" json:"billing_address,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Your subscription cancellation policy, as shown to the customer.
	CancellationPolicy *string `form:"cancellation_policy" json:"cancellation_policy,omitempty"`
	// An explanation of how and when the customer was shown your refund policy prior to purchase. Has a maximum character count of 20,000.
	CancellationPolicyDisclosure *string `form:"cancellation_policy_disclosure" json:"cancellation_policy_disclosure,omitempty"`
	// A justification for why the customer's subscription was not canceled. Has a maximum character count of 20,000.
	CancellationRebuttal *string `form:"cancellation_rebuttal" json:"cancellation_rebuttal,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Any communication with the customer that you feel is relevant to your case. Examples include emails proving that the customer received the product or service, or demonstrating their use of or satisfaction with the product or service.
	CustomerCommunication *string `form:"customer_communication" json:"customer_communication,omitempty"`
	// The email address of the customer.
	CustomerEmailAddress *string `form:"customer_email_address" json:"customer_email_address,omitempty"`
	// The name of the customer.
	CustomerName *string `form:"customer_name" json:"customer_name,omitempty"`
	// The IP address that the customer used when making the purchase.
	CustomerPurchaseIP *string `form:"customer_purchase_ip" json:"customer_purchase_ip,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) A relevant document or contract showing the customer's signature.
	CustomerSignature *string `form:"customer_signature" json:"customer_signature,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Documentation for the prior charge that can uniquely identify the charge, such as a receipt, shipping label, work order, etc. This document should be paired with a similar document from the disputed payment that proves the two payments are separate.
	DuplicateChargeDocumentation *string `form:"duplicate_charge_documentation" json:"duplicate_charge_documentation,omitempty"`
	// An explanation of the difference between the disputed charge versus the prior charge that appears to be a duplicate. Has a maximum character count of 20,000.
	DuplicateChargeExplanation *string `form:"duplicate_charge_explanation" json:"duplicate_charge_explanation,omitempty"`
	// The Stripe ID for the prior charge which appears to be a duplicate of the disputed charge.
	DuplicateChargeID *string `form:"duplicate_charge_id" json:"duplicate_charge_id,omitempty"`
	// Additional evidence for qualifying evidence programs.
	EnhancedEvidence *DisputeEvidenceEnhancedEvidenceParams `form:"enhanced_evidence" json:"enhanced_evidence,omitempty"`
	// A description of the product or service that was sold. Has a maximum character count of 20,000.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Any receipt or message sent to the customer notifying them of the charge.
	Receipt *string `form:"receipt" json:"receipt,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Your refund policy, as shown to the customer.
	RefundPolicy *string `form:"refund_policy" json:"refund_policy,omitempty"`
	// Documentation demonstrating that the customer was shown your refund policy prior to purchase. Has a maximum character count of 20,000.
	RefundPolicyDisclosure *string `form:"refund_policy_disclosure" json:"refund_policy_disclosure,omitempty"`
	// A justification for why the customer is not entitled to a refund. Has a maximum character count of 20,000.
	RefundRefusalExplanation *string `form:"refund_refusal_explanation" json:"refund_refusal_explanation,omitempty"`
	// The date on which the customer received or began receiving the purchased service, in a clear human-readable format.
	ServiceDate *string `form:"service_date" json:"service_date,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Documentation showing proof that a service was provided to the customer. This could include a copy of a signed contract, work order, or other form of written agreement.
	ServiceDocumentation *string `form:"service_documentation" json:"service_documentation,omitempty"`
	// The address to which a physical product was shipped. You should try to include as complete address information as possible.
	ShippingAddress *string `form:"shipping_address" json:"shipping_address,omitempty"`
	// The delivery service that shipped a physical product, such as Fedex, UPS, USPS, etc. If multiple carriers were used for this purchase, please separate them with commas.
	ShippingCarrier *string `form:"shipping_carrier" json:"shipping_carrier,omitempty"`
	// The date on which a physical product began its route to the shipping address, in a clear human-readable format.
	ShippingDate *string `form:"shipping_date" json:"shipping_date,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Documentation showing proof that a product was shipped to the customer at the same address the customer provided to you. This could include a copy of the shipment receipt, shipping label, etc. It should show the customer's full shipping address, if possible.
	ShippingDocumentation *string `form:"shipping_documentation" json:"shipping_documentation,omitempty"`
	// The tracking number for a physical product, obtained from the delivery service. If multiple tracking numbers were generated for this purchase, please separate them with commas.
	ShippingTrackingNumber *string `form:"shipping_tracking_number" json:"shipping_tracking_number,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Any additional evidence or statements.
	UncategorizedFile *string `form:"uncategorized_file" json:"uncategorized_file,omitempty"`
	// Any additional evidence or statements. Has a maximum character count of 20,000.
	UncategorizedText *string                           `form:"uncategorized_text" json:"uncategorized_text,omitempty"`
	UnsetFields       []DisputeEvidenceParamsUnsetField `form:"-" json:"-"`
}

// DisputeEvidenceParamsUnsetField is the list of fields that can be cleared/unset on DisputeEvidenceParams.
type DisputeEvidenceParamsUnsetField string

const (
	DisputeEvidenceParamsUnsetFieldAppeal           DisputeEvidenceParamsUnsetField = "appeal"
	DisputeEvidenceParamsUnsetFieldEnhancedEvidence DisputeEvidenceParamsUnsetField = "enhanced_evidence"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeEvidenceParams) AddUnsetField(field DisputeEvidenceParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Closing the dispute for a charge indicates that you do not have any evidence to submit and are essentially dismissing the dispute, acknowledging it as lost.
//
// The status of the dispute will change from needs_response to lost. Closing a dispute is irreversible.
type DisputeCloseParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand"`
}

// AddExpand appends a new field to expand.
func (p *DisputeCloseParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves the dispute with the given ID.
type DisputeRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *DisputeRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Evidence for a card dispute appeal.
type DisputeUpdateEvidenceAppealCardParams struct {
	// An explanation of the reason for filing the appeal.
	ReasonForFiling *string `form:"reason_for_filing" json:"reason_for_filing,omitempty"`
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `dispute_evidence` to support the appeal.
	SupportingFiles []*string                                         `form:"supporting_files" json:"supporting_files,omitempty"`
	UnsetFields     []DisputeUpdateEvidenceAppealCardParamsUnsetField `form:"-" json:"-"`
}

// DisputeUpdateEvidenceAppealCardParamsUnsetField is the list of fields that can be cleared/unset on DisputeUpdateEvidenceAppealCardParams.
type DisputeUpdateEvidenceAppealCardParamsUnsetField string

const (
	DisputeUpdateEvidenceAppealCardParamsUnsetFieldReasonForFiling DisputeUpdateEvidenceAppealCardParamsUnsetField = "reason_for_filing"
	DisputeUpdateEvidenceAppealCardParamsUnsetFieldSupportingFiles DisputeUpdateEvidenceAppealCardParamsUnsetField = "supporting_files"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeUpdateEvidenceAppealCardParams) AddUnsetField(field DisputeUpdateEvidenceAppealCardParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Evidence to submit when appealing a dispute.
type DisputeUpdateEvidenceAppealParams struct {
	// Evidence for a card dispute appeal.
	Card        *DisputeUpdateEvidenceAppealCardParams        `form:"card" json:"card,omitempty"`
	UnsetFields []DisputeUpdateEvidenceAppealParamsUnsetField `form:"-" json:"-"`
}

// DisputeUpdateEvidenceAppealParamsUnsetField is the list of fields that can be cleared/unset on DisputeUpdateEvidenceAppealParams.
type DisputeUpdateEvidenceAppealParamsUnsetField string

const (
	DisputeUpdateEvidenceAppealParamsUnsetFieldCard DisputeUpdateEvidenceAppealParamsUnsetField = "card"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeUpdateEvidenceAppealParams) AddUnsetField(field DisputeUpdateEvidenceAppealParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Evidence provided for Mastercard compliance evidence submission.
type DisputeUpdateEvidenceEnhancedEvidenceMastercardComplianceParams struct {
	// A field acknowledging the fee incurred when countering a Mastercard compliance dispute. If this field is set to true, evidence can be submitted for the compliance dispute.
	FeeAcknowledged *bool `form:"fee_acknowledged" json:"fee_acknowledged,omitempty"`
}

// Disputed transaction details for Visa Compelling Evidence 3.0 evidence submission.
type DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParams struct {
	// User Account ID used to log into business platform. Must be recognizable by the user.
	CustomerAccountID *string `form:"customer_account_id" json:"customer_account_id,omitempty"`
	// Unique identifier of the cardholder's device derived from a combination of at least two hardware and software attributes. Must be at least 20 characters.
	CustomerDeviceFingerprint *string `form:"customer_device_fingerprint" json:"customer_device_fingerprint,omitempty"`
	// Unique identifier of the cardholder's device such as a device serial number (e.g., International Mobile Equipment Identity [IMEI]). Must be at least 15 characters.
	CustomerDeviceID *string `form:"customer_device_id" json:"customer_device_id,omitempty"`
	// The email address of the customer.
	CustomerEmailAddress *string `form:"customer_email_address" json:"customer_email_address,omitempty"`
	// The IP address that the customer used when making the purchase.
	CustomerPurchaseIP *string `form:"customer_purchase_ip" json:"customer_purchase_ip,omitempty"`
	// Categorization of disputed payment.
	MerchandiseOrServices *string `form:"merchandise_or_services" json:"merchandise_or_services,omitempty"`
	// A description of the product or service that was sold.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
	// The address to which a physical product was shipped. All fields are required for Visa Compelling Evidence 3.0 evidence submission.
	ShippingAddress *AddressParams                                                                                    `form:"shipping_address" json:"shipping_address,omitempty"`
	UnsetFields     []DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField `form:"-" json:"-"`
}

// DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField is the list of fields that can be cleared/unset on DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParams.
type DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField string

const (
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerAccountID         DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_account_id"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerDeviceFingerprint DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_device_fingerprint"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerDeviceID          DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_device_id"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerEmailAddress      DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_email_address"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldCustomerPurchaseIP        DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "customer_purchase_ip"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetFieldProductDescription        DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField = "product_description"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParams) AddUnsetField(field DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// List of exactly two prior undisputed transaction objects for Visa Compelling Evidence 3.0 evidence submission.
type DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParams struct {
	// Stripe charge ID for the Visa Compelling Evidence 3.0 eligible prior charge.
	Charge *string `form:"charge" json:"charge"`
	// User Account ID used to log into business platform. Must be recognizable by the user.
	CustomerAccountID *string `form:"customer_account_id" json:"customer_account_id,omitempty"`
	// Unique identifier of the cardholder's device derived from a combination of at least two hardware and software attributes. Must be at least 20 characters.
	CustomerDeviceFingerprint *string `form:"customer_device_fingerprint" json:"customer_device_fingerprint,omitempty"`
	// Unique identifier of the cardholder's device such as a device serial number (e.g., International Mobile Equipment Identity [IMEI]). Must be at least 15 characters.
	CustomerDeviceID *string `form:"customer_device_id" json:"customer_device_id,omitempty"`
	// The email address of the customer.
	CustomerEmailAddress *string `form:"customer_email_address" json:"customer_email_address,omitempty"`
	// The IP address that the customer used when making the purchase.
	CustomerPurchaseIP *string `form:"customer_purchase_ip" json:"customer_purchase_ip,omitempty"`
	// A description of the product or service that was sold.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
	// The address to which a physical product was shipped. All fields are required for Visa Compelling Evidence 3.0 evidence submission.
	ShippingAddress *AddressParams                                                                                           `form:"shipping_address" json:"shipping_address,omitempty"`
	UnsetFields     []DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField `form:"-" json:"-"`
}

// DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField is the list of fields that can be cleared/unset on DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParams.
type DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField string

const (
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerAccountID         DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_account_id"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerDeviceFingerprint DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_device_fingerprint"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerDeviceID          DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_device_id"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerEmailAddress      DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_email_address"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldCustomerPurchaseIP        DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "customer_purchase_ip"
	DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetFieldProductDescription        DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField = "product_description"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParams) AddUnsetField(field DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Evidence provided for Visa Compelling Evidence 3.0 evidence submission.
type DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3Params struct {
	// Disputed transaction details for Visa Compelling Evidence 3.0 evidence submission.
	DisputedTransaction *DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionParams `form:"disputed_transaction" json:"disputed_transaction,omitempty"`
	// List of exactly two prior undisputed transaction objects for Visa Compelling Evidence 3.0 evidence submission.
	PriorUndisputedTransactions []*DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransactionParams `form:"prior_undisputed_transactions" json:"prior_undisputed_transactions,omitempty"`
}

// Evidence provided for Visa compliance evidence submission.
type DisputeUpdateEvidenceEnhancedEvidenceVisaComplianceParams struct {
	// A field acknowledging the fee incurred when countering a Visa compliance dispute. If this field is set to true, evidence can be submitted for the compliance dispute. Stripe collects a 500 USD (or local equivalent) amount to cover the network costs associated with resolving compliance disputes. Stripe refunds the 500 USD network fee if you win the dispute.
	FeeAcknowledged *bool `form:"fee_acknowledged" json:"fee_acknowledged,omitempty"`
}

// Additional evidence for qualifying evidence programs.
type DisputeUpdateEvidenceEnhancedEvidenceParams struct {
	// Evidence provided for Mastercard compliance evidence submission.
	MastercardCompliance *DisputeUpdateEvidenceEnhancedEvidenceMastercardComplianceParams `form:"mastercard_compliance" json:"mastercard_compliance,omitempty"`
	// Evidence provided for Visa Compelling Evidence 3.0 evidence submission.
	VisaCompellingEvidence3 *DisputeUpdateEvidenceEnhancedEvidenceVisaCompellingEvidence3Params `form:"visa_compelling_evidence_3" json:"visa_compelling_evidence_3,omitempty"`
	// Evidence provided for Visa compliance evidence submission.
	VisaCompliance *DisputeUpdateEvidenceEnhancedEvidenceVisaComplianceParams `form:"visa_compliance" json:"visa_compliance,omitempty"`
}

// Evidence to upload, to respond to a dispute. Updating any field in the hash will submit all fields in the hash for review. The combined character count of all fields is limited to 150,000.
type DisputeUpdateEvidenceParams struct {
	// Any server or activity logs showing proof that the customer accessed or downloaded the purchased digital product. This information should include IP addresses, corresponding timestamps, and any detailed recorded activity. Has a maximum character count of 20,000.
	AccessActivityLog *string `form:"access_activity_log" json:"access_activity_log,omitempty"`
	// Evidence to submit when appealing a dispute.
	Appeal *DisputeUpdateEvidenceAppealParams `form:"appeal" json:"appeal,omitempty"`
	// The billing address provided by the customer.
	BillingAddress *string `form:"billing_address" json:"billing_address,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Your subscription cancellation policy, as shown to the customer.
	CancellationPolicy *string `form:"cancellation_policy" json:"cancellation_policy,omitempty"`
	// An explanation of how and when the customer was shown your refund policy prior to purchase. Has a maximum character count of 20,000.
	CancellationPolicyDisclosure *string `form:"cancellation_policy_disclosure" json:"cancellation_policy_disclosure,omitempty"`
	// A justification for why the customer's subscription was not canceled. Has a maximum character count of 20,000.
	CancellationRebuttal *string `form:"cancellation_rebuttal" json:"cancellation_rebuttal,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Any communication with the customer that you feel is relevant to your case. Examples include emails proving that the customer received the product or service, or demonstrating their use of or satisfaction with the product or service.
	CustomerCommunication *string `form:"customer_communication" json:"customer_communication,omitempty"`
	// The email address of the customer.
	CustomerEmailAddress *string `form:"customer_email_address" json:"customer_email_address,omitempty"`
	// The name of the customer.
	CustomerName *string `form:"customer_name" json:"customer_name,omitempty"`
	// The IP address that the customer used when making the purchase.
	CustomerPurchaseIP *string `form:"customer_purchase_ip" json:"customer_purchase_ip,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) A relevant document or contract showing the customer's signature.
	CustomerSignature *string `form:"customer_signature" json:"customer_signature,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Documentation for the prior charge that can uniquely identify the charge, such as a receipt, shipping label, work order, etc. This document should be paired with a similar document from the disputed payment that proves the two payments are separate.
	DuplicateChargeDocumentation *string `form:"duplicate_charge_documentation" json:"duplicate_charge_documentation,omitempty"`
	// An explanation of the difference between the disputed charge versus the prior charge that appears to be a duplicate. Has a maximum character count of 20,000.
	DuplicateChargeExplanation *string `form:"duplicate_charge_explanation" json:"duplicate_charge_explanation,omitempty"`
	// The Stripe ID for the prior charge which appears to be a duplicate of the disputed charge.
	DuplicateChargeID *string `form:"duplicate_charge_id" json:"duplicate_charge_id,omitempty"`
	// Additional evidence for qualifying evidence programs.
	EnhancedEvidence *DisputeUpdateEvidenceEnhancedEvidenceParams `form:"enhanced_evidence" json:"enhanced_evidence,omitempty"`
	// A description of the product or service that was sold. Has a maximum character count of 20,000.
	ProductDescription *string `form:"product_description" json:"product_description,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Any receipt or message sent to the customer notifying them of the charge.
	Receipt *string `form:"receipt" json:"receipt,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Your refund policy, as shown to the customer.
	RefundPolicy *string `form:"refund_policy" json:"refund_policy,omitempty"`
	// Documentation demonstrating that the customer was shown your refund policy prior to purchase. Has a maximum character count of 20,000.
	RefundPolicyDisclosure *string `form:"refund_policy_disclosure" json:"refund_policy_disclosure,omitempty"`
	// A justification for why the customer is not entitled to a refund. Has a maximum character count of 20,000.
	RefundRefusalExplanation *string `form:"refund_refusal_explanation" json:"refund_refusal_explanation,omitempty"`
	// The date on which the customer received or began receiving the purchased service, in a clear human-readable format.
	ServiceDate *string `form:"service_date" json:"service_date,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Documentation showing proof that a service was provided to the customer. This could include a copy of a signed contract, work order, or other form of written agreement.
	ServiceDocumentation *string `form:"service_documentation" json:"service_documentation,omitempty"`
	// The address to which a physical product was shipped. You should try to include as complete address information as possible.
	ShippingAddress *string `form:"shipping_address" json:"shipping_address,omitempty"`
	// The delivery service that shipped a physical product, such as Fedex, UPS, USPS, etc. If multiple carriers were used for this purchase, please separate them with commas.
	ShippingCarrier *string `form:"shipping_carrier" json:"shipping_carrier,omitempty"`
	// The date on which a physical product began its route to the shipping address, in a clear human-readable format.
	ShippingDate *string `form:"shipping_date" json:"shipping_date,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Documentation showing proof that a product was shipped to the customer at the same address the customer provided to you. This could include a copy of the shipment receipt, shipping label, etc. It should show the customer's full shipping address, if possible.
	ShippingDocumentation *string `form:"shipping_documentation" json:"shipping_documentation,omitempty"`
	// The tracking number for a physical product, obtained from the delivery service. If multiple tracking numbers were generated for this purchase, please separate them with commas.
	ShippingTrackingNumber *string `form:"shipping_tracking_number" json:"shipping_tracking_number,omitempty"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Any additional evidence or statements.
	UncategorizedFile *string `form:"uncategorized_file" json:"uncategorized_file,omitempty"`
	// Any additional evidence or statements. Has a maximum character count of 20,000.
	UncategorizedText *string                                 `form:"uncategorized_text" json:"uncategorized_text,omitempty"`
	UnsetFields       []DisputeUpdateEvidenceParamsUnsetField `form:"-" json:"-"`
}

// DisputeUpdateEvidenceParamsUnsetField is the list of fields that can be cleared/unset on DisputeUpdateEvidenceParams.
type DisputeUpdateEvidenceParamsUnsetField string

const (
	DisputeUpdateEvidenceParamsUnsetFieldAppeal           DisputeUpdateEvidenceParamsUnsetField = "appeal"
	DisputeUpdateEvidenceParamsUnsetFieldEnhancedEvidence DisputeUpdateEvidenceParamsUnsetField = "enhanced_evidence"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeUpdateEvidenceParams) AddUnsetField(field DisputeUpdateEvidenceParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// When you get a dispute, contacting your customer is always the best first step. If that doesn't work, you can submit evidence to help us resolve the dispute in your favor. You can do this in your [dashboard](https://dashboard.stripe.com/disputes), but if you prefer, you can use the API to submit evidence programmatically.
//
// Depending on your dispute type, different evidence fields will give you a better chance of winning your dispute. To figure out which evidence fields to provide, see our [guide to dispute types](https://docs.stripe.com/docs/disputes/categories).
type DisputeUpdateParams struct {
	Params `form:"*"`
	// If not countering the full disputed amount, specify an alternate amount, less than or equal to the disputed amount.
	AmountToCounter *int64 `form:"amount_to_counter" json:"amount_to_counter,omitempty"`
	// Evidence to upload, to respond to a dispute. Updating any field in the hash will submit all fields in the hash for review. The combined character count of all fields is limited to 150,000.
	Evidence *DisputeUpdateEvidenceParams `form:"evidence" json:"evidence,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Intended submission method for the dispute.
	IntendedSubmissionMethod *string `form:"intended_submission_method" json:"intended_submission_method,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Whether to immediately submit evidence to the bank. If `false`, evidence is staged on the dispute. Staged evidence is visible in the API and Dashboard, and can be submitted to the bank by making another request with this attribute set to `true` (the default).
	Submit      *bool                           `form:"submit" json:"submit,omitempty"`
	UnsetFields []DisputeUpdateParamsUnsetField `form:"-" json:"-"`
}

// DisputeUpdateParamsUnsetField is the list of fields that can be cleared/unset on DisputeUpdateParams.
type DisputeUpdateParamsUnsetField string

const (
	DisputeUpdateParamsUnsetFieldMetadata DisputeUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *DisputeUpdateParams) AddUnsetField(field DisputeUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *DisputeUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *DisputeUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type DisputeEvidenceAppealCard struct {
	// The reason for filing the appeal.
	ReasonForFiling string `json:"reason_for_filing,omitempty"`
	// One or more document IDs returned by a [file upload](https://docs.stripe.com/api#create_file) with a `purpose` value of `dispute_evidence` to support the appeal.
	SupportingFiles []string `json:"supporting_files,omitempty"`
}

// Appeal evidence submitted during the appeal stage.
type DisputeEvidenceAppeal struct {
	Card *DisputeEvidenceAppealCard `json:"card,omitempty"`
}
type DisputeEvidenceEnhancedEvidenceMastercardCompliance struct {
	// A field acknowledging the fee incurred when countering a Mastercard compliance dispute. If this field is set to true, evidence can be submitted for the compliance dispute.
	FeeAcknowledged bool `json:"fee_acknowledged"`
}

// Disputed transaction details for Visa Compelling Evidence 3.0 evidence submission.
type DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransaction struct {
	// User Account ID used to log into business platform. Must be recognizable by the user.
	CustomerAccountID string `json:"customer_account_id"`
	// Unique identifier of the cardholder's device derived from a combination of at least two hardware and software attributes. Must be at least 20 characters.
	CustomerDeviceFingerprint string `json:"customer_device_fingerprint"`
	// Unique identifier of the cardholder's device such as a device serial number (e.g., International Mobile Equipment Identity [IMEI]). Must be at least 15 characters.
	CustomerDeviceID string `json:"customer_device_id"`
	// The email address of the customer.
	CustomerEmailAddress string `json:"customer_email_address"`
	// The IP address that the customer used when making the purchase.
	CustomerPurchaseIP string `json:"customer_purchase_ip"`
	// Categorization of disputed payment.
	MerchandiseOrServices DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransactionMerchandiseOrServices `json:"merchandise_or_services"`
	// A description of the product or service that was sold.
	ProductDescription string `json:"product_description"`
	// The address to which a physical product was shipped. All fields are required for Visa Compelling Evidence 3.0 evidence submission.
	ShippingAddress *Address `json:"shipping_address"`
}

// List of exactly two prior undisputed transaction objects for Visa Compelling Evidence 3.0 evidence submission.
type DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransaction struct {
	// Stripe charge ID for the Visa Compelling Evidence 3.0 eligible prior charge.
	Charge string `json:"charge"`
	// User Account ID used to log into business platform. Must be recognizable by the user.
	CustomerAccountID string `json:"customer_account_id"`
	// Unique identifier of the cardholder's device derived from a combination of at least two hardware and software attributes. Must be at least 20 characters.
	CustomerDeviceFingerprint string `json:"customer_device_fingerprint"`
	// Unique identifier of the cardholder's device such as a device serial number (e.g., International Mobile Equipment Identity [IMEI]). Must be at least 15 characters.
	CustomerDeviceID string `json:"customer_device_id"`
	// The email address of the customer.
	CustomerEmailAddress string `json:"customer_email_address"`
	// The IP address that the customer used when making the purchase.
	CustomerPurchaseIP string `json:"customer_purchase_ip"`
	// A description of the product or service that was sold.
	ProductDescription string `json:"product_description"`
	// The address to which a physical product was shipped. All fields are required for Visa Compelling Evidence 3.0 evidence submission.
	ShippingAddress *Address `json:"shipping_address"`
}
type DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3 struct {
	// Disputed transaction details for Visa Compelling Evidence 3.0 evidence submission.
	DisputedTransaction *DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3DisputedTransaction `json:"disputed_transaction"`
	// List of exactly two prior undisputed transaction objects for Visa Compelling Evidence 3.0 evidence submission.
	PriorUndisputedTransactions []*DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3PriorUndisputedTransaction `json:"prior_undisputed_transactions"`
}
type DisputeEvidenceEnhancedEvidenceVisaCompliance struct {
	// A field acknowledging the fee incurred when countering a Visa compliance dispute. If this field is set to true, evidence can be submitted for the compliance dispute. Stripe collects a 500 USD (or local equivalent) amount to cover the network costs associated with resolving compliance disputes. Stripe refunds the 500 USD network fee if you win the dispute.
	FeeAcknowledged bool `json:"fee_acknowledged"`
}
type DisputeEvidenceEnhancedEvidence struct {
	MastercardCompliance    *DisputeEvidenceEnhancedEvidenceMastercardCompliance    `json:"mastercard_compliance,omitempty"`
	VisaCompellingEvidence3 *DisputeEvidenceEnhancedEvidenceVisaCompellingEvidence3 `json:"visa_compelling_evidence_3,omitempty"`
	VisaCompliance          *DisputeEvidenceEnhancedEvidenceVisaCompliance          `json:"visa_compliance,omitempty"`
}
type DisputeEvidence struct {
	// Any server or activity logs showing proof that the customer accessed or downloaded the purchased digital product. This information should include IP addresses, corresponding timestamps, and any detailed recorded activity.
	AccessActivityLog string `json:"access_activity_log"`
	// Appeal evidence submitted during the appeal stage.
	Appeal *DisputeEvidenceAppeal `json:"appeal"`
	// The billing address provided by the customer.
	BillingAddress string `json:"billing_address"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Your subscription cancellation policy, as shown to the customer.
	CancellationPolicy *File `json:"cancellation_policy"`
	// An explanation of how and when the customer was shown your refund policy prior to purchase.
	CancellationPolicyDisclosure string `json:"cancellation_policy_disclosure"`
	// A justification for why the customer's subscription was not canceled.
	CancellationRebuttal string `json:"cancellation_rebuttal"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Any communication with the customer that you feel is relevant to your case. Examples include emails proving that the customer received the product or service, or demonstrating their use of or satisfaction with the product or service.
	CustomerCommunication *File `json:"customer_communication"`
	// The email address of the customer.
	CustomerEmailAddress string `json:"customer_email_address"`
	// The name of the customer.
	CustomerName string `json:"customer_name"`
	// The IP address that the customer used when making the purchase.
	CustomerPurchaseIP string `json:"customer_purchase_ip"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) A relevant document or contract showing the customer's signature.
	CustomerSignature *File `json:"customer_signature"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Documentation for the prior charge that can uniquely identify the charge, such as a receipt, shipping label, work order, etc. This document should be paired with a similar document from the disputed payment that proves the two payments are separate.
	DuplicateChargeDocumentation *File `json:"duplicate_charge_documentation"`
	// An explanation of the difference between the disputed charge versus the prior charge that appears to be a duplicate.
	DuplicateChargeExplanation string `json:"duplicate_charge_explanation"`
	// The Stripe ID for the prior charge which appears to be a duplicate of the disputed charge.
	DuplicateChargeID string                           `json:"duplicate_charge_id"`
	EnhancedEvidence  *DisputeEvidenceEnhancedEvidence `json:"enhanced_evidence"`
	// A description of the product or service that was sold.
	ProductDescription string `json:"product_description"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Any receipt or message sent to the customer notifying them of the charge.
	Receipt *File `json:"receipt"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Your refund policy, as shown to the customer.
	RefundPolicy *File `json:"refund_policy"`
	// Documentation demonstrating that the customer was shown your refund policy prior to purchase.
	RefundPolicyDisclosure string `json:"refund_policy_disclosure"`
	// A justification for why the customer is not entitled to a refund.
	RefundRefusalExplanation string `json:"refund_refusal_explanation"`
	// The date on which the customer received or began receiving the purchased service, in a clear human-readable format.
	ServiceDate string `json:"service_date"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Documentation showing proof that a service was provided to the customer. This could include a copy of a signed contract, work order, or other form of written agreement.
	ServiceDocumentation *File `json:"service_documentation"`
	// The address to which a physical product was shipped. You should try to include as complete address information as possible.
	ShippingAddress string `json:"shipping_address"`
	// The delivery service that shipped a physical product, such as Fedex, UPS, USPS, etc. If multiple carriers were used for this purchase, please separate them with commas.
	ShippingCarrier string `json:"shipping_carrier"`
	// The date on which a physical product began its route to the shipping address, in a clear human-readable format.
	ShippingDate string `json:"shipping_date"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Documentation showing proof that a product was shipped to the customer at the same address the customer provided to you. This could include a copy of the shipment receipt, shipping label, etc. It should show the customer's full shipping address, if possible.
	ShippingDocumentation *File `json:"shipping_documentation"`
	// The tracking number for a physical product, obtained from the delivery service. If multiple tracking numbers were generated for this purchase, please separate them with commas.
	ShippingTrackingNumber string `json:"shipping_tracking_number"`
	// (ID of a [file upload](https://stripe.com/docs/guides/file-upload)) Any additional evidence or statements.
	UncategorizedFile *File `json:"uncategorized_file"`
	// Any additional evidence or statements.
	UncategorizedText string `json:"uncategorized_text"`
}
type DisputeEvidenceDetailsEnhancedEligibilityMastercardCompliance struct {
	// Mastercard compliance eligibility status.
	Status DisputeEvidenceDetailsEnhancedEligibilityMastercardComplianceStatus `json:"status"`
}
type DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3 struct {
	// List of actions required to qualify dispute for Visa Compelling Evidence 3.0 evidence submission.
	RequiredActions []DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3RequiredAction `json:"required_actions"`
	// Visa Compelling Evidence 3.0 eligibility status.
	Status DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3Status `json:"status"`
}
type DisputeEvidenceDetailsEnhancedEligibilityVisaCompliance struct {
	// Visa compliance eligibility status.
	Status DisputeEvidenceDetailsEnhancedEligibilityVisaComplianceStatus `json:"status"`
}
type DisputeEvidenceDetailsEnhancedEligibility struct {
	MastercardCompliance    *DisputeEvidenceDetailsEnhancedEligibilityMastercardCompliance    `json:"mastercard_compliance,omitempty"`
	VisaCompellingEvidence3 *DisputeEvidenceDetailsEnhancedEligibilityVisaCompellingEvidence3 `json:"visa_compelling_evidence_3,omitempty"`
	VisaCompliance          *DisputeEvidenceDetailsEnhancedEligibilityVisaCompliance          `json:"visa_compliance,omitempty"`
}
type DisputeEvidenceDetails struct {
	// If the dispute was eligible for appeal, whether the appeal was submitted manually, with Smart Disputes, or not submitted.
	AppealMethod DisputeEvidenceDetailsAppealMethod `json:"appeal_method,omitempty"`
	// Date by which evidence must be submitted in order to successfully challenge dispute. Will be 0 if the customer's bank or credit card company doesn't allow a response for this particular dispute.
	DueBy               int64                                      `json:"due_by"`
	EnhancedEligibility *DisputeEvidenceDetailsEnhancedEligibility `json:"enhanced_eligibility"`
	// Whether evidence has been staged for this dispute.
	HasEvidence bool `json:"has_evidence"`
	// Whether the last evidence submission was submitted past the due date. Defaults to `false` if no evidence submissions have occurred. If `true`, then delivery of the latest evidence is *not* guaranteed.
	PastDue bool `json:"past_due"`
	// The number of times evidence has been submitted. Typically, you may only submit evidence once.
	SubmissionCount int64 `json:"submission_count"`
	// Whether the dispute was submitted manually, with Smart Disputes, or not submitted.
	SubmissionMethod DisputeEvidenceDetailsSubmissionMethod `json:"submission_method"`
}
type DisputePaymentMethodDetailsAmazonPay struct {
	// The AmazonPay dispute type, chargeback or claim
	DisputeType DisputePaymentMethodDetailsAmazonPayDisputeType `json:"dispute_type"`
}
type DisputePaymentMethodDetailsCard struct {
	// Card brand. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `jcb`, `link`, `mastercard`, `unionpay`, `visa` or `unknown`.
	Brand string `json:"brand"`
	// The type of dispute opened. Different case types may have varying fees and financial impact.
	CaseType DisputePaymentMethodDetailsCardCaseType `json:"case_type"`
	// Identifies which network this charge was processed on. Can be `amex`, `cartes_bancaires`, `diners`, `discover`, `eftpos_au`, `interac`, `jcb`, `link`, `mastercard`, `unionpay`, `visa`, or `unknown`.
	Network string `json:"network"`
	// The card network's specific dispute reason code, which maps to one of Stripe's primary dispute categories to simplify response guidance. The [Network code map](https://stripe.com/docs/disputes/categories#network-code-map) lists all available dispute reason codes by network.
	NetworkReasonCode string `json:"network_reason_code"`
}
type DisputePaymentMethodDetailsKlarna struct {
	// Chargeback loss reason mapped by Stripe from Klarna's chargeback loss reason
	ChargebackLossReasonCode string `json:"chargeback_loss_reason_code,omitempty"`
	// The ID of the dispute in Klarna.
	DisputeID string `json:"dispute_id,omitempty"`
	// The reason for the dispute as defined by Klarna
	ReasonCode string `json:"reason_code"`
}
type DisputePaymentMethodDetailsPaypal struct {
	// The ID of the dispute in PayPal.
	CaseID string `json:"case_id"`
	// The reason for the dispute as defined by PayPal
	ReasonCode string `json:"reason_code"`
}
type DisputePaymentMethodDetails struct {
	AmazonPay *DisputePaymentMethodDetailsAmazonPay `json:"amazon_pay,omitempty"`
	Card      *DisputePaymentMethodDetailsCard      `json:"card,omitempty"`
	Klarna    *DisputePaymentMethodDetailsKlarna    `json:"klarna,omitempty"`
	Paypal    *DisputePaymentMethodDetailsPaypal    `json:"paypal,omitempty"`
	// Payment method type.
	Type DisputePaymentMethodDetailsType `json:"type"`
}
type DisputeSmartDisputes struct {
	// Evidence that could be provided to improve the Smart Disputes packet
	RecommendedEvidence [][]string `json:"recommended_evidence"`
	// Smart Disputes auto representment packet availability status.
	Status DisputeSmartDisputesStatus `json:"status"`
}

// A dispute occurs when a customer questions your charge with their card issuer.
// When this happens, you have the opportunity to respond to the dispute with
// evidence that shows that the charge is legitimate.
//
// Related guide: [Disputes and fraud](https://docs.stripe.com/disputes)
type Dispute struct {
	APIResource
	// Disputed amount. Usually the amount of the charge, but it can differ (usually because of currency fluctuation or because only part of the order is disputed).
	Amount int64 `json:"amount"`
	// The amount you want to contest, in the dispute's currency. Setting this to less than the full dispute amount means accepting the loss on the remaining amount. If not specified, the entire disputed amount is contested.
	AmountToCounter int64 `json:"amount_to_counter,omitempty"`
	// List of balance transactions that show funds withdrawn and reinstated to your Stripe account as a result of this dispute.
	BalanceTransactions []*BalanceTransaction `json:"balance_transactions"`
	// ID of the charge that's disputed.
	Charge *Charge `json:"charge"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// List of eligibility types that are included in `enhanced_evidence`.
	EnhancedEligibilityTypes []DisputeEnhancedEligibilityType `json:"enhanced_eligibility_types"`
	Evidence                 *DisputeEvidence                 `json:"evidence"`
	EvidenceDetails          *DisputeEvidenceDetails          `json:"evidence_details"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Intended submission method for the dispute.
	IntendedSubmissionMethod DisputeIntendedSubmissionMethod `json:"intended_submission_method"`
	// If true, it's still possible to refund the disputed payment. After the payment has been fully refunded, no further funds are withdrawn from your Stripe account as a result of this dispute.
	IsChargeRefundable bool `json:"is_charge_refundable"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// Network-dependent reason code for the dispute.
	NetworkReasonCode string `json:"network_reason_code,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// ID of the PaymentIntent that's disputed.
	PaymentIntent        *PaymentIntent               `json:"payment_intent"`
	PaymentMethodDetails *DisputePaymentMethodDetails `json:"payment_method_details,omitempty"`
	// The PaymentRecord corresponding to the charge that is disputed. This field is populated only for payments with a corresponding PaymentRecord. Otherwise, it is null.
	PaymentRecord *PaymentRecord `json:"payment_record,omitempty"`
	// Reason given by cardholder for dispute. Possible values are `bank_cannot_process`, `check_returned`, `credit_not_processed`, `customer_initiated`, `debit_not_authorized`, `duplicate`, `fraudulent`, `general`, `incorrect_account_details`, `insufficient_funds`, `noncompliant`, `product_not_received`, `product_unacceptable`, `subscription_canceled`, or `unrecognized`. Learn more about [dispute reasons](https://docs.stripe.com/disputes/categories).
	Reason        DisputeReason         `json:"reason"`
	SmartDisputes *DisputeSmartDisputes `json:"smart_disputes,omitempty"`
	// The current status of a dispute. Possible values include:`warning_needs_response`, `warning_under_review`, `warning_closed`, `needs_response`, `under_review`, `appeal_needs_response`, `appeal_under_review`, `won`, `lost`, or `prevented`.
	Status DisputeStatus `json:"status"`
}

// DisputeList is a list of Disputes as retrieved from a list endpoint.
type DisputeList struct {
	APIResource
	ListMeta
	Data []*Dispute `json:"data"`
}

// UnmarshalJSON handles deserialization of a Dispute.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (d *Dispute) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		d.ID = id
		return nil
	}

	type dispute Dispute
	var v dispute
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*d = Dispute(v)
	return nil
}
