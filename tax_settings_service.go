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

// v1TaxSettingsService is used to invoke /v1/tax/settings APIs.
type v1TaxSettingsService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TaxSettingsService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TaxSettingsService{...}")
}

func (c v1TaxSettingsService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves Tax Settings for a merchant.
func (c v1TaxSettingsService) Retrieve(ctx context.Context, params *TaxSettingsRetrieveParams) (*TaxSettings, error) {
	if params == nil {
		params = &TaxSettingsRetrieveParams{}
	}
	params.Context = ctx
	settings := &TaxSettings{}
	err := c.B.Call(
		http.MethodGet, "/v1/tax/settings", c.apiKey(), params, settings)
	return settings, err
}

// Updates Tax Settings parameters used in tax calculations. All parameters are editable but none can be removed once set. Check the returned Tax Settings object and validate that its status is active.
func (c v1TaxSettingsService) Update(ctx context.Context, params *TaxSettingsUpdateParams) (*TaxSettings, error) {
	if params == nil {
		params = &TaxSettingsUpdateParams{}
	}
	params.Context = ctx
	settings := &TaxSettings{}
	err := c.B.Call(
		http.MethodPost, "/v1/tax/settings", c.apiKey(), params, settings)
	return settings, err
}
