//
//
// File generated from our OpenAPI spec
//
//

// Package extension provides the extension related APIs
package extension

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke extension related APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Retrieve the current details of an Extension visible to the target account.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2ExtendExtensionParams) (*stripe.V2ExtendExtension, error) {
	path := stripe.FormatURLPath("/v2/extend/extensions/%s", id)
	extension := &stripe.V2ExtendExtension{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, extension)
	return extension, err
}

// List Extensions visible to the target account. Optionally filter by interface.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2ExtendExtensionListParams) stripe.Seq2[*stripe.V2ExtendExtension, error] {
	if listParams == nil {
		listParams = &stripe.V2ExtendExtensionListParams{}
	}
	return stripe.NewV2List("/v2/extend/extensions", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2ExtendExtension], error) {
		page := &stripe.V2Page[*stripe.V2ExtendExtension]{}
		err := c.B.Call(http.MethodGet, path, c.Key, p, page)
		return page, err
	}).All(listParams.Context)
}
