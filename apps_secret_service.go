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

// v1AppsSecretService is used to invoke /v1/apps/secrets APIs.
type v1AppsSecretService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1AppsSecretService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1AppsSecretService{...}")
}

func (c v1AppsSecretService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Create or replace a secret in the secret store.
func (c v1AppsSecretService) Create(ctx context.Context, params *AppsSecretCreateParams) (*AppsSecret, error) {
	if params == nil {
		params = &AppsSecretCreateParams{}
	}
	params.Context = ctx
	secret := &AppsSecret{}
	err := c.B.Call(
		http.MethodPost, "/v1/apps/secrets", c.apiKey(), params, secret)
	return secret, err
}

// Deletes a secret from the secret store by name and scope.
func (c v1AppsSecretService) DeleteWhere(ctx context.Context, params *AppsSecretDeleteWhereParams) (*AppsSecret, error) {
	if params == nil {
		params = &AppsSecretDeleteWhereParams{}
	}
	params.Context = ctx
	secret := &AppsSecret{}
	err := c.B.Call(
		http.MethodPost, "/v1/apps/secrets/delete", c.apiKey(), params, secret)
	return secret, err
}

// Finds a secret in the secret store by name and scope.
func (c v1AppsSecretService) Find(ctx context.Context, params *AppsSecretFindParams) (*AppsSecret, error) {
	if params == nil {
		params = &AppsSecretFindParams{}
	}
	params.Context = ctx
	secret := &AppsSecret{}
	err := c.B.Call(
		http.MethodGet, "/v1/apps/secrets/find", c.apiKey(), params, secret)
	return secret, err
}

// List all secrets stored on the given scope.
func (c v1AppsSecretService) List(ctx context.Context, listParams *AppsSecretListParams) *V1List[*AppsSecret] {
	if listParams == nil {
		listParams = &AppsSecretListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*AppsSecret], error) {
		list := &v1Page[*AppsSecret]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/apps/secrets", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
