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

// v2ExtendExtensionService is used to invoke extension related APIs.
type v2ExtendExtensionService struct {
	B   Backend
	Key string
}

// Retrieve the current details of an Extension visible to the target account.
func (c v2ExtendExtensionService) Retrieve(ctx context.Context, id string, params *V2ExtendExtensionRetrieveParams) (*V2ExtendExtension, error) {
	if params == nil {
		params = &V2ExtendExtensionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/extend/extensions/%s", id)
	extension := &V2ExtendExtension{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, extension)
	return extension, err
}

// List Extensions visible to the target account. Optionally filter by interface.
func (c v2ExtendExtensionService) List(ctx context.Context, listParams *V2ExtendExtensionListParams) *V2List[*V2ExtendExtension] {
	if listParams == nil {
		listParams = &V2ExtendExtensionListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/extend/extensions", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2ExtendExtension], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2ExtendExtension]{}
		err := c.B.Call(http.MethodGet, path, c.Key, p, page)
		return page, err
	})
}
