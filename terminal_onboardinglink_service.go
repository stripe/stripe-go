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
	B   Backend
	Key string `json:"-"`
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TerminalOnboardingLinkService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TerminalOnboardingLinkService{...}")
}

// Creates a new OnboardingLink object that contains a redirect_url used for onboarding onto Tap to Pay on iPhone.
// The returned URL expires 30 minutes after creation.
func (c v1TerminalOnboardingLinkService) Create(ctx context.Context, params *TerminalOnboardingLinkCreateParams) (*TerminalOnboardingLink, error) {
	if params == nil {
		params = &TerminalOnboardingLinkCreateParams{}
	}
	params.Context = ctx
	onboardinglink := &TerminalOnboardingLink{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/onboarding_links", c.Key, params, onboardinglink)
	return onboardinglink, err
}
