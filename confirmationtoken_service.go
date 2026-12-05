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

// v1ConfirmationTokenService is used to invoke /v1/confirmation_tokens APIs.
type v1ConfirmationTokenService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ConfirmationTokenService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ConfirmationTokenService{...}")
}

func (c v1ConfirmationTokenService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves an existing ConfirmationToken object
func (c v1ConfirmationTokenService) Retrieve(ctx context.Context, id string, params *ConfirmationTokenRetrieveParams) (*ConfirmationToken, error) {
	if params == nil {
		params = &ConfirmationTokenRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/confirmation_tokens/%s", id)
	confirmationtoken := &ConfirmationToken{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, confirmationtoken)
	return confirmationtoken, err
}
