//
//
// File generated from our OpenAPI spec
//
//

// Package trialoffer provides the /v1/product_catalog/trial_offers APIs
package trialoffer

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /v1/product_catalog/trial_offers APIs.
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
	_, _ = fmt.Fprint(f, "trialoffer.Client{...}")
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

// Creates a trial offer.
func New(params *stripe.ProductCatalogTrialOfferParams) (*stripe.ProductCatalogTrialOffer, error) {
	return getC().New(params)
}

// Creates a trial offer.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.ProductCatalogTrialOfferParams) (*stripe.ProductCatalogTrialOffer, error) {
	trialoffer := &stripe.ProductCatalogTrialOffer{}
	err := c.B.Call(
		http.MethodPost, "/v1/product_catalog/trial_offers", c.apiKey(), params, trialoffer)
	return trialoffer, err
}

// Retrieves the trial offer with the given ID.
func Get(id string, params *stripe.ProductCatalogTrialOfferParams) (*stripe.ProductCatalogTrialOffer, error) {
	return getC().Get(id, params)
}

// Retrieves the trial offer with the given ID.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.ProductCatalogTrialOfferParams) (*stripe.ProductCatalogTrialOffer, error) {
	path := stripe.FormatURLPath("/v1/product_catalog/trial_offers/%s", id)
	trialoffer := &stripe.ProductCatalogTrialOffer{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, trialoffer)
	return trialoffer, err
}

// Updates the specified trial offer by setting the values of the parameters passed. Any parameters not provided are left unchanged.
func Update(id string, params *stripe.ProductCatalogTrialOfferParams) (*stripe.ProductCatalogTrialOffer, error) {
	return getC().Update(id, params)
}

// Updates the specified trial offer by setting the values of the parameters passed. Any parameters not provided are left unchanged.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.ProductCatalogTrialOfferParams) (*stripe.ProductCatalogTrialOffer, error) {
	path := stripe.FormatURLPath("/v1/product_catalog/trial_offers/%s", id)
	trialoffer := &stripe.ProductCatalogTrialOffer{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, trialoffer)
	return trialoffer, err
}

// Returns a list of trial offers.
func List(params *stripe.ProductCatalogTrialOfferListParams) *Iter {
	return getC().List(params)
}

// Returns a list of trial offers.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) List(listParams *stripe.ProductCatalogTrialOfferListParams) *Iter {
	return &Iter{
		Iter: stripe.GetIter(listParams, func(p *stripe.Params, b *form.Values) ([]interface{}, stripe.ListContainer, error) {
			list := &stripe.ProductCatalogTrialOfferList{}
			err := c.B.CallRaw(http.MethodGet, "/v1/product_catalog/trial_offers", c.apiKey(), []byte(b.Encode()), p, list)

			ret := make([]interface{}, len(list.Data))
			for i, v := range list.Data {
				ret[i] = v
			}

			return ret, list, err
		}),
	}
}

// Iter is an iterator for product catalog trial offers.
type Iter struct {
	*stripe.Iter
}

// ProductCatalogTrialOffer returns the product catalog trial offer which the iterator is currently pointing to.
func (i *Iter) ProductCatalogTrialOffer() *stripe.ProductCatalogTrialOffer {
	return i.Current().(*stripe.ProductCatalogTrialOffer)
}

// ProductCatalogTrialOfferList returns the current list object which the iterator is
// currently using. List objects will change as new API calls are made to
// continue pagination.
func (i *Iter) ProductCatalogTrialOfferList() *stripe.ProductCatalogTrialOfferList {
	return i.List().(*stripe.ProductCatalogTrialOfferList)
}

func getC() *Client {
	return NewClient(stripe.Key, stripe.GetBackend(stripe.APIBackend))
}
