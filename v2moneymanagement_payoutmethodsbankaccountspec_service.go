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

// v2MoneyManagementPayoutMethodsBankAccountSpecService is used to invoke payoutmethodsbankaccountspec related APIs.
type v2MoneyManagementPayoutMethodsBankAccountSpecService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2MoneyManagementPayoutMethodsBankAccountSpecService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2MoneyManagementPayoutMethodsBankAccountSpecService{...}")
}

func (c v2MoneyManagementPayoutMethodsBankAccountSpecService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Fetch the specifications for a set of countries to know which
// credential fields are required, the validations for each fields, and how to translate these
// country-specific fields to the generic fields in the PayoutMethodBankAccount type.
func (c v2MoneyManagementPayoutMethodsBankAccountSpecService) Retrieve(ctx context.Context, params *V2MoneyManagementPayoutMethodsBankAccountSpecRetrieveParams) (*V2MoneyManagementPayoutMethodsBankAccountSpec, error) {
	if params == nil {
		params = &V2MoneyManagementPayoutMethodsBankAccountSpecRetrieveParams{}
	}
	params.Context = ctx
	payoutmethodsbankaccountspec := &V2MoneyManagementPayoutMethodsBankAccountSpec{}
	err := c.B.Call(
		http.MethodGet, "/v2/money_management/payout_methods_bank_account_spec", c.apiKey(), params, payoutmethodsbankaccountspec)
	return payoutmethodsbankaccountspec, err
}
