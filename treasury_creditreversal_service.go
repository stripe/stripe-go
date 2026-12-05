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

// v1TreasuryCreditReversalService is used to invoke /v1/treasury/credit_reversals APIs.
type v1TreasuryCreditReversalService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TreasuryCreditReversalService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TreasuryCreditReversalService{...}")
}

func (c v1TreasuryCreditReversalService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Reverses a ReceivedCredit and creates a CreditReversal object.
func (c v1TreasuryCreditReversalService) Create(ctx context.Context, params *TreasuryCreditReversalCreateParams) (*TreasuryCreditReversal, error) {
	if params == nil {
		params = &TreasuryCreditReversalCreateParams{}
	}
	params.Context = ctx
	creditreversal := &TreasuryCreditReversal{}
	err := c.B.Call(
		http.MethodPost, "/v1/treasury/credit_reversals", c.apiKey(), params, creditreversal)
	return creditreversal, err
}

// Retrieves the details of an existing CreditReversal by passing the unique CreditReversal ID from either the CreditReversal creation request or CreditReversal list
func (c v1TreasuryCreditReversalService) Retrieve(ctx context.Context, id string, params *TreasuryCreditReversalRetrieveParams) (*TreasuryCreditReversal, error) {
	if params == nil {
		params = &TreasuryCreditReversalRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/credit_reversals/%s", id)
	creditreversal := &TreasuryCreditReversal{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, creditreversal)
	return creditreversal, err
}

// Returns a list of CreditReversals.
func (c v1TreasuryCreditReversalService) List(ctx context.Context, listParams *TreasuryCreditReversalListParams) *V1List[*TreasuryCreditReversal] {
	if listParams == nil {
		listParams = &TreasuryCreditReversalListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TreasuryCreditReversal], error) {
		list := &v1Page[*TreasuryCreditReversal]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/treasury/credit_reversals", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
