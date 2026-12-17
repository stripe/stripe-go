//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// The mandate includes the type of customer acceptance information, such as: `online` or `offline`.
type MandateCustomerAcceptanceType string

// List of values that MandateCustomerAcceptanceType can take
const (
	MandateCustomerAcceptanceTypeOffline MandateCustomerAcceptanceType = "offline"
	MandateCustomerAcceptanceTypeOnline  MandateCustomerAcceptanceType = "online"
)

// List of Stripe products where this mandate can be selected automatically.
type MandatePaymentMethodDetailsACSSDebitDefaultFor string

// List of values that MandatePaymentMethodDetailsACSSDebitDefaultFor can take
const (
	MandatePaymentMethodDetailsACSSDebitDefaultForInvoice      MandatePaymentMethodDetailsACSSDebitDefaultFor = "invoice"
	MandatePaymentMethodDetailsACSSDebitDefaultForSubscription MandatePaymentMethodDetailsACSSDebitDefaultFor = "subscription"
)

// Payment schedule for the mandate.
type MandatePaymentMethodDetailsACSSDebitPaymentSchedule string

// List of values that MandatePaymentMethodDetailsACSSDebitPaymentSchedule can take
const (
	MandatePaymentMethodDetailsACSSDebitPaymentScheduleCombined MandatePaymentMethodDetailsACSSDebitPaymentSchedule = "combined"
	MandatePaymentMethodDetailsACSSDebitPaymentScheduleInterval MandatePaymentMethodDetailsACSSDebitPaymentSchedule = "interval"
	MandatePaymentMethodDetailsACSSDebitPaymentScheduleSporadic MandatePaymentMethodDetailsACSSDebitPaymentSchedule = "sporadic"
)

// Transaction type of the mandate.
type MandatePaymentMethodDetailsACSSDebitTransactionType string

// List of values that MandatePaymentMethodDetailsACSSDebitTransactionType can take
const (
	MandatePaymentMethodDetailsACSSDebitTransactionTypeBusiness MandatePaymentMethodDetailsACSSDebitTransactionType = "business"
	MandatePaymentMethodDetailsACSSDebitTransactionTypePersonal MandatePaymentMethodDetailsACSSDebitTransactionType = "personal"
)

// The status of the mandate on the Bacs network. Can be one of `pending`, `revoked`, `refused`, or `accepted`.
type MandatePaymentMethodDetailsBACSDebitNetworkStatus string

// List of values that MandatePaymentMethodDetailsBACSDebitNetworkStatus can take
const (
	MandatePaymentMethodDetailsBACSDebitNetworkStatusAccepted MandatePaymentMethodDetailsBACSDebitNetworkStatus = "accepted"
	MandatePaymentMethodDetailsBACSDebitNetworkStatusPending  MandatePaymentMethodDetailsBACSDebitNetworkStatus = "pending"
	MandatePaymentMethodDetailsBACSDebitNetworkStatusRefused  MandatePaymentMethodDetailsBACSDebitNetworkStatus = "refused"
	MandatePaymentMethodDetailsBACSDebitNetworkStatusRevoked  MandatePaymentMethodDetailsBACSDebitNetworkStatus = "revoked"
)

// When the mandate is revoked on the Bacs network this field displays the reason for the revocation.
type MandatePaymentMethodDetailsBACSDebitRevocationReason string

// List of values that MandatePaymentMethodDetailsBACSDebitRevocationReason can take
const (
	MandatePaymentMethodDetailsBACSDebitRevocationReasonAccountClosed         MandatePaymentMethodDetailsBACSDebitRevocationReason = "account_closed"
	MandatePaymentMethodDetailsBACSDebitRevocationReasonBankAccountRestricted MandatePaymentMethodDetailsBACSDebitRevocationReason = "bank_account_restricted"
	MandatePaymentMethodDetailsBACSDebitRevocationReasonBankOwnershipChanged  MandatePaymentMethodDetailsBACSDebitRevocationReason = "bank_ownership_changed"
	MandatePaymentMethodDetailsBACSDebitRevocationReasonCouldNotProcess       MandatePaymentMethodDetailsBACSDebitRevocationReason = "could_not_process"
	MandatePaymentMethodDetailsBACSDebitRevocationReasonDebitNotAuthorized    MandatePaymentMethodDetailsBACSDebitRevocationReason = "debit_not_authorized"
)

