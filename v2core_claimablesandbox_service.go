//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"fmt"
	"net/http"
)

// v2CoreClaimableSandboxService is used to invoke claimablesandbox related APIs.
type v2CoreClaimableSandboxService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2CoreClaimableSandboxService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2CoreClaimableSandboxService{...}")
}

func (c v2CoreClaimableSandboxService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Create a claimable sandbox with prefilled data. The response includes an onboarding link that lets
// a user claim the sandbox into a new or existing Stripe account.
func (c v2CoreClaimableSandboxService) Create(ctx context.Context, params *V2CoreClaimableSandboxCreateParams) (*V2CoreClaimableSandbox, error) {
	if params == nil {
		params = &V2CoreClaimableSandboxCreateParams{}
	}
	params.Context = ctx
	claimablesandbox := &V2CoreClaimableSandbox{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/claimable_sandboxes", c.apiKey(), params, claimablesandbox)
	return claimablesandbox, err
}

// Retrieves the details of a claimable sandbox that was previously been created.
// Supply the unique claimable sandbox ID that was returned from your creation request,
// and Stripe will return the corresponding sandbox information.
func (c v2CoreClaimableSandboxService) Retrieve(ctx context.Context, id string, params *V2CoreClaimableSandboxRetrieveParams) (*V2CoreClaimableSandbox, error) {
	if params == nil {
		params = &V2CoreClaimableSandboxRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/claimable_sandboxes/%s", id)
	claimablesandbox := &V2CoreClaimableSandbox{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, claimablesandbox)
	return claimablesandbox, err
}

// Renew the claimable sandbox onboarding link. This invalidates the existing onboarding link.
// The endpoint only works on a claimable sandbox with status `unclaimed` or `claimed`.
func (c v2CoreClaimableSandboxService) RenewOnboardingLink(ctx context.Context, id string, params *V2CoreClaimableSandboxRenewOnboardingLinkParams) (*V2CoreClaimableSandbox, error) {
	if params == nil {
		params = &V2CoreClaimableSandboxRenewOnboardingLinkParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/claimable_sandboxes/%s/renew_onboarding_link", id)
	claimablesandbox := &V2CoreClaimableSandbox{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, claimablesandbox)
	return claimablesandbox, err
}
