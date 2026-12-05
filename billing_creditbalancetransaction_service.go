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

// v1BillingCreditBalanceTransactionService is used to invoke /v1/billing/credit_balance_transactions APIs.
type v1BillingCreditBalanceTransactionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1BillingCreditBalanceTransactionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1BillingCreditBalanceTransactionService{...}")
}

func (c v1BillingCreditBalanceTransactionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves a credit balance transaction.
func (c v1BillingCreditBalanceTransactionService) Retrieve(ctx context.Context, id string, params *BillingCreditBalanceTransactionRetrieveParams) (*BillingCreditBalanceTransaction, error) {
	if params == nil {
		params = &BillingCreditBalanceTransactionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/billing/credit_balance_transactions/%s", id)
	creditbalancetransaction := &BillingCreditBalanceTransaction{}
	err := c.B.Call(
		http.MethodGet, path, c.apiKey(), params, creditbalancetransaction)
	return creditbalancetransaction, err
}

// Retrieve a list of credit balance transactions.
func (c v1BillingCreditBalanceTransactionService) List(ctx context.Context, listParams *BillingCreditBalanceTransactionListParams) *V1List[*BillingCreditBalanceTransaction] {
	if listParams == nil {
		listParams = &BillingCreditBalanceTransactionListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*BillingCreditBalanceTransaction], error) {
		list := &v1Page[*BillingCreditBalanceTransaction]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/billing/credit_balance_transactions", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
