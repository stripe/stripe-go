//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"net/http"
)

// v2MoneyManagementOutboundSetupIntentService is used to invoke outboundsetupintent related APIs.
type v2MoneyManagementOutboundSetupIntentService struct {
	B   Backend
	Key string
}

// Create an OutboundSetupIntent object.
func (c v2MoneyManagementOutboundSetupIntentService) Create(ctx context.Context, params *V2MoneyManagementOutboundSetupIntentCreateParams) (*V2MoneyManagementOutboundSetupIntent, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundSetupIntentCreateParams{}
	}
	params.Context = ctx
	outboundsetupintent := &V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/outbound_setup_intents", c.Key, params, outboundsetupintent)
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
	err := c.B.Call(http.MethodGet, path, c.Key, params, outboundsetupintent)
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
	err := c.B.Call(http.MethodPost, path, c.Key, params, outboundsetupintent)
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
	err := c.B.Call(http.MethodPost, path, c.Key, params, outboundsetupintent)
	return outboundsetupintent, err
}

// Create an OutboundSetupIntent object.
func (c v2MoneyManagementOutboundSetupIntentService) CreateFromFinancialConnections(ctx context.Context, params *V2MoneyManagementOutboundSetupIntentCreateFromFinancialConnectionsParams) (*V2MoneyManagementOutboundSetupIntent, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundSetupIntentCreateFromFinancialConnectionsParams{}
	}
	params.Context = ctx
	outboundsetupintent := &V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/outbound_setup_intents/create_from_financial_connections", c.Key, params, outboundsetupintent)
	return outboundsetupintent, err
}

// Create an OutboundSetupIntent object from a bank account token.
func (c v2MoneyManagementOutboundSetupIntentService) CreateFromToken(ctx context.Context, params *V2MoneyManagementOutboundSetupIntentCreateFromTokenParams) (*V2MoneyManagementOutboundSetupIntent, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundSetupIntentCreateFromTokenParams{}
	}
	params.Context = ctx
	outboundsetupintent := &V2MoneyManagementOutboundSetupIntent{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/outbound_setup_intents/create_from_token", c.Key, params, outboundsetupintent)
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
		err := c.B.Call(http.MethodGet, path, c.Key, p, page)
		return page, err
	})
}
