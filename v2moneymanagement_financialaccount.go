//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"github.com/shopspring/decimal"
	"time"
)

// Direction of fee accrual for this FinancialAccount.
type V2MoneyManagementFinancialAccountAccruedFeesDirection string

// List of values that V2MoneyManagementFinancialAccountAccruedFeesDirection can take
const (
	V2MoneyManagementFinancialAccountAccruedFeesDirectionPayable    V2MoneyManagementFinancialAccountAccruedFeesDirection = "payable"
	V2MoneyManagementFinancialAccountAccruedFeesDirectionReceivable V2MoneyManagementFinancialAccountAccruedFeesDirection = "receivable"
)

// The type of funding source for this credit FinancialAccount.
type V2MoneyManagementFinancialAccountCreditFundedByType string

// List of values that V2MoneyManagementFinancialAccountCreditFundedByType can take
const (
	V2MoneyManagementFinancialAccountCreditFundedByTypePlatform V2MoneyManagementFinancialAccountCreditFundedByType = "platform"
	V2MoneyManagementFinancialAccountCreditFundedByTypeStripe   V2MoneyManagementFinancialAccountCreditFundedByType = "stripe"
)

// Whether ACH debits need a matching active SpendingMandate.
// If `required`, every non-micro deposit ACH debit without an active SpendingMandate is rejected.
// If `optional`, ACH debits are allowed with or without one. Defaults to `optional`.
type V2MoneyManagementFinancialAccountFlowSettingsReceivedDebitsACHMandateBehavior string

// List of values that V2MoneyManagementFinancialAccountFlowSettingsReceivedDebitsACHMandateBehavior can take
const (
	V2MoneyManagementFinancialAccountFlowSettingsReceivedDebitsACHMandateBehaviorOptional V2MoneyManagementFinancialAccountFlowSettingsReceivedDebitsACHMandateBehavior = "optional"
	V2MoneyManagementFinancialAccountFlowSettingsReceivedDebitsACHMandateBehaviorRequired V2MoneyManagementFinancialAccountFlowSettingsReceivedDebitsACHMandateBehavior = "required"
)

// The period over which interest accrues.
type V2MoneyManagementFinancialAccountSavingsInterestRatePeriod string

// List of values that V2MoneyManagementFinancialAccountSavingsInterestRatePeriod can take
const (
	V2MoneyManagementFinancialAccountSavingsInterestRatePeriodAnnual V2MoneyManagementFinancialAccountSavingsInterestRatePeriod = "annual"
)

// Closed Enum. An enum representing the status of the FinancialAccount. This indicates whether or not the FinancialAccount can be used for any money movement flows.
type V2MoneyManagementFinancialAccountStatus string

// List of values that V2MoneyManagementFinancialAccountStatus can take
const (
	V2MoneyManagementFinancialAccountStatusClosed  V2MoneyManagementFinancialAccountStatus = "closed"
	V2MoneyManagementFinancialAccountStatusOpen    V2MoneyManagementFinancialAccountStatus = "open"
	V2MoneyManagementFinancialAccountStatusPending V2MoneyManagementFinancialAccountStatus = "pending"
)

// Closed Enum. The reason the FinancialAccount was closed.
type V2MoneyManagementFinancialAccountStatusDetailsClosedReason string

// List of values that V2MoneyManagementFinancialAccountStatusDetailsClosedReason can take
const (
	V2MoneyManagementFinancialAccountStatusDetailsClosedReasonAccountClosed    V2MoneyManagementFinancialAccountStatusDetailsClosedReason = "account_closed"
	V2MoneyManagementFinancialAccountStatusDetailsClosedReasonClosedByPlatform V2MoneyManagementFinancialAccountStatusDetailsClosedReason = "closed_by_platform"
	V2MoneyManagementFinancialAccountStatusDetailsClosedReasonOther            V2MoneyManagementFinancialAccountStatusDetailsClosedReason = "other"
)

