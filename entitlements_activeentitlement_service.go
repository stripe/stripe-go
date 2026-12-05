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

// v1EntitlementsActiveEntitlementService is used to invoke /v1/entitlements/active_entitlements APIs.
type v1EntitlementsActiveEntitlementService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1EntitlementsActiveEntitlementService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1EntitlementsActiveEntitlementService{...}")
}

func (c v1EntitlementsActiveEntitlementService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieve an active entitlement
func (c v1EntitlementsActiveEntitlementService) Retrieve(ctx context.Context, id string, params *EntitlementsActiveEntitlementRetrieveParams) (*EntitlementsActiveEntitlement, error) {
	if params == nil {
		params = &EntitlementsActiveEntitlementRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/entitlements/active_entitlements/%s", id)
	activeentitlement := &EntitlementsActiveEntitlement{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, activeentitlement)
	return activeentitlement, err
}

// Retrieve a list of active entitlements for a customer
func (c v1EntitlementsActiveEntitlementService) List(ctx context.Context, listParams *EntitlementsActiveEntitlementListParams) *V1List[*EntitlementsActiveEntitlement] {
	if listParams == nil {
		listParams = &EntitlementsActiveEntitlementListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*EntitlementsActiveEntitlement], error) {
		list := &v1Page[*EntitlementsActiveEntitlement]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/entitlements/active_entitlements", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
