// Package rawrequest provides sending stripe-flavored untyped HTTP calls
package rawrequest

import (
	"fmt"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke raw requests against the specified backend
type Client struct {
	B stripe.RawRequestBackend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [NewClient] instead.
	Key string `json:"-"`
	key *string
}

// NewClient creates a raw request client with the given API key and backend.
func NewClient(key string, b stripe.RawRequestBackend) *Client {
	return &Client{B: b, key: &key}
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c Client) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "rawrequest.Client{...}")
}

func (c Client) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return stripe.StringValue(c.key)
}

func (c Client) RawRequest(method string, path string, content string, params *stripe.RawParams) (*stripe.APIResponse, error) {
	return c.B.RawRequest(method, path, c.apiKey(), content, params)
}
