//
//
// File generated from our OpenAPI spec
//
//

// Package devicedeploygroup provides the /v1/terminal/device_deploy_groups APIs
package devicedeploygroup

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /v1/terminal/device_deploy_groups APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Creates a new DeviceDeployGroup object.
func New(params *stripe.TerminalDeviceDeployGroupParams) (*stripe.TerminalDeviceDeployGroup, error) {
	return getC().New(params)
}

// Creates a new DeviceDeployGroup object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.TerminalDeviceDeployGroupParams) (*stripe.TerminalDeviceDeployGroup, error) {
	devicedeploygroup := &stripe.TerminalDeviceDeployGroup{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/device_deploy_groups", c.Key, params, devicedeploygroup)
	return devicedeploygroup, err
}

// Retrieves a DeviceDeployGroup object.
func Get(id string, params *stripe.TerminalDeviceDeployGroupParams) (*stripe.TerminalDeviceDeployGroup, error) {
	return getC().Get(id, params)
}

// Retrieves a DeviceDeployGroup object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.TerminalDeviceDeployGroupParams) (*stripe.TerminalDeviceDeployGroup, error) {
	path := stripe.FormatURLPath("/v1/terminal/device_deploy_groups/%s", id)
	devicedeploygroup := &stripe.TerminalDeviceDeployGroup{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, devicedeploygroup)
	return devicedeploygroup, err
}

// Updates a new DeviceDeployGroup object.
func Update(id string, params *stripe.TerminalDeviceDeployGroupParams) (*stripe.TerminalDeviceDeployGroup, error) {
	return getC().Update(id, params)
}

// Updates a new DeviceDeployGroup object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.TerminalDeviceDeployGroupParams) (*stripe.TerminalDeviceDeployGroup, error) {
	path := stripe.FormatURLPath("/v1/terminal/device_deploy_groups/%s", id)
	devicedeploygroup := &stripe.TerminalDeviceDeployGroup{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, devicedeploygroup)
	return devicedeploygroup, err
}

// Deletes a DeviceDeployGroup object. Remove all location assignments from the deploy group before deleting it.
func Del(id string, params *stripe.TerminalDeviceDeployGroupParams) (*stripe.TerminalDeviceDeployGroup, error) {
	return getC().Del(id, params)
}

// Deletes a DeviceDeployGroup object. Remove all location assignments from the deploy group before deleting it.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Del(id string, params *stripe.TerminalDeviceDeployGroupParams) (*stripe.TerminalDeviceDeployGroup, error) {
	path := stripe.FormatURLPath("/v1/terminal/device_deploy_groups/%s", id)
	devicedeploygroup := &stripe.TerminalDeviceDeployGroup{}
	err := c.B.Call(http.MethodDelete, path, c.Key, params, devicedeploygroup)
	return devicedeploygroup, err
}

// Returns a list of DeviceDeployGroup objects.
func List(params *stripe.TerminalDeviceDeployGroupListParams) *Iter {
	return getC().List(params)
}

// Returns a list of DeviceDeployGroup objects.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) List(listParams *stripe.TerminalDeviceDeployGroupListParams) *Iter {
	return &Iter{
		Iter: stripe.GetIter(listParams, func(p *stripe.Params, b *form.Values) ([]interface{}, stripe.ListContainer, error) {
			list := &stripe.TerminalDeviceDeployGroupList{}
			err := c.B.CallRaw(http.MethodGet, "/v1/terminal/device_deploy_groups", c.Key, []byte(b.Encode()), p, list)

			ret := make([]interface{}, len(list.Data))
			for i, v := range list.Data {
				ret[i] = v
			}

			return ret, list, err
		}),
	}
}

// Iter is an iterator for terminal device deploy groups.
type Iter struct {
	*stripe.Iter
}

// TerminalDeviceDeployGroup returns the terminal device deploy group which the iterator is currently pointing to.
func (i *Iter) TerminalDeviceDeployGroup() *stripe.TerminalDeviceDeployGroup {
	return i.Current().(*stripe.TerminalDeviceDeployGroup)
}

// TerminalDeviceDeployGroupList returns the current list object which the iterator is
// currently using. List objects will change as new API calls are made to
// continue pagination.
func (i *Iter) TerminalDeviceDeployGroupList() *stripe.TerminalDeviceDeployGroupList {
	return i.List().(*stripe.TerminalDeviceDeployGroupList)
}

func getC() Client {
	return Client{stripe.GetBackend(stripe.APIBackend), stripe.Key}
}
