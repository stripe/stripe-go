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

	"github.com/stripe/stripe-go/v87/form"
)

// v1ClimateProductService is used to invoke /v1/climate/products APIs.
type v1ClimateProductService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ClimateProductService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ClimateProductService{...}")
}

func (c v1ClimateProductService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of a Climate product with the given ID.
func (c v1ClimateProductService) Retrieve(ctx context.Context, id string, params *ClimateProductRetrieveParams) (*ClimateProduct, error) {
	if params == nil {
		params = &ClimateProductRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/climate/products/%s", id)
	product := &ClimateProduct{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, product)
	return product, err
}

// Lists all available Climate product objects.
func (c v1ClimateProductService) List(ctx context.Context, listParams *ClimateProductListParams) *V1List[*ClimateProduct] {
	if listParams == nil {
		listParams = &ClimateProductListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*ClimateProduct], error) {
		list := &v1Page[*ClimateProduct]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/climate/products", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
