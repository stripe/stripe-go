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

// v2MoneyManagementFinancialAddressService is used to invoke financialaddress related APIs.
type v2MoneyManagementFinancialAddressService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2MoneyManagementFinancialAddressService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2MoneyManagementFinancialAddressService{...}")
}

func (c v2MoneyManagementFinancialAddressService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Create a new FinancialAddress for a FinancialAccount (V2 shape).
func (c v2MoneyManagementFinancialAddressService) Create(ctx context.Context, params *V2MoneyManagementFinancialAddressCreateParams) (*V2MoneyManagementFinancialAddress, error) {
	if params == nil {
		params = &V2MoneyManagementFinancialAddressCreateParams{}
	}
	params.Context = ctx
	financialaddress := &V2MoneyManagementFinancialAddress{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/financial_addresses", c.apiKey(), params, financialaddress)
	return financialaddress, err
}

// Retrieve a FinancialAddress (V2 shape).
func (c v2MoneyManagementFinancialAddressService) Retrieve(ctx context.Context, id string, params *V2MoneyManagementFinancialAddressRetrieveParams) (*V2MoneyManagementFinancialAddress, error) {
	if params == nil {
		params = &V2MoneyManagementFinancialAddressRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/money_management/financial_addresses/%s", id)
	financialaddress := &V2MoneyManagementFinancialAddress{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, financialaddress)
	return financialaddress, err
}

// List all FinancialAddresses for a FinancialAccount (V2 shape).
func (c v2MoneyManagementFinancialAddressService) List(ctx context.Context, listParams *V2MoneyManagementFinancialAddressListParams) *V2List[*V2MoneyManagementFinancialAddress] {
	if listParams == nil {
		listParams = &V2MoneyManagementFinancialAddressListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/money_management/financial_addresses", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2MoneyManagementFinancialAddress], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2MoneyManagementFinancialAddress]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	})
}
