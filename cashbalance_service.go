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

// v1CashBalanceService is used to invoke /v1/customers/{customer}/cash_balance APIs.
type v1CashBalanceService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1CashBalanceService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1CashBalanceService{...}")
}

func (c v1CashBalanceService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves a customer's cash balance.
func (c v1CashBalanceService) Retrieve(ctx context.Context, params *CashBalanceRetrieveParams) (*CashBalance, error) {
	if params == nil {
		params = &CashBalanceRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/customers/%s/cash_balance", StringValue(params.Customer))
	cashbalance := &CashBalance{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, cashbalance)
	return cashbalance, err
}

// Changes the settings on a customer's cash balance.
func (c v1CashBalanceService) Update(ctx context.Context, params *CashBalanceUpdateParams) (*CashBalance, error) {
	if params == nil || params.Customer == nil {
		return nil, fmt.Errorf(
			"params cannot be nil, and params.Customer must be set")
	}
	if params == nil {
		params = &CashBalanceUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/customers/%s/cash_balance", StringValue(params.Customer))
	cashbalance := &CashBalance{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, cashbalance)
	return cashbalance, err
}
