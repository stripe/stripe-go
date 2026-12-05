//
//
// File generated from our OpenAPI spec
//
//

// Package account provides the account related APIs
package account

import (
	"net/http"

	stripe "github.com/stripe/stripe-go/v87"
)

// Client is used to invoke account related APIs.
// Deprecated: Use [stripe.Client] instead. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
type Client struct {
	B   stripe.Backend
	Key string
}

// Create an Account that represents a company, individual, or other entity that your business interacts with. Accounts contain identifying information about the entity, and configurations that store the features an account has access to. An account can be configured as any or all of the following configurations: Customer, Merchant and/or Recipient.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) New(params *stripe.V2CoreAccountParams) (*stripe.V2CoreAccount, error) {
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(http.MethodPost, "/v2/core/accounts", c.Key, params, account)
	return account, err
}

// Retrieves the details of an Account.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Get(id string, params *stripe.V2CoreAccountParams) (*stripe.V2CoreAccount, error) {
	path := stripe.FormatURLPath("/v2/core/accounts/%s", id)
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, account)
	return account, err
}

// Updates the details of an Account.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Update(id string, params *stripe.V2CoreAccountParams) (*stripe.V2CoreAccount, error) {
	path := stripe.FormatURLPath("/v2/core/accounts/%s", id)
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, account)
	return account, err
}

// Removes access to the Account and its associated resources. Closed Accounts can no longer be operated on, but limited information can still be retrieved through the API in order to be able to track their history.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Close(id string, params *stripe.V2CoreAccountCloseParams) (*stripe.V2CoreAccount, error) {
	path := stripe.FormatURLPath("/v2/core/accounts/%s/close", id)
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, account)
	return account, err
}

// Rejects an Account and prevents it from operating across its configurations.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Reject(id string, params *stripe.V2CoreAccountRejectParams) (*stripe.V2CoreAccount, error) {
	path := stripe.FormatURLPath("/v2/core/accounts/%s/reject", id)
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, account)
	return account, err
}

// Reverses a platform rejection on an Account. Restrictions applied by Stripe or other risk controls remain in place.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) Unreject(id string, params *stripe.V2CoreAccountUnrejectParams) (*stripe.V2CoreAccount, error) {
	path := stripe.FormatURLPath("/v2/core/accounts/%s/unreject", id)
	account := &stripe.V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, account)
	return account, err
}

// Updates W-8/W-9 collection enrollment for an Account with a recipient configuration.
// Requesting collection is not supported for Accounts with a merchant configuration.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) UpdateTaxInformationRequirements(id string, params *stripe.V2CoreAccountUpdateTaxInformationRequirementsParams) (*stripe.V2CoreAccountTaxInformationRequirementsUpdateResult, error) {
	path := stripe.FormatURLPath(
		"/v2/core/accounts/%s/update_tax_information_requirements", id)
	accounttaxinformationrequirementsupdateresult := &stripe.V2CoreAccountTaxInformationRequirementsUpdateResult{}
	err := c.B.Call(
		http.MethodPost, path, c.Key, params, accounttaxinformationrequirementsupdateresult)
	return accounttaxinformationrequirementsupdateresult, err
}

// Returns a list of Accounts.
//
// Deprecated: Client methods are deprecated. This should be accessed instead through [stripe.Client]. See the [migration guide] for more info.
//
// [migration guide]: https://github.com/stripe/stripe-go/wiki/Migration-guide-for-Stripe-Client
func (c Client) All(listParams *stripe.V2CoreAccountListParams) stripe.Seq2[*stripe.V2CoreAccount, error] {
	if listParams == nil {
		listParams = &stripe.V2CoreAccountListParams{}
	}
	return stripe.NewV2List("/v2/core/accounts", listParams, func(path string, p stripe.ParamsContainer) (*stripe.V2Page[*stripe.V2CoreAccount], error) {
		page := &stripe.V2Page[*stripe.V2CoreAccount]{}
		err := c.B.Call(http.MethodGet, path, c.Key, p, page)
		return page, err
	}).All(listParams.Context)
}
