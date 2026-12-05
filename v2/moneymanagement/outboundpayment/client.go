//
//
// File generated from our OpenAPI spec
//
//

// Package outboundpayment provides the outboundpayment related APIs
package outboundpayment

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke outboundpayment related APIs.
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

// Creates an OutboundPayment.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2MoneyManagementOutboundPaymentParams) (*stripe.V2MoneyManagementOutboundPayment, error) {
	outboundpayment := &stripe.V2MoneyManagementOutboundPayment{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/outbound_payments", c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Retrieves the details of an existing OutboundPayment by passing the unique OutboundPayment ID from either the OutboundPayment create or list response.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2MoneyManagementOutboundPaymentParams) (*stripe.V2MoneyManagementOutboundPayment, error) {
	path := stripe.FormatURLPath("/v2/money_management/outbound_payments/%s", id)
	outboundpayment := &stripe.V2MoneyManagementOutboundPayment{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Cancels an OutboundPayment. Only processing OutboundPayments can be canceled.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Cancel(id string, params *stripe.V2MoneyManagementOutboundPaymentCancelParams) (*stripe.V2MoneyManagementOutboundPayment, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/outbound_payments/%s/cancel", id)
	outboundpayment := &stripe.V2MoneyManagementOutboundPayment{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Returns a list of OutboundPayments that match the provided filters.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2MoneyManagementOutboundPaymentListParams) stripe.Seq2[*stripe.V2MoneyManagementOutboundPayment, error] {
	if listParams == nil {
		listParams = &stripe.V2MoneyManagementOutboundPaymentListParams{}
	}
	return stripe.NewV2List("/v2/money_management/outbound_payments", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2MoneyManagementOutboundPayment], error) {
		page := &stripe.V2Page[*stripe.V2MoneyManagementOutboundPayment]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	}).All(listParams.Context)
}
