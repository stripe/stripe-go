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

// v1IssuingPhysicalBundleService is used to invoke /v1/issuing/physical_bundles APIs.
type v1IssuingPhysicalBundleService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1IssuingPhysicalBundleService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1IssuingPhysicalBundleService{...}")
}

func (c v1IssuingPhysicalBundleService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves a physical bundle object.
func (c v1IssuingPhysicalBundleService) Retrieve(ctx context.Context, id string, params *IssuingPhysicalBundleRetrieveParams) (*IssuingPhysicalBundle, error) {
	if params == nil {
		params = &IssuingPhysicalBundleRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/physical_bundles/%s", id)
	physicalbundle := &IssuingPhysicalBundle{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, physicalbundle)
	return physicalbundle, err
}

// Returns a list of physical bundle objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
func (c v1IssuingPhysicalBundleService) List(ctx context.Context, listParams *IssuingPhysicalBundleListParams) *V1List[*IssuingPhysicalBundle] {
	if listParams == nil {
		listParams = &IssuingPhysicalBundleListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*IssuingPhysicalBundle], error) {
		list := &v1Page[*IssuingPhysicalBundle]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/issuing/physical_bundles", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
