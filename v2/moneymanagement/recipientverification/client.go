//
//
// File generated from our OpenAPI spec
//
//

// Package recipientverification provides the recipientverification related APIs
package recipientverification

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke recipientverification related APIs.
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
	_, _ = fmt.Fprint(f, "recipientverification.Client{...}")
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

// Creates a RecipientVerification to verify the recipient you intend to send funds to.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2MoneyManagementRecipientVerificationParams) (*stripe.V2MoneyManagementRecipientVerification, error) {
	recipientverification := &stripe.V2MoneyManagementRecipientVerification{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/recipient_verifications", c.apiKey(), params, recipientverification)
	return recipientverification, err
}

// Retrieves the details of an existing RecipientVerification by passing the unique RecipientVerification ID.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2MoneyManagementRecipientVerificationParams) (*stripe.V2MoneyManagementRecipientVerification, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/recipient_verifications/%s", id)
	recipientverification := &stripe.V2MoneyManagementRecipientVerification{}
	err := c.B.Call(
		http.MethodGet, path, c.apiKey(), params, recipientverification)
	return recipientverification, err
}

// Acknowledges an existing RecipientVerification in the `awaiting_acknowledgement` state.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Acknowledge(id string, params *stripe.V2MoneyManagementRecipientVerificationAcknowledgeParams) (*stripe.V2MoneyManagementRecipientVerification, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/recipient_verifications/%s/acknowledge", id)
	recipientverification := &stripe.V2MoneyManagementRecipientVerification{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, recipientverification)
	return recipientverification, err
}
