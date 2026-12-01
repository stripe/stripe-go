package stripe

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// V2CoreEventNotification represents the json that's delivered from an Event Destination.
// Use it to check basic information about an event.
// If you want more details, use the `FetchEvent()` instance method
// to fetch the full Event object.
type V2CoreEventNotification struct {
	// Unique identifier for the event
	ID string `json:"id"`
	// The string "event"
	Object string `json:"object"`
	// The type of the event
	Type string `json:"type"`
	// Livemode indicates if the event is from a production(true) or test(false) account
	Livemode bool `json:"livemode"`
	// Time at which the event was created
	Created time.Time `json:"created"`
	// [Optional] Authentication context needed to fetch the event or related object
	Context *Context `json:"context"`
	// [Optional] Reason for the event
	Reason *V2CoreEventReason `json:"reason"`

	client *Client
}

func (n *V2CoreEventNotification) GetEventNotification() *V2CoreEventNotification {
	return n
}

// Format implements [fmt.Formatter] so that printing the notification doesn't
// write out its client's API key.
func (n V2CoreEventNotification) Format(f fmt.State, verb rune) {
	type notification V2CoreEventNotification
	p := notification(n)
	p.client = nil
	_, _ = fmt.Fprintf(f, fmt.FormatString(f, verb), p)
}

// withoutDefaultStripeContext returns a client like c whose backends send no
// default Stripe-Context. A notification without a context is for the platform
// itself, and its fetch helpers only set a per-request context when there is
// one, so they would otherwise send the client's default context instead. The
// backends are copied rather than rebuilt from their config so that the HTTP
// client, telemetry and any backends set directly on [Backends] are kept.
func (c Client) withoutDefaultStripeContext() Client {
	if c.backends == nil {
		return c
	}
	api, apiChanged := withoutStripeContext(c.backends.API)
	connect, connectChanged := withoutStripeContext(c.backends.Connect)
	uploads, uploadsChanged := withoutStripeContext(c.backends.Uploads)
	meterEvents, meterEventsChanged := withoutStripeContext(c.backends.MeterEvents)
	configChanged := c.backends.config != nil && c.backends.config.StripeContext != nil
	if !apiChanged && !connectChanged && !uploadsChanged && !meterEventsChanged && !configChanged {
		return c
	}

	backends := &Backends{API: api, Connect: connect, Uploads: uploads, MeterEvents: meterEvents}
	if c.backends.config != nil {
		config := *c.backends.config
		config.StripeContext = nil
		backends.config = &config
	}
	return *NewClient(*c.key, WithBackends(backends))
}

// withoutStripeContext returns b, or a copy of it without a default
// Stripe-Context and true if it had one. Backends that aren't the SDK's own
// have no default context to remove.
func withoutStripeContext(b Backend) (Backend, bool) {
	switch backend := b.(type) {
	case *BackendImplementation:
		if backend.StripeContext == nil {
			return b, false
		}
		copied := *backend
		copied.StripeContext = nil
		return &copied, true
	case *UsageBackend:
		inner, changed := withoutStripeContext(backend.B)
		if !changed {
			return b, false
		}
		return &UsageBackend{B: inner, Usage: backend.Usage}, true
	default:
		return b, false
	}
}

func (n *V2CoreEventNotification) fetchEvent(ctx context.Context) (V2CoreEvent, error) {
	// TODO: usage?
	params := &V2CoreEventRetrieveParams{}
	params.SetStripeContextFrom(n.Context)
	params.Headers = make(http.Header)
	params.Headers.Set("Stripe-Request-Trigger", fmt.Sprintf("event=%s", n.ID))

	return n.client.V2CoreEvents.Retrieve(ctx, n.ID, params)
}

// interface to return from ParseEventNotification
// this is how go's unions basically work?
type EventNotificationContainer interface {
	GetEventNotification() *V2CoreEventNotification
}

type V2CoreEventRelatedObject struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

type V2CoreEventRelatedSingletonObject struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type UnknownEventNotification struct {
	V2CoreEventNotification

	// [Optional] Object containing the reference to API resource relevant to the event
	RelatedObject *V2CoreEventRelatedObject `json:"related_object"`
}

// Format implements [fmt.Formatter] so that printing the notification doesn't
// write out its client's API key. The base notification's Format is promoted
// to this type, so this prints the related object next to a method-less copy of
// the base instead; the promoted Format would leave RelatedObject out.
func (n UnknownEventNotification) Format(f fmt.State, verb rune) {
	type base V2CoreEventNotification
	type notification struct {
		V2CoreEventNotification base
		RelatedObject           *V2CoreEventRelatedObject
	}
	b := base(n.V2CoreEventNotification)
	b.client = nil
	_, _ = fmt.Fprintf(f, fmt.FormatString(f, verb), notification{V2CoreEventNotification: b, RelatedObject: n.RelatedObject})
}

func (n *UnknownEventNotification) FetchEvent(ctx context.Context) (V2CoreEvent, error) {
	return n.fetchEvent(ctx)
}

// FetchRelatedObject tries to fetch the related object, if one exists. Returns nil if the struct doesn't have a RelatedObject property
func (n *UnknownEventNotification) FetchRelatedObject(ctx context.Context) (*APIResource, error) {
	if n.RelatedObject == nil {
		return nil, nil
	}

	// TODO: usage?
	obj := &APIResource{}
	params := &eventNotificationParams{Params: Params{Context: ctx}}
	params.SetStripeContextFrom(n.Context)
	params.Headers = make(http.Header)
	params.Headers.Set("Stripe-Request-Trigger", fmt.Sprintf("event=%s", n.ID))

	err := n.client.backends.API.Call(http.MethodGet, n.RelatedObject.URL, *n.client.key, params, obj)
	return obj, err
}
