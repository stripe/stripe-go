//
//
// File generated from our OpenAPI spec
//
//

package stripe

// Where the CEL expression for this block comes from.
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCelType string

// List of values that InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCelType can take
const (
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCelTypeCodeSnippet InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCelType = "code_snippet"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCelTypeFile        InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCelType = "file"
)

// The type of content block
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType string

// List of values that InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType can take
const (
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeCustomHtmlCel                 InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "custom_html_cel"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeCustomPlainText               InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "custom_plain_text"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeCustomPlainTextCel            InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "custom_plain_text_cel"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeFooterContent                 InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "footer_content"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeInvoiceDetails                InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "invoice_details"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeLineItems                     InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "line_items"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeParties                       InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "parties"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypePaymentRemittanceInstructions InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "payment_remittance_instructions"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeQRCode                        InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "qr_code"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeStatusAndMemo                 InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "status_and_memo"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeTaxFootnotes                  InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "tax_footnotes"
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockTypeTitleAndLogo                  InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType = "title_and_logo"
)

// The type of column.
type InvoiceRenderingTemplateRenderingSettingsLineItemsColumnType string

// List of values that InvoiceRenderingTemplateRenderingSettingsLineItemsColumnType can take
const (
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnTypeAmount             InvoiceRenderingTemplateRenderingSettingsLineItemsColumnType = "amount"
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnTypeCustomPlainTextCel InvoiceRenderingTemplateRenderingSettingsLineItemsColumnType = "custom_plain_text_cel"
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnTypeDescription        InvoiceRenderingTemplateRenderingSettingsLineItemsColumnType = "description"
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnTypeQuantity           InvoiceRenderingTemplateRenderingSettingsLineItemsColumnType = "quantity"
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnTypeTax                InvoiceRenderingTemplateRenderingSettingsLineItemsColumnType = "tax"
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnTypeUnitPrice          InvoiceRenderingTemplateRenderingSettingsLineItemsColumnType = "unit_price"
)

// The column visibility mode. Tax defaults to auto, following invoice tax-display rules. Merchants can override it with visible or hidden; other columns use visible or hidden.
type InvoiceRenderingTemplateRenderingSettingsLineItemsColumnVisibility string

// List of values that InvoiceRenderingTemplateRenderingSettingsLineItemsColumnVisibility can take
const (
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnVisibilityAuto    InvoiceRenderingTemplateRenderingSettingsLineItemsColumnVisibility = "auto"
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnVisibilityHidden  InvoiceRenderingTemplateRenderingSettingsLineItemsColumnVisibility = "hidden"
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnVisibilityVisible InvoiceRenderingTemplateRenderingSettingsLineItemsColumnVisibility = "visible"
)

// The status of the template, one of `active` or `archived`.
type InvoiceRenderingTemplateStatus string

// List of values that InvoiceRenderingTemplateStatus can take
const (
	InvoiceRenderingTemplateStatusActive   InvoiceRenderingTemplateStatus = "active"
	InvoiceRenderingTemplateStatusArchived InvoiceRenderingTemplateStatus = "archived"
)

