//
//
// File generated from our OpenAPI spec
//
//

// Package association provides the association related APIs
package association

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke association related APIs.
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
	_, _ = fmt.Fprint(f, "association.Client{...}")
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

// Finds a tax association object by PaymentIntent id.
func Find(params *stripe.TaxAssociationFindParams) (*stripe.TaxAssociation, error) {
	return getC().Find(params)
}

// Finds a tax association object by PaymentIntent id.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Find(params *stripe.TaxAssociationFindParams) (*stripe.TaxAssociation, error) {
	association := &stripe.TaxAssociation{}
	err := c.B.Call(
		http.MethodGet, "/v1/tax/associations/find", c.apiKey(), params, association)
	return association, err
}

func getC() *Client {
	return NewClient(stripe.Key, stripe.GetBackend(stripe.APIBackend))
}
