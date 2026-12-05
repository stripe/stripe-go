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

	"github.com/stripe/stripe-go/v87/form"
)

// v1SourceTransactionService is used to invoke sourcetransaction related APIs.
type v1SourceTransactionService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1SourceTransactionService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1SourceTransactionService{...}")
}

func (c v1SourceTransactionService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// List source transactions for a given source.
func (c v1SourceTransactionService) List(ctx context.Context, listParams *SourceTransactionListParams) *V1List[*SourceTransaction] {
	if listParams == nil {
		listParams = &SourceTransactionListParams{}
	}
	listParams.Context = ctx
	path := FormatURLPath(
		"/v1/sources/%s/source_transactions", StringValue(listParams.Source))
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*SourceTransaction], error) {
		list := &v1Page[*SourceTransaction]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, path, c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
