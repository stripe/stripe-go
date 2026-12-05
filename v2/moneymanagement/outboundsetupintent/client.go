//
//
// File generated from our OpenAPI spec
//
//

// Package outboundsetupintent provides the outboundsetupintent related APIs
package outboundsetupintent

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke outboundsetupintent related APIs.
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
	_, _ = fmt.Fprint(f, "outboundsetupintent.Client{...}")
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

// Create an OutboundSetupIntent object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2MoneyManagementOutboundSetupIntentParams) (*stripe.V2MoneyManagementOutboundSetupIntent, error) {
	outboundsetupintent := &stripe.V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/outbound_setup_intents", c.apiKey(), params, outboundsetupintent)
	return outboundsetupintent, err
}

// Retrieve an OutboundSetupIntent object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2MoneyManagementOutboundSetupIntentParams) (*stripe.V2MoneyManagementOutboundSetupIntent, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/outbound_setup_intents/%s", id)
	outboundsetupintent := &stripe.V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, outboundsetupintent)
	return outboundsetupintent, err
}

// Update an OutboundSetupIntent object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.V2MoneyManagementOutboundSetupIntentParams) (*stripe.V2MoneyManagementOutboundSetupIntent, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/outbound_setup_intents/%s", id)
	outboundsetupintent := &stripe.V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, outboundsetupintent)
	return outboundsetupintent, err
}

// Cancel an OutboundSetupIntent object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Cancel(id string, params *stripe.V2MoneyManagementOutboundSetupIntentCancelParams) (*stripe.V2MoneyManagementOutboundSetupIntent, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/outbound_setup_intents/%s/cancel", id)
	outboundsetupintent := &stripe.V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, outboundsetupintent)
	return outboundsetupintent, err
}

// List the OutboundSetupIntent objects.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2MoneyManagementOutboundSetupIntentListParams) stripe.Seq2[*stripe.V2MoneyManagementOutboundSetupIntent, error] {
	if listParams == nil {
		listParams = &stripe.V2MoneyManagementOutboundSetupIntentListParams{}
	}
	return stripe.NewV2List("/v2/money_management/outbound_setup_intents", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2MoneyManagementOutboundSetupIntent], error) {
		page := &stripe.V2Page[*stripe.V2MoneyManagementOutboundSetupIntent]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	}).All(listParams.Context)
}
