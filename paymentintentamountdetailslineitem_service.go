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

// v1PaymentIntentAmountDetailsLineItemService is used to invoke /v1/payment_intents/{intent}/amount_details_line_items APIs.
type v1PaymentIntentAmountDetailsLineItemService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1PaymentIntentAmountDetailsLineItemService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1PaymentIntentAmountDetailsLineItemService{...}")
}

func (c v1PaymentIntentAmountDetailsLineItemService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Lists all LineItems of a given PaymentIntent.
func (c v1PaymentIntentAmountDetailsLineItemService) List(ctx context.Context, listParams *PaymentIntentAmountDetailsLineItemListParams) *V1List[*PaymentIntentAmountDetailsLineItem] {
	if listParams == nil {
		listParams = &PaymentIntentAmountDetailsLineItemListParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v1/payment_intents/%s/amount_details_line_items", StringValue(
			listParams.Intent))
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*PaymentIntentAmountDetailsLineItem], error) {
		list := &v1Page[*PaymentIntentAmountDetailsLineItem]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
