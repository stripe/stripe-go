//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// The type of the alternative reference (e.g., external_account for V1 external accounts).
type V2MoneyManagementPayoutMethodAlternativeReferenceType string

// List of values that V2MoneyManagementPayoutMethodAlternativeReferenceType can take
const (
	V2MoneyManagementPayoutMethodAlternativeReferenceTypeExternalAccount V2MoneyManagementPayoutMethodAlternativeReferenceType = "external_account"
	V2MoneyManagementPayoutMethodAlternativeReferenceTypePaymentMethod   V2MoneyManagementPayoutMethodAlternativeReferenceType = "payment_method"
)

// A set of available payout speeds for this payout method.
type V2MoneyManagementPayoutMethodAvailablePayoutSpeed string

// List of values that V2MoneyManagementPayoutMethodAvailablePayoutSpeed can take
const (
	V2MoneyManagementPayoutMethodAvailablePayoutSpeedInstant  V2MoneyManagementPayoutMethodAvailablePayoutSpeed = "instant"
	V2MoneyManagementPayoutMethodAvailablePayoutSpeedStandard V2MoneyManagementPayoutMethodAvailablePayoutSpeed = "standard"
)

// The type of bank account. `futsu` and `toza` are Japan-specific types.
type V2MoneyManagementPayoutMethodBankAccountBankAccountType string

// List of values that V2MoneyManagementPayoutMethodBankAccountBankAccountType can take
const (
	V2MoneyManagementPayoutMethodBankAccountBankAccountTypeChecking V2MoneyManagementPayoutMethodBankAccountBankAccountType = "checking"
	V2MoneyManagementPayoutMethodBankAccountBankAccountTypeFutsu    V2MoneyManagementPayoutMethodBankAccountBankAccountType = "futsu"
	V2MoneyManagementPayoutMethodBankAccountBankAccountTypeSavings  V2MoneyManagementPayoutMethodBankAccountBankAccountType = "savings"
	V2MoneyManagementPayoutMethodBankAccountBankAccountTypeToza     V2MoneyManagementPayoutMethodBankAccountBankAccountType = "toza"
)

// Which rail is being used to make an outbound money movement to this wallet.
type V2MoneyManagementPayoutMethodCryptoWalletNetwork string

// List of values that V2MoneyManagementPayoutMethodCryptoWalletNetwork can take
const (
	V2MoneyManagementPayoutMethodCryptoWalletNetworkArbitrum        V2MoneyManagementPayoutMethodCryptoWalletNetwork = "arbitrum"
	V2MoneyManagementPayoutMethodCryptoWalletNetworkAvalancheCChain V2MoneyManagementPayoutMethodCryptoWalletNetwork = "avalanche_c_chain"
	V2MoneyManagementPayoutMethodCryptoWalletNetworkBase            V2MoneyManagementPayoutMethodCryptoWalletNetwork = "base"
	V2MoneyManagementPayoutMethodCryptoWalletNetworkEthereum        V2MoneyManagementPayoutMethodCryptoWalletNetwork = "ethereum"
	V2MoneyManagementPayoutMethodCryptoWalletNetworkOptimism        V2MoneyManagementPayoutMethodCryptoWalletNetwork = "optimism"
	V2MoneyManagementPayoutMethodCryptoWalletNetworkPolygon         V2MoneyManagementPayoutMethodCryptoWalletNetwork = "polygon"
	V2MoneyManagementPayoutMethodCryptoWalletNetworkSolana          V2MoneyManagementPayoutMethodCryptoWalletNetwork = "solana"
	V2MoneyManagementPayoutMethodCryptoWalletNetworkStellar         V2MoneyManagementPayoutMethodCryptoWalletNetwork = "stellar"
	V2MoneyManagementPayoutMethodCryptoWalletNetworkTempo           V2MoneyManagementPayoutMethodCryptoWalletNetwork = "tempo"
)

// Open Enum. The type of payout method.
type V2MoneyManagementPayoutMethodType string

