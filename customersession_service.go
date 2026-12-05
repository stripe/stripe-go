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

// v1CustomerSessionService is used to invoke /v1/customer_sessions APIs.
type v1CustomerSessionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1CustomerSessionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1CustomerSessionService{...}")
}

func (c v1CustomerSessionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a Customer Session object that includes a single-use client secret that you can use on your front-end to grant client-side API access for certain customer resources.
func (c v1CustomerSessionService) Create(ctx context.Context, params *CustomerSessionCreateParams) (*CustomerSession, error) {
	if params == nil {
		params = &CustomerSessionCreateParams{}
	}
	params.Context = ctx
	customersession := &CustomerSession{}
	err := c.B.Call(
		http.MethodPost, "/v1/customer_sessions", c.apiKey(), params, customersession)
	return customersession, err
}
