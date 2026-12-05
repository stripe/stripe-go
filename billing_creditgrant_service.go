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

// v1BillingCreditGrantService is used to invoke /v1/billing/credit_grants APIs.
type v1BillingCreditGrantService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1BillingCreditGrantService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1BillingCreditGrantService{...}")
}

func (c v1BillingCreditGrantService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a credit grant.
func (c v1BillingCreditGrantService) Create(ctx context.Context, params *BillingCreditGrantCreateParams) (*BillingCreditGrant, error) {
	if params == nil {
		params = &BillingCreditGrantCreateParams{}
	}
	params.Context = ctx
	creditgrant := &BillingCreditGrant{}
	err := c.B.Call(
		http.MethodPost, "/v1/billing/credit_grants", c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Retrieves a credit grant.
func (c v1BillingCreditGrantService) Retrieve(ctx context.Context, id string, params *BillingCreditGrantRetrieveParams) (*BillingCreditGrant, error) {
	if params == nil {
		params = &BillingCreditGrantRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/billing/credit_grants/%s", id)
	creditgrant := &BillingCreditGrant{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Updates a credit grant.
func (c v1BillingCreditGrantService) Update(ctx context.Context, id string, params *BillingCreditGrantUpdateParams) (*BillingCreditGrant, error) {
	if params == nil {
		params = &BillingCreditGrantUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/billing/credit_grants/%s", id)
	creditgrant := &BillingCreditGrant{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Expires a credit grant.
func (c v1BillingCreditGrantService) Expire(ctx context.Context, id string, params *BillingCreditGrantExpireParams) (*BillingCreditGrant, error) {
	if params == nil {
		params = &BillingCreditGrantExpireParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/billing/credit_grants/%s/expire", id)
	creditgrant := &BillingCreditGrant{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Voids a credit grant.
func (c v1BillingCreditGrantService) VoidGrant(ctx context.Context, id string, params *BillingCreditGrantVoidGrantParams) (*BillingCreditGrant, error) {
	if params == nil {
		params = &BillingCreditGrantVoidGrantParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/billing/credit_grants/%s/void", id)
	creditgrant := &BillingCreditGrant{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, creditgrant)
	return creditgrant, err
}

// Retrieve a list of credit grants.
func (c v1BillingCreditGrantService) List(ctx context.Context, listParams *BillingCreditGrantListParams) *V1List[*BillingCreditGrant] {
	if listParams == nil {
		listParams = &BillingCreditGrantListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*BillingCreditGrant], error) {
		list := &v1Page[*BillingCreditGrant]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/billing/credit_grants", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
