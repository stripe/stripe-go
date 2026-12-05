package stripe

import (
	"context"
	"fmt"
	"net/http"

	"github.com/stripe/stripe-go/v87/form"
)

// oauthService is used to invoke /oauth and related APIs.
type oauthService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c oauthService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.oauthService{...}")
}

func (c oauthService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// AuthorizeURL builds an OAuth authorize URL.
func (c oauthService) AuthorizeURL(params *AuthorizeURLParams) string {
	express := ""
	if BoolValue(params.Express) {
		express = "/express"
	}
	qs := &form.Values{}
	form.AppendTo(qs, params)
	return fmt.Sprintf("%s%s/oauth/authorize?%s", ConnectURL, express, qs.Encode())
}

// Create creates an OAuth token using a code after successful redirection back.
func (c oauthService) Create(ctx context.Context, params *OAuthTokenParams) (*OAuthToken, error) {
	if params == nil {
		params = &OAuthTokenParams{}
	}
	params.Context = ctx
	if params.ClientSecret == nil {
		params.ClientSecret = String(c.apiKey())
	}
	oauthToken := &OAuthToken{}
	err := c.B.Call(http.MethodPost, "/oauth/token", c.apiKey(), params, oauthToken)
	return oauthToken, err
}

// Delete deauthorizes a connected account.
func (c oauthService) Delete(ctx context.Context, params *DeauthorizeParams) (*Deauthorize, error) {
	if params == nil {
		params = &DeauthorizeParams{}
	}
	params.Context = ctx
	deauthorization := &Deauthorize{}
	err := c.B.Call(http.MethodPost, "/oauth/deauthorize", c.apiKey(), params, deauthorization)
	return deauthorization, err
}
