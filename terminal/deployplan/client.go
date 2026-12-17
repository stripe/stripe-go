//
//
// File generated from our OpenAPI spec
//
//

// Package deployplan provides the /v1/terminal/deploy_plans APIs
package deployplan

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/form"
)

// Client is used to invoke /v1/terminal/deploy_plans APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Creates a new DeployPlan object.
func New(params *stripe.TerminalDeployPlanParams) (*stripe.TerminalDeployPlan, error) {
	return getC().New(params)
}

// Creates a new DeployPlan object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.TerminalDeployPlanParams) (*stripe.TerminalDeployPlan, error) {
	deployplan := &stripe.TerminalDeployPlan{}
	err := c.B.Call(
		http.MethodPost, "/v1/terminal/deploy_plans", c.Key, params, deployplan)
	return deployplan, err
}

// Retrieve a DeployPlan object.
func Get(id string, params *stripe.TerminalDeployPlanParams) (*stripe.TerminalDeployPlan, error) {
	return getC().Get(id, params)
}

// Retrieve a DeployPlan object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.TerminalDeployPlanParams) (*stripe.TerminalDeployPlan, error) {
	path := stripe.FormatURLPath("/v1/terminal/deploy_plans/%s", id)
	deployplan := &stripe.TerminalDeployPlan{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, deployplan)
	return deployplan, err
}

// Moving DeployPlan to activated state.
func Activate(id string, params *stripe.TerminalDeployPlanActivateParams) (*stripe.TerminalDeployPlan, error) {
	return getC().Activate(id, params)
}

// Moving DeployPlan to activated state.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Activate(id string, params *stripe.TerminalDeployPlanActivateParams) (*stripe.TerminalDeployPlan, error) {
	path := stripe.FormatURLPath("/v1/terminal/deploy_plans/%s/activate", id)
	deployplan := &stripe.TerminalDeployPlan{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deployplan)
	return deployplan, err
}

// Advancing progress DeployPlan object to next rollout stage.
func Advance(id string, params *stripe.TerminalDeployPlanAdvanceParams) (*stripe.TerminalDeployPlan, error) {
	return getC().Advance(id, params)
}

// Advancing progress DeployPlan object to next rollout stage.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Advance(id string, params *stripe.TerminalDeployPlanAdvanceParams) (*stripe.TerminalDeployPlan, error) {
	path := stripe.FormatURLPath("/v1/terminal/deploy_plans/%s/advance", id)
	deployplan := &stripe.TerminalDeployPlan{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deployplan)
	return deployplan, err
}

// Moving DeployPlan to paused state.
func Pause(id string, params *stripe.TerminalDeployPlanPauseParams) (*stripe.TerminalDeployPlan, error) {
	return getC().Pause(id, params)
}

// Moving DeployPlan to paused state.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Pause(id string, params *stripe.TerminalDeployPlanPauseParams) (*stripe.TerminalDeployPlan, error) {
	path := stripe.FormatURLPath("/v1/terminal/deploy_plans/%s/pause", id)
	deployplan := &stripe.TerminalDeployPlan{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, deployplan)
	return deployplan, err
}

// Returns a list of DeployPlan objects.
func List(params *stripe.TerminalDeployPlanListParams) *Iter {
	return getC().List(params)
}

// Returns a list of DeployPlan objects.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) List(listParams *stripe.TerminalDeployPlanListParams) *Iter {
	return &Iter{
		Iter: stripe.GetIter(listParams, func(p *stripe.Params, b *form.Values) ([]interface{}, stripe.ListContainer, error) {
			list := &stripe.TerminalDeployPlanList{}
			err := c.B.CallRaw(http.MethodGet, "/v1/terminal/deploy_plans", c.Key, []byte(b.Encode()), p, list)

			ret := make([]interface{}, len(list.Data))
			for i, v := range list.Data {
				ret[i] = v
			}

			return ret, list, err
		}),
	}
}

// Iter is an iterator for terminal deploy plans.
type Iter struct {
	*stripe.Iter
}

// TerminalDeployPlan returns the terminal deploy plan which the iterator is currently pointing to.
func (i *Iter) TerminalDeployPlan() *stripe.TerminalDeployPlan {
	return i.Current().(*stripe.TerminalDeployPlan)
}

// TerminalDeployPlanList returns the current list object which the iterator is
// currently using. List objects will change as new API calls are made to
// continue pagination.
func (i *Iter) TerminalDeployPlanList() *stripe.TerminalDeployPlanList {
	return i.List().(*stripe.TerminalDeployPlanList)
}

func getC() Client {
	return Client{stripe.GetBackend(stripe.APIBackend), stripe.Key}
}
