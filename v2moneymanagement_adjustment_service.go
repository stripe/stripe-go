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

// v2MoneyManagementAdjustmentService is used to invoke adjustment related APIs.
type v2MoneyManagementAdjustmentService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v2MoneyManagementAdjustmentService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v2MoneyManagementAdjustmentService{...}")
}

func (c v2MoneyManagementAdjustmentService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves the details of an Adjustment by ID.
func (c v2MoneyManagementAdjustmentService) Retrieve(ctx context.Context, id string, params *V2MoneyManagementAdjustmentRetrieveParams) (*V2MoneyManagementAdjustment, error) {
	if params == nil {
		params = &V2MoneyManagementAdjustmentRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v2/money_management/adjustments/%s", id)
	adjustment := &V2MoneyManagementAdjustment{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, adjustment)
	return adjustment, err
}

// Returns a list of Adjustments that match the provided filters.
func (c v2MoneyManagementAdjustmentService) List(ctx context.Context, listParams *V2MoneyManagementAdjustmentListParams) *V2List[*V2MoneyManagementAdjustment] {
	if listParams == nil {
		listParams = &V2MoneyManagementAdjustmentListParams{}
	}
	listParams.Context = ctx
	return newV2List(ctx, "/v2/money_management/adjustments", listParams, func(ctx context.Context, path string, p ParamsContainer) (*V2Page[*V2MoneyManagementAdjustment], error) {
		if p.GetParams() != nil {
			p.GetParams().Context = ctx
		}
		page := &V2Page[*V2MoneyManagementAdjustment]{}
		err := c.B.Call(http.MethodGet, path, c.apiKey(), p, page)
		return page, err
	})
}
