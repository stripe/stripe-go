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

// v1ReportingReportRunService is used to invoke /v1/reporting/report_runs APIs.
type v1ReportingReportRunService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ReportingReportRunService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ReportingReportRunService{...}")
}

func (c v1ReportingReportRunService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new object and begin running the report. (Certain report types require a [live-mode API key](https://stripe.com/docs/keys#test-live-modes).)
func (c v1ReportingReportRunService) Create(ctx context.Context, params *ReportingReportRunCreateParams) (*ReportingReportRun, error) {
	if params == nil {
		params = &ReportingReportRunCreateParams{}
	}
	params.Context = ctx
	reportrun := &ReportingReportRun{}
	err := c.B.Call(
		http.MethodPost, "/v1/reporting/report_runs", c.apiKey(), params, reportrun)
	return reportrun, err
}

// Retrieves the details of an existing Report Run.
func (c v1ReportingReportRunService) Retrieve(ctx context.Context, id string, params *ReportingReportRunRetrieveParams) (*ReportingReportRun, error) {
	if params == nil {
		params = &ReportingReportRunRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/reporting/report_runs/%s", id)
	reportrun := &ReportingReportRun{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, reportrun)
	return reportrun, err
}

// Returns a list of Report Runs, with the most recent appearing first.
func (c v1ReportingReportRunService) List(ctx context.Context, listParams *ReportingReportRunListParams) *V1List[*ReportingReportRun] {
	if listParams == nil {
		listParams = &ReportingReportRunListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*ReportingReportRun], error) {
		list := &v1Page[*ReportingReportRun]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/reporting/report_runs", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
