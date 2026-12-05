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

// v1BillingMeterEventAdjustmentService is used to invoke /v1/billing/meter_event_adjustments APIs.
type v1BillingMeterEventAdjustmentService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1BillingMeterEventAdjustmentService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1BillingMeterEventAdjustmentService{...}")
}

func (c v1BillingMeterEventAdjustmentService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a billing meter event adjustment.
func (c v1BillingMeterEventAdjustmentService) Create(ctx context.Context, params *BillingMeterEventAdjustmentCreateParams) (*BillingMeterEventAdjustment, error) {
	if params == nil {
		params = &BillingMeterEventAdjustmentCreateParams{}
	}
	params.Context = ctx
	metereventadjustment := &BillingMeterEventAdjustment{}
	err := c.B.Call(
		http.MethodPost, "/v1/billing/meter_event_adjustments", c.apiKey(), params, metereventadjustment)
	return metereventadjustment, err
}
