//
//
// File generated from our OpenAPI spec
//
//

package stripe

// The status of the payment, one of `open`, `paid`, or `past_due`
type QuotePreviewInvoiceAmountsDueStatus string

// List of values that QuotePreviewInvoiceAmountsDueStatus can take
const (
	QuotePreviewInvoiceAmountsDueStatusOpen    QuotePreviewInvoiceAmountsDueStatus = "open"
	QuotePreviewInvoiceAmountsDueStatusPaid    QuotePreviewInvoiceAmountsDueStatus = "paid"
	QuotePreviewInvoiceAmountsDueStatusPastDue QuotePreviewInvoiceAmountsDueStatus = "past_due"
)

// Describes whether the quote line is affecting a new schedule or an existing schedule.
type QuotePreviewInvoiceAppliesToType string

// List of values that QuotePreviewInvoiceAppliesToType can take
const (
	QuotePreviewInvoiceAppliesToTypeNewReference         QuotePreviewInvoiceAppliesToType = "new_reference"
	QuotePreviewInvoiceAppliesToTypeSubscriptionSchedule QuotePreviewInvoiceAppliesToType = "subscription_schedule"
)

// If Stripe disabled automatic tax, this enum describes why.
type QuotePreviewInvoiceAutomaticTaxDisabledReason string

// List of values that QuotePreviewInvoiceAutomaticTaxDisabledReason can take
const (
	QuotePreviewInvoiceAutomaticTaxDisabledReasonFinalizationRequiresLocationInputs QuotePreviewInvoiceAutomaticTaxDisabledReason = "finalization_requires_location_inputs"
	QuotePreviewInvoiceAutomaticTaxDisabledReasonFinalizationSystemError            QuotePreviewInvoiceAutomaticTaxDisabledReason = "finalization_system_error"
)

// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
type QuotePreviewInvoiceAutomaticTaxEnablementDetailsSource string

// List of values that QuotePreviewInvoiceAutomaticTaxEnablementDetailsSource can take
const (
	QuotePreviewInvoiceAutomaticTaxEnablementDetailsSourceExplicit                    QuotePreviewInvoiceAutomaticTaxEnablementDetailsSource = "explicit"
	QuotePreviewInvoiceAutomaticTaxEnablementDetailsSourceManagedPayments             QuotePreviewInvoiceAutomaticTaxEnablementDetailsSource = "managed_payments"
	QuotePreviewInvoiceAutomaticTaxEnablementDetailsSourceTaxIntegrationConfiguration QuotePreviewInvoiceAutomaticTaxEnablementDetailsSource = "tax_integration_configuration"
)

// Type of the account referenced.
type QuotePreviewInvoiceAutomaticTaxLiabilityType string

// List of values that QuotePreviewInvoiceAutomaticTaxLiabilityType can take
const (
	QuotePreviewInvoiceAutomaticTaxLiabilityTypeAccount     QuotePreviewInvoiceAutomaticTaxLiabilityType = "account"
	QuotePreviewInvoiceAutomaticTaxLiabilityTypeApplication QuotePreviewInvoiceAutomaticTaxLiabilityType = "application"
	QuotePreviewInvoiceAutomaticTaxLiabilityTypeSelf        QuotePreviewInvoiceAutomaticTaxLiabilityType = "self"
)

// The status of the most recent automated tax calculation for this invoice.
type QuotePreviewInvoiceAutomaticTaxStatus string

// List of values that QuotePreviewInvoiceAutomaticTaxStatus can take
const (
	QuotePreviewInvoiceAutomaticTaxStatusComplete               QuotePreviewInvoiceAutomaticTaxStatus = "complete"
	QuotePreviewInvoiceAutomaticTaxStatusFailed                 QuotePreviewInvoiceAutomaticTaxStatus = "failed"
	QuotePreviewInvoiceAutomaticTaxStatusRequiresLocationInputs QuotePreviewInvoiceAutomaticTaxStatus = "requires_location_inputs"
)

// Indicates the reason why the invoice was created.
//
// * `manual`: Unrelated to a subscription, for example, created via the invoice editor.
// * `subscription`: No longer in use. Applies to subscriptions from before May 2018 where no distinction was made between updates, cycles, and thresholds.
// * `subscription_create`: A new subscription was created.
// * `subscription_cycle`: A subscription advanced into a new period.
// * `subscription_threshold`: A subscription reached a billing threshold.
// * `subscription_update`: A subscription was updated.
// * `upcoming`: Reserved for upcoming invoices created through the Create Preview Invoice API or when an `invoice.upcoming` event is generated for an upcoming invoice on a subscription.
type QuotePreviewInvoiceBillingReason string

// List of values that QuotePreviewInvoiceBillingReason can take
const (
	QuotePreviewInvoiceBillingReasonAutomaticPendingInvoiceItemInvoice QuotePreviewInvoiceBillingReason = "automatic_pending_invoice_item_invoice"
	QuotePreviewInvoiceBillingReasonManual                             QuotePreviewInvoiceBillingReason = "manual"
	QuotePreviewInvoiceBillingReasonQuoteAccept                        QuotePreviewInvoiceBillingReason = "quote_accept"
	QuotePreviewInvoiceBillingReasonSubscription                       QuotePreviewInvoiceBillingReason = "subscription"
	QuotePreviewInvoiceBillingReasonSubscriptionCreate                 QuotePreviewInvoiceBillingReason = "subscription_create"
	QuotePreviewInvoiceBillingReasonSubscriptionCycle                  QuotePreviewInvoiceBillingReason = "subscription_cycle"
	QuotePreviewInvoiceBillingReasonSubscriptionThreshold              QuotePreviewInvoiceBillingReason = "subscription_threshold"
	QuotePreviewInvoiceBillingReasonSubscriptionUpdate                 QuotePreviewInvoiceBillingReason = "subscription_update"
	QuotePreviewInvoiceBillingReasonUpcoming                           QuotePreviewInvoiceBillingReason = "upcoming"
)

// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this invoice using the default source attached to the customer. When sending an invoice, Stripe will email this invoice to the customer with payment instructions.
type QuotePreviewInvoiceCollectionMethod string

// List of values that QuotePreviewInvoiceCollectionMethod can take
const (
	QuotePreviewInvoiceCollectionMethodChargeAutomatically QuotePreviewInvoiceCollectionMethod = "charge_automatically"
	QuotePreviewInvoiceCollectionMethodSendInvoice         QuotePreviewInvoiceCollectionMethod = "send_invoice"
)

// The customer's tax exempt status. Until the invoice is finalized, this field will equal `customer.tax_exempt`. Once the invoice is finalized, this field will no longer be updated.
type QuotePreviewInvoiceCustomerTaxExempt string

// List of values that QuotePreviewInvoiceCustomerTaxExempt can take
const (
	QuotePreviewInvoiceCustomerTaxExemptExempt  QuotePreviewInvoiceCustomerTaxExempt = "exempt"
	QuotePreviewInvoiceCustomerTaxExemptNone    QuotePreviewInvoiceCustomerTaxExempt = "none"
	QuotePreviewInvoiceCustomerTaxExemptReverse QuotePreviewInvoiceCustomerTaxExempt = "reverse"
)

// The type of the tax ID, one of `ad_nrt`, `ar_cuit`, `eu_vat`, `bo_tin`, `br_cnpj`, `br_cpf`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `eu_oss_vat`, `hr_oib`, `pe_ruc`, `ro_tin`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, `vn_tin`, `gb_vat`, `nz_gst`, `au_abn`, `au_arn`, `in_gst`, `no_vat`, `no_voec`, `za_vat`, `ch_vat`, `mx_rfc`, `sg_uen`, `ru_inn`, `ru_kpp`, `ca_bn`, `hk_br`, `es_cif`, `pl_nip`, `it_cf`, `fo_vat`, `gi_tin`, `py_ruc`, `tw_vat`, `th_vat`, `jp_cn`, `jp_rn`, `jp_trn`, `li_uid`, `li_vat`, `lk_vat`, `my_itn`, `us_ein`, `kr_brn`, `ca_qst`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `my_sst`, `sg_gst`, `ae_trn`, `cl_tin`, `sa_vat`, `id_npwp`, `my_frp`, `il_vat`, `ge_vat`, `ua_vat`, `is_vat`, `bg_uic`, `hu_tin`, `si_tin`, `ke_pin`, `tr_tin`, `eg_tin`, `ph_tin`, `al_tin`, `bh_vat`, `kz_bin`, `ng_tin`, `om_vat`, `de_stn`, `ch_uid`, `tz_vat`, `uz_vat`, `uz_tin`, `md_vat`, `ma_vat`, `by_tin`, `ao_tin`, `bs_tin`, `bb_tin`, `cd_nif`, `mr_nif`, `me_pib`, `zw_tin`, `ba_tin`, `gn_nif`, `mk_vat`, `sr_fin`, `sn_ninea`, `am_tin`, `np_pan`, `tj_tin`, `ug_tin`, `zm_tin`, `kh_tin`, `aw_tin`, `az_tin`, `bd_bin`, `au_acn`, `nz_bn`, `pt_nif`, `cz_dic`, `fr_siret`, `fr_siren`, `fr_spi`, `sm_coe`, `tt_vat`, `tt_bir`, `mu_vat`, `mz_nuit`, `au_wpn`, `md_cf`, `is_kt`, `bj_ifu`, `et_tin`, `kg_tin`, `la_tin`, `cm_niu`, `cv_nif`, `bf_ifu`, `ic_nif`, `gh_tin`, `bw_vat`, `ci_vat`, or `unknown`
type QuotePreviewInvoiceCustomerTaxIDType string

