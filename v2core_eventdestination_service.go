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

// v2CoreEventDestinationService is used to invoke eventdestination related APIs.
type v2CoreEventDestinationService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2CoreEventDestinationService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2CoreEventDestinationService{...}")
}

func (c v2CoreEventDestinationService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Create a new event destination.
func (c v2CoreEventDestinationService) Create(ctx context.Context, params *V2CoreEventDestinationCreateParams) (*V2CoreEventDestination, error) {
	if params == nil {
		params = &V2CoreEventDestinationCreateParams{}
	}
	params.Context = ctx
	eventdestination := &V2CoreEventDestination{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/event_destinations", c.apiKey(), params, eventdestination)
	return eventdestination, err
}

// Retrieves the details of an event destination.
func (c v2CoreEventDestinationService) Retrieve(ctx context.Context, id string, params *V2CoreEventDestinationRetrieveParams) (*V2CoreEventDestination, error) {
	if params == nil {
		params = &V2CoreEventDestinationRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/event_destinations/%s", id)
	eventdestination := &V2CoreEventDestination{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, eventdestination)
	return eventdestination, err
}

// Update the details of an event destination.
func (c v2CoreEventDestinationService) Update(ctx context.Context, id string, params *V2CoreEventDestinationUpdateParams) (*V2CoreEventDestination, error) {
	if params == nil {
		params = &V2CoreEventDestinationUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/event_destinations/%s", id)
	eventdestination := &V2CoreEventDestination{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, eventdestination)
	return eventdestination, err
}

// Delete an event destination.
func (c v2CoreEventDestinationService) Delete(ctx context.Context, id string, params *V2CoreEventDestinationDeleteParams) (*V2DeletedObject, error) {
	if params == nil {
		params = &V2CoreEventDestinationDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/event_destinations/%s", id)
	deletedObj := &V2DeletedObject{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, deletedObj)
	return deletedObj, err
}

// Disable an event destination.
func (c v2CoreEventDestinationService) Disable(ctx context.Context, id string, params *V2CoreEventDestinationDisableParams) (*V2CoreEventDestination, error) {
	if params == nil {
		params = &V2CoreEventDestinationDisableParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/event_destinations/%s/disable", id)
	eventdestination := &V2CoreEventDestination{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, eventdestination)
	return eventdestination, err
}

// Enable an event destination.
func (c v2CoreEventDestinationService) Enable(ctx context.Context, id string, params *V2CoreEventDestinationEnableParams) (*V2CoreEventDestination, error) {
	if params == nil {
		params = &V2CoreEventDestinationEnableParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/event_destinations/%s/enable", id)
	eventdestination := &V2CoreEventDestination{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, eventdestination)
	return eventdestination, err
}

// Send a `ping` event to an event destination.
func (c v2CoreEventDestinationService) Ping(ctx context.Context, id string, params *V2CoreEventDestinationPingParams) (V2CoreEvent, error) {
	if params == nil {
		params = &V2CoreEventDestinationPingParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/event_destinations/%s/ping", id)
	raw := &V2CoreRawEvent{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, raw)
	if err != nil {
		return nil, err
	}
	return ConvertRawEvent(raw, c.B, c.apiKey())
}

// Lists all event destinations.
func (c v2CoreEventDestinationService) List(ctx context.Context, listParams *V2CoreEventDestinationListParams) *V2List[*V2CoreEventDestination] {
	if listParams == nil {
		listParams = &V2CoreEventDestinationListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/core/event_destinations", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2CoreEventDestination], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2CoreEventDestination]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	})
}
