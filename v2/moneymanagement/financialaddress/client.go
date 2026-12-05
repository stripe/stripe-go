//
//
// File generated from our OpenAPI spec
//
//

// Package financialaddress provides the financialaddress related APIs
package financialaddress

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke financialaddress related APIs.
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
	_, _ = fmt.Fprint(f, "financialaddress.Client{...}")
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

// Create a new FinancialAddress for a FinancialAccount (V2 shape).
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2MoneyManagementFinancialAddressParams) (*stripe.V2MoneyManagementFinancialAddress, error) {
	financialaddress := &stripe.V2MoneyManagementFinancialAddress{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/financial_addresses", c.apiKey(), params, financialaddress)
	return financialaddress, err
}

// Retrieve a FinancialAddress (V2 shape).
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2MoneyManagementFinancialAddressParams) (*stripe.V2MoneyManagementFinancialAddress, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/financial_addresses/%s", id)
	financialaddress := &stripe.V2MoneyManagementFinancialAddress{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, financialaddress)
	return financialaddress, err
}

// List all FinancialAddresses for a FinancialAccount (V2 shape).
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2MoneyManagementFinancialAddressListParams) stripe.Seq2[*stripe.V2MoneyManagementFinancialAddress, error] {
	if listParams == nil {
		listParams = &stripe.V2MoneyManagementFinancialAddressListParams{}
	}
	return stripe.NewV2List("/v2/money_management/financial_addresses", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2MoneyManagementFinancialAddress], error) {
		page := &stripe.V2Page[*stripe.V2MoneyManagementFinancialAddress]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	}).All(listParams.Context)
}
