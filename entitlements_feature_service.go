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

// v1EntitlementsFeatureService is used to invoke /v1/entitlements/features APIs.
type v1EntitlementsFeatureService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1EntitlementsFeatureService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1EntitlementsFeatureService{...}")
}

func (c v1EntitlementsFeatureService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a feature
func (c v1EntitlementsFeatureService) Create(ctx context.Context, params *EntitlementsFeatureCreateParams) (*EntitlementsFeature, error) {
	if params == nil {
		params = &EntitlementsFeatureCreateParams{}
	}
	params.Context = ctx
	feature := &EntitlementsFeature{}
	err := c.B.Call(
		http.MethodPost, "/v1/entitlements/features", c.apiKey(), params, feature)
	return feature, err
}

// Retrieves a feature
func (c v1EntitlementsFeatureService) Retrieve(ctx context.Context, id string, params *EntitlementsFeatureRetrieveParams) (*EntitlementsFeature, error) {
	if params == nil {
		params = &EntitlementsFeatureRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/entitlements/features/%s", id)
	feature := &EntitlementsFeature{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, feature)
	return feature, err
}

// Update a feature's metadata or permanently deactivate it.
func (c v1EntitlementsFeatureService) Update(ctx context.Context, id string, params *EntitlementsFeatureUpdateParams) (*EntitlementsFeature, error) {
	if params == nil {
		params = &EntitlementsFeatureUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/entitlements/features/%s", id)
	feature := &EntitlementsFeature{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, feature)
	return feature, err
}

// Retrieve a list of features
func (c v1EntitlementsFeatureService) List(ctx context.Context, listParams *EntitlementsFeatureListParams) *V1List[*EntitlementsFeature] {
	if listParams == nil {
		listParams = &EntitlementsFeatureListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*EntitlementsFeature], error) {
		list := &v1Page[*EntitlementsFeature]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/entitlements/features", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
