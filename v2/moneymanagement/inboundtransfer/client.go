//
//
// File generated from our OpenAPI spec
//
//

// Package inboundtransfer provides the inboundtransfer related APIs
package inboundtransfer

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke inboundtransfer related APIs.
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
	_, _ = fmt.Fprint(f, "inboundtransfer.Client{...}")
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

// Creates an InboundTransfer to pull funds from a bank account into a financial account. Per-transfer and rolling weekly limits vary by account and payment rail. See [transfer limits](https://docs.stripe.com/treasury/add-funds#transfer-limits).
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2MoneyManagementInboundTransferParams) (*stripe.V2MoneyManagementInboundTransfer, error) {
	inboundtransfer := &stripe.V2MoneyManagementInboundTransfer{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/inbound_transfers", c.apiKey(), params, inboundtransfer)
	return inboundtransfer, err
}

// Retrieve an InboundTransfer by ID.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2MoneyManagementInboundTransferParams) (*stripe.V2MoneyManagementInboundTransfer, error) {
	path := stripe.FormatURLPath("/v2/money_management/inbound_transfers/%s", id)
	inboundtransfer := &stripe.V2MoneyManagementInboundTransfer{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, inboundtransfer)
	return inboundtransfer, err
}

// Retrieves a list of InboundTransfers.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2MoneyManagementInboundTransferListParams) stripe.Seq2[*stripe.V2MoneyManagementInboundTransfer, error] {
	if listParams == nil {
		listParams = &stripe.V2MoneyManagementInboundTransferListParams{}
	}
	return stripe.NewV2List("/v2/money_management/inbound_transfers", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2MoneyManagementInboundTransfer], error) {
		page := &stripe.V2Page[*stripe.V2MoneyManagementInboundTransfer]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	}).All(listParams.Context)
}
