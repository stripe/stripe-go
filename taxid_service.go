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

// v1TaxIDService is used to invoke /v1/tax_ids APIs.
type v1TaxIDService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TaxIDService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TaxIDService{...}")
}

func (c v1TaxIDService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new tax_id object for a customer.
func (c v1TaxIDService) Create(ctx context.Context, params *TaxIDCreateParams) (*TaxID, error) {
	path := "/v1/tax_ids"
	if params == nil {
		params = &TaxIDCreateParams{}
	}
	params.Context = ctx
	if params.Customer != nil {
		path = FormatURLPath(
			"/v1/customers/%s/tax_ids", StringValue(params.Customer))
	}
	taxid := &TaxID{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, taxid)
	return taxid, err
}

// Retrieves the tax_id object with the given identifier.
func (c v1TaxIDService) Retrieve(ctx context.Context, id string, params *TaxIDRetrieveParams) (*TaxID, error) {
	path := FormatURLPath("/v1/tax_ids/%s", id)
	if params == nil {
		params = &TaxIDRetrieveParams{}
	}
	params.Context = ctx
	if params.Customer != nil {
		path = FormatURLPath(
			"/v1/customers/%s/tax_ids/%s", StringValue(params.Customer), id)
	}
	taxid := &TaxID{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, taxid)
	return taxid, err
}

// Deletes an existing tax_id object.
func (c v1TaxIDService) Delete(ctx context.Context, id string, params *TaxIDDeleteParams) (*TaxID, error) {
	path := FormatURLPath("/v1/tax_ids/%s", id)
	if params == nil {
		params = &TaxIDDeleteParams{}
	}
	params.Context = ctx
	if params.Customer != nil {
		path = FormatURLPath(
			"/v1/customers/%s/tax_ids/%s", StringValue(params.Customer), id)
	}
	taxid := &TaxID{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, taxid)
	return taxid, err
}

// Returns a list of tax IDs for a customer.
func (c v1TaxIDService) List(ctx context.Context, listParams *TaxIDListParams) *V1List[*TaxID] {
	path := "/v1/tax_ids"
	if listParams != nil && listParams.Customer != nil {
		path = FormatURLPath(
			"/v1/customers/%s/tax_ids", StringValue(listParams.Customer))
	}
	if listParams == nil {
		listParams = &TaxIDListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TaxID], error) {
		list := &v1Page[*TaxID]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
