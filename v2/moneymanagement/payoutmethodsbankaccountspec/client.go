//
//
// File generated from our OpenAPI spec
//
//

// Package payoutmethodsbankaccountspec provides the payoutmethodsbankaccountspec related APIs
package payoutmethodsbankaccountspec

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke payoutmethodsbankaccountspec related APIs.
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
	_, _ = fmt.Fprint(f, "payoutmethodsbankaccountspec.Client{...}")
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

// Fetch the specifications for a set of countries to know which
// credential fields are required, the validations for each fields, and how to translate these
// country-specific fields to the generic fields in the PayoutMethodBankAccount type.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(params *stripe.V2MoneyManagementPayoutMethodsBankAccountSpecParams) (*stripe.V2MoneyManagementPayoutMethodsBankAccountSpec, error) {
	payoutmethodsbankaccountspec := &stripe.V2MoneyManagementPayoutMethodsBankAccountSpec{}
	err := c.B.Call(
		http.MethodGet, "/v2/money_management/payout_methods_bank_account_spec", c.apiKey(), params, payoutmethodsbankaccountspec)
	return payoutmethodsbankaccountspec, err
}
