//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"fmt"
	"net/http"
)

// v1TestHelpersTreasuryOutboundTransferService is used to invoke /v1/treasury/outbound_transfers APIs.
type v1TestHelpersTreasuryOutboundTransferService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TestHelpersTreasuryOutboundTransferService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TestHelpersTreasuryOutboundTransferService{...}")
}

func (c v1TestHelpersTreasuryOutboundTransferService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Updates a test OutboundTransfer with tracking details. The OutboundTransfer must not be cancelable, and can't be in the canceled or failed states.
func (c v1TestHelpersTreasuryOutboundTransferService) Update(ctx context.Context, id string, params *TestHelpersTreasuryOutboundTransferUpdateParams) (*TreasuryOutboundTransfer, error) {
	if params == nil {
		params = &TestHelpersTreasuryOutboundTransferUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/test_helpers/treasury/outbound_transfers/%s", id)
	outboundtransfer := &TreasuryOutboundTransfer{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundtransfer)
	return outboundtransfer, err
}

// Transitions a test OutboundTransfer to the failed status. The OutboundTransfer must already be in the processing state.
func (c v1TestHelpersTreasuryOutboundTransferService) Fail(ctx context.Context, id string, params *TestHelpersTreasuryOutboundTransferFailParams) (*TreasuryOutboundTransfer, error) {
	if params == nil {
		params = &TestHelpersTreasuryOutboundTransferFailParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/test_helpers/treasury/outbound_transfers/%s/fail", id)
	outboundtransfer := &TreasuryOutboundTransfer{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundtransfer)
	return outboundtransfer, err
}

// Transitions a test OutboundTransfer to the posted status. The OutboundTransfer must already be in the processing state.
func (c v1TestHelpersTreasuryOutboundTransferService) Post(ctx context.Context, id string, params *TestHelpersTreasuryOutboundTransferPostParams) (*TreasuryOutboundTransfer, error) {
	if params == nil {
		params = &TestHelpersTreasuryOutboundTransferPostParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/test_helpers/treasury/outbound_transfers/%s/post", id)
	outboundtransfer := &TreasuryOutboundTransfer{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundtransfer)
	return outboundtransfer, err
}

// Transitions a test OutboundTransfer to the returned status. The OutboundTransfer must already be in the posted state.
func (c v1TestHelpersTreasuryOutboundTransferService) ReturnOutboundTransfer(ctx context.Context, id string, params *TestHelpersTreasuryOutboundTransferReturnOutboundTransferParams) (*TreasuryOutboundTransfer, error) {
	if params == nil {
		params = &TestHelpersTreasuryOutboundTransferReturnOutboundTransferParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/test_helpers/treasury/outbound_transfers/%s/return", id)
	outboundtransfer := &TreasuryOutboundTransfer{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundtransfer)
	return outboundtransfer, err
}
