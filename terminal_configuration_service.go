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

// v1TerminalConfigurationService is used to invoke /v1/terminal/configurations APIs.
type v1TerminalConfigurationService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TerminalConfigurationService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TerminalConfigurationService{...}")
}

func (c v1TerminalConfigurationService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new Configuration object.
func (c v1TerminalConfigurationService) Create(ctx context.Context, params *TerminalConfigurationCreateParams) (*TerminalConfiguration, error) {
	if params == nil {
		params = &TerminalConfigurationCreateParams{}
	}
	params.Context = ctx
	configuration := &TerminalConfiguration{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/configurations", c.apiKey(), params, configuration)
	return configuration, err
}

// Retrieves a Configuration object.
func (c v1TerminalConfigurationService) Retrieve(ctx context.Context, id string, params *TerminalConfigurationRetrieveParams) (*TerminalConfiguration, error) {
	if params == nil {
		params = &TerminalConfigurationRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/configurations/%s", id)
	configuration := &TerminalConfiguration{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, configuration)
	return configuration, err
}

// Updates a new Configuration object.
func (c v1TerminalConfigurationService) Update(ctx context.Context, id string, params *TerminalConfigurationUpdateParams) (*TerminalConfiguration, error) {
	if params == nil {
		params = &TerminalConfigurationUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/configurations/%s", id)
	configuration := &TerminalConfiguration{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, configuration)
	return configuration, err
}

// Deletes a Configuration object.
func (c v1TerminalConfigurationService) Delete(ctx context.Context, id string, params *TerminalConfigurationDeleteParams) (*TerminalConfiguration, error) {
	if params == nil {
		params = &TerminalConfigurationDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/configurations/%s", id)
	configuration := &TerminalConfiguration{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, configuration)
	return configuration, err
}

// Returns a list of Configuration objects.
func (c v1TerminalConfigurationService) List(ctx context.Context, listParams *TerminalConfigurationListParams) *V1List[*TerminalConfiguration] {
	if listParams == nil {
		listParams = &TerminalConfigurationListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TerminalConfiguration], error) {
		list := &v1Page[*TerminalConfiguration]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/terminal/configurations", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
