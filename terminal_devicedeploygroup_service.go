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

// v1TerminalDeviceDeployGroupService is used to invoke /v1/terminal/device_deploy_groups APIs.
type v1TerminalDeviceDeployGroupService struct {
	B   Backend
	Key string
}

// Creates a new DeviceDeployGroup object.
func (c v1TerminalDeviceDeployGroupService) Create(ctx context.Context, params *TerminalDeviceDeployGroupCreateParams) (*TerminalDeviceDeployGroup, error) {
	if params == nil {
		params = &TerminalDeviceDeployGroupCreateParams{}
	}
	params.Context = ctx
	devicedeploygroup := &TerminalDeviceDeployGroup{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/device_deploy_groups", c.Key, params, devicedeploygroup)
	return devicedeploygroup, err
}

// Retrieves a DeviceDeployGroup object.
func (c v1TerminalDeviceDeployGroupService) Retrieve(ctx context.Context, id string, params *TerminalDeviceDeployGroupRetrieveParams) (*TerminalDeviceDeployGroup, error) {
	if params == nil {
		params = &TerminalDeviceDeployGroupRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_deploy_groups/%s", id)
	devicedeploygroup := &TerminalDeviceDeployGroup{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, devicedeploygroup)
	return devicedeploygroup, err
}

// Updates a new DeviceDeployGroup object.
func (c v1TerminalDeviceDeployGroupService) Update(ctx context.Context, id string, params *TerminalDeviceDeployGroupUpdateParams) (*TerminalDeviceDeployGroup, error) {
	if params == nil {
		params = &TerminalDeviceDeployGroupUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_deploy_groups/%s", id)
	devicedeploygroup := &TerminalDeviceDeployGroup{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, devicedeploygroup)
	return devicedeploygroup, err
}

// Deletes a DeviceDeployGroup object. Remove all location assignments from the deploy group before deleting it.
func (c v1TerminalDeviceDeployGroupService) Delete(ctx context.Context, id string, params *TerminalDeviceDeployGroupDeleteParams) (*TerminalDeviceDeployGroup, error) {
	if params == nil {
		params = &TerminalDeviceDeployGroupDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/device_deploy_groups/%s", id)
	devicedeploygroup := &TerminalDeviceDeployGroup{}
	err := c.B.Call(http.MethodDelete, path, c.Key, params, devicedeploygroup)
	return devicedeploygroup, err
}

// Returns a list of DeviceDeployGroup objects.
func (c v1TerminalDeviceDeployGroupService) List(ctx context.Context, listParams *TerminalDeviceDeployGroupListParams) *V1List[*TerminalDeviceDeployGroup] {
	if listParams == nil {
		listParams = &TerminalDeviceDeployGroupListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TerminalDeviceDeployGroup], error) {
		list := &v1Page[*TerminalDeviceDeployGroup]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/terminal/device_deploy_groups", c.Key, []byte(b.Encode()), p, list)
		return list, err
	})
}
