//
//
// File generated from our OpenAPI spec
//
//

// Package inboundtransfer provides the inboundtransfer related APIs
package inboundtransfer

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke inboundtransfer related APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Fails an InboundTransfer for testing purposes in a Sandbox environment.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Fail(id string, params *stripe.V2TestHelpersMoneyManagementInboundTransferFailParams) (*stripe.V2MoneyManagementInboundTransfer, error) {
	path := stripe.FormatURLPath(
		"/v2/test_helpers/money_management/inbound_transfers/%s/fail", id)
	inboundtransfer := &stripe.V2MoneyManagementInboundTransfer{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, inboundtransfer)
	return inboundtransfer, err
}

// Succeeds an InboundTransfer for testing purposes in a Sandbox environment.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Succeed(id string, params *stripe.V2TestHelpersMoneyManagementInboundTransferSucceedParams) (*stripe.V2MoneyManagementInboundTransfer, error) {
	path := stripe.FormatURLPath(
		"/v2/test_helpers/money_management/inbound_transfers/%s/succeed", id)
	inboundtransfer := &stripe.V2MoneyManagementInboundTransfer{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, inboundtransfer)
	return inboundtransfer, err
}