// The blockchain network configured for each crypto currency. Keys are lowercase currency codes and must identify crypto currencies also present in `holds_currencies`.
type V2MoneyManagementFinancialAccountStorageCryptoCurrencyNetworks string

// List of values that V2MoneyManagementFinancialAccountStorageCryptoCurrencyNetworks can take
const (
	V2MoneyManagementFinancialAccountStorageCryptoCurrencyNetworksTempo V2MoneyManagementFinancialAccountStorageCryptoCurrencyNetworks = "tempo"
)

// Describes who controls the private keys for the crypto storage.
type V2MoneyManagementFinancialAccountStorageCryptoCustodyModel string

// List of values that V2MoneyManagementFinancialAccountStorageCryptoCustodyModel can take
const (
	V2MoneyManagementFinancialAccountStorageCryptoCustodyModelSelf   V2MoneyManagementFinancialAccountStorageCryptoCustodyModel = "self"
	V2MoneyManagementFinancialAccountStorageCryptoCustodyModelStripe V2MoneyManagementFinancialAccountStorageCryptoCustodyModel = "stripe"
)

// The bank where funds are stored.
type V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityBankName string

// List of values that V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityBankName can take
const (
	V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityBankNameFifthThird V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityBankName = "fifth_third"
)

// The deposit insurance scheme.
type V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityType string

// List of values that V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityType can take
const (
	V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityTypeFdic            V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityType = "fdic"
	V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityTypeFdicPassthrough V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityType = "fdic_passthrough"
)

// How funds in this FinancialAccount are held. Defaults to `for_benefit_of` if not specified.
type V2MoneyManagementFinancialAccountStorageFundsHoldingStructure string

// List of values that V2MoneyManagementFinancialAccountStorageFundsHoldingStructure can take
const (
	V2MoneyManagementFinancialAccountStorageFundsHoldingStructureDemandDepositAccount V2MoneyManagementFinancialAccountStorageFundsHoldingStructure = "demand_deposit_account"
	V2MoneyManagementFinancialAccountStorageFundsHoldingStructureForBenefitOf         V2MoneyManagementFinancialAccountStorageFundsHoldingStructure = "for_benefit_of"
)

// The usage type for funds in this FinancialAccount. Can be used to specify that the funds are for Consumer activity.
type V2MoneyManagementFinancialAccountStorageFundsUsageType string

// List of values that V2MoneyManagementFinancialAccountStorageFundsUsageType can take
const (
	V2MoneyManagementFinancialAccountStorageFundsUsageTypeBusiness V2MoneyManagementFinancialAccountStorageFundsUsageType = "business"
	V2MoneyManagementFinancialAccountStorageFundsUsageTypeConsumer V2MoneyManagementFinancialAccountStorageFundsUsageType = "consumer"
)

// Closed Enum. The type of the FinancialAccount. Details specific to the type appear in the matching hash.
// For example, a `storage` FinancialAccount includes a `storage` hash.
type V2MoneyManagementFinancialAccountType string

// List of values that V2MoneyManagementFinancialAccountType can take
const (
	V2MoneyManagementFinancialAccountTypeAccruedFees              V2MoneyManagementFinancialAccountType = "accrued_fees"
	V2MoneyManagementFinancialAccountTypeCredit                   V2MoneyManagementFinancialAccountType = "credit"
	V2MoneyManagementFinancialAccountTypeMultiprocessorSettlement V2MoneyManagementFinancialAccountType = "multiprocessor_settlement"
	V2MoneyManagementFinancialAccountTypeOther                    V2MoneyManagementFinancialAccountType = "other"
	V2MoneyManagementFinancialAccountTypePayments                 V2MoneyManagementFinancialAccountType = "payments"
	V2MoneyManagementFinancialAccountTypeSavings                  V2MoneyManagementFinancialAccountType = "savings"
	V2MoneyManagementFinancialAccountTypeStorage                  V2MoneyManagementFinancialAccountType = "storage"
)

