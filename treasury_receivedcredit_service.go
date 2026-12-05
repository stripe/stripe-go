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

// v1TreasuryReceivedCreditService is used to invoke /v1/treasury/received_credits APIs.
type v1TreasuryReceivedCreditService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TreasuryReceivedCreditService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TreasuryReceivedCreditService{...}")
}

func (c v1TreasuryReceivedCreditService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of an existing ReceivedCredit by passing the unique ReceivedCredit ID from the ReceivedCredit list.
func (c v1TreasuryReceivedCreditService) Retrieve(ctx context.Context, id string, params *TreasuryReceivedCreditRetrieveParams) (*TreasuryReceivedCredit, error) {
	if params == nil {
		params = &TreasuryReceivedCreditRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/received_credits/%s", id)
	receivedcredit := &TreasuryReceivedCredit{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, receivedcredit)
	return receivedcredit, err
}

// Returns a list of ReceivedCredits.
func (c v1TreasuryReceivedCreditService) List(ctx context.Context, listParams *TreasuryReceivedCreditListParams) *V1List[*TreasuryReceivedCredit] {
	if listParams == nil {
		listParams = &TreasuryReceivedCreditListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TreasuryReceivedCredit], error) {
		list := &v1Page[*TreasuryReceivedCredit]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/treasury/received_credits", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