// List of values that QuotePreviewInvoiceCustomerTaxIDType can take
const (
	QuotePreviewInvoiceCustomerTaxIDTypeADNRT    QuotePreviewInvoiceCustomerTaxIDType = "ad_nrt"
	QuotePreviewInvoiceCustomerTaxIDTypeAETRN    QuotePreviewInvoiceCustomerTaxIDType = "ae_trn"
	QuotePreviewInvoiceCustomerTaxIDTypeAlTin    QuotePreviewInvoiceCustomerTaxIDType = "al_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeAmTin    QuotePreviewInvoiceCustomerTaxIDType = "am_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeAoTin    QuotePreviewInvoiceCustomerTaxIDType = "ao_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeARCUIT   QuotePreviewInvoiceCustomerTaxIDType = "ar_cuit"
	QuotePreviewInvoiceCustomerTaxIDTypeAUABN    QuotePreviewInvoiceCustomerTaxIDType = "au_abn"
	QuotePreviewInvoiceCustomerTaxIDTypeAuAcn    QuotePreviewInvoiceCustomerTaxIDType = "au_acn"
	QuotePreviewInvoiceCustomerTaxIDTypeAUARN    QuotePreviewInvoiceCustomerTaxIDType = "au_arn"
	QuotePreviewInvoiceCustomerTaxIDTypeAuWpn    QuotePreviewInvoiceCustomerTaxIDType = "au_wpn"
	QuotePreviewInvoiceCustomerTaxIDTypeAwTin    QuotePreviewInvoiceCustomerTaxIDType = "aw_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeAzTin    QuotePreviewInvoiceCustomerTaxIDType = "az_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeBaTin    QuotePreviewInvoiceCustomerTaxIDType = "ba_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeBbTin    QuotePreviewInvoiceCustomerTaxIDType = "bb_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeBdBin    QuotePreviewInvoiceCustomerTaxIDType = "bd_bin"
	QuotePreviewInvoiceCustomerTaxIDTypeBfIfu    QuotePreviewInvoiceCustomerTaxIDType = "bf_ifu"
	QuotePreviewInvoiceCustomerTaxIDTypeBGUIC    QuotePreviewInvoiceCustomerTaxIDType = "bg_uic"
	QuotePreviewInvoiceCustomerTaxIDTypeBhVAT    QuotePreviewInvoiceCustomerTaxIDType = "bh_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeBjIfu    QuotePreviewInvoiceCustomerTaxIDType = "bj_ifu"
	QuotePreviewInvoiceCustomerTaxIDTypeBOTIN    QuotePreviewInvoiceCustomerTaxIDType = "bo_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeBRCNPJ   QuotePreviewInvoiceCustomerTaxIDType = "br_cnpj"
	QuotePreviewInvoiceCustomerTaxIDTypeBRCPF    QuotePreviewInvoiceCustomerTaxIDType = "br_cpf"
	QuotePreviewInvoiceCustomerTaxIDTypeBsTin    QuotePreviewInvoiceCustomerTaxIDType = "bs_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeBwVAT    QuotePreviewInvoiceCustomerTaxIDType = "bw_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeByTin    QuotePreviewInvoiceCustomerTaxIDType = "by_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeCABN     QuotePreviewInvoiceCustomerTaxIDType = "ca_bn"
	QuotePreviewInvoiceCustomerTaxIDTypeCAGSTHST QuotePreviewInvoiceCustomerTaxIDType = "ca_gst_hst"
	QuotePreviewInvoiceCustomerTaxIDTypeCAPSTBC  QuotePreviewInvoiceCustomerTaxIDType = "ca_pst_bc"
	QuotePreviewInvoiceCustomerTaxIDTypeCAPSTMB  QuotePreviewInvoiceCustomerTaxIDType = "ca_pst_mb"
	QuotePreviewInvoiceCustomerTaxIDTypeCAPSTSK  QuotePreviewInvoiceCustomerTaxIDType = "ca_pst_sk"
	QuotePreviewInvoiceCustomerTaxIDTypeCAQST    QuotePreviewInvoiceCustomerTaxIDType = "ca_qst"
	QuotePreviewInvoiceCustomerTaxIDTypeCdNif    QuotePreviewInvoiceCustomerTaxIDType = "cd_nif"
	QuotePreviewInvoiceCustomerTaxIDTypeCHUID    QuotePreviewInvoiceCustomerTaxIDType = "ch_uid"
	QuotePreviewInvoiceCustomerTaxIDTypeCHVAT    QuotePreviewInvoiceCustomerTaxIDType = "ch_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeCiVAT    QuotePreviewInvoiceCustomerTaxIDType = "ci_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeCLTIN    QuotePreviewInvoiceCustomerTaxIDType = "cl_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeCmNiu    QuotePreviewInvoiceCustomerTaxIDType = "cm_niu"
	QuotePreviewInvoiceCustomerTaxIDTypeCNTIN    QuotePreviewInvoiceCustomerTaxIDType = "cn_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeCONIT    QuotePreviewInvoiceCustomerTaxIDType = "co_nit"
	QuotePreviewInvoiceCustomerTaxIDTypeCRTIN    QuotePreviewInvoiceCustomerTaxIDType = "cr_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeCvNif    QuotePreviewInvoiceCustomerTaxIDType = "cv_nif"
	QuotePreviewInvoiceCustomerTaxIDTypeCzDic    QuotePreviewInvoiceCustomerTaxIDType = "cz_dic"
	QuotePreviewInvoiceCustomerTaxIDTypeDEStn    QuotePreviewInvoiceCustomerTaxIDType = "de_stn"
	QuotePreviewInvoiceCustomerTaxIDTypeDORCN    QuotePreviewInvoiceCustomerTaxIDType = "do_rcn"
	QuotePreviewInvoiceCustomerTaxIDTypeECRUC    QuotePreviewInvoiceCustomerTaxIDType = "ec_ruc"
	QuotePreviewInvoiceCustomerTaxIDTypeEGTIN    QuotePreviewInvoiceCustomerTaxIDType = "eg_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeESCIF    QuotePreviewInvoiceCustomerTaxIDType = "es_cif"
	QuotePreviewInvoiceCustomerTaxIDTypeETTin    QuotePreviewInvoiceCustomerTaxIDType = "et_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeEUOSSVAT QuotePreviewInvoiceCustomerTaxIDType = "eu_oss_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeEUVAT    QuotePreviewInvoiceCustomerTaxIDType = "eu_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeFoVAT    QuotePreviewInvoiceCustomerTaxIDType = "fo_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeFRSiren  QuotePreviewInvoiceCustomerTaxIDType = "fr_siren"
	QuotePreviewInvoiceCustomerTaxIDTypeFRSiret  QuotePreviewInvoiceCustomerTaxIDType = "fr_siret"
	QuotePreviewInvoiceCustomerTaxIDTypeFRSpi    QuotePreviewInvoiceCustomerTaxIDType = "fr_spi"
	QuotePreviewInvoiceCustomerTaxIDTypeGBVAT    QuotePreviewInvoiceCustomerTaxIDType = "gb_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeGEVAT    QuotePreviewInvoiceCustomerTaxIDType = "ge_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeGhTin    QuotePreviewInvoiceCustomerTaxIDType = "gh_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeGiTin    QuotePreviewInvoiceCustomerTaxIDType = "gi_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeGnNif    QuotePreviewInvoiceCustomerTaxIDType = "gn_nif"
	QuotePreviewInvoiceCustomerTaxIDTypeHKBR     QuotePreviewInvoiceCustomerTaxIDType = "hk_br"
	QuotePreviewInvoiceCustomerTaxIDTypeHROIB    QuotePreviewInvoiceCustomerTaxIDType = "hr_oib"
	QuotePreviewInvoiceCustomerTaxIDTypeHUTIN    QuotePreviewInvoiceCustomerTaxIDType = "hu_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeIcNif    QuotePreviewInvoiceCustomerTaxIDType = "ic_nif"
	QuotePreviewInvoiceCustomerTaxIDTypeIDNPWP   QuotePreviewInvoiceCustomerTaxIDType = "id_npwp"
	QuotePreviewInvoiceCustomerTaxIDTypeILVAT    QuotePreviewInvoiceCustomerTaxIDType = "il_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeINGST    QuotePreviewInvoiceCustomerTaxIDType = "in_gst"
	QuotePreviewInvoiceCustomerTaxIDTypeIsKt     QuotePreviewInvoiceCustomerTaxIDType = "is_kt"
	QuotePreviewInvoiceCustomerTaxIDTypeISVAT    QuotePreviewInvoiceCustomerTaxIDType = "is_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeITCf     QuotePreviewInvoiceCustomerTaxIDType = "it_cf"
	QuotePreviewInvoiceCustomerTaxIDTypeJPCN     QuotePreviewInvoiceCustomerTaxIDType = "jp_cn"
	QuotePreviewInvoiceCustomerTaxIDTypeJPRN     QuotePreviewInvoiceCustomerTaxIDType = "jp_rn"
	QuotePreviewInvoiceCustomerTaxIDTypeJPTRN    QuotePreviewInvoiceCustomerTaxIDType = "jp_trn"
	QuotePreviewInvoiceCustomerTaxIDTypeKEPIN    QuotePreviewInvoiceCustomerTaxIDType = "ke_pin"
	QuotePreviewInvoiceCustomerTaxIDTypeKgTin    QuotePreviewInvoiceCustomerTaxIDType = "kg_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeKhTin    QuotePreviewInvoiceCustomerTaxIDType = "kh_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeKRBRN    QuotePreviewInvoiceCustomerTaxIDType = "kr_brn"
	QuotePreviewInvoiceCustomerTaxIDTypeKzBin    QuotePreviewInvoiceCustomerTaxIDType = "kz_bin"
	QuotePreviewInvoiceCustomerTaxIDTypeLaTin    QuotePreviewInvoiceCustomerTaxIDType = "la_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeLIUID    QuotePreviewInvoiceCustomerTaxIDType = "li_uid"
	QuotePreviewInvoiceCustomerTaxIDTypeLiVAT    QuotePreviewInvoiceCustomerTaxIDType = "li_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeLkVAT    QuotePreviewInvoiceCustomerTaxIDType = "lk_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeMaVAT    QuotePreviewInvoiceCustomerTaxIDType = "ma_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeMdCf     QuotePreviewInvoiceCustomerTaxIDType = "md_cf"
	QuotePreviewInvoiceCustomerTaxIDTypeMdVAT    QuotePreviewInvoiceCustomerTaxIDType = "md_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeMePib    QuotePreviewInvoiceCustomerTaxIDType = "me_pib"
	QuotePreviewInvoiceCustomerTaxIDTypeMkVAT    QuotePreviewInvoiceCustomerTaxIDType = "mk_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeMrNif    QuotePreviewInvoiceCustomerTaxIDType = "mr_nif"
	QuotePreviewInvoiceCustomerTaxIDTypeMuVAT    QuotePreviewInvoiceCustomerTaxIDType = "mu_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeMXRFC    QuotePreviewInvoiceCustomerTaxIDType = "mx_rfc"
	QuotePreviewInvoiceCustomerTaxIDTypeMYFRP    QuotePreviewInvoiceCustomerTaxIDType = "my_frp"
	QuotePreviewInvoiceCustomerTaxIDTypeMYITN    QuotePreviewInvoiceCustomerTaxIDType = "my_itn"
	QuotePreviewInvoiceCustomerTaxIDTypeMYSST    QuotePreviewInvoiceCustomerTaxIDType = "my_sst"
	QuotePreviewInvoiceCustomerTaxIDTypeMzNuit   QuotePreviewInvoiceCustomerTaxIDType = "mz_nuit"
	QuotePreviewInvoiceCustomerTaxIDTypeNgTin    QuotePreviewInvoiceCustomerTaxIDType = "ng_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeNOVAT    QuotePreviewInvoiceCustomerTaxIDType = "no_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeNOVOEC   QuotePreviewInvoiceCustomerTaxIDType = "no_voec"
	QuotePreviewInvoiceCustomerTaxIDTypeNpPan    QuotePreviewInvoiceCustomerTaxIDType = "np_pan"
	QuotePreviewInvoiceCustomerTaxIDTypeNzBn     QuotePreviewInvoiceCustomerTaxIDType = "nz_bn"
	QuotePreviewInvoiceCustomerTaxIDTypeNZGST    QuotePreviewInvoiceCustomerTaxIDType = "nz_gst"
	QuotePreviewInvoiceCustomerTaxIDTypeOmVAT    QuotePreviewInvoiceCustomerTaxIDType = "om_vat"
	QuotePreviewInvoiceCustomerTaxIDTypePERUC    QuotePreviewInvoiceCustomerTaxIDType = "pe_ruc"
	QuotePreviewInvoiceCustomerTaxIDTypePHTIN    QuotePreviewInvoiceCustomerTaxIDType = "ph_tin"
	QuotePreviewInvoiceCustomerTaxIDTypePLNip    QuotePreviewInvoiceCustomerTaxIDType = "pl_nip"
	QuotePreviewInvoiceCustomerTaxIDTypePTNif    QuotePreviewInvoiceCustomerTaxIDType = "pt_nif"
	QuotePreviewInvoiceCustomerTaxIDTypePyRuc    QuotePreviewInvoiceCustomerTaxIDType = "py_ruc"
	QuotePreviewInvoiceCustomerTaxIDTypeROTIN    QuotePreviewInvoiceCustomerTaxIDType = "ro_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeRSPIB    QuotePreviewInvoiceCustomerTaxIDType = "rs_pib"
	QuotePreviewInvoiceCustomerTaxIDTypeRUINN    QuotePreviewInvoiceCustomerTaxIDType = "ru_inn"
	QuotePreviewInvoiceCustomerTaxIDTypeRUKPP    QuotePreviewInvoiceCustomerTaxIDType = "ru_kpp"
	QuotePreviewInvoiceCustomerTaxIDTypeSAVAT    QuotePreviewInvoiceCustomerTaxIDType = "sa_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeSGGST    QuotePreviewInvoiceCustomerTaxIDType = "sg_gst"
	QuotePreviewInvoiceCustomerTaxIDTypeSGUEN    QuotePreviewInvoiceCustomerTaxIDType = "sg_uen"
	QuotePreviewInvoiceCustomerTaxIDTypeSITIN    QuotePreviewInvoiceCustomerTaxIDType = "si_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeSmCoe    QuotePreviewInvoiceCustomerTaxIDType = "sm_coe"
	QuotePreviewInvoiceCustomerTaxIDTypeSnNinea  QuotePreviewInvoiceCustomerTaxIDType = "sn_ninea"
	QuotePreviewInvoiceCustomerTaxIDTypeSrFin    QuotePreviewInvoiceCustomerTaxIDType = "sr_fin"
	QuotePreviewInvoiceCustomerTaxIDTypeSVNIT    QuotePreviewInvoiceCustomerTaxIDType = "sv_nit"
	QuotePreviewInvoiceCustomerTaxIDTypeTHVAT    QuotePreviewInvoiceCustomerTaxIDType = "th_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeTjTin    QuotePreviewInvoiceCustomerTaxIDType = "tj_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeTRTIN    QuotePreviewInvoiceCustomerTaxIDType = "tr_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeTtBir    QuotePreviewInvoiceCustomerTaxIDType = "tt_bir"
	QuotePreviewInvoiceCustomerTaxIDTypeTtVAT    QuotePreviewInvoiceCustomerTaxIDType = "tt_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeTWVAT    QuotePreviewInvoiceCustomerTaxIDType = "tw_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeTzVAT    QuotePreviewInvoiceCustomerTaxIDType = "tz_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeUAVAT    QuotePreviewInvoiceCustomerTaxIDType = "ua_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeUgTin    QuotePreviewInvoiceCustomerTaxIDType = "ug_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeUnknown  QuotePreviewInvoiceCustomerTaxIDType = "unknown"
	QuotePreviewInvoiceCustomerTaxIDTypeUSEIN    QuotePreviewInvoiceCustomerTaxIDType = "us_ein"
	QuotePreviewInvoiceCustomerTaxIDTypeUYRUC    QuotePreviewInvoiceCustomerTaxIDType = "uy_ruc"
	QuotePreviewInvoiceCustomerTaxIDTypeUzTin    QuotePreviewInvoiceCustomerTaxIDType = "uz_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeUzVAT    QuotePreviewInvoiceCustomerTaxIDType = "uz_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeVERIF    QuotePreviewInvoiceCustomerTaxIDType = "ve_rif"
	QuotePreviewInvoiceCustomerTaxIDTypeVNTIN    QuotePreviewInvoiceCustomerTaxIDType = "vn_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeZAVAT    QuotePreviewInvoiceCustomerTaxIDType = "za_vat"
	QuotePreviewInvoiceCustomerTaxIDTypeZmTin    QuotePreviewInvoiceCustomerTaxIDType = "zm_tin"
	QuotePreviewInvoiceCustomerTaxIDTypeZwTin    QuotePreviewInvoiceCustomerTaxIDType = "zw_tin"
)

