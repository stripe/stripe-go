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

// v1ReviewService is used to invoke /v1/reviews APIs.
type v1ReviewService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ReviewService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ReviewService{...}")
}

func (c v1ReviewService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves a Review object.
func (c v1ReviewService) Retrieve(ctx context.Context, id string, params *ReviewRetrieveParams) (*Review, error) {
	if params == nil {
		params = &ReviewRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/reviews/%s", id)
	review := &Review{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, review)
	return review, err
}

// Approves a Review object, closing it and removing it from the list of reviews.
func (c v1ReviewService) Approve(ctx context.Context, id string, params *ReviewApproveParams) (*Review, error) {
	if params == nil {
		params = &ReviewApproveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/reviews/%s/approve", id)
	review := &Review{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, review)
	return review, err
}

// Returns a list of Review objects that have open set to true. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
func (c v1ReviewService) List(ctx context.Context, listParams *ReviewListParams) *V1List[*Review] {
	if listParams == nil {
		listParams = &ReviewListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*Review], error) {
		list := &v1Page[*Review]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/reviews", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
