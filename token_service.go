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

// v1TokenService is used to invoke /v1/tokens APIs.
type v1TokenService struct {
	B   Backend
	Key string `json:"-"`
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TokenService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TokenService{...}")
}

// Creates a single-use token that represents a bank account's details.
// You can use this token with any v1 API method in place of a bank account dictionary. You can only use this token once. To do so, attach it to a [connected account](https://docs.stripe.com/api#accounts) where [controller.requirement_collection](https://docs.stripe.com/api/accounts/object#account_object-controller-requirement_collection) is application, which includes Custom accounts.
func (c v1TokenService) Create(ctx context.Context, params *TokenCreateParams) (*Token, error) {
	if params == nil {
		params = &TokenCreateParams{}
	}
	params.Context = ctx
	token := &Token{}
	err := c.B.Call(http.MethodPost, "/v1/tokens", c.Key, params, token)
	return token, err
}

// Retrieves the token with the given ID.
func (c v1TokenService) Retrieve(ctx context.Context, id string, params *TokenRetrieveParams) (*Token, error) {
	if params == nil {
		params = &TokenRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/tokens/%s", id)
	token := &Token{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, token)
	return token, err
}