// Type of the account referenced.
type QuotePreviewInvoiceIssuerType string

// List of values that QuotePreviewInvoiceIssuerType can take
const (
	QuotePreviewInvoiceIssuerTypeAccount     QuotePreviewInvoiceIssuerType = "account"
	QuotePreviewInvoiceIssuerTypeApplication QuotePreviewInvoiceIssuerType = "application"
	QuotePreviewInvoiceIssuerTypeSelf        QuotePreviewInvoiceIssuerType = "self"
)

// The reason the contract generated this invoice.
type QuotePreviewInvoiceParentContractDetailsBillingReason string

// List of values that QuotePreviewInvoiceParentContractDetailsBillingReason can take
const (
	QuotePreviewInvoiceParentContractDetailsBillingReasonActivate QuotePreviewInvoiceParentContractDetailsBillingReason = "activate"
	QuotePreviewInvoiceParentContractDetailsBillingReasonCancel   QuotePreviewInvoiceParentContractDetailsBillingReason = "cancel"
	QuotePreviewInvoiceParentContractDetailsBillingReasonCycle    QuotePreviewInvoiceParentContractDetailsBillingReason = "cycle"
	QuotePreviewInvoiceParentContractDetailsBillingReasonUpdate   QuotePreviewInvoiceParentContractDetailsBillingReason = "update"
)

// The payment collection behavior for this subscription while paused.
type QuotePreviewInvoiceParentSubscriptionDetailsPauseCollectionBehavior string

// List of values that QuotePreviewInvoiceParentSubscriptionDetailsPauseCollectionBehavior can take
const (
	QuotePreviewInvoiceParentSubscriptionDetailsPauseCollectionBehaviorKeepAsDraft       QuotePreviewInvoiceParentSubscriptionDetailsPauseCollectionBehavior = "keep_as_draft"
	QuotePreviewInvoiceParentSubscriptionDetailsPauseCollectionBehaviorMarkUncollectible QuotePreviewInvoiceParentSubscriptionDetailsPauseCollectionBehavior = "mark_uncollectible"
	QuotePreviewInvoiceParentSubscriptionDetailsPauseCollectionBehaviorVoid              QuotePreviewInvoiceParentSubscriptionDetailsPauseCollectionBehavior = "void"
)

// The type of parent that generated this invoice
type QuotePreviewInvoiceParentType string

// List of values that QuotePreviewInvoiceParentType can take
const (
	QuotePreviewInvoiceParentTypeBillingGroupDetails QuotePreviewInvoiceParentType = "billing_group_details"
	QuotePreviewInvoiceParentTypeContractDetails     QuotePreviewInvoiceParentType = "contract_details"
	QuotePreviewInvoiceParentTypeQuoteDetails        QuotePreviewInvoiceParentType = "quote_details"
	QuotePreviewInvoiceParentTypeScheduleDetails     QuotePreviewInvoiceParentType = "schedule_details"
	QuotePreviewInvoiceParentTypeSubscriptionDetails QuotePreviewInvoiceParentType = "subscription_details"
)

// Transaction type of the mandate.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypeBusiness QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "business"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionTypePersonal QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType = "personal"
)

// Bank account verification method. The default value is `automatic`.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodAutomatic     QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "automatic"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodInstant       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "instant"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethodMicrodeposits QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod = "microdeposits"
)

type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethodAutomatic             QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod = "automatic"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethodInstant               QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod = "instant"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethodPayerNameVerification QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod = "payer_name_verification"
)

// Preferred language of the Bancontact authorization page that the customer is redirected to.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguageDE QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage = "de"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguageEN QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage = "en"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguageFR QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage = "fr"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguageNL QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage = "nl"
)

// Type of registration the company or entity holds in their registered country.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeChEin       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "ch_ein"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeDEHrb       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "de_hrb"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeDkCvr       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "dk_cvr"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeESCIF       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "es_cif"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeFITunnus    QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "fi_tunnus"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeFRSiren     QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "fr_siren"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeFRSiret     QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "fr_siret"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeITRea       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "it_rea"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeNLKvk       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "nl_kvk"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeNoOrgNumber QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "no_org_number"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeNoPno       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "no_pno"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeSeOrgNumber QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "se_org_number"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeSePno       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "se_pno"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationTypeUkCrn       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType = "uk_crn"
)

// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecureAny       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure = "any"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecureAutomatic QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure = "automatic"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecureChallenge QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure = "challenge"
)

// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryBE QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "BE"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryDE QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "DE"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryES QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "ES"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryFR QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "FR"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryIE QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "IE"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountryNL QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry = "NL"
)

// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingTypeBankTransfer QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType = "bank_transfer"
)

// Only `maximum` is supported.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountTypeFixed   QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType = "fixed"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountTypeMaximum QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType = "maximum"
)

// The purpose for which payments are made. Has a default value based on your merchant category code.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeDependantSupport QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "dependant_support"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeGovernment       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "government"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeLoan             QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "loan"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeMortgage         QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "mortgage"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeOther            QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "other"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposePension          QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "pension"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposePersonal         QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "personal"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeRetail           QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "retail"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeSalary           QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "salary"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeTax              QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "tax"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurposeUtility          QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose = "utility"
)

// Determines if the amount includes the IOF tax.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIofAlways QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof = "always"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIofNever  QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof = "never"
)

// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountTypeFixed   QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType = "fixed"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountTypeMaximum QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType = "maximum"
)

// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategoryChecking QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "checking"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategorySavings  QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory = "savings"
)

// The list of permissions to request. The `payment_method` permission must be included.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionBalances      QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "balances"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionOwnership     QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "ownership"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionPaymentMethod QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "payment_method"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermissionTransactions  QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission = "transactions"
)

// Data features requested to be retrieved upon account creation.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchBalances         QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "balances"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchInferredBalances QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "inferred_balances"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchOwnership        QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "ownership"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetchTransactions     QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch = "transactions"
)

// Bank account verification method. The default value is `automatic`.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethodAutomatic     QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod = "automatic"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethodInstant       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod = "instant"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethodMicrodeposits QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod = "microdeposits"
)

// The client type that the end customer will pay from.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClientAndroid   QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient = "android"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClientIOS       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient = "ios"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClientMobileWeb QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient = "mobile_web"
	QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClientWeb       QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient = "web"
)

// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice).
type QuotePreviewInvoicePaymentSettingsPaymentMethodType string

