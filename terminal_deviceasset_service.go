//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"net/http"

	"github.com/stripe/stripe-go/v87/form"
)

// v1TerminalDeviceAssetService is used to invoke /v1/terminal/device_assets APIs.
type v1TerminalDeviceAssetService struct {
	B   Backend
	Key string
}

// Creates a new DeviceAsset object.
func (c v1TerminalDeviceAssetService) Create(ctx context.Context, params *TerminalDeviceAssetCreateParams) (*TerminalDeviceAsset, error) {
	if params == nil {
		params = &TerminalDeviceAssetCreateParams{}
	}
	params.Context = ctx
	deviceasset := &TerminalDeviceAsset{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/device_assets", c.Key, params, deviceasset)
	return deviceasset, err
}

// Retrieve a DeviceAsset object.
func (c v1TerminalDeviceAssetService) Retrieve(ctx context.Context, id string, params *TerminalDeviceAssetRetrieveParams) (*TerminalDeviceAsset, error) {
	if params == nil {
		params = &TerminalDeviceAssetRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_assets/%s", id)
	deviceasset := &TerminalDeviceAsset{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, deviceasset)
	return deviceasset, err
}

// Archives a DeviceAsset object.
func (c v1TerminalDeviceAssetService) Archive(ctx context.Context, id string, params *TerminalDeviceAssetArchiveParams) (*TerminalDeviceAsset, error) {
	if params == nil {
		params = &TerminalDeviceAssetArchiveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_assets/%s/archive", id)
	deviceasset := &TerminalDeviceAsset{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceasset)
	return deviceasset, err
}

// Unarchives a DeviceAsset object.
func (c v1TerminalDeviceAssetService) Unarchive(ctx context.Context, id string, params *TerminalDeviceAssetUnarchiveParams) (*TerminalDeviceAsset, error) {
	if params == nil {
		params = &TerminalDeviceAssetUnarchiveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_assets/%s/unarchive", id)
	deviceasset := &TerminalDeviceAsset{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceasset)
	return deviceasset, err
}

// Returns a list of DeviceAsset objects.
func (c v1TerminalDeviceAssetService) List(ctx context.Context, listParams *TerminalDeviceAssetListParams) *V1List[*TerminalDeviceAsset] {
	if listParams == nil {
		listParams = &TerminalDeviceAssetListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TerminalDeviceAsset], error) {
		list := &v1Page[*TerminalDeviceAsset]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/terminal/device_assets", c.Key, []byte(b.Encode()), p, list)
		return list, err
	})
}
