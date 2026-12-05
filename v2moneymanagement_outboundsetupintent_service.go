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

// v2MoneyManagementOutboundSetupIntentService is used to invoke outboundsetupintent related APIs.
type v2MoneyManagementOutboundSetupIntentService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2MoneyManagementOutboundSetupIntentService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2MoneyManagementOutboundSetupIntentService{...}")
}

func (c v2MoneyManagementOutboundSetupIntentService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Create an OutboundSetupIntent object.
func (c v2MoneyManagementOutboundSetupIntentService) Create(ctx context.Context, params *V2MoneyManagementOutboundSetupIntentCreateParams) (*V2MoneyManagementOutboundSetupIntent, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundSetupIntentCreateParams{}
	}
	params.Context = ctx
	outboundsetupintent := &V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/outbound_setup_intents", c.apiKey(), params, outboundsetupintent)
	return outboundsetupintent, err
}

// Retrieve an OutboundSetupIntent object.
func (c v2MoneyManagementOutboundSetupIntentService) Retrieve(ctx context.Context, id string, params *V2MoneyManagementOutboundSetupIntentRetrieveParams) (*V2MoneyManagementOutboundSetupIntent, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundSetupIntentRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/money_management/outbound_setup_intents/%s", id)
	outboundsetupintent := &V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, outboundsetupintent)
	return outboundsetupintent, err
}

// Update an OutboundSetupIntent object.
func (c v2MoneyManagementOutboundSetupIntentService) Update(ctx context.Context, id string, params *V2MoneyManagementOutboundSetupIntentUpdateParams) (*V2MoneyManagementOutboundSetupIntent, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundSetupIntentUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/money_management/outbound_setup_intents/%s", id)
	outboundsetupintent := &V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, outboundsetupintent)
	return outboundsetupintent, err
}

// Cancel an OutboundSetupIntent object.
func (c v2MoneyManagementOutboundSetupIntentService) Cancel(ctx context.Context, id string, params *V2MoneyManagementOutboundSetupIntentCancelParams) (*V2MoneyManagementOutboundSetupIntent, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundSetupIntentCancelParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/money_management/outbound_setup_intents/%s/cancel", id)
	outboundsetupintent := &V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, outboundsetupintent)
	return outboundsetupintent, err
}

// List the OutboundSetupIntent objects.
func (c v2MoneyManagementOutboundSetupIntentService) List(ctx context.Context, listParams *V2MoneyManagementOutboundSetupIntentListParams) *V2List[*V2MoneyManagementOutboundSetupIntent] {
	if listParams == nil {
		listParams = &V2MoneyManagementOutboundSetupIntentListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/money_management/outbound_setup_intents", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2MoneyManagementOutboundSetupIntent], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2MoneyManagementOutboundSetupIntent]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	})
}
