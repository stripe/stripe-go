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

// v2CoreVaultOutboundRouteService is used to invoke outboundroute related APIs.
type v2CoreVaultOutboundRouteService struct {
	B   Backend
	Key string
}

// Creates an outbound route.
func (c v2CoreVaultOutboundRouteService) Create(ctx context.Context, params *V2CoreVaultOutboundRouteCreateParams) (*V2CoreVaultOutboundRoute, error) {
	if params == nil {
		params = &V2CoreVaultOutboundRouteCreateParams{}
	}
	params.Context = ctx
	outboundroute := &V2CoreVaultOutboundRoute{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/vault/outbound_routes", c.Key, params, outboundroute)
	return outboundroute, err
}

// Retrieves an outbound route by its resource ID.
func (c v2CoreVaultOutboundRouteService) Retrieve(ctx context.Context, id string, params *V2CoreVaultOutboundRouteRetrieveParams) (*V2CoreVaultOutboundRoute, error) {
	if params == nil {
		params = &V2CoreVaultOutboundRouteRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/vault/outbound_routes/%s", id)
	outboundroute := &V2CoreVaultOutboundRoute{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, outboundroute)
	return outboundroute, err
}

// Updates an outbound route. Omitted fields remain unchanged.
func (c v2CoreVaultOutboundRouteService) Update(ctx context.Context, id string, params *V2CoreVaultOutboundRouteUpdateParams) (*V2CoreVaultOutboundRoute, error) {
	if params == nil {
		params = &V2CoreVaultOutboundRouteUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/vault/outbound_routes/%s", id)
	outboundroute := &V2CoreVaultOutboundRoute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, outboundroute)
	return outboundroute, err
}

// Deletes an outbound route.
func (c v2CoreVaultOutboundRouteService) Delete(ctx context.Context, id string, params *V2CoreVaultOutboundRouteDeleteParams) (*V2DeletedObject, error) {
	if params == nil {
		params = &V2CoreVaultOutboundRouteDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/vault/outbound_routes/%s", id)
	deletedObj := &V2DeletedObject{}
	err := c.B.Call(http.MethodDelete, path, c.Key, params, deletedObj)
	return deletedObj, err
}

// Lists a page of the account's outbound routes.
func (c v2CoreVaultOutboundRouteService) List(ctx context.Context, listParams *V2CoreVaultOutboundRouteListParams) *V2List[*V2CoreVaultOutboundRoute] {
	if listParams == nil {
		listParams = &V2CoreVaultOutboundRouteListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/core/vault/outbound_routes", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2CoreVaultOutboundRoute], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2CoreVaultOutboundRoute]{}
		err := c.B.Call(http.MethodGet, path, c.Key, p, page)
		return page, err
	})
}
