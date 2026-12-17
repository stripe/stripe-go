//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Fails an InboundTransfer for testing purposes in a Sandbox environment.
type V2TestHelpersMoneyManagementInboundTransferFailParams struct {
	Params `form:"*"`
	// The failure reason to attach to the failed InboundTransfer.
	FailureReason *string `form:"failure_reason" json:"failure_reason,omitempty"`
	// The ACH return code to simulate, such as `R01`. Supported only for ACH InboundTransfers. When `failure_reason` is omitted, it's derived from this code.
	ReturnCode *string `form:"return_code" json:"return_code,omitempty"`
}

// Succeeds an InboundTransfer for testing purposes in a Sandbox environment.
type V2TestHelpersMoneyManagementInboundTransferSucceedParams struct {
	Params `form:"*"`
}
