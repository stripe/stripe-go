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

// v2MoneyManagementOutboundPaymentService is used to invoke outboundpayment related APIs.
type v2MoneyManagementOutboundPaymentService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2MoneyManagementOutboundPaymentService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2MoneyManagementOutboundPaymentService{...}")
}

func (c v2MoneyManagementOutboundPaymentService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates an OutboundPayment.
func (c v2MoneyManagementOutboundPaymentService) Create(ctx context.Context, params *V2MoneyManagementOutboundPaymentCreateParams) (*V2MoneyManagementOutboundPayment, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundPaymentCreateParams{}
	}
	params.Context = ctx
	outboundpayment := &V2MoneyManagementOutboundPayment{}
	err := c.B.Call(
		http.MethodPost, "/v2/money_management/outbound_payments", c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Retrieves the details of an existing OutboundPayment by passing the unique OutboundPayment ID from either the OutboundPayment create or list response.
func (c v2MoneyManagementOutboundPaymentService) Retrieve(ctx context.Context, id string, params *V2MoneyManagementOutboundPaymentRetrieveParams) (*V2MoneyManagementOutboundPayment, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundPaymentRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/money_management/outbound_payments/%s", id)
	outboundpayment := &V2MoneyManagementOutboundPayment{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Cancels an OutboundPayment. Only processing OutboundPayments can be canceled.
func (c v2MoneyManagementOutboundPaymentService) Cancel(ctx context.Context, id string, params *V2MoneyManagementOutboundPaymentCancelParams) (*V2MoneyManagementOutboundPayment, error) {
	if params == nil {
		params = &V2MoneyManagementOutboundPaymentCancelParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/money_management/outbound_payments/%s/cancel", id)
	outboundpayment := &V2MoneyManagementOutboundPayment{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, outboundpayment)
	return outboundpayment, err
}

// Returns a list of OutboundPayments that match the provided filters.
func (c v2MoneyManagementOutboundPaymentService) List(ctx context.Context, listParams *V2MoneyManagementOutboundPaymentListParams) *V2List[*V2MoneyManagementOutboundPayment] {
	if listParams == nil {
		listParams = &V2MoneyManagementOutboundPaymentListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/money_management/outbound_payments", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2MoneyManagementOutboundPayment], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2MoneyManagementOutboundPayment]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	})
}
