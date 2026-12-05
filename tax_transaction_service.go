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

// v1TaxTransactionService is used to invoke /v1/tax/transactions APIs.
type v1TaxTransactionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TaxTransactionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TaxTransactionService{...}")
}

func (c v1TaxTransactionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves a Tax Transaction object.
func (c v1TaxTransactionService) Retrieve(ctx context.Context, id string, params *TaxTransactionRetrieveParams) (*TaxTransaction, error) {
	if params == nil {
		params = &TaxTransactionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/tax/transactions/%s", id)
	transaction := &TaxTransaction{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Creates a Tax Transaction from a calculation, if that calculation hasn't expired. Calculations expire after 90 days.
func (c v1TaxTransactionService) CreateFromCalculation(ctx context.Context, params *TaxTransactionCreateFromCalculationParams) (*TaxTransaction, error) {
	if params == nil {
		params = &TaxTransactionCreateFromCalculationParams{}
	}
	params.Context = ctx
	transaction := &TaxTransaction{}
	err := c.B.Call(
		http.MethodPost, "/v1/tax/transactions/create_from_calculation", c.apiKey(), params, transaction)
	return transaction, err
}

// Partially or fully reverses a previously created Transaction.
func (c v1TaxTransactionService) CreateReversal(ctx context.Context, params *TaxTransactionCreateReversalParams) (*TaxTransaction, error) {
	if params == nil {
		params = &TaxTransactionCreateReversalParams{}
	}
	params.Context = ctx
	transaction := &TaxTransaction{}
	err := c.B.Call(
		http.MethodPost, "/v1/tax/transactions/create_reversal", c.apiKey(), params, transaction)
	return transaction, err
}

// Retrieves the line items of a committed standalone transaction as a collection.
func (c v1TaxTransactionService) ListLineItems(ctx context.Context, listParams *TaxTransactionListLineItemsParams) *V1List[*TaxTransactionLineItem] {
	if listParams == nil {
		listParams = &TaxTransactionListLineItemsParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v1/tax/transactions/%s/line_items", StringValue(listParams.Transaction))
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TaxTransactionLineItem], error) {
		list := &v1Page[*TaxTransactionLineItem]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
