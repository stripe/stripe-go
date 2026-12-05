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

// v1PersonService is used to invoke /v1/accounts/{account}/persons APIs.
type v1PersonService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1PersonService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1PersonService{...}")
}

func (c v1PersonService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new person.
func (c v1PersonService) Create(ctx context.Context, params *PersonCreateParams) (*Person, error) {
	if params == nil {
		params = &PersonCreateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/accounts/%s/persons", StringValue(params.Account))
	person := &Person{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, person)
	return person, err
}

// Retrieves an existing person.
func (c v1PersonService) Retrieve(ctx context.Context, id string, params *PersonRetrieveParams) (*Person, error) {
	if params == nil {
		params = &PersonRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/accounts/%s/persons/%s", StringValue(params.Account), id)
	person := &Person{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, person)
	return person, err
}

// Updates an existing person.
func (c v1PersonService) Update(ctx context.Context, id string, params *PersonUpdateParams) (*Person, error) {
	if params == nil {
		params = &PersonUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/accounts/%s/persons/%s", StringValue(params.Account), id)
	person := &Person{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, person)
	return person, err
}

// Deletes an existing person's relationship to the account's legal entity. Any person with a relationship for an account can be deleted through the API, except if the person is the representative. If your integration is using the executive parameter, you cannot delete the only verified executive on file.
func (c v1PersonService) Delete(ctx context.Context, id string, params *PersonDeleteParams) (*Person, error) {
	if params == nil {
		params = &PersonDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/accounts/%s/persons/%s", StringValue(params.Account), id)
	person := &Person{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, person)
	return person, err
}

// Returns a list of people associated with the account's legal entity. The people are returned sorted by creation date, with the most recent people appearing first.
func (c v1PersonService) List(ctx context.Context, listParams *PersonListParams) *V1List[*Person] {
	if listParams == nil {
		listParams = &PersonListParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v1/accounts/%s/persons", StringValue(listParams.Account))
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*Person], error) {
		list := &v1Page[*Person]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
