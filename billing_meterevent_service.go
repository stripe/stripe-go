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

// v1BillingMeterEventService is used to invoke /v1/billing/meter_events APIs.
type v1BillingMeterEventService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1BillingMeterEventService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1BillingMeterEventService{...}")
}

func (c v1BillingMeterEventService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a billing meter event.
func (c v1BillingMeterEventService) Create(ctx context.Context, params *BillingMeterEventCreateParams) (*BillingMeterEvent, error) {
	if params == nil {
		params = &BillingMeterEventCreateParams{}
	}
	params.Context = ctx
	meterevent := &BillingMeterEvent{}
	err := c.B.Call(
		http.MethodPost, "/v1/billing/meter_events", c.apiKey(), params, meterevent)
	return meterevent, err
}
