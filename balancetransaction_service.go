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

// v1BalanceTransactionService is used to invoke /v1/balance_transactions APIs.
type v1BalanceTransactionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1BalanceTransactionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1BalanceTransactionService{...}")
}

func (c v1BalanceTransactionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the balance transaction with the given ID.
//
// Note that this endpoint previously used the path /v1/balance/history/:id.
func (c v1BalanceTransactionService) Retrieve(ctx context.Context, id string, params *BalanceTransactionRetrieveParams) (*BalanceTransaction, error) {
	if params == nil {
		params = &BalanceTransactionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/balance_transactions/%s", id)
	balancetransaction := &BalanceTransaction{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, balancetransaction)
	return balancetransaction, err
}

// Returns a list of transactions that have contributed to the Stripe account balance (for example, charges, transfers, and so on). The transactions return in sorted order, with the most recent transactions appearing first.
//
// The previous name of this endpoint was “Balance history,” and it used the path /v1/balance/history.
func (c v1BalanceTransactionService) List(ctx context.Context, listParams *BalanceTransactionListParams) *V1List[*BalanceTransaction] {
	if listParams == nil {
		listParams = &BalanceTransactionListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*BalanceTransaction], error) {
		list := &v1Page[*BalanceTransaction]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/balance_transactions", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
