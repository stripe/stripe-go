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

// v2CoreAccountTokenService is used to invoke accounttoken related APIs.
type v2CoreAccountTokenService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2CoreAccountTokenService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2CoreAccountTokenService{...}")
}

func (c v2CoreAccountTokenService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Create an account token with a publishable key and pass it to the Accounts v2 API to
// create or update an account without its data touching your server.
// Learn more about [account tokens](https://docs.stripe.com/connect/account-tokens).
// In live mode, you must create account tokens using a live publishable key.
// In a sandbox, you can create account tokens with secret or publishable keys.
func (c v2CoreAccountTokenService) Create(ctx context.Context, params *V2CoreAccountTokenCreateParams) (*V2CoreAccountToken, error) {
	if params == nil {
		params = &V2CoreAccountTokenCreateParams{}
	}
	params.Context = ctx
	accounttoken := &V2CoreAccountToken{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/account_tokens", c.apiKey(), params, accounttoken)
	return accounttoken, err
}

// Retrieves an Account Token.
func (c v2CoreAccountTokenService) Retrieve(ctx context.Context, id string, params *V2CoreAccountTokenRetrieveParams) (*V2CoreAccountToken, error) {
	if params == nil {
		params = &V2CoreAccountTokenRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/account_tokens/%s", id)
	accounttoken := &V2CoreAccountToken{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, accounttoken)
	return accounttoken, err
}
