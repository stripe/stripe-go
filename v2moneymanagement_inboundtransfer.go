//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "time"

// Open Enum. The return reason for the failed InboundTransfer.
type V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReason string

// List of values that V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReason can take
const (
	V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReasonBankAccountClosed            V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReason = "bank_account_closed"
	V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReasonBankAccountNotFound          V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReason = "bank_account_not_found"
	V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReasonBankDebitCouldNotBeProcessed V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReason = "bank_debit_could_not_be_processed"
	V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReasonBankDebitNotAuthorized       V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReason = "bank_debit_not_authorized"
	V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReasonInsufficientFunds            V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReason = "insufficient_funds"
)

// Open Enum. The return reason for the returned InboundTransfer.
type V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReason string

// List of values that V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReason can take
const (
	V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReasonBankAccountClosed            V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReason = "bank_account_closed"
	V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReasonBankAccountNotFound          V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReason = "bank_account_not_found"
	V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReasonBankDebitCouldNotBeProcessed V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReason = "bank_debit_could_not_be_processed"
	V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReasonBankDebitNotAuthorized       V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReason = "bank_debit_not_authorized"
	V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReasonInsufficientFunds            V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReason = "insufficient_funds"
)

// Open Enum. The type of the HistoryEntry.
type V2MoneyManagementInboundTransferTransferHistoryType string

// List of values that V2MoneyManagementInboundTransferTransferHistoryType can take
const (
	V2MoneyManagementInboundTransferTransferHistoryTypeBankDebitFailed     V2MoneyManagementInboundTransferTransferHistoryType = "bank_debit_failed"
	V2MoneyManagementInboundTransferTransferHistoryTypeBankDebitProcessing V2MoneyManagementInboundTransferTransferHistoryType = "bank_debit_processing"
	V2MoneyManagementInboundTransferTransferHistoryTypeBankDebitQueued     V2MoneyManagementInboundTransferTransferHistoryType = "bank_debit_queued"
	V2MoneyManagementInboundTransferTransferHistoryTypeBankDebitReturned   V2MoneyManagementInboundTransferTransferHistoryType = "bank_debit_returned"
	V2MoneyManagementInboundTransferTransferHistoryTypeBankDebitSucceeded  V2MoneyManagementInboundTransferTransferHistoryType = "bank_debit_succeeded"
)

// The bank account credential used to fund the InboundTransfer (for example, a US bank account), not a Payments API `pm_` PaymentMethod.
type V2MoneyManagementInboundTransferFromPaymentMethod struct {
	// The Australian bank account credential used for AU BECS Direct Debit.
	AUBECSDebit string `json:"au_becs_debit,omitempty"`
	// The Bacs Direct Debit PaymentMethod identifier.
	BACSDebit string `json:"bacs_debit,omitempty"`
	// The type of PaymentMethod used to create the InboundTransfer. Clients should tolerate future values.
	Type string `json:"type"`
	// The destination US bank account identifier. eg "usba_***".
	USBankAccount string `json:"us_bank_account,omitempty"`
}

// A nested object containing information about the origin of the InboundTransfer.
type V2MoneyManagementInboundTransferFrom struct {
	// The amount in specified currency that was debited from the Payment Method.
	Debited Amount `json:"debited"`
	// The bank account credential used to fund the InboundTransfer (for example, a US bank account), not a Payments API `pm_` PaymentMethod.
	PaymentMethod *V2MoneyManagementInboundTransferFromPaymentMethod `json:"payment_method"`
}

// ACH-specific network details.
type V2MoneyManagementInboundTransferNetworkDetailsACH struct {
	// Freeform payment-related information from the type-7 ACH addenda record. Echoes the submitted value.
	Addenda string `json:"addenda,omitempty"`
}

// Network-specific details for the InboundTransfer. Present only when supplied at creation.
type V2MoneyManagementInboundTransferNetworkDetails struct {
	// ACH-specific network details.
	ACH *V2MoneyManagementInboundTransferNetworkDetailsACH `json:"ach"`
}

// A nested object containing information about the destination of the InboundTransfer.
type V2MoneyManagementInboundTransferTo struct {
	// The amount by which the FinancialAccount balance is credited.
	Credited Amount `json:"credited"`
	// The FinancialAccount that funds will land in.
	FinancialAccount string `json:"financial_account"`
}

// The InboundTransfer failed. See `failure_reason` for more details.
type V2MoneyManagementInboundTransferTransferHistoryBankDebitFailed struct {
	// Open Enum. The return reason for the failed InboundTransfer.
	FailureReason V2MoneyManagementInboundTransferTransferHistoryBankDebitFailedFailureReason `json:"failure_reason"`
	// The return code reported by the bank, such as `R01`.
	ReturnCode string `json:"return_code,omitempty"`
}