// List of values that QuotePreviewInvoicePaymentSettingsPaymentMethodType can take
const (
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeACHCreditTransfer  QuotePreviewInvoicePaymentSettingsPaymentMethodType = "ach_credit_transfer"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeACHDebit           QuotePreviewInvoicePaymentSettingsPaymentMethodType = "ach_debit"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeACSSDebit          QuotePreviewInvoicePaymentSettingsPaymentMethodType = "acss_debit"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeAffirm             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "affirm"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeAlipay             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "alipay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeAmazonPay          QuotePreviewInvoicePaymentSettingsPaymentMethodType = "amazon_pay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeAUBECSDebit        QuotePreviewInvoicePaymentSettingsPaymentMethodType = "au_becs_debit"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeBACSDebit          QuotePreviewInvoicePaymentSettingsPaymentMethodType = "bacs_debit"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeBancontact         QuotePreviewInvoicePaymentSettingsPaymentMethodType = "bancontact"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeBillie             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "billie"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeBizum              QuotePreviewInvoicePaymentSettingsPaymentMethodType = "bizum"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeBLIK               QuotePreviewInvoicePaymentSettingsPaymentMethodType = "blik"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeBoleto             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "boleto"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeCard               QuotePreviewInvoicePaymentSettingsPaymentMethodType = "card"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeCashApp            QuotePreviewInvoicePaymentSettingsPaymentMethodType = "cashapp"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeCheckScan          QuotePreviewInvoicePaymentSettingsPaymentMethodType = "check_scan"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeCrypto             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "crypto"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeCustom             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "custom"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeCustomerBalance    QuotePreviewInvoicePaymentSettingsPaymentMethodType = "customer_balance"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeEPS                QuotePreviewInvoicePaymentSettingsPaymentMethodType = "eps"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeFPX                QuotePreviewInvoicePaymentSettingsPaymentMethodType = "fpx"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeGiropay            QuotePreviewInvoicePaymentSettingsPaymentMethodType = "giropay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeGrabpay            QuotePreviewInvoicePaymentSettingsPaymentMethodType = "grabpay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeIDBankTransfer     QuotePreviewInvoicePaymentSettingsPaymentMethodType = "id_bank_transfer"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeIDEAL              QuotePreviewInvoicePaymentSettingsPaymentMethodType = "ideal"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeJPCreditTransfer   QuotePreviewInvoicePaymentSettingsPaymentMethodType = "jp_credit_transfer"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeKakaoPay           QuotePreviewInvoicePaymentSettingsPaymentMethodType = "kakao_pay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeKlarna             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "klarna"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeKonbini            QuotePreviewInvoicePaymentSettingsPaymentMethodType = "konbini"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeKrCard             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "kr_card"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeLink               QuotePreviewInvoicePaymentSettingsPaymentMethodType = "link"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeMbWay              QuotePreviewInvoicePaymentSettingsPaymentMethodType = "mb_way"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeMomo               QuotePreviewInvoicePaymentSettingsPaymentMethodType = "momo"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeMultibanco         QuotePreviewInvoicePaymentSettingsPaymentMethodType = "multibanco"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeNaverPay           QuotePreviewInvoicePaymentSettingsPaymentMethodType = "naver_pay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeNzBankAccount      QuotePreviewInvoicePaymentSettingsPaymentMethodType = "nz_bank_account"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeP24                QuotePreviewInvoicePaymentSettingsPaymentMethodType = "p24"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypePayByBank          QuotePreviewInvoicePaymentSettingsPaymentMethodType = "pay_by_bank"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypePayco              QuotePreviewInvoicePaymentSettingsPaymentMethodType = "payco"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypePayNow             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "paynow"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypePaypal             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "paypal"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypePaypay             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "paypay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypePayto              QuotePreviewInvoicePaymentSettingsPaymentMethodType = "payto"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypePix                QuotePreviewInvoicePaymentSettingsPaymentMethodType = "pix"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypePromptPay          QuotePreviewInvoicePaymentSettingsPaymentMethodType = "promptpay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeRevolutPay         QuotePreviewInvoicePaymentSettingsPaymentMethodType = "revolut_pay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeSatispay           QuotePreviewInvoicePaymentSettingsPaymentMethodType = "satispay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeSEPACreditTransfer QuotePreviewInvoicePaymentSettingsPaymentMethodType = "sepa_credit_transfer"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeSEPADebit          QuotePreviewInvoicePaymentSettingsPaymentMethodType = "sepa_debit"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeSequra             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "sequra"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeSofort             QuotePreviewInvoicePaymentSettingsPaymentMethodType = "sofort"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeStripeBalance      QuotePreviewInvoicePaymentSettingsPaymentMethodType = "stripe_balance"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeSwish              QuotePreviewInvoicePaymentSettingsPaymentMethodType = "swish"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeTossPay            QuotePreviewInvoicePaymentSettingsPaymentMethodType = "toss_pay"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeTouchNGo           QuotePreviewInvoicePaymentSettingsPaymentMethodType = "touch_n_go"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeTruemoney          QuotePreviewInvoicePaymentSettingsPaymentMethodType = "truemoney"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeTWINT              QuotePreviewInvoicePaymentSettingsPaymentMethodType = "twint"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeUpi                QuotePreviewInvoicePaymentSettingsPaymentMethodType = "upi"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeUSBankAccount      QuotePreviewInvoicePaymentSettingsPaymentMethodType = "us_bank_account"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeVipps              QuotePreviewInvoicePaymentSettingsPaymentMethodType = "vipps"
	QuotePreviewInvoicePaymentSettingsPaymentMethodTypeWeChatPay          QuotePreviewInvoicePaymentSettingsPaymentMethodType = "wechat_pay"
)

// Page size of invoice pdf. Options include a4, letter, and auto. If set to auto, page size will be switched to a4 or letter based on customer locale.
type QuotePreviewInvoiceRenderingPDFPageSize string

