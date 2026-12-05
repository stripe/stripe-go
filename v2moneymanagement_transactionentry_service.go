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

// v2MoneyManagementTransactionEntryService is used to invoke transactionentry related APIs.
type v2MoneyManagementTransactionEntryService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2MoneyManagementTransactionEntryService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2MoneyManagementTransactionEntryService{...}")
}

func (c v2MoneyManagementTransactionEntryService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of a TransactionEntry by ID.
func (c v2MoneyManagementTransactionEntryService) Retrieve(ctx context.Context, id string, params *V2MoneyManagementTransactionEntryRetrieveParams) (*V2MoneyManagementTransactionEntry, error) {
	if params == nil {
		params = &V2MoneyManagementTransactionEntryRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/money_management/transaction_entries/%s", id)
	transactionentry := &V2MoneyManagementTransactionEntry{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transactionentry)
	return transactionentry, err
}

// Returns a list of TransactionEntries that match the provided filters.
func (c v2MoneyManagementTransactionEntryService) List(ctx context.Context, listParams *V2MoneyManagementTransactionEntryListParams) *V2List[*V2MoneyManagementTransactionEntry] {
	if listParams == nil {
		listParams = &V2MoneyManagementTransactionEntryListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/money_management/transaction_entries", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2MoneyManagementTransactionEntry], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2MoneyManagementTransactionEntry]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	})
}
