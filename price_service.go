//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/stripe/stripe-go/v87/form"
)

// v1PriceService is used to invoke /v1/prices APIs.
type v1PriceService struct {
	B   Backend
	Key string
}

// Creates a new [Price for an existing <a href="https://docs.stripe.com/api/products">Product](https://docs.stripe.com/api/prices). The Price can be recurring or one-time.
func (c v1PriceService) Create(ctx context.Context, params *PriceCreateParams) (*Price, error) {
	if params == nil {
		params = &PriceCreateParams{}
	}
	params.Context = ctx
	price := &Price{}
	err := c.B.Call(http.MethodPost, "/v1/prices", c.Key, params, price)
	return price, err
}

// Retrieves the price with the given ID.
func (c v1PriceService) Retrieve(ctx context.Context, id string, params *PriceRetrieveParams) (*Price, error) {
	if params == nil {
		params = &PriceRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/prices/%s", id)
	price := &Price{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, price)
	return price, err
}

// Updates the specified price by setting the values of the parameters passed. Any parameters not provided are left unchanged.
func (c v1PriceService) Update(ctx context.Context, id string, params *PriceUpdateParams) (*Price, error) {
	if params == nil {
		params = &PriceUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/prices/%s", id)
	price := &Price{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, price)
	return price, err
}

// Serializes a Price create request into a batch job JSONL line.
func (c v1PriceService) MarshalBatchCreate(params *PriceCreateParams) (string, error) {
	itemID, err := newUUID4()
	if err != nil {
		return "", err
	}

	item := struct {
		ID            string            `json:"id"`
		Context       string            `json:"context,omitempty"`
		StripeVersion string            `json:"stripe_version,omitempty"`
		PathParams    map[string]string `json:"path_params,omitempty"`
		Params        interface{}       `json:"params"`
	}{
		ID:            itemID,
		PathParams:    nil,
		StripeVersion: APIVersion,
	}
	if params != nil {
		item.Params = params
		if params.StripeContext != nil {
			item.Context = *params.StripeContext
		}
	}
	b, err := json.Marshal(item)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Serializes a Price update request into a batch job JSONL line.
func (c v1PriceService) MarshalBatchUpdate(id string, params *PriceUpdateParams) (string, error) {
	itemID, err := newUUID4()
	if err != nil {
		return "", err
	}

	item := struct {
		ID            string            `json:"id"`
		Context       string            `json:"context,omitempty"`
		StripeVersion string            `json:"stripe_version,omitempty"`
		PathParams    map[string]string `json:"path_params,omitempty"`
		Params        interface{}       `json:"params"`
	}{
		ID:            itemID,
		PathParams:    map[string]string{"price": id},
		StripeVersion: APIVersion,
	}
	if params != nil {
		item.Params = params
		if params.StripeContext != nil {
			item.Context = *params.StripeContext
		}
	}
	b, err := json.Marshal(item)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Returns a list of your active prices, excluding [inline prices](https://docs.stripe.com/docs/products-prices/how-products-and-prices-work#inline-pricing). For the list of inactive prices, set active to false.
func (c v1PriceService) List(ctx context.Context, listParams *PriceListParams) *V1List[*Price] {
	if listParams == nil {
		listParams = &PriceListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*Price], error) {
		list := &v1Page[*Price]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/prices", c.Key, []byte(b.Encode()), p, list)
		return list, err
	})
}

// Search for prices you've previously created using Stripe's [Search Query Language](https://docs.stripe.com/docs/search#search-query-language).
// Don't use search in read-after-write flows where strict consistency is necessary. Under normal operating
// conditions, data is searchable in less than a minute. Occasionally, propagation of new or updated data can be up
// to an hour behind during outages. Search functionality is not available to merchants in India.
func (c v1PriceService) Search(ctx context.Context, params *PriceSearchParams) *V1SearchList[*Price] {
	if params == nil {
		params = &PriceSearchParams{}
	}
	params.Context = ctx
	return newV1SearchList(ctx, params, func(ctx context.Context, p *Params, b *form.Values) (*v1SearchPage[*Price], error) {
		list := &v1SearchPage[*Price]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/prices/search", c.Key, []byte(b.Encode()), p, list)
		return list, err
	})
}
