//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// One of `forever`, `once`, or `repeating`. Describes how long a customer who applies this coupon will get the discount.
type CouponDuration string

// List of values that CouponDuration can take
const (
	CouponDurationForever       CouponDuration = "forever"
	CouponDurationOnce          CouponDuration = "once"
	CouponDurationRepeating     CouponDuration = "repeating"
	CouponDurationServicePeriod CouponDuration = "service_period"
)

// The type of iterations.
type CouponServicePeriodIterationsType string

// List of values that CouponServicePeriodIterationsType can take
const (
	CouponServicePeriodIterationsTypeCount   CouponServicePeriodIterationsType = "count"
	CouponServicePeriodIterationsTypeForever CouponServicePeriodIterationsType = "forever"
)

// The type of coupon logic used to calculate the discount.
type CouponType string

// List of values that CouponType can take
const (
	CouponTypeAmountOff  CouponType = "amount_off"
	CouponTypeCustom     CouponType = "custom"
	CouponTypePercentOff CouponType = "percent_off"
	CouponTypeScript     CouponType = "script"
)

// You can delete coupons via the [coupon management](https://dashboard.stripe.com/coupons) page of the Stripe dashboard. However, deleting a coupon does not affect any customers who have already applied the coupon; it means that new customers can't redeem the coupon. You can also delete coupons via the API.
type CouponParams struct {
	Params `form:"*"`
	// A positive integer representing the amount to subtract from an invoice total (required if `percent_off` is not passed).
	AmountOff *int64 `form:"amount_off" json:"amount_off,omitempty"`
	// A hash containing directions for what this Coupon will apply discounts to.
	AppliesTo *CouponAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// Three-letter [ISO code for the currency](https://stripe.com/docs/currencies) of the `amount_off` parameter (required if `amount_off` is passed).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Coupons defined in each available currency option (only supported if the coupon is amount-based). Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*CouponCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
	// The custom coupon calculation configuration.
	Custom *CouponCustomParams `form:"custom" json:"custom,omitempty"`
	// Specifies how long the discount will be in effect if used on a subscription. Defaults to `once`.
	Duration *string `form:"duration" json:"duration,omitempty"`
	// Required only if `duration` is `repeating`, in which case it must be a positive integer that specifies the number of months the discount will be in effect.
	DurationInMonths *int64 `form:"duration_in_months" json:"duration_in_months,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Unique string of your choice that will be used to identify this coupon when applying it to a customer. If you don't want to specify a particular code, you can leave the ID blank and we'll generate a random code for you.
	ID *string `form:"id" json:"id,omitempty"`
	// A positive integer specifying the number of times the coupon can be redeemed before it's no longer valid. For example, you might have a 50% off coupon that the first 20 readers of your blog can use.
	MaxRedemptions *int64 `form:"max_redemptions" json:"max_redemptions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Name of the coupon displayed to customers on, for instance invoices, or receipts. By default the `id` is shown if `name` is not set.
	Name *string `form:"name" json:"name,omitempty"`
	// A positive float larger than 0, and smaller or equal to 100, that represents the discount the coupon will apply (required if `amount_off` is not passed).
	PercentOff *float64 `form:"percent_off" json:"percent_off,omitempty"`
	// Unix timestamp specifying the last time at which the coupon can be redeemed (cannot be set to more than 5 years in the future). After the redeem_by date, the coupon can no longer be applied to new customers.
	RedeemBy *int64 `form:"redeem_by" json:"redeem_by,omitempty"`
	// Configuration of the [script](https://docs.stripe.com/billing/subscriptions/script-coupons) used to calculate the discount.
	Script *CouponScriptParams `form:"script" json:"script,omitempty"`
	// A hash specifying the service period for the coupon.
	ServicePeriod *CouponServicePeriodParams `form:"service_period" json:"service_period,omitempty"`
	// The coupon calculation type. Must be `custom` when `custom` is provided.
	Type        *string                  `form:"type" json:"type,omitempty"`
	UnsetFields []CouponParamsUnsetField `form:"-" json:"-"`
}

