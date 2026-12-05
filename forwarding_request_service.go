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

// v1ForwardingRequestService is used to invoke /v1/forwarding/requests APIs.
type v1ForwardingRequestService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ForwardingRequestService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ForwardingRequestService{...}")
}

func (c v1ForwardingRequestService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a ForwardingRequest object.
func (c v1ForwardingRequestService) Create(ctx context.Context, params *ForwardingRequestCreateParams) (*ForwardingRequest, error) {
	if params == nil {
		params = &ForwardingRequestCreateParams{}
	}
	params.Context = ctx
	request := &ForwardingRequest{}
	err := c.B.Call(
		http.MethodPost, "/v1/forwarding/requests", c.apiKey(), params, request)
	return request, err
}

// Retrieves a ForwardingRequest object.
func (c v1ForwardingRequestService) Retrieve(ctx context.Context, id string, params *ForwardingRequestRetrieveParams) (*ForwardingRequest, error) {
	if params == nil {
		params = &ForwardingRequestRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/forwarding/requests/%s", id)
	request := &ForwardingRequest{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, request)
	return request, err
}

// Lists all ForwardingRequest objects.
func (c v1ForwardingRequestService) List(ctx context.Context, listParams *ForwardingRequestListParams) *V1List[*ForwardingRequest] {
	if listParams == nil {
		listParams = &ForwardingRequestListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*ForwardingRequest], error) {
		list := &v1Page[*ForwardingRequest]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/forwarding/requests", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
