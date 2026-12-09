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

// v2CoreAccountsMergeService is used to invoke merge related APIs.
type v2CoreAccountsMergeService struct {
	B   Backend
	Key string
}

// Submits a request to merge a source resource onto a target Account. The merge runs asynchronously.
// To resubmit a failed merge, call this endpoint again with the same source and target.
// Returns the Account Merge object, not the merged Account. The response includes any merge errors
// Stripe found during submission. If the merge is `pending`, later validation can add errors to the object.
func (c v2CoreAccountsMergeService) Create(ctx context.Context, params *V2CoreAccountsMergeCreateParams) (*V2CoreAccountMerge, error) {
	if params == nil {
		params = &V2CoreAccountsMergeCreateParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/merges", StringValue(params.AccountID))
	accountmerge := &V2CoreAccountMerge{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, accountmerge)
	return accountmerge, err
}

// Retrieves an Account Merge associated with an Account.
// Returns the Account Merge object with its current status and any recorded errors.
// Retrieving the merge doesn't recompute its errors.
func (c v2CoreAccountsMergeService) Retrieve(ctx context.Context, id string, params *V2CoreAccountsMergeRetrieveParams) (*V2CoreAccountMerge, error) {
	if params == nil {
		params = &V2CoreAccountsMergeRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/merges/%s", StringValue(params.AccountID), id)
	accountmerge := &V2CoreAccountMerge{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, accountmerge)
	return accountmerge, err
}
