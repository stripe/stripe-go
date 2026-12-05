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

// v1EphemeralKeyService is used to invoke /v1/ephemeral_keys APIs.
type v1EphemeralKeyService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1EphemeralKeyService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1EphemeralKeyService{...}")
}

func (c v1EphemeralKeyService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a short-lived API key for a given resource.
func (c v1EphemeralKeyService) Create(ctx context.Context, params *EphemeralKeyCreateParams) (*EphemeralKey, error) {
	if params == nil {
		params = &EphemeralKeyCreateParams{}
	}
	params.Context = ctx
	ephemeralkey := &EphemeralKey{}
	err := c.B.Call(
		http.MethodPost, "/v1/ephemeral_keys", c.apiKey(), params, ephemeralkey)
	return ephemeralkey, err
}

// Invalidates a short-lived API key for a given resource.
func (c v1EphemeralKeyService) Delete(ctx context.Context, id string, params *EphemeralKeyDeleteParams) (*EphemeralKey, error) {
	if params == nil {
		params = &EphemeralKeyDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/ephemeral_keys/%s", id)
	ephemeralkey := &EphemeralKey{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, ephemeralkey)
	return ephemeralkey, err
}
