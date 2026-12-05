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

// v1TreasuryOutboundPaymentService is used to invoke /v1/treasury/outbound_payments APIs.
type v1TreasuryOutboundPaymentService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TreasuryOutboundPaymentService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TreasuryOutboundPaymentService{...}")
}

func (c v1TreasuryOutboundPaymentService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates an OutboundPayment.
func (c v1TreasuryOutboundPaymentService) Create(ctx context.Context, params *TreasuryOutboundPaymentCreateParams) (*TreasuryOutboundPayment, error) {
	if params == nil {
		params = &TreasuryOutboundPaymentCreateParams{}
	}
	params.Context = ctx
	outboundpayment := &TreasuryOutboundPayment{}
	err := c.B.Call(
		http.MethodPost, "/v1/treasury/outbound_payments", c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Retrieves the details of an existing OutboundPayment by passing the unique OutboundPayment ID from either the OutboundPayment creation request or OutboundPayment list.
func (c v1TreasuryOutboundPaymentService) Retrieve(ctx context.Context, id string, params *TreasuryOutboundPaymentRetrieveParams) (*TreasuryOutboundPayment, error) {
	if params == nil {
		params = &TreasuryOutboundPaymentRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/outbound_payments/%s", id)
	outboundpayment := &TreasuryOutboundPayment{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Cancel an OutboundPayment.
func (c v1TreasuryOutboundPaymentService) Cancel(ctx context.Context, id string, params *TreasuryOutboundPaymentCancelParams) (*TreasuryOutboundPayment, error) {
	if params == nil {
		params = &TreasuryOutboundPaymentCancelParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/treasury/outbound_payments/%s/cancel", id)
	outboundpayment := &TreasuryOutboundPayment{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Returns a list of OutboundPayments sent from the specified FinancialAccount.
func (c v1TreasuryOutboundPaymentService) List(ctx context.Context, listParams *TreasuryOutboundPaymentListParams) *V1List[*TreasuryOutboundPayment] {
	if listParams == nil {
		listParams = &TreasuryOutboundPaymentListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TreasuryOutboundPayment], error) {
		list := &v1Page[*TreasuryOutboundPayment]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/treasury/outbound_payments", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
