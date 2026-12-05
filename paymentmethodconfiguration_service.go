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

// v1PaymentMethodConfigurationService is used to invoke /v1/payment_method_configurations APIs.
type v1PaymentMethodConfigurationService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1PaymentMethodConfigurationService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1PaymentMethodConfigurationService{...}")
}

func (c v1PaymentMethodConfigurationService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a payment method configuration
func (c v1PaymentMethodConfigurationService) Create(ctx context.Context, params *PaymentMethodConfigurationCreateParams) (*PaymentMethodConfiguration, error) {
	if params == nil {
		params = &PaymentMethodConfigurationCreateParams{}
	}
	params.Context = ctx
	paymentmethodconfiguration := &PaymentMethodConfiguration{}
	err := c.B.Call(
		http.MethodPost, "/v1/payment_method_configurations", c.apiKey(), params, paymentmethodconfiguration)
	return paymentmethodconfiguration, err
}

// Retrieve payment method configuration
func (c v1PaymentMethodConfigurationService) Retrieve(ctx context.Context, id string, params *PaymentMethodConfigurationRetrieveParams) (*PaymentMethodConfiguration, error) {
	if params == nil {
		params = &PaymentMethodConfigurationRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/payment_method_configurations/%s", id)
	paymentmethodconfiguration := &PaymentMethodConfiguration{}
	err := c.B.Call(
		http.MethodGet, path, c.apiKey(), params, paymentmethodconfiguration)
	return paymentmethodconfiguration, err
}

// Update payment method configuration
func (c v1PaymentMethodConfigurationService) Update(ctx context.Context, id string, params *PaymentMethodConfigurationUpdateParams) (*PaymentMethodConfiguration, error) {
	if params == nil {
		params = &PaymentMethodConfigurationUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/payment_method_configurations/%s", id)
	paymentmethodconfiguration := &PaymentMethodConfiguration{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, paymentmethodconfiguration)
	return paymentmethodconfiguration, err
}

// List payment method configurations
func (c v1PaymentMethodConfigurationService) List(ctx context.Context, listParams *PaymentMethodConfigurationListParams) *V1List[*PaymentMethodConfiguration] {
	if listParams == nil {
		listParams = &PaymentMethodConfigurationListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*PaymentMethodConfiguration], error) {
		list := &v1Page[*PaymentMethodConfiguration]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/payment_method_configurations", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