// If this is a `accrued_fees` FinancialAccount, this hash include details specific to `accrued_fees` FinancialAccount.
type V2MoneyManagementFinancialAccountAccruedFees struct {
	// The currencies enabled for fee accrual on this FinancialAccount.
	Currencies []Currency `json:"currencies"`
	// Direction of fee accrual for this FinancialAccount.
	Direction V2MoneyManagementFinancialAccountAccruedFeesDirection `json:"direction"`
}

// The FinancialAccount's balance, split into `available`, `inbound_pending`, and `outbound_pending` balances.
// Each balance is a hash keyed by lowercase currency codes, with an amount for each currency.
type V2MoneyManagementFinancialAccountBalance struct {
	// Balance available for money movement.
	Available map[string]Amount `json:"available"`
	// Balance of inbound funds that aren't yet available for money movement and will later move to the `available` balance.
	InboundPending map[string]Amount `json:"inbound_pending"`
	// Balance of funds being used for pending outbound money movements.
	OutboundPending map[string]Amount `json:"outbound_pending"`
}

// Details for platform-funded credit FinancialAccounts.
type V2MoneyManagementFinancialAccountCreditFundedByPlatform struct {
	// The platform FinancialAccount used to fund this credit FinancialAccount.
	FinancialAccount string `json:"financial_account"`
}

// Details about how this credit FinancialAccount is funded.
type V2MoneyManagementFinancialAccountCreditFundedBy struct {
	// Details for platform-funded credit FinancialAccounts.
	Platform *V2MoneyManagementFinancialAccountCreditFundedByPlatform `json:"platform"`
	// The type of funding source for this credit FinancialAccount.
	Type V2MoneyManagementFinancialAccountCreditFundedByType `json:"type"`
}

// If this is a `credit` FinancialAccount, this hash includes details specific to `credit` FinancialAccounts.
type V2MoneyManagementFinancialAccountCredit struct {
	// Details about how this credit FinancialAccount is funded.
	FundedBy *V2MoneyManagementFinancialAccountCreditFundedBy `json:"funded_by,omitempty"`
	// The currencies supported by this credit FinancialAccount.
	SupportedCurrencies []Currency `json:"supported_currencies"`
}

// Settings for ACH received debits.
type V2MoneyManagementFinancialAccountFlowSettingsReceivedDebitsACH struct {
	// Whether ACH received debits are enabled. Defaults to true.
	Enabled bool `json:"enabled"`
	// Whether ACH debits need a matching active SpendingMandate.
	// If `required`, every non-micro deposit ACH debit without an active SpendingMandate is rejected.
	// If `optional`, ACH debits are allowed with or without one. Defaults to `optional`.
	MandateBehavior V2MoneyManagementFinancialAccountFlowSettingsReceivedDebitsACHMandateBehavior `json:"mandate_behavior"`
	// Account-level per-debit limit. Set to null to clear the limit.
	TransactionLimit Amount `json:"transaction_limit,omitempty"`
}

// Settings for received debit flows.
type V2MoneyManagementFinancialAccountFlowSettingsReceivedDebits struct {
	// Settings for ACH received debits.
	ACH *V2MoneyManagementFinancialAccountFlowSettingsReceivedDebitsACH `json:"ach,omitempty"`
}

// Settings that control behavior for money movement flows.
type V2MoneyManagementFinancialAccountFlowSettings struct {
	// Settings for received debit flows.
	ReceivedDebits *V2MoneyManagementFinancialAccountFlowSettingsReceivedDebits `json:"received_debits,omitempty"`
}

// If this is a `multiprocessor_settlement` FinancialAccount, this hash includes details specific to `multiprocessor_settlement` FinancialAccounts.
type V2MoneyManagementFinancialAccountMultiprocessorSettlement struct {
	// Settlement currencies enabled for this FinancialAccount.
	SettlementCurrencies []Currency `json:"settlement_currencies"`
}

