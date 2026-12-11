//
//
// File generated from our OpenAPI spec
//
//

// Package deviceassetversion provides the /v1/terminal/device_asset_versions APIs
package deviceassetversion

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /v1/terminal/device_asset_versions APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Creates a new DeviceAssetVersion object.
func New(params *stripe.TerminalDeviceAssetVersionParams) (*stripe.TerminalDeviceAssetVersion, error) {
	return getC().New(params)
}

// Creates a new DeviceAssetVersion object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.TerminalDeviceAssetVersionParams) (*stripe.TerminalDeviceAssetVersion, error) {
	deviceassetversion := &stripe.TerminalDeviceAssetVersion{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/device_asset_versions", c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Retrieve a DeviceAssetVersion object.
func Get(id string, params *stripe.TerminalDeviceAssetVersionParams) (*stripe.TerminalDeviceAssetVersion, error) {
	return getC().Get(id, params)
}

// Retrieve a DeviceAssetVersion object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.TerminalDeviceAssetVersionParams) (*stripe.TerminalDeviceAssetVersion, error) {
	path := stripe.FormatURLPath("/v1/terminal/device_asset_versions/%s", id)
	deviceassetversion := &stripe.TerminalDeviceAssetVersion{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Update a DeviceAssetVersion object.
func Update(id string, params *stripe.TerminalDeviceAssetVersionParams) (*stripe.TerminalDeviceAssetVersion, error) {
	return getC().Update(id, params)
}

// Update a DeviceAssetVersion object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.TerminalDeviceAssetVersionParams) (*stripe.TerminalDeviceAssetVersion, error) {
	path := stripe.FormatURLPath("/v1/terminal/device_asset_versions/%s", id)
	deviceassetversion := &stripe.TerminalDeviceAssetVersion{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Archives a DeviceAssetVersion object.
func Archive(id string, params *stripe.TerminalDeviceAssetVersionArchiveParams) (*stripe.TerminalDeviceAssetVersion, error) {
	return getC().Archive(id, params)
}

// Archives a DeviceAssetVersion object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Archive(id string, params *stripe.TerminalDeviceAssetVersionArchiveParams) (*stripe.TerminalDeviceAssetVersion, error) {
	path := stripe.FormatURLPath(
		"/v1/terminal/device_asset_versions/%s/archive", id)
	deviceassetversion := &stripe.TerminalDeviceAssetVersion{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Unarchives a DeviceAssetVersion object.
func Unarchive(id string, params *stripe.TerminalDeviceAssetVersionUnarchiveParams) (*stripe.TerminalDeviceAssetVersion, error) {
	return getC().Unarchive(id, params)
}

// Unarchives a DeviceAssetVersion object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Unarchive(id string, params *stripe.TerminalDeviceAssetVersionUnarchiveParams) (*stripe.TerminalDeviceAssetVersion, error) {
	path := stripe.FormatURLPath(
		"/v1/terminal/device_asset_versions/%s/unarchive", id)
	deviceassetversion := &stripe.TerminalDeviceAssetVersion{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deviceassetversion)
	return deviceassetversion, err
}

// Returns a list of DeviceAssetVersion objects.
func List(params *stripe.TerminalDeviceAssetVersionListParams) *Iter {
	return getC().List(params)
}

// Returns a list of DeviceAssetVersion objects.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) List(listParams *stripe.TerminalDeviceAssetVersionListParams) *Iter {
	return &Iter{
		Iter: stripe.GetIter(listParams, func(p *stripe.Params, b *form.Values) ([]interface{}, stripe.ListContainer, error) {
			list := &stripe.TerminalDeviceAssetVersionList{}
			err := c.B.CallRaw(http.MethodGet, "/v1/terminal/device_asset_versions", c.Key, []byte(b.Encode()), p, list)

			ret := make([]interface{}, len(list.Data))
			for i, v := range list.Data {
				ret[i] = v
			}

			return ret, list, err
		}),
	}
}

// Iter is an iterator for terminal device asset versions.
type Iter struct {
	*stripe.Iter
}

// TerminalDeviceAssetVersion returns the terminal device asset version which the iterator is currently pointing to.
func (i *Iter) TerminalDeviceAssetVersion() *stripe.TerminalDeviceAssetVersion {
	return i.Current().(*stripe.TerminalDeviceAssetVersion)
}

// TerminalDeviceAssetVersionList returns the current list object which the iterator is
// currently using. List objects will change as new API calls are made to
// continue pagination.
func (i *Iter) TerminalDeviceAssetVersionList() *stripe.TerminalDeviceAssetVersionList {
	return i.List().(*stripe.TerminalDeviceAssetVersionList)
}

func getC() Client {
	return Client{stripe.GetBackend(stripe.APIBackend), stripe.Key}
}
