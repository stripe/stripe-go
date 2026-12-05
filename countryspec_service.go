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

// v1CountrySpecService is used to invoke /v1/country_specs APIs.
type v1CountrySpecService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1CountrySpecService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1CountrySpecService{...}")
}

func (c v1CountrySpecService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Returns a Country Spec for a given Country code.
func (c v1CountrySpecService) Retrieve(ctx context.Context, id string, params *CountrySpecRetrieveParams) (*CountrySpec, error) {
	if params == nil {
		params = &CountrySpecRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/country_specs/%s", id)
	countryspec := &CountrySpec{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, countryspec)
	return countryspec, err
}

// Lists all Country Spec objects available in the API.
func (c v1CountrySpecService) List(ctx context.Context, listParams *CountrySpecListParams) *V1List[*CountrySpec] {
	if listParams == nil {
		listParams = &CountrySpecListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*CountrySpec], error) {
		list := &v1Page[*CountrySpec]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/country_specs", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
