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

	"github.com/stripe/stripe-go/v87/form"
)

// v1TreasuryInboundTransferService is used to invoke /v1/treasury/inbound_transfers APIs.
type v1TreasuryInboundTransferService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TreasuryInboundTransferService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TreasuryInboundTransferService{...}")
}

func (c v1TreasuryInboundTransferService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates an InboundTransfer.
func (c v1TreasuryInboundTransferService) Create(ctx context.Context, params *TreasuryInboundTransferCreateParams) (*TreasuryInboundTransfer, error) {
	if params == nil {
		params = &TreasuryInboundTransferCreateParams{}
	}
	params.Context = ctx
	inboundtransfer := &TreasuryInboundTransfer{}
	err := c.B.Call(
		http.MethodPost, "/v1/treasury/inbound_transfers", c.apiKey(), params, inboundtransfer)
	return inboundtransfer, err
}

// Retrieves the details of an existing InboundTransfer.
func (c v1TreasuryInboundTransferService) Retrieve(ctx context.Context, id string, params *TreasuryInboundTransferRetrieveParams) (*TreasuryInboundTransfer, error) {
	if params == nil {
		params = &TreasuryInboundTransferRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/inbound_transfers/%s", id)
	inboundtransfer := &TreasuryInboundTransfer{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, inboundtransfer)
	return inboundtransfer, err
}

// Cancels an InboundTransfer.
func (c v1TreasuryInboundTransferService) Cancel(ctx context.Context, id string, params *TreasuryInboundTransferCancelParams) (*TreasuryInboundTransfer, error) {
	if params == nil {
		params = &TreasuryInboundTransferCancelParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/inbound_transfers/%s/cancel", id)
	inboundtransfer := &TreasuryInboundTransfer{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, inboundtransfer)
	return inboundtransfer, err
}

// Returns a list of InboundTransfers sent from the specified FinancialAccount.
func (c v1TreasuryInboundTransferService) List(ctx context.Context, listParams *TreasuryInboundTransferListParams) *V1List[*TreasuryInboundTransfer] {
	if listParams == nil {
		listParams = &TreasuryInboundTransferListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TreasuryInboundTransfer], error) {
		list := &v1Page[*TreasuryInboundTransfer]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/treasury/inbound_transfers", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