// List all templates, ordered by creation date, with the most recently created template appearing first.
type InvoiceRenderingTemplateListParams struct {
	ListParams `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	Status *string   `form:"status" json:"status,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceRenderingTemplateListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Deprecated: use rendering_settings.line_items.hidden_if_zero. Controls how individual line items are displayed on the invoice, visible to customers.
type InvoiceRenderingTemplateLineItemPolicyParams struct {
	// A CEL expression that takes a line item and returns a boolean indicating whether to display it on the invoice.
	Display *string `form:"display" json:"display,omitempty"`
}

// Configuration for a repeatable block whose HTML comes from a CEL expression. Omit this hash on a keyed update to retain the saved expression; supply it to replace the expression.
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCelParams struct {
	// A CEL expression that returns an HTML string, at most 5,000 characters. Required when `type` is `code_snippet`; rejected otherwise.
	CodeSnippet *string `form:"code_snippet" json:"code_snippet,omitempty"`
	// ID of a File containing one CEL expression that returns an HTML string, as UTF-8 text. Required when `type` is `file`; rejected otherwise.
	File *string `form:"file" json:"file,omitempty"`
	// How the CEL expression is supplied.
	Type *string `form:"type" json:"type"`
}

// Configuration for a repeatable literal text block. Omit this hash on a keyed update to retain saved text; supply it to replace the text.
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomPlainTextParams struct {
	// Literal text to render, preserving whitespace and newlines. Required, at most 10,000 characters; an empty string renders no text.
	PlainText *string `form:"plain_text" json:"plain_text"`
}

// Configuration for a custom CEL text block.
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomPlainTextCelParams struct {
	// A CEL expression that returns text using the invoice context.
	CelExpression *string `form:"cel_expression" json:"cel_expression"`
}

// Ordered invoice PDF blocks, at most 20. Include every default type exactly once; custom text blocks may repeat.
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockParams struct {
	// Configuration for a repeatable block whose HTML comes from a CEL expression. Omit this hash on a keyed update to retain the saved expression; supply it to replace the expression.
	CustomHtmlCel *InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCelParams `form:"custom_html_cel" json:"custom_html_cel,omitempty"`
	// Configuration for a repeatable literal text block. Omit this hash on a keyed update to retain saved text; supply it to replace the text.
	CustomPlainText *InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomPlainTextParams `form:"custom_plain_text" json:"custom_plain_text,omitempty"`
	// Configuration for a custom CEL text block.
	CustomPlainTextCel *InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomPlainTextCelParams `form:"custom_plain_text_cel" json:"custom_plain_text_cel,omitempty"`
	// A unique key within this template's blocks. Generated when omitted.
	Key *string `form:"key" json:"key,omitempty"`
	// The type of content block. Required when updating a block without a key matching an existing block in the current template version. For a matching key, omit type to retain the existing type; if supplied, it must match.
	Type *string `form:"type" json:"type,omitempty"`
}

// Rendering settings for the invoice PDF.
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFParams struct {
	// The complete replacement order of at most 20 invoice PDF blocks. Keys retain saved configuration when its hash is omitted. Omitted custom blocks are removed; include every default type exactly once. Omit blocks to preserve settings, or supply an empty string to reset to defaults.
	Blocks      []*InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockParams     `form:"blocks" json:"blocks,omitempty"`
	UnsetFields []InvoiceRenderingTemplateRenderingSettingsInvoicePDFParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingTemplateRenderingSettingsInvoicePDFParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateRenderingSettingsInvoicePDFParams.
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFParamsUnsetField string

const (
	InvoiceRenderingTemplateRenderingSettingsInvoicePDFParamsUnsetFieldBlocks InvoiceRenderingTemplateRenderingSettingsInvoicePDFParamsUnsetField = "blocks"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateRenderingSettingsInvoicePDFParams) AddUnsetField(field InvoiceRenderingTemplateRenderingSettingsInvoicePDFParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration for a custom column. Rejected for standard columns.
type InvoiceRenderingTemplateRenderingSettingsLineItemsColumnCustomPlainTextCelParams struct {
	// A CEL expression that takes an invoice line item and returns a string. Maximum 1,024 characters. Required for a new custom column; omission preserves an existing column's expression.
	CelExpression *string `form:"cel_expression" json:"cel_expression,omitempty"`
}

// An ordered list of up to ten columns, including description, quantity, unit_price, tax, and amount exactly once each. Omit for the default table. Empty strings and empty lists are rejected.
type InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParams struct {
	// Configuration for a custom column. Rejected for standard columns.
	CustomPlainTextCel *InvoiceRenderingTemplateRenderingSettingsLineItemsColumnCustomPlainTextCelParams `form:"custom_plain_text_cel" json:"custom_plain_text_cel,omitempty"`
	// A unique key within this template's columns. Generated when omitted. Maximum 100 ASCII letters, digits, underscores, or hyphens.
	Key *string `form:"key" json:"key,omitempty"`
	// The column heading. Standard columns use the localized default heading when empty. Omission preserves an existing column's label. Custom columns require a nonempty label.
	Label *string `form:"label" json:"label,omitempty"`
	// The column type. Required for a new key; immutable for an existing key. Omit to retain the existing type.
	Type *string `form:"type" json:"type,omitempty"`
	// Tax defaults to auto, following invoice tax-display rules, and can be overridden with visible or hidden. Other columns default to visible and support visible or hidden. Omission preserves an existing column's visibility.
	Visibility  *string                                                                    `form:"visibility" json:"visibility,omitempty"`
	UnsetFields []InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParams.
type InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParamsUnsetField string

const (
	InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParamsUnsetFieldLabel InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParamsUnsetField = "label"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParams) AddUnsetField(field InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Summary policies applied in order to ungrouped lines. At most ten entries.
type InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParams struct {
	// Controls how each summary group is rendered on the invoice. `all` displays the summary line item, its constituent line items, and a group subtotal. `none` displays only the summary line item. Defaults to `all`.
	DisplayItems *string `form:"display_items" json:"display_items,omitempty"`
	// A CEL expression that takes a line item and returns a boolean indicating whether to include it in this grouping policy. If omitted, includes all ungrouped line items.
	Filter *string `form:"filter" json:"filter,omitempty"`
	// A CEL expression that takes a line item and returns a string. Line items with the same result are grouped into a summary item, using that result as its group title.
	GroupBy     *string                                                                         `form:"group_by" json:"group_by,omitempty"`
	UnsetFields []InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParams.
type InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParamsUnsetField string

const (
	InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParamsUnsetFieldDisplayItems InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParamsUnsetField = "display_items"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParams) AddUnsetField(field InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Rendering settings for invoice line items.
type InvoiceRenderingTemplateRenderingSettingsLineItemsParams struct {
	// The complete ordered column list, up to ten columns including description, quantity, unit_price, tax, and amount exactly once each. Match existing columns by key; omitted custom columns are removed. Omit to preserve settings, or pass an empty string to restore the default table. Empty lists are rejected.
	Columns []*InvoiceRenderingTemplateRenderingSettingsLineItemsColumnParams `form:"columns" json:"columns,omitempty"`
	// A boolean CEL expression. Hide a line when its amount is zero and the expression is true. Maximum 1,024 characters. Omit to preserve; send an empty string to clear.
	HiddenIfZero *string `form:"hidden_if_zero" json:"hidden_if_zero,omitempty"`
	// Summary policies applied in order to ungrouped lines. At most ten entries. Omit to preserve; send an empty string to remove all policies.
	SummaryItems []*InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItemParams `form:"summary_items" json:"summary_items,omitempty"`
	UnsetFields  []InvoiceRenderingTemplateRenderingSettingsLineItemsParamsUnsetField   `form:"-" json:"-"`
}

// InvoiceRenderingTemplateRenderingSettingsLineItemsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateRenderingSettingsLineItemsParams.
type InvoiceRenderingTemplateRenderingSettingsLineItemsParamsUnsetField string

const (
	InvoiceRenderingTemplateRenderingSettingsLineItemsParamsUnsetFieldColumns      InvoiceRenderingTemplateRenderingSettingsLineItemsParamsUnsetField = "columns"
	InvoiceRenderingTemplateRenderingSettingsLineItemsParamsUnsetFieldSummaryItems InvoiceRenderingTemplateRenderingSettingsLineItemsParamsUnsetField = "summary_items"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateRenderingSettingsLineItemsParams) AddUnsetField(field InvoiceRenderingTemplateRenderingSettingsLineItemsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Rendering settings for invoices using this template.
type InvoiceRenderingTemplateRenderingSettingsParams struct {
	// Rendering settings for the invoice PDF.
	InvoicePDF *InvoiceRenderingTemplateRenderingSettingsInvoicePDFParams `form:"invoice_pdf" json:"invoice_pdf,omitempty"`
	// Rendering settings for invoice line items.
	LineItems   *InvoiceRenderingTemplateRenderingSettingsLineItemsParams   `form:"line_items" json:"line_items,omitempty"`
	UnsetFields []InvoiceRenderingTemplateRenderingSettingsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingTemplateRenderingSettingsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateRenderingSettingsParams.
type InvoiceRenderingTemplateRenderingSettingsParamsUnsetField string

const (
	InvoiceRenderingTemplateRenderingSettingsParamsUnsetFieldLineItems InvoiceRenderingTemplateRenderingSettingsParamsUnsetField = "line_items"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateRenderingSettingsParams) AddUnsetField(field InvoiceRenderingTemplateRenderingSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Deprecated: use rendering_settings.line_items.summary_items. Controls the grouping of line items into summary items which are displayed on the invoice, visible to customers. The policies are applied in order - only ungrouped line items from the previous policy are considered by the following policies.
type InvoiceRenderingTemplateSummaryItemPolicyParams struct {
	// Controls how each summary group is rendered on the invoice. `all` displays the summary line item, its constituent line items, and a group subtotal. `none` displays only the summary line item. Defaults to `all`.
	DisplayItems *string `form:"display_items" json:"display_items,omitempty"`
	// A CEL expression that takes a line item and returns a boolean indicating whether to include it in this grouping policy. If omitted, includes all ungrouped line items.
	Filter *string `form:"filter" json:"filter,omitempty"`
	// A CEL expression that takes a line item and returns a string. Line items with the same result are grouped into a summary item, using that result as its group title.
	GroupBy *string `form:"group_by" json:"group_by,omitempty"`
}

// Creates an invoice rendering template.
type InvoiceRenderingTemplateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Deprecated: use rendering_settings.line_items.hidden_if_zero. Controls how individual line items are displayed on the invoice, visible to customers.
	LineItemPolicy *InvoiceRenderingTemplateLineItemPolicyParams `form:"line_item_policy" json:"line_item_policy,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Nickname for the template that is hidden from customers
	Nickname *string `form:"nickname" json:"nickname,omitempty"`
	// Rendering settings for invoices using this template.
	RenderingSettings *InvoiceRenderingTemplateRenderingSettingsParams `form:"rendering_settings" json:"rendering_settings,omitempty"`
	// Deprecated: use rendering_settings.line_items.summary_items. Controls the grouping of line items into summary items which are displayed on the invoice, visible to customers. The policies are applied in order - only ungrouped line items from the previous policy are considered by the following policies.
	SummaryItemPolicies []*InvoiceRenderingTemplateSummaryItemPolicyParams `form:"summary_item_policies" json:"summary_item_policies,omitempty"`
	Version             *int64                                             `form:"version" json:"version,omitempty"`
	UnsetFields         []InvoiceRenderingTemplateParamsUnsetField         `form:"-" json:"-"`
}

// InvoiceRenderingTemplateParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateParams.
type InvoiceRenderingTemplateParamsUnsetField string

const (
	InvoiceRenderingTemplateParamsUnsetFieldLineItemPolicy      InvoiceRenderingTemplateParamsUnsetField = "line_item_policy"
	InvoiceRenderingTemplateParamsUnsetFieldMetadata            InvoiceRenderingTemplateParamsUnsetField = "metadata"
	InvoiceRenderingTemplateParamsUnsetFieldSummaryItemPolicies InvoiceRenderingTemplateParamsUnsetField = "summary_item_policies"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateParams) AddUnsetField(field InvoiceRenderingTemplateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceRenderingTemplateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceRenderingTemplateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Updates the status of an invoice rendering template to ‘archived' so no new Stripe objects (customers, invoices, etc.) can reference it. The template can also no longer be updated. However, if the template is already set on a Stripe object, it will continue to be applied on invoices generated by it.
type InvoiceRenderingTemplateArchiveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceRenderingTemplateArchiveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Unarchive an invoice rendering template so it can be used on new Stripe objects again.
type InvoiceRenderingTemplateUnarchiveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceRenderingTemplateUnarchiveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Deprecated: use rendering_settings.line_items.hidden_if_zero. Controls how individual line items are displayed on the invoice, visible to customers.
type InvoiceRenderingTemplateCreateLineItemPolicyParams struct {
	// A CEL expression that takes a line item and returns a boolean indicating whether to display it on the invoice.
	Display *string `form:"display" json:"display,omitempty"`
}

// Configuration for a repeatable block whose HTML comes from a CEL expression. Omit this hash on a keyed update to retain the saved expression; supply it to replace the expression.
type InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFBlockCustomHtmlCelParams struct {
	// A CEL expression that returns an HTML string, at most 5,000 characters. Required when `type` is `code_snippet`; rejected otherwise.
	CodeSnippet *string `form:"code_snippet" json:"code_snippet,omitempty"`
	// ID of a File containing one CEL expression that returns an HTML string, as UTF-8 text. Required when `type` is `file`; rejected otherwise.
	File *string `form:"file" json:"file,omitempty"`
	// How the CEL expression is supplied.
	Type *string `form:"type" json:"type"`
}

// Configuration for a repeatable literal text block. Omit this hash on a keyed update to retain saved text; supply it to replace the text.
type InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFBlockCustomPlainTextParams struct {
	// Literal text to render, preserving whitespace and newlines. Required, at most 10,000 characters; an empty string renders no text.
	PlainText *string `form:"plain_text" json:"plain_text"`
}

// Configuration for a custom CEL text block.
type InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFBlockCustomPlainTextCelParams struct {
	// A CEL expression that returns text using the invoice context.
	CelExpression *string `form:"cel_expression" json:"cel_expression"`
}

// Ordered invoice PDF blocks, at most 20. Include every default type exactly once; custom text blocks may repeat.
type InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFBlockParams struct {
	// Configuration for a repeatable block whose HTML comes from a CEL expression. Omit this hash on a keyed update to retain the saved expression; supply it to replace the expression.
	CustomHtmlCel *InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFBlockCustomHtmlCelParams `form:"custom_html_cel" json:"custom_html_cel,omitempty"`
	// Configuration for a repeatable literal text block. Omit this hash on a keyed update to retain saved text; supply it to replace the text.
	CustomPlainText *InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFBlockCustomPlainTextParams `form:"custom_plain_text" json:"custom_plain_text,omitempty"`
	// Configuration for a custom CEL text block.
	CustomPlainTextCel *InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFBlockCustomPlainTextCelParams `form:"custom_plain_text_cel" json:"custom_plain_text_cel,omitempty"`
	// A unique key within this template's blocks. Generated when omitted.
	Key *string `form:"key" json:"key,omitempty"`
	// The type of content block.
	Type *string `form:"type" json:"type"`
}

// Rendering settings for the invoice PDF.
type InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParams struct {
	// Ordered invoice PDF blocks, at most 20. Include every default type exactly once; custom text blocks may repeat.
	Blocks      []*InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFBlockParams     `form:"blocks" json:"blocks,omitempty"`
	UnsetFields []InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParams.
type InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParamsUnsetField string

const (
	InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParamsUnsetFieldBlocks InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParamsUnsetField = "blocks"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParams) AddUnsetField(field InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration for a custom column. Rejected for standard columns.
type InvoiceRenderingTemplateCreateRenderingSettingsLineItemsColumnCustomPlainTextCelParams struct {
	// A CEL expression that takes an invoice line item and returns a string. Maximum 1,024 characters. Required for a new custom column.
	CelExpression *string `form:"cel_expression" json:"cel_expression"`
}

// An ordered list of up to ten columns, including description, quantity, unit_price, tax, and amount exactly once each. Omit for the default table. Empty strings and empty lists are rejected.
type InvoiceRenderingTemplateCreateRenderingSettingsLineItemsColumnParams struct {
	// Configuration for a custom column. Rejected for standard columns.
	CustomPlainTextCel *InvoiceRenderingTemplateCreateRenderingSettingsLineItemsColumnCustomPlainTextCelParams `form:"custom_plain_text_cel" json:"custom_plain_text_cel,omitempty"`
	// A unique key within this template's columns. Generated when omitted. Maximum 100 ASCII letters, digits, underscores, or hyphens.
	Key *string `form:"key" json:"key,omitempty"`
	// The column heading. Standard columns use the localized default heading when empty. Omission preserves an existing column's label. Custom columns require a nonempty label.
	Label *string `form:"label" json:"label,omitempty"`
	// The standard column to display, or custom_plain_text_cel for a CEL column.
	Type *string `form:"type" json:"type"`
	// Tax defaults to auto, following invoice tax-display rules, and can be overridden with visible or hidden. Other columns default to visible and support visible or hidden. Omission preserves an existing column's visibility.
	Visibility *string `form:"visibility" json:"visibility,omitempty"`
}

// Summary policies applied in order to ungrouped lines. At most ten entries.
type InvoiceRenderingTemplateCreateRenderingSettingsLineItemsSummaryItemParams struct {
	// Controls how each summary group is rendered on the invoice. `all` displays the summary line item, its constituent line items, and a group subtotal. `none` displays only the summary line item. Defaults to `all`.
	DisplayItems *string `form:"display_items" json:"display_items,omitempty"`
	// A CEL expression that takes a line item and returns a boolean indicating whether to include it in this grouping policy. If omitted, includes all ungrouped line items.
	Filter *string `form:"filter" json:"filter,omitempty"`
	// A CEL expression that takes a line item and returns a string. Line items with the same result are grouped into a summary item, using that result as its group title.
	GroupBy *string `form:"group_by" json:"group_by,omitempty"`
}

// Rendering settings for invoice line items.
type InvoiceRenderingTemplateCreateRenderingSettingsLineItemsParams struct {
	// An ordered list of up to ten columns, including description, quantity, unit_price, tax, and amount exactly once each. Omit for the default table. Empty strings and empty lists are rejected.
	Columns []*InvoiceRenderingTemplateCreateRenderingSettingsLineItemsColumnParams `form:"columns" json:"columns,omitempty"`
	// A boolean CEL expression. Hide a line when its amount is zero and the expression is true. Maximum 1,024 characters.
	HiddenIfZero *string `form:"hidden_if_zero" json:"hidden_if_zero,omitempty"`
	// Summary policies applied in order to ungrouped lines. At most ten entries.
	SummaryItems []*InvoiceRenderingTemplateCreateRenderingSettingsLineItemsSummaryItemParams `form:"summary_items" json:"summary_items,omitempty"`
}

// Rendering settings for invoices using this template.
type InvoiceRenderingTemplateCreateRenderingSettingsParams struct {
	// Rendering settings for the invoice PDF.
	InvoicePDF *InvoiceRenderingTemplateCreateRenderingSettingsInvoicePDFParams `form:"invoice_pdf" json:"invoice_pdf,omitempty"`
	// Rendering settings for invoice line items.
	LineItems *InvoiceRenderingTemplateCreateRenderingSettingsLineItemsParams `form:"line_items" json:"line_items,omitempty"`
}

// Deprecated: use rendering_settings.line_items.summary_items. Controls the grouping of line items into summary items which are displayed on the invoice, visible to customers. The policies are applied in order - only ungrouped line items from the previous policy are considered by the following policies.
type InvoiceRenderingTemplateCreateSummaryItemPolicyParams struct {
	// Controls how each summary group is rendered on the invoice. `all` displays the summary line item, its constituent line items, and a group subtotal. `none` displays only the summary line item. Defaults to `all`.
	DisplayItems *string `form:"display_items" json:"display_items,omitempty"`
	// A CEL expression that takes a line item and returns a boolean indicating whether to include it in this grouping policy. If omitted, includes all ungrouped line items.
	Filter *string `form:"filter" json:"filter,omitempty"`
	// A CEL expression that takes a line item and returns a string. Line items with the same result are grouped into a summary item, using that result as its group title.
	GroupBy *string `form:"group_by" json:"group_by,omitempty"`
}

// Creates an invoice rendering template.
type InvoiceRenderingTemplateCreateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Deprecated: use rendering_settings.line_items.hidden_if_zero. Controls how individual line items are displayed on the invoice, visible to customers.
	LineItemPolicy *InvoiceRenderingTemplateCreateLineItemPolicyParams `form:"line_item_policy" json:"line_item_policy,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Nickname for the template that is hidden from customers
	Nickname *string `form:"nickname" json:"nickname,omitempty"`
	// Rendering settings for invoices using this template.
	RenderingSettings *InvoiceRenderingTemplateCreateRenderingSettingsParams `form:"rendering_settings" json:"rendering_settings,omitempty"`
	// Deprecated: use rendering_settings.line_items.summary_items. Controls the grouping of line items into summary items which are displayed on the invoice, visible to customers. The policies are applied in order - only ungrouped line items from the previous policy are considered by the following policies.
	SummaryItemPolicies []*InvoiceRenderingTemplateCreateSummaryItemPolicyParams `form:"summary_item_policies" json:"summary_item_policies,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceRenderingTemplateCreateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceRenderingTemplateCreateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves an invoice rendering template with the given ID. It by default returns the latest version of the template. Optionally, specify a version to see previous versions.
type InvoiceRenderingTemplateRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand  []*string `form:"expand" json:"expand,omitempty"`
	Version *int64    `form:"version" json:"version,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *InvoiceRenderingTemplateRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Deprecated: use rendering_settings.line_items.hidden_if_zero. Controls how individual line items are displayed on the invoice, visible to customers.
type InvoiceRenderingTemplateUpdateLineItemPolicyParams struct {
	// A CEL expression that takes a line item and returns a boolean indicating whether to display it on the invoice.
	Display *string `form:"display" json:"display,omitempty"`
}

// Configuration for a repeatable block whose HTML comes from a CEL expression. Omit this hash on a keyed update to retain the saved expression; supply it to replace the expression.
type InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFBlockCustomHtmlCelParams struct {
	// A CEL expression that returns an HTML string, at most 5,000 characters. Required when `type` is `code_snippet`; rejected otherwise.
	CodeSnippet *string `form:"code_snippet" json:"code_snippet,omitempty"`
	// ID of a File containing one CEL expression that returns an HTML string, as UTF-8 text. Required when `type` is `file`; rejected otherwise.
	File *string `form:"file" json:"file,omitempty"`
	// How the CEL expression is supplied.
	Type *string `form:"type" json:"type"`
}

// Configuration for a repeatable literal text block. Omit this hash on a keyed update to retain saved text; supply it to replace the text.
type InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFBlockCustomPlainTextParams struct {
	// Literal text to render, preserving whitespace and newlines. Required, at most 10,000 characters; an empty string renders no text.
	PlainText *string `form:"plain_text" json:"plain_text"`
}

// Configuration for a custom CEL text block.
type InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFBlockCustomPlainTextCelParams struct {
	// A CEL expression that returns text using the invoice context.
	CelExpression *string `form:"cel_expression" json:"cel_expression"`
}

// The complete replacement order of at most 20 invoice PDF blocks. Keys retain saved configuration when its hash is omitted. Omitted custom blocks are removed; include every default type exactly once. Omit blocks to preserve settings, or supply an empty string to reset to defaults.
type InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFBlockParams struct {
	// Configuration for a repeatable block whose HTML comes from a CEL expression. Omit this hash on a keyed update to retain the saved expression; supply it to replace the expression.
	CustomHtmlCel *InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFBlockCustomHtmlCelParams `form:"custom_html_cel" json:"custom_html_cel,omitempty"`
	// Configuration for a repeatable literal text block. Omit this hash on a keyed update to retain saved text; supply it to replace the text.
	CustomPlainText *InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFBlockCustomPlainTextParams `form:"custom_plain_text" json:"custom_plain_text,omitempty"`
	// Configuration for a custom CEL text block.
	CustomPlainTextCel *InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFBlockCustomPlainTextCelParams `form:"custom_plain_text_cel" json:"custom_plain_text_cel,omitempty"`
	// A unique key within this template's blocks. Generated when omitted.
	Key *string `form:"key" json:"key,omitempty"`
	// The type of content block. Required when updating a block without a key matching an existing block in the current template version. For a matching key, omit type to retain the existing type; if supplied, it must match.
	Type *string `form:"type" json:"type,omitempty"`
}

// Rendering settings for the invoice PDF.
type InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParams struct {
	// The complete replacement order of at most 20 invoice PDF blocks. Keys retain saved configuration when its hash is omitted. Omitted custom blocks are removed; include every default type exactly once. Omit blocks to preserve settings, or supply an empty string to reset to defaults.
	Blocks      []*InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFBlockParams     `form:"blocks" json:"blocks,omitempty"`
	UnsetFields []InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParams.
type InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParamsUnsetField string

const (
	InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParamsUnsetFieldBlocks InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParamsUnsetField = "blocks"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParams) AddUnsetField(field InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Configuration for a custom column. Rejected for standard columns.
type InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnCustomPlainTextCelParams struct {
	// A CEL expression that takes an invoice line item and returns a string. Maximum 1,024 characters. Required for a new custom column; omission preserves an existing column's expression.
	CelExpression *string `form:"cel_expression" json:"cel_expression,omitempty"`
}

// The complete ordered column list, up to ten columns including description, quantity, unit_price, tax, and amount exactly once each. Match existing columns by key; omitted custom columns are removed. Omit to preserve settings, or pass an empty string to restore the default table. Empty lists are rejected.
type InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParams struct {
	// Configuration for a custom column. Rejected for standard columns.
	CustomPlainTextCel *InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnCustomPlainTextCelParams `form:"custom_plain_text_cel" json:"custom_plain_text_cel,omitempty"`
	// A unique key within this template's columns. Generated when omitted. Maximum 100 ASCII letters, digits, underscores, or hyphens.
	Key *string `form:"key" json:"key,omitempty"`
	// The column heading. Standard columns use the localized default heading when empty. Omission preserves an existing column's label. Custom columns require a nonempty label.
	Label *string `form:"label" json:"label,omitempty"`
	// The column type. Required for a new key; immutable for an existing key. Omit to retain the existing type.
	Type *string `form:"type" json:"type,omitempty"`
	// Tax defaults to auto, following invoice tax-display rules, and can be overridden with visible or hidden. Other columns default to visible and support visible or hidden. Omission preserves an existing column's visibility.
	Visibility  *string                                                                          `form:"visibility" json:"visibility,omitempty"`
	UnsetFields []InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParams.
type InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParamsUnsetField string

const (
	InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParamsUnsetFieldLabel InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParamsUnsetField = "label"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParams) AddUnsetField(field InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Summary policies applied in order to ungrouped lines. At most ten entries. Omit to preserve; send an empty string to remove all policies.
type InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParams struct {
	// Display underlying lines with all, or only the summary with none. Defaults to all. Send an empty string to clear.
	DisplayItems *string `form:"display_items" json:"display_items,omitempty"`
	// A boolean CEL expression selecting eligible lines. Send an empty string to clear. Maximum 1,024 characters.
	Filter *string `form:"filter" json:"filter,omitempty"`
	// A string CEL expression defining group titles. Send an empty string to clear. Maximum 1,024 characters.
	GroupBy     *string                                                                               `form:"group_by" json:"group_by,omitempty"`
	UnsetFields []InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParams.
type InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParamsUnsetField string

const (
	InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParamsUnsetFieldDisplayItems InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParamsUnsetField = "display_items"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParams) AddUnsetField(field InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Rendering settings for invoice line items.
type InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParams struct {
	// The complete ordered column list, up to ten columns including description, quantity, unit_price, tax, and amount exactly once each. Match existing columns by key; omitted custom columns are removed. Omit to preserve settings, or pass an empty string to restore the default table. Empty lists are rejected.
	Columns []*InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsColumnParams `form:"columns" json:"columns,omitempty"`
	// A boolean CEL expression. Hide a line when its amount is zero and the expression is true. Maximum 1,024 characters. Omit to preserve; send an empty string to clear.
	HiddenIfZero *string `form:"hidden_if_zero" json:"hidden_if_zero,omitempty"`
	// Summary policies applied in order to ungrouped lines. At most ten entries. Omit to preserve; send an empty string to remove all policies.
	SummaryItems []*InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsSummaryItemParams `form:"summary_items" json:"summary_items,omitempty"`
	UnsetFields  []InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParamsUnsetField   `form:"-" json:"-"`
}

// InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParams.
type InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParamsUnsetField string

const (
	InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParamsUnsetFieldColumns      InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParamsUnsetField = "columns"
	InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParamsUnsetFieldSummaryItems InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParamsUnsetField = "summary_items"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParams) AddUnsetField(field InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Rendering settings for invoices using this template.
type InvoiceRenderingTemplateUpdateRenderingSettingsParams struct {
	// Rendering settings for the invoice PDF.
	InvoicePDF *InvoiceRenderingTemplateUpdateRenderingSettingsInvoicePDFParams `form:"invoice_pdf" json:"invoice_pdf,omitempty"`
	// Rendering settings for invoice line items.
	LineItems   *InvoiceRenderingTemplateUpdateRenderingSettingsLineItemsParams   `form:"line_items" json:"line_items,omitempty"`
	UnsetFields []InvoiceRenderingTemplateUpdateRenderingSettingsParamsUnsetField `form:"-" json:"-"`
}

// InvoiceRenderingTemplateUpdateRenderingSettingsParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateUpdateRenderingSettingsParams.
type InvoiceRenderingTemplateUpdateRenderingSettingsParamsUnsetField string

const (
	InvoiceRenderingTemplateUpdateRenderingSettingsParamsUnsetFieldLineItems InvoiceRenderingTemplateUpdateRenderingSettingsParamsUnsetField = "line_items"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateUpdateRenderingSettingsParams) AddUnsetField(field InvoiceRenderingTemplateUpdateRenderingSettingsParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// Deprecated: use rendering_settings.line_items.summary_items. Controls the grouping of line items into summary items which are displayed on the invoice, visible to customers. The policies are applied in order - only ungrouped line items from the previous policy are considered by the following policies.
type InvoiceRenderingTemplateUpdateSummaryItemPolicyParams struct {
	// Controls how each summary group is rendered on the invoice. `all` displays the summary line item, its constituent line items, and a group subtotal. `none` displays only the summary line item. Defaults to `all`.
	DisplayItems *string `form:"display_items" json:"display_items,omitempty"`
	// A CEL expression that takes a line item and returns a boolean indicating whether to include it in this grouping policy. If omitted, includes all ungrouped line items.
	Filter *string `form:"filter" json:"filter,omitempty"`
	// A CEL expression that takes a line item and returns a string. Line items with the same result are grouped into a summary item, using that result as its group title.
	GroupBy *string `form:"group_by" json:"group_by,omitempty"`
}

// Updates an existing invoice rendering template.
type InvoiceRenderingTemplateUpdateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Deprecated: use rendering_settings.line_items.hidden_if_zero. Controls how individual line items are displayed on the invoice, visible to customers.
	LineItemPolicy *InvoiceRenderingTemplateUpdateLineItemPolicyParams `form:"line_item_policy" json:"line_item_policy,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `form:"metadata" json:"metadata,omitempty"`
	// Nickname for the template that is hidden from customers
	Nickname *string `form:"nickname" json:"nickname,omitempty"`
	// Rendering settings for invoices using this template.
	RenderingSettings *InvoiceRenderingTemplateUpdateRenderingSettingsParams `form:"rendering_settings" json:"rendering_settings,omitempty"`
	// Deprecated: use rendering_settings.line_items.summary_items. Controls the grouping of line items into summary items which are displayed on the invoice, visible to customers. The policies are applied in order - only ungrouped line items from the previous policy are considered by the following policies.
	SummaryItemPolicies []*InvoiceRenderingTemplateUpdateSummaryItemPolicyParams `form:"summary_item_policies" json:"summary_item_policies,omitempty"`
	UnsetFields         []InvoiceRenderingTemplateUpdateParamsUnsetField         `form:"-" json:"-"`
}

// InvoiceRenderingTemplateUpdateParamsUnsetField is the list of fields that can be cleared/unset on InvoiceRenderingTemplateUpdateParams.
type InvoiceRenderingTemplateUpdateParamsUnsetField string

const (
	InvoiceRenderingTemplateUpdateParamsUnsetFieldLineItemPolicy      InvoiceRenderingTemplateUpdateParamsUnsetField = "line_item_policy"
	InvoiceRenderingTemplateUpdateParamsUnsetFieldMetadata            InvoiceRenderingTemplateUpdateParamsUnsetField = "metadata"
	InvoiceRenderingTemplateUpdateParamsUnsetFieldSummaryItemPolicies InvoiceRenderingTemplateUpdateParamsUnsetField = "summary_item_policies"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *InvoiceRenderingTemplateUpdateParams) AddUnsetField(field InvoiceRenderingTemplateUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *InvoiceRenderingTemplateUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *InvoiceRenderingTemplateUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Deprecated: use rendering_settings.line_items.hidden_if_zero. The policy that controls how individual line items are rendered
type InvoiceRenderingTemplateLineItemPolicy struct {
	// A CEL expression that takes in a line item and returns a string indicating whether the line item should be 'hidden_if_zero' or 'visible'.
	//  If 'hidden_if_zero', the line item will be hidden if the line item's amount is zero on the invoice.
	//  If 'visible', the line item will be shown regardless of the line item's amount.
	Display string `json:"display"`
}
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCel struct {
	// The inline CEL expression for this block. Present only when `type` is `code_snippet`.
	CodeSnippet string `json:"code_snippet,omitempty"`
	// ID of the File that contains the CEL expression for this block. Present only when `type` is `file`.
	File string `json:"file,omitempty"`
	// Where the CEL expression for this block comes from.
	Type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCelType `json:"type"`
}
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomPlainText struct {
	// Literal text to render, preserving whitespace and newlines.
	PlainText string `json:"plain_text"`
}
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomPlainTextCel struct {
	// A CEL expression that returns text using the invoice context.
	CelExpression string `json:"cel_expression"`
}

// The ordered invoice PDF blocks.
type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlock struct {
	CustomHtmlCel      *InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomHtmlCel      `json:"custom_html_cel,omitempty"`
	CustomPlainText    *InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomPlainText    `json:"custom_plain_text,omitempty"`
	CustomPlainTextCel *InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockCustomPlainTextCel `json:"custom_plain_text_cel,omitempty"`
	// The key of this block in the template.
	Key string `json:"key"`
	// The type of content block
	Type InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlockType `json:"type"`
}
type InvoiceRenderingTemplateRenderingSettingsInvoicePDF struct {
	// The ordered invoice PDF blocks.
	Blocks []*InvoiceRenderingTemplateRenderingSettingsInvoicePDFBlock `json:"blocks"`
}
type InvoiceRenderingTemplateRenderingSettingsLineItemsColumnCustomPlainTextCel struct {
	// The merchant's CEL expression for this column.
	CelExpression string `json:"cel_expression"`
}

// The ordered line item columns. Null uses the default columns.
type InvoiceRenderingTemplateRenderingSettingsLineItemsColumn struct {
	CustomPlainTextCel *InvoiceRenderingTemplateRenderingSettingsLineItemsColumnCustomPlainTextCel `json:"custom_plain_text_cel,omitempty"`
	// The stable key of this column within the template.
	Key string `json:"key"`
	// The merchant's column heading. Null uses the standard heading in the invoice's language.
	Label string `json:"label"`
	// The type of column.
	Type InvoiceRenderingTemplateRenderingSettingsLineItemsColumnType `json:"type"`
	// The column visibility mode. Tax defaults to auto, following invoice tax-display rules. Merchants can override it with visible or hidden; other columns use visible or hidden.
	Visibility InvoiceRenderingTemplateRenderingSettingsLineItemsColumnVisibility `json:"visibility"`
}

// The saved summary policies, applied in order. Null when unset.
type InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItem struct {
	// Either `all` or `none`. For all summary items created from this policy, if `all`, every line item will be shown under the summary item header. If `none`, the line items will be hidden and only the summary item header will be shown.
	DisplayItems string `json:"display_items"`
	// A CEL expression that takes in a line item and returns a boolean indicating whether the line item should be considered when grouping.
	Filter string `json:"filter"`
	// A CEL expression that takes in a line item and returns a string. Line items with the same string results are put in the same summary items. The string result will become the description of the summary item.
	GroupBy string `json:"group_by"`
}

// Rendering settings for invoice line items.
type InvoiceRenderingTemplateRenderingSettingsLineItems struct {
	// The ordered line item columns. Null uses the default columns.
	Columns []*InvoiceRenderingTemplateRenderingSettingsLineItemsColumn `json:"columns"`
	// The saved boolean CEL expression for hiding zero-amount lines. Null when unset.
	HiddenIfZero string `json:"hidden_if_zero"`
	// The saved summary policies, applied in order. Null when unset.
	SummaryItems []*InvoiceRenderingTemplateRenderingSettingsLineItemsSummaryItem `json:"summary_items"`
}
type InvoiceRenderingTemplateRenderingSettings struct {
	InvoicePDF *InvoiceRenderingTemplateRenderingSettingsInvoicePDF `json:"invoice_pdf"`
	// Rendering settings for invoice line items.
	LineItems *InvoiceRenderingTemplateRenderingSettingsLineItems `json:"line_items,omitempty"`
}

// Deprecated: use rendering_settings.line_items.summary_items. The policies that control how line items are grouped into summary items
type InvoiceRenderingTemplateSummaryItemPolicy struct {
	// Either `all` or `none`. For all summary items created from this policy, if `all`, every line item will be shown under the summary item header. If `none`, the line items will be hidden and only the summary item header will be shown.
	DisplayItems string `json:"display_items"`
	// A CEL expression that takes in a line item and returns a boolean indicating whether the line item should be considered when grouping.
	Filter string `json:"filter"`
	// A CEL expression that takes in a line item and returns a string. Line items with the same string results are put in the same summary items. The string result will become the description of the summary item.
	GroupBy string `json:"group_by"`
}

// Invoice Rendering Templates are used to configure how invoices are rendered on surfaces like the PDF. Invoice Rendering Templates
// can be created from within the Dashboard, and they can be used over the API when creating invoices.
type InvoiceRenderingTemplate struct {
	APIResource
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// Deprecated: use rendering_settings.line_items.hidden_if_zero. The policy that controls how individual line items are rendered
	LineItemPolicy *InvoiceRenderingTemplateLineItemPolicy `json:"line_item_policy,omitempty"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// A brief description of the template, hidden from customers
	Nickname string `json:"nickname"`
	// String representing the object's type. Objects of the same type share the same value.
	Object            string                                     `json:"object"`
	RenderingSettings *InvoiceRenderingTemplateRenderingSettings `json:"rendering_settings,omitempty"`
	// The status of the template, one of `active` or `archived`.
	Status InvoiceRenderingTemplateStatus `json:"status"`
	// Deprecated: use rendering_settings.line_items.summary_items. The policies that control how line items are grouped into summary items
	SummaryItemPolicies []*InvoiceRenderingTemplateSummaryItemPolicy `json:"summary_item_policies,omitempty"`
	// Version of this template; version increases by one when an update on the template changes any field that controls invoice rendering
	Version int64 `json:"version"`
}

// InvoiceRenderingTemplateList is a list of InvoiceRenderingTemplates as retrieved from a list endpoint.
type InvoiceRenderingTemplateList struct {
	APIResource
	ListMeta
	Data []*InvoiceRenderingTemplate `json:"data"`
}