// If the FinancialAccount's `type` is `other`, this hash identifies its actual type.
// Upgrade your API version to see that type in `type`.
type V2MoneyManagementFinancialAccountOther struct {
	// The FinancialAccount's actual type, represented as a string.
	// Upgrade your API version to see this value in `financial_account.type`.
	Type string `json:"type"`
}

// Payment processing funds are those that are received for goods or services and may only be used for payouts to self. These funds may be converted to stored value funds.
type V2MoneyManagementFinancialAccountPaymentsBalanceByFundsTypePaymentProcessing struct {
	// Balance available for money movement.
	Available map[string]Amount `json:"available"`
	// Balance of inbound funds that aren't yet available for money movement and will later move to the `available` balance.
	InboundPending map[string]Amount `json:"inbound_pending"`
	// Balance of funds being used for pending outbound money movements.
	OutboundPending map[string]Amount `json:"outbound_pending"`
}

// Stored value funds may be used for either payouts to self or payments to others.
type V2MoneyManagementFinancialAccountPaymentsBalanceByFundsTypeStoredValue struct {
	// Balance available for money movement.
	Available map[string]Amount `json:"available"`
	// Balance of inbound funds that aren't yet available for money movement and will later move to the `available` balance.
	InboundPending map[string]Amount `json:"inbound_pending"`
	// Balance of funds being used for pending outbound money movements.
	OutboundPending map[string]Amount `json:"outbound_pending"`
}

// The balance of the `payments` FinancialAccount is a mix of payment processing and stored value funds, and this field
// describes the breakdown between the two. The sum will match the balance of the FinancialAccount.
type V2MoneyManagementFinancialAccountPaymentsBalanceByFundsType struct {
	// Payment processing funds are those that are received for goods or services and may only be used for payouts to self. These funds may be converted to stored value funds.
	PaymentProcessing *V2MoneyManagementFinancialAccountPaymentsBalanceByFundsTypePaymentProcessing `json:"payment_processing"`
	// Stored value funds may be used for either payouts to self or payments to others.
	StoredValue *V2MoneyManagementFinancialAccountPaymentsBalanceByFundsTypeStoredValue `json:"stored_value"`
}

// Describes the available balance when it was projected.
type V2MoneyManagementFinancialAccountPaymentsStartingBalance struct {
	// When the balance was projected.
	At time.Time `json:"at"`
	// The available balance at the time when the balance was projected.
	Available map[string]Amount `json:"available"`
}

// If this is a `payments` FinancialAccount, this hash include details specific to `payments` FinancialAccount.
type V2MoneyManagementFinancialAccountPayments struct {
	// The balance of the `payments` FinancialAccount is a mix of payment processing and stored value funds, and this field
	// describes the breakdown between the two. The sum will match the balance of the FinancialAccount.
	BalanceByFundsType *V2MoneyManagementFinancialAccountPaymentsBalanceByFundsType `json:"balance_by_funds_type,omitempty"`
	// The currency that non-settlement currency payments will be converted to.
	DefaultCurrency Currency `json:"default_currency"`
	// Settlement currencies enabled for this FinancialAccount. Payments in other currencies will be automatically converted to `default_currency`.
	SettlementCurrencies []Currency `json:"settlement_currencies"`
	// Describes the available balance when it was projected.
	StartingBalance *V2MoneyManagementFinancialAccountPaymentsStartingBalance `json:"starting_balance,omitempty"`
}

// The interest rate applied to this savings FinancialAccount.
type V2MoneyManagementFinancialAccountSavingsInterestRate struct {
	// Current variable rate, e.g. "3.00".
	Percentage decimal.Decimal `json:"percentage"`
	// The period over which interest accrues.
	Period V2MoneyManagementFinancialAccountSavingsInterestRatePeriod `json:"period"`
}

// Interest details for this savings FinancialAccount. Populated by the server.
type V2MoneyManagementFinancialAccountSavingsInterest struct {
	// The interest rate applied to this savings FinancialAccount.
	Rate *V2MoneyManagementFinancialAccountSavingsInterestRate `json:"rate"`
}

