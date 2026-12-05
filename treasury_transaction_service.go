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

// v1TreasuryTransactionService is used to invoke /v1/treasury/transactions APIs.
type v1TreasuryTransactionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TreasuryTransactionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TreasuryTransactionService{...}")
}

func (c v1TreasuryTransactionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of an existing Transaction.
func (c v1TreasuryTransactionService) Retrieve(ctx context.Context, id string, params *TreasuryTransactionRetrieveParams) (*TreasuryTransaction, error) {
	if params == nil {
		params = &TreasuryTransactionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/transactions/%s", id)
	transaction := &TreasuryTransaction{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Retrieves a list of Transaction objects.
func (c v1TreasuryTransactionService) List(ctx context.Context, listParams *TreasuryTransactionListParams) *V1List[*TreasuryTransaction] {
	if listParams == nil {
		listParams = &TreasuryTransactionListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TreasuryTransaction], error) {
		list := &v1Page[*TreasuryTransaction]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/treasury/transactions", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
