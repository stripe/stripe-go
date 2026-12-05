// Package oauth provides the OAuth APIs
package oauth

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /oauth and related APIs.
type Client struct {
	B stripe.Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [NewClient] instead.
	Key string `json:"-"`
	key *string
}

// NewClient creates an OAuth client with the given API key and backend.
func NewClient(key string, b stripe.Backend) *Client {
	return &Client{B: b, key: &key}
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c Client) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "oauth.Client{...}")
}

func (c Client) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return stripe.StringValue(c.key)
}

// AuthorizeURL builds an OAuth authorize URL.
func AuthorizeURL(params *stripe.AuthorizeURLParams) string {
	return getC().AuthorizeURL(params)
}

// AuthorizeURL builds an OAuth authorize URL.
func (c Client) AuthorizeURL(params *stripe.AuthorizeURLParams) string {
	express := ""
	if stripe.BoolValue(params.Express) {
		express = "/express"
	}
	qs := &form.Values{}
	form.AppendTo(qs, params)
	return fmt.Sprintf(
		"%s%s/oauth/authorize?%s",
		stripe.ConnectURL,
		express,
		qs.Encode(),
	)
}

// New creates an OAuth token using a code after successful redirection back.
func New(params *stripe.OAuthTokenParams) (*stripe.OAuthToken, error) {
	return getC().New(params)
}

// New creates an OAuth token using a code after successful redirection back.
func (c Client) New(params *stripe.OAuthTokenParams) (*stripe.OAuthToken, error) {
	// client_secret is sent in the post body for this endpoint.
	if stripe.StringValue(params.ClientSecret) == "" {
		params.ClientSecret = stripe.String(stripe.Key)
	}

	oauthToken := &stripe.OAuthToken{}
	err := c.B.Call(http.MethodPost, "/oauth/token", c.apiKey(), params, oauthToken)

	return oauthToken, err
}

// Del deauthorizes a connected account.
func Del(params *stripe.DeauthorizeParams) (*stripe.Deauthorize, error) {
	return getC().Del(params)
}

// Del deauthorizes a connected account.
func (c Client) Del(params *stripe.DeauthorizeParams) (*stripe.Deauthorize, error) {
	deauthorization := &stripe.Deauthorize{}
	err := c.B.Call(
		http.MethodPost,
		"/oauth/deauthorize",
		c.apiKey(),
		params,
		deauthorization,
	)
	return deauthorization, err
}

func getC() *Client {
	return NewClient(stripe.Key, stripe.GetBackend(stripe.ConnectBackend))
}
