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

// v1IdentityVerificationReportService is used to invoke /v1/identity/verification_reports APIs.
type v1IdentityVerificationReportService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1IdentityVerificationReportService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1IdentityVerificationReportService{...}")
}

func (c v1IdentityVerificationReportService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves an existing VerificationReport
func (c v1IdentityVerificationReportService) Retrieve(ctx context.Context, id string, params *IdentityVerificationReportRetrieveParams) (*IdentityVerificationReport, error) {
	if params == nil {
		params = &IdentityVerificationReportRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/identity/verification_reports/%s", id)
	verificationreport := &IdentityVerificationReport{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, verificationreport)
	return verificationreport, err
}

// List all verification reports.
func (c v1IdentityVerificationReportService) List(ctx context.Context, listParams *IdentityVerificationReportListParams) *V1List[*IdentityVerificationReport] {
	if listParams == nil {
		listParams = &IdentityVerificationReportListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*IdentityVerificationReport], error) {
		list := &v1Page[*IdentityVerificationReport]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/identity/verification_reports", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
