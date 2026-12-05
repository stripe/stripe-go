//
//
// File generated from our OpenAPI spec
//
//

// Package payoutintent provides the payoutintent related APIs
package payoutintent

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke payoutintent related APIs.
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
	_, _ = fmt.Fprint(f, "payoutintent.Client{...}")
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

// Creates a PayoutIntent.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2MoneyManagementPayoutIntentParams) (*stripe.V2MoneyManagementPayoutIntent, error) {
	payoutintent := &stripe.V2MoneyManagementPayoutIntent{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/payout_intents", c.apiKey(), params, payoutintent)
	return payoutintent, err
}

// Retrieves the details of an existing PayoutIntent by passing the unique PayoutIntent ID.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2MoneyManagementPayoutIntentParams) (*stripe.V2MoneyManagementPayoutIntent, error) {
	path := stripe.FormatURLPath("/v2/money_management/payout_intents/%s", id)
	payoutintent := &stripe.V2MoneyManagementPayoutIntent{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, payoutintent)
	return payoutintent, err
}

// Updates an editable PayoutIntent in the `pending` or `requires_action` state.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.V2MoneyManagementPayoutIntentParams) (*stripe.V2MoneyManagementPayoutIntent, error) {
	path := stripe.FormatURLPath("/v2/money_management/payout_intents/%s", id)
	payoutintent := &stripe.V2MoneyManagementPayoutIntent{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, payoutintent)
	return payoutintent, err
}

// Cancels a PayoutIntent in the `pending` or `requires_action` state, or a `processing` PayoutIntent with a cancelable OutboundPayment.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Cancel(id string, params *stripe.V2MoneyManagementPayoutIntentCancelParams) (*stripe.V2MoneyManagementPayoutIntent, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/payout_intents/%s/cancel", id)
	payoutintent := &stripe.V2MoneyManagementPayoutIntent{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, payoutintent)
	return payoutintent, err
}

// Confirms a PayoutIntent in the `requires_action` state, transitioning it to `pending`.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Confirm(id string, params *stripe.V2MoneyManagementPayoutIntentConfirmParams) (*stripe.V2MoneyManagementPayoutIntent, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/payout_intents/%s/confirm", id)
	payoutintent := &stripe.V2MoneyManagementPayoutIntent{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, payoutintent)
	return payoutintent, err
}

// Refreshes the FX quote for a PayoutIntent.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) RefreshFxQuote(id string, params *stripe.V2MoneyManagementPayoutIntentRefreshFxQuoteParams) (*stripe.V2MoneyManagementPayoutIntent, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/payout_intents/%s/refresh_fx_quote", id)
	payoutintent := &stripe.V2MoneyManagementPayoutIntent{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, payoutintent)
	return payoutintent, err
}

// Refreshes the recipient verification for a PayoutIntent.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) RefreshRecipientVerification(id string, params *stripe.V2MoneyManagementPayoutIntentRefreshRecipientVerificationParams) (*stripe.V2MoneyManagementPayoutIntent, error) {
	path := stripe.FormatURLPath(
		"/v2/money_management/payout_intents/%s/refresh_recipient_verification", id)
	payoutintent := &stripe.V2MoneyManagementPayoutIntent{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, payoutintent)
	return payoutintent, err
}

// Returns a list of PayoutIntents.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2MoneyManagementPayoutIntentListParams) stripe.Seq2[*stripe.V2MoneyManagementPayoutIntent, error] {
	if listParams == nil {
		listParams = &stripe.V2MoneyManagementPayoutIntentListParams{}
	}
	return stripe.NewV2List("/v2/money_management/payout_intents", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2MoneyManagementPayoutIntent], error) {
		page := &stripe.V2Page[*stripe.V2MoneyManagementPayoutIntent]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	}).All(listParams.Context)
}
