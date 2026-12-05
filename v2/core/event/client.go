//
//
// File generated from our OpenAPI spec
//
//

// Package event provides the event related APIs
package event

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke event related APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B stripe.Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c Client) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "event.Client{...}")
}

func (c Client) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return stripe.StringValue(c.key)
}

// NewClient creates a service client with the given API key and backends.
func NewClient(key string, backendAPI stripe.Backend) *Client {
	return &Client{B: backendAPI, key: &key}
}

// Retrieves the details of an event if it was created in the last 30 days. Supply the unique
// identifier of the event, which might have been delivered to your event destination.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2CoreEventParams) (stripe.V2CoreEvent, error) {
	path := stripe.FormatURLPath("/v2/core/events/%s", id)
	raw := &stripe.V2CoreRawEvent{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, raw)
	if err != nil {
		return nil, err
	}
	return stripe.ConvertRawEvent(raw, c.B, c.apiKey())
}

// List events, going back up to 30 days.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2CoreEventListParams) stripe.Seq2[stripe.V2CoreEvent, error] {
	return stripe.NewV2List("/v2/core/events", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[stripe.V2CoreEvent], error) {
		raw := &stripe.V2Page[stripe.V2CoreRawEvent]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, raw)
		page := &stripe.V2Page[stripe.V2CoreEvent]{}
		page.LastResponse = raw.LastResponse
		page.NextPageURL = raw.NextPageURL
		page.Data = make([]stripe.V2CoreEvent, len(raw.Data))
		for i := range raw.Data {
			page.Data[i], err = stripe.ConvertRawEvent(&raw.Data[i], c.B, c.apiKey())
			if err != nil {
				return nil, err
			}
		}
		return page, err
	}).All(listParams.Context)
}
