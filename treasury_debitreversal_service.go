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

// v1TreasuryDebitReversalService is used to invoke /v1/treasury/debit_reversals APIs.
type v1TreasuryDebitReversalService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TreasuryDebitReversalService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TreasuryDebitReversalService{...}")
}

func (c v1TreasuryDebitReversalService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Reverses a ReceivedDebit and creates a DebitReversal object.
func (c v1TreasuryDebitReversalService) Create(ctx context.Context, params *TreasuryDebitReversalCreateParams) (*TreasuryDebitReversal, error) {
	if params == nil {
		params = &TreasuryDebitReversalCreateParams{}
	}
	params.Context = ctx
	debitreversal := &TreasuryDebitReversal{}
	err := c.B.Call(
		http.MethodPost, "/v1/treasury/debit_reversals", c.apiKey(), params, debitreversal)
	return debitreversal, err
}

// Retrieves a DebitReversal object.
func (c v1TreasuryDebitReversalService) Retrieve(ctx context.Context, id string, params *TreasuryDebitReversalRetrieveParams) (*TreasuryDebitReversal, error) {
	if params == nil {
		params = &TreasuryDebitReversalRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/debit_reversals/%s", id)
	debitreversal := &TreasuryDebitReversal{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, debitreversal)
	return debitreversal, err
}

// Returns a list of DebitReversals.
func (c v1TreasuryDebitReversalService) List(ctx context.Context, listParams *TreasuryDebitReversalListParams) *V1List[*TreasuryDebitReversal] {
	if listParams == nil {
		listParams = &TreasuryDebitReversalListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TreasuryDebitReversal], error) {
		list := &v1Page[*TreasuryDebitReversal]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/treasury/debit_reversals", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