// If this is a `savings` FinancialAccount, this hash includes details specific to `savings` FinancialAccounts.
type V2MoneyManagementFinancialAccountSavings struct {
	// The currencies that this savings FinancialAccount can hold.
	HoldsCurrencies []Currency `json:"holds_currencies"`
	// Interest details for this savings FinancialAccount. Populated by the server.
	Interest *V2MoneyManagementFinancialAccountSavingsInterest `json:"interest,omitempty"`
}

// When configured, the forwarding settings for the closed FinancialAccount.
type V2MoneyManagementFinancialAccountStatusDetailsClosedForwardingSettings struct {
	// ID of the FinancialAccount that supplies funds to cover negative balances
	// during or after this FinancialAccount's closure.
	PaymentMethod string `json:"payment_method,omitempty"`
	// ID of the FinancialAccount that receives funds forwarded from this FinancialAccount when it closes.
	PayoutMethod string `json:"payout_method,omitempty"`
	// Whether to skip forwarding exportable self-custodied wallet balances. Defaults to false. This does not skip non-exportable or fiat balances, inbound-pending checks, or negative-balance requirements.
	SkipExportableBalances bool `json:"skip_exportable_balances,omitempty"`
}

// Details about the FinancialAccount's closure. Only populated when `status` is `closed`.
type V2MoneyManagementFinancialAccountStatusDetailsClosed struct {
	// When configured, the forwarding settings for the closed FinancialAccount.
	ForwardingSettings *V2MoneyManagementFinancialAccountStatusDetailsClosedForwardingSettings `json:"forwarding_settings,omitempty"`
	// Closed Enum. The reason the FinancialAccount was closed.
	Reason V2MoneyManagementFinancialAccountStatusDetailsClosedReason `json:"reason"`
}

// Additional details related to the status of the FinancialAccount.
type V2MoneyManagementFinancialAccountStatusDetails struct {
	// Details about the FinancialAccount's closure. Only populated when `status` is `closed`.
	Closed *V2MoneyManagementFinancialAccountStatusDetailsClosed `json:"closed,omitempty"`
}

// Crypto-specific storage configuration. Only populated when `storage.crypto` is passed in the `include` parameter and the FinancialAccount stores crypto assets. Fiat currencies remain configured only through `holds_currencies`.
type V2MoneyManagementFinancialAccountStorageCrypto struct {
	// The blockchain network configured for each crypto currency. Keys are lowercase currency codes and must identify crypto currencies also present in `holds_currencies`.
	CurrencyNetworks map[string]V2MoneyManagementFinancialAccountStorageCryptoCurrencyNetworks `json:"currency_networks"`
	// Describes who controls the private keys for the crypto storage.
	CustodyModel V2MoneyManagementFinancialAccountStorageCryptoCustodyModel `json:"custody_model"`
}

// Array of eligibility objects, segmented by bank name and deposit insurance scheme.
type V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibility struct {
	// The bank where funds are stored.
	BankName V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityBankName `json:"bank_name"`
	// Currencies eligible for deposit insurance at this bank under this scheme.
	Currencies []Currency `json:"currencies"`
	// The deposit insurance scheme.
	Type V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibilityType `json:"type"`
}

