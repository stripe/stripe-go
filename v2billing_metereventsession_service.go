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

// v2BillingMeterEventSessionService is used to invoke metereventsession related APIs.
type v2BillingMeterEventSessionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2BillingMeterEventSessionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2BillingMeterEventSessionService{...}")
}

func (c v2BillingMeterEventSessionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a meter event session to send usage on the high-throughput meter event stream. Authentication tokens are only valid for 15 minutes, so you need to create a new meter event session when your token expires.
func (c v2BillingMeterEventSessionService) Create(ctx context.Context, params *V2BillingMeterEventSessionCreateParams) (*V2BillingMeterEventSession, error) {
	if params == nil {
		params = &V2BillingMeterEventSessionCreateParams{}
	}
	params.Context = ctx
	metereventsession := &V2BillingMeterEventSession{}
	err := c.B.Call(
		http.MethodPost, "/v2/billing/meter_event_session", c.apiKey(), params, metereventsession)
	return metereventsession, err
}
