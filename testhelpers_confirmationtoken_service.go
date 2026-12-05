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

// v1TestHelpersConfirmationTokenService is used to invoke /v1/confirmation_tokens APIs.
type v1TestHelpersConfirmationTokenService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TestHelpersConfirmationTokenService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TestHelpersConfirmationTokenService{...}")
}

func (c v1TestHelpersConfirmationTokenService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a test mode Confirmation Token server side for your integration tests.
func (c v1TestHelpersConfirmationTokenService) Create(ctx context.Context, params *TestHelpersConfirmationTokenCreateParams) (*ConfirmationToken, error) {
	if params == nil {
		params = &TestHelpersConfirmationTokenCreateParams{}
	}
	params.Context = ctx
	confirmationtoken := &ConfirmationToken{}
	err := c.B.Call(
		http.MethodPost, "/v1/test_helpers/confirmation_tokens", c.apiKey(), params, confirmationtoken)
	return confirmationtoken, err
}
