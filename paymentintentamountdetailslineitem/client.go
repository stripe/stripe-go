//
//
// File generated from our OpenAPI spec
//
//

// Package paymentintentamountdetailslineitem provides the /v1/payment_intents/{intent}/amount_details_line_items APIs
package paymentintentamountdetailslineitem

import (
	"fmt"
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /v1/payment_intents/{intent}/amount_details_line_items APIs.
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
	_, _ = fmt.Fprint(f, "paymentintentamountdetailslineitem.Client{...}")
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

// Lists all LineItems of a given PaymentIntent.
func List(params *stripe.PaymentIntentAmountDetailsLineItemListParams) *Iter {
	return getC().List(params)
}

// Lists all LineItems of a given PaymentIntent.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) List(listParams *stripe.PaymentIntentAmountDetailsLineItemListParams) *Iter {
	path := stripe.FormatURLPath(
		"/v1/payment_intents/%s/amount_details_line_items", stripe.StringValue(
			listParams.Intent))
	return &Iter{
		Iter: stripe.GetIter(listParams, func(p *stripe.Params, b *form.Values) ([]interface{}, stripe.ListContainer, error) {
			list := &stripe.PaymentIntentAmountDetailsLineItemList{}
			err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)

			ret := make([]interface{}, len(list.Data))
			for i, v := range list.Data {
				ret[i] = v
			}

			return ret, list, err
		}),
	}
}

// Iter is an iterator for payment intent amount details line items.
type Iter struct {
	*stripe.Iter
}

// PaymentIntentAmountDetailsLineItem returns the payment intent amount details line item which the iterator is currently pointing to.
func (i *Iter) PaymentIntentAmountDetailsLineItem() *stripe.PaymentIntentAmountDetailsLineItem {
	return i.Current().(*stripe.PaymentIntentAmountDetailsLineItem)
}

// PaymentIntentAmountDetailsLineItemList returns the current list object which the iterator is
// currently using. List objects will change as new API calls are made to
// continue pagination.
func (i *Iter) PaymentIntentAmountDetailsLineItemList() *stripe.PaymentIntentAmountDetailsLineItemList {
	return i.List().(*stripe.PaymentIntentAmountDetailsLineItemList)
}

func getC() *Client {
	return NewClient(stripe.Key, stripe.GetBackend(stripe.APIBackend))
}
