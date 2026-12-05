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

// v2MoneyManagementTransactionService is used to invoke transaction related APIs.
type v2MoneyManagementTransactionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2MoneyManagementTransactionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2MoneyManagementTransactionService{...}")
}

func (c v2MoneyManagementTransactionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of a Transaction by ID.
func (c v2MoneyManagementTransactionService) Retrieve(ctx context.Context, id string, params *V2MoneyManagementTransactionRetrieveParams) (*V2MoneyManagementTransaction, error) {
	if params == nil {
		params = &V2MoneyManagementTransactionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/money_management/transactions/%s", id)
	transaction := &V2MoneyManagementTransaction{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Updates an existing Transaction. You can update its description and metadata.
func (c v2MoneyManagementTransactionService) Update(ctx context.Context, id string, params *V2MoneyManagementTransactionUpdateParams) (*V2MoneyManagementTransaction, error) {
	if params == nil {
		params = &V2MoneyManagementTransactionUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/money_management/transactions/%s", id)
	transaction := &V2MoneyManagementTransaction{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Creates a fresh hosted URL for a Transaction's regulatory receipt.
func (c v2MoneyManagementTransactionService) RefreshRegulatoryReceipt(ctx context.Context, id string, params *V2MoneyManagementTransactionRefreshRegulatoryReceiptParams) (*V2MoneyManagementTransaction, error) {
	if params == nil {
		params = &V2MoneyManagementTransactionRefreshRegulatoryReceiptParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/money_management/transactions/%s/refresh_regulatory_receipt", id)
	transaction := &V2MoneyManagementTransaction{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Returns a list of Transactions that match the provided filters.
func (c v2MoneyManagementTransactionService) List(ctx context.Context, listParams *V2MoneyManagementTransactionListParams) *V2List[*V2MoneyManagementTransaction] {
	if listParams == nil {
		listParams = &V2MoneyManagementTransactionListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/money_management/transactions", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2MoneyManagementTransaction], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2MoneyManagementTransaction]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	})
}
