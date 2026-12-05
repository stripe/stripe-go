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

// v1PaymentAttemptRecordService is used to invoke /v1/payment_attempt_records APIs.
type v1PaymentAttemptRecordService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1PaymentAttemptRecordService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1PaymentAttemptRecordService{...}")
}

func (c v1PaymentAttemptRecordService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves a Payment Attempt Record with the given ID
func (c v1PaymentAttemptRecordService) Retrieve(ctx context.Context, id string, params *PaymentAttemptRecordRetrieveParams) (*PaymentAttemptRecord, error) {
	if params == nil {
		params = &PaymentAttemptRecordRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/payment_attempt_records/%s", id)
	paymentattemptrecord := &PaymentAttemptRecord{}
	err := c.B.Call(
		http.MethodGet, path, c.apiKey(), params, paymentattemptrecord)
	return paymentattemptrecord, err
}

// List all the Payment Attempt Records attached to the specified Payment Record.
func (c v1PaymentAttemptRecordService) List(ctx context.Context, listParams *PaymentAttemptRecordListParams) *V1List[*PaymentAttemptRecord] {
	if listParams == nil {
		listParams = &PaymentAttemptRecordListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*PaymentAttemptRecord], error) {
		list := &v1Page[*PaymentAttemptRecord]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/payment_attempt_records", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
