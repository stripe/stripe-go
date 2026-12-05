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

// v1FileLinkService is used to invoke /v1/file_links APIs.
type v1FileLinkService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1FileLinkService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1FileLinkService{...}")
}

func (c v1FileLinkService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new file link object.
func (c v1FileLinkService) Create(ctx context.Context, params *FileLinkCreateParams) (*FileLink, error) {
	if params == nil {
		params = &FileLinkCreateParams{}
	}
	params.Context = ctx
	filelink := &FileLink{}
	err := c.B.Call(
		http.MethodPost, "/v1/file_links", c.apiKey(), params, filelink)
	return filelink, err
}

// Retrieves the file link with the given ID.
func (c v1FileLinkService) Retrieve(ctx context.Context, id string, params *FileLinkRetrieveParams) (*FileLink, error) {
	if params == nil {
		params = &FileLinkRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/file_links/%s", id)
	filelink := &FileLink{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, filelink)
	return filelink, err
}

// Updates an existing file link object. Expired links can no longer be updated.
func (c v1FileLinkService) Update(ctx context.Context, id string, params *FileLinkUpdateParams) (*FileLink, error) {
	if params == nil {
		params = &FileLinkUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/file_links/%s", id)
	filelink := &FileLink{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, filelink)
	return filelink, err
}

// Returns a list of file links.
func (c v1FileLinkService) List(ctx context.Context, listParams *FileLinkListParams) *V1List[*FileLink] {
	if listParams == nil {
		listParams = &FileLinkListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*FileLink], error) {
		list := &v1Page[*FileLink]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/file_links", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
