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

// v1BalanceSettingsService is used to invoke /v1/balance_settings APIs.
type v1BalanceSettingsService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1BalanceSettingsService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1BalanceSettingsService{...}")
}

func (c v1BalanceSettingsService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves balance settings for a given connected account.
//
//	Related guide: [Making API calls for connected accounts](https://docs.stripe.com/connect/authentication)
func (c v1BalanceSettingsService) Retrieve(ctx context.Context, params *BalanceSettingsRetrieveParams) (*BalanceSettings, error) {
	if params == nil {
		params = &BalanceSettingsRetrieveParams{}
	}
	params.Context = ctx
	balancesettings := &BalanceSettings{}
	err := c.B.Call(
		http.MethodGet, "/v1/balance_settings", c.apiKey(), params, balancesettings)
	return balancesettings, err
}

// Updates balance settings for a given connected account.
//
//	Related guide: [Making API calls for connected accounts](https://docs.stripe.com/connect/authentication)
func (c v1BalanceSettingsService) Update(ctx context.Context, params *BalanceSettingsUpdateParams) (*BalanceSettings, error) {
	if params == nil {
		params = &BalanceSettingsUpdateParams{}
	}
	params.Context = ctx
	balancesettings := &BalanceSettings{}
	err := c.B.Call(
		http.MethodPost, "/v1/balance_settings", c.apiKey(), params, balancesettings)
	return balancesettings, err
}
