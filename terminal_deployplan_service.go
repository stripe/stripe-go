//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"net/http"

	"github.com/stripe/stripe-go/v87/form"
)

// v1TerminalDeployPlanService is used to invoke /v1/terminal/deploy_plans APIs.
type v1TerminalDeployPlanService struct {
	B   Backend
	Key string
}

// Creates a new DeployPlan object.
func (c v1TerminalDeployPlanService) Create(ctx context.Context, params *TerminalDeployPlanCreateParams) (*TerminalDeployPlan, error) {
	if params == nil {
		params = &TerminalDeployPlanCreateParams{}
	}
	params.Context = ctx
	deployplan := &TerminalDeployPlan{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/deploy_plans", c.Key, params, deployplan)
	return deployplan, err
}

// Retrieve a DeployPlan object.
func (c v1TerminalDeployPlanService) Retrieve(ctx context.Context, id string, params *TerminalDeployPlanRetrieveParams) (*TerminalDeployPlan, error) {
	if params == nil {
		params = &TerminalDeployPlanRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/deploy_plans/%s", id)
	deployplan := &TerminalDeployPlan{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, deployplan)
	return deployplan, err
}

// Moving DeployPlan to activated state.
func (c v1TerminalDeployPlanService) Activate(ctx context.Context, id string, params *TerminalDeployPlanActivateParams) (*TerminalDeployPlan, error) {
	if params == nil {
		params = &TerminalDeployPlanActivateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/deploy_plans/%s/activate", id)
	deployplan := &TerminalDeployPlan{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deployplan)
	return deployplan, err
}

// Advancing progress DeployPlan object to next rollout stage.
func (c v1TerminalDeployPlanService) Advance(ctx context.Context, id string, params *TerminalDeployPlanAdvanceParams) (*TerminalDeployPlan, error) {
	if params == nil {
		params = &TerminalDeployPlanAdvanceParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/deploy_plans/%s/advance", id)
	deployplan := &TerminalDeployPlan{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deployplan)
	return deployplan, err
}

// Moving DeployPlan to paused state.
func (c v1TerminalDeployPlanService) Pause(ctx context.Context, id string, params *TerminalDeployPlanPauseParams) (*TerminalDeployPlan, error) {
	if params == nil {
		params = &TerminalDeployPlanPauseParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/terminal/deploy_plans/%s/pause", id)
	deployplan := &TerminalDeployPlan{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deployplan)
	return deployplan, err
}

// Returns a list of DeployPlan objects.
func (c v1TerminalDeployPlanService) List(ctx context.Context, listParams *TerminalDeployPlanListParams) *V1List[*TerminalDeployPlan] {
	if listParams == nil {
		listParams = &TerminalDeployPlanListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TerminalDeployPlan], error) {
		list := &v1Page[*TerminalDeployPlan]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/terminal/deploy_plans", c.Key, []byte(b.Encode()), p, list)
		return list, err
	})
}
