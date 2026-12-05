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

// v1SetupAttemptService is used to invoke /v1/setup_attempts APIs.
type v1SetupAttemptService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1SetupAttemptService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1SetupAttemptService{...}")
}

func (c v1SetupAttemptService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Returns a list of SetupAttempts that associate with a provided SetupIntent.
func (c v1SetupAttemptService) List(ctx context.Context, listParams *SetupAttemptListParams) *V1List[*SetupAttempt] {
	if listParams == nil {
		listParams = &SetupAttemptListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*SetupAttempt], error) {
		list := &v1Page[*SetupAttempt]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/setup_attempts", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
