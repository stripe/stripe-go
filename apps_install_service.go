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

	"github.com/stripe/stripe-go/v87/form"
)

// v1AppsInstallService is used to invoke /v1/apps/installs APIs.
type v1AppsInstallService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1AppsInstallService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1AppsInstallService{...}")
}

func (c v1AppsInstallService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates an app install. An account installs its own private app with its own key; public and testing installs are made from the Dashboard. An app developer acting on a connected account through Stripe-Account installs or reinstalls its app there, and an embedding platform can do the same once the app's developer approves its request to embed the app and the platform has accepted the Embedding Platform Terms and Conditions in the Dashboard. For a private app, creating an install installs the newest completed upload; when that version is already installed with nothing pending, the existing install is returned.
func (c v1AppsInstallService) Create(ctx context.Context, params *AppsInstallCreateParams) (*AppsInstall, error) {
	if params == nil {
		params = &AppsInstallCreateParams{}
	}
	params.Context = ctx
	install := &AppsInstall{}
	err := c.B.Call(
		http.MethodPost, "/v1/apps/installs", c.apiKey(), params, install)
	return install, err
}

// Retrieves an app install. The installing account, the app's developer (with the keys of the account that owns the app or of the app's managed sandbox), and the embedding platform that created the install can retrieve it.
func (c v1AppsInstallService) Retrieve(ctx context.Context, id string, params *AppsInstallRetrieveParams) (*AppsInstall, error) {
	if params == nil {
		params = &AppsInstallRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/apps/installs/%s", id)
	install := &AppsInstall{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, install)
	return install, err
}

// Reauthorizes an app install. The installer grants the permissions, content security policy entries, and endpoints that the version being installed requests. An account reauthorizes its own installs on any channel with its own key, which grants all of that access, so only give app_install_write to keys that may approve an app's access. App developers and embedding platforms reauthorize installs on connected accounts through Stripe-Account. An app developer can't grant new access. An embedding platform can grant new access only once the app's developer approves its request to embed the app. For private apps, the version being installed is the newest completed upload.
func (c v1AppsInstallService) Update(ctx context.Context, id string, params *AppsInstallUpdateParams) (*AppsInstall, error) {
	if params == nil {
		params = &AppsInstallUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/apps/installs/%s", id)
	install := &AppsInstall{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, install)
	return install, err
}

// Uninstalls an app from the account that installed it.
func (c v1AppsInstallService) Uninstall(ctx context.Context, id string, params *AppsInstallUninstallParams) (*AppsInstall, error) {
	if params == nil {
		params = &AppsInstallUninstallParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/apps/installs/%s/uninstall", id)
	install := &AppsInstall{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, install)
	return install, err
}

// Returns a list of app installs. An app developer filtering by its own app with its own key sees that app's installs across the accounts that installed it. An app developer acting on a connected account through Stripe-Account and filtering by its app sees that account's installs of the app, and an embedding platform acting on a connected account sees only the installs it created there. Other callers see the installs on their own account. A live key lists live installs and a test key lists test installs; the key of an app's managed sandbox filtering by app lists that app's installs across every sandbox, and also that app's legacy test mode installs when the developer has no legacy test mode.
func (c v1AppsInstallService) List(ctx context.Context, listParams *AppsInstallListParams) *V1List[*AppsInstall] {
	if listParams == nil {
		listParams = &AppsInstallListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*AppsInstall], error) {
		list := &v1Page[*AppsInstall]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/apps/installs", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
