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

// v1TopupService is used to invoke /v1/topups APIs.
type v1TopupService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TopupService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TopupService{...}")
}

func (c v1TopupService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Top up the balance of an account
func (c v1TopupService) Create(ctx context.Context, params *TopupCreateParams) (*Topup, error) {
	if params == nil {
		params = &TopupCreateParams{}
	}
	params.Context = ctx
	topup := &Topup{}
	err := c.B.Call(http.MethodPost, "/v1/topups", c.apiKey(), params, topup)
	return topup, err
}

// Retrieves the details of a top-up that has previously been created. Supply the unique top-up ID that was returned from your previous request, and Stripe will return the corresponding top-up information.
func (c v1TopupService) Retrieve(ctx context.Context, id string, params *TopupRetrieveParams) (*Topup, error) {
	if params == nil {
		params = &TopupRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/topups/%s", id)
	topup := &Topup{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, topup)
	return topup, err
}

// Updates the metadata of a top-up. Other top-up details are not editable by design.
func (c v1TopupService) Update(ctx context.Context, id string, params *TopupUpdateParams) (*Topup, error) {
	if params == nil {
		params = &TopupUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/topups/%s", id)
	topup := &Topup{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, topup)
	return topup, err
}

// Cancels a top-up. Only pending top-ups can be canceled.
func (c v1TopupService) Cancel(ctx context.Context, id string, params *TopupCancelParams) (*Topup, error) {
	path := FormatURLPath("/v1/topups/%s/cancel", id)
	topup := &Topup{}
	if params == nil {
		params = &TopupCancelParams{}
	}
	params.Context = ctx
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, topup)
	return topup, err
}

// Returns a list of top-ups.
func (c v1TopupService) List(ctx context.Context, listParams *TopupListParams) *V1List[*Topup] {
	if listParams == nil {
		listParams = &TopupListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*Topup], error) {
		list := &v1Page[*Topup]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/topups", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
