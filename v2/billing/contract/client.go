//
//
// File generated from our OpenAPI spec
//
//

// Package contract provides the contract related APIs
package contract

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke contract related APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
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
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2BillingContractParams) (*stripe.V2BillingContract, error) {
	contract := &stripe.V2BillingContract{}
	err := c.B.Call(
		http.MethodPost, "/v2/billing/contracts", c.Key, params, contract)
	return contract, err
}

// Retrieves a contract by its ID.
// By default, the response doesn't contain the contract's terms. To get them, pass `terms` in the `include`
// parameter.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2BillingContractParams) (*stripe.V2BillingContract, error) {
	path := stripe.FormatURLPath("/v2/billing/contracts/%s", id)
	contract := &stripe.V2BillingContract{}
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
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.V2BillingContractParams) (*stripe.V2BillingContract, error) {
	path := stripe.FormatURLPath("/v2/billing/contracts/%s", id)
	contract := &stripe.V2BillingContract{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, contract)
	return contract, err
}

// Permanently deletes a contract. You can delete a contract only when its status is `draft`. You can't undo this.
// To stop billing an `active` contract, cancel it instead.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Del(id string, params *stripe.V2BillingContractParams) (*stripe.V2DeletedObject, error) {
	path := stripe.FormatURLPath("/v2/billing/contracts/%s", id)
	deletedObj := &stripe.V2DeletedObject{}
	err := c.B.Call(http.MethodDelete, path, c.Key, params, deletedObj)
	return deletedObj, err
}

// Activates a `draft` contract so that it starts billing the customer.
// After activation, the contract status changes to `active` and Stripe creates invoices on the schedule that the
// contract's terms define. You can only activate a contract in `draft` status, and the contract must have at least
// one `recurring_price` or `scheduled_fee` term.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Activate(id string, params *stripe.V2BillingContractActivateParams) (*stripe.V2BillingContract, error) {
	path := stripe.FormatURLPath("/v2/billing/contracts/%s/activate", id)
	contract := &stripe.V2BillingContract{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, contract)
	return contract, err
}

// Cancels an `active` contract. The contract status changes to `canceled`, and the contract stops billing.
// By default, Stripe prorates partial service periods when the cancellation takes effect. For example, it credits the
// unused part of a period that the customer already paid for. Use `proration_behavior` to turn off proration for the
// whole contract or for specific terms.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Cancel(id string, params *stripe.V2BillingContractCancelParams) (*stripe.V2BillingContract, error) {
	path := stripe.FormatURLPath("/v2/billing/contracts/%s/cancel", id)
	contract := &stripe.V2BillingContract{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, contract)
	return contract, err
}

// Returns a list of your contracts, with the most recently created contracts first. To get the contracts of one
// customer, pass the customer's ID in `customer`.
// By default, the response doesn't contain the terms or billing settings of the contracts. To get them, pass `terms`
// or `billing_settings` in the `include` parameter.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2BillingContractListParams) stripe.Seq2[*stripe.V2BillingContract, error] {
	if listParams == nil {
		listParams = &stripe.V2BillingContractListParams{}
	}
	return stripe.NewV2List("/v2/billing/contracts", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2BillingContract], error) {
		page := &stripe.V2Page[*stripe.V2BillingContract]{}
		err := c.B.Call(http.MethodGet, path, c.Key, p, page)
		return page, err
	}).All(listParams.Context)
}
