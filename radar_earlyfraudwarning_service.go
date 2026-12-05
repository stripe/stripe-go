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

	"github.com/stripe/stripe-go/v87/form"
)

// v1RadarEarlyFraudWarningService is used to invoke /v1/radar/early_fraud_warnings APIs.
type v1RadarEarlyFraudWarningService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1RadarEarlyFraudWarningService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1RadarEarlyFraudWarningService{...}")
}

func (c v1RadarEarlyFraudWarningService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of an early fraud warning that has previously been created.
//
// Please refer to the [early fraud warning](https://docs.stripe.com/api#early_fraud_warning_object) object reference for more details.
func (c v1RadarEarlyFraudWarningService) Retrieve(ctx context.Context, id string, params *RadarEarlyFraudWarningRetrieveParams) (*RadarEarlyFraudWarning, error) {
	if params == nil {
		params = &RadarEarlyFraudWarningRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/radar/early_fraud_warnings/%s", id)
	earlyfraudwarning := &RadarEarlyFraudWarning{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, earlyfraudwarning)
	return earlyfraudwarning, err
}

// Returns a list of early fraud warnings.
func (c v1RadarEarlyFraudWarningService) List(ctx context.Context, listParams *RadarEarlyFraudWarningListParams) *V1List[*RadarEarlyFraudWarning] {
	if listParams == nil {
		listParams = &RadarEarlyFraudWarningListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*RadarEarlyFraudWarning], error) {
		list := &v1Page[*RadarEarlyFraudWarning]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/radar/early_fraud_warnings", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