// List of values that V2MoneyManagementPayoutMethodType can take
const (
	V2MoneyManagementPayoutMethodTypeApplePay                     V2MoneyManagementPayoutMethodType = "apple_pay"
	V2MoneyManagementPayoutMethodTypeBankAccount                  V2MoneyManagementPayoutMethodType = "bank_account"
	V2MoneyManagementPayoutMethodTypeCard                         V2MoneyManagementPayoutMethodType = "card"
	V2MoneyManagementPayoutMethodTypeCheckSend                    V2MoneyManagementPayoutMethodType = "check_send"
	V2MoneyManagementPayoutMethodTypeCryptoWallet                 V2MoneyManagementPayoutMethodType = "crypto_wallet"
	V2MoneyManagementPayoutMethodTypeNetworkBusinessProfileWallet V2MoneyManagementPayoutMethodType = "network_business_profile_wallet"
	V2MoneyManagementPayoutMethodTypePix                          V2MoneyManagementPayoutMethodType = "pix"
)

// Payments status - used when sending OutboundPayments (sending funds to recipients).
// If disabled, enable the payout method by creating an OutboundSetupIntent using [`POST /v2/money_management/outbound_setup_intents`](https://docs.stripe.com/api/v2/money-management/outbound-setup-intents/create).
type V2MoneyManagementPayoutMethodUsageStatusPayments string

// List of values that V2MoneyManagementPayoutMethodUsageStatusPayments can take
const (
	V2MoneyManagementPayoutMethodUsageStatusPaymentsDisabled       V2MoneyManagementPayoutMethodUsageStatusPayments = "disabled"
	V2MoneyManagementPayoutMethodUsageStatusPaymentsEligible       V2MoneyManagementPayoutMethodUsageStatusPayments = "eligible"
	V2MoneyManagementPayoutMethodUsageStatusPaymentsIneligible     V2MoneyManagementPayoutMethodUsageStatusPayments = "ineligible"
	V2MoneyManagementPayoutMethodUsageStatusPaymentsInvalid        V2MoneyManagementPayoutMethodUsageStatusPayments = "invalid"
	V2MoneyManagementPayoutMethodUsageStatusPaymentsRequiresAction V2MoneyManagementPayoutMethodUsageStatusPayments = "requires_action"
)

// Transfers status - used when making an OutboundTransfer (sending funds to yourself).
// If disabled, enable the payout method by creating an OutboundSetupIntent using [`POST /v2/money_management/outbound_setup_intents`](https://docs.stripe.com/api/v2/money-management/outbound-setup-intents/create).
type V2MoneyManagementPayoutMethodUsageStatusTransfers string

// List of values that V2MoneyManagementPayoutMethodUsageStatusTransfers can take
const (
	V2MoneyManagementPayoutMethodUsageStatusTransfersDisabled       V2MoneyManagementPayoutMethodUsageStatusTransfers = "disabled"
	V2MoneyManagementPayoutMethodUsageStatusTransfersEligible       V2MoneyManagementPayoutMethodUsageStatusTransfers = "eligible"
	V2MoneyManagementPayoutMethodUsageStatusTransfersIneligible     V2MoneyManagementPayoutMethodUsageStatusTransfers = "ineligible"
	V2MoneyManagementPayoutMethodUsageStatusTransfersInvalid        V2MoneyManagementPayoutMethodUsageStatusTransfers = "invalid"
	V2MoneyManagementPayoutMethodUsageStatusTransfersRequiresAction V2MoneyManagementPayoutMethodUsageStatusTransfers = "requires_action"
)

// The alternative reference for this payout method, if it's a projected payout method.
type V2MoneyManagementPayoutMethodAlternativeReference struct {
	// The ID of the alternative resource being referenced.
	ID string `json:"id"`
	// The type of the alternative reference (e.g., external_account for V1 external accounts).
	Type V2MoneyManagementPayoutMethodAlternativeReferenceType `json:"type"`
}

