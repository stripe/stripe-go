//
//
// File generated from our OpenAPI spec
//
//

// Package accounttoken provides the accounttoken related APIs
package accounttoken

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke accounttoken related APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B stripe.Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c Client) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "accounttoken.Client{...}")
}

func (c Client) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return stripe.StringValue(c.key)
}

// NewClient creates a service client with the given API key and backends.
func NewClient(key string, backendAPI stripe.Backend) *Client {
	return &Client{B: backendAPI, key: &key}
}

// Create an account token with a publishable key and pass it to the Accounts v2 API to
// create or update an account without its data touching your server.
// Learn more about [account tokens](https://docs.stripe.com/connect/account-tokens).
// In live mode, you must create account tokens using a live publishable key.
// In a sandbox, you can create account tokens with secret or publishable keys.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2CoreAccountTokenParams) (*stripe.V2CoreAccountToken, error) {
	accounttoken := &stripe.V2CoreAccountToken{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/account_tokens", c.apiKey(), params, accounttoken)
	return accounttoken, err
}

// Retrieves an Account Token.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2CoreAccountTokenParams) (*stripe.V2CoreAccountToken, error) {
	path := stripe.FormatURLPath("/v2/core/account_tokens/%s", id)
	accounttoken := &stripe.V2CoreAccountToken{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, accounttoken)
	return accounttoken, err
}
