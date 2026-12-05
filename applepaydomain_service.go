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

// v1ApplePayDomainService is used to invoke /v1/apple_pay/domains APIs.
type v1ApplePayDomainService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ApplePayDomainService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ApplePayDomainService{...}")
}

func (c v1ApplePayDomainService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Create an apple pay domain.
func (c v1ApplePayDomainService) Create(ctx context.Context, params *ApplePayDomainCreateParams) (*ApplePayDomain, error) {
	if params == nil {
		params = &ApplePayDomainCreateParams{}
	}
	params.Context = ctx
	applepaydomain := &ApplePayDomain{}
	err := c.B.Call(
		http.MethodPost, "/v1/apple_pay/domains", c.apiKey(), params, applepaydomain)
	return applepaydomain, err
}

// Retrieve an apple pay domain.
func (c v1ApplePayDomainService) Retrieve(ctx context.Context, id string, params *ApplePayDomainRetrieveParams) (*ApplePayDomain, error) {
	if params == nil {
		params = &ApplePayDomainRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/apple_pay/domains/%s", id)
	applepaydomain := &ApplePayDomain{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, applepaydomain)
	return applepaydomain, err
}

// Delete an apple pay domain.
func (c v1ApplePayDomainService) Delete(ctx context.Context, id string, params *ApplePayDomainDeleteParams) (*ApplePayDomain, error) {
	if params == nil {
		params = &ApplePayDomainDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/apple_pay/domains/%s", id)
	applepaydomain := &ApplePayDomain{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, applepaydomain)
	return applepaydomain, err
}

// List apple pay domains.
func (c v1ApplePayDomainService) List(ctx context.Context, listParams *ApplePayDomainListParams) *V1List[*ApplePayDomain] {
	if listParams == nil {
		listParams = &ApplePayDomainListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*ApplePayDomain], error) {
		list := &v1Page[*ApplePayDomain]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/apple_pay/domains", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
