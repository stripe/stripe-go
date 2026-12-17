//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "github.com/shopspring/decimal"

// Whether the term supplies the source price or an applied override.
type InvoiceLineItemParentContractDetailsTermRole string

// List of values that InvoiceLineItemParentContractDetailsTermRole can take
const (
	InvoiceLineItemParentContractDetailsTermRoleOverride InvoiceLineItemParentContractDetailsTermRole = "override"
	InvoiceLineItemParentContractDetailsTermRoleSource   InvoiceLineItemParentContractDetailsTermRole = "source"
)

// The type of parent that generated this line item
type InvoiceLineItemParentType string

// List of values that InvoiceLineItemParentType can take
const (
	InvoiceLineItemParentTypeContractDetails                InvoiceLineItemParentType = "contract_details"
	InvoiceLineItemParentTypeInvoiceItemDetails             InvoiceLineItemParentType = "invoice_item_details"
	InvoiceLineItemParentTypePricingPlanSubscriptionDetails InvoiceLineItemParentType = "pricing_plan_subscription_details"
	InvoiceLineItemParentTypeRateCardSubscriptionDetails    InvoiceLineItemParentType = "rate_card_subscription_details"
	InvoiceLineItemParentTypeScheduleDetails                InvoiceLineItemParentType = "schedule_details"
	InvoiceLineItemParentTypeSubscriptionItemDetails        InvoiceLineItemParentType = "subscription_item_details"
)

// Type of the pretax credit amount referenced.
type InvoiceLineItemPretaxCreditAmountType string

// List of values that InvoiceLineItemPretaxCreditAmountType can take
const (
	InvoiceLineItemPretaxCreditAmountTypeCreditBalanceTransaction InvoiceLineItemPretaxCreditAmountType = "credit_balance_transaction"
	InvoiceLineItemPretaxCreditAmountTypeDiscount                 InvoiceLineItemPretaxCreditAmountType = "discount"
	InvoiceLineItemPretaxCreditAmountTypeMargin                   InvoiceLineItemPretaxCreditAmountType = "margin"
)

// The type of the pricing details.
type InvoiceLineItemPricingType string

// List of values that InvoiceLineItemPricingType can take
const (
	InvoiceLineItemPricingTypeLicenseFeeDetails                           InvoiceLineItemPricingType = "license_fee_details"
	InvoiceLineItemPricingTypePriceDetails                                InvoiceLineItemPricingType = "price_details"
	InvoiceLineItemPricingTypeRateCardCustomPricingUnitOverageRateDetails InvoiceLineItemPricingType = "rate_card_custom_pricing_unit_overage_rate_details"
	InvoiceLineItemPricingTypeRateCardRateDetails                         InvoiceLineItemPricingType = "rate_card_rate_details"
)

// Whether this tax is inclusive or exclusive.
type InvoiceLineItemTaxTaxBehavior string

