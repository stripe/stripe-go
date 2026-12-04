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
	B   Backend
	Key string `json:"-"`
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1CustomerSessionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1CustomerSessionService{...}")
}

// Creates a Customer Session object that includes a single-use client secret that you can use on your front-end to grant client-side API access for certain customer resources.
func (c v1CustomerSessionService) Create(ctx context.Context, params *CustomerSessionCreateParams) (*CustomerSession, error) {
	if params == nil {
		params = &CustomerSessionCreateParams{}
	}
	params.Context = ctx
	customersession := &CustomerSession{}
	err := c.B.Call(
		http.MethodPost, "/v1/customer_sessions", c.Key, params, customersession)
	return customersession, err
}
