//
//
// File generated from our OpenAPI spec
//
//

// Package account provides the account related APIs
package account

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke account related APIs.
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
	_, _ = fmt.Fprint(f, "account.Client{...}")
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

// Create an Account that represents a company, individual, or other entity that your business interacts with. Accounts contain identifying information about the entity, and configurations that store the features an account has access to. An account can be configured as any or all of the following configurations: Customer, Merchant and/or Recipient.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2CoreAccountParams) (*stripe.V2CoreAccount, error) {
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/accounts", c.apiKey(), params, account)
	return account, err
}

// Retrieves the details of an Account.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2CoreAccountParams) (*stripe.V2CoreAccount, error) {
	path := stripe.FormatURLPath("/v2/core/accounts/%s", id)
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, account)
	return account, err
}

// Updates the details of an Account.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.V2CoreAccountParams) (*stripe.V2CoreAccount, error) {
	path := stripe.FormatURLPath("/v2/core/accounts/%s", id)
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, account)
	return account, err
}

// Removes access to the Account and its associated resources. Closed Accounts can no longer be operated on, but limited information can still be retrieved through the API in order to be able to track their history.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Close(id string, params *stripe.V2CoreAccountCloseParams) (*stripe.V2CoreAccount, error) {
	path := stripe.FormatURLPath("/v2/core/accounts/%s/close", id)
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, account)
	return account, err
}

// Returns a list of Accounts.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2CoreAccountListParams) stripe.Seq2[*stripe.V2CoreAccount, error] {
	if listParams == nil {
		listParams = &stripe.V2CoreAccountListParams{}
	}
	return stripe.NewV2List("/v2/core/accounts", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2CoreAccount], error) {
		page := &stripe.V2Page[*stripe.V2CoreAccount]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	}).All(listParams.Context)
}
