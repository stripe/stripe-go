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

// v2CoreAccountsPersonTokenService is used to invoke persontoken related APIs.
type v2CoreAccountsPersonTokenService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2CoreAccountsPersonTokenService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2CoreAccountsPersonTokenService{...}")
}

func (c v2CoreAccountsPersonTokenService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a single-use token that represents the details for a person. Use this when you create or update persons associated with an Account v2. Learn more about [account tokens](https://docs.stripe.com/connect/account-tokens).
// In live mode, you must create person tokens using a live publishable key.
// In a sandbox, you can create person tokens with secret or publishable keys.
func (c v2CoreAccountsPersonTokenService) Create(ctx context.Context, params *V2CoreAccountsPersonTokenCreateParams) (*V2CoreAccountPersonToken, error) {
	if params == nil {
		params = &V2CoreAccountsPersonTokenCreateParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/person_tokens", StringValue(params.AccountID))
	accountpersontoken := &V2CoreAccountPersonToken{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, accountpersontoken)
	return accountpersontoken, err
}

// Retrieves a Person Token associated with an Account.
func (c v2CoreAccountsPersonTokenService) Retrieve(ctx context.Context, id string, params *V2CoreAccountsPersonTokenRetrieveParams) (*V2CoreAccountPersonToken, error) {
	if params == nil {
		params = &V2CoreAccountsPersonTokenRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/person_tokens/%s", StringValue(params.AccountID), id)
	accountpersontoken := &V2CoreAccountPersonToken{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, accountpersontoken)
	return accountpersontoken, err
}
