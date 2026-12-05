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

// v1EventService is used to invoke /v1/events APIs.
type v1EventService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1EventService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1EventService{...}")
}

func (c v1EventService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of an event if it was created in the last 30 days. Supply the unique identifier of the event, which you might have received in a webhook.
func (c v1EventService) Retrieve(ctx context.Context, id string, params *EventRetrieveParams) (*Event, error) {
	if params == nil {
		params = &EventRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/events/%s", id)
	event := &Event{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, event)
	return event, err
}

// List events, going back up to 30 days. Each event data is rendered according to Stripe API version at its creation time, specified in [event object api_version attribute (not according to your current Stripe API version or Stripe-Version header). The list includes only events for the account that makes the request. A platform's list doesn't include events from its connected accounts. To list a connected account's events, make the request <a href="https://docs.stripe.com/connect/authentication">as the connected account](https://docs.stripe.com/api/events/object) using the Stripe-Account header.
func (c v1EventService) List(ctx context.Context, listParams *EventListParams) *V1List[*Event] {
	if listParams == nil {
		listParams = &EventListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*Event], error) {
		list := &v1Page[*Event]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/events", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
