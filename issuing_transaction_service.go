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

// v1IssuingTransactionService is used to invoke /v1/issuing/transactions APIs.
type v1IssuingTransactionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1IssuingTransactionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1IssuingTransactionService{...}")
}

func (c v1IssuingTransactionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves an Issuing Transaction object.
func (c v1IssuingTransactionService) Retrieve(ctx context.Context, id string, params *IssuingTransactionRetrieveParams) (*IssuingTransaction, error) {
	if params == nil {
		params = &IssuingTransactionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/transactions/%s", id)
	transaction := &IssuingTransaction{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Updates the specified Issuing Transaction object by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
func (c v1IssuingTransactionService) Update(ctx context.Context, id string, params *IssuingTransactionUpdateParams) (*IssuingTransaction, error) {
	if params == nil {
		params = &IssuingTransactionUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/transactions/%s", id)
	transaction := &IssuingTransaction{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, transaction)
	return transaction, err
}

// Returns a list of Issuing Transaction objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
func (c v1IssuingTransactionService) List(ctx context.Context, listParams *IssuingTransactionListParams) *V1List[*IssuingTransaction] {
	if listParams == nil {
		listParams = &IssuingTransactionListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*IssuingTransaction], error) {
		list := &v1Page[*IssuingTransaction]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/issuing/transactions", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
