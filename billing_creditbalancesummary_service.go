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

// v1BillingCreditBalanceSummaryService is used to invoke /v1/billing/credit_balance_summary APIs.
type v1BillingCreditBalanceSummaryService struct {
	B   Backend
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1BillingCreditBalanceSummaryService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1BillingCreditBalanceSummaryService{...}")
}

func (c v1BillingCreditBalanceSummaryService) apiKey() string {
	return StringValue(c.key)
}

// Retrieves the credit balance summary for a customer.
func (c v1BillingCreditBalanceSummaryService) Retrieve(ctx context.Context, params *BillingCreditBalanceSummaryRetrieveParams) (*BillingCreditBalanceSummary, error) {
	if params == nil {
		params = &BillingCreditBalanceSummaryRetrieveParams{}
	}
	params.Context = ctx
	creditbalancesummary := &BillingCreditBalanceSummary{}
	err := c.B.Call(
		http.MethodGet, "/v1/billing/credit_balance_summary", c.apiKey(), params, creditbalancesummary)
	return creditbalancesummary, err
}
