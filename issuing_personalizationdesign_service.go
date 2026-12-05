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

// v1IssuingPersonalizationDesignService is used to invoke /v1/issuing/personalization_designs APIs.
type v1IssuingPersonalizationDesignService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1IssuingPersonalizationDesignService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1IssuingPersonalizationDesignService{...}")
}

func (c v1IssuingPersonalizationDesignService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Creates a personalization design object.
func (c v1IssuingPersonalizationDesignService) Create(ctx context.Context, params *IssuingPersonalizationDesignCreateParams) (*IssuingPersonalizationDesign, error) {
	if params == nil {
		params = &IssuingPersonalizationDesignCreateParams{}
	}
	params.Context = ctx
	personalizationdesign := &IssuingPersonalizationDesign{}
	err := c.B.Call(
		http.MethodPost, "/v1/issuing/personalization_designs", c.apiKey(), params, personalizationdesign)
	return personalizationdesign, err
}

// Retrieves a personalization design object.
func (c v1IssuingPersonalizationDesignService) Retrieve(ctx context.Context, id string, params *IssuingPersonalizationDesignRetrieveParams) (*IssuingPersonalizationDesign, error) {
	if params == nil {
		params = &IssuingPersonalizationDesignRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/personalization_designs/%s", id)
	personalizationdesign := &IssuingPersonalizationDesign{}
	err := c.B.Call(
		http.MethodGet, path, c.apiKey(), params, personalizationdesign)
	return personalizationdesign, err
}

// Updates a card personalization object.
func (c v1IssuingPersonalizationDesignService) Update(ctx context.Context, id string, params *IssuingPersonalizationDesignUpdateParams) (*IssuingPersonalizationDesign, error) {
	if params == nil {
		params = &IssuingPersonalizationDesignUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/personalization_designs/%s", id)
	personalizationdesign := &IssuingPersonalizationDesign{}
	err := c.B.Call(
		http.MethodPost, path, c.apiKey(), params, personalizationdesign)
	return personalizationdesign, err
}

// Returns a list of personalization design objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
func (c v1IssuingPersonalizationDesignService) List(ctx context.Context, listParams *IssuingPersonalizationDesignListParams) *V1List[*IssuingPersonalizationDesign] {
	if listParams == nil {
		listParams = &IssuingPersonalizationDesignListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*IssuingPersonalizationDesign], error) {
		list := &v1Page[*IssuingPersonalizationDesign]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/issuing/personalization_designs", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
