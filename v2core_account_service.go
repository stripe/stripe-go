//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"fmt"
	"net/http"
)

// v2CoreAccountService is used to invoke account related APIs.
type v2CoreAccountService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2CoreAccountService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2CoreAccountService{...}")
}

func (c v2CoreAccountService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Create an Account that represents a company, individual, or other entity that your business interacts with. Accounts contain identifying information about the entity, and configurations that store the features an account has access to. An account can be configured as any or all of the following configurations: Customer, Merchant and/or Recipient.
func (c v2CoreAccountService) Create(ctx context.Context, params *V2CoreAccountCreateParams) (*V2CoreAccount, error) {
	if params == nil {
		params = &V2CoreAccountCreateParams{}
	}
	params.Context = ctx
	account := &V2CoreAccount{}
	err := c.B.Call(
		http.MethodPost, "/v2/core/accounts", c.apiKey(), params, account)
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
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, account)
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
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, account)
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
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, account)
	return account, err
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
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	})
}
