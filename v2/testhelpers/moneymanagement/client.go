//
//
// File generated from our OpenAPI spec
//
//

// Package moneymanagement provides the moneymanagement related APIs
package moneymanagement

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke moneymanagement related APIs.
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
	_, _ = fmt.Fprint(f, "moneymanagement.Client{...}")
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

// Creates a RecipientVerification with a specified match result for testing purposes in a Sandbox environment.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) RecipientVerifications(params *stripe.V2TestHelpersMoneyManagementRecipientVerificationsParams) (*stripe.V2MoneyManagementRecipientVerification, error) {
	recipientverification := &stripe.V2MoneyManagementRecipientVerification{}
	err := c.B.Call(
		http.MethodPost, "/v2/test_helpers/money_management/recipient_verifications", c.apiKey(), params, recipientverification)
	return recipientverification, err
}
