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

// v1CheckoutSessionService is used to invoke /v1/checkout/sessions APIs.
type v1CheckoutSessionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1CheckoutSessionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1CheckoutSessionService{...}")
}

func (c v1CheckoutSessionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a Checkout Session object.
//
// Validate requests on your server and protect your application's Session-creation endpoint with access controls and limits on repeated creation. See [Protect your Session-creation endpoint](https://docs.stripe.com/payments/accept-a-payment?payment-ui=elements&api-integration=checkout#protect-session-creation).
func (c v1CheckoutSessionService) Create(ctx context.Context, params *CheckoutSessionCreateParams) (*CheckoutSession, error) {
	if params == nil {
		params = &CheckoutSessionCreateParams{}
	}
	params.Context = ctx
	session := &CheckoutSession{}
	err := c.B.Call(
		http.MethodPost, "/v1/checkout/sessions", c.apiKey(), params, session)
	return session, err
}

// Retrieves a Checkout Session object.
func (c v1CheckoutSessionService) Retrieve(ctx context.Context, id string, params *CheckoutSessionRetrieveParams) (*CheckoutSession, error) {
	if params == nil {
		params = &CheckoutSessionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/checkout/sessions/%s", id)
	session := &CheckoutSession{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, session)
	return session, err
}

// Updates a Checkout Session object.
//
// Related guide: [Dynamically update a Checkout Session](https://docs.stripe.com/payments/advanced/dynamic-updates)
func (c v1CheckoutSessionService) Update(ctx context.Context, id string, params *CheckoutSessionUpdateParams) (*CheckoutSession, error) {
	if params == nil {
		params = &CheckoutSessionUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/checkout/sessions/%s", id)
	session := &CheckoutSession{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, session)
	return session, err
}

// A Checkout Session can be expired when it is in one of these statuses: open
//
// After it expires, a customer can't complete a Checkout Session and customers loading the Checkout Session see a message saying the Checkout Session is expired.
func (c v1CheckoutSessionService) Expire(ctx context.Context, id string, params *CheckoutSessionExpireParams) (*CheckoutSession, error) {
	if params == nil {
		params = &CheckoutSessionExpireParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/checkout/sessions/%s/expire", id)
	session := &CheckoutSession{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, session)
	return session, err
}

// Returns a list of Checkout Sessions.
func (c v1CheckoutSessionService) List(ctx context.Context, listParams *CheckoutSessionListParams) *V1List[*CheckoutSession] {
	if listParams == nil {
		listParams = &CheckoutSessionListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*CheckoutSession], error) {
		list := &v1Page[*CheckoutSession]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/checkout/sessions", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}

// When retrieving a Checkout Session, there is an includable line_items property containing the first handful of those items. There is also a URL where you can retrieve the full (paginated) list of line items.
func (c v1CheckoutSessionService) ListLineItems(ctx context.Context, listParams *CheckoutSessionListLineItemsParams) *V1List[*LineItem] {
	if listParams == nil {
		listParams = &CheckoutSessionListLineItemsParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v1/checkout/sessions/%s/line_items", StringValue(listParams.Session))
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*LineItem], error) {
		list := &v1Page[*LineItem]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
