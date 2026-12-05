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

// v1TestHelpersTreasuryReceivedDebitService is used to invoke /v1/treasury/received_debits APIs.
type v1TestHelpersTreasuryReceivedDebitService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TestHelpersTreasuryReceivedDebitService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TestHelpersTreasuryReceivedDebitService{...}")
}

func (c v1TestHelpersTreasuryReceivedDebitService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Simulates a test ReceivedDebit initiated by a third party. In live mode, you can't directly create ReceivedDebit objects initiated by third parties.
func (c v1TestHelpersTreasuryReceivedDebitService) Create(ctx context.Context, params *TestHelpersTreasuryReceivedDebitCreateParams) (*TreasuryReceivedDebit, error) {
	if params == nil {
		params = &TestHelpersTreasuryReceivedDebitCreateParams{}
	}
	params.Context = ctx
	receiveddebit := &TreasuryReceivedDebit{}
	err := c.B.Call(
		http.MethodPost, "/v1/test_helpers/treasury/received_debits", c.apiKey(), params, receiveddebit)
	return receiveddebit, err
}
