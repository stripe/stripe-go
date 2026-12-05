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

// v1ApplicationFeeService is used to invoke /v1/application_fees APIs.
type v1ApplicationFeeService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ApplicationFeeService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ApplicationFeeService{...}")
}

func (c v1ApplicationFeeService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of an application fee that your account has collected. The same information is returned when refunding the application fee.
func (c v1ApplicationFeeService) Retrieve(ctx context.Context, id string, params *ApplicationFeeRetrieveParams) (*ApplicationFee, error) {
	if params == nil {
		params = &ApplicationFeeRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/application_fees/%s", id)
	applicationfee := &ApplicationFee{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, applicationfee)
	return applicationfee, err
}

// Returns a list of application fees you've previously collected. The application fees are returned in sorted order, with the most recent fees appearing first.
func (c v1ApplicationFeeService) List(ctx context.Context, listParams *ApplicationFeeListParams) *V1List[*ApplicationFee] {
	if listParams == nil {
		listParams = &ApplicationFeeListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*ApplicationFee], error) {
		list := &v1Page[*ApplicationFee]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/application_fees", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
