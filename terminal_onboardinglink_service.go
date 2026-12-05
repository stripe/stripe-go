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

// v1TerminalOnboardingLinkService is used to invoke /v1/terminal/onboarding_links APIs.
type v1TerminalOnboardingLinkService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TerminalOnboardingLinkService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TerminalOnboardingLinkService{...}")
}

func (c v1TerminalOnboardingLinkService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new OnboardingLink object that contains a redirect_url used for onboarding onto Tap to Pay on iPhone.
func (c v1TerminalOnboardingLinkService) Create(ctx context.Context, params *TerminalOnboardingLinkCreateParams) (*TerminalOnboardingLink, error) {
	if params == nil {
		params = &TerminalOnboardingLinkCreateParams{}
	}
	params.Context = ctx
	onboardinglink := &TerminalOnboardingLink{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/onboarding_links", c.apiKey(), params, onboardinglink)
	return onboardinglink, err
}
