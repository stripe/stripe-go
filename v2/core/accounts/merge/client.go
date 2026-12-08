//
//
// File generated from our OpenAPI spec
//
//

// Package merge provides the merge related APIs
package merge

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke merge related APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Submits a request to merge a source resource onto a target Account. The merge runs asynchronously.
// To resubmit a failed merge, call this endpoint again with the same source and target.
// Returns the Account Merge object, not the merged Account. The response includes any merge errors
// Stripe found during submission. If the merge is `pending`, later validation can add errors to the object.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2CoreAccountsMergeParams) (*stripe.V2CoreAccountMerge, error) {
	path := stripe.FormatURLPath(
		"/v2/core/accounts/%s/merges", stripe.StringValue(params.AccountID))
	accountmerge := &stripe.V2CoreAccountMerge{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, accountmerge)
	return accountmerge, err
}

// Retrieves an Account Merge associated with an Account.
// Returns the Account Merge object with its current status and any recorded errors.
// Retrieving the merge doesn't recompute its errors.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2CoreAccountsMergeParams) (*stripe.V2CoreAccountMerge, error) {
	path := stripe.FormatURLPath(
		"/v2/core/accounts/%s/merges/%s", stripe.StringValue(params.AccountID), id)
	accountmerge := &stripe.V2CoreAccountMerge{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, accountmerge)
	return accountmerge, err
}
