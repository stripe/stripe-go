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

// v1AccountSessionService is used to invoke /v1/account_sessions APIs.
type v1AccountSessionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1AccountSessionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1AccountSessionService{...}")
}

func (c v1AccountSessionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates an AccountSession object that includes a single-use token that the platform can use on their front-end to grant client-side API access.
func (c v1AccountSessionService) Create(ctx context.Context, params *AccountSessionCreateParams) (*AccountSession, error) {
	if params == nil {
		params = &AccountSessionCreateParams{}
	}
	params.Context = ctx
	accountsession := &AccountSession{}
	err := c.B.Call(
		http.MethodPost, "/v1/account_sessions", c.apiKey(), params, accountsession)
	return accountsession, err
}
