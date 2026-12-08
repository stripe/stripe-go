//
//
// File generated from our OpenAPI spec
//
//

// Package pricingexperiment provides the /v1/pricing_experiments APIs
package pricingexperiment

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke /v1/pricing_experiments APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Retrieves a pricing experiment, including its status, end time, and variants.
func Get(id string, params *stripe.PricingExperimentParams) (*stripe.PricingExperiment, error) {
	return getC().Get(id, params)
}

// Retrieves a pricing experiment, including its status, end time, and variants.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.PricingExperimentParams) (*stripe.PricingExperiment, error) {
	path := stripe.FormatURLPath("/v1/pricing_experiments/%s", id)
	pricingexperiment := &stripe.PricingExperiment{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, pricingexperiment)
	return pricingexperiment, err
}

// Resolves a visitor's assignment for a pricing experiment and returns the Price to show. The first qualified
// resolution records the visitor's exposure, and repeat calls with the same visitor return the same assignment
// until the experiment ends.
func Resolve(id string, params *stripe.PricingExperimentResolveParams) (*stripe.PricingExperimentAssignment, error) {
	return getC().Resolve(id, params)
}

// Resolves a visitor's assignment for a pricing experiment and returns the Price to show. The first qualified
// resolution records the visitor's exposure, and repeat calls with the same visitor return the same assignment
// until the experiment ends.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Resolve(id string, params *stripe.PricingExperimentResolveParams) (*stripe.PricingExperimentAssignment, error) {
	path := stripe.FormatURLPath("/v1/pricing_experiments/%s/resolve", id)
	pricingexperimentassignment := &stripe.PricingExperimentAssignment{}
	err := c.B.Call(
		http.MethodPost, path, c.Key, params, pricingexperimentassignment)
	return pricingexperimentassignment, err
}

func getC() Client {
	return Client{stripe.GetBackend(stripe.APIBackend), stripe.Key}
}
