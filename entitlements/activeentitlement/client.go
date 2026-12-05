//
//
// File generated from our OpenAPI spec
//
//

// Package activeentitlement provides the /v1/entitlements/active_entitlements APIs
package activeentitlement

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /v1/entitlements/active_entitlements APIs.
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
	_, _ = fmt.Fprint(f, "activeentitlement.Client{...}")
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

// Retrieve an active entitlement
func Get(id string, params *stripe.EntitlementsActiveEntitlementParams) (*stripe.EntitlementsActiveEntitlement, error) {
	return getC().Get(id, params)
}

// Retrieve an active entitlement
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.EntitlementsActiveEntitlementParams) (*stripe.EntitlementsActiveEntitlement, error) {
	path := stripe.FormatURLPath("/v1/entitlements/active_entitlements/%s", id)
	activeentitlement := &stripe.EntitlementsActiveEntitlement{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, activeentitlement)
	return activeentitlement, err
}

// Retrieve a list of active entitlements for a customer
func List(params *stripe.EntitlementsActiveEntitlementListParams) *Iter {
	return getC().List(params)
}

// Retrieve a list of active entitlements for a customer
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) List(listParams *stripe.EntitlementsActiveEntitlementListParams) *Iter {
	return &Iter{
		Iter: stripe.GetIter(listParams, func(p *stripe.Params, b *form.Values) ([]interface{}, stripe.ListContainer, error) {
			list := &stripe.EntitlementsActiveEntitlementList{}
			err := c.B.CallRaw(http.MethodGet, "/v1/entitlements/active_entitlements", c.apiKey(), []byte(b.Encode()), p, list)

			ret := make([]interface{}, len(list.Data))
			for i, v := range list.Data {
				ret[i] = v
			}

			return ret, list, err
		}),
	}
}

// Iter is an iterator for entitlements active entitlements.
type Iter struct {
	*stripe.Iter
}

// EntitlementsActiveEntitlement returns the entitlements active entitlement which the iterator is currently pointing to.
func (i *Iter) EntitlementsActiveEntitlement() *stripe.EntitlementsActiveEntitlement {
	return i.Current().(*stripe.EntitlementsActiveEntitlement)
}

// EntitlementsActiveEntitlementList returns the current list object which the iterator is
// currently using. List objects will change as new API calls are made to
// continue pagination.
func (i *Iter) EntitlementsActiveEntitlementList() *stripe.EntitlementsActiveEntitlementList {
	return i.List().(*stripe.EntitlementsActiveEntitlementList)
}

func getC() *Client {
	return NewClient(stripe.Key, stripe.GetBackend(stripe.APIBackend))
}