// List of values that InvoiceLineItemTaxTaxBehavior can take
const (
	InvoiceLineItemTaxTaxBehaviorExclusive InvoiceLineItemTaxTaxBehavior = "exclusive"
	InvoiceLineItemTaxTaxBehaviorInclusive InvoiceLineItemTaxTaxBehavior = "inclusive"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type InvoiceLineItemTaxTaxabilityReason string

// List of values that InvoiceLineItemTaxTaxabilityReason can take
const (
	InvoiceLineItemTaxTaxabilityReasonCustomerExempt       InvoiceLineItemTaxTaxabilityReason = "customer_exempt"
	InvoiceLineItemTaxTaxabilityReasonNotAvailable         InvoiceLineItemTaxTaxabilityReason = "not_available"
	InvoiceLineItemTaxTaxabilityReasonNotCollecting        InvoiceLineItemTaxTaxabilityReason = "not_collecting"
	InvoiceLineItemTaxTaxabilityReasonNotSubjectToTax      InvoiceLineItemTaxTaxabilityReason = "not_subject_to_tax"
	InvoiceLineItemTaxTaxabilityReasonNotSupported         InvoiceLineItemTaxTaxabilityReason = "not_supported"
	InvoiceLineItemTaxTaxabilityReasonPortionProductExempt InvoiceLineItemTaxTaxabilityReason = "portion_product_exempt"
	InvoiceLineItemTaxTaxabilityReasonPortionReducedRated  InvoiceLineItemTaxTaxabilityReason = "portion_reduced_rated"
	InvoiceLineItemTaxTaxabilityReasonPortionStandardRated InvoiceLineItemTaxTaxabilityReason = "portion_standard_rated"
	InvoiceLineItemTaxTaxabilityReasonProductExempt        InvoiceLineItemTaxTaxabilityReason = "product_exempt"
	InvoiceLineItemTaxTaxabilityReasonProductExemptHoliday InvoiceLineItemTaxTaxabilityReason = "product_exempt_holiday"
	InvoiceLineItemTaxTaxabilityReasonProportionallyRated  InvoiceLineItemTaxTaxabilityReason = "proportionally_rated"
	InvoiceLineItemTaxTaxabilityReasonReducedRated         InvoiceLineItemTaxTaxabilityReason = "reduced_rated"
	InvoiceLineItemTaxTaxabilityReasonReverseCharge        InvoiceLineItemTaxTaxabilityReason = "reverse_charge"
	InvoiceLineItemTaxTaxabilityReasonStandardRated        InvoiceLineItemTaxTaxabilityReason = "standard_rated"
	InvoiceLineItemTaxTaxabilityReasonTaxableBasisReduced  InvoiceLineItemTaxTaxabilityReason = "taxable_basis_reduced"
	InvoiceLineItemTaxTaxabilityReasonZeroRated            InvoiceLineItemTaxTaxabilityReason = "zero_rated"
)

// The type of tax information.
type InvoiceLineItemTaxType string

// List of values that InvoiceLineItemTaxType can take
const (
	InvoiceLineItemTaxTypeTaxRateDetails InvoiceLineItemTaxType = "tax_rate_details"
)

// Time span for the redeemed discount.
type InvoiceLineItemDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceLineItemDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceLineItemDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons, promotion codes & existing discounts which apply to the line item. Item discounts are applied before invoice discounts. Pass an empty string to remove previously-defined discounts.
type InvoiceLineItemDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceLineItemDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
type InvoiceLineItemPeriodParams struct {
	// The end of the period, which must be greater than or equal to the start. This value is inclusive.
	End *int64 `form:"end" json:"end"`
	// The start of the period. This value is inclusive.
	Start *int64 `form:"start" json:"start"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type InvoiceLineItemPriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-codes), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                         `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []InvoiceLineItemPriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceLineItemPriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceLineItemPriceDataProductDataTaxDetailsParams.
type InvoiceLineItemPriceDataProductDataTaxDetailsParamsUnsetField string

const (
	InvoiceLineItemPriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode InvoiceLineItemPriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceLineItemPriceDataProductDataTaxDetailsParams) AddUnsetField(field InvoiceLineItemPriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type InvoiceLineItemPriceDataProductDataParams struct {
	// The product's description, meant to be displayable to the customer. Use this field to optionally store a long form explanation of the product being sold for your own rendering purposes.
	Description *string `form:"description" json:"description,omitempty"`
	// A list of up to 8 URLs of images for this product, meant to be displayable to the customer.
	Images []*string `form:"images" json:"images,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The product's name, meant to be displayable to the customer.
	Name *string `form:"name" json:"name"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
	TaxDetails *InvoiceLineItemPriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceLineItemPriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
type InvoiceLineItemPriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *InvoiceLineItemPriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// The pricing information for the invoice item.
type InvoiceLineItemPricingParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
}

// Data to find or create a TaxRate object.
//
// Stripe automatically creates or reuses a TaxRate object for each tax amount. If the `tax_rate_data` exactly matches a previous value, Stripe will reuse the TaxRate object. TaxRate objects created automatically by Stripe are immediately archived, do not appear in the line item's `tax_rates`, and cannot be directly added to invoices, payments, or line items.
type InvoiceLineItemTaxAmountTaxRateDataParams struct {
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// An arbitrary string attached to the tax rate for your internal use only. It will not be visible to your customers.
	Description *string `form:"description" json:"description,omitempty"`
	// The display name of the tax rate, which will be shown to users.
	DisplayName *string `form:"display_name" json:"display_name"`
	// This specifies if the tax rate is inclusive or exclusive.
	Inclusive *bool `form:"inclusive" json:"inclusive"`
	// The jurisdiction for the tax rate. You can use this label field for tax reporting purposes. It also appears on your customer's invoice.
	Jurisdiction *string `form:"jurisdiction" json:"jurisdiction,omitempty"`
	// The level of the jurisdiction that imposes this tax rate.
	JurisdictionLevel *string `form:"jurisdiction_level" json:"jurisdiction_level,omitempty"`
	// The statutory tax rate percent. This field accepts decimal values between 0 and 100 inclusive with at most 4 decimal places. To accommodate fixed-amount taxes, set the percentage to zero. Stripe will not display zero percentages on the invoice unless the `amount` of the tax is also zero.
	Percentage *float64 `form:"percentage" json:"percentage"`
	// [ISO 3166-2 subdivision code](https://en.wikipedia.org/wiki/ISO_3166-2:US), without country prefix. For example, "NY" for New York, United States.
	State *string `form:"state" json:"state,omitempty"`
	// The high-level tax type, such as `vat` or `sales_tax`.
	TaxType *string `form:"tax_type" json:"tax_type,omitempty"`
}

// A list of up to 20 tax amounts for this line item. This can be useful if you calculate taxes on your own or use a third-party to calculate them. You cannot set tax amounts if any line item has [tax_rates](https://docs.stripe.com/api/invoice-line-item/bulk#bulk_add_lines-lines-tax_rates) or if the invoice has [default_tax_rates](https://docs.stripe.com/api/invoices/object#invoice_object-default_tax_rates) or uses [automatic tax](https://docs.stripe.com/tax/invoicing). Pass an empty string to remove previously defined tax amounts.
type InvoiceLineItemTaxAmountParams struct {
	// The amount, in cents (or local equivalent), of the tax.
	Amount *int64 `form:"amount" json:"amount"`
	// The reasoning behind this tax, for example, if the product is tax exempt.
	TaxabilityReason *string `form:"taxability_reason" json:"taxability_reason,omitempty"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount *int64 `form:"taxable_amount" json:"taxable_amount"`
	// Data to find or create a TaxRate object.
	//
	// Stripe automatically creates or reuses a TaxRate object for each tax amount. If the `tax_rate_data` exactly matches a previous value, Stripe will reuse the TaxRate object. TaxRate objects created automatically by Stripe are immediately archived, do not appear in the line item's `tax_rates`, and cannot be directly added to invoices, payments, or line items.
	TaxRateData *InvoiceLineItemTaxAmountTaxRateDataParams `form:"tax_rate_data" json:"tax_rate_data"`
}

// Updates an invoice's line item. Some fields, such as tax_amounts, only live on the invoice line item,
// so they can only be updated through this endpoint. Other fields, such as amount, live on both the invoice
// item and the invoice line item, so updates on this endpoint will propagate to the invoice item as well.
// Updating an invoice's line item is only possible before the invoice is finalized.
type InvoiceLineItemParams struct {
	Params `form:"*"`
	// Invoice ID of line item
	Invoice *string `form:"-"` // Included in URL
	// The integer amount in cents (or local equivalent) of the charge to be applied to the upcoming invoice. If you want to apply a credit to the customer's account, pass a negative amount.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// An arbitrary string which you can attach to the invoice item. The description is displayed in the invoice for easy tracking.
	Description *string `form:"description" json:"description,omitempty"`
	// Controls whether discounts apply to this line item. Defaults to false for prorations or negative line items, and true for all other line items. Cannot be set to true for prorations.
	Discountable *bool `form:"discountable" json:"discountable,omitempty"`
	// The coupons, promotion codes & existing discounts which apply to the line item. Item discounts are applied before invoice discounts. Pass an empty string to remove previously-defined discounts.
	Discounts []*InvoiceLineItemDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The IDs of the margins to apply to the line item. When set, the `default_margins` on the invoice do not apply to this line item.
	Margins []*string `form:"margins" json:"margins,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`. For line items whose [parent.type](https://docs.stripe.com/api/invoice-line-item/object#invoice_line_item_object-parent-type) is `subscription_item_details` and that weren't generated from an invoice item, the incoming metadata specified on the request is directly used to set this value, in contrast to line items generated from an invoice item (`parent.type` is `invoice_item_details`, or `parent.subscription_item_details.invoice_item` is set, as for prorations), where any existing metadata on the invoice line is merged with the incoming data.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
	Period *InvoiceLineItemPeriodParams `form:"period" json:"period,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
	PriceData *InvoiceLineItemPriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The pricing information for the invoice item.
	Pricing *InvoiceLineItemPricingParams `form:"pricing" json:"pricing,omitempty"`
	// Non-negative integer. The quantity of units for the line item. Use `quantity_decimal` instead to provide decimal precision. This field will be deprecated in favor of `quantity_decimal` in a future version.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// Non-negative decimal with at most 12 decimal places. The quantity of units for the line item.
	QuantityDecimal *decimal.Decimal `form:"quantity_decimal" json:"quantity_decimal,omitempty"`
	// A list of up to 20 tax amounts for this line item. This can be useful if you calculate taxes on your own or use a third-party to calculate them. You cannot set tax amounts if any line item has [tax_rates](https://docs.stripe.com/api/invoice-line-item/bulk#bulk_add_lines-lines-tax_rates) or if the invoice has [default_tax_rates](https://docs.stripe.com/api/invoices/object#invoice_object-default_tax_rates) or uses [automatic tax](https://docs.stripe.com/tax/invoicing). Pass an empty string to remove previously defined tax amounts.
	TaxAmounts []*InvoiceLineItemTaxAmountParams `form:"tax_amounts" json:"tax_amounts,omitempty"`
	// The tax rates which apply to the line item. When set, the `default_tax_rates` on the invoice do not apply to this line item. Pass an empty string to remove previously-defined tax rates.
	TaxRates    []*string                         `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []InvoiceLineItemParamsUnsetField `form:"-" json:"-"`
}

// InvoiceLineItemParamsUnsetField is the list of fields that can be cleared/unset on InvoiceLineItemParams.
type InvoiceLineItemParamsUnsetField string

const (
	InvoiceLineItemParamsUnsetFieldDiscounts  InvoiceLineItemParamsUnsetField = "discounts"
	InvoiceLineItemParamsUnsetFieldMargins    InvoiceLineItemParamsUnsetField = "margins"
	InvoiceLineItemParamsUnsetFieldMetadata   InvoiceLineItemParamsUnsetField = "metadata"
	InvoiceLineItemParamsUnsetFieldTaxAmounts InvoiceLineItemParamsUnsetField = "tax_amounts"
	InvoiceLineItemParamsUnsetFieldTaxRates   InvoiceLineItemParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceLineItemParams) AddUnsetField(field InvoiceLineItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceLineItemParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceLineItemParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Time span for the redeemed discount.
type InvoiceLineItemUpdateDiscountDiscountEndDurationParams struct {
	// Specifies a type of interval unit. Either `day`, `week`, `month` or `year`.
	Interval *string `form:"interval" json:"interval"`
	// The number of intervals, as an whole number greater than 0. Stripe multiplies this by the interval type to get the overall duration.
	IntervalCount *int64 `form:"interval_count" json:"interval_count"`
}

// Details to determine how long the discount should be applied for.
type InvoiceLineItemUpdateDiscountDiscountEndParams struct {
	// Time span for the redeemed discount.
	Duration *InvoiceLineItemUpdateDiscountDiscountEndDurationParams `form:"duration" json:"duration,omitempty"`
	// A precise Unix timestamp for the discount to end. Must be in the future.
	Timestamp *int64 `form:"timestamp" json:"timestamp,omitempty"`
	// The type of calculation made to determine when the discount ends.
	Type *string `form:"type" json:"type"`
}

// The coupons, promotion codes & existing discounts which apply to the line item. Item discounts are applied before invoice discounts. Pass an empty string to remove previously-defined discounts.
type InvoiceLineItemUpdateDiscountParams struct {
	// ID of the coupon to create a new discount for.
	Coupon *string `form:"coupon" json:"coupon,omitempty"`
	// ID of an existing discount on the object (or one of its ancestors) to reuse.
	Discount *string `form:"discount" json:"discount,omitempty"`
	// Details to determine how long the discount should be applied for.
	DiscountEnd *InvoiceLineItemUpdateDiscountDiscountEndParams `form:"discount_end" json:"discount_end,omitempty"`
	// ID of the promotion code to create a new discount for.
	PromotionCode *string `form:"promotion_code" json:"promotion_code,omitempty"`
}

// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
type InvoiceLineItemUpdatePeriodParams struct {
	// The end of the period, which must be greater than or equal to the start. This value is inclusive.
	End *int64 `form:"end" json:"end"`
	// The start of the period. This value is inclusive.
	Start *int64 `form:"start" json:"start"`
}

// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
type InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParams struct {
	// A tax location ID. Depending on the [tax code](https://docs.stripe.com/tax/tax-codes), this is required, optional, or not supported.
	PerformanceLocation *string `form:"performance_location" json:"performance_location,omitempty"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode     *string                                                               `form:"tax_code" json:"tax_code,omitempty"`
	UnsetFields []InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParams.
type InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParamsUnsetField string

const (
	InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParamsUnsetFieldTaxCode InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParamsUnsetField = "tax_code"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParams) AddUnsetField(field InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
type InvoiceLineItemUpdatePriceDataProductDataParams struct {
	// The product's description, meant to be displayable to the customer. Use this field to optionally store a long form explanation of the product being sold for your own rendering purposes.
	Description *string `form:"description" json:"description,omitempty"`
	// A list of up to 8 URLs of images for this product, meant to be displayable to the customer.
	Images []*string `form:"images" json:"images,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The product's name, meant to be displayable to the customer.
	Name *string `form:"name" json:"name"`
	// A [tax code](https://docs.stripe.com/tax/tax-categories) ID.
	TaxCode *string `form:"tax_code" json:"tax_code,omitempty"`
	// Tax details for this product, including the [tax code](https://docs.stripe.com/tax/tax-codes) and an optional performance location.
	TaxDetails *InvoiceLineItemUpdatePriceDataProductDataTaxDetailsParams `form:"tax_details" json:"tax_details,omitempty"`
	// A label that represents units of this product. When set, this will be included in customers' receipts, invoices, Checkout, and the customer portal.
	UnitLabel *string `form:"unit_label" json:"unit_label,omitempty"`
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceLineItemUpdatePriceDataProductDataParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
type InvoiceLineItemUpdatePriceDataParams struct {
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// The ID of the [Product](https://docs.stripe.com/api/products) that this [Price](https://docs.stripe.com/api/prices) will belong to. One of `product` or `product_data` is required.
	Product *string `form:"product" json:"product,omitempty"`
	// Data used to generate a new [Product](https://docs.stripe.com/api/products) object inline. One of `product` or `product_data` is required.
	ProductData *InvoiceLineItemUpdatePriceDataProductDataParams `form:"product_data" json:"product_data,omitempty"`
	// Only required if a [default tax behavior](https://docs.stripe.com/tax/products-prices-tax-codes-tax-behavior#set-default-tax-behavior) was not provided in the Stripe Tax settings. Specifies whether the price is considered inclusive of taxes or exclusive of taxes. One of `inclusive`, `exclusive`, or `unspecified`. Once specified as either `inclusive` or `exclusive`, it cannot be changed.
	TaxBehavior *string `form:"tax_behavior" json:"tax_behavior,omitempty"`
	// A non-negative integer in cents (or local equivalent) representing how much to charge. One of `unit_amount` or `unit_amount_decimal` is required.
	UnitAmount *int64 `form:"unit_amount" json:"unit_amount,omitempty"`
	// Same as `unit_amount`, but accepts a decimal value in cents (or local equivalent) with at most 12 decimal places. Only one of `unit_amount` and `unit_amount_decimal` can be set.
	UnitAmountDecimal *decimal.Decimal `form:"unit_amount_decimal" json:"unit_amount_decimal,omitempty"`
}

// The pricing information for the invoice item.
type InvoiceLineItemUpdatePricingParams struct {
	// The ID of the price object.
	Price *string `form:"price" json:"price,omitempty"`
}

// Data to find or create a TaxRate object.
//
// Stripe automatically creates or reuses a TaxRate object for each tax amount. If the `tax_rate_data` exactly matches a previous value, Stripe will reuse the TaxRate object. TaxRate objects created automatically by Stripe are immediately archived, do not appear in the line item's `tax_rates`, and cannot be directly added to invoices, payments, or line items.
type InvoiceLineItemUpdateTaxAmountTaxRateDataParams struct {
	// Two-letter country code ([ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2)).
	Country *string `form:"country" json:"country,omitempty"`
	// An arbitrary string attached to the tax rate for your internal use only. It will not be visible to your customers.
	Description *string `form:"description" json:"description,omitempty"`
	// The display name of the tax rate, which will be shown to users.
	DisplayName *string `form:"display_name" json:"display_name"`
	// This specifies if the tax rate is inclusive or exclusive.
	Inclusive *bool `form:"inclusive" json:"inclusive"`
	// The jurisdiction for the tax rate. You can use this label field for tax reporting purposes. It also appears on your customer's invoice.
	Jurisdiction *string `form:"jurisdiction" json:"jurisdiction,omitempty"`
	// The level of the jurisdiction that imposes this tax rate.
	JurisdictionLevel *string `form:"jurisdiction_level" json:"jurisdiction_level,omitempty"`
	// The statutory tax rate percent. This field accepts decimal values between 0 and 100 inclusive with at most 4 decimal places. To accommodate fixed-amount taxes, set the percentage to zero. Stripe will not display zero percentages on the invoice unless the `amount` of the tax is also zero.
	Percentage *float64 `form:"percentage" json:"percentage"`
	// [ISO 3166-2 subdivision code](https://en.wikipedia.org/wiki/ISO_3166-2:US), without country prefix. For example, "NY" for New York, United States.
	State *string `form:"state" json:"state,omitempty"`
	// The high-level tax type, such as `vat` or `sales_tax`.
	TaxType *string `form:"tax_type" json:"tax_type,omitempty"`
}

// A list of up to 20 tax amounts for this line item. This can be useful if you calculate taxes on your own or use a third-party to calculate them. You cannot set tax amounts if any line item has [tax_rates](https://docs.stripe.com/api/invoice-line-item/bulk#bulk_add_lines-lines-tax_rates) or if the invoice has [default_tax_rates](https://docs.stripe.com/api/invoices/object#invoice_object-default_tax_rates) or uses [automatic tax](https://docs.stripe.com/tax/invoicing). Pass an empty string to remove previously defined tax amounts.
type InvoiceLineItemUpdateTaxAmountParams struct {
	// The amount, in cents (or local equivalent), of the tax.
	Amount *int64 `form:"amount" json:"amount"`
	// The reasoning behind this tax, for example, if the product is tax exempt.
	TaxabilityReason *string `form:"taxability_reason" json:"taxability_reason,omitempty"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount *int64 `form:"taxable_amount" json:"taxable_amount"`
	// Data to find or create a TaxRate object.
	//
	// Stripe automatically creates or reuses a TaxRate object for each tax amount. If the `tax_rate_data` exactly matches a previous value, Stripe will reuse the TaxRate object. TaxRate objects created automatically by Stripe are immediately archived, do not appear in the line item's `tax_rates`, and cannot be directly added to invoices, payments, or line items.
	TaxRateData *InvoiceLineItemUpdateTaxAmountTaxRateDataParams `form:"tax_rate_data" json:"tax_rate_data"`
}

// Updates an invoice's line item. Some fields, such as tax_amounts, only live on the invoice line item,
// so they can only be updated through this endpoint. Other fields, such as amount, live on both the invoice
// item and the invoice line item, so updates on this endpoint will propagate to the invoice item as well.
// Updating an invoice's line item is only possible before the invoice is finalized.
type InvoiceLineItemUpdateParams struct {
	Params `form:"*"`
	// Invoice ID of line item
	Invoice *string `form:"-"` // Included in URL
	// The integer amount in cents (or local equivalent) of the charge to be applied to the upcoming invoice. If you want to apply a credit to the customer's account, pass a negative amount.
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// An arbitrary string which you can attach to the invoice item. The description is displayed in the invoice for easy tracking.
	Description *string `form:"description" json:"description,omitempty"`
	// Controls whether discounts apply to this line item. Defaults to false for prorations or negative line items, and true for all other line items. Cannot be set to true for prorations.
	Discountable *bool `form:"discountable" json:"discountable,omitempty"`
	// The coupons, promotion codes & existing discounts which apply to the line item. Item discounts are applied before invoice discounts. Pass an empty string to remove previously-defined discounts.
	Discounts []*InvoiceLineItemUpdateDiscountParams `form:"discounts" json:"discounts,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The IDs of the margins to apply to the line item. When set, the `default_margins` on the invoice do not apply to this line item.
	Margins []*string `form:"margins" json:"margins,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`. For line items whose [parent.type](https://docs.stripe.com/api/invoice-line-item/object#invoice_line_item_object-parent-type) is `subscription_item_details` and that weren't generated from an invoice item, the incoming metadata specified on the request is directly used to set this value, in contrast to line items generated from an invoice item (`parent.type` is `invoice_item_details`, or `parent.subscription_item_details.invoice_item` is set, as for prorations), where any existing metadata on the invoice line is merged with the incoming data.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The period associated with this invoice item. When set to different values, the period will be rendered on the invoice. If you have [Stripe Revenue Recognition](https://docs.stripe.com/revenue-recognition) enabled, the period will be used to recognize and defer revenue. See the [Revenue Recognition documentation](https://docs.stripe.com/revenue-recognition/methodology/subscriptions-and-invoicing) for details.
	Period *InvoiceLineItemUpdatePeriodParams `form:"period" json:"period,omitempty"`
	// Data used to generate a new [Price](https://docs.stripe.com/api/prices) object inline.
	PriceData *InvoiceLineItemUpdatePriceDataParams `form:"price_data" json:"price_data,omitempty"`
	// The pricing information for the invoice item.
	Pricing *InvoiceLineItemUpdatePricingParams `form:"pricing" json:"pricing,omitempty"`
	// Non-negative integer. The quantity of units for the line item. Use `quantity_decimal` instead to provide decimal precision. This field will be deprecated in favor of `quantity_decimal` in a future version.
	Quantity *int64 `form:"quantity" json:"quantity,omitempty"`
	// Non-negative decimal with at most 12 decimal places. The quantity of units for the line item.
	QuantityDecimal *decimal.Decimal `form:"quantity_decimal" json:"quantity_decimal,omitempty"`
	// A list of up to 20 tax amounts for this line item. This can be useful if you calculate taxes on your own or use a third-party to calculate them. You cannot set tax amounts if any line item has [tax_rates](https://docs.stripe.com/api/invoice-line-item/bulk#bulk_add_lines-lines-tax_rates) or if the invoice has [default_tax_rates](https://docs.stripe.com/api/invoices/object#invoice_object-default_tax_rates) or uses [automatic tax](https://docs.stripe.com/tax/invoicing). Pass an empty string to remove previously defined tax amounts.
	TaxAmounts []*InvoiceLineItemUpdateTaxAmountParams `form:"tax_amounts" json:"tax_amounts,omitempty"`
	// The tax rates which apply to the line item. When set, the `default_tax_rates` on the invoice do not apply to this line item. Pass an empty string to remove previously-defined tax rates.
	TaxRates    []*string                               `form:"tax_rates" json:"tax_rates,omitempty"`
	UnsetFields []InvoiceLineItemUpdateParamsUnsetField `form:"-" json:"-"`
}

// InvoiceLineItemUpdateParamsUnsetField is the list of fields that can be cleared/unset on InvoiceLineItemUpdateParams.
type InvoiceLineItemUpdateParamsUnsetField string

const (
	InvoiceLineItemUpdateParamsUnsetFieldDiscounts  InvoiceLineItemUpdateParamsUnsetField = "discounts"
	InvoiceLineItemUpdateParamsUnsetFieldMargins    InvoiceLineItemUpdateParamsUnsetField = "margins"
	InvoiceLineItemUpdateParamsUnsetFieldMetadata   InvoiceLineItemUpdateParamsUnsetField = "metadata"
	InvoiceLineItemUpdateParamsUnsetFieldTaxAmounts InvoiceLineItemUpdateParamsUnsetField = "tax_amounts"
	InvoiceLineItemUpdateParamsUnsetFieldTaxRates   InvoiceLineItemUpdateParamsUnsetField = "tax_rates"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceLineItemUpdateParams) AddUnsetField(field InvoiceLineItemUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceLineItemUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceLineItemUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// The amount of discount calculated per discount for this line item.
type InvoiceLineItemDiscountAmount struct {
	// The amount, in cents (or local equivalent), of the discount.
	Amount int64 `json:"amount"`
	// The discount that was applied to get this discount amount.
	Discount *Discount `json:"discount"`
}

// The amount of margin calculated per margin for this line item.
type InvoiceLineItemMarginAmount struct {
	// The amount, in cents (or local equivalent), of the reduction in line item amount.
	Amount int64 `json:"amount"`
	// The margin that was applied to get this margin amount.
	Margin *Margin `json:"margin"`
}

// The saved source term followed by applied override terms, or null when references were not recorded.
type InvoiceLineItemParentContractDetailsTerm struct {
	// Whether the term supplies the source price or an applied override.
	Role InvoiceLineItemParentContractDetailsTermRole `json:"role"`
	// The contract term applied to this item.
	Term string `json:"term"`
}

// Details about the contract that generated this line item
type InvoiceLineItemParentContractDetails struct {
	// The contract that generated this line item
	Contract string `json:"contract"`
	// The invoice item that generated this line item
	InvoiceItem string `json:"invoice_item"`
	// The saved source term followed by applied override terms, or null when references were not recorded.
	Terms []*InvoiceLineItemParentContractDetailsTerm `json:"terms"`
}

// For a credit proration `line_item`, the original debit line_items to which the credit proration applies.
type InvoiceLineItemParentInvoiceItemDetailsProrationDetailsCreditedItems struct {
	// Invoice containing the credited invoice line items
	Invoice string `json:"invoice"`
	// Credited invoice line items
	InvoiceLineItems []string `json:"invoice_line_items"`
}

// Additional details for proration line items
type InvoiceLineItemParentInvoiceItemDetailsProrationDetails struct {
	// For a credit proration `line_item`, the original debit line_items to which the credit proration applies.
	CreditedItems *InvoiceLineItemParentInvoiceItemDetailsProrationDetailsCreditedItems `json:"credited_items"`
}

// Details about the invoice item that generated this line item
type InvoiceLineItemParentInvoiceItemDetails struct {
	// The invoice item that generated this line item
	InvoiceItem string `json:"invoice_item"`
	// Whether this is a proration
	Proration bool `json:"proration"`
	// Additional details for proration line items
	ProrationDetails *InvoiceLineItemParentInvoiceItemDetailsProrationDetails `json:"proration_details"`
	// The subscription that the invoice item belongs to
	Subscription string `json:"subscription"`
}

// Details about the pricing plan subscription that generated this line item
type InvoiceLineItemParentPricingPlanSubscriptionDetails struct {
	// The invoice item that generated this line item
	InvoiceItem string `json:"invoice_item"`
	// The pricing plan subscription that manages this charge
	PricingPlanSubscription string `json:"pricing_plan_subscription"`
	// The pricing plan version at the time this charge was generated
	PricingPlanVersion string `json:"pricing_plan_version"`
}

// Details about the rate card subscription that generated this line item
type InvoiceLineItemParentRateCardSubscriptionDetails struct {
	// The invoice item that generated this line item
	InvoiceItem string `json:"invoice_item"`
	// The rate card subscription that generated this line item
	RateCardSubscription string `json:"rate_card_subscription"`
	// The rate card version at the time this line item was generated
	RateCardVersion string `json:"rate_card_version"`
}

// For a credit proration `line_item`, the original debit line_items to which the credit proration applies.
type InvoiceLineItemParentScheduleDetailsProrationDetailsCreditedItems struct {
	// Invoice containing the credited invoice line items
	Invoice string `json:"invoice"`
	// Credited invoice line items
	InvoiceLineItems []string `json:"invoice_line_items"`
}

// Additional details for proration line items.
type InvoiceLineItemParentScheduleDetailsProrationDetails struct {
	// For a credit proration `line_item`, the original debit line_items to which the credit proration applies.
	CreditedItems *InvoiceLineItemParentScheduleDetailsProrationDetailsCreditedItems `json:"credited_items"`
}

// Details about the subscription schedule that generated this line item
type InvoiceLineItemParentScheduleDetails struct {
	// The invoice item that generated this line item.
	InvoiceItem string `json:"invoice_item"`
	// Whether this is a proration.
	Proration bool `json:"proration"`
	// Additional details for proration line items.
	ProrationDetails *InvoiceLineItemParentScheduleDetailsProrationDetails `json:"proration_details"`
	// The subscription schedule that generated this line item.
	Schedule string `json:"schedule"`
	// The subscription that the schedule belongs to.
	Subscription string `json:"subscription"`
}

// For a credit proration `line_item`, the original debit line_items to which the credit proration applies.
type InvoiceLineItemParentSubscriptionItemDetailsProrationDetailsCreditedItems struct {
	// Invoice containing the credited invoice line items
	Invoice string `json:"invoice"`
	// Credited invoice line items
	InvoiceLineItems []string `json:"invoice_line_items"`
}

// Additional details for proration line items
type InvoiceLineItemParentSubscriptionItemDetailsProrationDetails struct {
	// For a credit proration `line_item`, the original debit line_items to which the credit proration applies.
	CreditedItems *InvoiceLineItemParentSubscriptionItemDetailsProrationDetailsCreditedItems `json:"credited_items"`
}

// Details about the subscription item that generated this line item
type InvoiceLineItemParentSubscriptionItemDetails struct {
	// The invoice item that generated this line item
	InvoiceItem string `json:"invoice_item"`
	// Whether this is a proration
	Proration bool `json:"proration"`
	// Additional details for proration line items
	ProrationDetails *InvoiceLineItemParentSubscriptionItemDetailsProrationDetails `json:"proration_details"`
	// The subscription that the subscription item belongs to
	Subscription string `json:"subscription"`
	// The subscription item that generated this line item
	SubscriptionItem string `json:"subscription_item"`
}

// The parent that generated this line item.
type InvoiceLineItemParent struct {
	// Details about the contract that generated this line item
	ContractDetails *InvoiceLineItemParentContractDetails `json:"contract_details,omitempty"`
	// Details about the invoice item that generated this line item
	InvoiceItemDetails *InvoiceLineItemParentInvoiceItemDetails `json:"invoice_item_details"`
	// Details about the pricing plan subscription that generated this line item
	PricingPlanSubscriptionDetails *InvoiceLineItemParentPricingPlanSubscriptionDetails `json:"pricing_plan_subscription_details,omitempty"`
	// Details about the rate card subscription that generated this line item
	RateCardSubscriptionDetails *InvoiceLineItemParentRateCardSubscriptionDetails `json:"rate_card_subscription_details,omitempty"`
	// Details about the subscription schedule that generated this line item
	ScheduleDetails *InvoiceLineItemParentScheduleDetails `json:"schedule_details,omitempty"`
	// Details about the subscription item that generated this line item
	SubscriptionItemDetails *InvoiceLineItemParentSubscriptionItemDetails `json:"subscription_item_details"`
	// The type of parent that generated this line item
	Type InvoiceLineItemParentType `json:"type"`
}

// Contains pretax credit amounts (ex: discount, credit grants, etc) that apply to this line item.
type InvoiceLineItemPretaxCreditAmount struct {
	// The amount, in cents (or local equivalent), of the pretax credit amount.
	Amount int64 `json:"amount"`
	// The credit balance transaction that was applied to get this pretax credit amount.
	CreditBalanceTransaction *BillingCreditBalanceTransaction `json:"credit_balance_transaction,omitempty"`
	// The discount that was applied to get this pretax credit amount.
	Discount *Discount `json:"discount,omitempty"`
	// The margin that was applied to get this pretax credit amount.
	Margin *Margin `json:"margin,omitempty"`
	// Type of the pretax credit amount referenced.
	Type InvoiceLineItemPretaxCreditAmountType `json:"type"`
}
type InvoiceLineItemPricingLicenseFeeDetails struct {
	// The ID of the licensed item this item is associated with
	LicensedItem string `json:"licensed_item"`
	// The ID of the license fee this item is associated with
	LicenseFee string `json:"license_fee"`
	// The version of the license fee this item is associated with
	LicenseFeeVersion string `json:"license_fee_version"`
}
type InvoiceLineItemPricingPriceDetails struct {
	// The ID of the price this item is associated with.
	Price *Price `json:"price"`
	// The ID of the product this item is associated with.
	Product string `json:"product"`
}
type InvoiceLineItemPricingRateCardCustomPricingUnitOverageRateDetails struct {
	// The ID of the custom pricing unit this item is associated with
	CustomPricingUnit string `json:"custom_pricing_unit"`
	// The ID of the custom pricing unit overage rate this item is associated with
	CustomPricingUnitOverageRate string `json:"custom_pricing_unit_overage_rate"`
	// The ID of the one-time item this custom pricing unit overage rate is associated with
	OneTimeItem string `json:"one_time_item"`
	// The ID of the rate card this item is associated with
	RateCard string `json:"rate_card"`
}
type InvoiceLineItemPricingRateCardRateDetails struct {
	// The ID of billable item this item is associated with
	MeteredItem string `json:"metered_item"`
	// The ID of the rate card this item is associated with
	RateCard string `json:"rate_card"`
	// The ID of the rate card rate this item is associated with
	RateCardRate string `json:"rate_card_rate"`
}

// The pricing information of the line item.
type InvoiceLineItemPricing struct {
	LicenseFeeDetails                           *InvoiceLineItemPricingLicenseFeeDetails                           `json:"license_fee_details,omitempty"`
	PriceDetails                                *InvoiceLineItemPricingPriceDetails                                `json:"price_details,omitempty"`
	RateCardCustomPricingUnitOverageRateDetails *InvoiceLineItemPricingRateCardCustomPricingUnitOverageRateDetails `json:"rate_card_custom_pricing_unit_overage_rate_details,omitempty"`
	RateCardRateDetails                         *InvoiceLineItemPricingRateCardRateDetails                         `json:"rate_card_rate_details,omitempty"`
	// The type of the pricing details.
	Type InvoiceLineItemPricingType `json:"type"`
	// The unit amount (in the `currency` specified) of the item which contains a decimal value with at most 12 decimal places.
	UnitAmountDecimal decimal.Decimal `json:"unit_amount_decimal"`
}

// The tax calculation identifiers of the line item.
type InvoiceLineItemTaxCalculationReference struct {
	// The calculation identifier for tax calculation response.
	CalculationID string `json:"calculation_id"`
	// The calculation identifier for tax calculation response line item.
	CalculationItemID string `json:"calculation_item_id"`
}

// Additional details about the tax rate. Only present when `type` is `tax_rate_details`.
type InvoiceLineItemTaxTaxRateDetails struct {
	// ID of the tax rate
	TaxRate *TaxRate `json:"tax_rate"`
}

// The tax information of the line item.
type InvoiceLineItemTax struct {
	// The amount of the tax, in cents (or local equivalent).
	Amount int64 `json:"amount"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason InvoiceLineItemTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
	// Whether this tax is inclusive or exclusive.
	TaxBehavior InvoiceLineItemTaxTaxBehavior `json:"tax_behavior"`
	// Additional details about the tax rate. Only present when `type` is `tax_rate_details`.
	TaxRateDetails *InvoiceLineItemTaxTaxRateDetails `json:"tax_rate_details"`
	// The type of tax information.
	Type InvoiceLineItemTaxType `json:"type"`
}

// Invoice Line Items represent the individual lines within an [invoice](https://docs.stripe.com/api/invoices) and only exist within the context of an invoice.
//
// Each line item is backed by either an [invoice item](https://docs.stripe.com/api/invoiceitems) or a [subscription item](https://docs.stripe.com/api/subscription_items).
type InvoiceLineItem struct {
	APIResource
	// The amount, in cents (or local equivalent).
	Amount int64 `json:"amount"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// If true, discounts will apply to this line item. Always false for prorations.
	Discountable bool `json:"discountable"`
	// The amount of discount calculated per discount for this line item.
	DiscountAmounts []*InvoiceLineItemDiscountAmount `json:"discount_amounts"`
	// The discounts applied to the invoice line item. Line item discounts are applied before invoice discounts. Use `expand[]=discounts` to expand each discount.
	Discounts []*Discount `json:"discounts"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// The ID of the invoice that contains this line item.
	Invoice string `json:"invoice"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// The amount of margin calculated per margin for this line item.
	MarginAmounts []*InvoiceLineItemMarginAmount `json:"margin_amounts,omitempty"`
	// The margins applied to the line item. When set, the `default_margins` on the invoice do not apply to the line item. Use `expand[]=margins` to expand each margin.
	Margins []*Margin `json:"margins,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Note that for line items whose `parent.type` is `subscription_item_details` and that weren't generated from an invoice item (`parent.subscription_item_details.invoice_item` is null), `metadata` reflects the current metadata from the subscription associated with the line item, unless the invoice line was directly updated with different metadata after creation.
	Metadata map[string]string `json:"metadata"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The parent that generated this line item.
	Parent *InvoiceLineItemParent `json:"parent"`
	Period *Period                `json:"period"`
	// Contains pretax credit amounts (ex: discount, credit grants, etc) that apply to this line item.
	PretaxCreditAmounts []*InvoiceLineItemPretaxCreditAmount `json:"pretax_credit_amounts"`
	// The pricing information of the line item.
	Pricing *InvoiceLineItemPricing `json:"pricing"`
	// Quantity of units for the invoice line item in integer format, with any decimal precision truncated. For the line item's full-precision decimal quantity, use `quantity_decimal`. This field will be deprecated in favor of `quantity_decimal` in a future version. If the line item is a proration or subscription, the quantity of the subscription that the proration was computed for.
	Quantity int64 `json:"quantity"`
	// Non-negative decimal with at most 12 decimal places. The quantity of units for the line item.
	QuantityDecimal decimal.Decimal `json:"quantity_decimal"`
	Subscription    *Subscription   `json:"subscription"`
	// The subtotal of the line item, in cents (or local equivalent), before any discounts or taxes.
	Subtotal int64 `json:"subtotal"`
	// The tax calculation identifiers of the line item.
	TaxCalculationReference *InvoiceLineItemTaxCalculationReference `json:"tax_calculation_reference,omitempty"`
	// The tax information of the line item.
	Taxes []*InvoiceLineItemTax `json:"taxes"`
}

// Period is a structure representing a start and end dates.
type Period struct {
	End   int64 `json:"end"`
	Start int64 `json:"start"`
}

// InvoiceLineItemList is a list of InvoiceLineItems as retrieved from a list endpoint.
type InvoiceLineItemList struct {
	APIResource
	ListMeta
	Data []*InvoiceLineItem `json:"data"`
}
