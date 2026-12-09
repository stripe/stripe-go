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

// v2CoreAccountService is used to invoke account related APIs.
type v2CoreAccountService struct {
	B   Backend
	Key string
}

// Create an Account that represents a company, individual, or other entity that your business interacts with. Accounts contain identifying information about the entity, and configurations that store the features an account has access to. An account can be configured as any or all of the following configurations: Customer, Merchant and/or Recipient.
func (c v2CoreAccountService) Create(ctx context.Context, params *V2CoreAccountCreateParams) (*V2CoreAccount, error) {
	if params == nil {
		params = &V2CoreAccountCreateParams{}
	}
	params.Context = ctx
	account := &V2CoreAccount{}
	err := c.B.Call(http.MethodPost, "/v2/core/accounts", c.Key, params, account)
	return account, err
}

// Retrieves the details of an Account.
func (c v2CoreAccountService) Retrieve(ctx context.Context, id string, params *V2CoreAccountRetrieveParams) (*V2CoreAccount, error) {
	if params == nil {
		params = &V2CoreAccountRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/accounts/%s", id)
	account := &V2CoreAccount{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, account)
	return account, err
}

// Updates the details of an Account.
func (c v2CoreAccountService) Update(ctx context.Context, id string, params *V2CoreAccountUpdateParams) (*V2CoreAccount, error) {
	if params == nil {
		params = &V2CoreAccountUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/accounts/%s", id)
	account := &V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, account)
	return account, err
}

// Removes access to the Account and its associated resources. Closed Accounts can no longer be operated on, but limited information can still be retrieved through the API in order to be able to track their history.
func (c v2CoreAccountService) Close(ctx context.Context, id string, params *V2CoreAccountCloseParams) (*V2CoreAccount, error) {
	if params == nil {
		params = &V2CoreAccountCloseParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/accounts/%s/close", id)
	account := &V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, account)
	return account, err
}

// Rejects an Account and prevents it from operating across its configurations.
func (c v2CoreAccountService) Reject(ctx context.Context, id string, params *V2CoreAccountRejectParams) (*V2CoreAccount, error) {
	if params == nil {
		params = &V2CoreAccountRejectParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/accounts/%s/reject", id)
	account := &V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, account)
	return account, err
}

// Reverses a platform rejection on an Account. Restrictions applied by Stripe or other risk controls remain in place.
func (c v2CoreAccountService) Unreject(ctx context.Context, id string, params *V2CoreAccountUnrejectParams) (*V2CoreAccount, error) {
	if params == nil {
		params = &V2CoreAccountUnrejectParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/core/accounts/%s/unreject", id)
	account := &V2CoreAccount{}
	err := c.B.Call(http.MethodPost, path, c.Key, params, account)
	return account, err
}

// Updates W-8/W-9 collection enrollment for an Account with a recipient configuration.
// Requesting collection is not supported for Accounts with a merchant configuration.
func (c v2CoreAccountService) UpdateTaxInformationRequirements(ctx context.Context, id string, params *V2CoreAccountUpdateTaxInformationRequirementsParams) (*V2CoreAccountTaxInformationRequirementsUpdateResult, error) {
	if params == nil {
		params = &V2CoreAccountUpdateTaxInformationRequirementsParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/update_tax_information_requirements", id)
	accounttaxinformationrequirementsupdateresult := &V2CoreAccountTaxInformationRequirementsUpdateResult{}
	err := c.B.Call(
		http.MethodPost, path, c.Key, params, accounttaxinformationrequirementsupdateresult)
	return accounttaxinformationrequirementsupdateresult, err
}

// Returns a list of Accounts.
func (c v2CoreAccountService) List(ctx context.Context, listParams *V2CoreAccountListParams) *V2List[*V2CoreAccount] {
	if listParams == nil {
		listParams = &V2CoreAccountListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/core/accounts", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2CoreAccount], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2CoreAccount]{}
		err := c.B.Call(http.MethodGet, path, c.Key, p, page)
		return page, err
	})
}
