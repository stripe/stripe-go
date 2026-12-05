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

// v1TreasuryReceivedDebitService is used to invoke /v1/treasury/received_debits APIs.
type v1TreasuryReceivedDebitService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TreasuryReceivedDebitService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TreasuryReceivedDebitService{...}")
}

func (c v1TreasuryReceivedDebitService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of an existing ReceivedDebit by passing the unique ReceivedDebit ID from the ReceivedDebit list
func (c v1TreasuryReceivedDebitService) Retrieve(ctx context.Context, id string, params *TreasuryReceivedDebitRetrieveParams) (*TreasuryReceivedDebit, error) {
	if params == nil {
		params = &TreasuryReceivedDebitRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/received_debits/%s", id)
	receiveddebit := &TreasuryReceivedDebit{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, receiveddebit)
	return receiveddebit, err
}

// Returns a list of ReceivedDebits.
func (c v1TreasuryReceivedDebitService) List(ctx context.Context, listParams *TreasuryReceivedDebitListParams) *V1List[*TreasuryReceivedDebit] {
	if listParams == nil {
		listParams = &TreasuryReceivedDebitListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TreasuryReceivedDebit], error) {
		list := &v1Page[*TreasuryReceivedDebit]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/treasury/received_debits", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
