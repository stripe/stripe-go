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

// v1BillingFeedbackOptionService is used to invoke /v1/billing/feedback_options APIs.
type v1BillingFeedbackOptionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1BillingFeedbackOptionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1BillingFeedbackOptionService{...}")
}

func (c v1BillingFeedbackOptionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a new feedback option.
func (c v1BillingFeedbackOptionService) Create(ctx context.Context, params *BillingFeedbackOptionCreateParams) (*BillingFeedbackOption, error) {
	if params == nil {
		params = &BillingFeedbackOptionCreateParams{}
	}
	params.Context = ctx
	feedbackoption := &BillingFeedbackOption{}
	err := c.B.Call(
		http.MethodPost, "/v1/billing/feedback_options", c.apiKey(), params, feedbackoption)
	return feedbackoption, err
}

// Retrieves a feedback option object given an ID.
func (c v1BillingFeedbackOptionService) Retrieve(ctx context.Context, id string, params *BillingFeedbackOptionRetrieveParams) (*BillingFeedbackOption, error) {
	if params == nil {
		params = &BillingFeedbackOptionRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/billing/feedback_options/%s", id)
	feedbackoption := &BillingFeedbackOption{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, feedbackoption)
	return feedbackoption, err
}

// Updates the description of an existing feedback option.
func (c v1BillingFeedbackOptionService) Update(ctx context.Context, id string, params *BillingFeedbackOptionUpdateParams) (*BillingFeedbackOption, error) {
	if params == nil {
		params = &BillingFeedbackOptionUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/billing/feedback_options/%s", id)
	feedbackoption := &BillingFeedbackOption{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, feedbackoption)
	return feedbackoption, err
}

// Deactivates a feedback option. Deactivated feedback options cannot be used in portal configurations.
func (c v1BillingFeedbackOptionService) Deactivate(ctx context.Context, id string, params *BillingFeedbackOptionDeactivateParams) (*BillingFeedbackOption, error) {
	if params == nil {
		params = &BillingFeedbackOptionDeactivateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/billing/feedback_options/%s/deactivate", id)
	feedbackoption := &BillingFeedbackOption{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, feedbackoption)
	return feedbackoption, err
}

// Returns a list of your feedback options.
func (c v1BillingFeedbackOptionService) List(ctx context.Context, listParams *BillingFeedbackOptionListParams) *V1List[*BillingFeedbackOption] {
	if listParams == nil {
		listParams = &BillingFeedbackOptionListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*BillingFeedbackOption], error) {
		list := &v1Page[*BillingFeedbackOption]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/billing/feedback_options", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
