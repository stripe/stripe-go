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

// v2MoneyManagementTestHelpersFinancialAddressService is used to invoke financialaddress related APIs.
type v2MoneyManagementTestHelpersFinancialAddressService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2MoneyManagementTestHelpersFinancialAddressService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2MoneyManagementTestHelpersFinancialAddressService{...}")
}

func (c v2MoneyManagementTestHelpersFinancialAddressService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Simulate crediting a FinancialAddress in a Sandbox environment. This can be used to add virtual funds and increase your balance for testing.
func (c v2MoneyManagementTestHelpersFinancialAddressService) Credit(ctx context.Context, id string, params *V2MoneyManagementTestHelpersFinancialAddressCreditParams) (*V2MoneyManagementFinancialAddressCreditSimulation, error) {
	if params == nil {
		params = &V2MoneyManagementTestHelpersFinancialAddressCreditParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/money_management/test_helpers/financial_addresses/%s/credit", id)
	financialaddresscreditsimulation := &V2MoneyManagementFinancialAddressCreditSimulation{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, financialaddresscreditsimulation)
	return financialaddresscreditsimulation, err
}
