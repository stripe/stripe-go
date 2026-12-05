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

// v1PaymentMethodDomainService is used to invoke /v1/payment_method_domains APIs.
type v1PaymentMethodDomainService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1PaymentMethodDomainService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1PaymentMethodDomainService{...}")
}

func (c v1PaymentMethodDomainService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a payment method domain.
func (c v1PaymentMethodDomainService) Create(ctx context.Context, params *PaymentMethodDomainCreateParams) (*PaymentMethodDomain, error) {
	if params == nil {
		params = &PaymentMethodDomainCreateParams{}
	}
	params.Context = ctx
	paymentmethoddomain := &PaymentMethodDomain{}
	err := c.B.Call(
		http.MethodPost, "/v1/payment_method_domains", c.apiKey(), params, paymentmethoddomain)
	return paymentmethoddomain, err
}

// Retrieves the details of an existing payment method domain.
func (c v1PaymentMethodDomainService) Retrieve(ctx context.Context, id string, params *PaymentMethodDomainRetrieveParams) (*PaymentMethodDomain, error) {
	if params == nil {
		params = &PaymentMethodDomainRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/payment_method_domains/%s", id)
	paymentmethoddomain := &PaymentMethodDomain{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, paymentmethoddomain)
	return paymentmethoddomain, err
}

// Updates an existing payment method domain.
func (c v1PaymentMethodDomainService) Update(ctx context.Context, id string, params *PaymentMethodDomainUpdateParams) (*PaymentMethodDomain, error) {
	if params == nil {
		params = &PaymentMethodDomainUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/payment_method_domains/%s", id)
	paymentmethoddomain := &PaymentMethodDomain{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, paymentmethoddomain)
	return paymentmethoddomain, err
}

// Some payment methods might require additional steps to register a domain. If the requirements weren't satisfied when the domain was created, the payment method will be inactive on the domain.
// The payment method doesn't appear in Elements or Embedded Checkout for this domain until it is active.
//
// To activate a payment method on an existing payment method domain, complete the required registration steps specific to the payment method, and then validate the payment method domain with this endpoint.
//
// Related guides: [Payment method domains](https://docs.stripe.com/docs/payments/payment-methods/pmd-registration).
func (c v1PaymentMethodDomainService) Validate(ctx context.Context, id string, params *PaymentMethodDomainValidateParams) (*PaymentMethodDomain, error) {
	if params == nil {
		params = &PaymentMethodDomainValidateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/payment_method_domains/%s/validate", id)
	paymentmethoddomain := &PaymentMethodDomain{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, paymentmethoddomain)
	return paymentmethoddomain, err
}

// Lists the details of existing payment method domains.
func (c v1PaymentMethodDomainService) List(ctx context.Context, listParams *PaymentMethodDomainListParams) *V1List[*PaymentMethodDomain] {
	if listParams == nil {
		listParams = &PaymentMethodDomainListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*PaymentMethodDomain], error) {
		list := &v1Page[*PaymentMethodDomain]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/payment_method_domains", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
