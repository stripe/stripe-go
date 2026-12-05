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

// v1RadarPaymentEvaluationService is used to invoke /v1/radar/payment_evaluations APIs.
type v1RadarPaymentEvaluationService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1RadarPaymentEvaluationService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1RadarPaymentEvaluationService{...}")
}

func (c v1RadarPaymentEvaluationService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Request a Radar API fraud risk score from Stripe for a payment before sending it for external processor authorization.
func (c v1RadarPaymentEvaluationService) Create(ctx context.Context, params *RadarPaymentEvaluationCreateParams) (*RadarPaymentEvaluation, error) {
	if params == nil {
		params = &RadarPaymentEvaluationCreateParams{}
	}
	params.Context = ctx
	paymentevaluation := &RadarPaymentEvaluation{}
	err := c.B.Call(
		http.MethodPost, "/v1/radar/payment_evaluations", c.apiKey(), params, paymentevaluation)
	return paymentevaluation, err
}