// Type of the mandate.
type MandatePaymentMethodDetailsBLIKType string

// List of values that MandatePaymentMethodDetailsBLIKType can take
const (
	MandatePaymentMethodDetailsBLIKTypeOffSession MandatePaymentMethodDetailsBLIKType = "off_session"
)

// Whether the registered amount is fixed or a maximum.
type MandatePaymentMethodDetailsCardIndiaAmountType string

// List of values that MandatePaymentMethodDetailsCardIndiaAmountType can take
const (
	MandatePaymentMethodDetailsCardIndiaAmountTypeFixed   MandatePaymentMethodDetailsCardIndiaAmountType = "fixed"
	MandatePaymentMethodDetailsCardIndiaAmountTypeMaximum MandatePaymentMethodDetailsCardIndiaAmountType = "maximum"
)

// The reason why the mandate has an `inactive` status. This field is only populated if the mandate is inactive.
type MandatePaymentMethodDetailsCardIndiaInactiveReason string

// List of values that MandatePaymentMethodDetailsCardIndiaInactiveReason can take
const (
	MandatePaymentMethodDetailsCardIndiaInactiveReasonCanceled             MandatePaymentMethodDetailsCardIndiaInactiveReason = "canceled"
	MandatePaymentMethodDetailsCardIndiaInactiveReasonCardNotSupported     MandatePaymentMethodDetailsCardIndiaInactiveReason = "card_not_supported"
	MandatePaymentMethodDetailsCardIndiaInactiveReasonCurrencyNotSupported MandatePaymentMethodDetailsCardIndiaInactiveReason = "currency_not_supported"
	MandatePaymentMethodDetailsCardIndiaInactiveReasonExpired              MandatePaymentMethodDetailsCardIndiaInactiveReason = "expired"
	MandatePaymentMethodDetailsCardIndiaInactiveReasonIssuerNotSupported   MandatePaymentMethodDetailsCardIndiaInactiveReason = "issuer_not_supported"
	MandatePaymentMethodDetailsCardIndiaInactiveReasonProcessingError      MandatePaymentMethodDetailsCardIndiaInactiveReason = "processing_error"
	MandatePaymentMethodDetailsCardIndiaInactiveReasonUndetermined         MandatePaymentMethodDetailsCardIndiaInactiveReason = "undetermined"
)

// The registered payment interval. This can differ from the interval originally requested.
type MandatePaymentMethodDetailsCardIndiaInterval string

// List of values that MandatePaymentMethodDetailsCardIndiaInterval can take
const (
	MandatePaymentMethodDetailsCardIndiaIntervalDay      MandatePaymentMethodDetailsCardIndiaInterval = "day"
	MandatePaymentMethodDetailsCardIndiaIntervalMonth    MandatePaymentMethodDetailsCardIndiaInterval = "month"
	MandatePaymentMethodDetailsCardIndiaIntervalSporadic MandatePaymentMethodDetailsCardIndiaInterval = "sporadic"
	MandatePaymentMethodDetailsCardIndiaIntervalWeek     MandatePaymentMethodDetailsCardIndiaInterval = "week"
	MandatePaymentMethodDetailsCardIndiaIntervalYear     MandatePaymentMethodDetailsCardIndiaInterval = "year"
)

// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
type MandatePaymentMethodDetailsPaytoAmountType string