// CouponParamsUnsetField is the list of fields that can be cleared/unset on CouponParams.
type CouponParamsUnsetField string

const (
	CouponParamsUnsetFieldMetadata CouponParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CouponParams) AddUnsetField(field CouponParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CouponParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CouponParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Coupons defined in each available currency option (only supported if the coupon is amount-based). Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type CouponCurrencyOptionsParams struct {
	// A positive integer representing the amount to subtract from an invoice total.
	AmountOff *int64 `form:"amount_off" json:"amount_off"`
}

// Returns a list of your coupons.
type CouponListParams struct {
	ListParams `form:"*"`
	// A filter on the list, based on the object `created` field. The value can be a string with an integer Unix timestamp, or it can be a dictionary with a number of different query options.
	Created *int64 `form:"created" json:"created,omitempty"`
	// A filter on the list, based on the object `created` field. The value can be a string with an integer Unix timestamp, or it can be a dictionary with a number of different query options.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CouponListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// A hash containing directions for what this Coupon will apply discounts to.
type CouponAppliesToParams struct {
	// An array of up to 100 Product IDs that this Coupon will apply to.
	Products []*string `form:"products" json:"products,omitempty"`
}

// The extension used to calculate the coupon.
type CouponCustomExtensionParams struct {
	// The Extension Prototype ID.
	ID *string `form:"id" json:"id"`
	// The semantic version of the extension.
	Version *string `form:"version" json:"version,omitempty"`
}

// The custom coupon calculation configuration.
type CouponCustomParams struct {
	// The configuration values of the extension. The keys and values are specific to the extension implementation. May be omitted for extensions that have no configuration schema, in which case an empty configuration is used.
	Configuration map[string]any `form:"configuration" json:"configuration,omitempty"`
	// The extension used to calculate the coupon.
	Extension *CouponCustomExtensionParams `form:"extension" json:"extension"`
}

// Configuration of the [script](https://docs.stripe.com/billing/subscriptions/script-coupons) used to calculate the discount.
type CouponScriptParams struct {
	// The configuration values of the script. The keys and values are specific to the script implementation.
	Configuration map[string]any `form:"configuration" json:"configuration"`
	// The script implementation ID for this coupon.
	ID *string `form:"id" json:"id"`
}

// Specifies the number of times the coupon is contiguously applied.
type CouponServicePeriodIterationsParams struct {
	// The number of iterations the service period will repeat for. Only used when type is `count`, defaults to 1.
	Count *int64 `form:"count" json:"count,omitempty"`
	// The type of iterations, defaults to `count` if omitted.
	Type *string `form:"type" json:"type"`
}

// A hash specifying the service period for the coupon.
type CouponServicePeriodParams struct {
	// Specifies coupon frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals for which the coupon will be applied.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
	// Specifies the number of times the coupon is contiguously applied.
	Iterations *CouponServicePeriodIterationsParams `form:"iterations" json:"iterations,omitempty"`
}

// You can delete coupons via the [coupon management](https://dashboard.stripe.com/coupons) page of the Stripe dashboard. However, deleting a coupon does not affect any customers who have already applied the coupon; it means that new customers can't redeem the coupon. You can also delete coupons via the API.
type CouponDeleteParams struct {
	Params `form:"*"`
}

// Retrieves the coupon with the given ID.
type CouponRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CouponRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Coupons defined in each available currency option (only supported if the coupon is amount-based). Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type CouponUpdateCurrencyOptionsParams struct {
	// A positive integer representing the amount to subtract from an invoice total.
	AmountOff *int64 `form:"amount_off" json:"amount_off"`
}

// Updates the metadata of a coupon. Other coupon details (currency, duration, amount_off) are, by design, not editable.
type CouponUpdateParams struct {
	Params `form:"*"`
	// Coupons defined in each available currency option (only supported if the coupon is amount-based). Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*CouponUpdateCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Name of the coupon displayed to customers on, for instance invoices, or receipts. By default the `id` is shown if `name` is not set.
	Name        *string                        `form:"name" json:"name,omitempty"`
	UnsetFields []CouponUpdateParamsUnsetField `form:"-" json:"-"`
}

// CouponUpdateParamsUnsetField is the list of fields that can be cleared/unset on CouponUpdateParams.
type CouponUpdateParamsUnsetField string

const (
	CouponUpdateParamsUnsetFieldMetadata CouponUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CouponUpdateParams) AddUnsetField(field CouponUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CouponUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CouponUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// A hash containing directions for what this Coupon will apply discounts to.
type CouponCreateAppliesToParams struct {
	// An array of up to 100 Product IDs that this Coupon will apply to.
	Products []*string `form:"products" json:"products,omitempty"`
}

// Coupons defined in each available currency option (only supported if `amount_off` is passed). Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type CouponCreateCurrencyOptionsParams struct {
	// A positive integer representing the amount to subtract from an invoice total.
	AmountOff *int64 `form:"amount_off" json:"amount_off"`
}

// The extension used to calculate the coupon.
type CouponCreateCustomExtensionParams struct {
	// The Extension Prototype ID.
	ID *string `form:"id" json:"id"`
	// The semantic version of the extension.
	Version *string `form:"version" json:"version,omitempty"`
}

// The custom coupon calculation configuration.
type CouponCreateCustomParams struct {
	// The configuration values of the extension. The keys and values are specific to the extension implementation. May be omitted for extensions that have no configuration schema, in which case an empty configuration is used.
	Configuration map[string]any `form:"configuration" json:"configuration,omitempty"`
	// The extension used to calculate the coupon.
	Extension *CouponCreateCustomExtensionParams `form:"extension" json:"extension"`
}

// Configuration of the [script](https://docs.stripe.com/billing/subscriptions/script-coupons) used to calculate the discount.
type CouponCreateScriptParams struct {
	// The configuration values of the script. The keys and values are specific to the script implementation.
	Configuration map[string]any `form:"configuration" json:"configuration"`
	// The script implementation ID for this coupon.
	ID *string `form:"id" json:"id"`
}

// Specifies the number of times the coupon is contiguously applied.
type CouponCreateServicePeriodIterationsParams struct {
	// The number of iterations the service period will repeat for. Only used when type is `count`, defaults to 1.
	Count *int64 `form:"count" json:"count,omitempty"`
	// The type of iterations, defaults to `count` if omitted.
	Type *string `form:"type" json:"type"`
}

// A hash specifying the service period for the coupon.
type CouponCreateServicePeriodParams struct {
	// Specifies coupon frequency. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals for which the coupon will be applied.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
	// Specifies the number of times the coupon is contiguously applied.
	Iterations *CouponCreateServicePeriodIterationsParams `form:"iterations" json:"iterations,omitempty"`
}

// You can create coupons easily via the [coupon management](https://dashboard.stripe.com/coupons) page of the Stripe dashboard. Coupon creation is also accessible via the API if you need to create coupons on the fly.
//
// A coupon has either a percent_off or an amount_off and currency. If you set an amount_off, that amount will be subtracted from any invoice's subtotal. For example, an invoice with a subtotal of 100 will have a final total of 0 if a coupon with an amount_off of 200 is applied to it and an invoice with a subtotal of 300 will have a final total of 100 if a coupon with an amount_off of 200 is applied to it.
type CouponCreateParams struct {
	Params `form:"*"`
	// A positive integer representing the amount to subtract from an invoice total (required if `percent_off` is not passed).
	AmountOff *int64 `form:"amount_off" json:"amount_off,omitempty"`
	// A hash containing directions for what this Coupon will apply discounts to.
	AppliesTo *CouponCreateAppliesToParams `form:"applies_to" json:"applies_to,omitempty"`
	// Three-letter [ISO code for the currency](https://stripe.com/docs/currencies) of the `amount_off` parameter (required if `amount_off` is passed).
	Currency *string `form:"currency" json:"currency,omitempty"`
	// Coupons defined in each available currency option (only supported if `amount_off` is passed). Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*CouponCreateCurrencyOptionsParams `form:"currency_options" json:"currency_options,omitempty"`
	// The custom coupon calculation configuration.
	Custom *CouponCreateCustomParams `form:"custom" json:"custom,omitempty"`
	// Specifies how long the discount will be in effect if used on a subscription. Defaults to `once`.
	Duration *string `form:"duration" json:"duration,omitempty"`
	// Required only if `duration` is `repeating`, in which case it must be a positive integer that specifies the number of months the discount will be in effect.
	DurationInMonths *int64 `form:"duration_in_months" json:"duration_in_months,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Unique string of your choice that will be used to identify this coupon when applying it to a customer. If you don't want to specify a particular code, you can leave the ID blank and we'll generate a random code for you.
	ID *string `form:"id" json:"id,omitempty"`
	// A positive integer specifying the number of times the coupon can be redeemed before it's no longer valid. For example, you might have a 50% off coupon that the first 20 readers of your blog can use.
	MaxRedemptions *int64 `form:"max_redemptions" json:"max_redemptions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Name of the coupon displayed to customers on, for instance invoices, or receipts. By default the `id` is shown if `name` is not set.
	Name *string `form:"name" json:"name,omitempty"`
	// A positive float larger than 0, and smaller or equal to 100, that represents the discount the coupon will apply (required if `amount_off` is not passed).
	PercentOff *float64 `form:"percent_off" json:"percent_off,omitempty"`
	// Unix timestamp specifying the last time at which the coupon can be redeemed (cannot be set to more than 5 years in the future). After the redeem_by date, the coupon can no longer be applied to new customers.
	RedeemBy *int64 `form:"redeem_by" json:"redeem_by,omitempty"`
	// Configuration of the [script](https://docs.stripe.com/billing/subscriptions/script-coupons) used to calculate the discount.
	Script *CouponCreateScriptParams `form:"script" json:"script,omitempty"`
	// A hash specifying the service period for the coupon.
	ServicePeriod *CouponCreateServicePeriodParams `form:"service_period" json:"service_period,omitempty"`
	// The coupon calculation type. Must be `custom` when `custom` is provided.
	Type        *string                        `form:"type" json:"type,omitempty"`
	UnsetFields []CouponCreateParamsUnsetField `form:"-" json:"-"`
}

// CouponCreateParamsUnsetField is the list of fields that can be cleared/unset on CouponCreateParams.
type CouponCreateParamsUnsetField string

const (
	CouponCreateParamsUnsetFieldMetadata CouponCreateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CouponCreateParams) AddUnsetField(field CouponCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CouponCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CouponCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

type CouponAppliesTo struct {
	// A list of product IDs this coupon applies to
	Products []string `json:"products"`
}

// Coupons defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
type CouponCurrencyOptions struct {
	// Amount (in the `currency` specified) that will be taken off the subtotal of any invoices for this customer.
	AmountOff int64 `json:"amount_off"`
}
type CouponCustomExtension struct {
	// The Extension Prototype ID.
	ID string `json:"id"`
	// The semantic version of the extension.
	Version string `json:"version"`
}
type CouponCustom struct {
	// The configuration supplied to the extension.
	Configuration map[string]any         `json:"configuration"`
	Extension     *CouponCustomExtension `json:"extension"`
}

// Configuration of the [script](https://docs.stripe.com/billing/subscriptions/script-coupons) used to calculate the discount.
type CouponScript struct {
	// The configuration values of the script. The keys and values are specific to the script implementation.
	Configuration map[string]any `json:"configuration"`
	// The name of the script used to calculate the discount.
	DisplayName string `json:"display_name"`
	// The script implementation ID for this coupon.
	ID string `json:"id"`
}
type CouponServicePeriodIterations struct {
	// The number of iterations the service period will repeat for. Only used when type is `count`.
	Count int64 `json:"count"`
	// The type of iterations.
	Type CouponServicePeriodIterationsType `json:"type"`
}
type CouponServicePeriod struct {
	// Specifies coupon frequency. Either `day`, `week`, `month` or `year`.
	Interval string `json:"interval"`
	// The number of intervals for which the coupon will be applied.
	IntervalCount int64                          `json:"interval_count"`
	Iterations    *CouponServicePeriodIterations `json:"iterations"`
}

// A coupon defines a fixed or custom discount. Fixed discounts take a percentage or amount off, while
// [custom coupons](https://docs.stripe.com/billing/subscriptions/script-coupons) use scripts to calculate discounts dynamically for subscriptions and invoices.
// You can apply coupons to customers' [subscriptions](https://docs.stripe.com/api#subscriptions), [invoices](https://docs.stripe.com/api#invoices),
// [Checkout Sessions](https://docs.stripe.com/api/checkout/sessions), [quotes](https://docs.stripe.com/api#quotes), and other supported billing objects.
// The optional [applies_to.products](https://docs.stripe.com/api/coupons/object#coupon_object-applies_to-products) property limits which product line items are eligible for the discount, independently of where you apply the coupon.
// Coupons don't work with conventional one-off [charges](https://docs.stripe.com/api/charges/create) or [payment intents](https://docs.stripe.com/api/payment_intents).
type Coupon struct {
	APIResource
	// Amount (in the `currency` specified) that will be taken off the subtotal of any invoices for this customer.
	AmountOff int64            `json:"amount_off"`
	AppliesTo *CouponAppliesTo `json:"applies_to,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// If `amount_off` has been set, the three-letter [ISO code for the currency](https://stripe.com/docs/currencies) of the amount to take off.
	Currency Currency `json:"currency"`
	// Coupons defined in each available currency option. Each key must be a three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html) and a [supported currency](https://stripe.com/docs/currencies).
	CurrencyOptions map[string]*CouponCurrencyOptions `json:"currency_options,omitempty"`
	Custom          *CouponCustom                     `json:"custom,omitempty"`
	Deleted         bool                              `json:"deleted,omitempty"`
	// One of `forever`, `once`, or `repeating`. Describes how long a customer who applies this coupon will get the discount.
	Duration CouponDuration `json:"duration"`
	// If `duration` is `repeating`, the number of months the coupon applies. Null if coupon `duration` is `forever` or `once`.
	DurationInMonths int64 `json:"duration_in_months"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Maximum number of times this coupon can be redeemed, in total, across all customers, before it is no longer valid.
	MaxRedemptions int64 `json:"max_redemptions"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// Name of the coupon displayed to customers on for instance invoices or receipts.
	Name string `json:"name"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// Percent that will be taken off the subtotal of any invoices for this customer for the duration of the coupon. For example, a coupon with percent_off of 50 will make a $ (or local equivalent)100 invoice $ (or local equivalent)50 instead.
	PercentOff float64 `json:"percent_off"`
	// Date after which the coupon can no longer be redeemed.
	RedeemBy int64 `json:"redeem_by"`
	// Configuration of the [script](https://docs.stripe.com/billing/subscriptions/script-coupons) used to calculate the discount.
	Script        *CouponScript        `json:"script,omitempty"`
	ServicePeriod *CouponServicePeriod `json:"service_period,omitempty"`
	// Number of times this coupon has been applied to a customer.
	TimesRedeemed int64 `json:"times_redeemed"`
	// The type of coupon logic used to calculate the discount.
	Type CouponType `json:"type,omitempty"`
	// Taking account of the above properties, whether this coupon can still be applied to a customer.
	Valid bool `json:"valid"`
}

// CouponList is a list of Coupons as retrieved from a list endpoint.
type CouponList struct {
	APIResource
	ListMeta
	Data []*Coupon `json:"data"`
}

// UnmarshalJSON handles deserialization of a Coupon.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (c *Coupon) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		c.ID = id
		return nil
	}

	type coupon Coupon
	var v coupon
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*c = Coupon(v)
	return nil
}
