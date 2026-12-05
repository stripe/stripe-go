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

// v1TestHelpersCustomerService is used to invoke /v1/customers APIs.
type v1TestHelpersCustomerService struct {
	B   Backend
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TestHelpersCustomerService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TestHelpersCustomerService{...}")
}

func (c v1TestHelpersCustomerService) apiKey() string {
	return StringValue(c.key)
}

// Create a test incoming bank transfer
func (c v1TestHelpersCustomerService) FundCashBalance(ctx context.Context, id string, params *TestHelpersCustomerFundCashBalanceParams) (*CustomerCashBalanceTransaction, error) {
	if params == nil {
		params = &TestHelpersCustomerFundCashBalanceParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/test_helpers/customers/%s/fund_cash_balance", id)
	customercashbalancetransaction := &CustomerCashBalanceTransaction{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, customercashbalancetransaction)
	return customercashbalancetransaction, err
}
