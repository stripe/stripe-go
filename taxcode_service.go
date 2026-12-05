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

// v1TaxCodeService is used to invoke /v1/tax_codes APIs.
type v1TaxCodeService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TaxCodeService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TaxCodeService{...}")
}

func (c v1TaxCodeService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of an existing tax code. Supply the unique tax code ID and Stripe will return the corresponding tax code information.
func (c v1TaxCodeService) Retrieve(ctx context.Context, id string, params *TaxCodeRetrieveParams) (*TaxCode, error) {
	if params == nil {
		params = &TaxCodeRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/tax_codes/%s", id)
	taxcode := &TaxCode{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, taxcode)
	return taxcode, err
}

// A list of [all tax codes available](https://stripe.com/docs/tax/tax-categories) to add to Products in order to allow specific tax calculations.
func (c v1TaxCodeService) List(ctx context.Context, listParams *TaxCodeListParams) *V1List[*TaxCode] {
	if listParams == nil {
		listParams = &TaxCodeListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TaxCode], error) {
		list := &v1Page[*TaxCode]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/tax_codes", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
