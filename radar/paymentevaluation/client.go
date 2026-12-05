//
//
// File generated from our OpenAPI spec
//
//

// Package paymentevaluation provides the /v1/radar/payment_evaluations APIs
package paymentevaluation

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke /v1/radar/payment_evaluations APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B stripe.Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c Client) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "paymentevaluation.Client{...}")
}

func (c Client) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return stripe.StringValue(c.key)
}

// NewClient creates a service client with the given API key and backends.
func NewClient(key string, backendAPI stripe.Backend) *Client {
	return &Client{B: backendAPI, key: &key}
}

// Request a Radar API fraud risk score from Stripe for a payment before sending it for external processor authorization.
func New(params *stripe.RadarPaymentEvaluationParams) (*stripe.RadarPaymentEvaluation, error) {
	return getC().New(params)
}

// Request a Radar API fraud risk score from Stripe for a payment before sending it for external processor authorization.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.RadarPaymentEvaluationParams) (*stripe.RadarPaymentEvaluation, error) {
	paymentevaluation := &stripe.RadarPaymentEvaluation{}
	err := c.B.Call(
		http.MethodPost, "/v1/radar/payment_evaluations", c.apiKey(), params, paymentevaluation)
	return paymentevaluation, err
}

func getC() *Client {
	return NewClient(stripe.Key, stripe.GetBackend(stripe.APIBackend))
}
