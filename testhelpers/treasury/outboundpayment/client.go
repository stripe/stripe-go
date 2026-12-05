//
//
// File generated from our OpenAPI spec
//
//

// Package outboundpayment provides the /v1/treasury/outbound_payments APIs
package outboundpayment

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke /v1/treasury/outbound_payments APIs.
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
	_, _ = fmt.Fprint(f, "outboundpayment.Client{...}")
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

// Updates a test OutboundPayment with tracking details. The OutboundPayment must not be cancelable, and can't be in the canceled or failed states.
func Update(id string, params *stripe.TestHelpersTreasuryOutboundPaymentParams) (*stripe.TreasuryOutboundPayment, error) {
	return getC().Update(id, params)
}

// Updates a test OutboundPayment with tracking details. The OutboundPayment must not be cancelable, and can't be in the canceled or failed states.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.TestHelpersTreasuryOutboundPaymentParams) (*stripe.TreasuryOutboundPayment, error) {
	path := stripe.FormatURLPath(
		"/v1/test_helpers/treasury/outbound_payments/%s", id)
	outboundpayment := &stripe.TreasuryOutboundPayment{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Transitions a test OutboundPayment to the failed status. The OutboundPayment must already be in the processing state.
func Fail(id string, params *stripe.TestHelpersTreasuryOutboundPaymentFailParams) (*stripe.TreasuryOutboundPayment, error) {
	return getC().Fail(id, params)
}

// Transitions a test OutboundPayment to the failed status. The OutboundPayment must already be in the processing state.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Fail(id string, params *stripe.TestHelpersTreasuryOutboundPaymentFailParams) (*stripe.TreasuryOutboundPayment, error) {
	path := stripe.FormatURLPath(
		"/v1/test_helpers/treasury/outbound_payments/%s/fail", id)
	outboundpayment := &stripe.TreasuryOutboundPayment{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Transitions a test OutboundPayment to the posted status. The OutboundPayment must already be in the processing state.
func Post(id string, params *stripe.TestHelpersTreasuryOutboundPaymentPostParams) (*stripe.TreasuryOutboundPayment, error) {
	return getC().Post(id, params)
}

// Transitions a test OutboundPayment to the posted status. The OutboundPayment must already be in the processing state.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Post(id string, params *stripe.TestHelpersTreasuryOutboundPaymentPostParams) (*stripe.TreasuryOutboundPayment, error) {
	path := stripe.FormatURLPath(
		"/v1/test_helpers/treasury/outbound_payments/%s/post", id)
	outboundpayment := &stripe.TreasuryOutboundPayment{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Transitions a test OutboundPayment to the returned status. The OutboundPayment must already be in the posted state.
func ReturnOutboundPayment(id string, params *stripe.TestHelpersTreasuryOutboundPaymentReturnOutboundPaymentParams) (*stripe.TreasuryOutboundPayment, error) {
	return getC().ReturnOutboundPayment(id, params)
}

// Transitions a test OutboundPayment to the returned status. The OutboundPayment must already be in the posted state.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) ReturnOutboundPayment(id string, params *stripe.TestHelpersTreasuryOutboundPaymentReturnOutboundPaymentParams) (*stripe.TreasuryOutboundPayment, error) {
	path := stripe.FormatURLPath(
		"/v1/test_helpers/treasury/outbound_payments/%s/return", id)
	outboundpayment := &stripe.TreasuryOutboundPayment{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

func getC() *Client {
	return NewClient(stripe.Key, stripe.GetBackend(stripe.APIBackend))
}
