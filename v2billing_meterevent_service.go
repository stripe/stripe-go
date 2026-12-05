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

// v2BillingMeterEventService is used to invoke meterevent related APIs.
type v2BillingMeterEventService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2BillingMeterEventService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2BillingMeterEventService{...}")
}

func (c v2BillingMeterEventService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a meter event. Events are validated synchronously, but are processed asynchronously. Supports up to 1,000 events per second in livemode. For higher rate-limits, please use meter event streams instead.
func (c v2BillingMeterEventService) Create(ctx context.Context, params *V2BillingMeterEventCreateParams) (*V2BillingMeterEvent, error) {
	if params == nil {
		params = &V2BillingMeterEventCreateParams{}
	}
	params.Context = ctx
	meterevent := &V2BillingMeterEvent{}
	err := c.B.Call(
		http.MethodPost, "/v2/billing/meter_events", c.apiKey(), params, meterevent)
	return meterevent, err
}
