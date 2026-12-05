//
//
// File generated from our OpenAPI spec
//
//

// Package transaction provides the transaction related APIs
package transaction

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke transaction related APIs.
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
	_, _ = fmt.Fprint(f, "transaction.Client{...}")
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

// Retrieves the details of a Transaction by ID.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2MoneyManagementTransactionParams) (*stripe.V2MoneyManagementTransaction, error) {
	path := stripe.FormatURLPath("/v2/money_management/transactions/%s", id)
	transaction := &stripe.V2MoneyManagementTransaction{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Updates an existing Transaction. You can update its description and metadata.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.V2MoneyManagementTransactionParams) (*stripe.V2MoneyManagementTransaction, error) {
	path := stripe.FormatURLPath("/v2/money_management/transactions/%s", id)
	transaction := &stripe.V2MoneyManagementTransaction{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Creates a fresh hosted URL for a Transaction's regulatory receipt.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) RefreshRegulatoryReceipt(id string, params *stripe.V2MoneyManagementTransactionRefreshRegulatoryReceiptParams) (*stripe.V2MoneyManagementTransaction, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/transactions/%s/refresh_regulatory_receipt", id)
	transaction := &stripe.V2MoneyManagementTransaction{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Returns a list of Transactions that match the provided filters.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2MoneyManagementTransactionListParams) stripe.Seq2[*stripe.V2MoneyManagementTransaction, error] {
	if listParams == nil {
		listParams = &stripe.V2MoneyManagementTransactionListParams{}
	}
	return stripe.NewV2List("/v2/money_management/transactions", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2MoneyManagementTransaction], error) {
		page := &stripe.V2Page[*stripe.V2MoneyManagementTransaction]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	}).All(listParams.Context)
}
