//
//
// File generated from our OpenAPI spec
//
//

// Package token provides the /v1/issuing/tokens APIs
package token

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /v1/issuing/tokens APIs.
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
	_, _ = fmt.Fprint(f, "token.Client{...}")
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

// Retrieves an Issuing Token object.
func Get(id string, params *stripe.IssuingTokenParams) (*stripe.IssuingToken, error) {
	return getC().Get(id, params)
}

// Retrieves an Issuing Token object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.IssuingTokenParams) (*stripe.IssuingToken, error) {
	path := stripe.FormatURLPath("/v1/issuing/tokens/%s", id)
	token := &stripe.IssuingToken{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, token)
	return token, err
}

// Attempts to update the specified Issuing Token object to the status specified.
func Update(id string, params *stripe.IssuingTokenParams) (*stripe.IssuingToken, error) {
	return getC().Update(id, params)
}

// Attempts to update the specified Issuing Token object to the status specified.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.IssuingTokenParams) (*stripe.IssuingToken, error) {
	path := stripe.FormatURLPath("/v1/issuing/tokens/%s", id)
	token := &stripe.IssuingToken{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, token)
	return token, err
}

// Lists all Issuing Token objects for a given card.
func List(params *stripe.IssuingTokenListParams) *Iter {
	return getC().List(params)
}

// Lists all Issuing Token objects for a given card.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) List(listParams *stripe.IssuingTokenListParams) *Iter {
	return &Iter{
		Iter: stripe.GetIter(listParams, func(p *stripe.Params, b *form.Values) ([]interface{}, stripe.ListContainer, error) {
			list := &stripe.IssuingTokenList{}
			err := c.B.CallRaw(http.MethodGet, "/v1/issuing/tokens", c.apiKey(), []byte(b.Encode()), p, list)

			ret := make([]interface{}, len(list.Data))
			for i, v := range list.Data {
				ret[i] = v
			}

			return ret, list, err
		}),
	}
}

// Iter is an iterator for issuing tokens.
type Iter struct {
	*stripe.Iter
}

// IssuingToken returns the issuing token which the iterator is currently pointing to.
func (i *Iter) IssuingToken() *stripe.IssuingToken {
	return i.Current().(*stripe.IssuingToken)
}

// IssuingTokenList returns the current list object which the iterator is
// currently using. List objects will change as new API calls are made to
// continue pagination.
func (i *Iter) IssuingTokenList() *stripe.IssuingTokenList {
	return i.List().(*stripe.IssuingTokenList)
}

func getC() *Client {
	return NewClient(stripe.Key, stripe.GetBackend(stripe.APIBackend))
}
