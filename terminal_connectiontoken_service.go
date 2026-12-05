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

// v1TerminalConnectionTokenService is used to invoke /v1/terminal/connection_tokens APIs.
type v1TerminalConnectionTokenService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TerminalConnectionTokenService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TerminalConnectionTokenService{...}")
}

func (c v1TerminalConnectionTokenService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// To connect to a reader the Stripe Terminal SDK needs to retrieve a short-lived connection token from Stripe, proxied through your server. On your backend, add an endpoint that creates and returns a connection token.
func (c v1TerminalConnectionTokenService) Create(ctx context.Context, params *TerminalConnectionTokenCreateParams) (*TerminalConnectionToken, error) {
	if params == nil {
		params = &TerminalConnectionTokenCreateParams{}
	}
	params.Context = ctx
	connectiontoken := &TerminalConnectionToken{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/connection_tokens", c.apiKey(), params, connectiontoken)
	return connectiontoken, err
}
