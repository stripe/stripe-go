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

// v2BillingContractService is used to invoke contract related APIs.
type v2BillingContractService struct {
	B   Backend
	Key string
}

// Creates a contract in `draft` status.
// A contract records what you agreed to sell a customer: which prices they pay, how much, and for how long. You
// describe the agreement with `terms`, and each term is one part of the deal. For example, a contract can have three
// terms: a `recurring_price` term that bills 50 seats of a monthly price for one year, a `scheduled_fee` term that
// bills a one-time setup fee, and a `pricing_override` term of type `multiply` that gives the customer 20% off for
// the first three months.
// A draft contract doesn't bill the customer. You can review it, change it, or delete it. When it's ready, activate
// it to start billing.
func (c v2BillingContractService) Create(ctx context.Context, params *V2BillingContractCreateParams) (*V2BillingContract, error) {
	if params == nil {
		params = &V2BillingContractCreateParams{}
	}
	params.Context = ctx
	contract := &V2BillingContract{}
	err := c.B.Call(
		http.MethodPost, "/v2/billing/contracts", c.Key, params, contract)
	return contract, err
}

// Retrieves a contract by its ID.
// By default, the response doesn't contain the contract's terms. To get them, pass `terms` in the `include`
// parameter.
func (c v2BillingContractService) Retrieve(ctx context.Context, id string, params *V2BillingContractRetrieveParams) (*V2BillingContract, error) {
	if params == nil {
		params = &V2BillingContractRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/billing/contracts/%s", id)
	contract := &V2BillingContract{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, contract)
	return contract, err
}

// Updates a `draft` or `active` contract.
// You can change the contract's details (such as `metadata` or `billing_settings`) and change its terms with
// `actions`. For example, you can add a recurring price term, change a seat quantity, or end a pricing override term
// early. Stripe applies all actions in one request together: if one action fails, Stripe applies none of them.
// Updating a term is more limited than adding one. You can change some attributes of a term but not others. For
// example, you can change the `quantity` of a `recurring_price` term, but not its `price`. For details, see
// `update_term`.
// Stripe prorates changes to an `active` contract. You can't update a contract that is `ended` or `canceled`.
func (c v2BillingContractService) Update(ctx context.Context, id string, params *V2BillingContractUpdateParams) (*V2BillingContract, error) {
	if params == nil {
		params = &V2BillingContractUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/billing/contracts/%s", id)
	contract := &V2BillingContract{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, contract)
	return contract, err
}

// Permanently deletes a contract. You can delete a contract only when its status is `draft`. You can't undo this.
// To stop billing an `active` contract, cancel it instead.
func (c v2BillingContractService) Delete(ctx context.Context, id string, params *V2BillingContractDeleteParams) (*V2DeletedObject, error) {
	if params == nil {
		params = &V2BillingContractDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/billing/contracts/%s", id)
	deletedObj := &V2DeletedObject{}
	err := c.B.Call(http.MethodDelete, path, c.Key, params, deletedObj)
	return deletedObj, err
}

// Activates a `draft` contract so that it starts billing the customer.
// After activation, the contract status changes to `active` and Stripe creates invoices on the schedule that the
// contract's terms define. You can only activate a contract in `draft` status, and the contract must have at least
// one `recurring_price` or `scheduled_fee` term.
func (c v2BillingContractService) Activate(ctx context.Context, id string, params *V2BillingContractActivateParams) (*V2BillingContract, error) {
	if params == nil {
		params = &V2BillingContractActivateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/billing/contracts/%s/activate", id)
	contract := &V2BillingContract{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, contract)
	return contract, err
}

// Cancels an `active` contract. The contract status changes to `canceled`, and the contract stops billing.
// By default, Stripe prorates partial service periods when the cancellation takes effect. For example, it credits the
// unused part of a period that the customer already paid for. Use `proration_behavior` to turn off proration for the
// whole contract or for specific terms.
func (c v2BillingContractService) Cancel(ctx context.Context, id string, params *V2BillingContractCancelParams) (*V2BillingContract, error) {
	if params == nil {
		params = &V2BillingContractCancelParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/billing/contracts/%s/cancel", id)
	contract := &V2BillingContract{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, contract)
	return contract, err
}

// Returns a list of your contracts, with the most recently created contracts first. To get the contracts of one
// customer, pass the customer's ID in `customer`.
// By default, the response doesn't contain the terms or billing settings of the contracts. To get them, pass `terms`
// or `billing_settings` in the `include` parameter.
func (c v2BillingContractService) List(ctx context.Context, listParams *V2BillingContractListParams) *V2List[*V2BillingContract] {
	if listParams == nil {
		listParams = &V2BillingContractListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/billing/contracts", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2BillingContract], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2BillingContract]{}
		err := c.B.Call(http.MethodGet, path, c.Key, p, page)
		return page, err
	})
}
