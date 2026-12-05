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

// v1IssuingCardService is used to invoke /v1/issuing/cards APIs.
type v1IssuingCardService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1IssuingCardService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1IssuingCardService{...}")
}

func (c v1IssuingCardService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates an Issuing Card object.
func (c v1IssuingCardService) Create(ctx context.Context, params *IssuingCardCreateParams) (*IssuingCard, error) {
	if params == nil {
		params = &IssuingCardCreateParams{}
	}
	params.Context = ctx
	card := &IssuingCard{}
	err := c.B.Call(
		http.MethodPost, "/v1/issuing/cards", c.apiKey(), params, card)
	return card, err
}

// Retrieves an Issuing Card object.
func (c v1IssuingCardService) Retrieve(ctx context.Context, id string, params *IssuingCardRetrieveParams) (*IssuingCard, error) {
	if params == nil {
		params = &IssuingCardRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/cards/%s", id)
	card := &IssuingCard{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, card)
	return card, err
}

// Updates the specified Issuing Card object by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
func (c v1IssuingCardService) Update(ctx context.Context, id string, params *IssuingCardUpdateParams) (*IssuingCard, error) {
	if params == nil {
		params = &IssuingCardUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/cards/%s", id)
	card := &IssuingCard{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, card)
	return card, err
}

// Returns a list of Issuing Card objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
func (c v1IssuingCardService) List(ctx context.Context, listParams *IssuingCardListParams) *V1List[*IssuingCard] {
	if listParams == nil {
		listParams = &IssuingCardListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*IssuingCard], error) {
		list := &v1Page[*IssuingCard]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/issuing/cards", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
