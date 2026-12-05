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

// v1SourceService is used to invoke /v1/sources APIs.
type v1SourceService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1SourceService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1SourceService{...}")
}

func (c v1SourceService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new source object.
func (c v1SourceService) Create(ctx context.Context, params *SourceCreateParams) (*Source, error) {
	if params == nil {
		params = &SourceCreateParams{}
	}
	params.Context = ctx
	source := &Source{}
	err := c.B.Call(http.MethodPost, "/v1/sources", c.apiKey(), params, source)
	return source, err
}

// Retrieves an existing source object. Supply the unique source ID from a source creation request and Stripe will return the corresponding up-to-date source object information.
func (c v1SourceService) Retrieve(ctx context.Context, id string, params *SourceRetrieveParams) (*Source, error) {
	if params == nil {
		params = &SourceRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/sources/%s", id)
	source := &Source{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, source)
	return source, err
}

// Updates the specified source by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
//
// This request accepts the metadata and owner as arguments. It is also possible to update type specific information for selected payment methods. Please refer to our [payment method guides](https://docs.stripe.com/docs/sources) for more detail.
func (c v1SourceService) Update(ctx context.Context, id string, params *SourceUpdateParams) (*Source, error) {
	if params == nil {
		params = &SourceUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/sources/%s", id)
	source := &Source{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, source)
	return source, err
}

// Delete a specified source for a given customer.
func (c v1SourceService) Detach(ctx context.Context, id string, params *SourceDetachParams) (*Source, error) {
	if params.Customer == nil {
		return nil, fmt.Errorf(
			"invalid source detach params: Customer needs to be set")
	}
	if params == nil {
		params = &SourceDetachParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/customers/%s/sources/%s", StringValue(params.Customer), id)
	source := &Source{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, source)
	return source, err
}
