//
//
// File generated from our OpenAPI spec
//
//

package stripe

import "encoding/json"

// Indicates whether this object and its related objects have been redacted or not.
type CustomerRedactionStatus string

// List of values that CustomerRedactionStatus can take
const (
	CustomerRedactionStatusProcessing CustomerRedactionStatus = "processing"
	CustomerRedactionStatusRedacted   CustomerRedactionStatus = "redacted"
	CustomerRedactionStatusValidated  CustomerRedactionStatus = "validated"
)

// Surfaces if automatic tax computation is possible given the current customer location information.
type CustomerTaxAutomaticTax string

// List of values that CustomerTaxAutomaticTax can take
const (
	CustomerTaxAutomaticTaxFailed               CustomerTaxAutomaticTax = "failed"
	CustomerTaxAutomaticTaxNotCollecting        CustomerTaxAutomaticTax = "not_collecting"
	CustomerTaxAutomaticTaxSupported            CustomerTaxAutomaticTax = "supported"
	CustomerTaxAutomaticTaxUnrecognizedLocation CustomerTaxAutomaticTax = "unrecognized_location"
)

// The data source used to infer the customer's location.
type CustomerTaxLocationSource string

// List of values that CustomerTaxLocationSource can take
const (
	CustomerTaxLocationSourceBillingAddress      CustomerTaxLocationSource = "billing_address"
	CustomerTaxLocationSourceIPAddress           CustomerTaxLocationSource = "ip_address"
	CustomerTaxLocationSourcePaymentMethod       CustomerTaxLocationSource = "payment_method"
	CustomerTaxLocationSourceShippingDestination CustomerTaxLocationSource = "shipping_destination"
)

// The tax calculation provider used for location resolution. Defaults to `stripe` when not using a [third-party provider](https://docs.stripe.com/tax/third-party-apps).
type CustomerTaxProvider string

// List of values that CustomerTaxProvider can take
const (
	CustomerTaxProviderAnrok   CustomerTaxProvider = "anrok"
	CustomerTaxProviderAvalara CustomerTaxProvider = "avalara"
	CustomerTaxProviderSphere  CustomerTaxProvider = "sphere"
	CustomerTaxProviderStripe  CustomerTaxProvider = "stripe"
)

// Describes the customer's tax exemption status, which is `none`, `exempt`, or `reverse`. When set to `reverse`, invoice and receipt PDFs include the following text: **"Reverse charge"**.
type CustomerTaxExempt string

// List of values that CustomerTaxExempt can take
const (
	CustomerTaxExemptExempt  CustomerTaxExempt = "exempt"
	CustomerTaxExemptNone    CustomerTaxExempt = "none"
	CustomerTaxExemptReverse CustomerTaxExempt = "reverse"
)

