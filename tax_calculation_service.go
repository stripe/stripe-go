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

// v1TaxCalculationService is used to invoke /v1/tax/calculations APIs.
type v1TaxCalculationService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TaxCalculationService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TaxCalculationService{...}")
}

func (c v1TaxCalculationService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Calculates tax based on the input and returns a Tax Calculation object.
func (c v1TaxCalculationService) Create(ctx context.Context, params *TaxCalculationCreateParams) (*TaxCalculation, error) {
	if params == nil {
		params = &TaxCalculationCreateParams{}
	}
	params.Context = ctx
	calculation := &TaxCalculation{}
	err := c.B.Call(
		http.MethodPost, "/v1/tax/calculations", c.apiKey(), params, calculation)
	return calculation, err
}

// Retrieves a Tax Calculation object, if the calculation hasn't expired.
func (c v1TaxCalculationService) Retrieve(ctx context.Context, id string, params *TaxCalculationRetrieveParams) (*TaxCalculation, error) {
	if params == nil {
		params = &TaxCalculationRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/tax/calculations/%s", id)
	calculation := &TaxCalculation{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, calculation)
	return calculation, err
}

// Retrieves the line items of a tax calculation as a collection, if the calculation hasn't expired.
func (c v1TaxCalculationService) ListLineItems(ctx context.Context, listParams *TaxCalculationListLineItemsParams) *V1List[*TaxCalculationLineItem] {
	if listParams == nil {
		listParams = &TaxCalculationListLineItemsParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v1/tax/calculations/%s/line_items", StringValue(listParams.Calculation))
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TaxCalculationLineItem], error) {
		list := &v1Page[*TaxCalculationLineItem]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
