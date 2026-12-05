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

// v1CapabilityService is used to invoke /v1/accounts/{account}/capabilities APIs.
type v1CapabilityService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1CapabilityService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1CapabilityService{...}")
}

func (c v1CapabilityService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves information about the specified Account Capability.
func (c v1CapabilityService) Retrieve(ctx context.Context, id string, params *CapabilityRetrieveParams) (*Capability, error) {
	if params == nil {
		params = &CapabilityRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/accounts/%s/capabilities/%s", StringValue(params.Account), id)
	capability := &Capability{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, capability)
	return capability, err
}

// Updates an existing Account Capability. Request or remove a capability by updating its requested parameter.
func (c v1CapabilityService) Update(ctx context.Context, id string, params *CapabilityUpdateParams) (*Capability, error) {
	if params == nil {
		params = &CapabilityUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/accounts/%s/capabilities/%s", StringValue(params.Account), id)
	capability := &Capability{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, capability)
	return capability, err
}

// Returns a list of capabilities associated with the account. The capabilities are returned sorted by creation date, with the most recent capability appearing first.
func (c v1CapabilityService) List(ctx context.Context, listParams *CapabilityListParams) *V1List[*Capability] {
	if listParams == nil {
		listParams = &CapabilityListParams{}
	}
	p := listParams.GetParams()
	p.Context = ctx
	path := FormatURLPath(
		"/v1/accounts/%s/capabilities", StringValue(listParams.Account))
	queryParams := &form.Values{}
	form.AppendTo(queryParams, listParams)
	return newV1List(ctx, nil, func(ctx context.Context, _ *Params, _ *form.Values) (*v1Page[*Capability], error) {
		list := &v1Page[*Capability]{}
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(queryParams.Encode()), p, list)
		return list, err
	})
}
