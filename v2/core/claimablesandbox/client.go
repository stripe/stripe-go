//
//
// File generated from our OpenAPI spec
//
//

// Package claimablesandbox provides the claimablesandbox related APIs
package claimablesandbox

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke claimablesandbox related APIs.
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
	_, _ = fmt.Fprint(f, "claimablesandbox.Client{...}")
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

// Create a claimable sandbox with prefilled data. The response includes an onboarding link that lets
// a user claim the sandbox into a new or existing Stripe account.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2CoreClaimableSandboxParams) (*stripe.V2CoreClaimableSandbox, error) {
	claimablesandbox := &stripe.V2CoreClaimableSandbox{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/claimable_sandboxes", c.apiKey(), params, claimablesandbox)
	return claimablesandbox, err
}

// Retrieves the details of a claimable sandbox that was previously been created.
// Supply the unique claimable sandbox ID that was returned from your creation request,
// and Stripe will return the corresponding sandbox information.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2CoreClaimableSandboxParams) (*stripe.V2CoreClaimableSandbox, error) {
	path := stripe.FormatURLPath("/v2/core/claimable_sandboxes/%s", id)
	claimablesandbox := &stripe.V2CoreClaimableSandbox{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, claimablesandbox)
	return claimablesandbox, err
}

// Renew the claimable sandbox onboarding link. This invalidates the existing onboarding link.
// The endpoint only works on a claimable sandbox with status `unclaimed` or `claimed`.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) RenewOnboardingLink(id string, params *stripe.V2CoreClaimableSandboxRenewOnboardingLinkParams) (*stripe.V2CoreClaimableSandbox, error) {
	path := stripe.FormatURLPath(
		"/v2/core/claimable_sandboxes/%s/renew_onboarding_link", id)
	claimablesandbox := &stripe.V2CoreClaimableSandbox{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, claimablesandbox)
	return claimablesandbox, err
}
