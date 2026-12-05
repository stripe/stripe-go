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

// v1IssuingCardholderService is used to invoke /v1/issuing/cardholders APIs.
type v1IssuingCardholderService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1IssuingCardholderService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1IssuingCardholderService{...}")
}

func (c v1IssuingCardholderService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new Issuing Cardholder object that can be issued cards.
func (c v1IssuingCardholderService) Create(ctx context.Context, params *IssuingCardholderCreateParams) (*IssuingCardholder, error) {
	if params == nil {
		params = &IssuingCardholderCreateParams{}
	}
	params.Context = ctx
	cardholder := &IssuingCardholder{}
	err := c.B.Call(
		http.MethodPost, "/v1/issuing/cardholders", c.apiKey(), params, cardholder)
	return cardholder, err
}

// Retrieves an Issuing Cardholder object.
func (c v1IssuingCardholderService) Retrieve(ctx context.Context, id string, params *IssuingCardholderRetrieveParams) (*IssuingCardholder, error) {
	if params == nil {
		params = &IssuingCardholderRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/cardholders/%s", id)
	cardholder := &IssuingCardholder{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, cardholder)
	return cardholder, err
}

// Updates the specified Issuing Cardholder object by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
func (c v1IssuingCardholderService) Update(ctx context.Context, id string, params *IssuingCardholderUpdateParams) (*IssuingCardholder, error) {
	if params == nil {
		params = &IssuingCardholderUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/cardholders/%s", id)
	cardholder := &IssuingCardholder{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, cardholder)
	return cardholder, err
}

// Returns a list of Issuing Cardholder objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
func (c v1IssuingCardholderService) List(ctx context.Context, listParams *IssuingCardholderListParams) *V1List[*IssuingCardholder] {
	if listParams == nil {
		listParams = &IssuingCardholderListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*IssuingCardholder], error) {
		list := &v1Page[*IssuingCardholder]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/issuing/cardholders", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
