//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"net/http"
)

// v1PricingExperimentService is used to invoke /v1/pricing_experiments APIs.
type v1PricingExperimentService struct {
	B   Backend
	Key string
}

// Retrieves a pricing experiment, including its status, end time, and variants.
func (c v1PricingExperimentService) Retrieve(ctx context.Context, id string, params *PricingExperimentRetrieveParams) (*PricingExperiment, error) {
	if params == nil {
		params = &PricingExperimentRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/pricing_experiments/%s", id)
	pricingexperiment := &PricingExperiment{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, pricingexperiment)
	return pricingexperiment, err
}

// Resolves a visitor's assignment for a pricing experiment and returns the Price to show. The first qualified
// resolution records the visitor's exposure, and repeat calls with the same visitor return the same assignment
// until the experiment ends.
func (c v1PricingExperimentService) Resolve(ctx context.Context, id string, params *PricingExperimentResolveParams) (*PricingExperimentAssignment, error) {
	if params == nil {
		params = &PricingExperimentResolveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/pricing_experiments/%s/resolve", id)
	pricingexperimentassignment := &PricingExperimentAssignment{}
	err := c.B.Call(
		http.MethodPost, path, c.Key, params, pricingexperimentassignment)
	return pricingexperimentassignment, err
}