// The PayoutMethodApplePay object details.
type V2MoneyManagementPayoutMethodApplePay struct {
	// The last four digits of the device account number (DPAN).
	DynamicLast4 string `json:"dynamic_last4"`
	// The month the card expires.
	ExpMonth string `json:"exp_month"`
	// The year the card expires.
	ExpYear string `json:"exp_year"`
	// Uniquely identifies this particular Apple-Pay-registered DPAN (Device PAN). Refer to
	// https://support.stripe.com/questions/how-do-card-numbers-work-with-apple-pay-and-google-pay-and-what-is-dynamic-last4 for more info on DPANs.
	Fingerprint string `json:"fingerprint"`
	// The last 4 digits of the card number.
	Last4 string `json:"last4"`
	// The list of currencies supported by this card.
	SupportedCurrencies []Currency `json:"supported_currencies"`
}

// The PayoutMethodBankAccount object details.
type V2MoneyManagementPayoutMethodBankAccount struct {
	// The type of bank account. `futsu` and `toza` are Japan-specific types.
	BankAccountType V2MoneyManagementPayoutMethodBankAccountBankAccountType `json:"bank_account_type"`
	// The name of the bank this bank account is in. This field is populated automatically by Stripe.
	BankName string `json:"bank_name"`
	// The branch number of the bank account, if present.
	BranchNumber string `json:"branch_number,omitempty"`
	// The country code of the bank account.
	Country string `json:"country"`
	// List of enabled flows for this bank account (wire or local).
	EnabledDeliverySchemes []string `json:"enabled_delivery_schemes"`
	// The ID of the Financial Connections Account used to create the bank account.
	FinancialConnectionsAccount string `json:"financial_connections_account,omitempty"`
	// Uniquely identifies this particular bank account. You can use this attribute to check whether two
	// recipients who've signed up with you are using the same bank account, for example.
	Fingerprint string `json:"fingerprint,omitempty"`
	// The last 4 digits of the account number.
	Last4 string `json:"last4"`
	// The routing number of the bank account, if present.
	RoutingNumber string `json:"routing_number,omitempty"`
	// The list of currencies supported by this bank account.
	SupportedCurrencies []Currency `json:"supported_currencies"`
	// The swift code of the bank or financial institution.
	SwiftCode string `json:"swift_code,omitempty"`
}

// The PayoutMethodCard object details.
type V2MoneyManagementPayoutMethodCard struct {
	// The month the card expires.
	ExpMonth string `json:"exp_month"`
	// The year the card expires.
	ExpYear string `json:"exp_year"`
	// Uniquely identifies this particular card number. You can use this attribute to check whether two
	// recipients who've signed up with you are using the same card number, for example.
	Fingerprint string `json:"fingerprint"`
	// The last 4 digits of the card number.
	Last4 string `json:"last4"`
	// The list of currencies supported by this bank account.
	SupportedCurrencies []Currency `json:"supported_currencies"`
}

// The PayoutMethodCheckSend object details.
type V2MoneyManagementPayoutMethodCheckSend struct {
	// The US mailing address the check is sent to.
	MailingAddress *Address `json:"mailing_address"`
	// The name printed on the check's payee line.
	PayeeName string `json:"payee_name"`
}

// The PayoutMethodCryptoWallet object details.
type V2MoneyManagementPayoutMethodCryptoWallet struct {
	// Destination wallet address.
	Address string `json:"address"`
	// Optional field, required if network supports memos (only "stellar" currently).
	Memo string `json:"memo,omitempty"`
	// Which rail is being used to make an outbound money movement to this wallet.
	Network V2MoneyManagementPayoutMethodCryptoWalletNetwork `json:"network"`
}

// The PayoutMethodNetworkBusinessProfileWallet object details.
type V2MoneyManagementPayoutMethodNetworkBusinessProfileWallet struct {
	// The Network ID of the Stripe profile.
	NetworkBusinessProfile string `json:"network_business_profile"`
}

