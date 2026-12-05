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

// v2CoreEventService is used to invoke event related APIs.
type v2CoreEventService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2CoreEventService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2CoreEventService{...}")
}

func (c v2CoreEventService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of an event if it was created in the last 30 days. Supply the unique
// identifier of the event, which might have been delivered to your event destination.
func (c v2CoreEventService) Retrieve(ctx context.Context, id string, params *V2CoreEventRetrieveParams) (V2CoreEvent, error) {
	if params == nil {
		params = &V2CoreEventRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/events/%s", id)
	raw := &V2CoreRawEvent{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, raw)
	if err != nil {
		return nil, err
	}
	return ConvertRawEvent(raw, c.B, c.apiKey())
}

// List events, going back up to 30 days.
func (c v2CoreEventService) List(ctx context.Context, listParams *V2CoreEventListParams) *V2List[V2CoreEvent] {
	if listParams == nil {
		listParams = &V2CoreEventListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/core/events", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[V2CoreEvent], error) {
		raw := &V2Page[V2CoreRawEvent]{}
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, raw)
		page := &V2Page[V2CoreEvent]{}
		page.LastResponse = raw.LastResponse
		page.NextPageURL = raw.NextPageURL
		page.Data = make([]V2CoreEvent, len(raw.Data))
		for i := range raw.Data {
			page.Data[i], err = ConvertRawEvent(&raw.Data[i], c.B, c.apiKey())
			if err != nil {
				return nil, err
			}
		}
		return page, err
	})
}
