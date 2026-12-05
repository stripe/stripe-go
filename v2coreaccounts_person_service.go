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

// v2CoreAccountsPersonService is used to invoke person related APIs.
type v2CoreAccountsPersonService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2CoreAccountsPersonService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2CoreAccountsPersonService{...}")
}

func (c v2CoreAccountsPersonService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Create a Person. Adds an individual to an Account's identity. You can set relationship attributes and identity information at creation.
func (c v2CoreAccountsPersonService) Create(ctx context.Context, params *V2CoreAccountsPersonCreateParams) (*V2CoreAccountPerson, error) {
	if params == nil {
		params = &V2CoreAccountsPersonCreateParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/persons", StringValue(params.AccountID))
	accountperson := &V2CoreAccountPerson{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, accountperson)
	return accountperson, err
}

// Retrieves a Person associated with an Account.
func (c v2CoreAccountsPersonService) Retrieve(ctx context.Context, id string, params *V2CoreAccountsPersonRetrieveParams) (*V2CoreAccountPerson, error) {
	if params == nil {
		params = &V2CoreAccountsPersonRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/persons/%s", StringValue(params.AccountID), id)
	accountperson := &V2CoreAccountPerson{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, accountperson)
	return accountperson, err
}

// Updates a Person associated with an Account.
func (c v2CoreAccountsPersonService) Update(ctx context.Context, id string, params *V2CoreAccountsPersonUpdateParams) (*V2CoreAccountPerson, error) {
	if params == nil {
		params = &V2CoreAccountsPersonUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/persons/%s", StringValue(params.AccountID), id)
	accountperson := &V2CoreAccountPerson{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, accountperson)
	return accountperson, err
}

// Delete a Person associated with an Account.
func (c v2CoreAccountsPersonService) Delete(ctx context.Context, id string, params *V2CoreAccountsPersonDeleteParams) (*V2DeletedObject, error) {
	if params == nil {
		params = &V2CoreAccountsPersonDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/persons/%s", StringValue(params.AccountID), id)
	deletedObj := &V2DeletedObject{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, deletedObj)
	return deletedObj, err
}

// Returns a paginated list of Persons associated with an Account.
func (c v2CoreAccountsPersonService) List(ctx context.Context, listParams *V2CoreAccountsPersonListParams) *V2List[*V2CoreAccountPerson] {
	if listParams == nil {
		listParams = &V2CoreAccountsPersonListParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v2/core/accounts/%s/persons", StringValue(listParams.AccountID))
	return newV2List(ctx, path, listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2CoreAccountPerson], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2CoreAccountPerson]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	})
}