// List of values that MandatePaymentMethodDetailsPaytoAmountType can take
const (
	MandatePaymentMethodDetailsPaytoAmountTypeFixed   MandatePaymentMethodDetailsPaytoAmountType = "fixed"
	MandatePaymentMethodDetailsPaytoAmountTypeMaximum MandatePaymentMethodDetailsPaytoAmountType = "maximum"
)

// The periodicity at which payments will be collected. Defaults to `adhoc`.
type MandatePaymentMethodDetailsPaytoPaymentSchedule string

// List of values that MandatePaymentMethodDetailsPaytoPaymentSchedule can take
const (
	MandatePaymentMethodDetailsPaytoPaymentScheduleAdhoc       MandatePaymentMethodDetailsPaytoPaymentSchedule = "adhoc"
	MandatePaymentMethodDetailsPaytoPaymentScheduleAnnual      MandatePaymentMethodDetailsPaytoPaymentSchedule = "annual"
	MandatePaymentMethodDetailsPaytoPaymentScheduleDaily       MandatePaymentMethodDetailsPaytoPaymentSchedule = "daily"
	MandatePaymentMethodDetailsPaytoPaymentScheduleFortnightly MandatePaymentMethodDetailsPaytoPaymentSchedule = "fortnightly"
	MandatePaymentMethodDetailsPaytoPaymentScheduleMonthly     MandatePaymentMethodDetailsPaytoPaymentSchedule = "monthly"
	MandatePaymentMethodDetailsPaytoPaymentScheduleQuarterly   MandatePaymentMethodDetailsPaytoPaymentSchedule = "quarterly"
	MandatePaymentMethodDetailsPaytoPaymentScheduleSemiAnnual  MandatePaymentMethodDetailsPaytoPaymentSchedule = "semi_annual"
	MandatePaymentMethodDetailsPaytoPaymentScheduleWeekly      MandatePaymentMethodDetailsPaytoPaymentSchedule = "weekly"
)

// The purpose for which payments are made. Has a default value based on your merchant category code.
type MandatePaymentMethodDetailsPaytoPurpose string

// List of values that MandatePaymentMethodDetailsPaytoPurpose can take
const (
	MandatePaymentMethodDetailsPaytoPurposeDependantSupport MandatePaymentMethodDetailsPaytoPurpose = "dependant_support"
	MandatePaymentMethodDetailsPaytoPurposeGovernment       MandatePaymentMethodDetailsPaytoPurpose = "government"
	MandatePaymentMethodDetailsPaytoPurposeLoan             MandatePaymentMethodDetailsPaytoPurpose = "loan"
	MandatePaymentMethodDetailsPaytoPurposeMortgage         MandatePaymentMethodDetailsPaytoPurpose = "mortgage"
	MandatePaymentMethodDetailsPaytoPurposeOther            MandatePaymentMethodDetailsPaytoPurpose = "other"
	MandatePaymentMethodDetailsPaytoPurposePension          MandatePaymentMethodDetailsPaytoPurpose = "pension"
	MandatePaymentMethodDetailsPaytoPurposePersonal         MandatePaymentMethodDetailsPaytoPurpose = "personal"
	MandatePaymentMethodDetailsPaytoPurposeRetail           MandatePaymentMethodDetailsPaytoPurpose = "retail"
	MandatePaymentMethodDetailsPaytoPurposeSalary           MandatePaymentMethodDetailsPaytoPurpose = "salary"
	MandatePaymentMethodDetailsPaytoPurposeTax              MandatePaymentMethodDetailsPaytoPurpose = "tax"
	MandatePaymentMethodDetailsPaytoPurposeUtility          MandatePaymentMethodDetailsPaytoPurpose = "utility"
)

// Determines if the amount includes the IOF tax.
type MandatePaymentMethodDetailsPixAmountIncludesIof string

// List of values that MandatePaymentMethodDetailsPixAmountIncludesIof can take
const (
	MandatePaymentMethodDetailsPixAmountIncludesIofAlways MandatePaymentMethodDetailsPixAmountIncludesIof = "always"
	MandatePaymentMethodDetailsPixAmountIncludesIofNever  MandatePaymentMethodDetailsPixAmountIncludesIof = "never"
)