// Permanently deletes a customer. It cannot be undone. Also immediately cancels any active subscriptions on the customer.
type CustomerParams struct {
	Params `form:"*"`
	// The customer's address. Learn about [country-specific requirements for calculating tax](https://docs.stripe.com/invoicing/taxes?dashboard-or-api=dashboard#set-up-customer).
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// An integer amount in cents (or local equivalent) that represents the customer's current balance, which affect the customer's future invoices. A negative amount represents a credit that decreases the amount due on an invoice; a positive amount increases the amount due on an invoice.
	Balance *int64 `form:"balance" json:"balance,omitempty"`
	// The customer's business name. This may be up to *150 characters*.
	BusinessName *string `form:"business_name" json:"business_name,omitempty"`
	// Balance information and default balance settings for this customer.
	CashBalance *CustomerCashBalanceParams `form:"cash_balance" json:"cash_balance,omitempty"`
	// If you are using payment methods created via the PaymentMethods API, see the [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/update#update_customer-invoice_settings-default_payment_method) parameter.
	//
	// Provide the ID of a payment source already attached to this customer to make it this customer's default payment source.
	//
	// If you want to add a new payment source and make it the default, see the [source](https://docs.stripe.com/api/customers/update#update_customer-source) property.
	DefaultSource *string `form:"default_source" json:"default_source,omitempty"`
	// An arbitrary string that you can attach to a customer object. It is displayed alongside the customer in the dashboard.
	Description *string `form:"description" json:"description,omitempty"`
	// Customer's email address. It's displayed alongside the customer in your dashboard and can be useful for searching and tracking. This may be up to *512 characters*.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The customer's full name. This may be up to *150 characters*.
	IndividualName *string `form:"individual_name" json:"individual_name,omitempty"`
	// The prefix for the customer used to generate unique invoice numbers. Must be 1–12 uppercase letters or numbers.
	InvoicePrefix *string `form:"invoice_prefix" json:"invoice_prefix,omitempty"`
	// Default invoice settings for this customer.
	InvoiceSettings *CustomerInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// Advertising attribution information for this customer. Up to 10 attributions are supported, and they can only be set once.
	MarketingAttributions []*CustomerMarketingAttributionParams `form:"marketing_attributions" json:"marketing_attributions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The customer's full name or business name.
	Name *string `form:"name" json:"name,omitempty"`
	// The sequence to be used on the customer's next invoice. Defaults to 1.
	NextInvoiceSequence *int64  `form:"next_invoice_sequence" json:"next_invoice_sequence,omitempty"`
	PaymentMethod       *string `form:"payment_method" json:"payment_method,omitempty"`
	// The customer's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Customer's preferred languages, ordered by preference.
	PreferredLocales []*string `form:"preferred_locales" json:"preferred_locales,omitempty"`
	// The customer's shipping information. Appears on invoices emailed to this customer.
	Shipping *CustomerShippingParams `form:"shipping" json:"shipping,omitempty"`
	Source   *string                 `form:"source" json:"source,omitempty"`
	// Tax details about the customer.
	Tax *CustomerTaxParams `form:"tax" json:"tax,omitempty"`
	// The customer's tax exemption. One of `none`, `exempt`, or `reverse`.
	TaxExempt *string `form:"tax_exempt" json:"tax_exempt,omitempty"`
	// The customer's tax IDs.
	TaxIDData []*CustomerTaxIDDataParams `form:"tax_id_data" json:"tax_id_data,omitempty"`
	// ID of the test clock to attach to the customer. By default, you can attach up to three customers to each test clock. See [test clock limits](https://docs.stripe.com/billing/testing/test-clocks/api-advanced-usage#restrictions).
	TestClock   *string                    `form:"test_clock" json:"test_clock,omitempty"`
	Validate    *bool                      `form:"validate" json:"validate,omitempty"`
	UnsetFields []CustomerParamsUnsetField `form:"-" json:"-"`
}

// CustomerParamsUnsetField is the list of fields that can be cleared/unset on CustomerParams.
type CustomerParamsUnsetField string

const (
	CustomerParamsUnsetFieldAddress        CustomerParamsUnsetField = "address"
	CustomerParamsUnsetFieldBusinessName   CustomerParamsUnsetField = "business_name"
	CustomerParamsUnsetFieldIndividualName CustomerParamsUnsetField = "individual_name"
	CustomerParamsUnsetFieldMetadata       CustomerParamsUnsetField = "metadata"
	CustomerParamsUnsetFieldShipping       CustomerParamsUnsetField = "shipping"
	CustomerParamsUnsetFieldTaxExempt      CustomerParamsUnsetField = "tax_exempt"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerParams) AddUnsetField(field CustomerParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CustomerParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CustomerParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings controlling the behavior of the customer's cash balance,
// such as reconciliation of funds received.
type CustomerCashBalanceSettingsParams struct {
	// Controls how funds transferred by the customer are applied to payment intents and invoices. Valid options are `automatic`, `manual`, or `merchant_default`. For more information about these reconciliation modes, see [Reconciliation](https://docs.stripe.com/payments/customer-balance/reconciliation).
	ReconciliationMode *string `form:"reconciliation_mode" json:"reconciliation_mode,omitempty"`
}

// Balance information and default balance settings for this customer.
type CustomerCashBalanceParams struct {
	// Settings controlling the behavior of the customer's cash balance,
	// such as reconciliation of funds received.
	Settings *CustomerCashBalanceSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The list of up to 4 default custom fields to be displayed on invoices for this customer. When updating, pass an empty string to remove previously-defined fields.
type CustomerInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// Default options for invoice PDF rendering for this customer.
type CustomerInvoiceSettingsRenderingOptionsParams struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs. One of `exclude_tax` or `include_inclusive_tax`. `include_inclusive_tax` will include inclusive tax (and exclude exclusive tax) in invoice PDF amounts. `exclude_tax` will exclude all tax (inclusive and exclusive alike) from invoice PDF amounts.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// ID of the invoice rendering template to use for future invoices.
	Template    *string                                                   `form:"template" json:"template,omitempty"`
	UnsetFields []CustomerInvoiceSettingsRenderingOptionsParamsUnsetField `form:"-" json:"-"`
}

// CustomerInvoiceSettingsRenderingOptionsParamsUnsetField is the list of fields that can be cleared/unset on CustomerInvoiceSettingsRenderingOptionsParams.
type CustomerInvoiceSettingsRenderingOptionsParamsUnsetField string

const (
	CustomerInvoiceSettingsRenderingOptionsParamsUnsetFieldAmountTaxDisplay CustomerInvoiceSettingsRenderingOptionsParamsUnsetField = "amount_tax_display"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerInvoiceSettingsRenderingOptionsParams) AddUnsetField(field CustomerInvoiceSettingsRenderingOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Default invoice settings for this customer.
type CustomerInvoiceSettingsParams struct {
	// The list of up to 4 default custom fields to be displayed on invoices for this customer. When updating, pass an empty string to remove previously-defined fields.
	CustomFields []*CustomerInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// ID of a payment method that's attached to the customer, to be used as the customer's default payment method for subscriptions and invoices.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// Default footer to be displayed on invoices for this customer.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Default options for invoice PDF rendering for this customer.
	RenderingOptions *CustomerInvoiceSettingsRenderingOptionsParams `form:"rendering_options" json:"rendering_options,omitempty"`
	UnsetFields      []CustomerInvoiceSettingsParamsUnsetField      `form:"-" json:"-"`
}

// CustomerInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on CustomerInvoiceSettingsParams.
type CustomerInvoiceSettingsParamsUnsetField string

const (
	CustomerInvoiceSettingsParamsUnsetFieldCustomFields     CustomerInvoiceSettingsParamsUnsetField = "custom_fields"
	CustomerInvoiceSettingsParamsUnsetFieldRenderingOptions CustomerInvoiceSettingsParamsUnsetField = "rendering_options"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerInvoiceSettingsParams) AddUnsetField(field CustomerInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Information used when sending conversions to an advertising platform.
type CustomerMarketingAttributionAdConversionParams struct {
	// Whether the customer consented to sending conversion data to an advertising platform.
	ConsentCollected *bool `form:"consent_collected" json:"consent_collected"`
	// The URL of the web page where the customer converted.
	SourceURL *string `form:"source_url" json:"source_url,omitempty"`
	// The user agent of the browser where the customer converted.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Advertising attribution information for this customer. Up to 10 attributions are supported, and they can only be set once.
type CustomerMarketingAttributionParams struct {
	// Information used when sending conversions to an advertising platform.
	AdConversion *CustomerMarketingAttributionAdConversionParams `form:"ad_conversion" json:"ad_conversion,omitempty"`
	// The advertising platform's click identifier.
	ClickID *string `form:"click_id" json:"click_id,omitempty"`
	// The Unix timestamp when the advertising interaction occurred.
	OccurredAt *int64 `form:"occurred_at" json:"occurred_at,omitempty"`
	// The advertising group ID from the `utm_adgroup` parameter.
	UtmAdgroup *string `form:"utm_adgroup" json:"utm_adgroup,omitempty"`
	// The advertising content identifier from the `utm_content` parameter.
	UtmContent *string `form:"utm_content" json:"utm_content,omitempty"`
	// The advertising campaign ID from the `utm_id` parameter.
	UtmID *string `form:"utm_id" json:"utm_id,omitempty"`
	// The marketing medium from the `utm_medium` parameter.
	UtmMedium *string `form:"utm_medium" json:"utm_medium,omitempty"`
	// The referral source from the `utm_source` parameter.
	UtmSource *string `form:"utm_source" json:"utm_source,omitempty"`
	// The paid search term from the `utm_term` parameter.
	UtmTerm *string `form:"utm_term" json:"utm_term,omitempty"`
}

// The customer's shipping information. Appears on invoices emailed to this customer.
type CustomerShippingParams struct {
	// Customer shipping address.
	Address *AddressParams `form:"address" json:"address"`
	// Customer name.
	Name *string `form:"name" json:"name"`
	// Customer phone (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Tax details about the customer.
type CustomerTaxParams struct {
	// A recent IP address of the customer used for tax reporting and tax location inference. Stripe recommends updating the IP address when a new PaymentMethod is attached or the address field on the customer is updated. We recommend against updating this field more frequently since it could result in unexpected tax location/reporting outcomes.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// A flag that indicates when Stripe should validate the customer tax location. Defaults to `deferred`.
	ValidateLocation *string                       `form:"validate_location" json:"validate_location,omitempty"`
	UnsetFields      []CustomerTaxParamsUnsetField `form:"-" json:"-"`
}

// CustomerTaxParamsUnsetField is the list of fields that can be cleared/unset on CustomerTaxParams.
type CustomerTaxParamsUnsetField string

const (
	CustomerTaxParamsUnsetFieldIPAddress CustomerTaxParamsUnsetField = "ip_address"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerTaxParams) AddUnsetField(field CustomerTaxParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Removes the currently applied discount on a customer.
type CustomerDeleteDiscountParams struct {
	Params `form:"*"`
}

// Returns a list of your customers. The customers are returned sorted by creation date, with the most recent customers appearing first.
type CustomerListParams struct {
	ListParams `form:"*"`
	// Only return customers that were created during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return customers that were created during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// A case-sensitive filter on the list based on the customer's `email` field. The value must be a string.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Provides a list of customers that are associated with the specified test clock. The response will not include customers with test clocks if this parameter is not set.
	TestClock *string `form:"test_clock" json:"test_clock,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CustomerListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// The customer's tax IDs.
type CustomerTaxIDDataParams struct {
	// Type of the tax ID, one of `ad_nrt`, `ae_trn`, `al_tin`, `am_tin`, `ao_tin`, `ar_cuit`, `au_abn`, `au_acn`, `au_arn`, `au_wpn`, `aw_tin`, `az_tin`, `ba_tin`, `bb_tin`, `bd_bin`, `bf_ifu`, `bg_uic`, `bh_vat`, `bj_ifu`, `bo_tin`, `br_cnpj`, `br_cpf`, `bs_tin`, `bw_vat`, `by_tin`, `ca_bn`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `ca_qst`, `cd_nif`, `ch_uid`, `ch_vat`, `ci_vat`, `cl_tin`, `cm_niu`, `cn_tin`, `co_nit`, `cr_tin`, `cv_nif`, `cz_dic`, `de_stn`, `do_rcn`, `ec_ruc`, `eg_tin`, `es_cif`, `et_tin`, `eu_oss_vat`, `eu_vat`, `fo_vat`, `fr_siren`, `fr_siret`, `fr_spi`, `gb_vat`, `ge_vat`, `gh_tin`, `gi_tin`, `gn_nif`, `hk_br`, `hr_oib`, `hu_tin`, `ic_nif`, `id_npwp`, `il_vat`, `in_gst`, `is_kt`, `is_vat`, `it_cf`, `jp_cn`, `jp_rn`, `jp_trn`, `ke_pin`, `kg_tin`, `kh_tin`, `kr_brn`, `kz_bin`, `la_tin`, `li_uid`, `li_vat`, `lk_vat`, `ma_vat`, `md_cf`, `md_vat`, `me_pib`, `mk_vat`, `mr_nif`, `mu_vat`, `mx_rfc`, `my_frp`, `my_itn`, `my_sst`, `mz_nuit`, `ng_tin`, `no_vat`, `no_voec`, `np_pan`, `nz_bn`, `nz_gst`, `om_vat`, `pe_ruc`, `ph_tin`, `pl_nip`, `pt_nif`, `py_ruc`, `ro_tin`, `rs_pib`, `ru_inn`, `ru_kpp`, `sa_vat`, `sg_gst`, `sg_uen`, `si_tin`, `sm_coe`, `sn_ninea`, `sr_fin`, `sv_nit`, `th_vat`, `tj_tin`, `tr_tin`, `tt_bir`, `tt_vat`, `tw_vat`, `tz_vat`, `ua_vat`, `ug_tin`, `us_ein`, `uy_ruc`, `uz_tin`, `uz_vat`, `ve_rif`, `vn_tin`, `za_vat`, `zm_tin`, or `zw_tin`
	Type *string `form:"type" json:"type"`
	// Value of the tax ID.
	Value *string `form:"value" json:"value"`
}

// Returns a list of PaymentMethods for a given Customer
type CustomerListPaymentMethodsParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Customer *string `form:"-"` // Included in URL
	// This field indicates whether this payment method can be shown again to its customer in a checkout flow. Stripe products such as Checkout and Elements use this field to determine whether a payment method can be shown as a saved payment method in a checkout flow.
	AllowRedisplay *string `form:"allow_redisplay" json:"allow_redisplay,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// An optional filter on the list, based on the object `type` field. Without the filter, the list includes all current and future payment method types. If your integration expects only one type of payment method in the response, make sure to provide a type value in the request.
	Type *string `form:"type" json:"type,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CustomerListPaymentMethodsParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves a PaymentMethod object for a given Customer.
type CustomerRetrievePaymentMethodParams struct {
	Params `form:"*"`
	// The ID of the customer whose PaymentMethod to retrieve.
	Customer *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CustomerRetrievePaymentMethodParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Search for customers you've previously created using Stripe's [Search Query Language](https://docs.stripe.com/docs/search#search-query-language).
// Don't use search in read-after-write flows where strict consistency is necessary. Under normal operating
// conditions, data is searchable in less than a minute. Occasionally, propagation of new or updated data can be up
// to an hour behind during outages. Search functionality is not available to merchants in India.
type CustomerSearchParams struct {
	SearchParams `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// A cursor for pagination across multiple pages of results. Don't include this parameter on the first call. Use the next_page value returned in a previous response to request subsequent results.
	Page *string `form:"page" json:"page,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CustomerSearchParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Configuration for eu_bank_transfer funding type.
type CustomerCreateFundingInstructionsBankTransferEUBankTransferParams struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country *string `form:"country" json:"country"`
}

// Additional parameters for `bank_transfer` funding types
type CustomerCreateFundingInstructionsBankTransferParams struct {
	// Configuration for eu_bank_transfer funding type.
	EUBankTransfer *CustomerCreateFundingInstructionsBankTransferEUBankTransferParams `form:"eu_bank_transfer" json:"eu_bank_transfer,omitempty"`
	// List of address types that should be returned in the financial_addresses response. If not specified, all valid types will be returned.
	//
	// Permitted values include: `sort_code`, `zengin`, `iban`, or `spei`.
	RequestedAddressTypes []*string `form:"requested_address_types" json:"requested_address_types,omitempty"`
	// The type of the `bank_transfer`
	Type *string `form:"type" json:"type"`
}

// Retrieve funding instructions for a customer cash balance. If funding instructions do not yet exist for the customer, new
// funding instructions will be created. If funding instructions have already been created for a given customer, the same
// funding instructions will be retrieved. In other words, we will return the same funding instructions each time.
type CustomerCreateFundingInstructionsParams struct {
	Params `form:"*"`
	// Additional parameters for `bank_transfer` funding types
	BankTransfer *CustomerCreateFundingInstructionsBankTransferParams `form:"bank_transfer" json:"bank_transfer"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency *string `form:"currency" json:"currency"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The `funding_type` to get the instructions for.
	FundingType *string `form:"funding_type" json:"funding_type"`
}

// AddExpand appends a new field to expand.
func (p *CustomerCreateFundingInstructionsParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Permanently deletes a customer. It cannot be undone. Also immediately cancels any active subscriptions on the customer.
type CustomerDeleteParams struct {
	Params `form:"*"`
}

// Retrieves a Customer object.
type CustomerRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *CustomerRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Settings controlling the behavior of the customer's cash balance,
// such as reconciliation of funds received.
type CustomerUpdateCashBalanceSettingsParams struct {
	// Controls how funds transferred by the customer are applied to payment intents and invoices. Valid options are `automatic`, `manual`, or `merchant_default`. For more information about these reconciliation modes, see [Reconciliation](https://docs.stripe.com/payments/customer-balance/reconciliation).
	ReconciliationMode *string `form:"reconciliation_mode" json:"reconciliation_mode,omitempty"`
}

// Balance information and default balance settings for this customer.
type CustomerUpdateCashBalanceParams struct {
	// Settings controlling the behavior of the customer's cash balance,
	// such as reconciliation of funds received.
	Settings *CustomerUpdateCashBalanceSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The list of up to 4 default custom fields to be displayed on invoices for this customer. When updating, pass an empty string to remove previously-defined fields.
type CustomerUpdateInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// Default options for invoice PDF rendering for this customer.
type CustomerUpdateInvoiceSettingsRenderingOptionsParams struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs. One of `exclude_tax` or `include_inclusive_tax`. `include_inclusive_tax` will include inclusive tax (and exclude exclusive tax) in invoice PDF amounts. `exclude_tax` will exclude all tax (inclusive and exclusive alike) from invoice PDF amounts.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// ID of the invoice rendering template to use for future invoices.
	Template    *string                                                         `form:"template" json:"template,omitempty"`
	UnsetFields []CustomerUpdateInvoiceSettingsRenderingOptionsParamsUnsetField `form:"-" json:"-"`
}

// CustomerUpdateInvoiceSettingsRenderingOptionsParamsUnsetField is the list of fields that can be cleared/unset on CustomerUpdateInvoiceSettingsRenderingOptionsParams.
type CustomerUpdateInvoiceSettingsRenderingOptionsParamsUnsetField string

const (
	CustomerUpdateInvoiceSettingsRenderingOptionsParamsUnsetFieldAmountTaxDisplay CustomerUpdateInvoiceSettingsRenderingOptionsParamsUnsetField = "amount_tax_display"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerUpdateInvoiceSettingsRenderingOptionsParams) AddUnsetField(field CustomerUpdateInvoiceSettingsRenderingOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Default invoice settings for this customer.
type CustomerUpdateInvoiceSettingsParams struct {
	// The list of up to 4 default custom fields to be displayed on invoices for this customer. When updating, pass an empty string to remove previously-defined fields.
	CustomFields []*CustomerUpdateInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// ID of a payment method that's attached to the customer, to be used as the customer's default payment method for subscriptions and invoices.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// Default footer to be displayed on invoices for this customer.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Default options for invoice PDF rendering for this customer.
	RenderingOptions *CustomerUpdateInvoiceSettingsRenderingOptionsParams `form:"rendering_options" json:"rendering_options,omitempty"`
	UnsetFields      []CustomerUpdateInvoiceSettingsParamsUnsetField      `form:"-" json:"-"`
}

// CustomerUpdateInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on CustomerUpdateInvoiceSettingsParams.
type CustomerUpdateInvoiceSettingsParamsUnsetField string

const (
	CustomerUpdateInvoiceSettingsParamsUnsetFieldCustomFields     CustomerUpdateInvoiceSettingsParamsUnsetField = "custom_fields"
	CustomerUpdateInvoiceSettingsParamsUnsetFieldRenderingOptions CustomerUpdateInvoiceSettingsParamsUnsetField = "rendering_options"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerUpdateInvoiceSettingsParams) AddUnsetField(field CustomerUpdateInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Information used when sending conversions to an advertising platform.
type CustomerUpdateMarketingAttributionAdConversionParams struct {
	// Whether the customer consented to sending conversion data to an advertising platform.
	ConsentCollected *bool `form:"consent_collected" json:"consent_collected"`
	// The URL of the web page where the customer converted.
	SourceURL *string `form:"source_url" json:"source_url,omitempty"`
	// The user agent of the browser where the customer converted.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Advertising attribution information for this customer. Up to 10 attributions are supported, and they can only be set once.
type CustomerUpdateMarketingAttributionParams struct {
	// Information used when sending conversions to an advertising platform.
	AdConversion *CustomerUpdateMarketingAttributionAdConversionParams `form:"ad_conversion" json:"ad_conversion,omitempty"`
	// The advertising platform's click identifier.
	ClickID *string `form:"click_id" json:"click_id,omitempty"`
	// The Unix timestamp when the advertising interaction occurred.
	OccurredAt *int64 `form:"occurred_at" json:"occurred_at,omitempty"`
	// The advertising group ID from the `utm_adgroup` parameter.
	UtmAdgroup *string `form:"utm_adgroup" json:"utm_adgroup,omitempty"`
	// The advertising content identifier from the `utm_content` parameter.
	UtmContent *string `form:"utm_content" json:"utm_content,omitempty"`
	// The advertising campaign ID from the `utm_id` parameter.
	UtmID *string `form:"utm_id" json:"utm_id,omitempty"`
	// The marketing medium from the `utm_medium` parameter.
	UtmMedium *string `form:"utm_medium" json:"utm_medium,omitempty"`
	// The referral source from the `utm_source` parameter.
	UtmSource *string `form:"utm_source" json:"utm_source,omitempty"`
	// The paid search term from the `utm_term` parameter.
	UtmTerm *string `form:"utm_term" json:"utm_term,omitempty"`
}

// The customer's shipping information. Appears on invoices emailed to this customer.
type CustomerUpdateShippingParams struct {
	// Customer shipping address.
	Address *AddressParams `form:"address" json:"address"`
	// Customer name.
	Name *string `form:"name" json:"name"`
	// Customer phone (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Tax details about the customer.
type CustomerUpdateTaxParams struct {
	// A recent IP address of the customer used for tax reporting and tax location inference. Stripe recommends updating the IP address when a new PaymentMethod is attached or the address field on the customer is updated. We recommend against updating this field more frequently since it could result in unexpected tax location/reporting outcomes.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// A flag that indicates when Stripe should validate the customer tax location. Defaults to `auto`.
	ValidateLocation *string                             `form:"validate_location" json:"validate_location,omitempty"`
	UnsetFields      []CustomerUpdateTaxParamsUnsetField `form:"-" json:"-"`
}

// CustomerUpdateTaxParamsUnsetField is the list of fields that can be cleared/unset on CustomerUpdateTaxParams.
type CustomerUpdateTaxParamsUnsetField string

const (
	CustomerUpdateTaxParamsUnsetFieldIPAddress CustomerUpdateTaxParamsUnsetField = "ip_address"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerUpdateTaxParams) AddUnsetField(field CustomerUpdateTaxParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Updates the specified customer by setting the values of the parameters passed. Any parameters not provided are left unchanged. For example, if you pass the source parameter, that becomes the customer's active source (such as a card) to be used for all charges in the future. When you update a customer to a new valid card source by passing the source parameter: for each of the customer's current subscriptions, if the subscription bills automatically and is in the past_due state, then the latest open invoice for the subscription with automatic collection enabled is retried. This retry doesn't count as an automatic retry, and doesn't affect the next regularly scheduled payment for the invoice. Changing the default_source for a customer doesn't trigger this behavior.
//
// This request accepts mostly the same arguments as the customer creation call.
type CustomerUpdateParams struct {
	Params `form:"*"`
	// The customer's address. Learn about [country-specific requirements for calculating tax](https://docs.stripe.com/invoicing/taxes?dashboard-or-api=dashboard#set-up-customer).
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// An integer amount in cents (or local equivalent) that represents the customer's current balance, which affect the customer's future invoices. A negative amount represents a credit that decreases the amount due on an invoice; a positive amount increases the amount due on an invoice.
	Balance *int64 `form:"balance" json:"balance,omitempty"`
	// The customer's business name. This may be up to *150 characters*.
	BusinessName *string `form:"business_name" json:"business_name,omitempty"`
	// Balance information and default balance settings for this customer.
	CashBalance *CustomerUpdateCashBalanceParams `form:"cash_balance" json:"cash_balance,omitempty"`
	// If you are using payment methods created via the PaymentMethods API, see the [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/update#update_customer-invoice_settings-default_payment_method) parameter.
	//
	// Provide the ID of a payment source already attached to this customer to make it this customer's default payment source.
	//
	// If you want to add a new payment source and make it the default, see the [source](https://docs.stripe.com/api/customers/update#update_customer-source) property.
	DefaultSource *string `form:"default_source" json:"default_source,omitempty"`
	// An arbitrary string that you can attach to a customer object. It is displayed alongside the customer in the dashboard.
	Description *string `form:"description" json:"description,omitempty"`
	// Customer's email address. It's displayed alongside the customer in your dashboard and can be useful for searching and tracking. This may be up to *512 characters*.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The customer's full name. This may be up to *150 characters*.
	IndividualName *string `form:"individual_name" json:"individual_name,omitempty"`
	// The prefix for the customer used to generate unique invoice numbers. Must be 1–12 uppercase letters or numbers.
	InvoicePrefix *string `form:"invoice_prefix" json:"invoice_prefix,omitempty"`
	// Default invoice settings for this customer.
	InvoiceSettings *CustomerUpdateInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// Advertising attribution information for this customer. Up to 10 attributions are supported, and they can only be set once.
	MarketingAttributions []*CustomerUpdateMarketingAttributionParams `form:"marketing_attributions" json:"marketing_attributions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The customer's full name or business name.
	Name *string `form:"name" json:"name,omitempty"`
	// The sequence to be used on the customer's next invoice. Defaults to 1.
	NextInvoiceSequence *int64 `form:"next_invoice_sequence" json:"next_invoice_sequence,omitempty"`
	// The customer's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Customer's preferred languages, ordered by preference.
	PreferredLocales []*string `form:"preferred_locales" json:"preferred_locales,omitempty"`
	// The customer's shipping information. Appears on invoices emailed to this customer.
	Shipping *CustomerUpdateShippingParams `form:"shipping" json:"shipping,omitempty"`
	Source   *string                       `form:"source" json:"source,omitempty"`
	// Tax details about the customer.
	Tax *CustomerUpdateTaxParams `form:"tax" json:"tax,omitempty"`
	// The customer's tax exemption. One of `none`, `exempt`, or `reverse`.
	TaxExempt   *string                          `form:"tax_exempt" json:"tax_exempt,omitempty"`
	Validate    *bool                            `form:"validate" json:"validate,omitempty"`
	UnsetFields []CustomerUpdateParamsUnsetField `form:"-" json:"-"`
}

// CustomerUpdateParamsUnsetField is the list of fields that can be cleared/unset on CustomerUpdateParams.
type CustomerUpdateParamsUnsetField string

const (
	CustomerUpdateParamsUnsetFieldAddress        CustomerUpdateParamsUnsetField = "address"
	CustomerUpdateParamsUnsetFieldBusinessName   CustomerUpdateParamsUnsetField = "business_name"
	CustomerUpdateParamsUnsetFieldIndividualName CustomerUpdateParamsUnsetField = "individual_name"
	CustomerUpdateParamsUnsetFieldMetadata       CustomerUpdateParamsUnsetField = "metadata"
	CustomerUpdateParamsUnsetFieldShipping       CustomerUpdateParamsUnsetField = "shipping"
	CustomerUpdateParamsUnsetFieldTaxExempt      CustomerUpdateParamsUnsetField = "tax_exempt"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerUpdateParams) AddUnsetField(field CustomerUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CustomerUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CustomerUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Settings controlling the behavior of the customer's cash balance,
// such as reconciliation of funds received.
type CustomerCreateCashBalanceSettingsParams struct {
	// Controls how funds transferred by the customer are applied to payment intents and invoices. Valid options are `automatic`, `manual`, or `merchant_default`. For more information about these reconciliation modes, see [Reconciliation](https://docs.stripe.com/payments/customer-balance/reconciliation).
	ReconciliationMode *string `form:"reconciliation_mode" json:"reconciliation_mode,omitempty"`
}

// Balance information and default balance settings for this customer.
type CustomerCreateCashBalanceParams struct {
	// Settings controlling the behavior of the customer's cash balance,
	// such as reconciliation of funds received.
	Settings *CustomerCreateCashBalanceSettingsParams `form:"settings" json:"settings,omitempty"`
}

// The list of up to 4 default custom fields to be displayed on invoices for this customer. When updating, pass an empty string to remove previously-defined fields.
type CustomerCreateInvoiceSettingsCustomFieldParams struct {
	// The name of the custom field. This may be up to 40 characters.
	Name *string `form:"name" json:"name"`
	// The value of the custom field. This may be up to 140 characters.
	Value *string `form:"value" json:"value"`
}

// Default options for invoice PDF rendering for this customer.
type CustomerCreateInvoiceSettingsRenderingOptionsParams struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs. One of `exclude_tax` or `include_inclusive_tax`. `include_inclusive_tax` will include inclusive tax (and exclude exclusive tax) in invoice PDF amounts. `exclude_tax` will exclude all tax (inclusive and exclusive alike) from invoice PDF amounts.
	AmountTaxDisplay *string `form:"amount_tax_display" json:"amount_tax_display,omitempty"`
	// ID of the invoice rendering template to use for future invoices.
	Template    *string                                                         `form:"template" json:"template,omitempty"`
	UnsetFields []CustomerCreateInvoiceSettingsRenderingOptionsParamsUnsetField `form:"-" json:"-"`
}

// CustomerCreateInvoiceSettingsRenderingOptionsParamsUnsetField is the list of fields that can be cleared/unset on CustomerCreateInvoiceSettingsRenderingOptionsParams.
type CustomerCreateInvoiceSettingsRenderingOptionsParamsUnsetField string

const (
	CustomerCreateInvoiceSettingsRenderingOptionsParamsUnsetFieldAmountTaxDisplay CustomerCreateInvoiceSettingsRenderingOptionsParamsUnsetField = "amount_tax_display"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerCreateInvoiceSettingsRenderingOptionsParams) AddUnsetField(field CustomerCreateInvoiceSettingsRenderingOptionsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Default invoice settings for this customer.
type CustomerCreateInvoiceSettingsParams struct {
	// The list of up to 4 default custom fields to be displayed on invoices for this customer. When updating, pass an empty string to remove previously-defined fields.
	CustomFields []*CustomerCreateInvoiceSettingsCustomFieldParams `form:"custom_fields" json:"custom_fields,omitempty"`
	// ID of a payment method that's attached to the customer, to be used as the customer's default payment method for subscriptions and invoices.
	DefaultPaymentMethod *string `form:"default_payment_method" json:"default_payment_method,omitempty"`
	// Default footer to be displayed on invoices for this customer.
	Footer *string `form:"footer" json:"footer,omitempty"`
	// Default options for invoice PDF rendering for this customer.
	RenderingOptions *CustomerCreateInvoiceSettingsRenderingOptionsParams `form:"rendering_options" json:"rendering_options,omitempty"`
	UnsetFields      []CustomerCreateInvoiceSettingsParamsUnsetField      `form:"-" json:"-"`
}

// CustomerCreateInvoiceSettingsParamsUnsetField is the list of fields that can be cleared/unset on CustomerCreateInvoiceSettingsParams.
type CustomerCreateInvoiceSettingsParamsUnsetField string

const (
	CustomerCreateInvoiceSettingsParamsUnsetFieldCustomFields     CustomerCreateInvoiceSettingsParamsUnsetField = "custom_fields"
	CustomerCreateInvoiceSettingsParamsUnsetFieldRenderingOptions CustomerCreateInvoiceSettingsParamsUnsetField = "rendering_options"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerCreateInvoiceSettingsParams) AddUnsetField(field CustomerCreateInvoiceSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Information used when sending conversions to an advertising platform.
type CustomerCreateMarketingAttributionAdConversionParams struct {
	// Whether the customer consented to sending conversion data to an advertising platform.
	ConsentCollected *bool `form:"consent_collected" json:"consent_collected"`
	// The URL of the web page where the customer converted.
	SourceURL *string `form:"source_url" json:"source_url,omitempty"`
	// The user agent of the browser where the customer converted.
	UserAgent *string `form:"user_agent" json:"user_agent,omitempty"`
}

// Advertising attribution information for this customer. Up to 10 attributions are supported.
type CustomerCreateMarketingAttributionParams struct {
	// Information used when sending conversions to an advertising platform.
	AdConversion *CustomerCreateMarketingAttributionAdConversionParams `form:"ad_conversion" json:"ad_conversion,omitempty"`
	// The advertising platform's click identifier.
	ClickID *string `form:"click_id" json:"click_id,omitempty"`
	// The Unix timestamp when the advertising interaction occurred.
	OccurredAt *int64 `form:"occurred_at" json:"occurred_at,omitempty"`
	// The advertising group ID from the `utm_adgroup` parameter.
	UtmAdgroup *string `form:"utm_adgroup" json:"utm_adgroup,omitempty"`
	// The advertising content identifier from the `utm_content` parameter.
	UtmContent *string `form:"utm_content" json:"utm_content,omitempty"`
	// The advertising campaign ID from the `utm_id` parameter.
	UtmID *string `form:"utm_id" json:"utm_id,omitempty"`
	// The marketing medium from the `utm_medium` parameter.
	UtmMedium *string `form:"utm_medium" json:"utm_medium,omitempty"`
	// The referral source from the `utm_source` parameter.
	UtmSource *string `form:"utm_source" json:"utm_source,omitempty"`
	// The paid search term from the `utm_term` parameter.
	UtmTerm *string `form:"utm_term" json:"utm_term,omitempty"`
}

// The customer's shipping information. Appears on invoices emailed to this customer.
type CustomerCreateShippingParams struct {
	// Customer shipping address.
	Address *AddressParams `form:"address" json:"address"`
	// Customer name.
	Name *string `form:"name" json:"name"`
	// Customer phone (including extension).
	Phone *string `form:"phone" json:"phone,omitempty"`
}

// Tax details about the customer.
type CustomerCreateTaxParams struct {
	// A recent IP address of the customer used for tax reporting and tax location inference. Stripe recommends updating the IP address when a new PaymentMethod is attached or the address field on the customer is updated. We recommend against updating this field more frequently since it could result in unexpected tax location/reporting outcomes.
	IPAddress *string `form:"ip_address" json:"ip_address,omitempty"`
	// A flag that indicates when Stripe should validate the customer tax location. Defaults to `deferred`.
	ValidateLocation *string                             `form:"validate_location" json:"validate_location,omitempty"`
	UnsetFields      []CustomerCreateTaxParamsUnsetField `form:"-" json:"-"`
}

// CustomerCreateTaxParamsUnsetField is the list of fields that can be cleared/unset on CustomerCreateTaxParams.
type CustomerCreateTaxParamsUnsetField string

const (
	CustomerCreateTaxParamsUnsetFieldIPAddress CustomerCreateTaxParamsUnsetField = "ip_address"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerCreateTaxParams) AddUnsetField(field CustomerCreateTaxParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// The customer's tax IDs.
type CustomerCreateTaxIDDataParams struct {
	// Type of the tax ID, one of `ad_nrt`, `ae_trn`, `al_tin`, `am_tin`, `ao_tin`, `ar_cuit`, `au_abn`, `au_acn`, `au_arn`, `au_wpn`, `aw_tin`, `az_tin`, `ba_tin`, `bb_tin`, `bd_bin`, `bf_ifu`, `bg_uic`, `bh_vat`, `bj_ifu`, `bo_tin`, `br_cnpj`, `br_cpf`, `bs_tin`, `bw_vat`, `by_tin`, `ca_bn`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `ca_qst`, `cd_nif`, `ch_uid`, `ch_vat`, `ci_vat`, `cl_tin`, `cm_niu`, `cn_tin`, `co_nit`, `cr_tin`, `cv_nif`, `cz_dic`, `de_stn`, `do_rcn`, `ec_ruc`, `eg_tin`, `es_cif`, `et_tin`, `eu_oss_vat`, `eu_vat`, `fo_vat`, `fr_siren`, `fr_siret`, `fr_spi`, `gb_vat`, `ge_vat`, `gh_tin`, `gi_tin`, `gn_nif`, `hk_br`, `hr_oib`, `hu_tin`, `ic_nif`, `id_npwp`, `il_vat`, `in_gst`, `is_kt`, `is_vat`, `it_cf`, `jp_cn`, `jp_rn`, `jp_trn`, `ke_pin`, `kg_tin`, `kh_tin`, `kr_brn`, `kz_bin`, `la_tin`, `li_uid`, `li_vat`, `lk_vat`, `ma_vat`, `md_cf`, `md_vat`, `me_pib`, `mk_vat`, `mr_nif`, `mu_vat`, `mx_rfc`, `my_frp`, `my_itn`, `my_sst`, `mz_nuit`, `ng_tin`, `no_vat`, `no_voec`, `np_pan`, `nz_bn`, `nz_gst`, `om_vat`, `pe_ruc`, `ph_tin`, `pl_nip`, `pt_nif`, `py_ruc`, `ro_tin`, `rs_pib`, `ru_inn`, `ru_kpp`, `sa_vat`, `sg_gst`, `sg_uen`, `si_tin`, `sm_coe`, `sn_ninea`, `sr_fin`, `sv_nit`, `th_vat`, `tj_tin`, `tr_tin`, `tt_bir`, `tt_vat`, `tw_vat`, `tz_vat`, `ua_vat`, `ug_tin`, `us_ein`, `uy_ruc`, `uz_tin`, `uz_vat`, `ve_rif`, `vn_tin`, `za_vat`, `zm_tin`, or `zw_tin`
	Type *string `form:"type" json:"type"`
	// Value of the tax ID.
	Value *string `form:"value" json:"value"`
}

// Creates a new customer object.
type CustomerCreateParams struct {
	Params `form:"*"`
	// The customer's address. Learn about [country-specific requirements for calculating tax](https://docs.stripe.com/invoicing/taxes?dashboard-or-api=dashboard#set-up-customer).
	Address *AddressParams `form:"address" json:"address,omitempty"`
	// An integer amount in cents (or local equivalent) that represents the customer's current balance, which affect the customer's future invoices. A negative amount represents a credit that decreases the amount due on an invoice; a positive amount increases the amount due on an invoice.
	Balance *int64 `form:"balance" json:"balance,omitempty"`
	// The customer's business name. This may be up to *150 characters*.
	BusinessName *string `form:"business_name" json:"business_name,omitempty"`
	// Balance information and default balance settings for this customer.
	CashBalance *CustomerCreateCashBalanceParams `form:"cash_balance" json:"cash_balance,omitempty"`
	// An arbitrary string that you can attach to a customer object. It is displayed alongside the customer in the dashboard.
	Description *string `form:"description" json:"description,omitempty"`
	// Customer's email address. It's displayed alongside the customer in your dashboard and can be useful for searching and tracking. This may be up to *512 characters*.
	Email *string `form:"email" json:"email,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// The customer's full name. This may be up to *150 characters*.
	IndividualName *string `form:"individual_name" json:"individual_name,omitempty"`
	// The prefix for the customer used to generate unique invoice numbers. Must be 1–12 uppercase letters or numbers.
	InvoicePrefix *string `form:"invoice_prefix" json:"invoice_prefix,omitempty"`
	// Default invoice settings for this customer.
	InvoiceSettings *CustomerCreateInvoiceSettingsParams `form:"invoice_settings" json:"invoice_settings,omitempty"`
	// Advertising attribution information for this customer. Up to 10 attributions are supported.
	MarketingAttributions []*CustomerCreateMarketingAttributionParams `form:"marketing_attributions" json:"marketing_attributions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// The customer's full name or business name.
	Name *string `form:"name" json:"name,omitempty"`
	// The sequence to be used on the customer's next invoice. Defaults to 1.
	NextInvoiceSequence *int64  `form:"next_invoice_sequence" json:"next_invoice_sequence,omitempty"`
	PaymentMethod       *string `form:"payment_method" json:"payment_method,omitempty"`
	// The customer's phone number.
	Phone *string `form:"phone" json:"phone,omitempty"`
	// Customer's preferred languages, ordered by preference.
	PreferredLocales []*string `form:"preferred_locales" json:"preferred_locales,omitempty"`
	// The customer's shipping information. Appears on invoices emailed to this customer.
	Shipping *CustomerCreateShippingParams `form:"shipping" json:"shipping,omitempty"`
	Source   *string                       `form:"source" json:"source,omitempty"`
	// Tax details about the customer.
	Tax *CustomerCreateTaxParams `form:"tax" json:"tax,omitempty"`
	// The customer's tax exemption. One of `none`, `exempt`, or `reverse`.
	TaxExempt *string `form:"tax_exempt" json:"tax_exempt,omitempty"`
	// The customer's tax IDs.
	TaxIDData []*CustomerCreateTaxIDDataParams `form:"tax_id_data" json:"tax_id_data,omitempty"`
	// ID of the test clock to attach to the customer. By default, you can attach up to three customers to each test clock. See [test clock limits](https://docs.stripe.com/billing/testing/test-clocks/api-advanced-usage#restrictions).
	TestClock   *string                          `form:"test_clock" json:"test_clock,omitempty"`
	Validate    *bool                            `form:"validate" json:"validate,omitempty"`
	UnsetFields []CustomerCreateParamsUnsetField `form:"-" json:"-"`
}

// CustomerCreateParamsUnsetField is the list of fields that can be cleared/unset on CustomerCreateParams.
type CustomerCreateParamsUnsetField string

const (
	CustomerCreateParamsUnsetFieldAddress        CustomerCreateParamsUnsetField = "address"
	CustomerCreateParamsUnsetFieldBusinessName   CustomerCreateParamsUnsetField = "business_name"
	CustomerCreateParamsUnsetFieldIndividualName CustomerCreateParamsUnsetField = "individual_name"
	CustomerCreateParamsUnsetFieldMetadata       CustomerCreateParamsUnsetField = "metadata"
	CustomerCreateParamsUnsetFieldShipping       CustomerCreateParamsUnsetField = "shipping"
	CustomerCreateParamsUnsetFieldTaxExempt      CustomerCreateParamsUnsetField = "tax_exempt"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *CustomerCreateParams) AddUnsetField(field CustomerCreateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *CustomerCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *CustomerCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Default custom fields to be displayed on invoices for this customer.
type CustomerInvoiceSettingsCustomField struct {
	// The name of the custom field.
	Name string `json:"name"`
	// The value of the custom field.
	Value string `json:"value"`
}

// Default options for invoice PDF rendering for this customer.
type CustomerInvoiceSettingsRenderingOptions struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs.
	AmountTaxDisplay string `json:"amount_tax_display"`
	// ID of the invoice rendering template to be used for this customer's invoices. If set, the template will be used on all invoices for this customer unless a template is set directly on the invoice.
	Template string `json:"template"`
}
type CustomerInvoiceSettings struct {
	// Default custom fields to be displayed on invoices for this customer.
	CustomFields []*CustomerInvoiceSettingsCustomField `json:"custom_fields"`
	// ID of a payment method that's attached to the customer, to be used as the customer's default payment method for subscriptions and invoices.
	DefaultPaymentMethod *PaymentMethod `json:"default_payment_method"`
	// Default footer to be displayed on invoices for this customer.
	Footer string `json:"footer"`
	// Default options for invoice PDF rendering for this customer.
	RenderingOptions *CustomerInvoiceSettingsRenderingOptions `json:"rendering_options"`
}
type CustomerMarketingAttributionAdConversion struct {
	// Whether the customer consented to sending conversion data to an advertising platform.
	ConsentCollected bool `json:"consent_collected"`
	// The URL of the web page where the customer converted.
	SourceURL string `json:"source_url"`
	// The user agent of the browser where the customer converted.
	UserAgent string `json:"user_agent"`
}

// Advertising attribution information for this customer.
type CustomerMarketingAttribution struct {
	AdConversion *CustomerMarketingAttributionAdConversion `json:"ad_conversion,omitempty"`
	// The advertising platform's click identifier.
	ClickID string `json:"click_id"`
	// The Unix timestamp when the advertising interaction occurred.
	OccurredAt int64 `json:"occurred_at"`
	// The advertising group ID from the `utm_adgroup` parameter.
	UtmAdgroup string `json:"utm_adgroup"`
	// The advertising content identifier from the `utm_content` parameter.
	UtmContent string `json:"utm_content"`
	// The advertising campaign ID from the `utm_id` parameter.
	UtmID string `json:"utm_id"`
	// The marketing medium from the `utm_medium` parameter.
	UtmMedium string `json:"utm_medium"`
	// The referral source from the `utm_source` parameter.
	UtmSource string `json:"utm_source"`
	// The paid search term from the `utm_term` parameter.
	UtmTerm string `json:"utm_term"`
}

// Redaction status of this customer. If not null, this customer is associated to a redaction job.
type CustomerRedaction struct {
	// Indicates whether this object and its related objects have been redacted or not.
	Status CustomerRedactionStatus `json:"status"`
}

// The identified tax location of the customer.
type CustomerTaxLocation struct {
	// The identified tax country of the customer.
	Country string `json:"country"`
	// The data source used to infer the customer's location.
	Source CustomerTaxLocationSource `json:"source"`
	// The identified tax state, county, province, or region of the customer.
	State string `json:"state"`
}
type CustomerTax struct {
	// Surfaces if automatic tax computation is possible given the current customer location information.
	AutomaticTax CustomerTaxAutomaticTax `json:"automatic_tax"`
	// A recent IP address of the customer used for tax reporting and tax location inference.
	IPAddress string `json:"ip_address"`
	// The identified tax location of the customer.
	Location *CustomerTaxLocation `json:"location"`
	// The tax calculation provider used for location resolution. Defaults to `stripe` when not using a [third-party provider](https://docs.stripe.com/tax/third-party-apps).
	Provider CustomerTaxProvider `json:"provider"`
}

// This object represents a customer of your business. Use it to [create recurring charges](https://docs.stripe.com/invoicing/customer), [save payment](https://docs.stripe.com/payments/save-during-payment) and contact information,
// and track payments that belong to the same customer.
type Customer struct {
	APIResource
	// The customer's billing address.
	Address *Address `json:"address,omitempty"`
	// The current balance, if any, that's stored on the customer in their default currency. If negative, the customer has credit to apply to their next invoice. If positive, the customer has an amount owed that's added to their next invoice. The balance only considers amounts that Stripe hasn't successfully applied to any invoice. It doesn't reflect unpaid invoices. This balance is only taken into account after invoices finalize. For multi-currency balances, see [invoice_credit_balance](https://docs.stripe.com/api/customers/object#customer_object-invoice_credit_balance).
	Balance int64 `json:"balance,omitempty"`
	// The customer's business name.
	BusinessName string `json:"business_name,omitempty"`
	// The current funds being held by Stripe on behalf of the customer. You can apply these funds towards payment intents when the source is "cash_balance". The `settings[reconciliation_mode]` field describes if these funds apply to these payment intents manually or automatically.
	CashBalance *CashBalance `json:"cash_balance,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Three-letter [ISO code for the currency](https://stripe.com/docs/currencies) the customer can be charged in for recurring billing purposes.
	Currency Currency `json:"currency,omitempty"`
	// The ID of an Account representing a customer. You can use this ID with any v1 API that accepts a customer_account parameter.
	CustomerAccount string `json:"customer_account,omitempty"`
	// ID of the default payment source for the customer.
	//
	// If you use payment methods created through the PaymentMethods API, see the [invoice_settings.default_payment_method](https://docs.stripe.com/api/customers/object#customer_object-invoice_settings-default_payment_method) field instead.
	DefaultSource *PaymentSource `json:"default_source"`
	Deleted       bool           `json:"deleted,omitempty"`
	// Tracks the most recent state change on any invoice belonging to the customer. Paying an invoice or marking it uncollectible via the API will set this field to false. An automatic payment failure or passing the `invoice.due_date` will set this field to `true`.
	//
	// If an invoice becomes uncollectible by [dunning](https://docs.stripe.com/billing/automatic-collection), `delinquent` doesn't reset to `false`.
	//
	// If you care whether the customer has paid their most recent subscription invoice, use `subscription.status` instead. Paying or marking uncollectible any customer invoice regardless of whether it is the latest invoice for a subscription will always set this field to `false`.
	Delinquent bool `json:"delinquent,omitempty"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Describes the current discount active on the customer, if there is one.
	Discount *Discount `json:"discount,omitempty"`
	// The customer's email address.
	Email string `json:"email"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// The customer's individual name.
	IndividualName string `json:"individual_name,omitempty"`
	// The current multi-currency balances, if any, that's stored on the customer. If positive in a currency, the customer has a credit to apply to their next invoice denominated in that currency. If negative, the customer has an amount owed that's added to their next invoice denominated in that currency. These balances don't apply to unpaid invoices. They solely track amounts that Stripe hasn't successfully applied to any invoice. Stripe only applies a balance in a specific currency to an invoice after that invoice (which is in the same currency) finalizes.
	InvoiceCreditBalance map[string]int64 `json:"invoice_credit_balance,omitempty"`
	// The prefix for the customer used to generate unique invoice numbers.
	InvoicePrefix   string                   `json:"invoice_prefix,omitempty"`
	InvoiceSettings *CustomerInvoiceSettings `json:"invoice_settings,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Advertising attribution information for this customer.
	MarketingAttributions []*CustomerMarketingAttribution `json:"marketing_attributions,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata,omitempty"`
	// The customer's full name or business name.
	Name string `json:"name,omitempty"`
	// The suffix of the customer's next invoice number (for example, 0001). When the account uses account level sequencing, this parameter is ignored in API requests and the field omitted in API responses.
	NextInvoiceSequence int64 `json:"next_invoice_sequence,omitempty"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The customer's phone number.
	Phone string `json:"phone,omitempty"`
	// The customer's preferred locales (languages), ordered by preference.
	PreferredLocales []string `json:"preferred_locales,omitempty"`
	// Redaction status of this customer. If not null, this customer is associated to a redaction job.
	Redaction *CustomerRedaction `json:"redaction,omitempty"`
	// Mailing and shipping address for the customer. Appears on invoices emailed to this customer.
	Shipping *ShippingDetails   `json:"shipping"`
	Sources  *PaymentSourceList `json:"sources"`
	// The customer's current subscriptions, if any.
	Subscriptions *SubscriptionList `json:"subscriptions,omitempty"`
	Tax           *CustomerTax      `json:"tax,omitempty"`
	// Describes the customer's tax exemption status, which is `none`, `exempt`, or `reverse`. When set to `reverse`, invoice and receipt PDFs include the following text: **"Reverse charge"**.
	TaxExempt CustomerTaxExempt `json:"tax_exempt,omitempty"`
	// The customer's tax IDs.
	TaxIDs *TaxIDList `json:"tax_ids,omitempty"`
	// ID of the test clock that this customer belongs to.
	TestClock *TestHelpersTestClock `json:"test_clock,omitempty"`
}

// CustomerList is a list of Customers as retrieved from a list endpoint.
type CustomerList struct {
	APIResource
	ListMeta
	Data []*Customer `json:"data"`
}

// CustomerSearchResult is a list of Customer search results as retrieved from a search endpoint.
type CustomerSearchResult struct {
	APIResource
	SearchMeta
	Data []*Customer `json:"data"`
}

// UnmarshalJSON handles deserialization of a Customer.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (c *Customer) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		c.ID = id
		return nil
	}

	type customer Customer
	var v customer
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*c = Customer(v)
	return nil
}