// List of values that QuotePreviewInvoiceRenderingPDFPageSize can take
const (
	QuotePreviewInvoiceRenderingPDFPageSizeA4     QuotePreviewInvoiceRenderingPDFPageSize = "a4"
	QuotePreviewInvoiceRenderingPDFPageSizeAuto   QuotePreviewInvoiceRenderingPDFPageSize = "auto"
	QuotePreviewInvoiceRenderingPDFPageSizeLetter QuotePreviewInvoiceRenderingPDFPageSize = "letter"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type QuotePreviewInvoiceShippingCostTaxTaxabilityReason string

// List of values that QuotePreviewInvoiceShippingCostTaxTaxabilityReason can take
const (
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonCustomerExempt       QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "customer_exempt"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonNotCollecting        QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "not_collecting"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonNotSubjectToTax      QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "not_subject_to_tax"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonNotSupported         QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "not_supported"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonPortionProductExempt QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "portion_product_exempt"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonPortionReducedRated  QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "portion_reduced_rated"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonPortionStandardRated QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "portion_standard_rated"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonProductExempt        QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "product_exempt"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonProductExemptHoliday QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "product_exempt_holiday"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonProportionallyRated  QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "proportionally_rated"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonReducedRated         QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "reduced_rated"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonReverseCharge        QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "reverse_charge"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonStandardRated        QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "standard_rated"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonTaxableBasisReduced  QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "taxable_basis_reduced"
	QuotePreviewInvoiceShippingCostTaxTaxabilityReasonZeroRated            QuotePreviewInvoiceShippingCostTaxTaxabilityReason = "zero_rated"
)

// The status of the invoice, one of `draft`, `open`, `paid`, `uncollectible`, or `void`. [Learn more](https://docs.stripe.com/billing/invoices/workflow#workflow-overview)
type QuotePreviewInvoiceStatus string

// List of values that QuotePreviewInvoiceStatus can take
const (
	QuotePreviewInvoiceStatusDraft         QuotePreviewInvoiceStatus = "draft"
	QuotePreviewInvoiceStatusOpen          QuotePreviewInvoiceStatus = "open"
	QuotePreviewInvoiceStatusPaid          QuotePreviewInvoiceStatus = "paid"
	QuotePreviewInvoiceStatusUncollectible QuotePreviewInvoiceStatus = "uncollectible"
	QuotePreviewInvoiceStatusVoid          QuotePreviewInvoiceStatus = "void"
)

// The reason why the invoice is uncollectible.
type QuotePreviewInvoiceStatusDetailsUncollectibleReason string

// List of values that QuotePreviewInvoiceStatusDetailsUncollectibleReason can take
const (
	QuotePreviewInvoiceStatusDetailsUncollectibleReasonMaxPaymentAttempts   QuotePreviewInvoiceStatusDetailsUncollectibleReason = "max_payment_attempts"
	QuotePreviewInvoiceStatusDetailsUncollectibleReasonPaymentNotReceived   QuotePreviewInvoiceStatusDetailsUncollectibleReason = "payment_not_received"
	QuotePreviewInvoiceStatusDetailsUncollectibleReasonSubscriptionCanceled QuotePreviewInvoiceStatusDetailsUncollectibleReason = "subscription_canceled"
	QuotePreviewInvoiceStatusDetailsUncollectibleReasonSubscriptionPaused   QuotePreviewInvoiceStatusDetailsUncollectibleReason = "subscription_paused"
	QuotePreviewInvoiceStatusDetailsUncollectibleReasonUserForgiven         QuotePreviewInvoiceStatusDetailsUncollectibleReason = "user_forgiven"
)

// Type of the pretax credit amount referenced.
type QuotePreviewInvoiceTotalPretaxCreditAmountType string

// List of values that QuotePreviewInvoiceTotalPretaxCreditAmountType can take
const (
	QuotePreviewInvoiceTotalPretaxCreditAmountTypeCreditBalanceTransaction QuotePreviewInvoiceTotalPretaxCreditAmountType = "credit_balance_transaction"
	QuotePreviewInvoiceTotalPretaxCreditAmountTypeDiscount                 QuotePreviewInvoiceTotalPretaxCreditAmountType = "discount"
	QuotePreviewInvoiceTotalPretaxCreditAmountTypeMargin                   QuotePreviewInvoiceTotalPretaxCreditAmountType = "margin"
)

// Whether this tax is inclusive or exclusive.
type QuotePreviewInvoiceTotalTaxTaxBehavior string

// List of values that QuotePreviewInvoiceTotalTaxTaxBehavior can take
const (
	QuotePreviewInvoiceTotalTaxTaxBehaviorExclusive QuotePreviewInvoiceTotalTaxTaxBehavior = "exclusive"
	QuotePreviewInvoiceTotalTaxTaxBehaviorInclusive QuotePreviewInvoiceTotalTaxTaxBehavior = "inclusive"
)

// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
type QuotePreviewInvoiceTotalTaxTaxabilityReason string

// List of values that QuotePreviewInvoiceTotalTaxTaxabilityReason can take
const (
	QuotePreviewInvoiceTotalTaxTaxabilityReasonCustomerExempt       QuotePreviewInvoiceTotalTaxTaxabilityReason = "customer_exempt"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonNotAvailable         QuotePreviewInvoiceTotalTaxTaxabilityReason = "not_available"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonNotCollecting        QuotePreviewInvoiceTotalTaxTaxabilityReason = "not_collecting"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonNotSubjectToTax      QuotePreviewInvoiceTotalTaxTaxabilityReason = "not_subject_to_tax"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonNotSupported         QuotePreviewInvoiceTotalTaxTaxabilityReason = "not_supported"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonPortionProductExempt QuotePreviewInvoiceTotalTaxTaxabilityReason = "portion_product_exempt"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonPortionReducedRated  QuotePreviewInvoiceTotalTaxTaxabilityReason = "portion_reduced_rated"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonPortionStandardRated QuotePreviewInvoiceTotalTaxTaxabilityReason = "portion_standard_rated"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonProductExempt        QuotePreviewInvoiceTotalTaxTaxabilityReason = "product_exempt"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonProductExemptHoliday QuotePreviewInvoiceTotalTaxTaxabilityReason = "product_exempt_holiday"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonProportionallyRated  QuotePreviewInvoiceTotalTaxTaxabilityReason = "proportionally_rated"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonReducedRated         QuotePreviewInvoiceTotalTaxTaxabilityReason = "reduced_rated"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonReverseCharge        QuotePreviewInvoiceTotalTaxTaxabilityReason = "reverse_charge"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonStandardRated        QuotePreviewInvoiceTotalTaxTaxabilityReason = "standard_rated"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonTaxableBasisReduced  QuotePreviewInvoiceTotalTaxTaxabilityReason = "taxable_basis_reduced"
	QuotePreviewInvoiceTotalTaxTaxabilityReasonZeroRated            QuotePreviewInvoiceTotalTaxTaxabilityReason = "zero_rated"
)

// The type of tax information.
type QuotePreviewInvoiceTotalTaxType string

// List of values that QuotePreviewInvoiceTotalTaxType can take
const (
	QuotePreviewInvoiceTotalTaxTypeTaxRateDetails QuotePreviewInvoiceTotalTaxType = "tax_rate_details"
)

// Preview the invoices that would be generated by accepting the quote.
type QuotePreviewInvoiceListParams struct {
	ListParams `form:"*"`
	// Unique identifier for the object.
	Quote *string `form:"-"` // Included in URL
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *QuotePreviewInvoiceListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// List of expected payments and corresponding due dates. This value will be null for invoices where collection_method=charge_automatically.
type QuotePreviewInvoiceAmountsDue struct {
	// Incremental amount due for this payment in cents (or local equivalent).
	Amount int64 `json:"amount"`
	// The amount in cents (or local equivalent) that was paid for this payment.
	AmountPaid int64 `json:"amount_paid"`
	// The difference between the payment's amount and amount_paid, in cents (or local equivalent).
	AmountRemaining int64 `json:"amount_remaining"`
	// Number of days from when invoice is finalized until the payment is due.
	DaysUntilDue int64 `json:"days_until_due"`
	// An arbitrary string attached to the object. Often useful for displaying to users.
	Description string `json:"description"`
	// Date on which a payment plan's payment is due.
	DueDate int64 `json:"due_date"`
	// Timestamp when the payment was paid.
	PaidAt int64 `json:"paid_at"`
	// The status of the payment, one of `open`, `paid`, or `past_due`
	Status QuotePreviewInvoiceAmountsDueStatus `json:"status"`
}
type QuotePreviewInvoiceAppliesTo struct {
	// A custom string that identifies a new subscription schedule being created upon quote acceptance. All quote lines with the same `new_reference` field will be applied to the creation of a new subscription schedule.
	NewReference string `json:"new_reference"`
	// The ID of the schedule the line applies to.
	SubscriptionSchedule string `json:"subscription_schedule"`
	// Describes whether the quote line is affecting a new schedule or an existing schedule.
	Type QuotePreviewInvoiceAppliesToType `json:"type"`
}

// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
type QuotePreviewInvoiceAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason struct {
	// The parameter that prevented `automatic_tax` from being enabled (for example `default_tax_rates`).
	ConflictingField string `json:"conflicting_field"`
}

// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
type QuotePreviewInvoiceAutomaticTaxEnablementDetails struct {
	// Present when `source=tax_integration_configuration`, `automatic_tax[enabled]=false`, and a conflicting parameter is recorded.
	IntegrationConfigurationDisabledReason *QuotePreviewInvoiceAutomaticTaxEnablementDetailsIntegrationConfigurationDisabledReason `json:"integration_configuration_disabled_reason"`
	// How `automatic_tax` was set: `explicit`, `managed_payments`, or `tax_integration_configuration`.
	Source QuotePreviewInvoiceAutomaticTaxEnablementDetailsSource `json:"source"`
}

// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
type QuotePreviewInvoiceAutomaticTaxLiability struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type QuotePreviewInvoiceAutomaticTaxLiabilityType `json:"type"`
}
type QuotePreviewInvoiceAutomaticTax struct {
	// If Stripe disabled automatic tax, this enum describes why.
	DisabledReason QuotePreviewInvoiceAutomaticTaxDisabledReason `json:"disabled_reason"`
	// Whether Stripe automatically computes tax on this invoice. Note that incompatible invoice items (invoice items with manually specified [tax rates](https://docs.stripe.com/api/tax_rates), negative amounts, or `tax_behavior=unspecified`) cannot be added to automatic tax invoices.
	Enabled bool `json:"enabled"`
	// How `automatic_tax` was set (`explicit`, `managed_payments`, or `tax_integration_configuration`) and why it may have been disabled.
	EnablementDetails *QuotePreviewInvoiceAutomaticTaxEnablementDetails `json:"enablement_details,omitempty"`
	// The account that's liable for tax. If set, the business address and tax registrations required to perform the tax calculation are loaded from this account. The tax transaction is returned in the report of the connected account.
	Liability *QuotePreviewInvoiceAutomaticTaxLiability `json:"liability"`
	// The tax provider powering automatic tax.
	Provider string `json:"provider"`
	// The status of the most recent automated tax calculation for this invoice.
	Status QuotePreviewInvoiceAutomaticTaxStatus `json:"status"`
}

// The confirmation secret associated with this invoice. Currently, this contains the client_secret of the PaymentIntent that Stripe creates during invoice finalization.
type QuotePreviewInvoiceConfirmationSecret struct {
	// The client_secret of the payment that Stripe creates for the invoice after finalization.
	ClientSecret string `json:"client_secret"`
	// The type of client_secret. Currently this is always payment_intent, referencing the default payment_intent that Stripe creates during invoice finalization
	Type string `json:"type"`
}

// Custom fields displayed on the invoice.
type QuotePreviewInvoiceCustomField struct {
	// The name of the custom field.
	Name string `json:"name"`
	// The value of the custom field.
	Value string `json:"value"`
}

// The customer balance amounts applied to this invoice.
type QuotePreviewInvoiceCustomerBalance struct {
	// The total amount of customer balance applied to this invoice (automatically + manually).
	AppliedBalance int64 `json:"applied_balance"`
	// The amount of customer balance automatically applied during invoice finalization.
	AutomaticallyAppliedBalance int64 `json:"automatically_applied_balance"`
	// The total amount of customer balance manually applied after finalization.
	ManuallyAppliedBalance int64 `json:"manually_applied_balance"`
}

// The customer's tax IDs. Until the invoice is finalized, this field will contain the same tax IDs as `customer.tax_ids`. Once the invoice is finalized, this field will no longer be updated.
type QuotePreviewInvoiceCustomerTaxID struct {
	// The type of the tax ID, one of `ad_nrt`, `ar_cuit`, `eu_vat`, `bo_tin`, `br_cnpj`, `br_cpf`, `cn_tin`, `co_nit`, `cr_tin`, `do_rcn`, `ec_ruc`, `eu_oss_vat`, `hr_oib`, `pe_ruc`, `ro_tin`, `rs_pib`, `sv_nit`, `uy_ruc`, `ve_rif`, `vn_tin`, `gb_vat`, `nz_gst`, `au_abn`, `au_arn`, `in_gst`, `no_vat`, `no_voec`, `za_vat`, `ch_vat`, `mx_rfc`, `sg_uen`, `ru_inn`, `ru_kpp`, `ca_bn`, `hk_br`, `es_cif`, `pl_nip`, `it_cf`, `fo_vat`, `gi_tin`, `py_ruc`, `tw_vat`, `th_vat`, `jp_cn`, `jp_rn`, `jp_trn`, `li_uid`, `li_vat`, `lk_vat`, `my_itn`, `us_ein`, `kr_brn`, `ca_qst`, `ca_gst_hst`, `ca_pst_bc`, `ca_pst_mb`, `ca_pst_sk`, `my_sst`, `sg_gst`, `ae_trn`, `cl_tin`, `sa_vat`, `id_npwp`, `my_frp`, `il_vat`, `ge_vat`, `ua_vat`, `is_vat`, `bg_uic`, `hu_tin`, `si_tin`, `ke_pin`, `tr_tin`, `eg_tin`, `ph_tin`, `al_tin`, `bh_vat`, `kz_bin`, `ng_tin`, `om_vat`, `de_stn`, `ch_uid`, `tz_vat`, `uz_vat`, `uz_tin`, `md_vat`, `ma_vat`, `by_tin`, `ao_tin`, `bs_tin`, `bb_tin`, `cd_nif`, `mr_nif`, `me_pib`, `zw_tin`, `ba_tin`, `gn_nif`, `mk_vat`, `sr_fin`, `sn_ninea`, `am_tin`, `np_pan`, `tj_tin`, `ug_tin`, `zm_tin`, `kh_tin`, `aw_tin`, `az_tin`, `bd_bin`, `au_acn`, `nz_bn`, `pt_nif`, `cz_dic`, `fr_siret`, `fr_siren`, `fr_spi`, `sm_coe`, `tt_vat`, `tt_bir`, `mu_vat`, `mz_nuit`, `au_wpn`, `md_cf`, `is_kt`, `bj_ifu`, `et_tin`, `kg_tin`, `la_tin`, `cm_niu`, `cv_nif`, `bf_ifu`, `ic_nif`, `gh_tin`, `bw_vat`, `ci_vat`, or `unknown`
	Type QuotePreviewInvoiceCustomerTaxIDType `json:"type"`
	// The value of the tax ID.
	Value string `json:"value"`
}

// Details of the invoice that was cloned. See the [revision documentation](https://docs.stripe.com/invoicing/invoice-revisions) for more details.
type QuotePreviewInvoiceFromInvoice struct {
	// The relation between this invoice and the cloned invoice
	Action string `json:"action"`
	// The invoice that was cloned.
	Invoice *Invoice `json:"invoice"`
}
type QuotePreviewInvoiceIssuer struct {
	// The connected account being referenced when `type` is `account`.
	Account *Account `json:"account,omitempty"`
	// Type of the account referenced.
	Type QuotePreviewInvoiceIssuerType `json:"type"`
}
type QuotePreviewInvoiceManagedPayments struct {
	// Set to `true` to enable [Managed Payments](https://docs.stripe.com/payments/managed-payments), Stripe's merchant of record solution, for this session.
	Enabled bool `json:"enabled"`
}

// Details about the billing group that generated this invoice
type QuotePreviewInvoiceParentBillingGroupDetails struct {
	// The billing group that generated this invoice
	BillingGroup string `json:"billing_group"`
}

// Details about the contract that generated this invoice
type QuotePreviewInvoiceParentContractDetails struct {
	// The reason the contract generated this invoice.
	BillingReason QuotePreviewInvoiceParentContractDetailsBillingReason `json:"billing_reason"`
	// The contract that generated this invoice
	Contract string `json:"contract"`
}

// Details about the quote that generated this invoice
type QuotePreviewInvoiceParentQuoteDetails struct {
	// The quote that generated this invoice
	Quote string `json:"quote"`
}

// Details about the schedule that generated this invoice
type QuotePreviewInvoiceParentScheduleDetails struct {
	// The schedule that generated this invoice
	Schedule string `json:"schedule"`
	// The subscription associated with this schedule
	Subscription *Subscription `json:"subscription"`
}

// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
type QuotePreviewInvoiceParentSubscriptionDetailsPauseCollection struct {
	// The payment collection behavior for this subscription while paused.
	Behavior QuotePreviewInvoiceParentSubscriptionDetailsPauseCollectionBehavior `json:"behavior"`
	// The time after which the subscription will resume collecting payments.
	ResumesAt int64 `json:"resumes_at"`
}

// Details about the subscription that generated this invoice
type QuotePreviewInvoiceParentSubscriptionDetails struct {
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) defined as subscription metadata when an invoice is created. Becomes an immutable snapshot of the subscription metadata at the time of invoice finalization.
	//  *Note: This attribute is populated only for invoices created on or after June 29, 2023.*
	Metadata map[string]string `json:"metadata"`
	// If specified, payment collection for this subscription will be paused. Note that the subscription status will be unchanged and will not be updated to `paused`. Learn more about [pausing collection](https://docs.stripe.com/billing/subscriptions/pause-payment).
	PauseCollection *QuotePreviewInvoiceParentSubscriptionDetailsPauseCollection `json:"pause_collection,omitempty"`
	// The subscription that generated this invoice
	Subscription *Subscription `json:"subscription"`
	// Only set for upcoming invoices that preview prorations. The time used to calculate prorations.
	SubscriptionProrationDate int64 `json:"subscription_proration_date,omitempty"`
}

