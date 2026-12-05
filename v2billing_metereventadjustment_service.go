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

// v2BillingMeterEventAdjustmentService is used to invoke metereventadjustment related APIs.
type v2BillingMeterEventAdjustmentService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2BillingMeterEventAdjustmentService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2BillingMeterEventAdjustmentService{...}")
}

func (c v2BillingMeterEventAdjustmentService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a meter event adjustment to cancel a previously sent meter event.
func (c v2BillingMeterEventAdjustmentService) Create(ctx context.Context, params *V2BillingMeterEventAdjustmentCreateParams) (*V2BillingMeterEventAdjustment, error) {
	if params == nil {
		params = &V2BillingMeterEventAdjustmentCreateParams{}
	}
	params.Context = ctx
	metereventadjustment := &V2BillingMeterEventAdjustment{}
	err := c.B.Call(
		http.MethodPost, "/v2/billing/meter_event_adjustments", c.apiKey(), params, metereventadjustment)
	return metereventadjustment, err
}