// Type of amount.
type MandatePaymentMethodDetailsPixAmountType string

// List of values that MandatePaymentMethodDetailsPixAmountType can take
const (
	MandatePaymentMethodDetailsPixAmountTypeFixed   MandatePaymentMethodDetailsPixAmountType = "fixed"
	MandatePaymentMethodDetailsPixAmountTypeMaximum MandatePaymentMethodDetailsPixAmountType = "maximum"
)

// Schedule at which the future payments will be charged.
type MandatePaymentMethodDetailsPixPaymentSchedule string

// List of values that MandatePaymentMethodDetailsPixPaymentSchedule can take
const (
	MandatePaymentMethodDetailsPixPaymentScheduleHalfyearly MandatePaymentMethodDetailsPixPaymentSchedule = "halfyearly"
	MandatePaymentMethodDetailsPixPaymentScheduleMonthly    MandatePaymentMethodDetailsPixPaymentSchedule = "monthly"
	MandatePaymentMethodDetailsPixPaymentScheduleQuarterly  MandatePaymentMethodDetailsPixPaymentSchedule = "quarterly"
	MandatePaymentMethodDetailsPixPaymentScheduleWeekly     MandatePaymentMethodDetailsPixPaymentSchedule = "weekly"
	MandatePaymentMethodDetailsPixPaymentScheduleYearly     MandatePaymentMethodDetailsPixPaymentSchedule = "yearly"
)

// This mandate corresponds with a specific payment method type. The `payment_method_details` includes an additional hash with the same name and contains mandate information that's specific to that payment method.
type MandatePaymentMethodDetailsType string

// List of values that MandatePaymentMethodDetailsType can take
const (
	MandatePaymentMethodDetailsTypeACSSDebit     MandatePaymentMethodDetailsType = "acss_debit"
	MandatePaymentMethodDetailsTypeAUBECSDebit   MandatePaymentMethodDetailsType = "au_becs_debit"
	MandatePaymentMethodDetailsTypeBACSDebit     MandatePaymentMethodDetailsType = "bacs_debit"
	MandatePaymentMethodDetailsTypeBLIK          MandatePaymentMethodDetailsType = "blik"
	MandatePaymentMethodDetailsTypeCard          MandatePaymentMethodDetailsType = "card"
	MandatePaymentMethodDetailsTypeLink          MandatePaymentMethodDetailsType = "link"
	MandatePaymentMethodDetailsTypeSEPADebit     MandatePaymentMethodDetailsType = "sepa_debit"
	MandatePaymentMethodDetailsTypeUSBankAccount MandatePaymentMethodDetailsType = "us_bank_account"
)

// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
type MandatePaymentMethodDetailsUpiAmountType string

// List of values that MandatePaymentMethodDetailsUpiAmountType can take
const (
	MandatePaymentMethodDetailsUpiAmountTypeFixed   MandatePaymentMethodDetailsUpiAmountType = "fixed"
	MandatePaymentMethodDetailsUpiAmountTypeMaximum MandatePaymentMethodDetailsUpiAmountType = "maximum"
)

// Mandate collection method
type MandatePaymentMethodDetailsUSBankAccountCollectionMethod string

// List of values that MandatePaymentMethodDetailsUSBankAccountCollectionMethod can take
const (
	MandatePaymentMethodDetailsUSBankAccountCollectionMethodPaper MandatePaymentMethodDetailsUSBankAccountCollectionMethod = "paper"
)

// The mandate status indicates whether or not you can use it to initiate a payment.
type MandateStatus string

// List of values that MandateStatus can take
const (
	MandateStatusActive   MandateStatus = "active"
	MandateStatusInactive MandateStatus = "inactive"
	MandateStatusPending  MandateStatus = "pending"
)

