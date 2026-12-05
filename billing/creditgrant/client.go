//
//
// File generated from our OpenAPI spec
//
//

// Package creditgrant provides the /v1/billing/credit_grants APIs
package creditgrant

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /v1/billing/credit_grants APIs.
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
	_, _ = fmt.Fprint(f, "creditgrant.Client{...}")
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

// Creates a credit grant.
func New(params *stripe.BillingCreditGrantParams) (*stripe.BillingCreditGrant, error) {
	return getC().New(params)
}

// Creates a credit grant.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.BillingCreditGrantParams) (*stripe.BillingCreditGrant, error) {
	creditgrant := &stripe.BillingCreditGrant{}
	err := c.B.Call(
		http.MethodPost, "/v1/billing/credit_grants", c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Retrieves a credit grant.
func Get(id string, params *stripe.BillingCreditGrantParams) (*stripe.BillingCreditGrant, error) {
	return getC().Get(id, params)
}

// Retrieves a credit grant.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.BillingCreditGrantParams) (*stripe.BillingCreditGrant, error) {
	path := stripe.FormatURLPath("/v1/billing/credit_grants/%s", id)
	creditgrant := &stripe.BillingCreditGrant{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Updates a credit grant.
func Update(id string, params *stripe.BillingCreditGrantParams) (*stripe.BillingCreditGrant, error) {
	return getC().Update(id, params)
}

// Updates a credit grant.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.BillingCreditGrantParams) (*stripe.BillingCreditGrant, error) {
	path := stripe.FormatURLPath("/v1/billing/credit_grants/%s", id)
	creditgrant := &stripe.BillingCreditGrant{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Expires a credit grant.
func Expire(id string, params *stripe.BillingCreditGrantExpireParams) (*stripe.BillingCreditGrant, error) {
	return getC().Expire(id, params)
}

// Expires a credit grant.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Expire(id string, params *stripe.BillingCreditGrantExpireParams) (*stripe.BillingCreditGrant, error) {
	path := stripe.FormatURLPath("/v1/billing/credit_grants/%s/expire", id)
	creditgrant := &stripe.BillingCreditGrant{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Voids a credit grant.
func VoidGrant(id string, params *stripe.BillingCreditGrantVoidGrantParams) (*stripe.BillingCreditGrant, error) {
	return getC().VoidGrant(id, params)
}

// Voids a credit grant.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) VoidGrant(id string, params *stripe.BillingCreditGrantVoidGrantParams) (*stripe.BillingCreditGrant, error) {
	path := stripe.FormatURLPath("/v1/billing/credit_grants/%s/void", id)
	creditgrant := &stripe.BillingCreditGrant{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Retrieve a list of credit grants.
func List(params *stripe.BillingCreditGrantListParams) *Iter {
	return getC().List(params)
}

// Retrieve a list of credit grants.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) List(listParams *stripe.BillingCreditGrantListParams) *Iter {
	return &Iter{
		Iter: stripe.GetIter(listParams, func(p *stripe.Params, b *form.Values) ([]interface{}, stripe.ListContainer, error) {
			list := &stripe.BillingCreditGrantList{}
			err := c.B.CallRaw(http.MethodGet, "/v1/billing/credit_grants", c.apiKey(), []byte(b.Encode()), p, list)

			ret := make([]interface{}, len(list.Data))
			for i, v := range list.Data {
				ret[i] = v
			}

			return ret, list, err
		}),
	}
}

// Iter is an iterator for billing credit grants.
type Iter struct {
	*stripe.Iter
}

// BillingCreditGrant returns the billing credit grant which the iterator is currently pointing to.
func (i *Iter) BillingCreditGrant() *stripe.BillingCreditGrant {
	return i.Current().(*stripe.BillingCreditGrant)
}

// BillingCreditGrantList returns the current list object which the iterator is
// currently using. List objects will change as new API calls are made to
// continue pagination.
func (i *Iter) BillingCreditGrantList() *stripe.BillingCreditGrantList {
	return i.List().(*stripe.BillingCreditGrantList)
}

func getC() *Client {
	return NewClient(stripe.Key, stripe.GetBackend(stripe.APIBackend))
}
