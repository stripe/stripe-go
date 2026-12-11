//
//
// File generated from our OpenAPI spec
//
//

// Package deviceasset provides the /v1/terminal/device_assets APIs
package deviceasset

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /v1/terminal/device_assets APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Creates a new DeviceAsset object.
func New(params *stripe.TerminalDeviceAssetParams) (*stripe.TerminalDeviceAsset, error) {
	return getC().New(params)
}

// Creates a new DeviceAsset object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.TerminalDeviceAssetParams) (*stripe.TerminalDeviceAsset, error) {
	deviceasset := &stripe.TerminalDeviceAsset{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/device_assets", c.Key, params, deviceasset)
	return deviceasset, err
}

// Retrieve a DeviceAsset object.
func Get(id string, params *stripe.TerminalDeviceAssetParams) (*stripe.TerminalDeviceAsset, error) {
	return getC().Get(id, params)
}

// Retrieve a DeviceAsset object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.TerminalDeviceAssetParams) (*stripe.TerminalDeviceAsset, error) {
	path := stripe.FormatURLPath("/v1/terminal/device_assets/%s", id)
	deviceasset := &stripe.TerminalDeviceAsset{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, deviceasset)
	return deviceasset, err
}

// Archives a DeviceAsset object.
func Archive(id string, params *stripe.TerminalDeviceAssetArchiveParams) (*stripe.TerminalDeviceAsset, error) {
	return getC().Archive(id, params)
}

// Archives a DeviceAsset object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Archive(id string, params *stripe.TerminalDeviceAssetArchiveParams) (*stripe.TerminalDeviceAsset, error) {
	path := stripe.FormatURLPath("/v1/terminal/device_assets/%s/archive", id)
	deviceasset := &stripe.TerminalDeviceAsset{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceasset)
	return deviceasset, err
}

// Unarchives a DeviceAsset object.
func Unarchive(id string, params *stripe.TerminalDeviceAssetUnarchiveParams) (*stripe.TerminalDeviceAsset, error) {
	return getC().Unarchive(id, params)
}

// Unarchives a DeviceAsset object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Unarchive(id string, params *stripe.TerminalDeviceAssetUnarchiveParams) (*stripe.TerminalDeviceAsset, error) {
	path := stripe.FormatURLPath("/v1/terminal/device_assets/%s/unarchive", id)
	deviceasset := &stripe.TerminalDeviceAsset{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceasset)
	return deviceasset, err
}

// Returns a list of DeviceAsset objects.
func List(params *stripe.TerminalDeviceAssetListParams) *Iter {
	return getC().List(params)
}

// Returns a list of DeviceAsset objects.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) List(listParams *stripe.TerminalDeviceAssetListParams) *Iter {
	return &Iter{
		Iter: stripe.GetIter(listParams, func(p *stripe.Params, b *form.Values) ([]interface{}, stripe.ListContainer, error) {
			list := &stripe.TerminalDeviceAssetList{}
			err := c.B.CallRaw(http.MethodGet, "/v1/terminal/device_assets", c.Key, []byte(b.Encode()), p, list)

			ret := make([]interface{}, len(list.Data))
			for i, v := range list.Data {
				ret[i] = v
			}

			return ret, list, err
		}),
	}
}

// Iter is an iterator for terminal device assets.
type Iter struct {
	*stripe.Iter
}

// TerminalDeviceAsset returns the terminal device asset which the iterator is currently pointing to.
func (i *Iter) TerminalDeviceAsset() *stripe.TerminalDeviceAsset {
	return i.Current().(*stripe.TerminalDeviceAsset)
}

// TerminalDeviceAssetList returns the current list object which the iterator is
// currently using. List objects will change as new API calls are made to
// continue pagination.
func (i *Iter) TerminalDeviceAssetList() *stripe.TerminalDeviceAssetList {
	return i.List().(*stripe.TerminalDeviceAssetList)
}

func getC() Client {
	return Client{stripe.GetBackend(stripe.APIBackend), stripe.Key}
}
