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
)

// v1LoginLinkService is used to invoke /v1/accounts/{account}/login_links APIs.
type v1LoginLinkService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1LoginLinkService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1LoginLinkService{...}")
}

func (c v1LoginLinkService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a login link for a connected account to access the Express Dashboard.
//
// You can only create login links for accounts that use the [Express Dashboard](https://docs.stripe.com/connect/express-dashboard) and are connected to your platform.
func (c v1LoginLinkService) Create(ctx context.Context, params *LoginLinkCreateParams) (*LoginLink, error) {
	if params == nil {
		params = &LoginLinkCreateParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/accounts/%s/login_links", StringValue(params.Account))
	loginlink := &LoginLink{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, loginlink)
	return loginlink, err
}
