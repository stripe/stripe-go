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

// v1InvoicePaymentService is used to invoke /v1/invoice_payments APIs.
type v1InvoicePaymentService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1InvoicePaymentService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1InvoicePaymentService{...}")
}

func (c v1InvoicePaymentService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the invoice payment with the given ID.
func (c v1InvoicePaymentService) Retrieve(ctx context.Context, id string, params *InvoicePaymentRetrieveParams) (*InvoicePayment, error) {
	if params == nil {
		params = &InvoicePaymentRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/invoice_payments/%s", id)
	invoicepayment := &InvoicePayment{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, invoicepayment)
	return invoicepayment, err
}

// When retrieving an invoice, there is an includable payments property containing the first handful of those items. There is also a URL where you can retrieve the full (paginated) list of payments.
func (c v1InvoicePaymentService) List(ctx context.Context, listParams *InvoicePaymentListParams) *V1List[*InvoicePayment] {
	if listParams == nil {
		listParams = &InvoicePaymentListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*InvoicePayment], error) {
		list := &v1Page[*InvoicePayment]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/invoice_payments", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
