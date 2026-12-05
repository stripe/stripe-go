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

// v1TreasuryTransactionEntryService is used to invoke /v1/treasury/transaction_entries APIs.
type v1TreasuryTransactionEntryService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TreasuryTransactionEntryService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TreasuryTransactionEntryService{...}")
}

func (c v1TreasuryTransactionEntryService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves a TransactionEntry object.
func (c v1TreasuryTransactionEntryService) Retrieve(ctx context.Context, id string, params *TreasuryTransactionEntryRetrieveParams) (*TreasuryTransactionEntry, error) {
	if params == nil {
		params = &TreasuryTransactionEntryRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/transaction_entries/%s", id)
	transactionentry := &TreasuryTransactionEntry{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, transactionentry)
	return transactionentry, err
}

// Retrieves a list of TransactionEntry objects.
func (c v1TreasuryTransactionEntryService) List(ctx context.Context, listParams *TreasuryTransactionEntryListParams) *V1List[*TreasuryTransactionEntry] {
	if listParams == nil {
		listParams = &TreasuryTransactionEntryListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TreasuryTransactionEntry], error) {
		list := &v1Page[*TreasuryTransactionEntry]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/treasury/transaction_entries", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
