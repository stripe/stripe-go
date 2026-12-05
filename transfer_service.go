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

// v1TransferService is used to invoke /v1/transfers APIs.
type v1TransferService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TransferService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TransferService{...}")
}

func (c v1TransferService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// To send funds from your Stripe account to a connected account, you create a new transfer object. Your [Stripe balance](https://docs.stripe.com/api#balance) must be able to cover the transfer amount, or you'll receive an “Insufficient Funds” error.
func (c v1TransferService) Create(ctx context.Context, params *TransferCreateParams) (*Transfer, error) {
	if params == nil {
		params = &TransferCreateParams{}
	}
	params.Context = ctx
	transfer := &Transfer{}
	err := c.B.Call(
		http.MethodPost, "/v1/transfers", c.apiKey(), params, transfer)
	return transfer, err
}

// Retrieves the details of an existing transfer. Supply the unique transfer ID from either a transfer creation request or the transfer list, and Stripe will return the corresponding transfer information.
func (c v1TransferService) Retrieve(ctx context.Context, id string, params *TransferRetrieveParams) (*Transfer, error) {
	if params == nil {
		params = &TransferRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/transfers/%s", id)
	transfer := &Transfer{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transfer)
	return transfer, err
}

// Updates the specified transfer by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
//
// This request accepts only metadata as an argument.
func (c v1TransferService) Update(ctx context.Context, id string, params *TransferUpdateParams) (*Transfer, error) {
	if params == nil {
		params = &TransferUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/transfers/%s", id)
	transfer := &Transfer{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, transfer)
	return transfer, err
}

// Returns a list of existing transfers sent to connected accounts. The transfers are returned in sorted order, with the most recently created transfers appearing first.
func (c v1TransferService) List(ctx context.Context, listParams *TransferListParams) *V1List[*Transfer] {
	if listParams == nil {
		listParams = &TransferListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*Transfer], error) {
		list := &v1Page[*Transfer]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/transfers", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
