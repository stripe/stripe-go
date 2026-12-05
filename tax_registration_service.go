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

// v1TaxRegistrationService is used to invoke /v1/tax/registrations APIs.
type v1TaxRegistrationService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TaxRegistrationService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TaxRegistrationService{...}")
}

func (c v1TaxRegistrationService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new Tax Registration object.
func (c v1TaxRegistrationService) Create(ctx context.Context, params *TaxRegistrationCreateParams) (*TaxRegistration, error) {
	if params == nil {
		params = &TaxRegistrationCreateParams{}
	}
	params.Context = ctx
	registration := &TaxRegistration{}
	err := c.B.Call(
		http.MethodPost, "/v1/tax/registrations", c.apiKey(), params, registration)
	return registration, err
}

// Returns a Tax Registration object.
func (c v1TaxRegistrationService) Retrieve(ctx context.Context, id string, params *TaxRegistrationRetrieveParams) (*TaxRegistration, error) {
	if params == nil {
		params = &TaxRegistrationRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/tax/registrations/%s", id)
	registration := &TaxRegistration{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, registration)
	return registration, err
}

// Updates an existing Tax Registration object.
//
// A registration cannot be deleted after it has been created. If you wish to end a registration you may do so by setting expires_at.
func (c v1TaxRegistrationService) Update(ctx context.Context, id string, params *TaxRegistrationUpdateParams) (*TaxRegistration, error) {
	if params == nil {
		params = &TaxRegistrationUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/tax/registrations/%s", id)
	registration := &TaxRegistration{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, registration)
	return registration, err
}

// Returns a list of Tax Registration objects.
func (c v1TaxRegistrationService) List(ctx context.Context, listParams *TaxRegistrationListParams) *V1List[*TaxRegistration] {
	if listParams == nil {
		listParams = &TaxRegistrationListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TaxRegistration], error) {
		list := &v1Page[*TaxRegistration]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/tax/registrations", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
