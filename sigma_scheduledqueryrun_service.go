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

// v1SigmaScheduledQueryRunService is used to invoke /v1/sigma/scheduled_query_runs APIs.
type v1SigmaScheduledQueryRunService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1SigmaScheduledQueryRunService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1SigmaScheduledQueryRunService{...}")
}

func (c v1SigmaScheduledQueryRunService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of a scheduled query run.
func (c v1SigmaScheduledQueryRunService) Retrieve(ctx context.Context, id string, params *SigmaScheduledQueryRunRetrieveParams) (*SigmaScheduledQueryRun, error) {
	if params == nil {
		params = &SigmaScheduledQueryRunRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/sigma/scheduled_query_runs/%s", id)
	scheduledqueryrun := &SigmaScheduledQueryRun{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, scheduledqueryrun)
	return scheduledqueryrun, err
}

// Returns a list of scheduled query runs.
func (c v1SigmaScheduledQueryRunService) List(ctx context.Context, listParams *SigmaScheduledQueryRunListParams) *V1List[*SigmaScheduledQueryRun] {
	if listParams == nil {
		listParams = &SigmaScheduledQueryRunListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*SigmaScheduledQueryRun], error) {
		list := &v1Page[*SigmaScheduledQueryRun]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/sigma/scheduled_query_runs", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
