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

// v2CoreAccountLinkService is used to invoke accountlink related APIs.
type v2CoreAccountLinkService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2CoreAccountLinkService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2CoreAccountLinkService{...}")
}

func (c v2CoreAccountLinkService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates an AccountLink object that includes a single-use URL that an account can use to access a Stripe-hosted flow for collecting or updating required information, or to access its Stripe-hosted Dashboard.
func (c v2CoreAccountLinkService) Create(ctx context.Context, params *V2CoreAccountLinkCreateParams) (*V2CoreAccountLink, error) {
	if params == nil {
		params = &V2CoreAccountLinkCreateParams{}
	}
	params.Context = ctx
	accountlink := &V2CoreAccountLink{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/account_links", c.apiKey(), params, accountlink)
	return accountlink, err
}
