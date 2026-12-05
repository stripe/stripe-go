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

// v2BillingMeterEventStreamService is used to invoke metereventstream related APIs.
type v2BillingMeterEventStreamService struct {
	BMeterEvents Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2BillingMeterEventStreamService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2BillingMeterEventStreamService{...}")
}

func (c v2BillingMeterEventStreamService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates meter events. Events are processed asynchronously, including validation. Requires a meter event session for authentication. Supports up to 10,000 requests per second in livemode. For even higher rate-limits, contact sales.
func (c v2BillingMeterEventStreamService) Create(ctx context.Context, params *V2BillingMeterEventStreamCreateParams) error {
	if params == nil {
		params = &V2BillingMeterEventStreamCreateParams{}
	}
	params.Context = ctx
	metereventstream := &APIResource{}
	err := c.BMeterEvents.Call(
		http.MethodPost, "/v2/billing/meter_event_stream", c.apiKey(), params, metereventstream)
	return err
}
