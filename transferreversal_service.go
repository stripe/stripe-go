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

// v1TransferReversalService is used to invoke /v1/transfers/{id}/reversals APIs.
type v1TransferReversalService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TransferReversalService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TransferReversalService{...}")
}

func (c v1TransferReversalService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// When you create a new reversal, you must specify a transfer to create it on.
//
// When reversing transfers, you can optionally reverse part of the transfer. You can do so as many times as you wish until the entire transfer has been reversed.
//
// Once entirely reversed, a transfer can't be reversed again. This method will return an error when called on an already-reversed transfer, or when trying to reverse more money than is left on a transfer.
func (c v1TransferReversalService) Create(ctx context.Context, params *TransferReversalCreateParams) (*TransferReversal, error) {
	if params == nil {
		params = &TransferReversalCreateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/transfers/%s/reversals", StringValue(params.ID))
	transferreversal := &TransferReversal{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, transferreversal)
	return transferreversal, err
}

// By default, you can see the 10 most recent reversals stored directly on the transfer object, but you can also retrieve details about a specific reversal stored on the transfer.
func (c v1TransferReversalService) Retrieve(ctx context.Context, id string, params *TransferReversalRetrieveParams) (*TransferReversal, error) {
	if params == nil {
		params = &TransferReversalRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/transfers/%s/reversals/%s", StringValue(params.ID), id)
	transferreversal := &TransferReversal{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transferreversal)
	return transferreversal, err
}

// Updates the specified reversal by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
//
// This request only accepts metadata and description as arguments.
func (c v1TransferReversalService) Update(ctx context.Context, id string, params *TransferReversalUpdateParams) (*TransferReversal, error) {
	if params == nil {
		params = &TransferReversalUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/transfers/%s/reversals/%s", StringValue(params.ID), id)
	transferreversal := &TransferReversal{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, transferreversal)
	return transferreversal, err
}

// You can see a list of the reversals belonging to a specific transfer. Note that the 10 most recent reversals are always available by default on the transfer object. If you need more than those 10, you can use this API method and the limit and starting_after parameters to page through additional reversals.
func (c v1TransferReversalService) List(ctx context.Context, listParams *TransferReversalListParams) *V1List[*TransferReversal] {
	if listParams == nil {
		listParams = &TransferReversalListParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v1/transfers/%s/reversals", StringValue(listParams.ID))
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TransferReversal], error) {
		list := &v1Page[*TransferReversal]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
