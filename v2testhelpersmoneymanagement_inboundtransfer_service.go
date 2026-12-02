//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"net/http"
)

// v2TestHelpersMoneyManagementInboundTransferService is used to invoke inboundtransfer related APIs.
type v2TestHelpersMoneyManagementInboundTransferService struct {
	B   Backend
	Key string
}

// Fails an InboundTransfer for testing purposes in a Sandbox environment.
func (c v2TestHelpersMoneyManagementInboundTransferService) Fail(ctx context.Context, id string, params *V2TestHelpersMoneyManagementInboundTransferFailParams) (*V2MoneyManagementInboundTransfer, error) {
	if params == nil {
		params = &V2TestHelpersMoneyManagementInboundTransferFailParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/test_helpers/money_management/inbound_transfers/%s/fail", id)
	inboundtransfer := &V2MoneyManagementInboundTransfer{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, inboundtransfer)
	return inboundtransfer, err
}

// Succeeds an InboundTransfer for testing purposes in a Sandbox environment.
func (c v2TestHelpersMoneyManagementInboundTransferService) Succeed(ctx context.Context, id string, params *V2TestHelpersMoneyManagementInboundTransferSucceedParams) (*V2MoneyManagementInboundTransfer, error) {
	if params == nil {
		params = &V2TestHelpersMoneyManagementInboundTransferSucceedParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/test_helpers/money_management/inbound_transfers/%s/succeed", id)
	inboundtransfer := &V2MoneyManagementInboundTransfer{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, inboundtransfer)
	return inboundtransfer, err
}