// If the FinancialAccount's `type` is `storage`, this hash contains details specific to that type.
type V2MoneyManagementFinancialAccountStorage struct {
	// Crypto-specific storage configuration. Only populated when `storage.crypto` is passed in the `include` parameter and the FinancialAccount stores crypto assets. Fiat currencies remain configured only through `holds_currencies`.
	Crypto *V2MoneyManagementFinancialAccountStorageCrypto `json:"crypto,omitempty"`
	// Array of eligibility objects, segmented by bank name and deposit insurance scheme.
	DepositInsuranceEligibility []*V2MoneyManagementFinancialAccountStorageDepositInsuranceEligibility `json:"deposit_insurance_eligibility,omitempty"`
	// How funds in this FinancialAccount are held. Defaults to `for_benefit_of` if not specified.
	FundsHoldingStructure V2MoneyManagementFinancialAccountStorageFundsHoldingStructure `json:"funds_holding_structure,omitempty"`
	// The usage type for funds in this FinancialAccount. Can be used to specify that the funds are for Consumer activity.
	FundsUsageType V2MoneyManagementFinancialAccountStorageFundsUsageType `json:"funds_usage_type,omitempty"`
	// The currencies that this FinancialAccount can hold.
	HoldsCurrencies []Currency `json:"holds_currencies"`
}

// A FinancialAccount represents a balance and can be the source or destination of money movement.
type V2MoneyManagementFinancialAccount struct {
	APIResource
	// If this is a `accrued_fees` FinancialAccount, this hash include details specific to `accrued_fees` FinancialAccount.
	AccruedFees *V2MoneyManagementFinancialAccountAccruedFees `json:"accrued_fees,omitempty"`
	// The FinancialAccount's balance, split into `available`, `inbound_pending`, and `outbound_pending` balances.
	// Each balance is a hash keyed by lowercase currency codes, with an amount for each currency.
	Balance *V2MoneyManagementFinancialAccountBalance `json:"balance"`
	// Open Enum. The country where the LegalEntity associated with the FinancialAccount is based, represented as a two-letter country code.
	Country string `json:"country"`
	// Time at which the object was created. Represented as an RFC 3339 timestamp in UTC with millisecond precision, for example `2022-09-18T13:22:18.123Z`.
	Created time.Time `json:"created"`
	// If this is a `credit` FinancialAccount, this hash includes details specific to `credit` FinancialAccounts.
	Credit *V2MoneyManagementFinancialAccountCredit `json:"credit,omitempty"`
	// A descriptive name for the FinancialAccount, up to 50 characters long. This name appears in the Stripe Dashboard and embedded components.
	DisplayName string `json:"display_name,omitempty"`
	// Settings that control behavior for money movement flows.
	FlowSettings *V2MoneyManagementFinancialAccountFlowSettings `json:"flow_settings,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information
	// about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// If this is a `multiprocessor_settlement` FinancialAccount, this hash includes details specific to `multiprocessor_settlement` FinancialAccounts.
	MultiprocessorSettlement *V2MoneyManagementFinancialAccountMultiprocessorSettlement `json:"multiprocessor_settlement,omitempty"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// If the FinancialAccount's `type` is `other`, this hash identifies its actual type.
	// Upgrade your API version to see that type in `type`.
	Other *V2MoneyManagementFinancialAccountOther `json:"other,omitempty"`
	// If this is a `payments` FinancialAccount, this hash include details specific to `payments` FinancialAccount.
	Payments *V2MoneyManagementFinancialAccountPayments `json:"payments,omitempty"`
	// If this is a `savings` FinancialAccount, this hash includes details specific to `savings` FinancialAccounts.
	Savings *V2MoneyManagementFinancialAccountSavings `json:"savings,omitempty"`
	// Closed Enum. An enum representing the status of the FinancialAccount. This indicates whether or not the FinancialAccount can be used for any money movement flows.
	Status V2MoneyManagementFinancialAccountStatus `json:"status"`
	// Additional details related to the status of the FinancialAccount.
	StatusDetails *V2MoneyManagementFinancialAccountStatusDetails `json:"status_details,omitempty"`
	// If the FinancialAccount's `type` is `storage`, this hash contains details specific to that type.
	Storage *V2MoneyManagementFinancialAccountStorage `json:"storage,omitempty"`
	// Closed Enum. The type of the FinancialAccount. Details specific to the type appear in the matching hash.
	// For example, a `storage` FinancialAccount includes a `storage` hash.
	Type V2MoneyManagementFinancialAccountType `json:"type"`
}
