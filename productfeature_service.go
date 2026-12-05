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

// v1ProductFeatureService is used to invoke /v1/products/{product}/features APIs.
type v1ProductFeatureService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ProductFeatureService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ProductFeatureService{...}")
}

func (c v1ProductFeatureService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a product_feature, which represents a feature attachment to a product
func (c v1ProductFeatureService) Create(ctx context.Context, params *ProductFeatureCreateParams) (*ProductFeature, error) {
	if params == nil {
		params = &ProductFeatureCreateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/products/%s/features", StringValue(params.Product))
	productfeature := &ProductFeature{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, productfeature)
	return productfeature, err
}

// Retrieves a product_feature, which represents a feature attachment to a product
func (c v1ProductFeatureService) Retrieve(ctx context.Context, id string, params *ProductFeatureRetrieveParams) (*ProductFeature, error) {
	if params == nil {
		params = &ProductFeatureRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/products/%s/features/%s", StringValue(params.Product), id)
	productfeature := &ProductFeature{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, productfeature)
	return productfeature, err
}

// Deletes the feature attachment to a product
func (c v1ProductFeatureService) Delete(ctx context.Context, id string, params *ProductFeatureDeleteParams) (*ProductFeature, error) {
	if params == nil {
		params = &ProductFeatureDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/products/%s/features/%s", StringValue(params.Product), id)
	productfeature := &ProductFeature{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, productfeature)
	return productfeature, err
}

// Retrieve a list of features for a product
func (c v1ProductFeatureService) List(ctx context.Context, listParams *ProductFeatureListParams) *V1List[*ProductFeature] {
	if listParams == nil {
		listParams = &ProductFeatureListParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v1/products/%s/features", StringValue(listParams.Product))
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*ProductFeature], error) {
		list := &v1Page[*ProductFeature]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
