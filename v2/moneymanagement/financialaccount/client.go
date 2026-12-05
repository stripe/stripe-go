//
//
// File generated from our OpenAPI spec
//
//

// Package financialaccount provides the financialaccount related APIs
package financialaccount

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke financialaccount related APIs.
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
	_, _ = fmt.Fprint(f, "financialaccount.Client{...}")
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

// Retrieves the details of an existing FinancialAccount.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2MoneyManagementFinancialAccountParams) (*stripe.V2MoneyManagementFinancialAccount, error) {
	path := stripe.FormatURLPath("/v2/money_management/financial_accounts/%s", id)
	financialaccount := &stripe.V2MoneyManagementFinancialAccount{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, financialaccount)
	return financialaccount, err
}

// Updates an existing FinancialAccount using the provided parameters.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.V2MoneyManagementFinancialAccountParams) (*stripe.V2MoneyManagementFinancialAccount, error) {
	path := stripe.FormatURLPath("/v2/money_management/financial_accounts/%s", id)
	financialaccount := &stripe.V2MoneyManagementFinancialAccount{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, financialaccount)
	return financialaccount, err
}

// Returns a list of FinancialAccounts in your account that match the provided filters.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2MoneyManagementFinancialAccountListParams) stripe.Seq2[*stripe.V2MoneyManagementFinancialAccount, error] {
	if listParams == nil {
		listParams = &stripe.V2MoneyManagementFinancialAccountListParams{}
	}
	return stripe.NewV2List("/v2/money_management/financial_accounts", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2MoneyManagementFinancialAccount], error) {
		page := &stripe.V2Page[*stripe.V2MoneyManagementFinancialAccount]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	}).All(listParams.Context)
}