// The parent that generated this invoice
type QuotePreviewInvoiceParent struct {
	// Details about the billing group that generated this invoice
	BillingGroupDetails *QuotePreviewInvoiceParentBillingGroupDetails `json:"billing_group_details,omitempty"`
	// Details about the contract that generated this invoice
	ContractDetails *QuotePreviewInvoiceParentContractDetails `json:"contract_details,omitempty"`
	// Details about the quote that generated this invoice
	QuoteDetails *QuotePreviewInvoiceParentQuoteDetails `json:"quote_details"`
	// Details about the schedule that generated this invoice
	ScheduleDetails *QuotePreviewInvoiceParentScheduleDetails `json:"schedule_details,omitempty"`
	// Details about the subscription that generated this invoice
	SubscriptionDetails *QuotePreviewInvoiceParentSubscriptionDetails `json:"subscription_details"`
	// The type of parent that generated this invoice
	Type QuotePreviewInvoiceParentType `json:"type"`
}
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptions struct {
	// Transaction type of the mandate.
	TransactionType QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptionsTransactionType `json:"transaction_type"`
}

// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebit struct {
	MandateOptions *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitMandateOptions `json:"mandate_options,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebitVerificationMethod `json:"verification_method,omitempty"`
}

// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebit struct {
	// Controls when Stripe will attempt to debit the funds from the customer's account. The date must be a string in YYYY-MM-DD format. The date must be in the future and between 3 and 15 calendar days from now.
	TargetDate         string                                                                            `json:"target_date,omitempty"`
	VerificationMethod QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebitVerificationMethod `json:"verification_method,omitempty"`
}

// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontact struct {
	// Preferred language of the Bancontact authorization page that the customer is redirected to.
	PreferredLanguage QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontactPreferredLanguage `json:"preferred_language"`
}
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetails struct {
	RegisteredAddress *Address `json:"registered_address,omitempty"`
	// Company or entity name.
	RegisteredName string `json:"registered_name"`
	// The official registration number for the given registration type.
	RegistrationNumber string `json:"registration_number"`
	// Type of registration the company or entity holds in their registered country.
	RegistrationType QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetailsRegistrationType `json:"registration_type,omitempty"`
	// VAT ID number.
	VAT string `json:"vat"`
}

// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillie struct {
	CompanyDetails *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillieCompanyDetails `json:"company_details,omitempty"`
	// An identifier or reference that this payment corresponds to.
	Reference string `json:"reference,omitempty"`
}

// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBizum struct{}

// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBLIK struct{}
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardInstallments struct {
	// Whether Installments are enabled for this Invoice.
	Enabled bool `json:"enabled"`
}

// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCard struct {
	Installments *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardInstallments `json:"installments,omitempty"`
	// We strongly recommend that you rely on our SCA Engine to automatically prompt your customers for authentication based on risk level and [other requirements](https://docs.stripe.com/strong-customer-authentication). However, if you wish to request 3D Secure based on logic from your own fraud engine, provide this option. Read our guide on [manually requesting 3D Secure](https://docs.stripe.com/payments/3d-secure/authentication-flow#manual-three-ds) for more information on how this configuration interacts with Radar and our SCA Engine.
	RequestThreeDSecure QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCardRequestThreeDSecure `json:"request_three_d_secure"`
}

// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCheckScan struct{}
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer struct {
	// The desired country code of the bank account information. Permitted values include: `DE`, `FR`, `IE`, or `NL`.
	Country QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransferCountry `json:"country"`
}
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer struct {
	EUBankTransfer *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransferEUBankTransfer `json:"eu_bank_transfer,omitempty"`
	// The bank transfer type that can be used for funding. Permitted values include: `eu_bank_transfer`, `gb_bank_transfer`, `jp_bank_transfer`, `mx_bank_transfer`, or `us_bank_transfer`.
	Type string `json:"type"`
}

// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalance struct {
	BankTransfer *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceBankTransfer `json:"bank_transfer,omitempty"`
	// The funding method type to be used when there are not enough funds in the customer balance. Permitted values include: `bank_transfer`.
	FundingType QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalanceFundingType `json:"funding_type"`
}

// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsIDBankTransfer struct{}

// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsKonbini struct{}
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptions struct {
	// The maximum amount that can be collected in a single invoice. If you don't specify a maximum, then there is no limit.
	Amount int64 `json:"amount"`
	// Only `maximum` is supported.
	AmountType QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsAmountType `json:"amount_type"`
	// The purpose for which payments are made. Has a default value based on your merchant category code.
	Purpose QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptionsPurpose `json:"purpose"`
}

// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPayto struct {
	MandateOptions *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPaytoMandateOptions `json:"mandate_options,omitempty"`
}

// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPix struct {
	// Determines if the amount includes the IOF tax.
	AmountIncludesIof QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPixAmountIncludesIof `json:"amount_includes_iof"`
	// The number of seconds after PaymentIntent confirmation when the Pix expires (between 60 and 1209600, inclusive). If unspecified, defaults to 14400 seconds (4 hours).
	ExpiresAfterSeconds int64 `json:"expires_after_seconds,omitempty"`
}

// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsSEPADebit struct{}
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptions struct {
	// Amount to be charged for future payments.
	Amount int64 `json:"amount"`
	// One of `fixed` or `maximum`. If `fixed`, the `amount` param refers to the exact amount to be charged in future payments. If `maximum`, the amount charged can be up to the value passed for the `amount` param.
	AmountType QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptionsAmountType `json:"amount_type"`
	// A description of the mandate or subscription that is meant to be displayed to the customer.
	Description string `json:"description"`
	// End date of the mandate or subscription.
	EndDate int64 `json:"end_date"`
}

// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpi struct {
	MandateOptions *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpiMandateOptions `json:"mandate_options,omitempty"`
}
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters struct {
	// The account subcategories to use to filter for possible accounts to link. Valid subcategories are `checking` and `savings`.
	AccountSubcategories []QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFiltersAccountSubcategory `json:"account_subcategories,omitempty"`
	// The institution to use to filter for possible accounts to link.
	Institution string `json:"institution,omitempty"`
}
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnections struct {
	Filters *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsFilters `json:"filters,omitempty"`
	// The list of permissions to request. The `payment_method` permission must be included.
	Permissions []QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPermission `json:"permissions,omitempty"`
	// Data features requested to be retrieved upon account creation.
	Prefetch []QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnectionsPrefetch `json:"prefetch"`
}

// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccount struct {
	FinancialConnections *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountFinancialConnections `json:"financial_connections,omitempty"`
	// Bank account verification method. The default value is `automatic`.
	VerificationMethod QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccountVerificationMethod `json:"verification_method,omitempty"`
}

// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPay struct {
	// The app ID registered with WeChat Pay. Only required when client is `ios` or `android`.
	AppID string `json:"app_id,omitempty"`
	// The client type that the end customer will pay from.
	Client QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPayClient `json:"client,omitempty"`
}

// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
type QuotePreviewInvoicePaymentSettingsPaymentMethodOptions struct {
	// If paying by `acss_debit`, this sub-hash contains details about the Canadian pre-authorized debit payment method options to pass to the invoice's PaymentIntent.
	ACSSDebit *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsACSSDebit `json:"acss_debit"`
	// If paying by `bacs_debit`, this sub-hash contains details about the Bacs Direct Debit payment method options to pass to the invoice's PaymentIntent.
	BACSDebit *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBACSDebit `json:"bacs_debit,omitempty"`
	// If paying by `bancontact`, this sub-hash contains details about the Bancontact payment method options to pass to the invoice's PaymentIntent.
	Bancontact *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBancontact `json:"bancontact"`
	// If paying by `billie`, this sub-hash contains details about the Billie payment method options to pass to the invoice's PaymentIntent.
	Billie *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBillie `json:"billie,omitempty"`
	// If paying by `bizum`, this sub-hash contains details about the Bizum payment method options to pass to the invoice's PaymentIntent.
	Bizum *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBizum `json:"bizum,omitempty"`
	// If paying by `blik`, this sub-hash contains details about the Blik payment method options to pass to the invoice's PaymentIntent.
	BLIK *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsBLIK `json:"blik,omitempty"`
	// If paying by `card`, this sub-hash contains details about the Card payment method options to pass to the invoice's PaymentIntent.
	Card *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCard `json:"card"`
	// If paying by `check_scan`, this sub-hash contains details about the Check Scan payment method options to pass to the invoice's PaymentIntent.
	CheckScan *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCheckScan `json:"check_scan,omitempty"`
	// If paying by `customer_balance`, this sub-hash contains details about the Bank transfer payment method options to pass to the invoice's PaymentIntent.
	CustomerBalance *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsCustomerBalance `json:"customer_balance"`
	// If paying by `id_bank_transfer`, this sub-hash contains details about the Indonesia bank transfer payment method options to pass to the invoice's PaymentIntent.
	IDBankTransfer *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsIDBankTransfer `json:"id_bank_transfer,omitempty"`
	// If paying by `konbini`, this sub-hash contains details about the Konbini payment method options to pass to the invoice's PaymentIntent.
	Konbini *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsKonbini `json:"konbini"`
	// If paying by `payto`, this sub-hash contains details about the PayTo payment method options to pass to the invoice's PaymentIntent.
	Payto *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPayto `json:"payto"`
	// If paying by `pix`, this sub-hash contains details about the Pix payment method options to pass to the invoice's PaymentIntent.
	Pix *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsPix `json:"pix"`
	// If paying by `sepa_debit`, this sub-hash contains details about the SEPA Direct Debit payment method options to pass to the invoice's PaymentIntent.
	SEPADebit *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsSEPADebit `json:"sepa_debit"`
	// If paying by `upi`, this sub-hash contains details about the UPI payment method options to pass to the invoice's PaymentIntent.
	Upi *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUpi `json:"upi"`
	// If paying by `us_bank_account`, this sub-hash contains details about the ACH direct debit payment method options to pass to the invoice's PaymentIntent.
	USBankAccount *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsUSBankAccount `json:"us_bank_account"`
	// If paying by `wechat_pay`, this sub-hash contains details about the WeChat Pay payment method options to pass to the invoice's PaymentIntent.
	WeChatPay *QuotePreviewInvoicePaymentSettingsPaymentMethodOptionsWeChatPay `json:"wechat_pay,omitempty"`
}
type QuotePreviewInvoicePaymentSettings struct {
	// ID of the mandate to be used for this invoice. It must correspond to the payment method used to pay the invoice, including the invoice's default_payment_method or default_source, if set.
	DefaultMandate string `json:"default_mandate"`
	// Payment-method-specific configuration to provide to the invoice's PaymentIntent.
	PaymentMethodOptions *QuotePreviewInvoicePaymentSettingsPaymentMethodOptions `json:"payment_method_options"`
	// The list of payment method types (e.g. card) to provide to the invoice's PaymentIntent. If not set, Stripe attempts to automatically determine the types to use by looking at the invoice's default payment method, the subscription's default payment method, the customer's default payment method, and your [invoice template settings](https://dashboard.stripe.com/settings/billing/invoice).
	PaymentMethodTypes []QuotePreviewInvoicePaymentSettingsPaymentMethodType `json:"payment_method_types"`
}

// Invoice pdf rendering options
type QuotePreviewInvoiceRenderingPDF struct {
	// Page size of invoice pdf. Options include a4, letter, and auto. If set to auto, page size will be switched to a4 or letter based on customer locale.
	PageSize QuotePreviewInvoiceRenderingPDFPageSize `json:"page_size"`
}

// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
type QuotePreviewInvoiceRendering struct {
	// How line-item prices and amounts will be displayed with respect to tax on invoice PDFs.
	AmountTaxDisplay string `json:"amount_tax_display"`
	// Invoice pdf rendering options
	PDF *QuotePreviewInvoiceRenderingPDF `json:"pdf"`
	// ID of the rendering template that the invoice is formatted by.
	Template string `json:"template"`
	// Version of the rendering template that the invoice is using.
	TemplateVersion int64 `json:"template_version"`
}

// The taxes applied to the shipping rate.
type QuotePreviewInvoiceShippingCostTax struct {
	// Amount of tax applied for this rate.
	Amount int64 `json:"amount"`
	// Tax rates can be applied to [invoices](https://docs.stripe.com/invoicing/taxes/tax-rates), [subscriptions](https://docs.stripe.com/billing/taxes/tax-rates) and [Checkout Sessions](https://docs.stripe.com/payments/checkout/use-manual-tax-rates) to collect tax.
	//
	// Related guide: [Tax rates](https://docs.stripe.com/billing/taxes/tax-rates)
	Rate *TaxRate `json:"rate"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason QuotePreviewInvoiceShippingCostTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
}

