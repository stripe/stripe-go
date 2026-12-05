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

// v1RadarValueListItemService is used to invoke /v1/radar/value_list_items APIs.
type v1RadarValueListItemService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1RadarValueListItemService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1RadarValueListItemService{...}")
}

func (c v1RadarValueListItemService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new ValueListItem object, which is added to the specified parent value list.
func (c v1RadarValueListItemService) Create(ctx context.Context, params *RadarValueListItemCreateParams) (*RadarValueListItem, error) {
	if params == nil {
		params = &RadarValueListItemCreateParams{}
	}
	params.Context = ctx
	valuelistitem := &RadarValueListItem{}
	err := c.B.Call(
		http.MethodPost, "/v1/radar/value_list_items", c.apiKey(), params, valuelistitem)
	return valuelistitem, err
}

// Retrieves a ValueListItem object.
func (c v1RadarValueListItemService) Retrieve(ctx context.Context, id string, params *RadarValueListItemRetrieveParams) (*RadarValueListItem, error) {
	if params == nil {
		params = &RadarValueListItemRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/radar/value_list_items/%s", id)
	valuelistitem := &RadarValueListItem{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, valuelistitem)
	return valuelistitem, err
}

// Deletes a ValueListItem object, removing it from its parent value list.
func (c v1RadarValueListItemService) Delete(ctx context.Context, id string, params *RadarValueListItemDeleteParams) (*RadarValueListItem, error) {
	if params == nil {
		params = &RadarValueListItemDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/radar/value_list_items/%s", id)
	valuelistitem := &RadarValueListItem{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, valuelistitem)
	return valuelistitem, err
}

// Returns a list of ValueListItem objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
func (c v1RadarValueListItemService) List(ctx context.Context, listParams *RadarValueListItemListParams) *V1List[*RadarValueListItem] {
	if listParams == nil {
		listParams = &RadarValueListItemListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*RadarValueListItem], error) {
		list := &v1Page[*RadarValueListItem]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/radar/value_list_items", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
