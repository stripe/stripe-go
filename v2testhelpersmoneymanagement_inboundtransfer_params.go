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
}

// Succeeds an InboundTransfer for testing purposes in a Sandbox environment.
type V2TestHelpersMoneyManagementInboundTransferSucceedParams struct {
	Params `form:"*"`
}
