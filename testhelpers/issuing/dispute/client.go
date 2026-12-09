//
//
// File generated from our OpenAPI spec
//
//

// Package dispute provides the /v1/issuing/disputes APIs
package dispute

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke /v1/issuing/disputes APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Test helper: closes an Issuing dispute in a sandbox as won or lost.
func Close(id string, params *stripe.TestHelpersIssuingDisputeCloseParams) (*stripe.IssuingDispute, error) {
	return getC().Close(id, params)
}

// Test helper: closes an Issuing dispute in a sandbox as won or lost.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Close(id string, params *stripe.TestHelpersIssuingDisputeCloseParams) (*stripe.IssuingDispute, error) {
	path := stripe.FormatURLPath("/v1/test_helpers/issuing/disputes/%s/close", id)
	dispute := &stripe.IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}

// Test helper: overrides the grant_deadline and revocable_after timestamps on an Issuing dispute's provisional credit in a sandbox, allowing tests to simulate timer-driven status transitions without waiting for real regulatory deadlines to pass.
func ProvisionalCredit(id string, params *stripe.TestHelpersIssuingDisputeProvisionalCreditParams) (*stripe.IssuingDispute, error) {
	return getC().ProvisionalCredit(id, params)
}

// Test helper: overrides the grant_deadline and revocable_after timestamps on an Issuing dispute's provisional credit in a sandbox, allowing tests to simulate timer-driven status transitions without waiting for real regulatory deadlines to pass.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) ProvisionalCredit(id string, params *stripe.TestHelpersIssuingDisputeProvisionalCreditParams) (*stripe.IssuingDispute, error) {
	path := stripe.FormatURLPath(
		"/v1/test_helpers/issuing/disputes/%s/provisional_credit", id)
	dispute := &stripe.IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}

// Test helper: populates network_lifecycle.dispute_response on a Visa Issuing Dispute in a sandbox using placeholder file tokens. Only supported for Visa disputes.
func SimulateNetworkLifecycleDisputeResponse(id string, params *stripe.TestHelpersIssuingDisputeSimulateNetworkLifecycleDisputeResponseParams) (*stripe.IssuingDispute, error) {
	return getC().SimulateNetworkLifecycleDisputeResponse(id, params)
}

// Test helper: populates network_lifecycle.dispute_response on a Visa Issuing Dispute in a sandbox using placeholder file tokens. Only supported for Visa disputes.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) SimulateNetworkLifecycleDisputeResponse(id string, params *stripe.TestHelpersIssuingDisputeSimulateNetworkLifecycleDisputeResponseParams) (*stripe.IssuingDispute, error) {
	path := stripe.FormatURLPath(
		"/v1/test_helpers/issuing/disputes/%s/simulate_network_lifecycle_dispute_response", id)
	dispute := &stripe.IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}

// Test helper: populates network_lifecycle.pre_arbitration_response on a Visa Issuing Dispute in a sandbox using placeholder file tokens. Only supported for Visa disputes in the collaboration flow.
func SimulateNetworkLifecyclePreArbitrationResponse(id string, params *stripe.TestHelpersIssuingDisputeSimulateNetworkLifecyclePreArbitrationResponseParams) (*stripe.IssuingDispute, error) {
	return getC().SimulateNetworkLifecyclePreArbitrationResponse(id, params)
}

// Test helper: populates network_lifecycle.pre_arbitration_response on a Visa Issuing Dispute in a sandbox using placeholder file tokens. Only supported for Visa disputes in the collaboration flow.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) SimulateNetworkLifecyclePreArbitrationResponse(id string, params *stripe.TestHelpersIssuingDisputeSimulateNetworkLifecyclePreArbitrationResponseParams) (*stripe.IssuingDispute, error) {
	path := stripe.FormatURLPath(
		"/v1/test_helpers/issuing/disputes/%s/simulate_network_lifecycle_pre_arbitration_response", id)
	dispute := &stripe.IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}

// Test helper: populates network_lifecycle.pre_arbitration_submission on a Visa Issuing Dispute in a sandbox using placeholder file tokens. Only supported for Visa disputes.
func SimulateNetworkLifecyclePreArbitrationSubmission(id string, params *stripe.TestHelpersIssuingDisputeSimulateNetworkLifecyclePreArbitrationSubmissionParams) (*stripe.IssuingDispute, error) {
	return getC().SimulateNetworkLifecyclePreArbitrationSubmission(id, params)
}

// Test helper: populates network_lifecycle.pre_arbitration_submission on a Visa Issuing Dispute in a sandbox using placeholder file tokens. Only supported for Visa disputes.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) SimulateNetworkLifecyclePreArbitrationSubmission(id string, params *stripe.TestHelpersIssuingDisputeSimulateNetworkLifecyclePreArbitrationSubmissionParams) (*stripe.IssuingDispute, error) {
	path := stripe.FormatURLPath(
		"/v1/test_helpers/issuing/disputes/%s/simulate_network_lifecycle_pre_arbitration_submission", id)
	dispute := &stripe.IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}

func getC() Client {
	return Client{stripe.GetBackend(stripe.APIBackend), stripe.Key}
}
