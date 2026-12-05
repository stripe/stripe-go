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

// v1PaymentLinkService is used to invoke /v1/payment_links APIs.
type v1PaymentLinkService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1PaymentLinkService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1PaymentLinkService{...}")
}

func (c v1PaymentLinkService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a payment link.
func (c v1PaymentLinkService) Create(ctx context.Context, params *PaymentLinkCreateParams) (*PaymentLink, error) {
	if params == nil {
		params = &PaymentLinkCreateParams{}
	}
	params.Context = ctx
	paymentlink := &PaymentLink{}
	err := c.B.Call(
		http.MethodPost, "/v1/payment_links", c.apiKey(), params, paymentlink)
	return paymentlink, err
}

// Retrieve a payment link.
func (c v1PaymentLinkService) Retrieve(ctx context.Context, id string, params *PaymentLinkRetrieveParams) (*PaymentLink, error) {
	if params == nil {
		params = &PaymentLinkRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/payment_links/%s", id)
	paymentlink := &PaymentLink{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, paymentlink)
	return paymentlink, err
}

// Updates a payment link.
func (c v1PaymentLinkService) Update(ctx context.Context, id string, params *PaymentLinkUpdateParams) (*PaymentLink, error) {
	if params == nil {
		params = &PaymentLinkUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/payment_links/%s", id)
	paymentlink := &PaymentLink{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, paymentlink)
	return paymentlink, err
}

// Returns a list of your payment links.
func (c v1PaymentLinkService) List(ctx context.Context, listParams *PaymentLinkListParams) *V1List[*PaymentLink] {
	if listParams == nil {
		listParams = &PaymentLinkListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*PaymentLink], error) {
		list := &v1Page[*PaymentLink]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/payment_links", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}

// When retrieving a payment link, there is an includable line_items property containing the first handful of those items. There is also a URL where you can retrieve the full (paginated) list of line items.
func (c v1PaymentLinkService) ListLineItems(ctx context.Context, listParams *PaymentLinkListLineItemsParams) *V1List[*LineItem] {
	if listParams == nil {
		listParams = &PaymentLinkListLineItemsParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v1/payment_links/%s/line_items", StringValue(listParams.PaymentLink))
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
