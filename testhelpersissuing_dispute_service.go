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

// v1TestHelpersIssuingDisputeService is used to invoke /v1/issuing/disputes APIs.
type v1TestHelpersIssuingDisputeService struct {
	B   Backend
	Key string
}

// Test helper: closes an Issuing dispute in a sandbox as won or lost.
func (c v1TestHelpersIssuingDisputeService) Close(ctx context.Context, id string, params *TestHelpersIssuingDisputeCloseParams) (*IssuingDispute, error) {
	if params == nil {
		params = &TestHelpersIssuingDisputeCloseParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/test_helpers/issuing/disputes/%s/close", id)
	dispute := &IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}

// Test helper: overrides the grant_deadline and revocable_after timestamps on an Issuing dispute's provisional credit in a sandbox, allowing tests to simulate timer-driven status transitions without waiting for real regulatory deadlines to pass.
func (c v1TestHelpersIssuingDisputeService) ProvisionalCredit(ctx context.Context, id string, params *TestHelpersIssuingDisputeProvisionalCreditParams) (*IssuingDispute, error) {
	if params == nil {
		params = &TestHelpersIssuingDisputeProvisionalCreditParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/test_helpers/issuing/disputes/%s/provisional_credit", id)
	dispute := &IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}

// Test helper: populates network_lifecycle.dispute_response on a Visa Issuing Dispute in a sandbox using placeholder file tokens. Only supported for Visa disputes.
func (c v1TestHelpersIssuingDisputeService) SimulateNetworkLifecycleDisputeResponse(ctx context.Context, id string, params *TestHelpersIssuingDisputeSimulateNetworkLifecycleDisputeResponseParams) (*IssuingDispute, error) {
	if params == nil {
		params = &TestHelpersIssuingDisputeSimulateNetworkLifecycleDisputeResponseParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/test_helpers/issuing/disputes/%s/simulate_network_lifecycle_dispute_response", id)
	dispute := &IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}

// Test helper: populates network_lifecycle.pre_arbitration_response on a Visa Issuing Dispute in a sandbox using placeholder file tokens. Only supported for Visa disputes in the collaboration flow.
func (c v1TestHelpersIssuingDisputeService) SimulateNetworkLifecyclePreArbitrationResponse(ctx context.Context, id string, params *TestHelpersIssuingDisputeSimulateNetworkLifecyclePreArbitrationResponseParams) (*IssuingDispute, error) {
	if params == nil {
		params = &TestHelpersIssuingDisputeSimulateNetworkLifecyclePreArbitrationResponseParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/test_helpers/issuing/disputes/%s/simulate_network_lifecycle_pre_arbitration_response", id)
	dispute := &IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}

// Test helper: populates network_lifecycle.pre_arbitration_submission on a Visa Issuing Dispute in a sandbox using placeholder file tokens. Only supported for Visa disputes.
func (c v1TestHelpersIssuingDisputeService) SimulateNetworkLifecyclePreArbitrationSubmission(ctx context.Context, id string, params *TestHelpersIssuingDisputeSimulateNetworkLifecyclePreArbitrationSubmissionParams) (*IssuingDispute, error) {
	if params == nil {
		params = &TestHelpersIssuingDisputeSimulateNetworkLifecyclePreArbitrationSubmissionParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v1/test_helpers/issuing/disputes/%s/simulate_network_lifecycle_pre_arbitration_submission", id)
	dispute := &IssuingDispute{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, dispute)
	return dispute, err
}