// The type of the mandate.
type MandateType string

// List of values that MandateType can take
const (
	MandateTypeMultiUse  MandateType = "multi_use"
	MandateTypeSingleUse MandateType = "single_use"
)

// Retrieves a list of Mandates for a given PaymentMethod.
type MandateListParams struct {
	ListParams `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The Stripe account ID that the mandates are intended for. Learn more about the [use case for connected accounts payments](https://docs.stripe.com/payments/connected-accounts).
	OnBehalfOf *string `form:"on_behalf_of" json:"on_behalf_of,omitempty"`
	// The ID of the payment method whose mandates you want to retrieve.
	PaymentMethod *string `form:"payment_method" json:"payment_method"`
	// The status of the mandates to retrieve. Status indicates whether or not you can use it to initiate a payment, and can have a value of `active`, `pending`, or `inactive`.
	Status *string `form:"status" json:"status"`
}

// AddExpand appends a new field to expand.
func (p *MandateListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves a Mandate object.
type MandateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *MandateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves a Mandate object.
type MandateRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *MandateRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

type MandateCustomerAcceptanceOffline struct{}
type MandateCustomerAcceptanceOnline struct {
	// The customer accepts the mandate from this IP address.
	IPAddress string `json:"ip_address"`
	// The customer accepts the mandate using the user agent of the browser.
	UserAgent string `json:"user_agent"`
}
type MandateCustomerAcceptance struct {
	// The time that the customer accepts the mandate.
	AcceptedAt int64                             `json:"accepted_at"`
	Offline    *MandateCustomerAcceptanceOffline `json:"offline,omitempty"`
	Online     *MandateCustomerAcceptanceOnline  `json:"online,omitempty"`
	// The mandate includes the type of customer acceptance information, such as: `online` or `offline`.
	Type MandateCustomerAcceptanceType `json:"type"`
}
type MandateMultiUse struct {
	// The amount of the payment on a multi use mandate.
	Amount int64 `json:"amount,omitempty"`
	// The currency of the payment on a multi use mandate.
	Currency Currency `json:"currency,omitempty"`
}
type MandatePaymentMethodDetailsACSSDebit struct {
	// List of Stripe products where this mandate can be selected automatically.
	DefaultFor []MandatePaymentMethodDetailsACSSDebitDefaultFor `json:"default_for,omitempty"`
	// Description of the interval. Only required if the 'payment_schedule' parameter is 'interval' or 'combined'.
	IntervalDescription string `json:"interval_description"`
	// Payment schedule for the mandate.
	PaymentSchedule MandatePaymentMethodDetailsACSSDebitPaymentSchedule `json:"payment_schedule"`
	// Transaction type of the mandate.
	TransactionType MandatePaymentMethodDetailsACSSDebitTransactionType `json:"transaction_type"`
}
type MandatePaymentMethodDetailsAeonPay struct{}
type MandatePaymentMethodDetailsAmazonPay struct{}
type MandatePaymentMethodDetailsAUBECSDebit struct {
	// The URL of the mandate. This URL generally contains sensitive information about the customer and should be shared with them exclusively.
	URL string `json:"url"`
}
type MandatePaymentMethodDetailsAuPay struct{}
type MandatePaymentMethodDetailsBACSDebit struct {
	// The display name for the account on this mandate.
	DisplayName string `json:"display_name"`
	// The status of the mandate on the Bacs network. Can be one of `pending`, `revoked`, `refused`, or `accepted`.
	NetworkStatus MandatePaymentMethodDetailsBACSDebitNetworkStatus `json:"network_status"`
	// The unique reference identifying the mandate on the Bacs network.
	Reference string `json:"reference"`
	// When the mandate is revoked on the Bacs network this field displays the reason for the revocation.
	RevocationReason MandatePaymentMethodDetailsBACSDebitRevocationReason `json:"revocation_reason"`
	// The service user number for the account on this mandate.
	ServiceUserNumber string `json:"service_user_number"`
	// The URL that will contain the mandate that the customer has signed.
	URL string `json:"url"`
}
type MandatePaymentMethodDetailsBLIK struct {
	// Date at which the mandate expires.
	ExpiresAt int64 `json:"expires_at"`
	// Type of the mandate.
	Type MandatePaymentMethodDetailsBLIKType `json:"type"`
}
type MandatePaymentMethodDetailsCardIndia struct {
	// The registered amount in the smallest currency unit. For a maximum amount mandate, this is the authorized ceiling.
	Amount int64 `json:"amount,omitempty"`
	// Whether the registered amount is fixed or a maximum.
	AmountType MandatePaymentMethodDetailsCardIndiaAmountType `json:"amount_type,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency,omitempty"`
	// The stored mandate description, before SIHub registration removes non-alphanumeric characters.
	Description string `json:"description,omitempty"`
	// The registered end date, represented as midnight in India Standard Time, if specified.
	EndDate int64 `json:"end_date,omitempty"`
	// The reason why the mandate has an `inactive` status. This field is only populated if the mandate is inactive.
	InactiveReason MandatePaymentMethodDetailsCardIndiaInactiveReason `json:"inactive_reason"`
	// The registered payment interval. This can differ from the interval originally requested.
	Interval MandatePaymentMethodDetailsCardIndiaInterval `json:"interval,omitempty"`
	// The number of intervals between registered payments. Null for sporadic mandates.
	IntervalCount int64 `json:"interval_count,omitempty"`
	// The reference registered for this mandate.
	Reference string `json:"reference,omitempty"`
	// The registered start date, represented as midnight in India Standard Time.
	StartDate int64 `json:"start_date,omitempty"`
}
type MandatePaymentMethodDetailsCard struct {
	India *MandatePaymentMethodDetailsCardIndia `json:"india,omitempty"`
}
type MandatePaymentMethodDetailsCashApp struct{}
type MandatePaymentMethodDetailsDbarai struct{}
type MandatePaymentMethodDetailsKakaoPay struct{}
type MandatePaymentMethodDetailsKlarna struct{}
type MandatePaymentMethodDetailsKrCard struct{}
type MandatePaymentMethodDetailsLink struct{}
type MandatePaymentMethodDetailsMerpay struct{}
type MandatePaymentMethodDetailsNaverPay struct{}
type MandatePaymentMethodDetailsNzBankAccount struct{}
type MandatePaymentMethodDetailsPaypal struct {
	// The PayPal Billing Agreement ID (BAID). This is an ID generated by PayPal which represents the mandate between the merchant and the customer.
	BillingAgreementID string `json:"billing_agreement_id"`
	// Uniquely identifies this particular PayPal account. You can use this attribute to check whether two PayPal accounts are the same.
	Fingerprint string `json:"fingerprint,omitempty"`
	// PayPal account PayerID. This identifier uniquely identifies the PayPal customer.
	PayerID string `json:"payer_id"`
	// Owner's verified email. Values are verified or provided by PayPal directly
	// (if supported) at the time of authorization or settlement. They cannot be set or mutated.
	VerifiedEmail string `json:"verified_email,omitempty"`
}
type MandatePaymentMethodDetailsPayto struct {
	// Amount that will be collected. It is required when `amount_type` is `fixed`.
	Amount int64 `json:"amount"`
	// The type of amount that will be collected. The amount charged must be exact or up to the value of `amount` param for `fixed` or `maximum` type respectively. Defaults to `maximum`.
	AmountType MandatePaymentMethodDetailsPaytoAmountType `json:"amount_type"`
	// Date, in YYYY-MM-DD format, after which payments will not be collected. Defaults to no end date.
	EndDate string `json:"end_date"`
	// The periodicity at which payments will be collected. Defaults to `adhoc`.
	PaymentSchedule MandatePaymentMethodDetailsPaytoPaymentSchedule `json:"payment_schedule"`
	// The number of payments that will be made during a payment period. Defaults to 1 except for when `payment_schedule` is `adhoc`. In that case, it defaults to no limit.
	PaymentsPerPeriod int64 `json:"payments_per_period"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose MandatePaymentMethodDetailsPaytoPurpose `json:"purpose"`
	// Date, in YYYY-MM-DD format, from which payments will be collected. Defaults to confirmation time.
	StartDate string `json:"start_date"`
}
type MandatePaymentMethodDetailsPix struct {
	// Determines if the amount includes the IOF tax.
	AmountIncludesIof MandatePaymentMethodDetailsPixAmountIncludesIof `json:"amount_includes_iof,omitempty"`
	// Type of amount.
	AmountType MandatePaymentMethodDetailsPixAmountType `json:"amount_type,omitempty"`
	// Date when the mandate expires and no further payments will be charged, in `YYYY-MM-DD`.
	EndDate string `json:"end_date,omitempty"`
	// Schedule at which the future payments will be charged.
	PaymentSchedule MandatePaymentMethodDetailsPixPaymentSchedule `json:"payment_schedule,omitempty"`
	// Subscription name displayed to buyers in their bank app.
	Reference string `json:"reference,omitempty"`
	// Start date of the mandate, in `YYYY-MM-DD`.
	StartDate string `json:"start_date,omitempty"`
}
type MandatePaymentMethodDetailsRakutenPay struct{}
type MandatePaymentMethodDetailsRevolutPay struct{}
type MandatePaymentMethodDetailsSEPADebit struct {
	// The unique reference of the mandate.
	Reference string `json:"reference"`
	// The URL of the mandate. This URL generally contains sensitive information about the customer and should be shared with them exclusively.
	URL string `json:"url"`
}
type MandatePaymentMethodDetailsSwish struct{}
type MandatePaymentMethodDetailsTossPay struct {
	// The buyer identifier provided by NICE for this Toss Pay account, when available.
	BuyerID string `json:"buyer_id"`
}
type MandatePaymentMethodDetailsTWINT struct{}
type MandatePaymentMethodDetailsUpi struct {
	// Amount to be charged for future payments.
	Amount int64 `json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType MandatePaymentMethodDetailsUpiAmountType `json:"amount_type"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description string `json:"description"`
	// End date of the mandate or subscription.
	EndDate int64 `json:"end_date"`
}
type MandatePaymentMethodDetailsUSBankAccount struct {
	// Mandate collection method
	CollectionMethod MandatePaymentMethodDetailsUSBankAccountCollectionMethod `json:"collection_method,omitempty"`
}
type MandatePaymentMethodDetailsVipps struct {
	// HTTPS URL where the customer can manage the agreement.
	ManagementURL string `json:"management_url,omitempty"`
	// Product name displayed when the customer approved the agreement.
	ProductName string `json:"product_name"`
}
type MandatePaymentMethodDetails struct {
	ACSSDebit     *MandatePaymentMethodDetailsACSSDebit     `json:"acss_debit,omitempty"`
	AeonPay       *MandatePaymentMethodDetailsAeonPay       `json:"aeon_pay,omitempty"`
	AmazonPay     *MandatePaymentMethodDetailsAmazonPay     `json:"amazon_pay,omitempty"`
	AUBECSDebit   *MandatePaymentMethodDetailsAUBECSDebit   `json:"au_becs_debit,omitempty"`
	AuPay         *MandatePaymentMethodDetailsAuPay         `json:"au_pay,omitempty"`
	BACSDebit     *MandatePaymentMethodDetailsBACSDebit     `json:"bacs_debit,omitempty"`
	BLIK          *MandatePaymentMethodDetailsBLIK          `json:"blik,omitempty"`
	Card          *MandatePaymentMethodDetailsCard          `json:"card,omitempty"`
	CashApp       *MandatePaymentMethodDetailsCashApp       `json:"cashapp,omitempty"`
	Dbarai        *MandatePaymentMethodDetailsDbarai        `json:"dbarai,omitempty"`
	KakaoPay      *MandatePaymentMethodDetailsKakaoPay      `json:"kakao_pay,omitempty"`
	Klarna        *MandatePaymentMethodDetailsKlarna        `json:"klarna,omitempty"`
	KrCard        *MandatePaymentMethodDetailsKrCard        `json:"kr_card,omitempty"`
	Link          *MandatePaymentMethodDetailsLink          `json:"link,omitempty"`
	Merpay        *MandatePaymentMethodDetailsMerpay        `json:"merpay,omitempty"`
	NaverPay      *MandatePaymentMethodDetailsNaverPay      `json:"naver_pay,omitempty"`
	NzBankAccount *MandatePaymentMethodDetailsNzBankAccount `json:"nz_bank_account,omitempty"`
	Paypal        *MandatePaymentMethodDetailsPaypal        `json:"paypal,omitempty"`
	Payto         *MandatePaymentMethodDetailsPayto         `json:"payto,omitempty"`
	Pix           *MandatePaymentMethodDetailsPix           `json:"pix,omitempty"`
	RakutenPay    *MandatePaymentMethodDetailsRakutenPay    `json:"rakuten_pay,omitempty"`
	RevolutPay    *MandatePaymentMethodDetailsRevolutPay    `json:"revolut_pay,omitempty"`
	SEPADebit     *MandatePaymentMethodDetailsSEPADebit     `json:"sepa_debit,omitempty"`
	Swish         *MandatePaymentMethodDetailsSwish         `json:"swish,omitempty"`
	TossPay       *MandatePaymentMethodDetailsTossPay       `json:"toss_pay,omitempty"`
	TWINT         *MandatePaymentMethodDetailsTWINT         `json:"twint,omitempty"`
	// This mandate corresponds with a specific payment method type. The `payment_method_details` includes an additional hash with the same name and contains mandate information that's specific to that payment method.
	Type          MandatePaymentMethodDetailsType           `json:"type"`
	Upi           *MandatePaymentMethodDetailsUpi           `json:"upi,omitempty"`
	USBankAccount *MandatePaymentMethodDetailsUSBankAccount `json:"us_bank_account,omitempty"`
	Vipps         *MandatePaymentMethodDetailsVipps         `json:"vipps,omitempty"`
}
type MandateSingleUse struct {
	// The amount of the payment on a single use mandate.
	Amount int64 `json:"amount"`
	// The currency of the payment on a single use mandate.
	Currency Currency `json:"currency"`
}

// A Mandate is a record of the permission that your customer gives you to debit their payment method.
type Mandate struct {
	APIResource
	CustomerAcceptance *MandateCustomerAcceptance `json:"customer_acceptance"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool             `json:"livemode"`
	MultiUse *MandateMultiUse `json:"multi_use,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The account (if any) that the mandate is intended for.
	OnBehalfOf string `json:"on_behalf_of,omitempty"`
	// ID of the payment method associated with this mandate.
	PaymentMethod        *PaymentMethod               `json:"payment_method"`
	PaymentMethodDetails *MandatePaymentMethodDetails `json:"payment_method_details"`
	SingleUse            *MandateSingleUse            `json:"single_use,omitempty"`
	// The mandate status indicates whether or not you can use it to initiate a payment.
	Status MandateStatus `json:"status"`
	// The type of the mandate.
	Type MandateType `json:"type"`
}

// MandateList is a list of Mandates as retrieved from a list endpoint.
type MandateList struct {
	APIResource
	ListMeta
	Data []*Mandate `json:"data"`
}

// UnmarshalJSON handles deserialization of a Mandate.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (m *Mandate) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		m.ID = id
		return nil
	}

	type mandate Mandate
	var v mandate
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*m = Mandate(v)
	return nil
}
