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

// v1BillingPortalSessionService is used to invoke /v1/billing_portal/sessions APIs.
type v1BillingPortalSessionService struct {
	B   Backend
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1BillingPortalSessionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1BillingPortalSessionService{...}")
}

func (c v1BillingPortalSessionService) apiKey() string {
	return StringValue(c.key)
}

// Creates a session of the customer portal.
func (c v1BillingPortalSessionService) Create(ctx context.Context, params *BillingPortalSessionCreateParams) (*BillingPortalSession, error) {
	if params == nil {
		params = &BillingPortalSessionCreateParams{}
	}
	params.Context = ctx
	session := &BillingPortalSession{}
	err := c.B.Call(
		http.MethodPost, "/v1/billing_portal/sessions", c.apiKey(), params, session)
	return session, err
}
