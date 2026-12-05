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

// v1FinancialConnectionsTransactionService is used to invoke /v1/financial_connections/transactions APIs.
type v1FinancialConnectionsTransactionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1FinancialConnectionsTransactionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1FinancialConnectionsTransactionService{...}")
}

func (c v1FinancialConnectionsTransactionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of a Financial Connections Transaction
func (c v1FinancialConnectionsTransactionService) Retrieve(ctx context.Context, id string, params *FinancialConnectionsTransactionRetrieveParams) (*FinancialConnectionsTransaction, error) {
	if params == nil {
		params = &FinancialConnectionsTransactionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/financial_connections/transactions/%s", id)
	transaction := &FinancialConnectionsTransaction{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Returns a list of Financial Connections Transaction objects.
func (c v1FinancialConnectionsTransactionService) List(ctx context.Context, listParams *FinancialConnectionsTransactionListParams) *V1List[*FinancialConnectionsTransaction] {
	if listParams == nil {
		listParams = &FinancialConnectionsTransactionListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*FinancialConnectionsTransaction], error) {
		list := &v1Page[*FinancialConnectionsTransaction]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/financial_connections/transactions", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
