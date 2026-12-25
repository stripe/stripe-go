//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Returns a list of `ReportRun` objects created through the API, most recent first. Listed
// `ReportRun` objects don't include `result` or `sql`. Retrieve a `ReportRun` to access them.
// Returns a `404` error if `report` doesn't match an existing `Report`.
type V2DataReportRunListParams struct {
	Params `form:"*"`
	// If supplied, only return report runs created within this time range.
	Created *RangeQueryParams `form:"created" json:"created,omitempty"`
	// The maximum number of results per page. Defaults to 10. Maximum is 100.
	Limit *int64 `form:"limit" json:"limit,omitempty"`
	// If supplied, only return report runs of the `Report` with this ID. Returns a `404` error if
	// no `Report` has this ID.
	Report *string `form:"report" json:"report,omitempty"`
	// If supplied, only return report runs that have any of these statuses.
	Statuses []*string `form:"statuses" json:"statuses,omitempty"`
}

// A reference to the `Report` to run, by ID or name.
type V2DataReportRunReportParams struct {
	// The unique identifier of the `Report`.
	ID *string `form:"id" json:"id,omitempty"`
	// The human-readable name of the `Report`.
	Name *string `form:"name" json:"name,omitempty"`
}

// Optional settings that customize the generated result file.
type V2DataReportRunResultOptionsParams struct {
	// The compression applied to the generated result file. Defaults to `none`. This applies
	// only to downloadable file results.
	Compression *string `form:"compression" json:"compression,omitempty"`
}

// Initiates the generation of a `ReportRun` based on the specified `Report` and
// caller-provided parameters. Returns a `ReportRun` object which can be used to track
// the progress and retrieve the results of the report.
type V2DataReportRunParams struct {
	Params `form:"*"`
	// The file format for the result.
	Format *string `form:"format" json:"format,omitempty"`
	// Any optional includes (see https://docs.stripe.com/api-includable-response-values).
	Include []*string `form:"include" json:"include,omitempty"`
	// The maximum number of inline `ReportRun` result rows to return. Defaults to 100. Maximum is 1000.
	Limit *int64 `form:"limit" json:"limit,omitempty"`
	// The page token for paginating the inline `ReportRun` result rows.
	Page *string `form:"page" json:"page,omitempty"`
	// A map of parameter names to values, specifying how the report should be customized.
	// The accepted parameters depend on the specific `Report` being run.
	Parameters map[string]any `form:"parameters" json:"parameters,omitempty"`
	// A reference to the `Report` to run, by ID or name.
	Report *V2DataReportRunReportParams `form:"report" json:"report,omitempty"`
	// Optional settings that customize the generated result file.
	ResultOptions *V2DataReportRunResultOptionsParams `form:"result_options" json:"result_options,omitempty"`
}

// A reference to the `Report` to run, by ID or name.
type V2DataReportRunCreateReportParams struct {
	// The unique identifier of the `Report`.
	ID *string `form:"id" json:"id,omitempty"`
	// The human-readable name of the `Report`.
	Name *string `form:"name" json:"name,omitempty"`
}

// Optional settings that customize the generated result file.
type V2DataReportRunCreateResultOptionsParams struct {
	// The compression applied to the generated result file. Defaults to `none`. This applies
	// only to downloadable file results.
	Compression *string `form:"compression" json:"compression,omitempty"`
}

// Initiates the generation of a `ReportRun` based on the specified `Report` and
// caller-provided parameters. Returns a `ReportRun` object which can be used to track
// the progress and retrieve the results of the report.
type V2DataReportRunCreateParams struct {
	Params `form:"*"`
	// The file format for the result.
	Format *string `form:"format" json:"format"`
	// A map of parameter names to values, specifying how the report should be customized.
	// The accepted parameters depend on the specific `Report` being run.
	Parameters map[string]any `form:"parameters" json:"parameters"`
	// A reference to the `Report` to run, by ID or name.
	Report *V2DataReportRunCreateReportParams `form:"report" json:"report"`
	// Optional settings that customize the generated result file.
	ResultOptions *V2DataReportRunCreateResultOptionsParams `form:"result_options" json:"result_options,omitempty"`
}

// Fetches the current state and details of a previously created `ReportRun`. If the
// `ReportRun` has succeeded, the endpoint provides details for how to retrieve the results.
// Returns a `404` error if the `ReportRun` doesn't exist or its retention period has ended.
type V2DataReportRunRetrieveParams struct {
	Params `form:"*"`
	// Any optional includes (see https://docs.stripe.com/api-includable-response-values).
	Include []*string `form:"include" json:"include,omitempty"`
	// The maximum number of inline `ReportRun` result rows to return. Defaults to 100. Maximum is 1000.
	Limit *int64 `form:"limit" json:"limit,omitempty"`
	// The page token for paginating the inline `ReportRun` result rows.
	Page *string `form:"page" json:"page,omitempty"`
}
