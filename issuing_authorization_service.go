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

// v1IssuingAuthorizationService is used to invoke /v1/issuing/authorizations APIs.
type v1IssuingAuthorizationService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1IssuingAuthorizationService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1IssuingAuthorizationService{...}")
}

func (c v1IssuingAuthorizationService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Retrieves an Issuing Authorization object.
func (c v1IssuingAuthorizationService) Retrieve(ctx context.Context, id string, params *IssuingAuthorizationRetrieveParams) (*IssuingAuthorization, error) {
	if params == nil {
		params = &IssuingAuthorizationRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/authorizations/%s", id)
	authorization := &IssuingAuthorization{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, authorization)
	return authorization, err
}

// Updates the specified Issuing Authorization object by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
func (c v1IssuingAuthorizationService) Update(ctx context.Context, id string, params *IssuingAuthorizationUpdateParams) (*IssuingAuthorization, error) {
	if params == nil {
		params = &IssuingAuthorizationUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/authorizations/%s", id)
	authorization := &IssuingAuthorization{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, authorization)
	return authorization, err
}

// Deprecated: [Deprecated] Approves a pending Issuing Authorization object. This request should be made within the timeout window of the [real-time authorization](https://docs.stripe.com/docs/issuing/controls/real-time-authorizations) flow.
// This method is deprecated. Instead, [respond directly to the webhook request to approve an authorization](https://docs.stripe.com/docs/issuing/controls/real-time-authorizations#authorization-handling).
func (c v1IssuingAuthorizationService) Approve(ctx context.Context, id string, params *IssuingAuthorizationApproveParams) (*IssuingAuthorization, error) {
	if params == nil {
		params = &IssuingAuthorizationApproveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/authorizations/%s/approve", id)
	authorization := &IssuingAuthorization{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, authorization)
	return authorization, err
}

// Deprecated: [Deprecated] Declines a pending Issuing Authorization object. This request should be made within the timeout window of the [real time authorization](https://docs.stripe.com/docs/issuing/controls/real-time-authorizations) flow.
// This method is deprecated. Instead, [respond directly to the webhook request to decline an authorization](https://docs.stripe.com/docs/issuing/controls/real-time-authorizations#authorization-handling).
func (c v1IssuingAuthorizationService) Decline(ctx context.Context, id string, params *IssuingAuthorizationDeclineParams) (*IssuingAuthorization, error) {
	if params == nil {
		params = &IssuingAuthorizationDeclineParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/issuing/authorizations/%s/decline", id)
	authorization := &IssuingAuthorization{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, authorization)
	return authorization, err
}

// Returns a list of Issuing Authorization objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
func (c v1IssuingAuthorizationService) List(ctx context.Context, listParams *IssuingAuthorizationListParams) *V1List[*IssuingAuthorization] {
	if listParams == nil {
		listParams = &IssuingAuthorizationListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*IssuingAuthorization], error) {
		list := &v1Page[*IssuingAuthorization]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/issuing/authorizations", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
