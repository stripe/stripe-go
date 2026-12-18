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

// v1TerminalDeviceAssetVersionService is used to invoke /v1/terminal/device_asset_versions APIs.
type v1TerminalDeviceAssetVersionService struct {
	B   Backend
	Key string
}

// Creates a new DeviceAssetVersion object.
func (c v1TerminalDeviceAssetVersionService) Create(ctx context.Context, params *TerminalDeviceAssetVersionCreateParams) (*TerminalDeviceAssetVersion, error) {
	if params == nil {
		params = &TerminalDeviceAssetVersionCreateParams{}
	}
	params.Context = ctx
	deviceassetversion := &TerminalDeviceAssetVersion{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/device_asset_versions", c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Retrieve a DeviceAssetVersion object.
func (c v1TerminalDeviceAssetVersionService) Retrieve(ctx context.Context, id string, params *TerminalDeviceAssetVersionRetrieveParams) (*TerminalDeviceAssetVersion, error) {
	if params == nil {
		params = &TerminalDeviceAssetVersionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_asset_versions/%s", id)
	deviceassetversion := &TerminalDeviceAssetVersion{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Update a DeviceAssetVersion object.
func (c v1TerminalDeviceAssetVersionService) Update(ctx context.Context, id string, params *TerminalDeviceAssetVersionUpdateParams) (*TerminalDeviceAssetVersion, error) {
	if params == nil {
		params = &TerminalDeviceAssetVersionUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_asset_versions/%s", id)
	deviceassetversion := &TerminalDeviceAssetVersion{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Archives a DeviceAssetVersion object.
func (c v1TerminalDeviceAssetVersionService) Archive(ctx context.Context, id string, params *TerminalDeviceAssetVersionArchiveParams) (*TerminalDeviceAssetVersion, error) {
	if params == nil {
		params = &TerminalDeviceAssetVersionArchiveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_asset_versions/%s/archive", id)
	deviceassetversion := &TerminalDeviceAssetVersion{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Unarchives a DeviceAssetVersion object.
func (c v1TerminalDeviceAssetVersionService) Unarchive(ctx context.Context, id string, params *TerminalDeviceAssetVersionUnarchiveParams) (*TerminalDeviceAssetVersion, error) {
	if params == nil {
		params = &TerminalDeviceAssetVersionUnarchiveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_asset_versions/%s/unarchive", id)
	deviceassetversion := &TerminalDeviceAssetVersion{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Returns a list of DeviceAssetVersion objects.
func (c v1TerminalDeviceAssetVersionService) List(ctx context.Context, listParams *TerminalDeviceAssetVersionListParams) *V1List[*TerminalDeviceAssetVersion] {
	if listParams == nil {
		listParams = &TerminalDeviceAssetVersionListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TerminalDeviceAssetVersion], error) {
		list := &v1Page[*TerminalDeviceAssetVersion]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/terminal/device_asset_versions", c.Key, []byte(b.Encode()), p, list)
		return list, err
	})
}