// The InboundTransfer was submitted to the scheme for processing. The debit is still in progress and can later succeed or fail.
type V2MoneyManagementInboundTransferTransferHistoryBankDebitProcessing struct{}

// The InboundTransfer was created and is waiting to be submitted to the scheme for processing.
type V2MoneyManagementInboundTransferTransferHistoryBankDebitQueued struct{}

// The InboundTransfer was returned. The original transaction has been reversed.
type V2MoneyManagementInboundTransferTransferHistoryBankDebitReturned struct {
	// The return code reported by the bank, such as `R02`.
	ReturnCode string `json:"return_code,omitempty"`
	// Open Enum. The return reason for the returned InboundTransfer.
	ReturnReason V2MoneyManagementInboundTransferTransferHistoryBankDebitReturnedReturnReason `json:"return_reason"`
}

// The InboundTransfer succeeded. Funds might not yet be available; check the associated Transaction for availability.
type V2MoneyManagementInboundTransferTransferHistoryBankDebitSucceeded struct{}

// A list of history objects, representing changes in the state of the InboundTransfer. The most recent entry's type indicates the current status of the InboundTransfer.
type V2MoneyManagementInboundTransferTransferHistory struct {
	// The InboundTransfer failed. See `failure_reason` for more details.
	BankDebitFailed *V2MoneyManagementInboundTransferTransferHistoryBankDebitFailed `json:"bank_debit_failed,omitempty"`
	// The InboundTransfer was submitted to the scheme for processing. The debit is still in progress and can later succeed or fail.
	BankDebitProcessing *V2MoneyManagementInboundTransferTransferHistoryBankDebitProcessing `json:"bank_debit_processing,omitempty"`
	// The InboundTransfer was created and is waiting to be submitted to the scheme for processing.
	BankDebitQueued *V2MoneyManagementInboundTransferTransferHistoryBankDebitQueued `json:"bank_debit_queued,omitempty"`
	// The InboundTransfer was returned. The original transaction has been reversed.
	BankDebitReturned *V2MoneyManagementInboundTransferTransferHistoryBankDebitReturned `json:"bank_debit_returned,omitempty"`
	// The InboundTransfer succeeded. Funds might not yet be available; check the associated Transaction for availability.
	BankDebitSucceeded *V2MoneyManagementInboundTransferTransferHistoryBankDebitSucceeded `json:"bank_debit_succeeded,omitempty"`
	// Creation time of the HistoryEntry in RFC 3339 format and UTC.
	Created time.Time `json:"created"`
	// Effective at time of the HistoryEntry in RFC 3339 format and UTC.
	EffectiveAt time.Time `json:"effective_at"`
	// A unique ID for the HistoryEntry.
	ID string `json:"id"`
	// Open Enum. The type of the HistoryEntry.
	Type V2MoneyManagementInboundTransferTransferHistoryType `json:"type"`
}

// An InboundTransfer object, representing a money movement from a
// user owned PaymentMethod to a FinancialAccount belonging to the same user.
type V2MoneyManagementInboundTransfer struct {
	APIResource
	// The amount in specified currency that will land in the FinancialAccount balance.
	Amount Amount `json:"amount"`
	// Creation time of the InboundTransfer. Represented as a RFC 3339 date & time UTC value in millisecond precision, for example: 2022-09-18T13:22:18.123Z.
	Created time.Time `json:"created"`
	// A freeform text field provided by user, containing metadata.
	Description string `json:"description"`
	// A nested object containing information about the origin of the InboundTransfer.
	From *V2MoneyManagementInboundTransferFrom `json:"from"`
	// Unique identifier for the InboundTransfer.
	ID string `json:"id"`
	// Has the value `true` if the object exists in live mode or the value `false` if the object exists in test mode.
	Livemode bool `json:"livemode"`
	// Set of key-value pairs that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// Network-specific details for the InboundTransfer. Present only when supplied at creation.
	NetworkDetails *V2MoneyManagementInboundTransferNetworkDetails `json:"network_details,omitempty"`
	// String representing the object's type. Objects of the same type share the same value of the object field.
	Object string `json:"object"`
	// The statement descriptor surfaced on the payer's bank statement. Echoes the submitted value.
	StatementDescriptor string `json:"statement_descriptor,omitempty"`
	// A nested object containing information about the destination of the InboundTransfer.
	To *V2MoneyManagementInboundTransferTo `json:"to"`
	// A list of history objects, representing changes in the state of the InboundTransfer. The most recent entry's type indicates the current status of the InboundTransfer.
	TransferHistory []*V2MoneyManagementInboundTransferTransferHistory `json:"transfer_history"`
}