// The details of the cost of shipping, including the ShippingRate applied on the invoice.
type QuotePreviewInvoiceShippingCost struct {
	// Total shipping cost before any taxes are applied.
	AmountSubtotal int64 `json:"amount_subtotal"`
	// Total tax amount applied due to shipping costs. If no tax was applied, defaults to 0.
	AmountTax int64 `json:"amount_tax"`
	// Total shipping cost after taxes are applied.
	AmountTotal int64 `json:"amount_total"`
	// The ID of the ShippingRate for this invoice.
	ShippingRate *ShippingRate `json:"shipping_rate"`
	// The taxes applied to the shipping rate.
	Taxes []*QuotePreviewInvoiceShippingCostTax `json:"taxes,omitempty"`
}
type QuotePreviewInvoiceStatusDetailsUncollectible struct {
	// The reason why the invoice is uncollectible.
	Reason QuotePreviewInvoiceStatusDetailsUncollectibleReason `json:"reason"`
}
type QuotePreviewInvoiceStatusDetails struct {
	Uncollectible *QuotePreviewInvoiceStatusDetailsUncollectible `json:"uncollectible,omitempty"`
}
type QuotePreviewInvoiceStatusTransitions struct {
	// The time that the invoice draft was finalized.
	FinalizedAt int64 `json:"finalized_at"`
	// The time that the invoice was marked uncollectible.
	MarkedUncollectibleAt int64 `json:"marked_uncollectible_at"`
	// The time that the invoice was paid.
	PaidAt int64 `json:"paid_at"`
	// The time that the invoice was voided.
	VoidedAt int64 `json:"voided_at"`
}

// Indicates which line items triggered a threshold invoice.
type QuotePreviewInvoiceThresholdReasonItemReason struct {
	// The IDs of the line items that triggered the threshold invoice.
	LineItemIDs []string `json:"line_item_ids"`
	// The quantity threshold boundary that applied to the given line item.
	UsageGTE int64 `json:"usage_gte"`
}
type QuotePreviewInvoiceThresholdReason struct {
	// The total invoice amount threshold boundary if it triggered the threshold invoice.
	AmountGTE int64 `json:"amount_gte"`
	// Indicates which line items triggered a threshold invoice.
	ItemReasons []*QuotePreviewInvoiceThresholdReasonItemReason `json:"item_reasons"`
}

// The aggregate amounts calculated per discount across all line items.
type QuotePreviewInvoiceTotalDiscountAmount struct {
	// The amount, in cents (or local equivalent), of the discount.
	Amount int64 `json:"amount"`
	// The discount that was applied to get this discount amount.
	Discount *Discount `json:"discount"`
}

// The aggregate amounts calculated per margin across all line items.
type QuotePreviewInvoiceTotalMarginAmount struct {
	// The amount, in cents (or local equivalent), of the reduction in line item amount.
	Amount int64 `json:"amount"`
	// The margin that was applied to get this margin amount.
	Margin *Margin `json:"margin"`
}

// Contains pretax credit amounts (ex: discount, credit grants, etc) that apply to this invoice. This is a combined list of total_pretax_credit_amounts across all invoice line items.
type QuotePreviewInvoiceTotalPretaxCreditAmount struct {
	// The amount, in cents (or local equivalent), of the pretax credit amount.
	Amount int64 `json:"amount"`
	// The credit balance transaction that was applied to get this pretax credit amount.
	CreditBalanceTransaction *BillingCreditBalanceTransaction `json:"credit_balance_transaction,omitempty"`
	// The discount that was applied to get this pretax credit amount.
	Discount *Discount `json:"discount,omitempty"`
	// The margin that was applied to get this pretax credit amount.
	Margin *Margin `json:"margin,omitempty"`
	// Type of the pretax credit amount referenced.
	Type QuotePreviewInvoiceTotalPretaxCreditAmountType `json:"type"`
}

// Additional details about the tax rate. Only present when `type` is `tax_rate_details`.
type QuotePreviewInvoiceTotalTaxTaxRateDetails struct {
	// ID of the tax rate
	TaxRate *TaxRate `json:"tax_rate"`
}

// The aggregate tax information of all line items.
type QuotePreviewInvoiceTotalTax struct {
	// The amount of the tax, in cents (or local equivalent).
	Amount int64 `json:"amount"`
	// The reasoning behind this tax, for example, if the product is tax exempt. The possible values for this field may be extended as new tax rules are supported.
	TaxabilityReason QuotePreviewInvoiceTotalTaxTaxabilityReason `json:"taxability_reason"`
	// The amount on which tax is calculated, in cents (or local equivalent).
	TaxableAmount int64 `json:"taxable_amount"`
	// Whether this tax is inclusive or exclusive.
	TaxBehavior QuotePreviewInvoiceTotalTaxTaxBehavior `json:"tax_behavior"`
	// Additional details about the tax rate. Only present when `type` is `tax_rate_details`.
	TaxRateDetails *QuotePreviewInvoiceTotalTaxTaxRateDetails `json:"tax_rate_details"`
	// The type of tax information.
	Type QuotePreviewInvoiceTotalTaxType `json:"type"`
}

