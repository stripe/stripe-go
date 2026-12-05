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

// v1PlanService is used to invoke /v1/plans APIs.
type v1PlanService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1PlanService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1PlanService{...}")
}

func (c v1PlanService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// You can now model subscriptions more flexibly using the [Prices API](https://docs.stripe.com/api#prices). It replaces the Plans API and is backwards compatible to simplify your migration.
func (c v1PlanService) Create(ctx context.Context, params *PlanCreateParams) (*Plan, error) {
	if params == nil {
		params = &PlanCreateParams{}
	}
	params.Context = ctx
	plan := &Plan{}
	err := c.B.Call(http.MethodPost, "/v1/plans", c.apiKey(), params, plan)
	return plan, err
}

// Retrieves the plan with the given ID.
func (c v1PlanService) Retrieve(ctx context.Context, id string, params *PlanRetrieveParams) (*Plan, error) {
	if params == nil {
		params = &PlanRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/plans/%s", id)
	plan := &Plan{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, plan)
	return plan, err
}

// Updates the specified plan by setting the values of the parameters passed. Any parameters not provided are left unchanged. By design, you cannot change a plan's ID, amount, currency, or billing cycle.
func (c v1PlanService) Update(ctx context.Context, id string, params *PlanUpdateParams) (*Plan, error) {
	if params == nil {
		params = &PlanUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/plans/%s", id)
	plan := &Plan{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, plan)
	return plan, err
}

// Deleting plans means new subscribers can't be added. Existing subscribers aren't affected.
func (c v1PlanService) Delete(ctx context.Context, id string, params *PlanDeleteParams) (*Plan, error) {
	if params == nil {
		params = &PlanDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/plans/%s", id)
	plan := &Plan{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, plan)
	return plan, err
}

// Returns a list of your plans.
func (c v1PlanService) List(ctx context.Context, listParams *PlanListParams) *V1List[*Plan] {
	if listParams == nil {
		listParams = &PlanListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*Plan], error) {
		list := &v1Page[*Plan]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/plans", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
