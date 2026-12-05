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

// v2TestHelpersMoneyManagementService is used to invoke moneymanagement related APIs.
type v2TestHelpersMoneyManagementService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2TestHelpersMoneyManagementService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2TestHelpersMoneyManagementService{...}")
}

func (c v2TestHelpersMoneyManagementService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a RecipientVerification with a specified match result for testing purposes in a Sandbox environment.
func (c v2TestHelpersMoneyManagementService) RecipientVerifications(ctx context.Context, params *V2TestHelpersMoneyManagementRecipientVerificationsParams) (*V2MoneyManagementRecipientVerification, error) {
	if params == nil {
		params = &V2TestHelpersMoneyManagementRecipientVerificationsParams{}
	}
	params.Context = ctx
	recipientverification := &V2MoneyManagementRecipientVerification{}
	err := c.B.Call(
		http.MethodPost, "/v2/test_helpers/money_management/recipient_verifications", c.apiKey(), params, recipientverification)
	return recipientverification, err
}
