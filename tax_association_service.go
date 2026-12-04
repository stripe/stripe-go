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

// v1TaxAssociationService is used to invoke association related APIs.
type v1TaxAssociationService struct {
	B   Backend
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1TaxAssociationService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1TaxAssociationService{...}")
}

func (c v1TaxAssociationService) apiKey() string {
	return StringValue(c.key)
}

// Finds a tax association object by PaymentIntent id.
func (c v1TaxAssociationService) Find(ctx context.Context, params *TaxAssociationFindParams) (*TaxAssociation, error) {
	if params == nil {
		params = &TaxAssociationFindParams{}
	}
	params.Context = ctx
	association := &TaxAssociation{}
	err := c.B.Call(
		http.MethodGet, "/v1/tax/associations/find", c.apiKey(), params, association)
	return association, err
}
