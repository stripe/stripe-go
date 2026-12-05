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

// v1ClimateSupplierService is used to invoke /v1/climate/suppliers APIs.
type v1ClimateSupplierService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ClimateSupplierService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ClimateSupplierService{...}")
}

func (c v1ClimateSupplierService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves a Climate supplier object.
func (c v1ClimateSupplierService) Retrieve(ctx context.Context, id string, params *ClimateSupplierRetrieveParams) (*ClimateSupplier, error) {
	if params == nil {
		params = &ClimateSupplierRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/climate/suppliers/%s", id)
	supplier := &ClimateSupplier{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, supplier)
	return supplier, err
}

// Lists all available Climate supplier objects.
func (c v1ClimateSupplierService) List(ctx context.Context, listParams *ClimateSupplierListParams) *V1List[*ClimateSupplier] {
	if listParams == nil {
		listParams = &ClimateSupplierListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*ClimateSupplier], error) {
		list := &v1Page[*ClimateSupplier]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/climate/suppliers", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
