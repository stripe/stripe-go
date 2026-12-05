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

// v1SubscriptionItemService is used to invoke /v1/subscription_items APIs.
type v1SubscriptionItemService struct {
	B Backend
	// Key overrides the API key supplied at construction when nonempty.
	//
	// Deprecated: Pass the API key to [stripe.NewClient] instead.
	Key string `json:"-"`
	key *string
}

// Format implements [fmt.Formatter] to keep the API key out of formatted output.
func (c v1SubscriptionItemService) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprint(f, "stripe.v1SubscriptionItemService{...}")
}

func (c v1SubscriptionItemService) apiKey() string {
	if c.Key != "" {
		return c.Key
	}
	return StringValue(c.key)
}

// Adds a new item to an existing subscription. No existing items will be changed or replaced.
func (c v1SubscriptionItemService) Create(ctx context.Context, params *SubscriptionItemCreateParams) (*SubscriptionItem, error) {
	if params == nil {
		params = &SubscriptionItemCreateParams{}
	}
	params.Context = ctx
	subscriptionitem := &SubscriptionItem{}
	err := c.B.Call(
		http.MethodPost, "/v1/subscription_items", c.apiKey(), params, subscriptionitem)
	return subscriptionitem, err
}

// Retrieves the subscription item with the given ID.
func (c v1SubscriptionItemService) Retrieve(ctx context.Context, id string, params *SubscriptionItemRetrieveParams) (*SubscriptionItem, error) {
	if params == nil {
		params = &SubscriptionItemRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/subscription_items/%s", id)
	subscriptionitem := &SubscriptionItem{}
	err := c.B.Call(http.MethodGet, path, c.apiKey(), params, subscriptionitem)
	return subscriptionitem, err
}

// Updates the plan or quantity of an item on a current subscription.
func (c v1SubscriptionItemService) Update(ctx context.Context, id string, params *SubscriptionItemUpdateParams) (*SubscriptionItem, error) {
	if params == nil {
		params = &SubscriptionItemUpdateParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/subscription_items/%s", id)
	subscriptionitem := &SubscriptionItem{}
	err := c.B.Call(http.MethodPost, path, c.apiKey(), params, subscriptionitem)
	return subscriptionitem, err
}

// Deletes an item from the subscription. Removing a subscription item from a subscription will not cancel the subscription.
func (c v1SubscriptionItemService) Delete(ctx context.Context, id string, params *SubscriptionItemDeleteParams) (*SubscriptionItem, error) {
	if params == nil {
		params = &SubscriptionItemDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/subscription_items/%s", id)
	subscriptionitem := &SubscriptionItem{}
	err := c.B.Call(http.MethodDelete, path, c.apiKey(), params, subscriptionitem)
	return subscriptionitem, err
}

// Returns a list of your subscription items for a given subscription.
func (c v1SubscriptionItemService) List(ctx context.Context, listParams *SubscriptionItemListParams) *V1List[*SubscriptionItem] {
	if listParams == nil {
		listParams = &SubscriptionItemListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*SubscriptionItem], error) {
		list := &v1Page[*SubscriptionItem]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/subscription_items", c.apiKey(), []byte(b.Encode()), p, list)
		return list, err
	})
}
