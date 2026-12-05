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
)

// v1TestHelpersTreasuryReceivedCreditService is used to invoke /v1/treasury/received_credits APIs.
type v1TestHelpersTreasuryReceivedCreditService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TestHelpersTreasuryReceivedCreditService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TestHelpersTreasuryReceivedCreditService{...}")
}

func (c v1TestHelpersTreasuryReceivedCreditService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Simulates a test ReceivedCredit initiated by a third party. In live mode, you can't directly create ReceivedCredit objects initiated by third parties.
func (c v1TestHelpersTreasuryReceivedCreditService) Create(ctx context.Context, params *TestHelpersTreasuryReceivedCreditCreateParams) (*TreasuryReceivedCredit, error) {
	if params == nil {
		params = &TestHelpersTreasuryReceivedCreditCreateParams{}
	}
	params.Context = ctx
	receivedcredit := &TreasuryReceivedCredit{}
	err := c.B.Call(
		http.MethodPost, "/v1/test_helpers/treasury/received_credits", c.apiKey(), params, receivedcredit)
	return receivedcredit, err
}