// The PayoutMethodPix object details.
type V2MoneyManagementPayoutMethodPix struct {
	// A static PIX QR code payload generated by the destination bank.
	// Exactly one of pix_key or br_code must be set.
	BrCode string `json:"br_code,omitempty"`
	// The PIX key for the destination. May be a phone number, email address, CPF, CNPJ, or random key.
	// Exactly one of pix_key or br_code must be set.
	// Annotated as TAX_ID_SECRET because a PIX key can be a CPF or CNPJ (Brazilian tax IDs), which are
	// classified as sensitive under LGPD and consistent with how CPF/CNPJ are annotated elsewhere in the codebase.
	PixKey string `json:"pix_key,omitempty"`
}

// Indicates whether the payout method has met the necessary requirements for outbound money movement.
type V2MoneyManagementPayoutMethodUsageStatus struct {
	// Payments status - used when sending OutboundPayments (sending funds to recipients).
	// If disabled, enable the payout method by creating an OutboundSetupIntent using [`POST /v2/money_management/outbound_setup_intents`](https://docs.stripe.com/api/v2/money-management/outbound-setup-intents/create).
	Payments V2MoneyManagementPayoutMethodUsageStatusPayments `json:"payments"`
	// Transfers status - used when making an OutboundTransfer (sending funds to yourself).
	// If disabled, enable the payout method by creating an OutboundSetupIntent using [`POST /v2/money_management/outbound_setup_intents`](https://docs.stripe.com/api/v2/money-management/outbound-setup-intents/create).
	Transfers V2MoneyManagementPayoutMethodUsageStatusTransfers `json:"transfers"`
}

// Use the PayoutMethods API to list and interact with PayoutMethod objects.
type V2MoneyManagementPayoutMethod struct {
	APIResource
	// The alternative reference for this payout method, if it's a projected payout method.
	AlternativeReference *V2MoneyManagementPayoutMethodAlternativeReference `json:"alternative_reference,omitempty"`
	// The PayoutMethodApplePay object details.
	ApplePay *V2MoneyManagementPayoutMethodApplePay `json:"apple_pay,omitempty"`
	// Whether the payout method was archived. Payout methods can be archived through the /archive API,
	// and they will not be automatically archived by Stripe. Archived payout methods cannot be used
	// for outbound money movement.
	Archived bool `json:"archived"`
	// A set of available payout speeds for this payout method.
	AvailablePayoutSpeeds []V2MoneyManagementPayoutMethodAvailablePayoutSpeed `json:"available_payout_speeds"`
	// The PayoutMethodBankAccount object details.
	BankAccount *V2MoneyManagementPayoutMethodBankAccount `json:"bank_account,omitempty"`
	// The PayoutMethodCard object details.
	Card *V2MoneyManagementPayoutMethodCard `json:"card,omitempty"`
	// The PayoutMethodCheckSend object details.
	CheckSend *V2MoneyManagementPayoutMethodCheckSend `json:"check_send,omitempty"`
	// Created timestamp.
	Created time.Time `json:"created"`
	// The PayoutMethodCryptoWallet object details.
	CryptoWallet *V2MoneyManagementPayoutMethodCryptoWallet `json:"crypto_wallet,omitempty"`
	// ID of the PayoutMethod object.
	ID string `json:"id"`
	// ID of the underlying active OutboundSetupIntent object, if any.
	LatestOutboundSetupIntent string `json:"latest_outbound_setup_intent,omitempty"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// The PayoutMethodNetworkBusinessProfileWallet object details.
	NetworkBusinessProfileWallet *V2MoneyManagementPayoutMethodNetworkBusinessProfileWallet `json:"network_business_profile_wallet,omitempty"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// The PayoutMethodPix object details.
	Pix *V2MoneyManagementPayoutMethodPix `json:"pix,omitempty"`
	// Whether the Payout Method is currently unusable for money movement, despite potentially being correctly set up.
	// Please reach out to Stripe Support for more information.
	Restricted bool `json:"restricted"`
	// Open Enum. The type of payout method.
	Type V2MoneyManagementPayoutMethodType `json:"type"`
	// Indicates whether the payout method has met the necessary requirements for outbound money movement.
	UsageStatus *V2MoneyManagementPayoutMethodUsageStatus `json:"usage_status"`
}
