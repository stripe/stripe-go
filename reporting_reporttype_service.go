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

// v1ReportingReportTypeService is used to invoke /v1/reporting/report_types APIs.
type v1ReportingReportTypeService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1ReportingReportTypeService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1ReportingReportTypeService{...}")
}

func (c v1ReportingReportTypeService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of a Report Type. (Certain report types require a [live-mode API key](https://stripe.com/docs/keys#test-live-modes).)
func (c v1ReportingReportTypeService) Retrieve(ctx context.Context, id string, params *ReportingReportTypeRetrieveParams) (*ReportingReportType, error) {
	if params == nil {
		params = &ReportingReportTypeRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/reporting/report_types/%s", id)
	reporttype := &ReportingReportType{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, reporttype)
	return reporttype, err
}

// Returns a full list of Report Types.
func (c v1ReportingReportTypeService) List(ctx context.Context, listParams *ReportingReportTypeListParams) *V1List[*ReportingReportType] {
	if listParams == nil {
		listParams = &ReportingReportTypeListParams{}
	}
	p := listParams.GetParams()
	p.Context = ctx
	queryParams := &form.Values{}
	form.AppendTo(queryParams, listParams)
	return newV1List(ctx, nil, func(ctx context.Context, _ *Params, _ *form.Values) (*v1Page[*ReportingReportType], error) {
		list := &v1Page[*ReportingReportType]{}
		err := c.B.CallRaw(http.MethodGet, "/v1/reporting/report_types", c.apiKey(), []byte(queryParams.Encode()), p, list)
		return list, err
	})
}
