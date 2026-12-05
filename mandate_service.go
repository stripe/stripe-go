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

// v1MandateService is used to invoke /v1/mandates APIs.
type v1MandateService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1MandateService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1MandateService{...}")
}

func (c v1MandateService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves a Mandate object.
func (c v1MandateService) Retrieve(ctx context.Context, id string, params *MandateRetrieveParams) (*Mandate, error) {
	if params == nil {
		params = &MandateRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/mandates/%s", id)
	mandate := &Mandate{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, mandate)
	return mandate, err
}
