//
//
// File generated from our OpenAPI spec
//
//

// Package outboundroute provides the outboundroute related APIs
package outboundroute

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke outboundroute related APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Creates an outbound route.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2CoreVaultOutboundRouteParams) (*stripe.V2CoreVaultOutboundRoute, error) {
	outboundroute := &stripe.V2CoreVaultOutboundRoute{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/vault/outbound_routes", c.Key, params, outboundroute)
	return outboundroute, err
}

// Retrieves an outbound route by its resource ID.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2CoreVaultOutboundRouteParams) (*stripe.V2CoreVaultOutboundRoute, error) {
	path := stripe.FormatURLPath("/v2/core/vault/outbound_routes/%s", id)
	outboundroute := &stripe.V2CoreVaultOutboundRoute{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, outboundroute)
	return outboundroute, err
}

// Updates an outbound route. Omitted fields remain unchanged.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.V2CoreVaultOutboundRouteParams) (*stripe.V2CoreVaultOutboundRoute, error) {
	path := stripe.FormatURLPath("/v2/core/vault/outbound_routes/%s", id)
	outboundroute := &stripe.V2CoreVaultOutboundRoute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, outboundroute)
	return outboundroute, err
}

// Deletes an outbound route.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Del(id string, params *stripe.V2CoreVaultOutboundRouteParams) (*stripe.V2DeletedObject, error) {
	path := stripe.FormatURLPath("/v2/core/vault/outbound_routes/%s", id)
	deletedObj := &stripe.V2DeletedObject{}
	err := c.B.Call(http.MethodDelete, path, c.Key, params, deletedObj)
	return deletedObj, err
}

// Lists a page of the account's outbound routes.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2CoreVaultOutboundRouteListParams) stripe.Seq2[*stripe.V2CoreVaultOutboundRoute, error] {
	if listParams == nil {
		listParams = &stripe.V2CoreVaultOutboundRouteListParams{}
	}
	return stripe.NewV2List("/v2/core/vault/outbound_routes", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2CoreVaultOutboundRoute], error) {
		page := &stripe.V2Page[*stripe.V2CoreVaultOutboundRoute]{}
		err := c.B.Call(http.MethodGet, path, c.Key, p, page)
		return page, err
	}).All(listParams.Context)
}