// Invoices are statements of amounts owed by a customer. A quote preview invoice shows the invoice
// that would be generated by accepting the quote.
type QuotePreviewInvoice struct {
	// The country of the business associated with this invoice, most often the business creating the invoice.
	AccountCountry string `json:"account_country"`
	// The public name of the business associated with this invoice, most often the business creating the invoice.
	AccountName string `json:"account_name"`
	// The account tax IDs associated with the invoice. Only editable when the invoice is a draft.
	AccountTaxIDs []*TaxID `json:"account_tax_ids"`
	// Final amount due at this time for this invoice. If the invoice's total is smaller than the minimum charge amount, for example, or if there is account credit that can be applied to the invoice, the `amount_due` may be 0. If there is a positive `starting_balance` for the invoice (the customer owes money), the `amount_due` will also take that into account. The charge that gets generated for the invoice will be for the amount specified in `amount_due`.
	AmountDue int64 `json:"amount_due"`
	// Amount that was overpaid on the invoice. The amount overpaid is credited to the customer's credit balance.
	AmountOverpaid int64 `json:"amount_overpaid"`
	// The amount, in cents (or local equivalent), that was paid.
	AmountPaid int64 `json:"amount_paid"`
	// Amount, in cents (or local equivalent), that was paid on the invoice outside of Stripe.
	AmountPaidOffStripe int64 `json:"amount_paid_off_stripe,omitempty"`
	// The difference between amount_due and amount_paid, in cents (or local equivalent).
	AmountRemaining int64 `json:"amount_remaining"`
	// List of expected payments and corresponding due dates. This value will be null for invoices where collection_method=charge_automatically.
	AmountsDue []*QuotePreviewInvoiceAmountsDue `json:"amounts_due,omitempty"`
	// This is the sum of all the shipping amounts.
	AmountShipping int64 `json:"amount_shipping"`
	// ID of the Connect Application that created the invoice.
	Application *Application                  `json:"application"`
	AppliesTo   *QuotePreviewInvoiceAppliesTo `json:"applies_to"`
	// Number of payment attempts made for this invoice, from the perspective of the payment retry schedule. Any payment attempt counts as the first attempt, and subsequently only automatic retries increment the attempt count. In other words, manual payment attempts after the first attempt do not affect the retry schedule. If a failure is returned with a non-retryable return code, the invoice can no longer be retried unless a new payment method is obtained. Retries will continue to be scheduled, and attempt_count will continue to increment, but retries will only be executed if a new payment method is obtained.
	AttemptCount int64 `json:"attempt_count"`
	// Whether an attempt has been made to pay the invoice. An invoice is not attempted until 1 hour after the `invoice.created` webhook, for example, so you might not want to display that invoice as unpaid to your users.
	Attempted bool `json:"attempted"`
	// The time when this invoice is currently scheduled to be automatically finalized. The field will be `null` if the invoice is not scheduled to finalize in the future. If the invoice is not in the draft state, this field will always be `null` - see `finalized_at` for the time when an already-finalized invoice was finalized.
	AutomaticallyFinalizesAt int64                            `json:"automatically_finalizes_at"`
	AutomaticTax             *QuotePreviewInvoiceAutomaticTax `json:"automatic_tax"`
	// Indicates the reason why the invoice was created.
	//
	// * `manual`: Unrelated to a subscription, for example, created via the invoice editor.
	// * `subscription`: No longer in use. Applies to subscriptions from before May 2018 where no distinction was made between updates, cycles, and thresholds.
	// * `subscription_create`: A new subscription was created.
	// * `subscription_cycle`: A subscription advanced into a new period.
	// * `subscription_threshold`: A subscription reached a billing threshold.
	// * `subscription_update`: A subscription was updated.
	// * `upcoming`: Reserved for upcoming invoices created through the Create Preview Invoice API or when an `invoice.upcoming` event is generated for an upcoming invoice on a subscription.
	BillingReason QuotePreviewInvoiceBillingReason `json:"billing_reason"`
	// Either `charge_automatically`, or `send_invoice`. When charging automatically, Stripe will attempt to pay this invoice using the default source attached to the customer. When sending an invoice, Stripe will email this invoice to the customer with payment instructions.
	CollectionMethod QuotePreviewInvoiceCollectionMethod `json:"collection_method"`
	// The confirmation secret associated with this invoice. Currently, this contains the client_secret of the PaymentIntent that Stripe creates during invoice finalization.
	ConfirmationSecret *QuotePreviewInvoiceConfirmationSecret `json:"confirmation_secret,omitempty"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// The ID of the account representing the customer to bill.
	CustomerAccount string `json:"customer_account"`
	// The customer's address. Until the invoice is finalized, this field will equal `customer.address`. Once the invoice is finalized, this field will no longer be updated.
	CustomerAddress *Address `json:"customer_address"`
	// The customer balance amounts applied to this invoice.
	CustomerBalance *QuotePreviewInvoiceCustomerBalance `json:"customer_balance,omitempty"`
	// The customer's email. Until the invoice is finalized, this field will equal `customer.email`. Once the invoice is finalized, this field will no longer be updated.
	CustomerEmail string `json:"customer_email"`
	// The customer's name. Until the invoice is finalized, this field will equal `customer.name`. Once the invoice is finalized, this field will no longer be updated.
	CustomerName string `json:"customer_name"`
	// The customer's phone number. Until the invoice is finalized, this field will equal `customer.phone`. Once the invoice is finalized, this field will no longer be updated.
	CustomerPhone string `json:"customer_phone"`
	// The customer's shipping information. Until the invoice is finalized, this field will equal `customer.shipping`. Once the invoice is finalized, this field will no longer be updated.
	CustomerShipping *ShippingDetails `json:"customer_shipping"`
	// The customer's tax exempt status. Until the invoice is finalized, this field will equal `customer.tax_exempt`. Once the invoice is finalized, this field will no longer be updated.
	CustomerTaxExempt QuotePreviewInvoiceCustomerTaxExempt `json:"customer_tax_exempt"`
	// The customer's tax IDs. Until the invoice is finalized, this field will contain the same tax IDs as `customer.tax_ids`. Once the invoice is finalized, this field will no longer be updated.
	CustomerTaxIDs []*QuotePreviewInvoiceCustomerTaxID `json:"customer_tax_ids,omitempty"`
	// Custom fields displayed on the invoice.
	CustomFields []*QuotePreviewInvoiceCustomField `json:"custom_fields"`
	// The margins applied to the invoice. Can be overridden by line item `margins`. Use `expand[]=default_margins` to expand each margin.
	DefaultMargins []*Margin `json:"default_margins,omitempty"`
	// ID of the default payment method for the invoice. It must belong to the customer associated with the invoice. If not set, defaults to the subscription's default payment method, if any, or to the default payment method in the customer's invoice settings.
	DefaultPaymentMethod *PaymentMethod `json:"default_payment_method"`
	// ID of the default payment source for the invoice. It must belong to the customer associated with the invoice and be in a chargeable state. If not set, defaults to the subscription's default source, if any, or to the customer's default source.
	DefaultSource *PaymentSource `json:"default_source"`
	// The tax rates applied to this invoice, if any.
	DefaultTaxRates []*TaxRate `json:"default_tax_rates"`
	// An arbitrary string attached to the object. Often useful for displaying to users. Referenced as 'memo' in the Dashboard.
	Description string `json:"description"`
	// The discounts applied to the invoice. Line item discounts are applied before invoice discounts. Use `expand[]=discounts` to expand each discount.
	Discounts []*Discount `json:"discounts"`
	// The date on which payment for this invoice is due. This value will be `null` for invoices where `collection_method=charge_automatically`.
	DueDate int64 `json:"due_date"`
	// The date when this invoice is in effect. Same as `finalized_at` unless overwritten. When defined, this value replaces the system-generated 'Date of issue' printed on the invoice PDF and receipt.
	EffectiveAt int64 `json:"effective_at"`
	// Ending customer balance after the invoice is finalized. Invoices are finalized approximately an hour after successful webhook delivery or when payment collection is attempted for the invoice. If the invoice has not been finalized yet, this will be null.
	EndingBalance int64 `json:"ending_balance"`
	// Footer displayed on the invoice.
	Footer string `json:"footer"`
	// Details of the invoice that was cloned. See the [revision documentation](https://docs.stripe.com/invoicing/invoice-revisions) for more details.
	FromInvoice *QuotePreviewInvoiceFromInvoice `json:"from_invoice"`
	// Unique identifier for the object. For preview invoices created using the [create preview](https://stripe.com/docs/api/invoices/create_preview) endpoint, this id will be prefixed with `upcoming_in`.
	ID     string                     `json:"id"`
	Issuer *QuotePreviewInvoiceIssuer `json:"issuer"`
	// The error encountered during the previous attempt to finalize the invoice. This field is cleared when the invoice is successfully finalized.
	LastFinalizationError *Error `json:"last_finalization_error"`
	// The ID of the most recent non-draft revision of this invoice
	LatestRevision *Invoice `json:"latest_revision"`
	// The individual line items that make up the invoice. `lines` is sorted as follows: (1) pending invoice items (including prorations) in reverse chronological order, (2) subscription items in reverse chronological order, and (3) invoice items added after invoice creation in chronological order.
	Lines *InvoiceLineItemList `json:"lines"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode        bool                                `json:"livemode"`
	ManagedPayments *QuotePreviewInvoiceManagedPayments `json:"managed_payments,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// The time at which payment will next be attempted. This value will be `null` for invoices where `collection_method=send_invoice`.
	NextPaymentAttempt int64 `json:"next_payment_attempt"`
	// A unique, identifying string that appears on emails sent to the customer for this invoice. This starts with the customer's unique invoice_prefix if it is specified.
	Number string `json:"number"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The account (if any) for which the funds of the invoice payment are intended. If set, the invoice will be presented with the branding and support information of the specified account. See the [Invoices with Connect](https://docs.stripe.com/billing/invoices/connect) documentation for details.
	OnBehalfOf *Account `json:"on_behalf_of"`
	// The parent that generated this invoice
	Parent *QuotePreviewInvoiceParent `json:"parent"`
	// Payments for this invoice. Use [invoice payment](https://docs.stripe.com/api/invoice-payment) to get more details.
	Payments        *InvoicePaymentList                 `json:"payments,omitempty"`
	PaymentSettings *QuotePreviewInvoicePaymentSettings `json:"payment_settings"`
	// The latest timestamp at which invoice items can be associated with this invoice. Use the [line item period](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-period) to get the service period for each price.
	PeriodEnd int64 `json:"period_end"`
	// The earliest timestamp at which invoice items can be associated with this invoice. Use the [line item period](https://docs.stripe.com/api/invoices/line_item#invoice_line_item_object-period) to get the service period for each price.
	PeriodStart int64 `json:"period_start"`
	// Total amount of all post-payment credit notes issued for this invoice.
	PostPaymentCreditNotesAmount int64 `json:"post_payment_credit_notes_amount"`
	// Total amount of all pre-payment credit notes issued for this invoice.
	PrePaymentCreditNotesAmount int64 `json:"pre_payment_credit_notes_amount"`
	// This is the transaction number that appears on email receipts sent for this invoice.
	ReceiptNumber string `json:"receipt_number"`
	// The rendering-related settings that control how invoices render in customer-facing interfaces such as the PDF or hosted invoice page.
	Rendering *QuotePreviewInvoiceRendering `json:"rendering"`
	// The details of the cost of shipping, including the ShippingRate applied on the invoice.
	ShippingCost *QuotePreviewInvoiceShippingCost `json:"shipping_cost"`
	// Shipping details for the invoice. The Invoice PDF will use the `shipping_details` value if it is set, otherwise the PDF will render the shipping address from the customer.
	ShippingDetails *ShippingDetails `json:"shipping_details"`
	// Starting customer balance before the invoice is finalized. If the invoice has not been finalized yet, this will be the current customer balance. For revision invoices, this also includes any customer balance that was applied to the original invoice.
	StartingBalance int64 `json:"starting_balance"`
	// Extra information about an invoice for the customer's credit card statement.
	StatementDescriptor string `json:"statement_descriptor"`
	// The status of the invoice, one of `draft`, `open`, `paid`, `uncollectible`, or `void`. [Learn more](https://docs.stripe.com/billing/invoices/workflow#workflow-overview)
	Status            QuotePreviewInvoiceStatus             `json:"status"`
	StatusDetails     *QuotePreviewInvoiceStatusDetails     `json:"status_details,omitempty"`
	StatusTransitions *QuotePreviewInvoiceStatusTransitions `json:"status_transitions"`
	Subscription      *Subscription                         `json:"subscription"`
	// Total of all subscriptions, invoice items, and prorations on the invoice before any invoice level discount or exclusive tax is applied. Item discounts are already incorporated
	Subtotal int64 `json:"subtotal"`
	// The integer amount in cents (or local equivalent) representing the subtotal of the invoice before any invoice level discount or tax is applied. Item discounts are already incorporated
	SubtotalExcludingTax int64 `json:"subtotal_excluding_tax"`
	// ID of the test clock this invoice belongs to.
	TestClock       *TestHelpersTestClock               `json:"test_clock"`
	ThresholdReason *QuotePreviewInvoiceThresholdReason `json:"threshold_reason,omitempty"`
	// Total after discounts and taxes.
	Total int64 `json:"total"`
	// The aggregate amounts calculated per discount across all line items.
	TotalDiscountAmounts []*QuotePreviewInvoiceTotalDiscountAmount `json:"total_discount_amounts"`
	// The integer amount in cents (or local equivalent) representing the total amount of the invoice including all discounts but excluding all tax.
	TotalExcludingTax int64 `json:"total_excluding_tax"`
	// The aggregate amounts calculated per margin across all line items.
	TotalMarginAmounts []*QuotePreviewInvoiceTotalMarginAmount `json:"total_margin_amounts,omitempty"`
	// Contains pretax credit amounts (ex: discount, credit grants, etc) that apply to this invoice. This is a combined list of total_pretax_credit_amounts across all invoice line items.
	TotalPretaxCreditAmounts []*QuotePreviewInvoiceTotalPretaxCreditAmount `json:"total_pretax_credit_amounts"`
	// The aggregate tax information of all line items.
	TotalTaxes []*QuotePreviewInvoiceTotalTax `json:"total_taxes"`
	// Invoices are automatically paid or sent 1 hour after webhooks are delivered, or until all webhook delivery attempts have [been exhausted](https://docs.stripe.com/billing/webhooks#understand). This field tracks the time when webhooks for this invoice were successfully delivered. If the invoice had no webhooks to deliver, this will be set while the invoice is being created.
	WebhooksDeliveredAt int64 `json:"webhooks_delivered_at"`
}

// QuotePreviewInvoiceList is a list of QuotePreviewInvoices as retrieved from a list endpoint.
type QuotePreviewInvoiceList struct {
	APIResource
	ListMeta
	Data []*QuotePreviewInvoice `json:"data"`
}
